package auth

import (
	"context"
	"database/sql"
	"strings"
)

// ProfileUpdate carries optional profile field changes.
type ProfileUpdate struct {
	DisplayName *string
	Phone       *string
	Bio         *string
	Timezone    *string
	Username    *string
	Email       *string
	Now         string
}

func (r *Repo) UpdateProfileFields(ctx context.Context, userID string, u ProfileUpdate) error {
	var sets []string
	var args []interface{}
	add := func(col string, v interface{}) { sets = append(sets, col+" = ?"); args = append(args, v) }
	if u.DisplayName != nil {
		add("display_name", *u.DisplayName)
	}
	if u.Phone != nil {
		add("phone", *u.Phone)
	}
	if u.Bio != nil {
		add("bio", *u.Bio)
	}
	if u.Timezone != nil {
		add("timezone", *u.Timezone)
	}
	if u.Username != nil {
		add("username", *u.Username)
	}
	if u.Email != nil {
		add("email", *u.Email)
	}
	if len(sets) == 0 {
		return nil
	}
	add("updated_at", u.Now)
	args = append(args, userID)
	_, err := r.Write.ExecContext(ctx, "UPDATE users SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (r *Repo) SetAvatarVersion(ctx context.Context, userID, version, now string) error {
	_, err := r.Write.ExecContext(ctx, "UPDATE users SET avatar_version = ?, updated_at = ? WHERE id = ?", version, now, userID)
	return err
}

func (r *Repo) UserGroupNames(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.Read.QueryContext(ctx, `SELECT g.name FROM user_groups ug JOIN groups g ON g.id=ug.group_id WHERE ug.user_id=? ORDER BY g.name COLLATE NOCASE`, userID)
	if err != nil {
		return []string{}, nil
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err == nil {
			out = append(out, n)
		}
	}
	return out, rows.Err()
}

func (r *Repo) AssignGroupByName(ctx context.Context, userID, groupName string) error {
	var gid string
	err := r.Read.QueryRowContext(ctx, "SELECT id FROM groups WHERE name = ? COLLATE NOCASE", groupName).Scan(&gid)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = r.Write.ExecContext(ctx, "INSERT OR IGNORE INTO user_groups(user_id,group_id) VALUES(?,?)", userID, gid)
	return err
}

func (r *Repo) ListActiveAdmins(ctx context.Context) ([]*dbUser, error) {
	q := "SELECT " + userCols + ", password_hash FROM users WHERE role='admin' AND is_active=1 AND is_approved=1 ORDER BY display_name, username"
	rows, err := r.Read.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*dbUser{}
	for rows.Next() {
		u, err := scanUserRow(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ExistsIdentForOther checks taken by a different user.
func (r *Repo) ExistsIdentForOther(ctx context.Context, excludeID, username, email string) (bool, bool, error) {
	var ut, et bool
	err := r.Read.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE username=? AND id<>?), EXISTS(SELECT 1 FROM users WHERE email=? AND id<>?)",
		username, excludeID, email, excludeID).Scan(&ut, &et)
	return ut, et, err
}
