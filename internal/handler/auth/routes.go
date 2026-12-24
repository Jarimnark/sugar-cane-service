package authhandler

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
)

func (h *Handler) MountPublic(r chi.Router) {
	r.Get("/auth/providers", h.Providers)
	r.Get("/auth/{provider}/start", h.Start)
	r.Get("/auth/{provider}/callback", h.Callback)
}

func (h *Handler) MountAuthed(r chi.Router) {
	r.Get("/auth/me", h.Me)
	r.Post("/auth/logout", h.Logout)
}

const (
	stateCookie = "oauth_state"
	nextCookie  = "oauth_next"
	linkCookie  = "oauth_link"
)

// Providers lists the login providers this server is configured for, so the web only shows
// buttons that work.
func (h *Handler) Providers(w http.ResponseWriter, r *http.Request) {
	httputil.Respond(w, http.StatusOK, map[string][]string{"providers": h.cfg.OAuthProviders()})
}

// Start begins an OAuth flow. ?next=/path is where the browser lands after
// login. ?link=1 from a logged-in user connects the provider to that account
// instead of logging in.
func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		httputil.RespondError(w, domain.Internal(err))
		return
	}
	redirectURL, err := h.svc.OAuthStart(r.Context(), provider, hex.EncodeToString(b))
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	h.setFlowCookie(w, stateCookie, hex.EncodeToString(b))
	h.setFlowCookie(w, nextCookie, safeNext(r.URL.Query().Get("next")))
	if _, ok := appmw.UserIDFromCtx(r.Context()); ok && r.URL.Query().Get("link") == "1" {
		h.setFlowCookie(w, linkCookie, "1")
	} else {
		h.clearFlowCookie(w, linkCookie)
	}
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

// Callback finishes the flow and always redirects back to the web app; on
// failure it lands on /login?error=<code> so the UI can explain in Thai.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	next := "/"
	if c, err := r.Cookie(nextCookie); err == nil {
		next = safeNext(c.Value)
	}
	linking := false
	if c, err := r.Cookie(linkCookie); err == nil && c.Value == "1" {
		linking = true
	}
	state, err := r.Cookie(stateCookie)
	h.clearFlowCookie(w, stateCookie)
	h.clearFlowCookie(w, nextCookie)
	h.clearFlowCookie(w, linkCookie)
	if err != nil || state.Value == "" || state.Value != r.URL.Query().Get("state") {
		h.redirectError(w, r, "invalid_state")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		h.redirectError(w, r, "oauth_cancelled")
		return
	}

	if userID, ok := appmw.UserIDFromCtx(r.Context()); ok && linking {
		if err := h.svc.OAuthLink(r.Context(), userID, provider, code); err != nil {
			h.redirectAppError(w, r, err, "/settings")
			return
		}
		http.Redirect(w, r, h.cfg.FrontendURL+"/settings?connected="+url.QueryEscape(provider), http.StatusFound)
		return
	}

	out, err := h.svc.OAuthCallback(r.Context(), provider, code, httputil.ClientIP(r), r.UserAgent())
	if err != nil {
		h.redirectAppError(w, r, err, "/login")
		return
	}
	h.setSessionCookie(w, out.SessionID, out.ExpiresAt)
	if out.IsNew {
		http.Redirect(w, r, h.cfg.FrontendURL+"/first-time?next="+url.QueryEscape(next), http.StatusFound)
		return
	}
	http.Redirect(w, r, h.cfg.FrontendURL+next, http.StatusFound)
}

func (h *Handler) setFlowCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: 300,
		HttpOnly: true, Secure: h.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearFlowCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1})
}

func (h *Handler) redirectError(w http.ResponseWriter, r *http.Request, code string) {
	http.Redirect(w, r, h.cfg.FrontendURL+"/login?error="+url.QueryEscape(code), http.StatusFound)
}

func (h *Handler) redirectAppError(w http.ResponseWriter, r *http.Request, err error, page string) {
	code := "internal"
	if ae, ok := domain.AsAppError(err); ok {
		code = ae.KindOrDefault()
	}
	slog.Warn("oauth callback failed", "error", err, "code", code)
	http.Redirect(w, r, h.cfg.FrontendURL+page+"?error="+url.QueryEscape(code), http.StatusFound)
}

// safeNext only allows same-site paths, so ?next can't send users elsewhere.
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") || strings.ContainsAny(next, "\r\n") {
		return "/"
	}
	return next
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromCtx(r.Context())
	if !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	resp, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	httputil.Respond(w, http.StatusOK, resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(appmw.SessionCookieName)
	if err != nil {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	if err := h.svc.Logout(r.Context(), cookie.Value); err != nil {
		httputil.RespondError(w, err)
		return
	}
	h.clearSessionCookie(w)
	httputil.Respond(w, http.StatusNoContent, nil)
}
