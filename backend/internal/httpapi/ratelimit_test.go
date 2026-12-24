package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginLimiterBlocksAfterMaxFailures(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	l := newLoginLimiter(5, 15*time.Minute)
	l.now = func() time.Time { return now }
	key := "203.0.113.7|demo@gearforge.local"

	for i := 0; i < 5; i++ {
		if wait := l.retryAfter(key); wait != 0 {
			t.Fatalf("attempt %d blocked early, wait=%v", i+1, wait)
		}
		l.recordFailure(key)
	}
	wait := l.retryAfter(key)
	if wait <= 0 || wait > 15*time.Minute {
		t.Fatalf("expected block with retry-after in (0,15m], got %v", wait)
	}

	// A different account from the same IP is not blocked.
	if wait := l.retryAfter("203.0.113.7|other@gearforge.local"); wait != 0 {
		t.Fatalf("other account blocked, wait=%v", wait)
	}
	// The same account from another IP is not blocked.
	if wait := l.retryAfter("198.51.100.9|demo@gearforge.local"); wait != 0 {
		t.Fatalf("other IP blocked, wait=%v", wait)
	}

	// After the window passes the key may try again.
	now = now.Add(15*time.Minute + time.Second)
	if wait := l.retryAfter(key); wait != 0 {
		t.Fatalf("still blocked after window, wait=%v", wait)
	}
}

func TestLoginLimiterResetOnSuccess(t *testing.T) {
	l := newLoginLimiter(2, time.Minute)
	key := "203.0.113.7|demo@gearforge.local"
	l.recordFailure(key)
	l.recordFailure(key)
	if l.retryAfter(key) == 0 {
		t.Fatal("expected block after 2 failures")
	}
	l.reset(key)
	if wait := l.retryAfter(key); wait != 0 {
		t.Fatalf("reset did not clear block, wait=%v", wait)
	}
}

func TestLoginKeyNormalizesEmailAndIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	r.RemoteAddr = "203.0.113.7:54321"
	if got, want := loginKey(r, "  Demo@GearForge.Local "), "203.0.113.7|demo@gearforge.local"; got != want {
		t.Fatalf("loginKey = %q, want %q", got, want)
	}
}
