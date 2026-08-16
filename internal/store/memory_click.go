package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/example/linkhub/internal/logger"
	"github.com/example/linkhub/internal/model"
)

// MemoryClickStore is an in-memory click event store with JSON persistence.
type MemoryClickStore struct {
	mu    sync.RWMutex
	items []*model.ClickEvent
	path  string
	dirty bool
	log   *logger.Logger
	stop  chan struct{}
	done  chan struct{}
}

// NewMemoryClickStore creates a MemoryClickStore.
func NewMemoryClickStore(path string, log *logger.Logger, interval time.Duration) (*MemoryClickStore, error) {
	if log == nil {
		log = logger.Default()
	}
	s := &MemoryClickStore{
		items: make([]*model.ClickEvent, 0),
		path:  path,
		log:   log,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	if path != "" {
		if err := s.load(); err != nil {
			log.Warn("click store load failed", "err", err.Error())
		}
		go s.saveLoop(interval)
	} else {
		close(s.done)
	}
	return s, nil
}

// Record stores a new click event.
func (s *MemoryClickStore) Record(ctx context.Context, ev *model.ClickEvent) error {
	if ev == nil || ev.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, ev.Clone())
	s.dirty = true
	return nil
}

// List returns click events matching the filter.
func (s *MemoryClickStore) List(ctx context.Context, f model.ClickFilter) ([]*model.ClickEvent, error) {
	s.mu.RLock()
	var out []*model.ClickEvent
	for _, ev := range s.items {
		if f.Matches(ev) {
			out = append(out, ev.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ClickedAt.After(out[j].ClickedAt) })
	return out, nil
}

// DeleteBefore removes click events older than the given time and returns the count removed.
func (s *MemoryClickStore) DeleteBefore(ctx context.Context, before time.Time) (int, error) {
	s.mu.Lock()
	orig := len(s.items)
	var kept []*model.ClickEvent
	for _, ev := range s.items {
		if !ev.ClickedAt.Before(before) {
			kept = append(kept, ev)
		}
	}
	s.items = kept
	s.dirty = len(s.items) < orig
	s.mu.Unlock()
	return orig - len(s.items), nil
}

// Close shuts down the background save loop and flushes data to disk.
func (s *MemoryClickStore) Close() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	close(s.stop)
	s.mu.Unlock()
	<-s.done
	return s.flush()
}

func (s *MemoryClickStore) saveLoop(interval time.Duration) {
	defer close(s.done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.mu.RLock()
			dirty := s.dirty
			s.mu.RUnlock()
			if dirty {
				s.flush()
			}
		}
	}
}

func (s *MemoryClickStore) flush() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	snapshot := make([]*model.ClickEvent, len(s.items))
	copy(snapshot, s.items)
	s.dirty = false
	s.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool { return snapshot[i].ClickedAt.After(snapshot[j].ClickedAt) })
	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal click events: %w", err)
	}
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0o755) // #nosec G301
	}
	tmp, err := os.CreateTemp(dir, ".linkhub-clicks-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

func (s *MemoryClickStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var items []*model.ClickEvent
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("corrupt click data: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = items
	return nil
}

// --- Analytics helpers ---

// CountUniqueIPs returns the number of distinct IPs in the matching events.
func CountUniqueIPs(events []*model.ClickEvent) int {
	m := make(map[string]struct{})
	for _, ev := range events {
		if ev.IP != "" {
			m[ev.IP] = struct{}{}
		}
	}
	return len(m)
}

// DailyClicks aggregates events by day.
func DailyClicksFromEvents(events []*model.ClickEvent) []model.DailyClicks {
	byDay := make(map[string]int)
	for _, ev := range events {
		day := ev.ClickedAt.Format("2006-01-02")
		byDay[day]++
	}
	var days []model.DailyClicks
	for day, count := range byDay {
		days = append(days, model.DailyClicks{Date: day, Count: count})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	return days
}

// TopReferers returns the most common referers.
func TopReferers(events []*model.ClickEvent, n int) []model.RefererEntry {
	byRef := make(map[string]int)
	for _, ev := range events {
		ref := ev.Referer
		if ref == "" {
			ref = "(direct)"
		} else {
			// Extract domain from full URL
			if idx := strings.Index(ref, "://"); idx >= 0 {
				rest := ref[idx+3:]
				if idx := strings.Index(rest, "/"); idx >= 0 {
					ref = rest[:idx]
				} else {
					ref = rest
				}
			}
		}
		byRef[ref]++
	}
	var entries []model.RefererEntry
	for ref, count := range byRef {
		entries = append(entries, model.RefererEntry{Referer: ref, Count: count})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Count > entries[j].Count })
	if len(entries) > n {
		entries = entries[:n]
	}
	return entries
}

// TopUserAgents returns the most common user agents.
func TopUserAgents(events []*model.ClickEvent, n int) []model.UserAgentEntry {
	byUA := make(map[string]int)
	for _, ev := range events {
		ua := ev.UserAgent
		if ua == "" {
			continue
		}
		// Truncate to first 80 chars for grouping
		if len(ua) > 80 {
			ua = ua[:80]
		}
		byUA[ua]++
	}
	var entries []model.UserAgentEntry
	for ua, count := range byUA {
		entries = append(entries, model.UserAgentEntry{UserAgent: ua, Count: count})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Count > entries[j].Count })
	if len(entries) > n {
		entries = entries[:n]
	}
	return entries
}
