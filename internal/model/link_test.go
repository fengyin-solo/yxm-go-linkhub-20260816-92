package model

import (
	"testing"
	"time"
)

func TestLinkClone(t *testing.T) {
	due := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := &Link{ID: "l1", Code: "abc123", TargetURL: "https://example.com", ExpiresAt: &due}
	cp := l.Clone()
	cp.TargetURL = "changed"
	*cp.ExpiresAt = time.Time{}
	if l.TargetURL != "https://example.com" {
		t.Error("clone leaked TargetURL")
	}
	if !l.ExpiresAt.Equal(due) {
		t.Error("clone leaked ExpiresAt")
	}
	// nil receiver must return nil
	var nilLink *Link
	if nilLink.Clone() != nil {
		t.Error("nil *Link Clone() should return nil")
	}
}

func TestLinkIsExpired(t *testing.T) {
	future := time.Now().UTC().Add(24 * time.Hour)
	past := time.Now().UTC().Add(-24 * time.Hour)
	cases := []struct {
		name string
		l    Link
		want bool
	}{
		{"no expiry", Link{ExpiresAt: nil}, false},
		{"future", Link{ExpiresAt: &future}, false},
		{"past", Link{ExpiresAt: &past}, true},
	}
	for _, c := range cases {
		if got := c.l.IsExpired(time.Now().UTC()); got != c.want {
			t.Errorf("%s: IsExpired = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestLinkIsAvailable(t *testing.T) {
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	cases := []struct {
		name string
		l    Link
		want bool
	}{
		{"active, no expiry", Link{Active: true, ExpiresAt: nil}, true},
		{"active, future expiry", Link{Active: true, ExpiresAt: &future}, true},
		{"active, past expiry", Link{Active: true, ExpiresAt: &past}, false},
		{"inactive", Link{Active: false, ExpiresAt: nil}, false},
	}
	for _, c := range cases {
		if got := c.l.IsAvailable(now); got != c.want {
			t.Errorf("%s: IsAvailable = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestLinkNormalize(t *testing.T) {
	l := &Link{TargetURL: "  https://example.com  ", Description: "  desc  "}
	l.Normalize()
	if l.TargetURL != "https://example.com" || l.Description != "desc" {
		t.Errorf("Normalize failed: %+v", l)
	}
}

func TestLinkFilterMatches(t *testing.T) {
	l := &Link{Code: "abc", Active: true, Description: "Test link"}
	cases := []struct {
		name   string
		filter LinkFilter
		want   bool
	}{
		{"empty filter", LinkFilter{}, true},
		{"active match", LinkFilter{Active: ptr(true)}, true},
		{"active mismatch", LinkFilter{Active: ptr(false)}, false},
		{"code match", LinkFilter{Code: "abc"}, true},
		{"code mismatch", LinkFilter{Code: "xyz"}, false},
		{"query match", LinkFilter{Query: "test"}, true},
		{"query case insensitive", LinkFilter{Query: "TEST"}, true},
		{"query miss", LinkFilter{Query: "nomatch"}, false},
	}
	for _, c := range cases {
		if got := c.filter.Matches(l); got != c.want {
			t.Errorf("%s: Matches = %v, want %v", c.name, got, c.want)
		}
	}
}

func ptr(b bool) *bool { return &b }
