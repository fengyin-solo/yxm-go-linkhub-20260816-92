package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/linkhub/internal/config"
	"github.com/example/linkhub/internal/logger"
	"github.com/example/linkhub/internal/model"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Default()
	cfg.DataFile = ""
	cfg.AuthToken = ""
	cfg.RateLimit = 0
	log := logger.New(&bytes.Buffer{}, logger.LevelError)
	server, err := NewServer(cfg, log)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown(t.Context()) })
	return server.httpServer.Handler
}

func doJSON(t *testing.T, h http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, _ := json.Marshal(body)
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestCreateLink(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{
		"target_url":  "https://example.com",
		"description": "Example site",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)
	if link.ID == "" || link.Code == "" || link.TargetURL != "https://example.com" {
		t.Errorf("bad link: %+v", link)
	}
}

func TestCreateLinkInvalidURL(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "not-a-url"})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestCreateLinkWithCustomCode(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{
		"target_url": "https://example.com",
		"code":       "myalias",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)
	if link.Code != "myalias" {
		t.Errorf("Code = %q", link.Code)
	}
}

func TestGetLinkByCode(t *testing.T) {
	h := newTestServer(t)
	// Create first
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://example.com"})
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)

	// Get by code
	rec = doJSON(t, h, http.MethodGet, "/api/v1/links/"+link.Code, nil)
	if rec.Code != http.StatusOK {
		t.Errorf("get status = %d", rec.Code)
	}
}

func TestListLinks(t *testing.T) {
	h := newTestServer(t)
	doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://a.com"})
	doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://b.com"})
	rec := doJSON(t, h, http.MethodGet, "/api/v1/links", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d", rec.Code)
	}
	var env listEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if env.Total != 2 {
		t.Errorf("Total = %d", env.Total)
	}
}

func TestDeactivateLink(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://example.com"})
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)

	// Deactivate
	rec = doJSON(t, h, http.MethodPost, "/api/v1/links/"+link.ID+"/deactivate", nil)
	if rec.Code != http.StatusNoContent {
		t.Errorf("deactivate status = %d", rec.Code)
	}

	// Verify deactivated
	rec = doJSON(t, h, http.MethodGet, "/api/v1/links/"+link.Code, nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("get after deactivate status = %d, want 404", rec.Code)
	}
}

func TestRedirect(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://example.com/redirect"})
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)

	req := httptest.NewRequest(http.MethodGet, "/r/"+link.Code, nil)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusFound {
		t.Errorf("redirect status = %d, want 302", resp.Code)
	}
	if loc := resp.Header().Get("Location"); loc != "https://example.com/redirect" {
		t.Errorf("Location = %q", loc)
	}
}

func TestRedirectExpired(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{
		"target_url": "https://example.com",
		"expires_at": "2020-01-01T00:00:00Z",
	})
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)

	req := httptest.NewRequest(http.MethodGet, "/r/"+link.Code, nil)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusGone {
		t.Errorf("expired redirect status = %d, want 410", resp.Code)
	}
}

func TestStats(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://example.com"})
	var link model.Link
	_ = json.Unmarshal(rec.Body.Bytes(), &link)

	// Click it
	req := httptest.NewRequest(http.MethodGet, "/r/"+link.Code, nil)
	httptest.NewRecorder().Result()
	h.ServeHTTP(httptest.NewRecorder(), req)

	rec = doJSON(t, h, http.MethodGet, "/api/v1/links/stats", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status = %d", rec.Code)
	}
	var stats model.LinkStats
	_ = json.Unmarshal(rec.Body.Bytes(), &stats)
	if stats.TotalLinks != 1 {
		t.Errorf("TotalLinks = %d", stats.TotalLinks)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPatch, "/api/v1/links", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestNotFound(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodGet, "/api/v1/links/nonexistent", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestMalformedJSON(t *testing.T) {
	h := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/links", strings.NewReader("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}
