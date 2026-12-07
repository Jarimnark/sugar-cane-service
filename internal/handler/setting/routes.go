package settinghandler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
	userdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/user"
)

func (h *Handler) MountAuthed(r chi.Router) {
	r.Post("/me/profile", h.CreateProfile)
	r.Patch("/me", h.UpdateMe)
	r.Get("/me/connections", h.ListConnections)
	r.Post("/me/connection/{provider}", h.AddConnection)
	r.Delete("/me/connection/{provider}", h.RemoveConnection)
	r.Get("/me/sessions", h.ListSessions)
	r.Delete("/me/sessions", h.LogoutEverywhere)
	r.Delete("/me", h.DeleteAccount)
	r.Post("/me/avatar", h.UploadAvatar)
}

func (h *Handler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	req, err := decode[userdto.UpdateProfileRequest](r)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	resp, err := h.svc.CreateProfile(r.Context(), userID, req)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusCreated, resp)
}

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	req, err := decode[userdto.UpdateProfileRequest](r)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	resp, err := h.svc.UpdateMe(r.Context(), userID, req)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusOK, resp)
}

func (h *Handler) AddConnection(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	provider := chi.URLParam(r, "provider")
	if err := h.svc.AddConnection(r.Context(), userID, provider); err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusNoContent, nil)
}

func (h *Handler) RemoveConnection(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	provider := chi.URLParam(r, "provider")
	if err := h.svc.RemoveConnection(r.Context(), userID, provider); err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusNoContent, nil)
}

func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	if err := h.svc.DeleteAccount(r.Context(), userID); err != nil {
		httputil.RespondError(w, err)
		return
	}
	// The sessions are gone; drop this browser's cookie too.
	http.SetCookie(w, &http.Cookie{
		Name:     appmw.SessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	httputil.Respond(w, http.StatusNoContent, nil)
}

func (h *Handler) ListConnections(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	items, err := h.svc.ListConnections(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusOK, items)
}

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	session, ok := appmw.SessionFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	resp, err := h.svc.ListSessions(r.Context(), session.UserID, session.ID)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusOK, resp)
}

func (h *Handler) LogoutEverywhere(w http.ResponseWriter, r *http.Request) {
	session, ok := appmw.SessionFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	if err := h.svc.LogoutEverywhere(r.Context(), session.UserID, session.ID); err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusNoContent, nil)
}

// UploadAvatar handles POST /me/avatar (multipart "file"): stores the image and sets it as the photo.
func (h *Handler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	if h.storage == nil {
		httputil.RespondError(w, domain.ServiceUnavailable("file uploads are not configured on this environment"))
		return
	}
	file, header, err := httputil.ReadImage(r)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	defer file.Close()
	url, err := h.storage.PutObject(r.Context(), "avatars", file, header.Size, header.Header.Get("Content-Type"))
	if err != nil {
		httputil.RespondError(w, domain.Internal(err))
		return
	}
	resp, err := h.svc.SetAvatar(r.Context(), userID, url)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusOK, resp)
}
