// Password-recovery repository (Phase 8C-2): SQL only for the
// password_resets table and users.recovery_code_hash. Reads use the read
// pool, every mutation the single-writer write pool.
package auth

import (
	"context"
	"database/sql"
	"errors"
)

// SetRecoveryCodeHash stores (or clears, with "") the Argon2id hash of the
// user's personal recovery code.
func (r *Repo) SetRecoveryCodeHash(ctx context.Context, userID, hash, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE users SET recovery_code_hash = ?, updated_at = ? WHERE id = ?", hash, now, userID)
	return err
}

// GetRecoveryCodeHash returns the stored recovery code hash ("" = none).
func (r *Repo) GetRecoveryCodeHash(ctx context.Context, userID string) (string, error) {
	var hash string
	err := r.Read.QueryRowContext(ctx,
		"SELECT COALESCE(recovery_code_hash, '') FROM users WHERE id = ?", userID).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return hash, err
}

// InsertReset adds one single-use reset record (email OTP or admin link).
func (r *Repo) InsertReset(ctx context.Context, id, userID, kind, codeHash, expiresAt, createdAt string) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO password_resets (id, user_id, kind, code_hash, attempts, expires_at, created_at)
		VALUES (?, ?, ?, ?, 0, ?, ?)`,
		id, userID, kind, codeHash, expiresAt, createdAt)
	return err
}

// InvalidateUserResets marks every unused record of one kind as used (used
// when a fresh OTP is issued or the password was reset).
func (r *Repo) InvalidateUserResets(ctx context.Context, userID, kind, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE password_resets SET used_at = ?
		WHERE user_id = ? AND kind = ? AND used_at IS NULL`, now, userID, kind)
	return err
}

// InvalidateAllUserResets marks every unused reset record of a user used.
func (r *Repo) InvalidateAllUserResets(ctx context.Context, userID, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE password_resets SET used_at = ? WHERE user_id = ? AND used_at IS NULL`, now, userID)
	return err
}

// ResetRecord is one live (unused, unexpired) reset row.
type ResetRecord struct {
	ID       string
	UserID   string
	CodeHash string
	Attempts int
}

// LatestLiveOTP returns the newest live email_otp row for a user, if any.
func (r *Repo) LatestLiveOTP(ctx context.Context, userID, now string) (*ResetRecord, error) {
	var rec ResetRecord
	err := r.Read.QueryRowContext(ctx, `
		SELECT id, user_id, code_hash, attempts FROM password_resets
		WHERE user_id = ? AND kind = 'email_otp' AND used_at IS NULL AND expires_at > ?
		ORDER BY created_at DESC, id DESC LIMIT 1`, userID, now).
		Scan(&rec.ID, &rec.UserID, &rec.CodeHash, &rec.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// FindLiveResetByHash finds a live record of one kind by its secret hash
// (admin_link token lookup).
func (r *Repo) FindLiveResetByHash(ctx context.Context, kind, codeHash, now string) (*ResetRecord, error) {
	var rec ResetRecord
	err := r.Read.QueryRowContext(ctx, `
		SELECT id, user_id, code_hash, attempts FROM password_resets
		WHERE kind = ? AND code_hash = ? AND used_at IS NULL AND expires_at > ?
		ORDER BY created_at DESC, id DESC LIMIT 1`, kind, codeHash, now).
		Scan(&rec.ID, &rec.UserID, &rec.CodeHash, &rec.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// BumpResetAttempt increments the failed-attempt counter of one record.
func (r *Repo) BumpResetAttempt(ctx context.Context, id string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE password_resets SET attempts = attempts + 1 WHERE id = ?", id)
	return err
}

// MarkResetUsed marks one record consumed.
func (r *Repo) MarkResetUsed(ctx context.Context, id, now string) error {
	_, err := r.Write.ExecContext(ctx, "UPDATE password_resets SET used_at = ? WHERE id = ?", now, id)
	return err
}

// DeleteAllUserSessions revokes every active session of a user.
func (r *Repo) DeleteAllUserSessions(ctx context.Context, userID string) error {
	_, err := r.Write.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}
