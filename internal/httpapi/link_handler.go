package httpapi

import (
	"net/http"
	"strings"

	"github.com/example/linkhub/internal/model"
	"github.com/example/linkhub/internal/service"
	"github.com/example/linkhub/internal/validator"
)

type LinkHandler struct {
	svc     *service.LinkService
	maxBody int64
}

func NewLinkHandler(svc *service.LinkService, maxBody int64) *LinkHandler {
	return &LinkHandler{svc: svc, maxBody: maxBody}
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req validator.CreateLinkRequest
	if err := decodeJSON(w, r, &req, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	if errs := req.Validate(); errs.HasErrors() {
		writeValidationErrors(w, errs)
		return
	}
	link := req.ToLink()
	created, err := h.svc.Create(r.Context(), link)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *LinkHandler) Get(w http.ResponseWriter, r *http.Request) {
	code := pathSegment(r.URL.Path, 4)
	link, err := h.svc.GetByCode(r.Context(), code)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, link)
}

func (h *LinkHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	var req service.UpdateLinkRequest
	if err := decodeJSON(w, r, &req, h.maxBody); err != nil {
		writeError(w, err)
		return
	}
	updated, err := h.svc.Update(r.Context(), id, &req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *LinkHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	if err := h.svc.Deactivate(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *LinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathSegment(r.URL.Path, 4)
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *LinkHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := model.LinkFilter{
		Query: q.Get("q"),
		Code:  q.Get("code"),
	}
	if activeStr := q.Get("active"); activeStr != "" {
		active := activeStr == "true"
		filter.Active = &active
	}
	links, err := h.svc.List(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listEnvelope{Total: len(links), Items: links})
}

func (h *LinkHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Stats(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func pathSegment(path string, index int) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if index-1 < 0 || index-1 >= len(parts) {
		return ""
	}
	return strings.ToLower(parts[index-1])
}
