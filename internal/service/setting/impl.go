package settingsvc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jarimnark/sugar-cane-service/internal/dbutil"
	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	feedbackrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/feedback"
	gamerepo "github.com/Jarimnark/sugar-cane-service/internal/repository/game"
	oauthrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/oauth"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
	userrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/user"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	userdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/user"
)

// DeletedDisplayName replaces the name of a deleted account. Its games and
// comments stay, so this is what they show as the author.
const DeletedDisplayName = "บัญชีที่ลบแล้ว"

// avatarPrefix is the storage folder avatar uploads go to (POST /me/avatar).
const avatarPrefix = "avatars"

// AvatarStore removes uploaded avatar files. storage.Client satisfies it.
type AvatarStore interface {
	// KeyForURL returns the object key when rawURL is one of our uploads
	// under prefix; false for anything else (e.g. a Google photo).
	KeyForURL(rawURL, prefix string) (string, bool)
	DeleteObject(ctx context.Context, key string) error
}

type svc struct {
	users    userrepo.Repository
	games    gamerepo.Repository
	oauths   oauthrepo.Repository
	sessions sessionrepo.Repository
	feedback feedbackrepo.Repository
	avatars  AvatarStore // nil when storage is down
	pool     *pgxpool.Pool
}

// New constructs the setting service with all required dependencies.
// avatars may be nil (storage unavailable); avatar files are then kept.
func New(users userrepo.Repository, games gamerepo.Repository, oauths oauthrepo.Repository, sessions sessionrepo.Repository, feedback feedbackrepo.Repository, avatars AvatarStore, pool *pgxpool.Pool) Service {
	return &svc{users: users, games: games, oauths: oauths, sessions: sessions, feedback: feedback, avatars: avatars, pool: pool}
}

func (s *svc) CreateProfile(ctx context.Context, userID pgtype.UUID, req userdto.UpdateProfileRequest) (*userdto.UserResponse, error) {
	// First login profile setup is identical to a regular profile update.
	return s.UpdateMe(ctx, userID, req)
}

func (s *svc) UpdateMe(ctx context.Context, userID pgtype.UUID, req userdto.UpdateProfileRequest) (*userdto.UserResponse, error) {
	u, err := s.users.UpdateProfile(ctx, sqlcgen.UpdateUserProfileParams{
		ID:          userID,
		DisplayName: req.DisplayName,
		Bio:         pgtype.Text{String: req.Bio, Valid: req.Bio != ""},
	})
	if err != nil {
		return nil, fmt.Errorf("UpdateMe: %w", err)
	}
	// Keep the "by <X>" label on every game this user owns in sync with the
	// profile display_name, so renaming yourself in settings propagates to
	// existing game pages without a per-game edit pass.
	if err := s.games.UpdateDevForOwner(ctx, userID, pgtype.Text{String: u.DisplayName, Valid: true}); err != nil {
		return nil, fmt.Errorf("UpdateMe: cascade dev: %w", err)
	}
	return userToDTO(u), nil
}

func (s *svc) AddConnection(_ context.Context, _ pgtype.UUID, _ string) error {
	// Adding an OAuth connection requires initiating a new OAuth flow.
	// Redirect the user to /auth/{provider}/start instead.
	return domain.BadRequest("to add an OAuth connection, redirect the user to /auth/{provider}/start", nil)
}

// RemoveConnection unlinks a provider, but never the last one: logins are
// OAuth-only, so that would lock the user out of their own account.
func (s *svc) RemoveConnection(ctx context.Context, userID pgtype.UUID, provider string) error {
	accounts, err := s.oauths.ListByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("RemoveConnection: list: %w", err)
	}
	others := 0
	for _, a := range accounts {
		if a.Provider != provider {
			others++
		}
	}
	if others == 0 {
		return domain.Conflict("can't remove your only login method").WithKind("last_provider")
	}
	if err := s.oauths.DeleteByUserAndProvider(ctx, userID, provider); err != nil {
		return fmt.Errorf("RemoveConnection: %w", err)
	}
	return nil
}

func (s *svc) DeleteAccount(ctx context.Context, userID pgtype.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("DeleteAccount: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	photoURL, err := s.deleteAccount(dbutil.WithTx(ctx, tx), userID)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("DeleteAccount: commit: %w", err)
	}
	s.deleteAvatar(ctx, userID, photoURL)
	return nil
}

// deleteAvatar removes the uploaded avatar file after the account is gone.
// The deletion is already committed, so a failure here is only logged.
func (s *svc) deleteAvatar(ctx context.Context, userID pgtype.UUID, photoURL string) {
	if photoURL == "" {
		return
	}
	if s.avatars == nil {
		slog.Warn("delete account: storage unavailable, avatar file kept", "user_id", userID, "photo_url", photoURL)
		return
	}
	key, ok := s.avatars.KeyForURL(photoURL, avatarPrefix)
	if !ok {
		return // not ours, e.g. a Google or Facebook profile photo
	}
	if err := s.avatars.DeleteObject(ctx, key); err != nil {
		slog.Error("delete account: delete avatar file", "error", err, "user_id", userID, "key", key)
	}
}

// deleteAccount does the database work of DeleteAccount; ctx carries the
// transaction. Games and comments are kept (games go back to draft);
// everything that identifies the person is removed (PDPA, Facebook data
// deletion). It returns the photo_url the user had, read before it is wiped.
func (s *svc) deleteAccount(ctx context.Context, userID pgtype.UUID) (string, error) {
	var photoURL string
	u, err := s.users.GetByID(ctx, userID)
	switch {
	case err == nil:
		photoURL = u.PhotoUrl.String
	case !errors.Is(err, pgx.ErrNoRows):
		return "", fmt.Errorf("DeleteAccount: get user: %w", err)
	}

	if err := s.sessions.DeleteAllForUser(ctx, userID); err != nil {
		return "", fmt.Errorf("DeleteAccount: delete sessions: %w", err)
	}

	if err := s.games.UnpublishAllForOwner(ctx, userID); err != nil {
		return "", fmt.Errorf("DeleteAccount: unpublish games: %w", err)
	}

	// Without the provider links, signing in again with the same Google /
	// Facebook / Discord account creates a fresh Hopbu account.
	if err := s.oauths.DeleteAllForUser(ctx, userID); err != nil {
		return "", fmt.Errorf("DeleteAccount: delete oauth accounts: %w", err)
	}

	if err := s.feedback.DetachUser(ctx, userID); err != nil {
		return "", fmt.Errorf("DeleteAccount: detach feedback: %w", err)
	}

	if err := s.users.Anonymize(ctx, userID, DeletedDisplayName); err != nil {
		return "", fmt.Errorf("DeleteAccount: anonymize user: %w", err)
	}
	return photoURL, nil
}

// userToDTO converts a sqlcgen.User to the shared UserResponse DTO.
func userToDTO(u sqlcgen.User) *userdto.UserResponse {
	var id [16]byte = u.ID.Bytes
	return &userdto.UserResponse{
		ID:            fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:]),
		Email:         u.Email,
		DisplayName:   u.DisplayName,
		Bio:           u.Bio.String,
		PhotoURL:      u.PhotoUrl.String,
		EmailVerified: u.EmailVerified,
		CreatedAt:     u.CreatedAt.Time,
	}
}

// supportedProviders is the fixed list of OAuth providers we expose on the
// settings page. Keeps the "Not connected" rows deterministic even when the
// user has no oauth_accounts row yet.
var supportedProviders = []string{"google", "facebook", "discord"}

func (s *svc) ListConnections(ctx context.Context, userID pgtype.UUID) ([]userdto.ConnectionListItem, error) {
	accounts, err := s.oauths.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ListConnections: %w", err)
	}
	linked := make(map[string]sqlcgen.OauthAccount, len(accounts))
	for _, a := range accounts {
		linked[a.Provider] = a
	}
	out := make([]userdto.ConnectionListItem, 0, len(supportedProviders))
	for _, p := range supportedProviders {
		item := userdto.ConnectionListItem{Provider: p}
		if a, ok := linked[p]; ok {
			item.Linked = true
			t := a.CreatedAt.Time
			item.LinkedAt = &t
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *svc) ListSessions(ctx context.Context, userID pgtype.UUID, currentSessionID string) (*userdto.SessionListResponse, error) {
	rows, err := s.sessions.ListForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ListSessions: %w", err)
	}
	items := make([]userdto.SessionListItem, 0, len(rows))
	for _, r := range rows {
		var ip string
		if r.IpAddress != nil {
			ip = r.IpAddress.String()
		}
		items = append(items, userdto.SessionListItem{
			ID:         r.ID,
			UserAgent:  r.UserAgent.String,
			IPAddress:  ip,
			CreatedAt:  r.CreatedAt.Time,
			LastUsedAt: r.LastUsedAt.Time,
			ExpiresAt:  r.ExpiresAt.Time,
			IsCurrent:  r.ID == currentSessionID,
		})
	}
	return &userdto.SessionListResponse{
		Count:            len(items),
		CurrentSessionID: currentSessionID,
		Sessions:         items,
	}, nil
}

func (s *svc) LogoutEverywhere(ctx context.Context, userID pgtype.UUID, currentSessionID string) error {
	if err := s.sessions.DeleteAllForUserExcept(ctx, userID, currentSessionID); err != nil {
		return fmt.Errorf("LogoutEverywhere: %w", err)
	}
	return nil
}

// SetAvatar saves an uploaded image URL as the user's photo.
func (s *svc) SetAvatar(ctx context.Context, userID pgtype.UUID, url string) (*userdto.UserResponse, error) {
	u, err := s.users.UpdatePhoto(ctx, sqlcgen.UpdateUserPhotoParams{ID: userID, PhotoUrl: pgtype.Text{String: url, Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("SetAvatar: %w", err)
	}
	return userToDTO(u), nil
}
