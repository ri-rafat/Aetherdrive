// Admin service, activity logs: paginated audit trail joined with the
// actor's username (Administration → Activity logs). Reads only.
package admin

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
)

// LogRow is one activity_logs entry with its actor's username.
type LogRow struct {
	ID        int64   `json:"id"`
	UserID    *string `json:"user_id"`
	Username  string  `json:"username"`
	Action    string  `json:"action"`
	Target    string  `json:"target"`
	IPAddress string  `json:"ip_address"`
	CreatedAt string  `json:"created_at"`
}

// LogsPayload is the GET /admin/logs response body.
type LogsPayload struct {
	Logs   []LogRow `json:"logs"`
	Total  int      `json:"total"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
}

// LogsInput narrows the audit trail.
type LogsInput struct {
	UserID string // filter by actor ("" = all)
	Action string // filter by action prefix ("" = all)
	Limit  int
	Offset int
}

// Logs returns one page of activity rows, newest first.
func (s *Service) Logs(ctx context.Context, in LogsInput) (*LogsPayload, error) {
	limit, offset := in.Limit, in.Offset
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var where strings.Builder
	where.WriteString(" FROM activity_logs a LEFT JOIN users u ON u.id = a.user_id")
	var args []interface{}
	if in.UserID != "" {
		where.WriteString(" WHERE a.user_id = ?")
		args = append(args, in.UserID)
	}
	if action := strings.TrimSpace(in.Action); action != "" {
		if in.UserID == "" {
			where.WriteString(" WHERE a.action LIKE ?")
		} else {
			where.WriteString(" AND a.action LIKE ?")
		}
		args = append(args, strings.ToLower(action)+"%")
	}

	var total int
	countQ := "SELECT COUNT(*)" + where.String()
	if err := s.readDB.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, apierr.Internal(err)
	}

	q := "SELECT a.id, a.user_id, COALESCE(u.username, ''), a.action, a.target, a.ip_address, a.created_at" +
		where.String() + " ORDER BY a.id DESC LIMIT ? OFFSET ?"
	args = append(append([]interface{}{}, args...), limit, offset)
	rows, err := s.readDB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	defer rows.Close()

	logs := make([]LogRow, 0, limit)
	for rows.Next() {
		var l LogRow
		var userID *string
		if err := rows.Scan(&l.ID, &userID, &l.Username, &l.Action, &l.Target, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, apierr.Internal(err)
		}
		l.UserID = userID
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		return nil, apierr.Internal(err)
	}
	return &LogsPayload{Logs: logs, Total: total, Limit: limit, Offset: offset}, nil
}
