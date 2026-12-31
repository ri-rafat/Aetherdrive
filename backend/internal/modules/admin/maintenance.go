// Admin service, Phase 6B storage maintenance: orphaned temp-upload purge
// and exact per-user quota recalculation. Both run behind admin-only HTTP
// endpoints and are logged to activity_logs.
package admin

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// CleanTempResult is the POST /admin/maintenance/clean-temp response body.
type CleanTempResult struct {
	FilesRemoved   int64 `json:"files_removed"`
	BytesReclaimed int64 `json:"bytes_reclaimed"`
}

// RecalcResult is the POST /admin/maintenance/recalculate-quotas body.
type RecalcResult struct {
	UsersChecked  int `json:"users_checked"`
	UsersAdjusted int `json:"users_adjusted"`
}

// CleanTempUploads purges regular files under data/tmp/uploads/ whose
// basenames do NOT belong to an unexpired upload session. Symlinks, other
// file types, and walk errors are skipped — never fatal. Session temp paths
// are read from the DB, so an in-flight upload is always preserved.
func (s *Service) CleanTempUploads(ctx context.Context, actor *authctx.User) (*CleanTempResult, error) {
	keep := make(map[string]bool)
	cutoff := time.Now().UTC().Format(time.RFC3339)
	rows, err := s.repo.Read.QueryContext(ctx,
		"SELECT temp_path FROM upload_sessions WHERE expires_at > ?", cutoff)
	if err == nil {
		for rows.Next() {
			var p string
			if rows.Scan(&p) == nil && p != "" {
				keep[filepath.Base(p)] = true
			}
		}
		rows.Close()
	}

	res := &CleanTempResult{}
	_ = filepath.WalkDir(s.tempRoot(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if keep[d.Name()] {
			return nil
		}
		fi, serr := d.Info()
		if serr != nil {
			return nil
		}
		if os.Remove(path) == nil {
			res.FilesRemoved++
			res.BytesReclaimed += fi.Size()
		}
		return nil
	})

	s.settings.LogActivity(ctx, actor.ID, "admin.maintenance_clean_temp",
		fmt.Sprintf("removed=%d bytes=%d", res.FilesRemoved, res.BytesReclaimed), "")
	return res, nil
}

// RecalculateQuotas recomputes every user's exact used_bytes from files +
// file_versions inside one clean write-pool transaction. Trashed rows count:
// quota is only reclaimed on permanent delete, matching live semantics.
func (s *Service) RecalculateQuotas(ctx context.Context, actor *authctx.User) (*RecalcResult, error) {
	tx, err := s.repo.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	defer tx.Rollback() // no-op after Commit

	type userRow struct {
		id   string
		used int64
	}
	rows, err := tx.QueryContext(ctx, "SELECT id, used_bytes FROM users")
	if err != nil {
		return nil, apierr.Internal(err)
	}
	var users []userRow
	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.id, &u.used); err != nil {
			rows.Close()
			return nil, apierr.Internal(err)
		}
		users = append(users, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, apierr.Internal(err)
	}

	const exactSQL = `SELECT
		COALESCE((SELECT SUM(size_bytes) FROM files WHERE user_id = ?), 0) +
		COALESCE((SELECT SUM(size_bytes) FROM file_versions WHERE user_id = ?), 0)`

	res := &RecalcResult{UsersChecked: len(users)}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, u := range users {
		var actual int64
		if err := tx.QueryRowContext(ctx, exactSQL, u.id, u.id).Scan(&actual); err != nil {
			return nil, apierr.Internal(err)
		}
		if actual == u.used {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE users SET used_bytes = ?, updated_at = ? WHERE id = ?",
			actual, now, u.id); err != nil {
			return nil, apierr.Internal(err)
		}
		res.UsersAdjusted++
	}

	if err := tx.Commit(); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.maintenance_recalc_quotas",
		fmt.Sprintf("checked=%d adjusted=%d", res.UsersChecked, res.UsersAdjusted), "")
	return res, nil
}
