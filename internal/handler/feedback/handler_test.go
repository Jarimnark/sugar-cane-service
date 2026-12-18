package feedbackhandler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	feedbackhandler "github.com/Jarimnark/sugar-cane-service/internal/handler/feedback"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
	feedbacksvc "github.com/Jarimnark/sugar-cane-service/internal/service/feedback"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type fakeRepo struct{ got []sqlcgen.InsertFeedbackParams }

func (f *fakeRepo) Insert(_ context.Context, arg sqlcgen.InsertFeedbackParams) (pgtype.UUID, error) {
	f.got = append(f.got, arg)
	return pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, nil
}

func (f *fakeRepo) List(context.Context, string, int32) ([]sqlcgen.ListFeedbackRow, error) {
	return nil, nil
}

func (f *fakeRepo) DetachUser(context.Context, pgtype.UUID) error { return nil }

// fakeSessions knows one session, "good".
type fakeSessions struct{ sessionrepo.Repository }

var sessionUser = pgtype.UUID{Bytes: [16]byte{7, 7, 7}, Valid: true}

func (fakeSessions) Get(_ context.Context, id string) (sqlcgen.Session, error) {
	if id != "good" {
		return sqlcgen.Session{}, errors.New("no session")
	}
	return sqlcgen.Session{ID: id, UserID: sessionUser}, nil
}

func newServer(repo *fakeRepo) http.Handler {
	r := chi.NewRouter()
	r.Use(appmw.OptionalAuth(fakeSessions{}))
	feedbackhandler.New(feedbacksvc.New(repo)).MountPublic(r)
	return r
}

func post(h http.Handler, body, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/feedback", strings.NewReader(body))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: appmw.SessionCookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestCreateFeedback(t *testing.T) {
	repo := &fakeRepo{}
	h := newServer(repo)

	// Guest; a user_id in the body is ignored.
	w := post(h, `{"kind":"idea","message":" hi ","user_id":"07070700-0000-0000-0000-000000000000"}`, "")
	if w.Code != http.StatusCreated || strings.TrimSpace(w.Body.String()) != `{"id":"01000000-0000-0000-0000-000000000000"}` {
		t.Fatalf("guest: %d %s", w.Code, w.Body)
	}
	if repo.got[0].UserID.Valid || repo.got[0].Message != "hi" {
		t.Errorf("guest row = %+v", repo.got[0])
	}

	// Member: user comes from the session cookie.
	if w := post(h, `{"kind":"listing","message":"list Tide","contact":"a@b.c"}`, "good"); w.Code != http.StatusCreated {
		t.Fatalf("member: %d %s", w.Code, w.Body)
	}
	if repo.got[1].UserID != sessionUser {
		t.Errorf("member row user = %v", repo.got[1].UserID)
	}

	// Validation error shape.
	w = post(h, `{"kind":"listing","message":"list Tide"}`, "")
	var e struct {
		Error  string   `json:"error"`
		Code   string   `json:"code"`
		Fields []string `json:"fields"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if w.Code != http.StatusBadRequest || e.Code != "required" || len(e.Fields) != 1 || e.Fields[0] != "contact" {
		t.Errorf("validation: %d %s", w.Code, w.Body)
	}

	if w := post(h, `not json`, ""); w.Code != http.StatusBadRequest {
		t.Errorf("bad json: %d", w.Code)
	}
	if len(repo.got) != 2 {
		t.Errorf("rows = %d, want 2", len(repo.got))
	}
}
