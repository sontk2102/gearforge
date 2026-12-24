package httpapi

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Login rate limiting: chống dò mật khẩu bằng cách đếm lần đăng nhập
// thất bại theo (IP + email). Quá ngưỡng trong cửa sổ thời gian thì
// trả 429 kèm Retry-After; đăng nhập thành công xoá bộ đếm.
// Bộ đếm nằm trong bộ nhớ tiến trình — đủ cho một instance; khi chạy
// nhiều instance cần chuyển sang store dùng chung (Redis/PostgreSQL).
const (
	loginMaxFailures = 5
	loginWindow      = 15 * time.Minute
	// Trần số khoá theo dõi để bộ nhớ không phình khi bị quét email/IP.
	loginLimiterMaxKeys = 10000
)

type loginLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	max      int
	window   time.Duration
	now      func() time.Time
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{
		failures: make(map[string][]time.Time),
		max:      max,
		window:   window,
		now:      time.Now,
	}
}

// pruneLocked drops failures outside the window; caller holds mu.
func (l *loginLimiter) pruneLocked(key string, now time.Time) []time.Time {
	cutoff := now.Add(-l.window)
	kept := l.failures[key][:0]
	for _, t := range l.failures[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, key)
	} else {
		l.failures[key] = kept
	}
	return kept
}

// retryAfter reports how long the key must wait before another login
// attempt; 0 means the attempt may proceed.
func (l *loginLimiter) retryAfter(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	kept := l.pruneLocked(key, now)
	if len(kept) < l.max {
		return 0
	}
	// Wait until the oldest failure leaves the window.
	return kept[0].Add(l.window).Sub(now)
}

func (l *loginLimiter) recordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.failures) >= loginLimiterMaxKeys {
		// Shed expired keys first; if still full, drop the map rather
		// than grow without bound under a credential-stuffing flood.
		for k := range l.failures {
			l.pruneLocked(k, now)
		}
		if len(l.failures) >= loginLimiterMaxKeys {
			l.failures = make(map[string][]time.Time)
		}
	}
	l.pruneLocked(key, now)
	l.failures[key] = append(l.failures[key], now)
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func (s *Server) limiter() *loginLimiter {
	s.limiterOnce.Do(func() {
		s.loginLimiter = newLoginLimiter(loginMaxFailures, loginWindow)
	})
	return s.loginLimiter
}

// clientIP uses RemoteAddr only: X-Forwarded-For is client-spoofable
// unless a trusted proxy is configured in front of the API.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func loginKey(r *http.Request, email string) string {
	return clientIP(r) + "|" + strings.ToLower(strings.TrimSpace(email))
}
