// Phase 11C: revocable WebDAV app-password SQL for the auth repository.
package auth

import "context"

// AppPasswordRow is one app_passwords row (hash included; internal only).
type AppPasswordRow struct {
	ID          string
	UserID      string
	Label       string
	TokenPrefix string
	TokenHash   string
	LastUsedAt  *string
	CreatedAt   string
}

// AppPasswordView is the safe public projection (never carries hashes).
type AppPasswordView struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	TokenPrefix string  `json:"token_prefix"`
	LastUsedAt  *string `json:"last_used_at"`
	CreatedAt   string  `json:"created_at"`
}

const appPasswordCols = `id, user_id, label, token_prefix, token_hash, last_used_at, created_at`

func scanAppPassword(scan func(dest ...interface{}) error) (*AppPasswordRow, error) {
	var row AppPasswordRow
	var lastUsed interface{}
	if err := scan(&row.ID, &row.UserID, &row.Label, &row.TokenPrefix, &row.TokenHash, &lastUsed, &row.CreatedAt); err != nil {
		return nil, err
	}
	if s, ok := lastUsed.(string); ok && s != "" {
		row.LastUsedAt = &s
	}
	return &row, nil
}

// CountAppPasswords returns the number of active app passwords for a user.
func (r *Repo) CountAppPasswords(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM app_passwords WHERE user_id = ?", userID).Scan(&n)
	return n, err
}

// InsertAppPassword stores a new hash-only app password row.
func (r *Repo) InsertAppPassword(ctx context.Context, row AppPasswordRow) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO app_passwords (id, user_id, label, token_prefix, token_hash, last_used_at, created_at)
		VALUES (?, ?, ?, ?, ?, NULL, ?)`,
		row.ID, row.UserID, row.Label, row.TokenPrefix, row.TokenHash, row.CreatedAt)
	return err
}

// ListAppPasswords returns the user's app passwords, newest first.
func (r *Repo) ListAppPasswords(ctx context.Context, userID string) ([]AppPasswordRow, error) {
	rows, err := r.Read.QueryContext(ctx,
		"SELECT "+appPasswordCols+" FROM app_passwords WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AppPasswordRow, 0)
	for rows.Next() {
		row, serr := scanAppPassword(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if serr != nil {
			return nil, serr
		}
		out = append(out, *row)
	}
	return out, rows.Err()
}

// DeleteAppPassword removes one owner-scoped app password. Returns rows.
func (r *Repo) DeleteAppPassword(ctx context.Context, userID, id string) (int64, error) {
	res, err := r.Write.ExecContext(ctx,
		"DELETE FROM app_passwords WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// FindAppPasswordsByPrefix loads the candidate rows for a token prefix.
func (r *Repo) FindAppPasswordsByPrefix(ctx context.Context, userID, prefix string) ([]AppPasswordRow, error) {
	rows, err := r.Read.QueryContext(ctx,
		"SELECT "+appPasswordCols+" FROM app_passwords WHERE user_id = ? AND token_prefix = ?",
		userID, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AppPasswordRow, 0, 2)
	for rows.Next() {
		row, serr := scanAppPassword(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if serr != nil {
			return nil, serr
		}
		out = append(out, *row)
	}
	return out, rows.Err()
}

// TouchAppPasswordUsed stamps last_used_at for a verified app password.
func (r *Repo) TouchAppPasswordUsed(ctx context.Context, id, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE app_passwords SET last_used_at = ? WHERE id = ?", now, id)
	return err
}
