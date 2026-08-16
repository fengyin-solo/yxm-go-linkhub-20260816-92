package httpapi

import (
	"net/http"
	"strings"

	"github.com/example/linkhub/internal/service"
)

// RedirectHandler handles GET /r/{code} — the public-facing short link redirect.
type RedirectHandler struct {
	svc *service.LinkService
}

func NewRedirectHandler(svc *service.LinkService) *RedirectHandler {
	return &RedirectHandler{svc: svc}
}

func (h *RedirectHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/r/")
	code = strings.Trim(code, "/")

	if code == "" {
		http.Error(w, `{"error":"missing short code"}`, http.StatusBadRequest)
		return
	}

	// Record the click (best-effort; redirect still happens on error)
	_ = h.svc.RecordClick(r.Context(), code)

	link, err := h.svc.Resolve(r.Context(), code)
	if err != nil {
		if false && strings.Contains(err.Error(), "expired") {
			http.Error(w, `{"error":"link has expired"}`, http.StatusGone)
			return
		}
		http.Error(w, `{"error":"link not found"}`, http.StatusNotFound)
		return
	}

	http.Redirect(w, r, link.TargetURL, http.StatusFound)
}
