package httputil

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the caller's IP. Requests reach the API through the web
// app's proxy and Caddy, so the first X-Forwarded-For entry is the browser.
// It can be spoofed; use it only for soft limits and view de-duplication.
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0]); ip != "" {
			return ip
		}
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// AnonymousViewerKey identifies a logged-out viewer without storing their IP.
func AnonymousViewerKey(r *http.Request) string {
	sum := sha256.Sum256([]byte(ClientIP(r) + "|" + r.UserAgent()))
	return "a:" + hex.EncodeToString(sum[:12])
}
