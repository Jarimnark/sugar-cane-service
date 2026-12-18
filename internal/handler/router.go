package handler

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	authhandler "github.com/Jarimnark/sugar-cane-service/internal/handler/auth"
	commenthandler "github.com/Jarimnark/sugar-cane-service/internal/handler/comment"
	devhandler "github.com/Jarimnark/sugar-cane-service/internal/handler/dev"
	feedbackhandler "github.com/Jarimnark/sugar-cane-service/internal/handler/feedback"
	gamehandler "github.com/Jarimnark/sugar-cane-service/internal/handler/game"
	listhandler "github.com/Jarimnark/sugar-cane-service/internal/handler/list"
	settinghandler "github.com/Jarimnark/sugar-cane-service/internal/handler/setting"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
)

func NewRouter(
	auth *authhandler.Handler,
	setting *settinghandler.Handler,
	games *gamehandler.Handler,
	list *listhandler.Handler,
	dev *devhandler.Handler,
	comments *commenthandler.Handler,
	feedback *feedbackhandler.Handler,
	sessions sessionrepo.Repository,
	mcp http.Handler, // nil = MCP endpoint disabled
) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(appmw.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", handleHealthz)

	// MCP (Model Context Protocol) endpoint for AI clients. Authenticated by
	// its own bearer token, not by session cookies. Public URL: /api/mcp.
	if mcp != nil {
		r.Handle("/mcp", mcp)
	}

	// Soft limits on writes (D32: guests can post comments, so spam is capped
	// by volume, never by content). Posting comments gets a tighter budget,
	// and so does the public feedback form (its own bucket).
	writes := appmw.NewRateLimiter(60, 20)
	commentPosts := appmw.NewRateLimiter(6, 3)
	feedbackPosts := appmw.NewRateLimiter(6, 3)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(writes.Limit(appmw.IsWrite))
		r.Use(commentPosts.Limit(isCommentPost))
		r.Use(feedbackPosts.Limit(isFeedbackPost))
		r.Group(func(r chi.Router) {
			r.Use(appmw.OptionalAuth(sessions))
			auth.MountPublic(r)
			games.MountPublic(r)
			comments.MountPublic(r)
			comments.MountAuthed(r)
			feedback.MountPublic(r)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmw.Auth(sessions))
			auth.MountAuthed(r)
			setting.MountAuthed(r)
			list.MountAuthed(r)
			dev.MountAuthed(r)
		})
	})

	return r
}

func isCommentPost(r *http.Request) bool {
	return r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/comments")
}

func isFeedbackPost(r *http.Request) bool {
	return r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/feedback")
}
