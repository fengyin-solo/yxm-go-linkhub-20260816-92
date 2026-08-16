package service

import (
	"context"
	"testing"
	"time"

	"github.com/example/linkhub/internal/config"
	"github.com/example/linkhub/internal/model"
	"github.com/example/linkhub/internal/store"
)

func fixedNow() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) }

func newTestService(t *testing.T) *LinkService {
	t.Helper()
	s, err := store.NewMemoryLinkStore("", nil, 30*time.Second)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	cfg := config.Default()
	cfg.Base62Length = 6
	return NewLinkService(s, cfg, fixedNow)
}

func TestCreateAutoCode(t *testing.T) {
	svc := newTestService(t)
	link, err := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if link.ID == "" {
		t.Error("ID should be generated")
	}
	if link.Code == "" {
		t.Error("Code should be auto-generated")
	}
	if len(link.Code) != 6 {
		t.Errorf("Code length = %d, want 6", len(link.Code))
	}
	if !link.Active {
		t.Error("new links should be active")
	}
}

func TestCreateCustomCode(t *testing.T) {
	svc := newTestService(t)
	link, err := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com", Code: "mylink"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if link.Code != "mylink" {
		t.Errorf("Code = %q", link.Code)
	}
}

func TestCreateDuplicateCustomCode(t *testing.T) {
	svc := newTestService(t)
	_, _ = svc.Create(context.Background(), &model.Link{TargetURL: "https://a.com", Code: "taken"})
	if _, err := svc.Create(context.Background(), &model.Link{TargetURL: "https://b.com", Code: "taken"}); err == nil {
		t.Error("duplicate custom code should error")
	}
}

func TestCreateInvalidURL(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.Create(context.Background(), &model.Link{TargetURL: "not a url"})
	if err == nil {
		t.Error("invalid URL should error")
	}
}

func TestResolveActive(t *testing.T) {
	svc := newTestService(t)
	link, _ := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com"})
	got, err := svc.Resolve(context.Background(), link.Code)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.ID != link.ID {
		t.Errorf("ID mismatch")
	}
}

func TestResolveMissing(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.Resolve(context.Background(), "nonexist"); err != model.ErrNotFound {
		t.Errorf("err = %v", err)
	}
}

func TestRecordClick(t *testing.T) {
	svc := newTestService(t)
	link, _ := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com"})
	_ = svc.RecordClick(context.Background(), link.Code)
	_ = svc.RecordClick(context.Background(), link.Code)
	got, _ := svc.GetByCode(context.Background(), link.Code)
	if got.ClickCount != 2 {
		t.Errorf("ClickCount = %d, want 2", got.ClickCount)
	}
}

func TestDeactivate(t *testing.T) {
	svc := newTestService(t)
	link, _ := svc.Create(context.Background(), &model.Link{TargetURL: "https://example.com"})
	_, _ = svc.Resolve(context.Background(), link.Code) // should work
	_ = svc.Deactivate(context.Background(), link.ID)
	if _, err := svc.Resolve(context.Background(), link.Code); err != model.ErrNotFound {
		t.Errorf("after deactivate err = %v", err)
	}
}

func TestUpdate(t *testing.T) {
	svc := newTestService(t)
	link, _ := svc.Create(context.Background(), &model.Link{TargetURL: "https://old.com"})
	newURL := "https://new.com"
	updated, err := svc.Update(context.Background(), link.ID, &UpdateLinkRequest{TargetURL: &newURL})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.TargetURL != "https://new.com" {
		t.Errorf("TargetURL = %q", updated.TargetURL)
	}
}

func TestList(t *testing.T) {
	svc := newTestService(t)
	_, _ = svc.Create(context.Background(), &model.Link{TargetURL: "https://a.com"})
	_, _ = svc.Create(context.Background(), &model.Link{TargetURL: "https://b.com"})
	links, err := svc.List(context.Background(), model.LinkFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(links) != 2 {
		t.Errorf("len = %d", len(links))
	}
}

func TestStats(t *testing.T) {
	svc := newTestService(t)
	l1, _ := svc.Create(context.Background(), &model.Link{TargetURL: "https://a.com"})
	_ = svc.RecordClick(context.Background(), l1.Code)
	_, _ = svc.Create(context.Background(), &model.Link{TargetURL: "https://b.com"})
	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats.TotalLinks != 2 || stats.TotalClicks != 1 {
		t.Errorf("stats = %+v", stats)
	}
}
