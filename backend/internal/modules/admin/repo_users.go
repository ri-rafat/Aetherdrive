// Admin repository, user row lookups/mutations + storage aggregates.
// Split from repo.go to keep every Go file within the 300-line budget.
package admin

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"aetherdrive/internal/pkg/authctx"
)

// GetUser loads one user by id (nil when missing).
func (r *Repo) GetUser(ctx context.Context, id string) (*authctx.User, error) {
	q := "SELECT " + userCols + " FROM users WHERE id = ?"
	u, err := scanUser(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

// UserUpdate carries optional field changes (nil = leave untouched).
type UserUpdate struct {
	DisplayName *string
	Role        *string
	QuotaBytes  *int64
	IsActive    *bool
	IsApproved  *bool
	Now         string
}

// UpdateUser applies the non-nil fields of u to one user row.
func (r *Repo) UpdateUser(ctx context.Context, id string, u UserUpdate) error {
	var sets []string
	var args []interface{}
	add := func(col string, val interface{}) {
		sets = append(sets, col+" = ?")
		args = append(args, val)
	}
	if u.DisplayName != nil {
		add("display_name", *u.DisplayName)
	}
	if u.Role != nil {
		add("role", *u.Role)
	}
	if u.QuotaBytes != nil {
		add("quota_bytes", *u.QuotaBytes)
	}
	if u.IsActive != nil {
		add("is_active", b2i(*u.IsActive))
	}
	if u.IsApproved != nil {
		add("is_approved", b2i(*u.IsApproved))
	}
	if len(sets) == 0 {
		return nil
	}
	add("updated_at", u.Now)
	args = append(args, id)
	q := "UPDATE users SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	_, err := r.Write.ExecContext(ctx, q, args...)
	return err
}

// DeleteUser removes the user row (sessions cascade via FK).
func (r *Repo) DeleteUser(ctx context.Context, id string) error {
	_, err := r.Write.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	return err
}

// UpdatePassword sets a new password hash (admin reset flow).
func (r *Repo) UpdatePassword(ctx context.Context, id, hash, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?", hash, now, id)
	return err
}

// DeleteUserSessions removes every session of a user (instant revocation).
func (r *Repo) DeleteUserSessions(ctx context.Context, userID string) (int64, error) {
	res, err := r.Write.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// StorageTotals sums allocated (finite quotas only), used bytes, and the
// number of unlimited-quota users.
func (r *Repo) StorageTotals(ctx context.Context) (allocated, used int64, unlimited int, err error) {
	q := `SELECT COALESCE(SUM(CASE WHEN quota_bytes > 0 THEN quota_bytes ELSE 0 END), 0),
	             COALESCE(SUM(used_bytes), 0),
	             COALESCE(SUM(CASE WHEN quota_bytes < 0 THEN 1 ELSE 0 END), 0)
	      FROM users`
	err = r.Read.QueryRowContext(ctx, q).Scan(&allocated, &used, &unlimited)
	return
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
