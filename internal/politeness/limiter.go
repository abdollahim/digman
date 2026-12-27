// Package politeness enforces how digman talks to other servers:
// a minimum delay between requests to the same host, and backoff
// after failures. It has no network code of its own.
package politeness

import (
	"context"
	"sync"
	"time"
)

// Clock lets tests control time.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

// RealClock uses the system clock.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

func (RealClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Limiter enforces a minimum delay between requests to each host.
type Limiter struct {
	mu       sync.Mutex
	clock    Clock
	minDelay time.Duration
	last     map[string]time.Time
	backoff  map[string]time.Duration
}

// NewLimiter returns a limiter that allows one request per host every minDelay.
func NewLimiter(clock Clock, minDelay time.Duration) *Limiter {
	return &Limiter{
		clock:    clock,
		minDelay: minDelay,
		last:     make(map[string]time.Time),
		backoff:  make(map[string]time.Duration),
	}
}

// Wait blocks until a request to host is allowed, then records it.
// It honors any backoff set for that host.
func (l *Limiter) Wait(ctx context.Context, host string) error {
	l.mu.Lock()
	wait := l.minDelay
	if b := l.backoff[host]; b > wait {
		wait = b
	}
	last, seen := l.last[host]
	var remaining time.Duration
	if seen {
		remaining = wait - l.clock.Now().Sub(last)
	}
	l.mu.Unlock()

	if seen && remaining > 0 {
		if err := l.clock.Sleep(ctx, remaining); err != nil {
			return err
		}
	}

	l.mu.Lock()
	l.last[host] = l.clock.Now()
	l.mu.Unlock()
	return nil
}

// Fail doubles the backoff for host, up to max. Call it on 429 or 5xx.
func (l *Limiter) Fail(host string, max time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	next := l.backoff[host] * 2
	if next < l.minDelay {
		next = l.minDelay * 2
	}
	if next > max {
		next = max
	}
	l.backoff[host] = next
}

// Succeed clears the backoff for host after a good response.
func (l *Limiter) Succeed(host string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.backoff, host)
}

// Backoff returns the current backoff for host, zero if none.
func (l *Limiter) Backoff(host string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.backoff[host]
}