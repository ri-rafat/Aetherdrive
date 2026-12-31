// Notifications service: creates, dedups, lists, and broadcasts in-app
// alerts. Implements the pkg/notifier contract so auth/admin/shares/uploads
// can fire events without importing this module (00_AI_RULES.md §1).
//
// Anti-spam: NotifyDeduplicated checks for an UNREAD row with the same
// dedup_key created within the last 30 minutes; when found it refreshes
// that row's body + created_at in place instead of inserting a duplicate.
// Every insert prunes the user's inbox to the newest 100 rows.
package notifications

import (
	"context"
	"database/sql"
	"log"
	"time"

	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/notifier"
)

// maxPerUser prunes each inbox to the newest N rows (SQLite stays tiny).
const maxPerUser = 100

// dedupWindow is the anti-spam lookback for NotifyDeduplicated.
const dedupWindow = 30 * time.Minute

// listLimit is how many rows GET /notifications returns.
const listLimit = 30

// Service is the notifications business-logic core.
type Service struct {
	repo *Repo
}

// NewService builds the notifications service.
func NewService(read, write *sql.DB) *Service {
	return &Service{repo: NewRepo(read, write)}
}

// compile-time proof the service satisfies the cross-module contract.
var _ notifier.Notifier = (*Service)(nil)

// ListPayload is the GET /notifications response body.
type ListPayload struct {
	UnreadCount int            `json:"unread_count"`
	Items       []Notification `json:"items"`
}

// NotifyUser creates one notification for a specific user (best-effort).
func (s *Service) NotifyUser(ctx context.Context, e notifier.Entry) {
	if e.UserID == "" {
		return
	}
	s.insert(ctx, notifier.Entry{
		UserID: e.UserID, Audience: orDefault(e.Audience, "user"),
		Category: orDefault(e.Category, "system"), Severity: orDefault(e.Severity, "info"),
		Title: e.Title, Body: e.Body, ActionURL: e.ActionURL, DedupKey: e.DedupKey,
	})
}

// NotifyAdmins creates one notification for EVERY active admin.
func (s *Service) NotifyAdmins(ctx context.Context, e notifier.Entry) {
	ids, err := s.repo.ListActiveAdminIDs(ctx)
	if err != nil {
		log.Printf("notifications: list admins failed: %v", err)
		return
	}
	for _, id := range ids {
		s.insert(ctx, notifier.Entry{
			UserID: id, Audience: "admin",
			Category: orDefault(e.Category, "system"), Severity: orDefault(e.Severity, "info"),
			Title: e.Title, Body: e.Body, ActionURL: e.ActionURL, DedupKey: e.DedupKey,
		})
	}
}

// NotifyDeduplicated applies the 30-minute anti-spam window: an unread row
// with the same dedup_key refreshes in place; otherwise a new row is created.
// Admin-audience entries (lockout alerts, low-disk) fan out to EVERY active
// admin with the dedup applied per-admin — previously they carried no UserID
// and were silently dropped by NotifyUser's empty-recipient guard.
func (s *Service) NotifyDeduplicated(ctx context.Context, e notifier.Entry) {
	if e.Audience == "admin" && e.UserID == "" {
		ids, err := s.repo.ListActiveAdminIDs(ctx)
		if err != nil {
			log.Printf("notifications: dedup admin fan-out failed: %v", err)
			return
		}
		for _, id := range ids {
			per := e
			per.UserID = id
			s.dedupFor(ctx, per)
		}
		return
	}
	s.dedupFor(ctx, e)
}

// dedupFor is the per-recipient dedup path (single inbox).
func (s *Service) dedupFor(ctx context.Context, e notifier.Entry) {
	if e.DedupKey == "" {
		s.NotifyUser(ctx, e)
		return
	}
	since := time.Now().UTC().Add(-dedupWindow).Format(time.RFC3339)
	existing, err := s.repo.FindRecentUnreadDedup(ctx, e.UserID, e.DedupKey, since)
	if err != nil {
		log.Printf("notifications: dedup lookup failed: %v", err)
		return
	}
	if existing != nil {
		if err := s.repo.TouchDedup(ctx, existing.ID, e.Body, time.Now().UTC().Format(time.RFC3339)); err != nil {
			log.Printf("notifications: dedup touch failed: %v", err)
		}
		return
	}
	s.NotifyUser(ctx, e)
}

// BroadcastAnnouncement fans one announcement out to "all" active users,
// one group ("group" + target_id), or one user ("user" + target_id).
// Returns the number of inboxes notified.
func (s *Service) BroadcastAnnouncement(ctx context.Context, target, targetID, severity, title, body string) int {
	var ids []string
	var err error
	switch target {
	case "all":
		ids, err = s.repo.ListActiveUserIDs(ctx)
	case "group":
		ids, err = s.repo.ListGroupMemberIDs(ctx, targetID)
	case "user":
		if s.repo.UserExists(ctx, targetID) {
			ids = []string{targetID}
		}
	default:
		return 0
	}
	if err != nil {
		log.Printf("notifications: broadcast targets failed: %v", err)
		return 0
	}
	for _, id := range ids {
		s.insert(ctx, notifier.Entry{
			UserID: id, Audience: "user", Category: "announcement",
			Severity: orDefault(severity, "info"), Title: title, Body: body,
		})
	}
	return len(ids)
}

// List returns the caller's unread count + newest notifications.
func (s *Service) List(ctx context.Context, userID string) (*ListPayload, error) {
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListForUser(ctx, userID, listLimit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Notification{}
	}
	return &ListPayload{UnreadCount: unread, Items: items}, nil
}

// MarkRead flips one notification to read (owner-scoped).
func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

// MarkAllRead flips every notification to read (owner-scoped).
func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// Delete removes one notification (owner-scoped).
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}

// insert creates one row and prunes the inbox (best-effort everywhere).
func (s *Service) insert(ctx context.Context, e notifier.Entry) {
	id, err := idgen.NewULID()
	if err != nil {
		log.Printf("notifications: id failed: %v", err)
		return
	}
	n := &Notification{
		ID: id, UserID: e.UserID, Audience: e.Audience, Category: e.Category,
		Severity: e.Severity, Title: e.Title, Body: e.Body,
		ActionURL: e.ActionURL, DedupKey: e.DedupKey,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.repo.Insert(ctx, n); err != nil {
		log.Printf("notifications: insert failed: %v", err)
		return
	}
	if err := s.repo.PruneUser(ctx, e.UserID, maxPerUser); err != nil {
		log.Printf("notifications: prune failed: %v", err)
	}
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
