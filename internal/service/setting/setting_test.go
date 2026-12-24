package settingsvc_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	feedbackrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/feedback"
	gamerepo "github.com/Jarimnark/sugar-cane-service/internal/repository/game"
	oauthrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/oauth"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
	userrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/user"
	settingsvc "github.com/Jarimnark/sugar-cane-service/internal/service/setting"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	userdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/user"
)

// ---------------------------------------------------------------------------
// Minimal in-memory fakes (implement only what the tests need)
// ---------------------------------------------------------------------------

// fakeUserRepo implements userrepo.Repository.
type fakeUserRepo struct {
	updateProfileFn func(ctx context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error)
	anonymizeFn     func(ctx context.Context, id pgtype.UUID, displayName string) error
	getByIDFn       func(ctx context.Context, id pgtype.UUID) (sqlcgen.User, error)
}

func (f *fakeUserRepo) Create(_ context.Context, _ sqlcgen.CreateUserParams) (sqlcgen.User, error) {
	panic("not needed in setting tests")
}
func (f *fakeUserRepo) GetByID(ctx context.Context, id pgtype.UUID) (sqlcgen.User, error) {
	return f.getByIDFn(ctx, id)
}
func (f *fakeUserRepo) GetByEmail(_ context.Context, _ string) (sqlcgen.User, error) {
	panic("not needed in setting tests")
}
func (f *fakeUserRepo) UpdateProfile(ctx context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
	return f.updateProfileFn(ctx, params)
}
func (f *fakeUserRepo) UpdatePhoto(_ context.Context, _ sqlcgen.UpdateUserPhotoParams) (sqlcgen.User, error) {
	panic("not needed in setting tests")
}
func (f *fakeUserRepo) VerifyEmail(_ context.Context, _ pgtype.UUID) error {
	panic("not needed in setting tests")
}
func (f *fakeUserRepo) Anonymize(ctx context.Context, id pgtype.UUID, displayName string) error {
	return f.anonymizeFn(ctx, id, displayName)
}

var _ userrepo.Repository = (*fakeUserRepo)(nil)

// fakeOAuthRepo implements oauthrepo.Repository.
type fakeOAuthRepo struct {
	deleteByUserAndProviderFn func(ctx context.Context, userID pgtype.UUID, provider string) error
	deleteAllForUserFn        func(ctx context.Context, userID pgtype.UUID) error
	linked                    []string
}

func (f *fakeOAuthRepo) DeleteAllForUser(ctx context.Context, userID pgtype.UUID) error {
	return f.deleteAllForUserFn(ctx, userID)
}

func (f *fakeOAuthRepo) GetByProvider(_ context.Context, _, _ string) (sqlcgen.OauthAccount, error) {
	panic("not needed in setting tests")
}
func (f *fakeOAuthRepo) Create(_ context.Context, _ pgtype.UUID, _, _ string) (sqlcgen.OauthAccount, error) {
	panic("not needed in setting tests")
}
func (f *fakeOAuthRepo) DeleteByUserAndProvider(ctx context.Context, userID pgtype.UUID, provider string) error {
	return f.deleteByUserAndProviderFn(ctx, userID, provider)
}
func (f *fakeOAuthRepo) ListByUser(_ context.Context, _ pgtype.UUID) ([]sqlcgen.OauthAccount, error) {
	out := make([]sqlcgen.OauthAccount, 0, len(f.linked))
	for _, p := range f.linked {
		out = append(out, sqlcgen.OauthAccount{Provider: p})
	}
	return out, nil
}

var _ oauthrepo.Repository = (*fakeOAuthRepo)(nil)

// fakeSessionRepo implements sessionrepo.Repository.
type fakeSessionRepo struct {
	deleteAllForUserFn func(ctx context.Context, userID pgtype.UUID) error
}

func (f *fakeSessionRepo) Create(_ context.Context, _ sqlcgen.CreateSessionParams) (sqlcgen.Session, error) {
	panic("not needed in setting tests")
}
func (f *fakeSessionRepo) Get(_ context.Context, _ string) (sqlcgen.Session, error) {
	panic("not needed in setting tests")
}
func (f *fakeSessionRepo) Touch(_ context.Context, _ string) error {
	panic("not needed in setting tests")
}
func (f *fakeSessionRepo) Delete(_ context.Context, _ string) error {
	panic("not needed in setting tests")
}
func (f *fakeSessionRepo) DeleteAllForUser(ctx context.Context, userID pgtype.UUID) error {
	return f.deleteAllForUserFn(ctx, userID)
}
func (f *fakeSessionRepo) ListForUser(_ context.Context, _ pgtype.UUID) ([]sqlcgen.Session, error) {
	panic("not needed in setting tests")
}
func (f *fakeSessionRepo) DeleteAllForUserExcept(_ context.Context, _ pgtype.UUID, _ string) error {
	panic("not needed in setting tests")
}

var _ sessionrepo.Repository = (*fakeSessionRepo)(nil)

// fakeFeedbackRepo implements feedbackrepo.Repository.
type fakeFeedbackRepo struct {
	detachUserFn func(ctx context.Context, userID pgtype.UUID) error
}

func (f *fakeFeedbackRepo) Insert(context.Context, sqlcgen.InsertFeedbackParams) (pgtype.UUID, error) {
	panic("not needed in setting tests")
}
func (f *fakeFeedbackRepo) List(context.Context, string, int32) ([]sqlcgen.ListFeedbackRow, error) {
	panic("not needed in setting tests")
}
func (f *fakeFeedbackRepo) DetachUser(ctx context.Context, userID pgtype.UUID) error {
	return f.detachUserFn(ctx, userID)
}

var _ feedbackrepo.Repository = (*fakeFeedbackRepo)(nil)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func testUserID() pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan("11111111-1111-1111-1111-111111111111")
	return id
}

func stubUser(displayName, bio string) sqlcgen.User {
	return sqlcgen.User{
		ID:            testUserID(),
		Email:         "test@example.com",
		DisplayName:   displayName,
		Bio:           pgtype.Text{String: bio, Valid: bio != ""},
		EmailVerified: true,
		CreatedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

// stubGameRepo is a no-op gamerepo used by setting tests; only UpdateDevForOwner
// is ever invoked.
type stubGameRepo struct{}

func (stubGameRepo) Create(context.Context, sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetByID(context.Context, pgtype.UUID) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetBySlug(context.Context, string) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) ListPublished(context.Context) ([]sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) ListByOwner(context.Context, pgtype.UUID) ([]sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) Update(context.Context, sqlcgen.UpdateGameParams) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) Publish(context.Context, sqlcgen.PublishGameParams) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) Delete(context.Context, sqlcgen.DeleteGameParams) error {
	panic("not needed in setting tests")
}
func (stubGameRepo) Unpublish(context.Context, sqlcgen.UnpublishGameParams) (sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) OwnerGenres(context.Context, pgtype.UUID) ([]sqlcgen.ListOwnerGameGenresRow, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetRelated(context.Context, pgtype.UUID, []string) ([]sqlcgen.Game, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) IncrementVisitCount(context.Context, pgtype.UUID) error {
	panic("not needed in setting tests")
}
func (stubGameRepo) UpsertGenres(context.Context, pgtype.UUID, []pgtype.UUID) error {
	panic("not needed in setting tests")
}
func (stubGameRepo) UpsertPlatforms(context.Context, pgtype.UUID, []pgtype.UUID) error {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetGenres(context.Context, pgtype.UUID) ([]sqlcgen.GetGameGenresRow, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetPlatforms(context.Context, pgtype.UUID) ([]sqlcgen.GetGamePlatformsRow, error) {
	panic("not needed in setting tests")
}
func (stubGameRepo) UpdateDevForOwner(_ context.Context, _ pgtype.UUID, _ pgtype.Text) error {
	return nil
}
func (stubGameRepo) UpsertPlayStyles(context.Context, pgtype.UUID, []pgtype.UUID) error {
	panic("not needed in setting tests")
}
func (stubGameRepo) GetPlayStyles(context.Context, pgtype.UUID) ([]sqlcgen.GetGamePlayStylesRow, error) {
	panic("not needed in setting tests")
}

var _ gamerepo.Repository = stubGameRepo{}

// newSvc builds a setting service with the provided fakes and nil pool.
// Tests that exercise DeleteAccount must provide their own pool — see TestDeleteAccount.
func newSvc(users userrepo.Repository, oauths oauthrepo.Repository, sessions sessionrepo.Repository) settingsvc.Service {
	return settingsvc.New(users, stubGameRepo{}, oauths, sessions, &fakeFeedbackRepo{}, nil, nil)
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestCreateProfile_DelegatesToUpdateMe(t *testing.T) {
	called := false
	users := &fakeUserRepo{
		updateProfileFn: func(_ context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
			called = true
			return stubUser(params.DisplayName, params.Bio.String), nil
		},
	}

	svc := newSvc(users, nil, nil)
	resp, err := svc.CreateProfile(context.Background(), testUserID(), userdto.UpdateProfileRequest{
		DisplayName: "Alice",
		Bio:         "Hello world",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("UpdateProfile was not called")
	}
	if resp.DisplayName != "Alice" {
		t.Errorf("want DisplayName=Alice, got %q", resp.DisplayName)
	}
}

func TestUpdateMe_Success(t *testing.T) {
	users := &fakeUserRepo{
		updateProfileFn: func(_ context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
			return stubUser(params.DisplayName, params.Bio.String), nil
		},
	}

	svc := newSvc(users, nil, nil)
	resp, err := svc.UpdateMe(context.Background(), testUserID(), userdto.UpdateProfileRequest{
		DisplayName: "Bob",
		Bio:         "I make games",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.DisplayName != "Bob" {
		t.Errorf("want DisplayName=Bob, got %q", resp.DisplayName)
	}
	if resp.Bio != "I make games" {
		t.Errorf("want Bio='I make games', got %q", resp.Bio)
	}
}

func TestUpdateMe_EmptyBio_ValidField(t *testing.T) {
	users := &fakeUserRepo{
		updateProfileFn: func(_ context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
			// Bio should NOT be marked valid when empty.
			if params.Bio.Valid {
				return sqlcgen.User{}, fmt.Errorf("Bio.Valid should be false for empty bio")
			}
			return stubUser(params.DisplayName, ""), nil
		},
	}

	svc := newSvc(users, nil, nil)
	_, err := svc.UpdateMe(context.Background(), testUserID(), userdto.UpdateProfileRequest{
		DisplayName: "Carol",
		Bio:         "",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateMe_RepoError_WrapsError(t *testing.T) {
	repoErr := errors.New("db failure")
	users := &fakeUserRepo{
		updateProfileFn: func(_ context.Context, _ sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
			return sqlcgen.User{}, repoErr
		},
	}

	svc := newSvc(users, nil, nil)
	_, err := svc.UpdateMe(context.Background(), testUserID(), userdto.UpdateProfileRequest{DisplayName: "Dave"})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, repoErr) {
		t.Errorf("want wrapped repoErr, got %v", err)
	}
}

func TestAddConnection_ReturnsBadRequest(t *testing.T) {
	svc := newSvc(nil, nil, nil)
	err := svc.AddConnection(context.Background(), testUserID(), "google")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	ae, ok := domain.AsAppError(err)
	if !ok {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if ae.Code != 400 {
		t.Errorf("want HTTP 400, got %d", ae.Code)
	}
}

func TestRemoveConnection_Success(t *testing.T) {
	var capturedProvider string
	oauths := &fakeOAuthRepo{
		deleteByUserAndProviderFn: func(_ context.Context, _ pgtype.UUID, provider string) error {
			capturedProvider = provider
			return nil
		},
		linked: []string{"google", "discord"},
	}

	svc := newSvc(nil, oauths, nil)
	err := svc.RemoveConnection(context.Background(), testUserID(), "discord")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedProvider != "discord" {
		t.Errorf("want provider=discord, got %q", capturedProvider)
	}
}

func TestRemoveConnection_RepoError_WrapsError(t *testing.T) {
	repoErr := errors.New("not found")
	oauths := &fakeOAuthRepo{
		deleteByUserAndProviderFn: func(_ context.Context, _ pgtype.UUID, _ string) error {
			return repoErr
		},
		linked: []string{"google", "facebook"},
	}

	svc := newSvc(nil, oauths, nil)
	err := svc.RemoveConnection(context.Background(), testUserID(), "google")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, repoErr) {
		t.Errorf("want wrapped repoErr, got %v", err)
	}
}

func TestRemoveConnection_RefusesLastProvider(t *testing.T) {
	oauths := &fakeOAuthRepo{
		deleteByUserAndProviderFn: func(context.Context, pgtype.UUID, string) error {
			t.Fatal("must not delete the last provider")
			return nil
		},
		linked: []string{"google"},
	}
	err := newSvc(nil, oauths, nil).RemoveConnection(context.Background(), testUserID(), "google")
	ae, ok := domain.AsAppError(err)
	if !ok || ae.Code != 409 || ae.KindOrDefault() != "last_provider" {
		t.Fatalf("want 409 last_provider, got %v", err)
	}
}

func (stubGameRepo) UnpublishAllForOwner(context.Context, pgtype.UUID) error { return nil }

// fakeAvatars implements settingsvc.AvatarStore: our URLs start with ours/.
type fakeAvatars struct {
	deleted []string
	err     error
}

func (f *fakeAvatars) KeyForURL(rawURL, prefix string) (string, bool) {
	key, ok := strings.CutPrefix(rawURL, "http://media/hopbu/")
	return key, ok && strings.HasPrefix(key, prefix+"/")
}
func (f *fakeAvatars) DeleteObject(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return f.err
}

var _ settingsvc.AvatarStore = (*fakeAvatars)(nil)

// deleteAccountFakes records which DeleteAccount steps ran, in order.
func deleteAccountFakes(t *testing.T, failAt, photoURL string, avatars settingsvc.AvatarStore) (settingsvc.Service, *[]string) {
	t.Helper()
	uid := testUserID()
	var steps []string
	step := func(name string, got pgtype.UUID) error {
		if got != uid {
			t.Errorf("%s: user = %v, want %v", name, got, uid)
		}
		steps = append(steps, name)
		if name == failAt {
			return errors.New(name + " failed")
		}
		return nil
	}
	users := &fakeUserRepo{
		getByIDFn: func(_ context.Context, id pgtype.UUID) (sqlcgen.User, error) {
			return sqlcgen.User{ID: id, PhotoUrl: pgtype.Text{String: photoURL, Valid: photoURL != ""}}, step("read", id)
		},
		anonymizeFn: func(_ context.Context, id pgtype.UUID, name string) error {
			if name != "บัญชีที่ลบแล้ว" {
				t.Errorf("anonymized display name = %q", name)
			}
			return step("anonymize", id)
		},
	}
	oauths := &fakeOAuthRepo{deleteAllForUserFn: func(_ context.Context, id pgtype.UUID) error { return step("oauth", id) }}
	sessions := &fakeSessionRepo{deleteAllForUserFn: func(_ context.Context, id pgtype.UUID) error { return step("sessions", id) }}
	feedback := &fakeFeedbackRepo{detachUserFn: func(_ context.Context, id pgtype.UUID) error { return step("feedback", id) }}
	return settingsvc.New(users, stubGameRepo{}, oauths, sessions, feedback, avatars, nil), &steps
}

func TestDeleteAccount_RemovesPersonalData(t *testing.T) {
	svc, steps := deleteAccountFakes(t, "", "", nil)
	if err := settingsvc.DeleteAccountSteps(svc, context.Background(), testUserID()); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(*steps); got != "[read sessions oauth feedback anonymize]" {
		t.Errorf("steps = %s", got)
	}
}

func TestDeleteAccount_StopsAtFirstError(t *testing.T) {
	avatars := &fakeAvatars{}
	svc, steps := deleteAccountFakes(t, "oauth", "http://media/hopbu/avatars/a.webp", avatars)
	err := settingsvc.DeleteAccountSteps(svc, context.Background(), testUserID())
	if err == nil || !strings.Contains(err.Error(), "delete oauth accounts") {
		t.Fatalf("err = %v", err)
	}
	if got := fmt.Sprint(*steps); got != "[read sessions oauth]" {
		t.Errorf("steps after failure = %s (nothing may run after a failed step)", got)
	}
	if len(avatars.deleted) != 0 {
		t.Errorf("avatar deleted although the account was not: %v", avatars.deleted)
	}
}

func TestDeleteAccount_DeletesOnlyOurAvatar(t *testing.T) {
	cases := []struct {
		name, photo string
		want        []string
		storeErr    error
	}{
		{"uploaded avatar", "http://media/hopbu/avatars/a.webp", []string{"avatars/a.webp"}, nil},
		{"google photo", "https://lh3.googleusercontent.com/a/xyz", nil, nil},
		{"facebook photo", "https://platform-lookaside.fbsbx.com/x.jpg", nil, nil},
		{"our bucket, not an avatar", "http://media/hopbu/banners/b.webp", nil, nil},
		{"no photo", "", nil, nil},
		{"storage error is only logged", "http://media/hopbu/avatars/a.webp", []string{"avatars/a.webp"}, errors.New("s3 down")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			avatars := &fakeAvatars{err: tc.storeErr}
			svc, _ := deleteAccountFakes(t, "", tc.photo, avatars)
			if err := settingsvc.DeleteAccountSteps(svc, context.Background(), testUserID()); err != nil {
				t.Fatalf("delete must not fail: %v", err)
			}
			if fmt.Sprint(avatars.deleted) != fmt.Sprint(tc.want) {
				t.Errorf("deleted = %v, want %v", avatars.deleted, tc.want)
			}
		})
	}

	// Storage down at startup: nothing to call, account still deleted.
	svc, _ := deleteAccountFakes(t, "", "http://media/hopbu/avatars/a.webp", nil)
	if err := settingsvc.DeleteAccountSteps(svc, context.Background(), testUserID()); err != nil {
		t.Fatal(err)
	}
}
