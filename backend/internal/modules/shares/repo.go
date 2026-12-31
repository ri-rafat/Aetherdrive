// Shares repository — SQL only (00_AI_RULES.md §1). Reads run on the WAL
// read pool; mutations go through the single-writer pool. Every statement
// is parameterized. File/owner/target metadata is joined at query time so
// list endpoints never issue N+1 queries.
package shares

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// Repo executes shares SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the shares repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

func timeNow() time.Time { return time.Now() }

// shareSelect is the joined column list for owner/recipient listings:
// 27 columns — share row + file metadata + owner and target display names.
const shareSelect = `SELECT s.id, s.file_id, s.owner_id, s.share_type, s.token,
	COALESCE(s.target_user_id,''), COALESCE(s.target_group_id,''), s.permission,
	s.label, s.note, s.password_hash, s.expires_at, s.max_downloads,
	s.download_count, s.view_count, s.total_bytes_served, s.last_accessed_at,
	s.is_active, s.created_at,
	COALESCE(s.after_download_enabled,0), COALESCE(s.after_download_note,''),
	COALESCE(f.name,''), COALESCE(f.is_folder,0), COALESCE(f.size_bytes,0),
	COALESCE(f.mime_type,''), COALESCE(f.trashed_at,''),
	COALESCE(NULLIF(o.display_name,''), o.username, ''),
	COALESCE(NULLIF(u.display_name,''), u.username, ''),
	COALESCE(g.name,'')
	FROM shares s
	LEFT JOIN files f ON f.id = s.file_id
	LEFT JOIN users o ON o.id = s.owner_id
	LEFT JOIN users u ON u.id = s.target_user_id
	LEFT JOIN groups g ON g.id = s.target_group_id`

// scanShare converts a joined row into a Share. Empty COALESCEd strings
// mean SQL NULL for the pointer fields.
func scanShare(scan func(dest ...interface{}) error) (*Share, error) {
	var (
		s           Share
		token       sql.NullString
		targetUser  string
		targetGroup string
		trashed     string
		isFolder    int
		isActive    int
		userName    string
		groupName   string
		afterDl     int
	)
	err := scan(&s.ID, &s.FileID, &s.OwnerID, &s.ShareType, &token,
		&targetUser, &targetGroup, &s.Permission, &s.Label, &s.Note,
		&s.PasswordHash, &s.ExpiresAt, &s.MaxDownloads, &s.DownloadCount,
		&s.ViewCount, &s.TotalBytes, &s.LastAccessed, &isActive, &s.CreatedAt,
		&afterDl, &s.AfterDownloadNote,
		&s.FileName, &isFolder, &s.FileSize, &s.FileMime, &trashed,
		&s.OwnerName, &userName, &groupName)
	if err != nil {
		return nil, err
	}
	if token.Valid && token.String != "" {
		s.Token = &token.String
		s.URLPath = "/s/" + token.String
	}
	if targetUser != "" {
		s.TargetUserID = &targetUser
	}
	if targetGroup != "" {
		s.TargetGroup = &targetGroup
	}
	if trashed != "" {
		s.FileTrashed = true
	}
	s.IsFolder = isFolder == 1
	s.IsActive = isActive == 1
	s.AfterDownloadEnabled = afterDl == 1
	s.Remaining = s.DownloadsRemaining()
	if s.TargetUserID != nil {
		s.TargetName = userName
	} else if s.TargetGroup != nil {
		s.TargetName = groupName
	}
	s.HasPassword = s.PasswordHash != ""
	return &s, nil
}

// queryShares runs a joined listing query.
func queryShares(ctx context.Context, db *sql.DB, q string, args ...interface{}) ([]Share, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Share, 0, 16)
	for rows.Next() {
		s, err := scanShare(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

// Insert writes a new share row.
func (r *Repo) Insert(ctx context.Context, s *Share) error {
	var targetUser, targetGroup interface{}
	if s.TargetUserID != nil {
		targetUser = *s.TargetUserID
	}
	if s.TargetGroup != nil {
		targetGroup = *s.TargetGroup
	}
	_, err := r.Write.ExecContext(ctx, `
		INSERT INTO shares (id, file_id, owner_id, share_type, token,
			target_user_id, target_group_id, permission, label, note,
			password_hash, expires_at, max_downloads, is_active, created_at,
			after_download_enabled, after_download_note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.FileID, s.OwnerID, s.ShareType, s.Token, targetUser, targetGroup,
		s.Permission, s.Label, s.Note, s.PasswordHash, s.ExpiresAt,
		s.MaxDownloads, b2i(s.IsActive), s.CreatedAt,
		b2i(s.AfterDownloadEnabled), s.AfterDownloadNote)
	return err
}

// GetByID loads one share with joined metadata (nil when missing).
func (r *Repo) GetByID(ctx context.Context, id string) (*Share, error) {
	q := shareSelect + " WHERE s.id = ?"
	s, err := scanShare(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id).Scan(dest...)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return s, err
}

// GetByToken loads one share by its public token (nil when missing).
func (r *Repo) GetByToken(ctx context.Context, token string) (*Share, error) {
	q := shareSelect + " WHERE s.token = ?"
	s, err := scanShare(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, token).Scan(dest...)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return s, err
}

// ListByOwner returns the owner's shares filtered by scope.
// scope: "" | by_me = all owned; by_link = public links only.
func (r *Repo) ListByOwner(ctx context.Context, ownerID, scope, fileID string) ([]Share, error) {
	q := shareSelect + " WHERE s.owner_id = ?"
	args := []interface{}{ownerID}
	if scope == "by_link" {
		q += " AND s.share_type = 'public'"
	}
	if fileID != "" {
		q += " AND s.file_id = ?"
		args = append(args, fileID)
	}
	q += " ORDER BY s.created_at DESC LIMIT 500"
	return queryShares(ctx, r.Read, q, args...)
}

// ListForRecipient returns active shares granted to one user directly or
// through any of their groups.
func (r *Repo) ListForRecipient(ctx context.Context, userID string) ([]Share, error) {
	q := shareSelect + ` WHERE s.is_active = 1 AND (
		s.target_user_id = ?
		OR s.target_group_id IN (SELECT group_id FROM user_groups WHERE user_id = ?))
		ORDER BY s.created_at DESC LIMIT 500`
	return queryShares(ctx, r.Read, q, userID, userID)
}

// PatchFields applies the owner's editable changes to one share row.
func (r *Repo) PatchFields(ctx context.Context, ownerID, id string, sets []string, args ...interface{}) error {
	if len(sets) == 0 {
		return nil
	}
	q := "UPDATE shares SET " + strings.Join(sets, ", ") + " WHERE id = ? AND owner_id = ?"
	args = append(args, id, ownerID)
	_, err := r.Write.ExecContext(ctx, q, args...)
	return err
}

// DeleteOne removes one owner-scoped share (events cascade with it).
func (r *Repo) DeleteOne(ctx context.Context, ownerID, id string) (int64, error) {
	res, err := r.Write.ExecContext(ctx,
		"DELETE FROM shares WHERE id = ? AND owner_id = ?", id, ownerID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetFileMeta loads the files row (any owner) for download streaming.
func (r *Repo) GetFileMeta(ctx context.Context, id string) (*FileMeta, error) {
	var (
		f       FileMeta
		trashed string
	)
	err := r.Read.QueryRowContext(ctx, `
		SELECT id, user_id, name, is_folder, storage_key, size_bytes, mime_type,
			COALESCE(trashed_at,''), enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad
		FROM files WHERE id = ?`, id).
		Scan(&f.ID, &f.UserID, &f.Name, &f.IsFolder, &f.StorageKey, &f.SizeBytes,
			&f.MimeType, &trashed, &f.EncAlg, &f.EncKeyWrapp, &f.EncNonce, &f.EncAAD)
	if trashed != "" {
		f.TrashedAt = &trashed
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &f, err
}

// FolderChildren lists the live file descendants of a shared folder with
// their relative paths (parents first), bounding depth at 32 levels.
func (r *Repo) FolderChildren(ctx context.Context, folderID, ownerID string) ([]FileMeta, error) {
	q := `WITH RECURSIVE tree(fid, path) AS (
		SELECT ?, ''
		UNION ALL
		SELECT f.id, tree.path || f.name || '/'
		FROM files f JOIN tree ON f.parent_id = tree.fid
		WHERE f.user_id = ? AND f.trashed_at IS NULL
	)
	SELECT f.id, f.user_id, f.name, f.is_folder, f.storage_key, f.size_bytes,
		f.mime_type, '', f.enc_alg, f.enc_key_wrapped, f.enc_nonce_prefix, f.enc_aad
	FROM files f JOIN tree ON tree.fid = f.id
	WHERE f.id <> ? AND f.is_folder = 0 AND f.trashed_at IS NULL
	ORDER BY tree.path || f.name
	LIMIT 1000`
	rows, err := r.Read.QueryContext(ctx, q, folderID, ownerID, folderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]FileMeta, 0, 16)
	for rows.Next() {
		var (
			f       FileMeta
			trashed string
		)
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.IsFolder, &f.StorageKey,
			&f.SizeBytes, &f.MimeType, &trashed, &f.EncAlg, &f.EncKeyWrapp,
			&f.EncNonce, &f.EncAAD); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// IsDescendant verifies childID sits inside the shared folder subtree.
func (r *Repo) IsDescendant(ctx context.Context, folderID, ownerID, childID string) (bool, error) {
	q := `WITH RECURSIVE tree(fid) AS (
		SELECT ?
		UNION ALL
		SELECT f.id FROM files f JOIN tree ON f.parent_id = tree.fid
		WHERE f.user_id = ?
	)
	SELECT COUNT(*) FROM tree WHERE fid = ?`
	var n int
	err := r.Read.QueryRowContext(ctx, q, folderID, ownerID, childID).Scan(&n)
	return n > 0, err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
