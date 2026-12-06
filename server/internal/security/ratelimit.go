package security

import (
	"sync"
	"time"
)

// IPLimiter is a small in-memory sliding-window limiter keyed by client IP.
// It is intentionally per-process: a multi-replica deployment would need a
// shared backend, but the reference deployment runs a single server.
type IPLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	now         func() time.Time
	hits        map[string][]time.Time
	lastCleanup time.Time
}

// NewIPLimiter creates a limiter that allows at most limit requests per key in
// the rolling window.
func NewIPLimiter(limit int, window time.Duration) *IPLimiter {
	return &IPLimiter{
		limit:       limit,
		window:      window,
		now:         time.Now,
		hits:        make(map[string][]time.Time),
		lastCleanup: time.Now(),
	}
}

// Allow records a request for key and reports whether it is within the limit.
func (l *IPLimiter) Allow(key string) bool {
	return l.AllowAt(key, l.now())
}

// AllowAt is Allow with an injected timestamp, used by tests.
func (l *IPLimiter) AllowAt(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.window {
		l.cleanup(now)
		l.lastCleanup = now
	}

	cutoff := now.Add(-l.window)
	entries := l.hits[key]
	kept := entries[:0]
	for _, at := range entries {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	if len(kept) >= l.limit {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

func (l *IPLimiter) cleanup(now time.Time) {
	cutoff := now.Add(-l.window)
	for key, entries := range l.hits {
		kept := entries[:0]
		for _, at := range entries {
			if at.After(cutoff) {
				kept = append(kept, at)
			}
		}
		if len(kept) == 0 {
			delete(l.hits, key)
			continue
		}
		l.hits[key] = kept
	}
}
