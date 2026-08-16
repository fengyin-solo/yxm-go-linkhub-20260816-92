package httpapi

import (
	"net/http"
	"strings"
)

type Router struct {
	links    *LinkHandler
	redirect *RedirectHandler
}

func NewRouter(links *LinkHandler, redirect *RedirectHandler) *Router {
	return &Router{links: links, redirect: redirect}
}

func (rt *Router) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", rt.healthz)
	mux.HandleFunc("/r/", rt.redirect.Redirect)
	mux.HandleFunc("/api/v1/links", rt.dispatchLinks)
	mux.HandleFunc("/api/v1/links/", rt.dispatchLinkItem)
	mux.HandleFunc("/api/v1/links/stats", rt.links.Stats)
	return mux
}

func (rt *Router) healthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) dispatchLinks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rt.links.List(w, r)
	case http.MethodPost:
		rt.links.Create(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (rt *Router) dispatchLinkItem(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/links/")
	rest = strings.Trim(rest, "/")

	if rest == "" {
		rt.dispatchLinks(w, r)
		return
	}
	segments := strings.Split(rest, "/")
	switch {
	case len(segments) == 1:
		switch r.Method {
		case http.MethodGet:
			rt.links.Get(w, r)
		case http.MethodPut:
			rt.links.Update(w, r)
		case http.MethodDelete:
			rt.links.Delete(w, r)
		default:
			methodNotAllowed(w)
		}
	case len(segments) == 2 && segments[1] == "deactivate":
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		rt.links.Deactivate(w, r)
	default:
		notFound(w)
	}
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
}

func notFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, apiError{Error: "not found"})
}
