// Lightweight zero-dependency in-memory IP token-bucket rate limiter for
// sensitive endpoints (login, register). One mutex, one map, no goroutines:
// expired buckets are swept lazily inside Allow(), so RAM stays bounded
// without any background task (00_AI_RULES.md §4 exception: none needed).
package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aetherdrive/internal/pkg/response"
)

type bucket struct {
	tokens   float64
	last     time.Time
	lastSeen time.Time
}

// RateLimiter allows perMinute requests/minute per IP with a burst equal to
// the per-minute budget.
type RateLimiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	perMinute float64
	lastSweep time.Time
}

// NewRateLimiter creates a limiter with the given per-IP request budget.
func NewRateLimiter(perMinute int) *RateLimiter {
	return &RateLimiter{
		buckets:   make(map[string]*bucket),
		perMinute: float64(perMinute),
		lastSweep: time.Now(),
	}
}

// Allow reports whether ip may consume one token right now.
func (rl *RateLimiter) Allow(ip string) bool {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Lazy global sweep: drop buckets idle for >10 minutes at most once/min.
	if now.Sub(rl.lastSweep) > time.Minute {
		for k, b := range rl.buckets {
			if now.Sub(b.lastSeen) > 10*time.Minute {
				delete(rl.buckets, k)
			}
		}
		rl.lastSweep = now
	}

	b, ok := rl.buckets[ip]
	if !ok {
		b = &bucket{tokens: rl.perMinute, last: now}
		rl.buckets[ip] = b
	}
	// Refill proportionally to elapsed time.
	b.tokens += now.Sub(b.last).Seconds() * (rl.perMinute / 60.0)
	if b.tokens > rl.perMinute {
		b.tokens = rl.perMinute
	}
	b.last = now
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Len returns the current number of tracked IPs (tests/diagnostics).
func (rl *RateLimiter) Len() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return len(rl.buckets)
}

// Middleware rejects over-budget requests with 429 rate_limited.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !rl.Allow(ClientIP(req)) {
			response.Fail(w, http.StatusTooManyRequests, "rate_limited", "too many requests, slow down")
			return
		}
		next.ServeHTTP(w, req)
	})
}

// trustProxy gates forwarded-header trust. Off by default: a direct-LAN
// client must never be able to spoof X-Forwarded-For to bypass lockout.
var trustProxy atomic.Bool

// SetTrustProxy toggles whether ClientIP honors forwarded headers. Called
// once at startup from the TRUST_PROXY config value.
func SetTrustProxy(v bool) { trustProxy.Store(v) }

// ClientIP extracts the peer IP (no port). By default the peer address is
// authoritative; forwarded headers are honored only when TRUST_PROXY=true.
func ClientIP(req *http.Request) string {
	if trustProxy.Load() {
		if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
			if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
				return stripPort(first)
			}
		}
		if xr := strings.TrimSpace(req.Header.Get("X-Real-IP")); xr != "" {
			return stripPort(xr)
		}
	}
	return stripPort(req.RemoteAddr)
}

func stripPort(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}
