// Files repository — SQL only (00_AI_RULES.md §1). Reads run on the WAL
// read pool; every mutation goes through the single-writer pool. All
// statements parameterized; the sibling-name unique index provides the
// atomic duplicate guard (constraint errors surface as Conflict).
package files

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Repo executes files SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the files repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

const fileCols = `id, user_id, COALESCE(parent_id,''), name, is_folder, storage_key,
	size_bytes, mime_type, sha256, is_starred, trashed_at, COALESCE(original_parent_id,''),
	created_at, updated_at, enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad`

// scanFile converts a scanned files row (COALESCEd parent/original_parent
// as ” meaning NULL) into a File.
func scanFile(scan func(dest ...interface{}) error) (*File, error) {
	var (
		f                   File
		parent, origParent  string
		isFolder, isStarred int
		trashed             sql.NullString
	)
	err := scan(&f.ID, &f.UserID, &parent, &f.Name, &isFolder, &f.StorageKey,
		&f.SizeBytes, &f.MimeType, &f.SHA256, &isStarred, &trashed, &origParent,
		&f.CreatedAt, &f.UpdatedAt, &f.EncAlg, &f.EncKeyWrapped, &f.EncNoncePrefix, &f.EncAAD)
	if err != nil {
		return nil, err
	}
	if parent != "" {
		f.ParentID = &parent
	}
	if origParent != "" {
		f.OriginalParentID = &origParent
	}
	if trashed.Valid {
		v := trashed.String
		f.TrashedAt = &v
	}
	f.IsFolder, f.IsStarred = isFolder == 1, isStarred == 1
	return &f, nil
}

// Get loads one file by id, scoped to the owner (nil when missing or not
// owned — owners can never see another user's rows at all).
func (r *Repo) Get(ctx context.Context, userID, id string) (*File, error) {
	q := "SELECT " + fileCols + " FROM files WHERE id = ? AND user_id = ?"
	f, err := scanFile(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id, userID).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return f, err
}

// FindSibling returns the non-trashed child with this exact name (lowered)
// under parentID — the friendly pre-check behind the unique index.
func (r *Repo) FindSibling(ctx context.Context, userID string, parentID *string, name string) (*File, error) {
	lower := strings.ToLower(name)
	var q string
	var args []interface{}
	if parentID == nil {
		q = "SELECT " + fileCols + " FROM files WHERE user_id = ? AND parent_id IS NULL AND LOWER(name) = ? AND trashed_at IS NULL"
		args = []interface{}{userID, lower}
	} else {
		q = "SELECT " + fileCols + " FROM files WHERE user_id = ? AND parent_id = ? AND LOWER(name) = ? AND trashed_at IS NULL"
		args = []interface{}{userID, *parentID, lower}
	}
	f, err := scanFile(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, args...).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return f, err
}

// Insert writes a new file/folder row. Sibling-name collisions surface as
// the SQLite unique-index constraint (mapped to 409 by the service).
func (r *Repo) Insert(ctx context.Context, f *File) error {
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO files (id, user_id, parent_id, name, is_folder, storage_key,
			size_bytes, mime_type, sha256, is_starred, created_at, updated_at,
			enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
		f.ID, f.UserID, f.ParentID, f.Name, b2i(f.IsFolder), f.StorageKey,
		f.SizeBytes, f.MimeType, f.SHA256, f.CreatedAt, f.UpdatedAt,
		f.EncAlg, f.EncKeyWrapped, f.EncNoncePrefix, f.EncAAD)
	return err
}

// UpdateFields applies the non-empty rename / star changes to one row.
func (r *Repo) UpdateFields(ctx context.Context, userID, id string, name *string, isStarred *bool, now string) error {
	sets := []string{"updated_at = ?"}
	args := []interface{}{now}
	if name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *name)
	}
	if isStarred != nil {
		sets = append(sets, "is_starred = ?")
		args = append(args, b2i(*isStarred))
	}
	if name == nil && isStarred == nil {
		return nil
	}
	args = append(args, id, userID)
	q := "UPDATE files SET " + strings.Join(sets, ", ") + " WHERE id = ? AND user_id = ?"
	_, err := r.Write.ExecContext(ctx, q, args...)
	return err
}

// SetParentRaw sets parent_id from a plain *string (move flow).
func (r *Repo) SetParent(ctx context.Context, userID, id string, parentID *string, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE files SET parent_id = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		parentID, now, id, userID)
	return err
}

// Rename sets a new name (used by restore collision-avoidance).
func (r *Repo) Rename(ctx context.Context, userID, id, name, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"UPDATE files SET name = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		name, now, id, userID)
	return err
}

// Subtree returns every node at or below id (any trash state), parents
// first, via a recursive CTE bounded by the owner scope.
func (r *Repo) Subtree(ctx context.Context, userID, id string) ([]File, error) {
	q := `WITH RECURSIVE subtree(sid) AS (
		SELECT id FROM files WHERE id = ? AND user_id = ?
		UNION ALL
		SELECT f.id FROM files f JOIN subtree s ON f.parent_id = s.sid
		WHERE f.user_id = ?
	)
	SELECT ` + fileCols + ` FROM files f JOIN subtree ON subtree.sid = f.id
	ORDER BY f.id`
	rows, err := r.Read.QueryContext(ctx, q, id, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]File, 0, 8)
	for rows.Next() {
		f, err := scanFile(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

// TrashSubtree soft-deletes id and every descendant in one write.
func (r *Repo) TrashSubtree(ctx context.Context, userID, id, trashedAt, now string) (int64, error) {
	res, err := r.Write.ExecContext(ctx, `
		WITH RECURSIVE subtree(sid) AS (
			SELECT id FROM files WHERE id = ? AND user_id = ?
			UNION ALL
			SELECT f.id FROM files f JOIN subtree s ON f.parent_id = s.sid
			WHERE f.user_id = ?
		)
		UPDATE files SET trashed_at = ?, original_parent_id = parent_id, updated_at = ?
		WHERE user_id = ? AND trashed_at IS NULL
		  AND id IN (SELECT sid FROM subtree)`,
		id, userID, userID, trashedAt, now, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ClearTrashOne restores a single row: live again, optionally re-parented,
// original-parent hint cleared.
func (r *Repo) ClearTrashOne(ctx context.Context, userID, id string, newParent *string, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE files SET trashed_at = NULL, original_parent_id = NULL,
			parent_id = ?, updated_at = ?
		WHERE id = ? AND user_id = ? AND trashed_at IS NOT NULL`,
		newParent, now, id, userID)
	return err
}

// DeleteRowsHard removes the given rows (owner-scoped) in one statement.
func (r *Repo) DeleteRowsHard(ctx context.Context, userID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	q := fmt.Sprintf("DELETE FROM files WHERE user_id = ? AND id IN (%s)", ph)
	args := append([]interface{}{userID}, make([]interface{}, len(ids))...)
	for i, id := range ids {
		args[i+1] = id
	}
	_, err := r.Write.ExecContext(ctx, q, args...)
	return err
}

// UpdateBlob points a live file row at a freshly uploaded blob (Phase 5B
// overwrite/restore): swaps storage key, size, mime, digest, and the full
// encryption envelope in one write.
func (r *Repo) UpdateBlob(ctx context.Context, userID, id, storageKey string, size int64,
	mimeT, sha256, encAlg, encWrapped, encNonce, encAAD, now string) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE files SET storage_key = ?, size_bytes = ?, mime_type = ?, sha256 = ?,
			enc_alg = ?, enc_key_wrapped = ?, enc_nonce_prefix = ?, enc_aad = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		storageKey, size, mimeT, sha256, encAlg, encWrapped, encNonce, encAAD, now, id, userID)
	return err
}

// AdjustUsedBytes adds delta (may be negative) to a user's used_bytes,
// clamped at zero so accounting can never go negative.
func (r *Repo) AdjustUsedBytes(ctx context.Context, userID string, delta int64) error {
	_, err := r.Write.ExecContext(ctx, `
		UPDATE users SET used_bytes = MAX(0, used_bytes + ?), updated_at = datetime('now')
		WHERE id = ?`, delta, userID)
	return err
}

// CountTrash counts a user's trashed rows (sidebar badge).
func (r *Repo) CountTrash(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM files WHERE user_id = ? AND trashed_at IS NOT NULL",
		userID).Scan(&n)
	return n, err
}

// AllFolders returns every live folder for the sidebar tree.
func (r *Repo) AllFolders(ctx context.Context, userID string) ([]File, error) {
	q := "SELECT " + fileCols + " FROM files WHERE user_id = ? AND is_folder = 1 AND trashed_at IS NULL ORDER BY LOWER(name)"
	rows, err := r.Read.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]File, 0, 16)
	for rows.Next() {
		f, err := scanFile(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
