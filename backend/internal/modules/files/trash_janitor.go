// Phase 11C: automatic Trash retention cleanup. Purges trashed files and
// folders older than the `trash_retention_days` setting (0 = never), reusing
// the permanent-delete path so encrypted blobs, archived versions, and
// client thumbnails are all removed and used_bytes is reclaimed exactly.
package files

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

const (
	janitorInitialDelay = 2 * time.Minute
	janitorInterval     = 6 * time.Hour
	janitorBatchLimit   = 500
)

// StartTrashJanitor runs PurgeExpiredTrash once 2 minutes after boot, then
// every 6 hours, stopping cleanly when ctx is cancelled (graceful shutdown).
func StartTrashJanitor(ctx context.Context, svc *Service) {
	go func() {
		timer := time.NewTimer(janitorInitialDelay)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				purged, bytes, err := svc.PurgeExpiredTrash(ctx)
				if err != nil {
					log.Printf("files: trash janitor failed: %v", err)
				} else if purged > 0 {
					log.Printf("files: trash janitor purged %d expired item(s), reclaimed %d bytes", purged, bytes)
				}
				timer.Reset(janitorInterval)
			}
		}
	}()
}

// PurgeExpiredTrash permanently deletes every trashed row whose trashed_at
// is older than the configured retention window. Returns items purged and
// the total bytes reclaimed across all owners.
func (s *Service) PurgeExpiredTrash(ctx context.Context) (int, int64, error) {
	days := s.trashRetentionDays(ctx)
	if days <= 0 {
		return 0, 0, nil
	}
	cutoff := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour).Format(time.RFC3339)
	rows, err := s.readDB.QueryContext(ctx, `
		SELECT id, user_id FROM files
		WHERE trashed_at IS NOT NULL AND trashed_at <= ?
		ORDER BY is_folder DESC, trashed_at ASC LIMIT ?`, cutoff, janitorBatchLimit)
	if err != nil {
		return 0, 0, err
	}
	type target struct{ id, userID string }
	targets := make([]target, 0, 32)
	for rows.Next() {
		var t target
		if scanErr := rows.Scan(&t.id, &t.userID); scanErr != nil {
			rows.Close()
			return 0, 0, scanErr
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, 0, err
	}
	rows.Close()

	purged := 0
	var reclaimed int64
	for _, t := range targets {
		// Skip children already removed with an expired parent folder.
		owner := &authctx.User{ID: t.userID}
		bytes, derr := s.PermanentDelete(ctx, owner, t.id)
		if derr != nil {
			if ae, ok := derr.(*apierr.Error); ok && ae.Status == 404 {
				continue
			}
			return purged, reclaimed, derr
		}
		purged++
		reclaimed += bytes
	}
	return purged, reclaimed, nil
}

// trashRetentionDays resolves the live retention setting (default 30).
func (s *Service) trashRetentionDays(ctx context.Context) int {
	raw, err := s.settings.Setting(ctx, store.KeyTrashRetentionDays)
	if err != nil {
		return 30
	}
	n, cerr := strconv.Atoi(strings.TrimSpace(raw))
	if cerr != nil || n < 0 || n > 365 {
		return 30
	}
	return n
}
