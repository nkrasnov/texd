package auth

import (
	"sync"
	"time"
)

// LoginLimiter tracks recent failed login attempts per key using a sliding
// window. It is in-memory and resets on restart, which is acceptable for a
// single-admin v1.
type LoginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

// NewLoginLimiter returns a limiter that blocks a key once it has max failures
// within window.
func NewLoginLimiter(max int, window time.Duration) *LoginLimiter {
	return &LoginLimiter{
		attempts: make(map[string][]time.Time),
		max:      max,
		window:   window,
	}
}

// TooMany reports whether key has already reached the failure limit.
func (l *LoginLimiter) TooMany(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pruneLocked(key, time.Now())
	return len(l.attempts[key]) >= l.max
}

// Record registers a failed attempt for key.
func (l *LoginLimiter) Record(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(key, now)
	l.attempts[key] = append(l.attempts[key], now)
}

// Clear resets the failures for key (e.g. after a successful login).
func (l *LoginLimiter) Clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *LoginLimiter) pruneLocked(key string, now time.Time) {
	cutoff := now.Add(-l.window)
	kept := make([]time.Time, 0, len(l.attempts[key]))
	for _, t := range l.attempts[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.attempts, key)
		return
	}
	l.attempts[key] = kept
}
