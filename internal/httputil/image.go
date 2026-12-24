package httputil

import (
	"fmt"
	"mime/multipart"
	"net/http"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
)

// MaxImageSize is the upload limit for banners, screenshots and avatars.
const MaxImageSize = 5 << 20

var allowedImageTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// ReadImage reads the multipart "file" field and checks its size and type.
// The caller must close the returned file.
func ReadImage(r *http.Request) (multipart.File, *multipart.FileHeader, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, MaxImageSize+64<<10)
	if err := r.ParseMultipartForm(MaxImageSize + 1024); err != nil {
		return nil, nil, domain.BadRequest(fmt.Sprintf("file exceeds %d MB limit or form is invalid", MaxImageSize>>20), err)
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return nil, nil, domain.BadRequest("missing file field", err)
	}
	if header.Size > MaxImageSize {
		file.Close()
		return nil, nil, domain.BadRequest(fmt.Sprintf("file exceeds %d MB limit", MaxImageSize>>20), nil)
	}
	if _, ok := allowedImageTypes[header.Header.Get("Content-Type")]; !ok {
		file.Close()
		return nil, nil, domain.BadRequest("unsupported file type; use jpeg, png, or webp", nil)
	}
	return file, header, nil
}
