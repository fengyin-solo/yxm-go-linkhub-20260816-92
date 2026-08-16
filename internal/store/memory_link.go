package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/example/linkhub/internal/logger"
	"github.com/example/linkhub/internal/model"
)

type MemoryLinkStore struct {
	mu       sync.RWMutex
	links    map[string]*model.Link
	codeIdx  map[string]string // code -> id
	path     string
	dirty    bool
	log      *logger.Logger
	stopSave chan struct{}
	saveDone chan struct{}
}

func NewMemoryLinkStore(path string, log *logger.Logger, interval time.Duration) (*MemoryLinkStore, error) {
	if log == nil {
		log = logger.Default()
	}
	s := &MemoryLinkStore{
		links:    make(map[string]*model.Link),
		codeIdx:  make(map[string]string),
		path:     path,
		log:      log,
		stopSave: make(chan struct{}),
		saveDone: make(chan struct{}),
	}
	if path != "" {
		if err := s.load(); err != nil {
			return nil, fmt.Errorf("load data: %w", err)
		}
		go s.saveLoop(interval)
	} else {
		close(s.saveDone)
	}
	return s, nil
}

func (s *MemoryLinkStore) Create(ctx context.Context, link *model.Link) error {
	if link == nil || link.ID == "" || link.Code == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.links[link.ID]; exists {
		return model.ErrAlreadyExists
	}
	if existingID, used := s.codeIdx[link.Code]; used {
		return fmt.Errorf("%w: code %q already used by link %s", model.ErrAlreadyExists, link.Code, existingID)
	}
	s.links[link.ID] = link.Clone()
	s.codeIdx[link.Code] = link.ID
	s.dirty = true
	return nil
}

func (s *MemoryLinkStore) GetByID(ctx context.Context, id string) (*model.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return l.Clone(), nil
}

func (s *MemoryLinkStore) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.codeIdx[code]
	if !ok {
		return nil, model.ErrNotFound
	}
	l, ok := s.links[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return l.Clone(), nil
}

func (s *MemoryLinkStore) Update(ctx context.Context, link *model.Link) error {
	if link == nil || link.ID == "" {
		return model.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[link.ID]; !ok {
		return model.ErrNotFound
	}
	s.links[link.ID] = link.Clone()
	s.dirty = true
	return nil
}

func (s *MemoryLinkStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[id]
	if !ok {
		return model.ErrNotFound
	}
	delete(s.codeIdx, l.Code)
	delete(s.links, id)
	s.dirty = true
	return nil
}

func (s *MemoryLinkStore) List(ctx context.Context, filter model.LinkFilter) ([]*model.Link, error) {
	s.mu.RLock()
	matched := make([]*model.Link, 0, len(s.links))
	for _, l := range s.links {
		if filter.Matches(l) {
			matched = append(matched, l.Clone())
		}
	}
	s.mu.RUnlock()
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].ID < matched[j].ID
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	return matched, nil
}

func (s *MemoryLinkStore) Count(ctx context.Context, filter model.LinkFilter) (int, error) {
	s.mu.RLock()
	n := 0
	for _, l := range s.links {
		if filter.Matches(l) {
			n++
		}
	}
	s.mu.RUnlock()
	return n, nil
}

func (s *MemoryLinkStore) Stats(ctx context.Context) (*model.LinkStats, error) {
	stats := &model.LinkStats{}
	s.mu.RLock()
	var topEntries []model.LinkClickEntry
	for _, l := range s.links {
		stats.TotalLinks++
		if l.Active && !l.IsExpired(time.Now().UTC().Add(time.Nanosecond)) {
			stats.ActiveLinks++
		}
		stats.TotalClicks += l.ClickCount
		topEntries = append(topEntries, model.LinkClickEntry{Code: l.Code, ClickCount: l.ClickCount})
	}
	s.mu.RUnlock()
	sort.Slice(topEntries, func(i, j int) bool {
		return topEntries[i].ClickCount > topEntries[j].ClickCount
	})
	if len(topEntries) > 10 {
		topEntries = topEntries[:10]
	}
	stats.TopLinks = topEntries
	return stats, nil
}

func (s *MemoryLinkStore) Close() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	select {
	case <-s.stopSave:
	default:
		close(s.stopSave)
	}
	s.mu.Unlock()
	<-s.saveDone
	return s.flush()
}

func (s *MemoryLinkStore) saveLoop(interval time.Duration) {
	defer close(s.saveDone)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopSave:
			return
		case <-ticker.C:
			if err := s.flushIfDirty(); err != nil {
				s.log.Error("link store flush failed", "err", err.Error())
			}
		}
	}
}

func (s *MemoryLinkStore) flushIfDirty() error {
	s.mu.RLock()
	dirty := s.dirty
	s.mu.RUnlock()
	if !dirty {
		return nil
	}
	return s.flush()
}

func (s *MemoryLinkStore) flush() error {
	if s.path == "" {
		return nil
	}
	s.mu.Lock()
	snapshot := make([]*model.Link, 0, len(s.links))
	for _, l := range s.links {
		snapshot = append(snapshot, l.Clone())
	}
	s.dirty = false
	s.mu.Unlock()
	sort.Slice(snapshot, func(i, j int) bool { return snapshot[i].ID < snapshot[j].ID })
	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal links: %w", err)
	}
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create data dir: %w", err)
		}
	}
	tmp, err := os.CreateTemp(dir, ".linkhub-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("rename temp: %w", err)
	}
	return nil
}

func (s *MemoryLinkStore) load() error {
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
	var links []*model.Link
	if err := json.Unmarshal(data, &links); err != nil {
		return fmt.Errorf("corrupt data file: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range links {
		if l == nil || l.ID == "" {
			continue
		}
		s.links[l.ID] = l
		if l.Code != "" {
			s.codeIdx[l.Code] = l.ID
		}
	}
	s.log.Info("link store loaded from disk", "path", s.path, "count", fmt.Sprintf("%d", len(s.links)))
	return nil
}
