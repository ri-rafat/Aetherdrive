// Phase 11C: TOTP state SQL for the auth repository.
package auth

import "context"

// SetTOTPState persists the encrypted TOTP secret, JSON array of Argon2id
// backup-code hashes, and the enabled flag in one write.
func (r *Repo) SetTOTPState(ctx context.Context, userID, secretEnc, backupHashes string, enabled bool, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE users SET totp_secret_enc = ?, totp_backup_hashes = ?, totp_enabled = ?, updated_at = ?
		WHERE id = ?`, secretEnc, backupHashes, b2i(enabled), now, userID)
	return err
}

// TouchUpdatedAt bumps users.updated_at — also the WebDAV credential cache
// key, so credential revocations take effect immediately.
func (r *Repo) TouchUpdatedAt(ctx context.Context, userID, now string) error {
	_, err := r.Write.ExecContext(ctx, "UPDATE users SET updated_at = ? WHERE id = ?", now, userID)
	return err
}
