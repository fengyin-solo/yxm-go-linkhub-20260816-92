package service

import (
	"context"
	"testing"
	"time"

	"github.com/example/linkhub/internal/model"
)

func TestLinkAvailableAtExactExpiryInstant(t *testing.T) {
	svc := newTestService(t)
	exp := fixedNow()
	link, err := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com/exact", Code: "edge01", ExpiresAt: &exp})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := svc.Resolve(context.Background(), link.Code)
	if err != nil {
		t.Fatalf("Resolve at exact expiry returned error: %v", err)
	}
	if got.Code != "edge01" {
		t.Fatalf("code = %q", got.Code)
	}

	got, err = svc.GetByCode(context.Background(), link.Code)
	if err != nil {
		t.Fatalf("GetByCode at exact expiry returned error: %v", err)
	}
	if got.ID != link.ID {
		t.Fatalf("id mismatch")
	}
}

func TestExpiredRedirectDoesNotCountClicks(t *testing.T) {
	svc := newTestService(t)
	exp := fixedNow().Add(-time.Nanosecond)
	link, err := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com/old", Code: "old001", ExpiresAt: &exp})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.RecordClick(context.Background(), link.Code); err != model.ErrNotFound {
		t.Fatalf("RecordClick expired err = %v, want ErrNotFound", err)
	}
	stored, err := svc.GetByID(context.Background(), link.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if stored.ClickCount != 0 {
		t.Fatalf("expired click count = %d, want 0", stored.ClickCount)
	}
}
