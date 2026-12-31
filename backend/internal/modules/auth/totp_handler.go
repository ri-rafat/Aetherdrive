// Phase 11C: HTTP handlers for TOTP 2FA setup, enable, disable, and the
// public second-step login endpoint. Parse → service → envelope only.
package auth

import (
	"net/http"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

// Setup2FA handles POST /api/v1/auth/2fa/setup (RequireAuth).
func (h *Handler) Setup2FA(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	result, err := h.svc.Setup2FA(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}

// Enable2FA handles POST /api/v1/auth/2fa/enable (RequireAuth).
func (h *Handler) Enable2FA(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in Enable2FAInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Enable2FA(req.Context(), user, in, middleware.ClientIP(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}

// Disable2FA handles POST /api/v1/auth/2fa/disable (RequireAuth).
func (h *Handler) Disable2FA(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in Disable2FAInput
	if !decodeJSON(w, req, &in) {
		return
	}
	if err := h.svc.Disable2FA(req.Context(), user, in, middleware.ClientIP(req)); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"enabled": false})
}

// Login2FA handles POST /api/v1/auth/login/2fa (public, rate-limited).
func (h *Handler) Login2FA(w http.ResponseWriter, req *http.Request) {
	var in Login2FAInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Login2FA(req.Context(), in, metaFrom(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	if result.Token != "" {
		setSessionCookie(w, req, result.Token, result.ExpiresAt)
	}
	response.OK(w, result)
}
