// Auth repository — SQL only (00_AI_RULES.md §1). Reads go to the read
// pool, every mutation to the single-writer write pool. All statements are
// parameterized; timestamps are RFC3339 UTC strings written by the service.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"aetherdrive/internal/pkg/authctx"
)

// Repo executes auth-related SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the auth repository.
func NewRepo(read, write *sql.DB) *Repo {
	return &Repo{Read: read, Write: write}
}

// dbUser is a users-row plus the secret columns (never leave the module).
type dbUser struct {
	authctx.User
	PasswordHash     string
	TOTPSecretEnc    string
	TOTPBackupHashes string
	TOTPEnabled      bool
}

const userCols = `id, username, email, display_name, role, quota_bytes, used_bytes,
	is_active, is_approved, created_at, updated_at, last_login_at, phone, bio, timezone, avatar_version,
	totp_secret_enc, totp_enabled, totp_backup_hashes`

// scanUserRow adapts a generic Scan into a dbUser. The scan callback receives
// the 13 user-column pointers (including password_hash) and may prepend
// extra leading columns (e.g. session fields in the validation join).
func scanUserRow(scan func(dest ...interface{}) error) (*dbUser, error) {
	var (
		u                dbUser
		active, approved int
		totpOn           int
		lastLogin        sql.NullString
	)
	err := scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role,
		&u.QuotaBytes, &u.UsedBytes, &active, &approved,
		&u.CreatedAt, &u.UpdatedAt, &lastLogin, &u.Phone, &u.Bio, &u.Timezone, &u.AvatarVersion,
		&u.TOTPSecretEnc, &totpOn, &u.TOTPBackupHashes, &u.PasswordHash)
	if err != nil {
		return nil, err
	}
	u.ApplyAvatar()
	u.IsActive, u.IsApproved = active == 1, approved == 1
	u.TOTPEnabled = totpOn == 1
	if lastLogin.Valid {
		v := lastLogin.String
		u.LastLoginAt = &v
	}
	return &u, nil
}

// FileEncryptionCounts returns the user's (encrypted, total) file counts
// for the live Privacy encryption coverage indicator.
func (r *Repo) FileEncryptionCounts(ctx context.Context, userID string) (encrypted, total int, err error) {
	err = r.Read.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN enc_alg <> '' THEN 1 ELSE 0 END), 0), COUNT(*)
		FROM files WHERE user_id = ? AND is_folder = 0`, userID).Scan(&encrypted, &total)
	return
}

// NewUserParams carries everything needed to insert a user row.
type NewUserParams struct {
	ID, Username, Email, DisplayName, PasswordHash, Role string
	QuotaBytes                                           int64
	IsActive, IsApproved                                 bool
	Now                                                  string
}

// CountUsers returns the total number of user rows.
func (r *Repo) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

// GetUserByID loads one user including the password hash.
func (r *Repo) GetUserByID(ctx context.Context, id string) (*dbUser, error) {
	q := "SELECT " + userCols + ", password_hash FROM users WHERE id = ?"
	u, err := scanUserRow(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

// GetUserByIdent loads one user by username or email (caller lowercases).
func (r *Repo) GetUserByIdent(ctx context.Context, ident string) (*dbUser, error) {
	q := "SELECT " + userCols + ", password_hash FROM users WHERE username = ? OR email = ?"
	u, err := scanUserRow(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, ident, ident).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

// ExistsIdent reports which of username/email are already taken (one query).
func (r *Repo) ExistsIdent(ctx context.Context, username, email string) (userTaken, emailTaken bool, err error) {
	err = r.Read.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE username = ?), EXISTS(SELECT 1 FROM users WHERE email = ?)",
		username, email).Scan(&userTaken, &emailTaken)
	return
}

// InsertUser adds a user row. UNIQUE violations are mapped to typed errors
// by the service via IsConflict.
func (r *Repo) InsertUser(ctx context.Context, p NewUserParams) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO users (id, username, email, display_name, password_hash, role,
			quota_bytes, used_bytes, is_active, is_approved, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?)`,
		p.ID, p.Username, p.Email, p.DisplayName, p.PasswordHash, p.Role,
		p.QuotaBytes, b2i(p.IsActive), b2i(p.IsApproved), p.Now, p.Now)
	return err
}

// InsertFirstAdmin atomically inserts the first user only when the users
// table is empty. Returns false when a user already exists (setup race).
func (r *Repo) InsertFirstAdmin(ctx context.Context, p NewUserParams) (bool, error) {
	res, err := r.Write.ExecContext(ctx, `
		INSERT INTO users (id, username, email, display_name, password_hash, role,
			quota_bytes, used_bytes, is_active, is_approved, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, 0, 1, 1, ?, ?
		WHERE (SELECT COUNT(*) FROM users) = 0`,
		p.ID, p.Username, p.Email, p.DisplayName, p.PasswordHash, p.Role,
		p.QuotaBytes, p.Now, p.Now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// UpdatePassword sets a new password hash.
func (r *Repo) UpdatePassword(ctx context.Context, userID, hash, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?", hash, now, userID)
	return err
}

// UpdateDisplayName sets the user's display name (personal settings).
func (r *Repo) UpdateDisplayName(ctx context.Context, userID, name, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET display_name = ?, updated_at = ? WHERE id = ?", name, now, userID)
	return err
}

// TouchLastLogin stamps last_login_at and updated_at.
func (r *Repo) TouchLastLogin(ctx context.Context, userID, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET last_login_at = ?, updated_at = ? WHERE id = ?", now, now, userID)
	return err
}

// TouchLastSeen stamps the Phase 6A live-presence column (throttled to at
// most one write per 60 seconds per user by the presence tracker).
func (r *Repo) TouchLastSeen(ctx context.Context, userID, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET last_seen_at = ? WHERE id = ?", now, userID)
	return err
}

// ForceDevAdminState resets one row to the canonical DEV_MODE admin state
// (00_AI_RULES.md §10): given password hash, admin role, unlimited quota,
// active + approved. Used only by the startup dev-admin bootstrap.
func (r *Repo) ForceDevAdminState(ctx context.Context, userID, passwordHash, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE users SET password_hash = ?, role = 'admin', quota_bytes = -1,
			is_active = 1, is_approved = 1, updated_at = ?
		WHERE id = ?`,
		passwordHash, now, userID)
	return err
}

// IsConflict reports whether err is a SQLite UNIQUE-constraint violation,
// and which column tripped it ("username", "email", or "").
func IsConflict(err error) (column string, ok bool) {
	if err == nil || !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return "", false
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "users.username"):
		return "username", true
	case strings.Contains(msg, "users.email"):
		return "email", true
	default:
		return "", true
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
