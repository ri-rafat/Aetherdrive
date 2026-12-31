// Session SQL for the auth repository — queries only. Sessions store the
// SHA-256 hash of the opaque token, never the token itself.
package auth

import (
	"context"
	"database/sql"
	"errors"
)

// SessionRow is one sessions-table row joined with its user (for validation)
// or bare (for listing).
type SessionRow struct {
	ID        string
	UserID    string
	UserAgent string
	IPAddress string
	ExpiresAt string
	CreatedAt string
	User      *dbUser // populated by GetSessionForValidation only
}

// SessionParams carries a new session insert.
type SessionParams struct {
	ID        string
	UserID    string
	TokenHash string
	UserAgent string
	IPAddress string
	ExpiresAt string
	CreatedAt string
}

const sessionCols = `id, user_id, user_agent, ip_address, expires_at, created_at`

// InsertSession adds a session row on the write pool.
func (r *Repo) InsertSession(ctx context.Context, p SessionParams) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, user_agent, ip_address, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.UserID, p.TokenHash, p.UserAgent, p.IPAddress, p.ExpiresAt, p.CreatedAt)
	return err
}

// GetSessionForValidation loads a session by token hash plus its user row.
// Expiry / active / approved checks are the service's job, not SQL's.
func (r *Repo) GetSessionForValidation(ctx context.Context, tokenHash string) (*SessionRow, error) {
	q := `SELECT s.id, s.user_id, s.user_agent, s.ip_address, s.expires_at, s.created_at,
	             u.id, u.username, u.email, u.display_name, u.role, u.quota_bytes, u.used_bytes,
	             u.is_active, u.is_approved, u.created_at, u.updated_at, u.last_login_at,
	             u.phone, u.bio, u.timezone, u.avatar_version,
	             u.totp_secret_enc, u.totp_enabled, u.totp_backup_hashes, u.password_hash
	      FROM sessions s JOIN users u ON u.id = s.user_id
	      WHERE s.token_hash = ?`
	row := &SessionRow{}
	u, err := scanUserRow(func(dest ...interface{}) error {
		args := append([]interface{}{
			&row.ID, &row.UserID, &row.UserAgent, &row.IPAddress, &row.ExpiresAt, &row.CreatedAt,
		}, dest...)
		return r.Read.QueryRowContext(ctx, q, tokenHash).Scan(args...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.User = u
	return row, nil
}

// DeleteSession removes one session, scoped to its owner. Returns rows deleted.
func (r *Repo) DeleteSession(ctx context.Context, sessionID, userID string) (int64, error) {
	res, err := r.Write.ExecContext(ctx,
		"DELETE FROM sessions WHERE id = ? AND user_id = ?", sessionID, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteSessionsExcept removes all of a user's sessions except keepID
// ("password changed elsewhere" flow). Returns rows deleted.
func (r *Repo) DeleteSessionsExcept(ctx context.Context, userID, keepID string) (int64, error) {
	res, err := r.Write.ExecContext(ctx,
		"DELETE FROM sessions WHERE user_id = ? AND id <> ?", userID, keepID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteUserSessions removes every session of a user (disable / reset flows).
func (r *Repo) DeleteUserSessions(ctx context.Context, userID string) (int64, error) {
	res, err := r.Write.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ListUserSessions returns a user's sessions, newest first.
func (r *Repo) ListUserSessions(ctx context.Context, userID string) ([]SessionRow, error) {
	rows, err := r.Read.QueryContext(ctx,
		"SELECT "+sessionCols+" FROM sessions WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]SessionRow, 0)
	for rows.Next() {
		var s SessionRow
		if err := rows.Scan(&s.ID, &s.UserID, &s.UserAgent, &s.IPAddress, &s.ExpiresAt, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// DeleteExpiredSessions is login-time hygiene: drops dead rows so the
// sessions table stays small without a background janitor.
func (r *Repo) DeleteExpiredSessions(ctx context.Context, now string) error {
	_, err := r.Write.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", now)
	return err
}
