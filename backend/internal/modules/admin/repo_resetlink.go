// Admin repository, Phase 8C-2: insert a single-use admin reset-link row.
package admin

import "context"

// InsertAdminReset stores one kind='admin_link' record in password_resets.
func (r *Repo) InsertAdminReset(ctx context.Context, id, userID, codeHash, expiresAt, createdAt string) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO password_resets (id, user_id, kind, code_hash, attempts, expires_at, created_at)
		VALUES (?, ?, 'admin_link', ?, 0, ?, ?)`,
		id, userID, codeHash, expiresAt, createdAt)
	return err
}
