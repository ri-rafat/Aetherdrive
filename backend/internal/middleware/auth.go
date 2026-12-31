// Authentication middleware: extracts the opaque session token from the
// HttpOnly cookie (aether_session) or the Authorization: Bearer header,
// validates it through the injected SessionValidator, and puts the
// authenticated user into the request context. RequireAdmin gates on the
// user's role. Standard net/http only (00_AI_RULES.md §2).
package middleware

import (
	"context"
	"net/http"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/response"
)

// SessionCookieName is the opaque-token cookie set by login/setup/register.
const SessionCookieName = "aether_session"

// SessionValidator is implemented by the auth module's service. It resolves
// a raw token to a user, enforcing expiry, is_active, and is_approved on
// every call — disabling or unapproving a user revokes access instantly.
type SessionValidator interface {
	ValidateSession(ctx context.Context, rawToken string) (*authctx.User, error)
}

// RequireAuth authenticates the request and injects the user into ctx.
// Unauthenticated or revoked sessions get 401 unauthorized.
func RequireAuth(v SessionValidator) func(http.Handler) http.Handler {
	return RequireAuthWithPresence(v, nil)
}

// RequireAuthWithPresence is RequireAuth plus the Phase 6A live presence
// hook: touch may be nil. When set, every validated request records the
// user's presence (in-memory; DB flush is throttled inside the tracker).
func RequireAuthWithPresence(v SessionValidator, touch func(*authctx.User, *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			token := extractToken(req)
			if token == "" {
				response.Fail(w, http.StatusUnauthorized, "unauthorized", "authentication required")
				return
			}
			user, err := v.ValidateSession(req.Context(), token)
			if err != nil {
				response.Fail(w, http.StatusUnauthorized, "unauthorized", "invalid or expired session")
				return
			}
			if touch != nil {
				touch(user, req)
			}
			next.ServeHTTP(w, req.WithContext(authctx.WithUser(req.Context(), user)))
		})
	}
}

// RequireAdmin must run after RequireAuth. Non-admins get 403 forbidden.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user, ok := authctx.FromContext(req.Context())
		if !ok {
			apierr.Write(w, apierr.Unauthorized("unauthorized", "authentication required"))
			return
		}
		if !user.IsAdmin() {
			apierr.Write(w, apierr.Forbidden("forbidden", "admin role required"))
			return
		}
		next.ServeHTTP(w, req)
	})
}

// extractToken reads the session cookie first, then the Bearer header
// (API clients and tests use Bearer; browsers use the cookie).
func extractToken(req *http.Request) string {
	if cookie, err := req.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	auth := req.Header.Get("Authorization")
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}
