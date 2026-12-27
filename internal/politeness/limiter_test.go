package politeness

import (
	"context"
	"sync"
	"testing"
	"time"
)

// fakeClock advances only when Sleep is called.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) Sleep(_ context.Context, d time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
	return nil
}

func TestWaitEnforcesMinDelayPerHost(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	l := NewLimiter(clk, 60*time.Second)
	ctx := context.Background()

	if err := l.Wait(ctx, "a.example"); err != nil {
		t.Fatal(err)
	}
	start := clk.Now()
	if err := l.Wait(ctx, "a.example"); err != nil {
		t.Fatal(err)
	}
	if got := clk.Now().Sub(start); got != 60*time.Second {
		t.Fatalf("same host waited %v, want 60s", got)
	}
}

func TestDifferentHostsDoNotBlockEachOther(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	l := NewLimiter(clk, 60*time.Second)
	ctx := context.Background()

	_ = l.Wait(ctx, "a.example")
	start := clk.Now()
	_ = l.Wait(ctx, "b.example")
	if got := clk.Now().Sub(start); got != 0 {
		t.Fatalf("different host waited %v, want 0", got)
	}
}

func TestFailDoublesBackoffUpToMax(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	l := NewLimiter(clk, 60*time.Second)
	max := 6 * time.Hour

	l.Fail("a.example", max)
	if got := l.Backoff("a.example"); got != 120*time.Second {
		t.Fatalf("first fail backoff %v, want 120s", got)
	}
	for i := 0; i < 20; i++ {
		l.Fail("a.example", max)
	}
	if got := l.Backoff("a.example"); got != max {
		t.Fatalf("backoff %v, want capped at %v", got, max)
	}
}

func TestSucceedClearsBackoff(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	l := NewLimiter(clk, 60*time.Second)

	l.Fail("a.example", time.Hour)
	l.Succeed("a.example")
	if got := l.Backoff("a.example"); got != 0 {
		t.Fatalf("backoff after success %v, want 0", got)
	}
}

func TestBackoffIsRespectedByWait(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	l := NewLimiter(clk, 60*time.Second)
	ctx := context.Background()

	_ = l.Wait(ctx, "a.example")
	l.Fail("a.example", time.Hour)
	start := clk.Now()
	_ = l.Wait(ctx, "a.example")
	if got := clk.Now().Sub(start); got != 120*time.Second {
		t.Fatalf("waited %v after failure, want 120s", got)
	}
}