// repo_notify.go — Phase 6A group-member lookup for share notifications.
// Split from repo.go to keep every file within the 300-line budget.
package shares

import "context"

// GroupMemberIDs returns the ids of a group's active+approved members.
func (r *Repo) GroupMemberIDs(ctx context.Context, groupID string) []string {
	rows, err := r.Read.QueryContext(ctx, `
		SELECT user_id FROM user_groups
		WHERE group_id = ?
		  AND user_id IN (SELECT id FROM users WHERE is_active = 1 AND is_approved = 1)`,
		groupID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]string, 0, 4)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			out = append(out, id)
		}
	}
	return out
}
