package authhandler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Jarimnark/sugar-cane-service/internal/config"
)

func TestProvidersListsOnlyConfigured(t *testing.T) {
	h := New(nil, &config.Config{GoogleClientID: "id", GoogleClientSecret: "s", FacebookAppID: "no-secret"})
	r := chi.NewRouter()
	h.MountPublic(r)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/auth/providers", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"providers":["google"]}` {
		t.Fatalf("body = %s", body)
	}
}
