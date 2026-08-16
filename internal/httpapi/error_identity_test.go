package httpapi

import (
	"errors"
	"net/http"
	"testing"

	"github.com/example/linkhub/internal/config"
	"github.com/example/linkhub/internal/model"
	"github.com/example/linkhub/internal/service"
	"github.com/example/linkhub/internal/store"
)

func TestWrappedServiceErrorsMapToHTTPStatus(t *testing.T) {
	h := newTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "not a url"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid URL status = %d body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://a.example", "code": "taken1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("first create status = %d", rec.Code)
	}
	rec = doJSON(t, h, http.MethodPost, "/api/v1/links", map[string]string{"target_url": "https://b.example", "code": "taken1"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestServicePreservesSentinelErrorIdentity(t *testing.T) {
	st, err := store.NewMemoryLinkStore("", nil, 0)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	svc := service.NewLinkService(st, config.Default(), nil)
	if _, err := svc.Create(t.Context(), &model.Link{TargetURL: "not a url"}); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("invalid url err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.Create(t.Context(), &model.Link{TargetURL: "https://a.example", Code: "same1"}); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := svc.Create(t.Context(), &model.Link{TargetURL: "https://b.example", Code: "same1"}); !errors.Is(err, model.ErrAlreadyExists) {
		t.Fatalf("duplicate err = %v, want ErrAlreadyExists", err)
	}
}
