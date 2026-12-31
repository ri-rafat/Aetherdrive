// service_presence.go \u2014 Phase 6A presence passthroughs + lockout alert
// (split from service.go for the 300-line budget).
package auth

import (
	"context"

	"aetherdrive/internal/pkg/notifier"
)

// TouchLastSeen stamps users.last_seen_at (called by the throttled presence
// flush callback wired in cmd/server/main.go).
func (s *Service) TouchLastSeen(ctx context.Context, userID, now string) error {
	return s.repo.TouchLastSeen(ctx, userID, now)
}

// PresenceSnapshot exposes the live in-memory presence map (admin module).
func (s *Service) PresenceSnapshot() map[string]PresenceInfo {
	if s.presence == nil {
		return map[string]PresenceInfo{}
	}
	return s.presence.Snapshot()
}

// TouchPresence records one authenticated request (called by the auth
// middleware on every validated session — zero DB write per request).
func (s *Service) TouchPresence(userID, ip, userAgent string) {
	if s.presence != nil {
		s.presence.Touch(userID, ip, userAgent)
	}
}

// notifyLockout sends the deduplicated brute-force lockout alert to admins.
func (s *Service) notifyLockout(ctx context.Context, ident string) {
	if s.notify == nil {
		return
	}
	s.notify.NotifyDeduplicated(ctx, notifier.Entry{
		Audience: "admin", Category: "security", Severity: "danger",
		Title:     "Account lockout triggered",
		Body:      "Too many failed sign-in attempts locked \"" + ident + "\" after the configured limit.",
		ActionURL: "/admin/logs",
		DedupKey:  "lockout:" + ident,
	})
}
