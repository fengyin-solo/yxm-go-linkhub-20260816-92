package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*clientWindow
	now     func() time.Time
}

type clientWindow struct {
	timestamps []time.Time
	lastSeen   time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{limit: limit, window: window, clients: make(map[string]*clientWindow), now: time.Now}
	go rl.janitor()
	return rl
}

func (rl *RateLimiter) Allow(clientKey string) bool {
	if rl.limit <= 0 {
		return true
	}
	now := rl.now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	cw, ok := rl.clients[clientKey]
	if !ok {
		cw = &clientWindow{timestamps: make([]time.Time, 0, rl.limit)}
		rl.clients[clientKey] = cw
	}
	cw.lastSeen = now

	keep := 0
	for keep < len(cw.timestamps) && cw.timestamps[keep].Before(cutoff) {
		keep++
	}
	if keep > 0 {
		cw.timestamps = cw.timestamps[keep:]
	}

	if len(cw.timestamps) >= rl.limit {
		return false
	}
	cw.timestamps = append(cw.timestamps, now)
	return true
}

func (rl *RateLimiter) janitor() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()
	for range ticker.C {
		now := rl.now()
		staleBefore := now.Add(-rl.window * 3)
		rl.mu.Lock()
		for key, cw := range rl.clients {
			if cw.lastSeen.Before(staleBefore) {
				delete(rl.clients, key)
			}
		}
		rl.mu.Unlock()
	}
}

func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientIP(r)
			if !rl.Allow(key) {
				w.Header().Set("Retry-After", "60")
				http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return trimSpace(xff[:i])
			}
		}
		return trimSpace(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
