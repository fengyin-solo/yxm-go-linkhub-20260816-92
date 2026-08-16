package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/example/linkhub/internal/model"
)

func TestCustomCodeCasePreservedAcrossAPI(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{
		"target_url":  "https://example.com/case",
		"code":        "VipCase9",
		"description": "Case sensitive launch alias",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	var created model.Link
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if created.Code != "VipCase9" {
		t.Fatalf("created code = %q, want VipCase9", created.Code)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/v1/links/VipCase9", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("exact-case lookup status = %d body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, h, http.MethodGet, "/api/v1/links/vipcase9", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("lowercase lookup status = %d, want 404", rec.Code)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/v1/links?code=VipCase9", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d", rec.Code)
	}
	var env listEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if env.Total != 1 {
		t.Fatalf("exact code filter total = %d, want 1", env.Total)
	}

	rec = doJSON(t, h, http.MethodGet, "/api/v1/links?code=vipcase9", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list lowercase status = %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode lower list: %v", err)
	}
	if env.Total != 0 {
		t.Fatalf("lowercase code filter total = %d, want 0", env.Total)
	}
}
