// repo_events.go — share analytics counters, the auto-capped event log
// (last 200 events per share keep SQLite tiny), privacy share counts, and
// the safe user/group autocomplete lookups for the Share modal.
package shares

import (
	"context"
	"database/sql"
)

const maxEventsPerShare = 200

// LogEvent appends one analytics event and prunes the share's log to the
// newest 200 rows in the same call. Best-effort: failures never break the
// request that triggered the event.
func (r *Repo) LogEvent(ctx context.Context, shareID, eventType, fileName string, bytes int64, ip, ua string) {
	id, err := newULID()
	if err != nil {
		return
	}
	now := NowRFC3339()
	_, err = r.Write.ExecContext(ctx, `
		INSERT INTO share_events (id, share_id, event_type, file_name,
			bytes_transferred, ip_address, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, shareID, eventType, fileName, bytes, ip, ua, now)
	if err != nil {
		return
	}
	_, _ = r.Write.ExecContext(ctx, `
		DELETE FROM share_events WHERE share_id = ? AND id NOT IN (
			SELECT id FROM share_events WHERE share_id = ?
			ORDER BY created_at DESC, id DESC LIMIT ?)`,
		shareID, shareID, maxEventsPerShare)
}

// ListEvents returns the newest events for one share (analytics drawer).
func (r *Repo) ListEvents(ctx context.Context, shareID string, limit int) ([]ShareEvent, error) {
	rows, err := r.Read.QueryContext(ctx, `
		SELECT id, share_id, event_type, file_name, bytes_transferred,
			ip_address, user_agent, created_at
		FROM share_events WHERE share_id = ?
		ORDER BY created_at DESC, id DESC LIMIT ?`, shareID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ShareEvent, 0, 16)
	for rows.Next() {
		var e ShareEvent
		if err := rows.Scan(&e.ID, &e.ShareID, &e.EventType, &e.FileName,
			&e.Bytes, &e.IPAddress, &e.UserAgent, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UniqueIPs counts distinct IPs that touched the share (analytics KPI).
func (r *Repo) UniqueIPs(ctx context.Context, shareID string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT ip_address) FROM share_events WHERE share_id = ? AND ip_address <> ''",
		shareID).Scan(&n)
	return n, err
}

// TouchView records a view: counter + last-access timestamp.
func (r *Repo) TouchView(ctx context.Context, shareID string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE shares SET view_count = view_count + 1, last_accessed_at = ?
		WHERE id = ?`, NowRFC3339(), shareID)
	return err
}

// TouchDownload records one completed download with its served bytes.
func (r *Repo) TouchDownload(ctx context.Context, shareID string, bytes int64) error {
	now := NowRFC3339()
	_, err := r.Write.ExecContext(ctx, `
		UPDATE shares SET download_count = download_count + 1,
			total_bytes_served = total_bytes_served + ?, last_accessed_at = ?
		WHERE id = ?`, bytes, now, shareID)
	return err
}

// ShareCounts returns the owner's live summary for the Privacy page:
// active public links and the number of distinct people they shared with.
func (r *Repo) ShareCounts(ctx context.Context, userID string) (links, people int, err error) {
	err = r.Read.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN share_type = 'public' THEN 1 ELSE 0 END), 0),
			(SELECT COUNT(DISTINCT target_user_id) FROM shares
			 WHERE owner_id = ? AND share_type = 'user' AND is_active = 1
			   AND target_user_id IS NOT NULL AND target_user_id <> '')
		FROM shares WHERE owner_id = ? AND is_active = 1`, userID, userID).
		Scan(&links, &people)
	return links, people, err
}

// RecipientUser is one safe autocomplete match for the Share modal.
type RecipientUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	HasAvatar   bool   `json:"has_avatar"`
	AvatarURL   string `json:"avatar_url"`
}

// RecipientGroup is one safe group match for the Share modal.
type RecipientGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SearchUsers returns up to 10 active, approved users matching q.
func (r *Repo) SearchUsers(ctx context.Context, q string) ([]RecipientUser, error) {
	like := "%" + q + "%"
	rows, err := r.Read.QueryContext(ctx, `
		SELECT id, username, COALESCE(NULLIF(display_name,''), username, ''),
			COALESCE(avatar_version,'')
		FROM users
		WHERE is_active = 1 AND is_approved = 1
			AND (username LIKE ? OR display_name LIKE ?)
		ORDER BY username LIMIT 10`, like, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]RecipientUser, 0, 8)
	for rows.Next() {
		var u RecipientUser
		var avatar string
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &avatar); err != nil {
			return nil, err
		}
		u.HasAvatar = avatar != ""
		if u.HasAvatar {
			u.AvatarURL = "/api/v1/users/" + u.ID + "/avatar?v=" + avatar
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SearchGroups returns up to 10 groups whose name matches q.
func (r *Repo) SearchGroups(ctx context.Context, q string) ([]RecipientGroup, error) {
	like := "%" + q + "%"
	rows, err := r.Read.QueryContext(ctx, `
		SELECT id, name FROM groups WHERE name LIKE ? ORDER BY name LIMIT 10`, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]RecipientGroup, 0, 4)
	for rows.Next() {
		var g RecipientGroup
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// UserExists reports whether a live, approved user with this id exists —
// the guard behind internal user shares.
func (r *Repo) UserExists(ctx context.Context, id string) (bool, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE id = ? AND is_active = 1 AND is_approved = 1", id).Scan(&n)
	return n > 0, err
}

// GroupExists reports whether a group with this id exists.
func (r *Repo) GroupExists(ctx context.Context, id string) (bool, error) {
	var n int
	err := r.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM groups WHERE id = ?", id).Scan(&n)
	return n > 0, err
}

// userGroupIDs returns the group ids a user belongs to.
func (r *Repo) userGroupIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.Read.QueryContext(ctx,
		"SELECT group_id FROM user_groups WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0, 4)
	for rows.Next() {
		var g string
		if err := rows.Scan(&g); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// scanNull helpers keep the events repo self-contained.
var _ = sql.ErrNoRows
