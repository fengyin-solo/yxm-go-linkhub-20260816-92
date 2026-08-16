package middleware

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiterUsesTrimmedForwardedClient(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	rl.now = func() time.Time { return now }

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.9:1234"
	req.Header.Set("X-Forwarded-For", " 203.0.113.7 , 10.0.0.9")
	first := clientIP(req)
	if first != "203.0.113.7" {
		t.Fatalf("clientIP = %q", first)
	}
	if !rl.Allow(first) {
		t.Fatalf("first request should be allowed")
	}

	req.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.10")
	second := clientIP(req)
	if second != "203.0.113.7" {
		t.Fatalf("second clientIP = %q", second)
	}
	if rl.Allow(second) {
		t.Fatalf("second forwarded request in same window should be limited")
	}

	now = now.Add(time.Minute + time.Nanosecond)
	if !rl.Allow(second) {
		t.Fatalf("request after window should be allowed")
	}
}
