// Notifications repository — SQL only for the notifications table plus the
// small audience lookups (admins, group members) the service needs. All
// statements parameterized; timestamps are RFC3339 UTC strings.
package notifications

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// Repo executes notification SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the notifications repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

// Notification is one in-app alert row.
type Notification struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Audience  string `json:"audience"`
	Category  string `json:"category"`
	Severity  string `json:"severity"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	ActionURL string `json:"action_url"`
	DedupKey  string `json:"-"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

const notifCols = `id, user_id, audience, category, severity, title, body,
	action_url, dedup_key, is_read, created_at`

func scanNotif(scan func(dest ...interface{}) error) (*Notification, error) {
	var n Notification
	var isRead int
	err := scan(&n.ID, &n.UserID, &n.Audience, &n.Category, &n.Severity,
		&n.Title, &n.Body, &n.ActionURL, &n.DedupKey, &isRead, &n.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	n.IsRead = isRead == 1
	return &n, nil
}

// Insert adds one notification row.
func (r *Repo) Insert(ctx context.Context, n *Notification) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO notifications
			(id, user_id, audience, category, severity, title, body,
			 action_url, dedup_key, is_read, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)`,
		n.ID, n.UserID, n.Audience, n.Category, n.Severity, n.Title, n.Body,
		n.ActionURL, n.DedupKey, n.CreatedAt)
	return err
}

// FindRecentUnreadDedup returns the newest unread row with the same
// dedup_key created at or after `since` (RFC3339), or nil.
func (r *Repo) FindRecentUnreadDedup(ctx context.Context, userID, dedupKey, since string) (*Notification, error) {
	q := "SELECT " + notifCols + ` FROM notifications
		WHERE user_id = ? AND dedup_key = ? AND is_read = 0 AND created_at >= ?
		ORDER BY created_at DESC LIMIT 1`
	return scanNotif(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, userID, dedupKey, since).Scan(dest...)
	})
}

// TouchDedup refreshes an existing row's body + created_at in place
// (the anti-spam "update instead of duplicate" path).
func (r *Repo) TouchDedup(ctx context.Context, id, body, createdAt string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE notifications SET body = ?, created_at = ? WHERE id = ?",
		body, createdAt, id)
	return err
}

// ListForUser returns the newest notifications for one user.
func (r *Repo) ListForUser(ctx context.Context, userID string, limit int) ([]Notification, error) {
	q := "SELECT " + notifCols + ` FROM notifications WHERE user_id = ?
		ORDER BY created_at DESC, id DESC LIMIT ?`
	rows, err := r.Read.QueryContext(ctx, q, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Notification, 0, limit)
	for rows.Next() {
		n, err := scanNotif(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		if n != nil {
			out = append(out, *n)
		}
	}
	return out, rows.Err()
}

// UnreadCount counts a user's unread notifications.
func (r *Repo) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0",
		userID).Scan(&n)
	return n, err
}

// MarkRead flips one owned notification to read.
func (r *Repo) MarkRead(ctx context.Context, userID, id string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// MarkAllRead flips every owned notification to read.
func (r *Repo) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0", userID)
	return err
}

// Delete removes one owned notification.
func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	_, err := r.Write.ExecContext(ctx,
		"DELETE FROM notifications WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// PruneUser keeps only the newest maxPerUser rows for one user so SQLite
// stays tiny (call after every insert).
func (r *Repo) PruneUser(ctx context.Context, userID string, maxPerUser int) error {
	_, err := r.Write.ExecContext(ctx, `
		DELETE FROM notifications WHERE user_id = ? AND id NOT IN (
			SELECT id FROM notifications WHERE user_id = ?
			ORDER BY created_at DESC, id DESC LIMIT ?)`,
		userID, userID, maxPerUser)
	return err
}

// ListActiveAdminIDs returns every active+approved admin id.
func (r *Repo) ListActiveAdminIDs(ctx context.Context) ([]string, error) {
	return r.listIDs(ctx, "SELECT id FROM users WHERE role = 'admin' AND is_active = 1 AND is_approved = 1")
}

// ListActiveUserIDs returns every active+approved non-admin id.
func (r *Repo) ListActiveUserIDs(ctx context.Context) ([]string, error) {
	return r.listIDs(ctx, "SELECT id FROM users WHERE role = 'user' AND is_active = 1 AND is_approved = 1")
}

// ListGroupMemberIDs returns the active members of one group.
func (r *Repo) ListGroupMemberIDs(ctx context.Context, groupID string) ([]string, error) {
	return r.listIDs(ctx, `SELECT user_id FROM user_groups WHERE group_id = ?
		AND user_id IN (SELECT id FROM users WHERE is_active = 1 AND is_approved = 1)`, groupID)
}

func (r *Repo) listIDs(ctx context.Context, query string, args ...interface{}) ([]string, error) {
	rows, err := r.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0, 8)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// UserExists reports whether an active user id exists.
func (r *Repo) UserExists(ctx context.Context, userID string) bool {
	var n int
	_ = r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE id = ? AND is_active = 1", userID).Scan(&n)
	return n == 1 && strings.TrimSpace(userID) != ""
}
