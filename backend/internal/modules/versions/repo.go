// Versions repository — SQL only over the dual pools. Every statement is
// parameterized and owner-scoped: a user can never read or delete another
// user's archived versions.
package versions

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Repo executes file_versions SQL.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the versions repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

const versionCols = `id, file_id, version_num, storage_key, size_bytes, mime_type,
	sha256, enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad, created_by, created_at`

func scanVersion(scan func(dest ...interface{}) error) (*Version, error) {
	var v Version
	err := scan(&v.ID, &v.FileID, &v.VersionNum, &v.StorageKey, &v.SizeBytes,
		&v.MimeType, &v.SHA256, &v.EncAlg, &v.EncKeyWrapped, &v.EncNoncePrefix,
		&v.EncAAD, &v.CreatedBy, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// Insert writes one archived version row.
func (r *Repo) Insert(ctx context.Context, v *Version) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO file_versions (id, file_id, user_id, version_num, storage_key,
			size_bytes, mime_type, sha256, enc_alg, enc_key_wrapped, enc_nonce_prefix,
			enc_aad, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.FileID, v.UserID, v.VersionNum, v.StorageKey, v.SizeBytes,
		v.MimeType, v.SHA256, v.EncAlg, v.EncKeyWrapped, v.EncNoncePrefix,
		v.EncAAD, v.CreatedBy, v.CreatedAt)
	return err
}

// ListByFile returns every archived version of one file, newest first.
func (r *Repo) ListByFile(ctx context.Context, userID, fileID string) ([]Version, error) {
	q := "SELECT " + versionCols + " FROM file_versions WHERE user_id = ? AND file_id = ? ORDER BY version_num DESC"
	rows, err := r.Read.QueryContext(ctx, q, userID, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Version, 0, 4)
	for rows.Next() {
		v, err := scanVersion(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

// Get loads one archived version (owner-scoped; nil when missing).
func (r *Repo) Get(ctx context.Context, userID, versionID string) (*Version, error) {
	q := "SELECT " + versionCols + " FROM file_versions WHERE id = ? AND user_id = ?"
	v, err := scanVersion(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, versionID, userID).Scan(dest...)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return v, err
}

// MaxVersionNum returns the highest archived version_num for a file (0 when none).
func (r *Repo) MaxVersionNum(ctx context.Context, userID, fileID string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(version_num), 0) FROM file_versions WHERE user_id = ? AND file_id = ?",
		userID, fileID).Scan(&n)
	return n, err
}

// DeleteRow removes one archived version row (owner-scoped).
func (r *Repo) DeleteRow(ctx context.Context, userID, versionID string) error {
	_, err := r.Write.ExecContext(ctx,
		"DELETE FROM file_versions WHERE id = ? AND user_id = ?", versionID, userID)
	return err
}

// ExcessRows returns archived versions of a file beyond the newest `keep`
// (oldest first) — the retention-pruning candidates.
func (r *Repo) ExcessRows(ctx context.Context, userID, fileID string, keep int) ([]Version, error) {
	q := `SELECT ` + versionCols + ` FROM file_versions
		WHERE user_id = ? AND file_id = ? AND version_num <= (
			SELECT COALESCE(MAX(version_num), 0) - ? FROM file_versions
			WHERE user_id = ? AND file_id = ?)
		ORDER BY version_num ASC`
	rows, err := r.Read.QueryContext(ctx, q, userID, fileID, keep, userID, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Version, 0, 4)
	for rows.Next() {
		v, err := scanVersion(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

// KeysForFiles lists (storage_key, size_bytes) of every archived version of
// the given files — used to reclaim version blobs on permanent delete.
func (r *Repo) KeysForFiles(ctx context.Context, userID string, fileIDs []string) ([]Version, error) {
	if len(fileIDs) == 0 {
		return nil, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(fileIDs)), ",")
	q := fmt.Sprintf("SELECT "+versionCols+" FROM file_versions WHERE user_id = ? AND file_id IN (%s)", ph)
	args := append([]interface{}{userID}, make([]interface{}, len(fileIDs))...)
	for i, id := range fileIDs {
		args[i+1] = id
	}
	rows, err := r.Read.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Version, 0, len(fileIDs))
	for rows.Next() {
		v, err := scanVersion(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}
