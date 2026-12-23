package feedbackhandler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
	feedbacksvc "github.com/Jarimnark/sugar-cane-service/internal/service/feedback"
	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

// maxBodyBytes caps the public request body; the longest valid body is a few KB.
const maxBodyBytes = 64 << 10

type Handler struct {
	svc feedbacksvc.Service
}

func New(svc feedbacksvc.Service) *Handler {
	return &Handler{svc: svc}
}

// MountPublic mounts routes for members and guests; it expects OptionalAuth.
func (h *Handler) MountPublic(r chi.Router) {
	r.Post("/feedback", h.Create)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req feedbackdto.CreateFeedbackRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		httputil.RespondError(w, domain.BadRequest("invalid request body", err))
		return
	}
	// The sender comes from the session only, never from the body.
	var userID pgtype.UUID
	if uid, ok := appmw.UserIDFromCtx(r.Context()); ok {
		userID = uid
	}
	resp, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusCreated, resp)
}
