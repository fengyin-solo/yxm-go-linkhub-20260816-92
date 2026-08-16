package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/example/linkhub/internal/model"
)

func newTestStore(t *testing.T) *MemoryLinkStore {
	t.Helper()
	s, err := NewMemoryLinkStore("", nil, 30*time.Second)
	if err != nil {
		t.Fatalf("NewMemoryLinkStore: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func sampleLink(id, code string) *model.Link {
	return &model.Link{
		ID:         id,
		Code:       code,
		TargetURL:  "https://example.com/" + id,
		Active:     true,
		ClickCount: 0,
		CreatedAt:  time.Now().UTC(),
	}
}

func TestCreateAndGet(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "abc001"))
	got, err := s.GetByCode(ctx, "abc001")
	if err != nil {
		t.Fatalf("GetByCode: %v", err)
	}
	if got.ID != "l1" {
		t.Errorf("ID = %q", got.ID)
	}
}

func TestCreateDuplicate(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "dup"))
	if err := s.Create(ctx, sampleLink("l2", "dup")); err == nil {
		t.Error("duplicate code should error")
	}
}

func TestGetByID(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "abc"))
	got, err := s.GetByID(ctx, "l1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Code != "abc" {
		t.Errorf("Code = %q", got.Code)
	}
}

func TestGetByIDMissing(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.GetByID(context.Background(), "nope"); err != model.ErrNotFound {
		t.Errorf("err = %v", err)
	}
}

func TestGetReturnsCopy(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "abc"))
	got, _ := s.GetByCode(ctx, "abc")
	got.ClickCount = 999
	got2, _ := s.GetByCode(ctx, "abc")
	if got2.ClickCount != 0 {
		t.Error("Get must return a copy")
	}
}

func TestUpdate(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "abc"))
	got, _ := s.GetByID(ctx, "l1")
	got.ClickCount = 42
	if err := s.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got2, _ := s.GetByID(ctx, "l1")
	if got2.ClickCount != 42 {
		t.Errorf("ClickCount = %d", got2.ClickCount)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "abc"))
	if err := s.Delete(ctx, "l1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.GetByID(ctx, "l1"); err != model.ErrNotFound {
		t.Errorf("after delete err = %v", err)
	}
}

func TestList(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Create(ctx, sampleLink("l1", "aaa"))
	_ = s.Create(ctx, sampleLink("l2", "bbb"))
	l2 := sampleLink("l3", "ccc")
	l2.Active = false
	_ = s.Create(ctx, l2)

	all, _ := s.List(ctx, model.LinkFilter{})
	if len(all) != 3 {
		t.Errorf("len = %d", len(all))
	}

	active := ptr(true)
	activeLinks, _ := s.List(ctx, model.LinkFilter{Active: active})
	if len(activeLinks) != 2 {
		t.Errorf("active links = %d", len(activeLinks))
	}
}

func TestStats(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	l1 := sampleLink("l1", "a")
	l1.ClickCount = 10
	l2 := sampleLink("l2", "b")
	l2.ClickCount = 5
	_ = s.Create(ctx, l1)
	_ = s.Create(ctx, l2)

	stats, err := s.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats.TotalLinks != 2 || stats.TotalClicks != 15 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "links.json")

	s1, err := NewMemoryLinkStore(path, nil, 30*time.Second)
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	_ = s1.Create(context.Background(), sampleLink("l1", "persisted"))
	if err := s1.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	s2, err := NewMemoryLinkStore(path, nil, 30*time.Second)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()

	got, err := s2.GetByCode(context.Background(), "persisted")
	if err != nil {
		t.Fatalf("Get after reload: %v", err)
	}
	if got.ID != "l1" {
		t.Errorf("ID = %q", got.ID)
	}
}

func ptr(b bool) *bool { return &b }
