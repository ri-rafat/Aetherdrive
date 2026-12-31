// Admin service, Phase 6B: backups status payload + the single daily
// backup worker. Master-key guidance is metadata ONLY — raw key bytes are
// never returned, and the key path hint is relative, never absolute.
package admin

import (
	"context"
	"io/fs"
	"log"
	"path/filepath"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

// BackupsPayload is the GET /admin/backups response body.
type BackupsPayload struct {
	Snapshots        []SnapshotInfo `json:"snapshots"`
	AutoDaily        bool           `json:"auto_daily"`
	RetentionDays    int            `json:"retention_days"`
	DBSizeBytes      int64          `json:"db_size_bytes"`
	TempUploadsBytes int64          `json:"temp_uploads_bytes"`
	KeySource        string         `json:"key_source"`
	KeyPathHint      string         `json:"key_path_hint"`
}

// BackupsStatus assembles the full admin backups & maintenance payload.
func (s *Service) BackupsStatus(ctx context.Context) (*BackupsPayload, error) {
	auto, _ := s.settings.BoolSetting(ctx, store.KeyBackupAutoDaily)
	days, _ := s.retentionDays(ctx)
	snapshots, err := s.listSnapshotFiles(s.backupsDir())
	if err != nil {
		return nil, apierr.Internal(err)
	}
	dbSize, _ := s.dbSizeBytes(ctx)
	return &BackupsPayload{
		Snapshots:        snapshots,
		AutoDaily:        auto,
		RetentionDays:    days,
		DBSizeBytes:      dbSize,
		TempUploadsBytes: s.tempUploadsBytes(),
		KeySource:        s.masterKeySource(),
		KeyPathHint:      s.masterKeyHint(),
	}, nil
}

// dbSizeBytes reads the live SQLite size via page pragmas (no file guess).
func (s *Service) dbSizeBytes(ctx context.Context) (int64, error) {
	var pages, size int64
	if err := s.repo.Write.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
		return 0, err
	}
	if err := s.repo.Write.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size); err != nil {
		return 0, err
	}
	return pages * size, nil
}

// tempUploadsBytes sums every regular file under data/tmp/uploads/.
func (s *Service) tempUploadsBytes() int64 {
	var total int64
	_ = filepath.WalkDir(s.tempRoot(), func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if fi, serr := d.Info(); serr == nil {
			total += fi.Size()
		}
		return nil
	})
	return total
}

func (s *Service) masterKeySource() string {
	if s.keys == nil || s.keys.KeySource() == "" {
		return "file"
	}
	return s.keys.KeySource()
}

// masterKeyHint is a RELATIVE, non-secret location hint.
func (s *Service) masterKeyHint() string {
	if s.keys != nil && s.keys.KeySource() == "env" {
		return "AETHER_MASTER_KEY environment variable (64-char hex)"
	}
	return "data/.master.key (relative to DATA_DIR, mode 0600)"
}

// StartDailyBackup launches the single daily-backup worker: every 6 hours it
// checks whether backup_auto_daily is on and the newest snapshot is older
// than 24 hours (or none exists), then snapshots once. Documented bounded-
// goroutine exception (00_AI_RULES.md §4): fixed lifecycle, stopped with ctx.
func StartDailyBackup(ctx context.Context, svc *Service) {
	go func() {
		check := func() {
			cctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			auto, err := svc.settings.BoolSetting(cctx, store.KeyBackupAutoDaily)
			if err != nil || !auto {
				return
			}
			snapshots, err := svc.listSnapshotFiles(svc.backupsDir())
			if err != nil {
				return
			}
			if len(snapshots) > 0 {
				ts, perr := time.Parse(time.RFC3339, snapshots[0].CreatedAt)
				if perr == nil && time.Since(ts) < 24*time.Hour {
					return
				}
			}
			if _, removed, cerr := svc.CreateSnapshot(cctx); cerr != nil {
				log.Printf("admin: daily backup failed: %v", cerr)
			} else {
				log.Printf("admin: daily backup snapshot created (pruned %d expired)", removed)
			}
		}
		check()
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				check()
			}
		}
	}()
}
