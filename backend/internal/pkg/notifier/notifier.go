// Package notifier defines the tiny cross-module notification contract
// (Phase 6A). Modules (auth, admin, shares, uploads) inject the concrete
// implementation from internal/modules/notifications through this interface
// — no module-to-module imports (00_AI_RULES.md §1).
package notifier

import "context"

// Entry is one notification to create. Audience routes it to the user's
// Personal or Admin inbox; a non-empty DedupKey arms the 30-minute
// anti-spam window (see NotifyDeduplicated).
type Entry struct {
	UserID    string // recipient (or one admin when targeting admins)
	Audience  string // "user" | "admin"
	Category  string // approval|security|system|share|upload|quota|announcement
	Severity  string // info | warning | danger
	Title     string
	Body      string
	ActionURL string
	DedupKey  string
}

// Notifier is the notification service surface used by other modules.
// All methods are best-effort: failures are logged, never returned.
type Notifier interface {
	// NotifyUser creates one notification for a specific user.
	NotifyUser(ctx context.Context, e Entry)
	// NotifyAdmins creates one notification for EVERY active admin.
	NotifyAdmins(ctx context.Context, e Entry)
	// NotifyDeduplicated creates the notification only when no unread row
	// with the same dedup_key was created in the last 30 minutes; otherwise
	// it refreshes that row's body + created_at in place (anti-spam).
	NotifyDeduplicated(ctx context.Context, e Entry)
	// BroadcastAnnouncement fans one announcement out to all active users,
	// one group, or one user (admin composer endpoint).
	BroadcastAnnouncement(ctx context.Context, target, targetID, severity, title, body string) int
}
