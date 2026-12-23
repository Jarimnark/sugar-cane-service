package settingsvc_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	feedbackrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/feedback"
	gamerepo "github.com/Jarimnark/sugar-cane-service/internal/repository/game"
	oauthrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/oauth"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
	userrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/user"
	settingsvc "github.com/Jarimnark/sugar-cane-service/internal/service/setting"
	usersvc "github.com/Jarimnark/sugar-cane-service/internal/service/user"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

// TestDeleteAccount_DB runs DeleteAccount against a real, migrated Postgres.
// Set TEST_DATABASE_URL to a throwaway database to run it; it writes rows.
func TestDeleteAccount_DB(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := sqlcgen.New(pool)
	users, oauths, sessions := userrepo.New(q), oauthrepo.New(q), sessionrepo.New(q)
	feedback := feedbackrepo.New(q)
	accounts := usersvc.New(users, sessions, oauths, pool)
	settings := settingsvc.New(users, gamerepo.New(q), oauths, sessions, feedback, nil, pool)

	// Sign up with Google, set a photo and bio, send feedback.
	pid := fmt.Sprintf("g-%d", time.Now().UnixNano())
	email := pid + "@example.com"
	first, err := accounts.LoginWithOAuth(ctx, "google", pid, email, "Somchai", "http://media/avatars/a.webp", "127.0.0.1", "test")
	if err != nil || !first.IsNew {
		t.Fatalf("sign up: %+v %v", first, err)
	}
	var uid pgtype.UUID
	_ = uid.Scan(first.User.ID)
	if _, err := users.UpdateProfile(ctx, sqlcgen.UpdateUserProfileParams{ID: uid, DisplayName: "Somchai", Bio: pgtype.Text{String: "hi", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := feedback.Insert(ctx, sqlcgen.InsertFeedbackParams{Kind: "idea", Message: "x", UserID: uid}); err != nil {
		t.Fatal(err)
	}

	if err := settings.DeleteAccount(ctx, uid); err != nil {
		t.Fatal(err)
	}

	// Test-only read of the soft-deleted row (app queries hide deleted users).
	var gotEmail, gotName string
	var bio, photo, pw pgtype.Text
	var verified, deleted bool
	err = pool.QueryRow(ctx, `SELECT email, display_name, bio, photo_url, password_hash, email_verified, deleted_at IS NOT NULL FROM users WHERE id = $1`, uid).
		Scan(&gotEmail, &gotName, &bio, &photo, &pw, &verified, &deleted)
	if err != nil {
		t.Fatal(err)
	}
	if gotEmail != "deleted+"+first.User.ID+"@invalid" || gotName != "บัญชีที่ลบแล้ว" || bio.Valid || photo.Valid || pw.Valid || verified || !deleted {
		t.Errorf("user not anonymized: %q %q bio=%v photo=%v verified=%v deleted=%v", gotEmail, gotName, bio, photo, verified, deleted)
	}
	if links, err := oauths.ListByUser(ctx, uid); err != nil || len(links) != 0 {
		t.Errorf("oauth rows left: %v %v", links, err)
	}
	var linkedFeedback int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM feedback WHERE user_id = $1`, uid).Scan(&linkedFeedback); err != nil || linkedFeedback != 0 {
		t.Errorf("feedback still linked: %d %v", linkedFeedback, err)
	}

	// Signing in again with the same Google account makes a fresh account.
	again, err := accounts.LoginWithOAuth(ctx, "google", pid, email, "Somchai", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("re-login: %v", err)
	}
	if !again.IsNew || again.User.ID == first.User.ID || again.User.Email != email {
		t.Errorf("re-login should create a new account: new=%v id=%s (old %s) email=%s", again.IsNew, again.User.ID, first.User.ID, again.User.Email)
	}
}
