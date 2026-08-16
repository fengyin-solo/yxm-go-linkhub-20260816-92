package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestReloadRebuildsCodeIndexAndExpiryIsIsolated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "links.json")
	exp := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	link := sampleLink("persist-exp", "persist9")
	link.ExpiresAt = &exp

	s1, err := NewMemoryLinkStore(path, nil, time.Hour)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s1.Create(context.Background(), link); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s1.GetByCode(context.Background(), "persist9")
	if err != nil {
		t.Fatalf("GetByCode before close: %v", err)
	}
	got.ExpiresAt = ptrTime(got.ExpiresAt.Add(48 * time.Hour))
	again, err := s1.GetByCode(context.Background(), "persist9")
	if err != nil {
		t.Fatalf("GetByCode after mutation: %v", err)
	}
	if !again.ExpiresAt.Equal(exp) {
		t.Fatalf("stored expiry was mutated through clone: got %s want %s", again.ExpiresAt, exp)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	s2, err := NewMemoryLinkStore(path, nil, time.Hour)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	reloaded, err := s2.GetByCode(context.Background(), "persist9")
	if err != nil {
		t.Fatalf("GetByCode after reload: %v", err)
	}
	if reloaded.ID != "persist-exp" {
		t.Fatalf("reloaded id = %q", reloaded.ID)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
