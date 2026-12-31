// Tags repository — SQL only for the tags + file_tags tables. File-tag
// attachment is a single atomic INSERT…SELECT…WHERE EXISTS statement, so
// a tag can only ever be attached to a file the caller owns (cross-user
// attachment is impossible at the SQL level).
package tags

import (
	"context"
	"database/sql"
	"errors"

	"aetherdrive/internal/pkg/entity"
)

// Repo executes tags SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the tags repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

// Tag is one row of the tags table.
type Tag struct {
	ID        string `json:"id"`
	UserID    string `json:"-"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	CreatedAt string `json:"created_at"`
}

const tagCols = `id, user_id, name, color, created_at`

func scanTag(scan func(dest ...interface{}) error) (*Tag, error) {
	var t Tag
	if err := scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.CreatedAt); err != nil {
		return nil, err
	}
	return &t, nil
}

// ListByUser returns every tag of one user, alphabetically.
func (r *Repo) ListByUser(ctx context.Context, userID string) ([]Tag, error) {
	rows, err := r.Read.QueryContext(ctx,
		"SELECT "+tagCols+" FROM tags WHERE user_id = ? ORDER BY LOWER(name)", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Tag, 0, 8)
	for rows.Next() {
		t, err := scanTag(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

// GetByID loads one tag (owner-scoped; nil when missing).
func (r *Repo) GetByID(ctx context.Context, userID, id string) (*Tag, error) {
	q := "SELECT " + tagCols + " FROM tags WHERE id = ? AND user_id = ?"
	t, err := scanTag(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id, userID).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

// Insert adds a tag row (the UNIQUE(user_id, LOWER(name)) index guards
// duplicates; the service maps the constraint to a clean 409).
func (r *Repo) Insert(ctx context.Context, t *Tag) error {
	_, err := r.Write.ExecContext(ctx,
		"INSERT INTO tags (id, user_id, name, color, created_at) VALUES (?, ?, ?, ?, ?)",
		t.ID, t.UserID, t.Name, t.Color, t.CreatedAt)
	return err
}

// Delete removes a tag (file_tags cascade via FK).
func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	_, err := r.Write.ExecContext(ctx, "DELETE FROM tags WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// Attach links a tag to an owned file atomically. RowsAffected == 0 means
// the file does not exist for this user (or the link already exists).
func (r *Repo) Attach(ctx context.Context, userID, fileID, tagID string) (bool, error) {
	res, err := r.Write.ExecContext(ctx, `
		INSERT OR IGNORE INTO file_tags (file_id, tag_id)
		SELECT ?, ? WHERE EXISTS (
			SELECT 1 FROM files WHERE id = ? AND user_id = ?
		) AND EXISTS (
			SELECT 1 FROM tags WHERE id = ? AND user_id = ?
		)`,
		fileID, tagID, fileID, userID, tagID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Detach removes one file↔tag link (owner-scoped through the file).
func (r *Repo) Detach(ctx context.Context, userID, fileID, tagID string) error {
	_, err := r.Write.ExecContext(ctx, `
		DELETE FROM file_tags
		WHERE tag_id = ? AND file_id = ?
		  AND EXISTS (SELECT 1 FROM files WHERE files.id = file_tags.file_id AND files.user_id = ?)`,
		tagID, fileID, userID)
	return err
}

// TagsByFile implements files.TagLister: every tag of the user grouped by
// file id (one query per listing — tags are few and cheap).
func (r *Repo) TagsByFile(ctx context.Context, userID string) (map[string][]entity.TagRef, error) {
	rows, err := r.Read.QueryContext(ctx, `
		SELECT ft.file_id, t.id, t.name, t.color
		FROM file_tags ft
		JOIN tags t ON t.id = ft.tag_id
		JOIN files f ON f.id = ft.file_id
		WHERE f.user_id = ?
		ORDER BY LOWER(t.name)`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]entity.TagRef)
	for rows.Next() {
		var fileID string
		var ref entity.TagRef
		if err := rows.Scan(&fileID, &ref.ID, &ref.Name, &ref.Color); err != nil {
			return nil, err
		}
		out[fileID] = append(out[fileID], ref)
	}
	return out, rows.Err()
}
