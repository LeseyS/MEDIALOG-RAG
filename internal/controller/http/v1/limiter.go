package v1

import (
	"sync"
	"time"
)

const maxTrackedKeys = 10000

type limiter struct {
	mu     sync.Mutex
	seen   map[string][]time.Time
	limit  int
	window time.Duration
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{seen: make(map[string][]time.Time), limit: limit, window: window}
}

func (l *limiter) take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	recent := l.recent(key, now)

	if len(recent) >= l.limit {
		return false
	}

	if len(recent) == 0 && len(l.seen) >= maxTrackedKeys {
		l.prune(now)

		if len(l.seen) >= maxTrackedKeys {
			return false
		}
	}

	l.seen[key] = append(recent, now)

	return true
}

func (l *limiter) forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.seen, key)
}

func (l *limiter) recent(key string, now time.Time) []time.Time {
	attempts := l.seen[key]
	kept := attempts[:0]

	for _, at := range attempts {
		if now.Sub(at) < l.window {
			kept = append(kept, at)
		}
	}

	if len(kept) == 0 {
		delete(l.seen, key)

		return nil
	}

	l.seen[key] = kept

	return kept
}

func (l *limiter) prune(now time.Time) {
	for key := range l.seen {
		l.recent(key, now)
	}
}
