// Admin repository — SQL only (00_AI_RULES.md §1). User listing, filtering,
// updates, deletion, and storage aggregates. Reads on the read pool, writes
// on the single-writer pool. Every statement parameterized.
package admin

import (
	"context"
	"database/sql"
	"strings"

	"aetherdrive/internal/pkg/authctx"
)

// Repo executes admin SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the admin repository.
func NewRepo(read, write *sql.DB) *Repo {
	return &Repo{Read: read, Write: write}
}

const userCols = `id, username, email, display_name, role, quota_bytes, used_bytes,
	is_active, is_approved, created_at, updated_at, last_login_at, phone, bio, timezone, avatar_version`

// scanUser converts a scanned users row into the shared authctx entity.
func scanUser(scan func(dest ...interface{}) error) (*authctx.User, error) {
	var (
		u                authctx.User
		active, approved int
		lastLogin        sql.NullString
	)
	err := scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role,
		&u.QuotaBytes, &u.UsedBytes, &active, &approved,
		&u.CreatedAt, &u.UpdatedAt, &lastLogin, &u.Phone, &u.Bio, &u.Timezone, &u.AvatarVersion)
	u.ApplyAvatar()
	if err != nil {
		return nil, err
	}
	u.IsActive, u.IsApproved = active == 1, approved == 1
	if lastLogin.Valid {
		v := lastLogin.String
		u.LastLoginAt = &v
	}
	return &u, nil
}

// ListFilter narrows the admin user list.
type ListFilter struct {
	Status  string
	Query   string
	GroupID string
	Limit   int
	Offset  int
}

// statusClause returns the WHERE fragment (and args) for a status filter.
func statusClause(status string) (string, []interface{}) {
	switch status {
	case "active":
		return " WHERE is_active = 1 AND is_approved = 1", nil
	case "pending":
		return " WHERE is_approved = 0", nil
	case "disabled":
		return " WHERE is_active = 0", nil
	case "admins":
		return " WHERE role = 'admin' AND is_active = 1 AND is_approved = 1", nil
	case "recently_active":
		return " WHERE last_login_at IS NOT NULL AND last_login_at >= datetime('now','-30 days')", nil
	default:
		return "", nil
	}
}

// queryClause appends the optional search predicate to a WHERE base,
// preserving any args the base already carries.
func queryClause(base string, baseArgs []interface{}, q string) (string, []interface{}) {
	if q == "" {
		return base, baseArgs
	}
	like := "%" + strings.ToLower(q) + "%"
	frag := "(username LIKE ? OR email LIKE ? OR display_name LIKE ?)"
	args := append(append([]interface{}{}, baseArgs...), like, like, like)
	if base == "" {
		return " WHERE " + frag, args
	}
	return base + " AND " + frag, args
}

// groupFilterClause merges an optional group filter into the WHERE base.
func groupFilterClause(base, groupID string) (string, []interface{}) {
	if groupID == "" {
		return base, nil
	}
	frag := " EXISTS (SELECT 1 FROM user_groups ug WHERE ug.user_id = users.id AND ug.group_id = ?)"
	args := []interface{}{groupID}
	if base == "" {
		return " WHERE " + frag, args
	}
	return base + " AND " + frag, args
}

// ListUsers returns one page of users plus the total matching count.
func (r *Repo) ListUsers(ctx context.Context, f ListFilter) ([]authctx.User, int, error) {
	where, args := statusClause(f.Status)
	where, args = groupFilterClause(where, f.GroupID)
	where, args = queryClause(where, args, f.Query)

	var total int
	err := r.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM users"+where, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	limit, offset := f.Limit, f.Offset
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := "SELECT " + userCols + " FROM users" + where + " ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?"
	args = append(append([]interface{}{}, args...), limit, offset)
	rows, err := r.Read.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]authctx.User, 0, limit)
	for rows.Next() {
		u, err := scanUser(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := r.enrichGroups(ctx, users); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// enrichGroups fills each user's Groups list in one aggregate query.
func (r *Repo) enrichGroups(ctx context.Context, users []authctx.User) error {
	if len(users) == 0 {
		return nil
	}
	ids := make([]interface{}, 0, len(users))
	ph := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
		ph = append(ph, "?")
	}
	q := `SELECT ug.user_id, g.name FROM user_groups ug JOIN groups g ON g.id = ug.group_id
	      WHERE ug.user_id IN (` + strings.Join(ph, ",") + `) ORDER BY g.name COLLATE NOCASE`
	rows, err := r.Read.QueryContext(ctx, q, ids...)
	if err != nil {
		return err
	}
	defer rows.Close()
	byID := make(map[string][]string, len(users))
	for rows.Next() {
		var uid, name string
		if err := rows.Scan(&uid, &name); err != nil {
			return err
		}
		byID[uid] = append(byID[uid], name)
	}
	for i := range users {
		if g := byID[users[i].ID]; g != nil {
			users[i].Groups = g
		} else {
			users[i].Groups = []string{}
		}
	}
	return rows.Err()
}

// UserCounts holds the overview counters.
type UserCounts struct {
	Total   int `json:"total"`
	Active  int `json:"active"`
	Pending int `json:"pending"`
	Admins  int `json:"admins"`
}

// CountUsers aggregates total / active / pending / admin counts in one pass.
func (r *Repo) CountUsers(ctx context.Context) (UserCounts, error) {
	var c UserCounts
	q := `SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN is_active = 1 AND is_approved = 1 THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN is_approved = 0 THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN role = 'admin' AND is_active = 1 AND is_approved = 1 THEN 1 ELSE 0 END), 0)
		FROM users`
	err := r.Read.QueryRowContext(ctx, q).Scan(&c.Total, &c.Active, &c.Pending, &c.Admins)
	return c, err
}

// CountActiveAdmins counts admins that are both active and approved —
// the pool the last-admin protection guards.
func (r *Repo) CountActiveAdmins(ctx context.Context) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE role = 'admin' AND is_active = 1 AND is_approved = 1").Scan(&n)
	return n, err
}
