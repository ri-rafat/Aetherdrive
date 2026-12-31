// Admin repository, groups: SQL for group CRUD and membership.
package admin

import (
	"context"
	"database/sql"
)

// Group is a group row.
type Group struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	MemberCount int    `json:"member_count"`
}

// ListGroups returns every group with member counts.
func (r *Repo) ListGroups(ctx context.Context) ([]Group, error) {
	rows, err := r.Read.QueryContext(ctx, `
		SELECT g.id, g.name, g.description, g.created_at,
		       (SELECT COUNT(*) FROM user_groups ug WHERE ug.group_id = g.id) AS mc
		FROM groups g ORDER BY g.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.CreatedAt, &g.MemberCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// GetGroup loads one group by id (nil when missing).
func (r *Repo) GetGroup(ctx context.Context, id string) (*Group, error) {
	var g Group
	err := r.Read.QueryRowContext(ctx,
		"SELECT id, name, description, created_at FROM groups WHERE id = ?", id).
		Scan(&g.ID, &g.Name, &g.Description, &g.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &g, err
}

// GetGroupByName loads one group by name (NOCASE; nil when missing).
func (r *Repo) GetGroupByName(ctx context.Context, name string) (*Group, error) {
	var g Group
	err := r.Read.QueryRowContext(ctx,
		"SELECT id, name, description, created_at FROM groups WHERE name = ? COLLATE NOCASE", name).
		Scan(&g.ID, &g.Name, &g.Description, &g.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &g, err
}

// InsertGroup adds a group row.
func (r *Repo) InsertGroup(ctx context.Context, id, name, desc, now string) error {
	_, err := r.Write.ExecContext(ctx,
		"INSERT INTO groups (id, name, description, created_at) VALUES (?, ?, ?, ?)",
		id, name, desc, now)
	return err
}

// DeleteGroup removes one group (membership rows cascade).
func (r *Repo) DeleteGroup(ctx context.Context, id string) error {
	_, err := r.Write.ExecContext(ctx, "DELETE FROM groups WHERE id = ?", id)
	return err
}

// GroupIDsOfUser lists the group ids a user belongs to.
func (r *Repo) GroupIDsOfUser(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.Read.QueryContext(ctx, "SELECT group_id FROM user_groups WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var g string
		if err := rows.Scan(&g); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// SetUserGroups replaces a user's memberships exactly.
func (r *Repo) SetUserGroups(ctx context.Context, userID string, groupIDs []string) error {
	tx, err := r.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM user_groups WHERE user_id = ?", userID); err != nil {
		return err
	}
	for _, gid := range groupIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT OR IGNORE INTO user_groups (user_id, group_id) VALUES (?, ?)", userID, gid); err != nil {
			return err
		}
	}
	return tx.Commit()
}
