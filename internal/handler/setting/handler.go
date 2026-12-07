package settinghandler

import (
	"encoding/json"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	"net/http"

	"github.com/Jarimnark/sugar-cane-service/internal/config"
	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	settingsvc "github.com/Jarimnark/sugar-cane-service/internal/service/setting"
	"github.com/Jarimnark/sugar-cane-service/internal/storage"
)

var validate = httputil.NewValidator()

type Handler struct {
	svc     settingsvc.Service
	storage *storage.Client
	cfg     *config.Config
}

func New(svc settingsvc.Service, storage *storage.Client, cfg *config.Config) *Handler {
	return &Handler{svc: svc, storage: storage, cfg: cfg}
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
