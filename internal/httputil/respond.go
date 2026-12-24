package httputil

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
)

// ErrorBody is the JSON shape of every error response.
type ErrorBody struct {
	Error  string   `json:"error"`
	Code   string   `json:"code"`
	Fields []string `json:"fields,omitempty"`
}

func Respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		if err := json.NewEncoder(w).Encode(body); err != nil {
			slog.Error("encode response", "error", err)
		}
	}
}

func RespondError(w http.ResponseWriter, err error) {
	if ae, ok := domain.AsAppError(err); ok {
		if ae.Err != nil {
			slog.Error("app error", "error", ae.Err, "message", ae.Message)
		}
		Respond(w, ae.Code, ErrorBody{Error: ae.Message, Code: ae.KindOrDefault(), Fields: ae.Fields})
		return
	}
	slog.Error("unexpected error", "error", err)
	Respond(w, http.StatusInternalServerError, ErrorBody{Error: "internal server error", Code: "internal"})
}
