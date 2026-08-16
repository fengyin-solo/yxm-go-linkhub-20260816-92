package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/example/linkhub/internal/config"
	"github.com/example/linkhub/internal/model"
	"github.com/example/linkhub/internal/store"
)

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

type LinkService struct {
	store       store.LinkStore
	codeLen     int
	maxAttempts int
	now         func() time.Time
}

func NewLinkService(store store.LinkStore, cfg config.Config, now func() time.Time) *LinkService {
	if now == nil {
		now = time.Now
	}
	return &LinkService{
		store:       store,
		codeLen:     cfg.Base62Length,
		maxAttempts: 8,
		now:         now,
	}
}

func (s *LinkService) Create(ctx context.Context, link *model.Link) (*model.Link, error) {
	link.Normalize()
	if _, err := url.ParseRequestURI(link.TargetURL); err != nil {
		return nil, fmt.Errorf("%w: invalid target URL: %v", model.ErrInvalidInput, err)
	}
	link.ID = newID()
	link.CreatedAt = s.now().UTC()
	link.Active = true
	link.ClickCount = 0

	if link.Code == "" {
		code, err := s.generateUniqueCode(ctx)
		if err != nil {
			return nil, err
		}
		link.Code = code
	} else {
		// Validate custom code format (alphanumeric only, reasonable length)
		if len(link.Code) < 3 || len(link.Code) > 16 {
			return nil, fmt.Errorf("%w: code length must be 3-16", model.ErrInvalidInput)
		}
		for _, c := range link.Code {
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
				return nil, fmt.Errorf("%w: code must be alphanumeric", model.ErrInvalidInput)
			}
		}
		// Check collision for custom code
		if existing, _ := s.store.GetByCode(ctx, link.Code); existing != nil {
			return nil, fmt.Errorf("%w: code %q already taken", model.ErrAlreadyExists, link.Code)
		}
	}

	if err := s.store.Create(ctx, link); err != nil {
		return nil, err
	}
	return link.Clone(), nil
}

func (s *LinkService) generateUniqueCode(ctx context.Context) (string, error) {
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		code, err := generateBase62(s.codeLen)
		if err != nil {
			return "", err
		}
		// Check if code is already in use
		if existing, _ := s.store.GetByCode(ctx, code); existing != nil {
			continue // collision, retry
		}
		return code, nil
	}
	return "", fmt.Errorf("failed to generate unique code after %d attempts", s.maxAttempts)
}

// generateBase62 creates a cryptographically random base62 string of length n.
func generateBase62(n int) (string, error) {
	if n <= 0 {
		return "", errors.New("generateBase62: length must be positive")
	}
	// Generate n+2 bytes to ensure enough entropy, then map to base62 alphabet.
	buf := make([]byte, n+2)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate base62: %w", err)
	}
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		// Take 6 bits from the byte stream, advance pointer by 6 bits.
		// byteIdx = i*6/8, bitOffset = i*6%8.
		byteIdx := (i * 6) / 8
		bitOff := (i * 6) % 8
		if byteIdx >= len(buf) {
			byteIdx = len(buf) - 1
		}
		// Read 2 bytes (16 bits) and extract 6 bits starting at bitOff.
		val := uint(buf[byteIdx]) << 8
		if byteIdx+1 < len(buf) {
			val |= uint(buf[byteIdx+1])
		}
		val = (val >> (10 - bitOff)) & 0x3F // 16 - 6 = 10
		result[i] = base62Chars[val%62]
	}
	return string(result), nil
}

func (s *LinkService) Resolve(ctx context.Context, code string) (*model.Link, error) {
	link, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	if link.IsExpired(now) {
		return nil, fmt.Errorf("link %w: expired", model.ErrNotFound)
	}
	if !link.Active {
		return nil, model.ErrNotFound
	}
	return link, nil
}

func (s *LinkService) RecordClick(ctx context.Context, code string) error {
	link, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	// An expired or deactivated link must not accrue click counts; reject
	// before mutating state so a redirect against a stale link stays clean.
	if link.IsExpired(now) || !link.Active {
		return model.ErrNotFound
	}
	link.ClickCount++
	return s.store.Update(ctx, link)
}

func (s *LinkService) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	link, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if !link.IsAvailable(s.now().UTC()) {
		return nil, model.ErrNotFound
	}
	return link, nil
}

func (s *LinkService) GetByID(ctx context.Context, id string) (*model.Link, error) {
	return s.store.GetByID(ctx, id)
}

func (s *LinkService) Update(ctx context.Context, id string, req *UpdateLinkRequest) (*model.Link, error) {
	link, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	req.Apply(link)
	link.Normalize()
	if err := s.store.Update(ctx, link); err != nil {
		return nil, err
	}
	return link.Clone(), nil
}

func (s *LinkService) Deactivate(ctx context.Context, id string) error {
	link, err := s.store.GetByID(ctx, id)
	if err != nil {
		return err
	}
	link.Active = false
	return s.store.Update(ctx, link)
}

func (s *LinkService) Delete(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

func (s *LinkService) List(ctx context.Context, filter model.LinkFilter) ([]*model.Link, error) {
	return s.store.List(ctx, filter)
}

func (s *LinkService) Stats(ctx context.Context) (*model.LinkStats, error) {
	return s.store.Stats(ctx)
}

// UpdateLinkRequest describes fields that can be updated on an existing link.
type UpdateLinkRequest struct {
	TargetURL   *string    `json:"target_url"`
	Description *string    `json:"description"`
	Active      *bool      `json:"active"`
	ExpiresAt   *time.Time `json:"expires_at"`
	ClearExpiry bool       `json:"clear_expiry"`
}

func (r *UpdateLinkRequest) Apply(l *model.Link) {
	if r.TargetURL != nil {
		l.TargetURL = *r.TargetURL
	}
	if r.Description != nil {
		l.Description = *r.Description
	}
	if r.Active != nil {
		l.Active = *r.Active
	}
	if r.ClearExpiry {
		l.ExpiresAt = nil
	} else if r.ExpiresAt != nil {
		utc := r.ExpiresAt.UTC()
		l.ExpiresAt = &utc
	}
}

func newID() string {
	buf := make([]byte, 16)
	rand.Read(buf)
	return fmt.Sprintf("%x", buf)
}
