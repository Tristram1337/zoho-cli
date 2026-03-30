package zoho

import (
	"sync"
	"time"
)

// RateLimiter enforces Zoho's API limit of 100 requests per 2 minutes.
type RateLimiter struct {
	mu       sync.Mutex
	window   time.Duration
	maxCount int
	calls    []time.Time
}

// NewRateLimiter creates a limiter for maxCount requests per window.
func NewRateLimiter(maxCount int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		window:   window,
		maxCount: maxCount,
	}
}

// Wait blocks until a request is allowed.
func (r *RateLimiter) Wait() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.window)

	// Prune old entries
	valid := r.calls[:0]
	for _, t := range r.calls {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	r.calls = valid

	if len(r.calls) >= r.maxCount {
		// Must wait until the oldest call in the window expires
		sleepUntil := r.calls[0].Add(r.window)
		r.mu.Unlock()
		time.Sleep(time.Until(sleepUntil))
		r.mu.Lock()
		// Re-prune after sleep
		now = time.Now()
		cutoff = now.Add(-r.window)
		valid = r.calls[:0]
		for _, t := range r.calls {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		r.calls = valid
	}

	r.calls = append(r.calls, time.Now())
}

// Remaining returns how many requests are still available in the current window.
func (r *RateLimiter) Remaining() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := time.Now().Add(-r.window)
	count := 0
	for _, t := range r.calls {
		if t.After(cutoff) {
			count++
		}
	}
	return r.maxCount - count
}
