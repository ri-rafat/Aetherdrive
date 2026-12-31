package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPTrustProxy(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.5:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.5")
	req.Header.Set("X-Real-IP", "198.51.100.7")

	t.Cleanup(func() { SetTrustProxy(false) })

	SetTrustProxy(false)
	if got := ClientIP(req); got != "10.0.0.5" {
		t.Fatalf("trust_proxy=false must ignore forwarded headers, got %q", got)
	}

	SetTrustProxy(true)
	if got := ClientIP(req); got != "203.0.113.9" {
		t.Fatalf("trust_proxy=true must use first X-Forwarded-For hop, got %q", got)
	}

	req.Header.Del("X-Forwarded-For")
	if got := ClientIP(req); got != "198.51.100.7" {
		t.Fatalf("trust_proxy=true must fall back to X-Real-IP, got %q", got)
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/health", nil))
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" ||
		rec.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("unexpected security headers: %v", rec.Header())
	}
}
