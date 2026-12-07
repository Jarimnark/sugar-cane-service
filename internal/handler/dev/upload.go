package devhandler

import (
	"net/http"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/httputil"
	appmw "github.com/Jarimnark/sugar-cane-service/internal/middleware"
)

const (
	screenshotPrefix = "screenshots"
	bannerPrefix     = "banners"
)

// UploadScreenshot handles POST /me/game/screenshot?kind=banner|screenshot.
// Both media kinds share httputil.ReadImage limits (5 MB, jpeg|png|webp). Banner kind
// writes to the banners/ S3 prefix; screenshot kind to screenshots/.
func (h *Handler) UploadScreenshot(w http.ResponseWriter, r *http.Request) {
	if _, ok := appmw.UserIDFromCtx(r.Context()); !ok {
		httputil.RespondError(w, domain.Unauthorized("not authenticated"))
		return
	}
	if h.storage == nil {
		httputil.RespondError(w, domain.ServiceUnavailable("file uploads are not configured on this environment"))
		return
	}

	kind := r.URL.Query().Get("kind")
	prefix := screenshotPrefix
	switch kind {
	case "", "screenshot":
		prefix = screenshotPrefix
	case "banner":
		prefix = bannerPrefix
	default:
		httputil.RespondError(w, domain.BadRequest("invalid kind; use banner or screenshot", nil))
		return
	}

	file, header, err := httputil.ReadImage(r)
	if err != nil {
		httputil.RespondError(w, err)
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	url, err := h.storage.PutObject(r.Context(), prefix, file, header.Size, contentType)
	if err != nil {
		httputil.RespondError(w, domain.Internal(err))
		return
	}

	httputil.Respond(w, http.StatusOK, map[string]string{"url": url})
}
