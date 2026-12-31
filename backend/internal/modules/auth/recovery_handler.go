// Password-recovery HTTP handlers (Phase 8C-2): parse, rate-limit, call the
// service, write the envelope. Public endpoints are IP + identifier limited.
package auth

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

// recoveryLimiter is a tiny in-memory sliding-window limiter keyed by
// "<ip>|<identifier>" (no goroutines; lazy sweep keeps RAM bounded).
type recoveryLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	lastAt time.Time
}

func newRecoveryLimiter() *recoveryLimiter {
	return &recoveryLimiter{hits: map[string][]time.Time{}, lastAt: time.Now()}
}

// allow reports whether key has < max hits in the trailing window.
func (l *recoveryLimiter) allow(key string, max int, window time.Duration) bool {
	now := time.Now()
	cutoff := now.Add(-window)
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastAt) > 10*time.Minute {
		l.lastAt = now
		for k, ts := range l.hits {
			if len(ts) == 0 || ts[len(ts)-1].Before(cutoff) {
				delete(l.hits, k)
			}
		}
	}
	ts := l.hits[key]
	kept := ts[:0]
	for _, t := range ts {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

var recoveryGuard = newRecoveryLimiter()

func recoveryKey(req *http.Request, ident string) string {
	return middleware.ClientIP(req) + "|" + NormalizeIdent(ident)
}

func tooManyRequests(w http.ResponseWriter) {
	response.Fail(w, http.StatusTooManyRequests, "too_many_requests",
		"too many reset requests — wait a few minutes and try again")
}

// ForgotPassword handles POST /api/v1/auth/forgot-password.
func (h *Handler) ForgotPassword(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Identifier string `json:"identifier"`
	}
	if !decodeJSON(w, req, &in) {
		return
	}
	if !recoveryGuard.allow(recoveryKey(req, in.Identifier), 5, 15*time.Minute) {
		tooManyRequests(w)
		return
	}
	payload := h.svc.ForgotPassword(req.Context(), in.Identifier, middleware.ClientIP(req))
	response.OK(w, payload)
}

// ResetPassword handles POST /api/v1/auth/reset-password.
func (h *Handler) ResetPassword(w http.ResponseWriter, req *http.Request) {
	var in ResetInput
	if !decodeJSON(w, req, &in) {
		return
	}
	if !recoveryGuard.allow("reset:"+middleware.ClientIP(req), 12, 15*time.Minute) {
		tooManyRequests(w)
		return
	}
	payload, err := h.svc.ResetPassword(req.Context(), in, middleware.ClientIP(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// RequestAdminReset handles POST /api/v1/auth/forgot-password/request-admin.
func (h *Handler) RequestAdminReset(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Identifier string `json:"identifier"`
		Note       string `json:"note"`
	}
	if !decodeJSON(w, req, &in) {
		return
	}
	if !recoveryGuard.allow("admin-req:"+recoveryKey(req, in.Identifier), 5, 15*time.Minute) {
		tooManyRequests(w)
		return
	}
	payload := h.svc.RequestAdminReset(req.Context(), in.Identifier, strings.TrimSpace(in.Note), middleware.ClientIP(req))
	response.OK(w, payload)
}

// GenerateRecoveryCode handles POST /api/v1/auth/recovery-code/generate.
func (h *Handler) GenerateRecoveryCode(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in struct {
		CurrentPassword string `json:"current_password"`
	}
	if !decodeJSON(w, req, &in) {
		return
	}
	if !recoveryGuard.allow("gen:"+user.ID, 10, 15*time.Minute) {
		tooManyRequests(w)
		return
	}
	payload, err := h.svc.GenerateRecoveryCode(req.Context(), user, in.CurrentPassword, middleware.ClientIP(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}
