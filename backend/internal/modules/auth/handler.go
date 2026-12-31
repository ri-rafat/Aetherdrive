// Auth HTTP handlers — parse, call service, write envelope. No business
// logic here (00_AI_RULES.md §1). Routes are registered in cmd/server.
package auth

import (
	"net/http"
	"time"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// decodeJSON is a thin alias so handler bodies stay terse.
var decodeJSON = httpx.DecodeJSON

// Handler serves the /api/v1/auth/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the auth handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Status handles GET /api/v1/auth/status (public bootstrap probe).
func (h *Handler) Status(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.Status(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// Setup handles POST /api/v1/auth/setup (first-run admin creation).
func (h *Handler) Setup(w http.ResponseWriter, req *http.Request) {
	var in SetupInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Setup(req.Context(), in, metaFrom(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	setSessionCookie(w, req, result.Token, result.ExpiresAt)
	response.OK(w, result)
}

// Register handles POST /api/v1/auth/register (public signup).
func (h *Handler) Register(w http.ResponseWriter, req *http.Request) {
	var in RegisterInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Register(req.Context(), in, metaFrom(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	if result.Token != "" { // auto-approved: issue the session cookie too
		setSessionCookie(w, req, result.Token, result.ExpiresAt)
	}
	response.OK(w, result)
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, req *http.Request) {
	var in LoginInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Login(req.Context(), in, metaFrom(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	if result.Token != "" { // empty when requires_2fa: no session until the code verifies
		setSessionCookie(w, req, result.Token, result.ExpiresAt)
	}
	response.OK(w, result)
}

// Logout handles POST /api/v1/auth/logout.
func (h *Handler) Logout(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Logout(req.Context(), user, middleware.ClientIP(req)); err != nil {
		apierr.Write(w, err)
		return
	}
	clearSessionCookie(w)
	response.OK(w, map[string]bool{"logged_out": true})
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.Me(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// ChangePassword handles PATCH /api/v1/auth/password.
func (h *Handler) ChangePassword(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in ChangePasswordInput
	if !decodeJSON(w, req, &in) {
		return
	}
	if err := h.svc.ChangePassword(req.Context(), user, in, middleware.ClientIP(req)); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"changed": true})
}

// UpdateProfile handles PATCH /api/v1/auth/profile (display name).
func (h *Handler) UpdateProfile(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in UpdateProfileInput
	if !decodeJSON(w, req, &in) {
		return
	}
	updated, err := h.svc.UpdateProfile(req.Context(), user, in, middleware.ClientIP(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"user": updated})
}

// ListSessions handles GET /api/v1/auth/sessions.
func (h *Handler) ListSessions(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	sessions, err := h.svc.ListSessions(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"sessions": sessions})
}

// RevokeSession handles DELETE /api/v1/auth/sessions/{id}.
func (h *Handler) RevokeSession(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	id := req.PathValue("id")
	if err := h.svc.RevokeSession(req.Context(), user, id); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"revoked": true})
}

// --- helpers ---------------------------------------------------------------

func metaFrom(req *http.Request) RequestMeta {
	return RequestMeta{
		UserAgent: req.Header.Get("User-Agent"),
		IP:        middleware.ClientIP(req),
	}
}

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAuth guarantees non-nil on protected routes
}

func setSessionCookie(w http.ResponseWriter, req *http.Request, token, expiresAt string) {
	cookie := &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   req.TLS != nil || req.Header.Get("X-Forwarded-Proto") == "https",
	}
	if t, err := time.Parse(time.RFC3339, expiresAt); err == nil {
		cookie.Expires = t
		cookie.MaxAge = int(time.Until(t).Seconds())
	}
	http.SetCookie(w, cookie)
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}
