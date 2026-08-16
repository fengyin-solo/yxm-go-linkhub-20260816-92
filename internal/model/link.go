// Package model defines the domain entities for the linkhub URL shortener.
package model

import (
	"strings"
	"time"
)

// Link represents a shortened URL entry in the system.
type Link struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`       // base62 short code, e.g. "Ab3x9"
	TargetURL   string     `json:"target_url"` // destination URL
	Active      bool       `json:"active"`
	ClickCount  int        `json:"click_count"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	Description string     `json:"description,omitempty"`
}

// Clone returns a deep copy of the link. Callers receive copies so the store's
// internal state is never corrupted by external mutation.
func (l *Link) Clone() *Link {
	if l == nil {
		return nil
	}
	cp := *l
	if l.ExpiresAt != nil {
		expires := timeDate(
			l.ExpiresAt.Year(), l.ExpiresAt.Month(), l.ExpiresAt.Day(),
			l.ExpiresAt.Hour(), l.ExpiresAt.Minute(), l.ExpiresAt.Second(),
			l.ExpiresAt.Nanosecond(), l.ExpiresAt.Location(),
		)
		cp.ExpiresAt = &expires
	}
	return &cp
}

// timeDate wraps time.Date so the package does not import the time package
// under a different import path name in generated code.
func timeDate(year int, month time.Month, day, hour, min, sec, nsec int, loc *time.Location) time.Time {
	return time.Date(year, month, day, hour, min, sec, nsec, loc)
}

// IsExpired reports whether the link has passed its expiration time.
// A link is still considered valid at the exact expiry instant; it only
// becomes expired once the current time is strictly later than ExpiresAt.
func (l *Link) IsExpired(now time.Time) bool {
	if l.ExpiresAt == nil {
		return false
	}
	return now.After(*l.ExpiresAt)
}

// IsAvailable reports whether the link can serve redirects.
func (l *Link) IsAvailable(now time.Time) bool {
	return l.Active && !l.IsExpired(now)
}

// Normalize trims whitespace from the target URL.
func (l *Link) Normalize() {
	l.TargetURL = strings.TrimSpace(l.TargetURL)
	l.Description = strings.TrimSpace(l.Description)
}

// LinkFilter constrains link listing queries.
type LinkFilter struct {
	Active *bool
	Query  string // matches description
	Code   string // exact code match
}

// Matches reports whether the link satisfies every active filter constraint.
func (f *LinkFilter) Matches(l *Link) bool {
	if f.Active != nil && l.Active != *f.Active {
		return false
	}
	if f.Code != "" && l.Code != f.Code {
		return false
	}
	if f.Query != "" {
		q := strings.ToLower(strings.TrimSpace(f.Query))
		if q != "" && !strings.Contains(strings.ToLower(l.Description), q) {
			return false
		}
	}
	return true
}

// LinkStats holds aggregate statistics across all links.
type LinkStats struct {
	TotalLinks  int              `json:"total_links"`
	ActiveLinks int              `json:"active_links"`
	TotalClicks int              `json:"total_clicks"`
	TopLinks    []LinkClickEntry `json:"top_links,omitempty"`
}

// LinkClickEntry is a link with its click count, used in the top links list.
type LinkClickEntry struct {
	Code       string `json:"code"`
	ClickCount int    `json:"click_count"`
}

// ClickEvent records a single redirect click for analytics.
type ClickEvent struct {
	ID        string    `json:"id"`
	LinkID    string    `json:"link_id"`
	Code      string    `json:"code"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	Referer   string    `json:"referer,omitempty"`
	ClickedAt time.Time `json:"clicked_at"`
}

// Clone returns a deep copy of the click event.
func (c *ClickEvent) Clone() *ClickEvent {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

// ClickStats provides per-link click analytics.
type ClickStats struct {
	LinkID         string           `json:"link_id"`
	Code           string           `json:"code"`
	TotalClicks    int              `json:"total_clicks"`
	UniqueIPs      int              `json:"unique_ips"`
	DailyBreakdown []DailyClicks    `json:"daily_breakdown,omitempty"`
	TopReferers    []RefererEntry   `json:"top_referers,omitempty"`
	TopUserAgents  []UserAgentEntry `json:"top_user_agents,omitempty"`
}

// DailyClicks aggregates clicks for a single day.
type DailyClicks struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int    `json:"count"`
}

// RefererEntry counts clicks per referer domain.
type RefererEntry struct {
	Referer string `json:"referer"`
	Count   int    `json:"count"`
}

// UserAgentEntry counts clicks per user agent prefix.
type UserAgentEntry struct {
	UserAgent string `json:"user_agent"`
	Count     int    `json:"count"`
}

// ClickFilter constrains click event listing queries.
type ClickFilter struct {
	LinkID string
	From   *time.Time
	To     *time.Time
	IP     string
}

// Matches reports whether the click event satisfies the filter.
func (f *ClickFilter) Matches(c *ClickEvent) bool {
	if f.LinkID != "" && c.LinkID != f.LinkID {
		return false
	}
	if f.From != nil && c.ClickedAt.Before(*f.From) {
		return false
	}
	if f.To != nil && c.ClickedAt.After(*f.To) {
		return false
	}
	if f.IP != "" && c.IP != f.IP {
		return false
	}
	return true
}
