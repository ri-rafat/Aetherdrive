// Package quota is the shared hard-quota arithmetic used by the files and
// uploads modules: read used/quota for a user, sum reserved (in-flight
// upload) bytes, and enforce "used + reserved + incoming <= quota"
// atomically before any blob is committed. quota_bytes = -1 → unlimited.
package quota

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"aetherdrive/internal/pkg/apierr"
)

// Exceeded is the canonical quota error (HTTP 413, code quota_exceeded).
func Exceeded() *apierr.Error {
	return apierr.New(413, "quota_exceeded", "storage quota exceeded")
}

// UsedAndQuota reads the user's current usage and hard limit.
func UsedAndQuota(ctx context.Context, db *sql.DB, userID string) (used, limit int64, err error) {
	err = db.QueryRowContext(ctx,
		"SELECT used_bytes, quota_bytes FROM users WHERE id = ?", userID).Scan(&used, &limit)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, apierr.Unauthorized("unauthorized", "account no longer exists")
	}
	return used, limit, err
}

// Reserved sums the total_size of a user's live upload sessions — bytes
// already promised to in-flight resumable uploads.
func Reserved(ctx context.Context, db *sql.DB, userID string) (int64, error) {
	var reserved int64
	now := time.Now().UTC().Format(time.RFC3339)
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_size), 0) FROM upload_sessions
		WHERE user_id = ? AND expires_at > ?`, userID, now).Scan(&reserved)
	return reserved, err
}

// Fits reports whether adding `incoming` bytes on top of current usage and
// reservations stays within the hard quota (unlimited when limit < 0).
func Fits(used, reserved, incoming, limit int64) bool {
	if limit < 0 {
		return true
	}
	return used+reserved+incoming <= limit
}

// Check returns Exceeded() unless the addition fits the quota.
func Check(used, reserved, incoming, limit int64) error {
	if !Fits(used, reserved, incoming, limit) {
		return Exceeded()
	}
	return nil
}
