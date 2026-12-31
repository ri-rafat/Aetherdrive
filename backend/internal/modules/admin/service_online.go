// service_online.go — Phase 6A live online users monitor. Merges the auth
// module's in-memory presence snapshot with the active users table; strictly
// admin-gated at the route level (RequireAdmin returns 403 to non-admins).
package admin

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"aetherdrive/internal/pkg/authctx"
)

// OnlineWindow mirrors auth.OnlineWindow: seen within 3 minutes = online.
const onlineWindow = 3 * time.Minute

// OnlineUserRow is one entry of the admin online-users payload.
type OnlineUserRow struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	HasAvatar   bool   `json:"has_avatar"`
	AvatarURL   string `json:"avatar_url"`
	IsOnline    bool   `json:"is_online"`
	LastSeenAt  string `json:"last_seen_at"`
	IPAddress   string `json:"ip_address"`
	DeviceLabel string `json:"device_label"`
	sortKey     int64  // 0 = online, else unix seconds of last seen (oldest first)
}

// OnlineUsersPayload is the GET /admin/online-users response body.
type OnlineUsersPayload struct {
	Users       []OnlineUserRow `json:"users"`
	OnlineCount int             `json:"online_count"`
	TotalActive int             `json:"total_active"`
}

// OnlineUsers lists every active user sorted online-first, enriched with
// live presence (IP + device label) from the in-memory tracker.
func (s *Service) OnlineUsers(ctx context.Context) (*OnlineUsersPayload, error) {
	type row struct {
		id, username, email, displayName, role, avatarVersion, lastSeen string
	}
	rows, err := s.repo.Read.QueryContext(ctx, `
		SELECT id, username, email, display_name, role, avatar_version,
		       COALESCE(last_seen_at, '')
		FROM users WHERE is_active = 1 AND is_approved = 1
		ORDER BY display_name, username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	presence := s.authSvc.PresenceSnapshot()
	now := time.Now()
	out := make([]OnlineUserRow, 0, 16)
	online := 0
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.username, &r.email, &r.displayName,
			&r.role, &r.avatarVersion, &r.lastSeen); err != nil {
			return nil, err
		}
		u := OnlineUserRow{
			ID: r.id, Username: r.username, DisplayName: r.displayName,
			Email: r.email, Role: r.role,
			HasAvatar:  r.avatarVersion != "",
			LastSeenAt: r.lastSeen,
		}
		if u.HasAvatar {
			u.AvatarURL = "/api/v1/users/" + r.id + "/avatar?v=" + r.avatarVersion
		}
		if p, ok := presence[r.id]; ok {
			u.IPAddress = p.IPAddress
			u.DeviceLabel = p.DeviceLabel
			if now.Sub(p.LastSeen) <= onlineWindow {
				u.IsOnline = true
				u.LastSeenAt = p.LastSeen.UTC().Format(time.RFC3339)
			} else if u.LastSeenAt == "" {
				u.LastSeenAt = p.LastSeen.UTC().Format(time.RFC3339)
			}
			u.sortKey = p.LastSeen.Unix()
		} else if t, perr := time.Parse(time.RFC3339, r.lastSeen); perr == nil {
			u.sortKey = t.Unix()
		} else {
			u.sortKey = 0
		}
		if u.IsOnline {
			online++
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Online first (freshest first), then offline (most recent activity first).
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsOnline != out[j].IsOnline {
			return out[i].IsOnline
		}
		return out[i].sortKey > out[j].sortKey
	})
	for i := range out {
		out[i].sortKey = 0
	}
	return &OnlineUsersPayload{Users: out, OnlineCount: online, TotalActive: len(out)}, nil
}

// compile-time guard: authctx stays imported for future envelope reuse.
var _ = authctx.User{}
var _ = sql.ErrNoRows
