package commenthandler

import (
	"encoding/json"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	"net/http"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	commentsvc "github.com/Jarimnark/sugar-cane-service/internal/service/comment"
)

var validate = httputil.NewValidator()

type Handler struct {
	svc commentsvc.Service
}

func New(svc commentsvc.Service) *Handler {
	return &Handler{svc: svc}
}

func decode[T any](r *http.Request) (T, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return v, domain.BadRequest("invalid request body", err)
	}
	if err := validate.Struct(v); err != nil {
		return v, httputil.ValidationError(err)
	}
	return v, nil
}
