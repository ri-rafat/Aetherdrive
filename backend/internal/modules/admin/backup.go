// Admin service, Phase 6B: lightweight online database backup engine.
// Pure-Go VACUUM INTO snapshot → stream-gzip into {DATA_DIR}/backups/
// (mode 0750) as aetherdrive-db-YYYYMMDD-HHMMSS.db.gz, with automatic
// pruning beyond backup_retention_days. User file storage under
// data/storage/ is NEVER touched — snapshots contain the SQLite DB only.
// Status payloads + the daily worker live in backup_status.go.
package admin

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

// snapshotNameRe is the ONLY accepted snapshot filename shape — the single
// guard against path traversal on download/delete.
var snapshotNameRe = regexp.MustCompile(`^aetherdrive-db-[0-9]{8}-[0-9]{6}\.db\.gz$`)

const snapshotLayout = "20060102-150405"

// SnapshotInfo is one row of GET /admin/backups.
type SnapshotInfo struct {
	Filename  string `json:"filename"`
	SizeBytes int64  `json:"size_bytes"`
	CreatedAt string `json:"created_at"`
}

// ValidateSnapshotName reports whether name is a canonical snapshot file.
func ValidateSnapshotName(name string) bool { return snapshotNameRe.MatchString(name) }

func (s *Service) backupsDir() string { return filepath.Join(s.dataDir, "backups") }

func (s *Service) tempRoot() string { return filepath.Join(s.dataDir, "tmp", "uploads") }

// listSnapshotFiles returns valid snapshots newest-first (mtime-ordered).
func (s *Service) listSnapshotFiles(dir string) ([]SnapshotInfo, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []SnapshotInfo{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]SnapshotInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !snapshotNameRe.MatchString(e.Name()) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, SnapshotInfo{
			Filename:  e.Name(),
			SizeBytes: fi.Size(),
			CreatedAt: fi.ModTime().UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out, nil
}

// CreateSnapshot takes ONE online gzipped SQLite snapshot and prunes expired
// ones. The service mutex makes manual and daily runs single-flight; the
// write pool (MaxOpenConns=1) serialises the VACUUM against all mutations.
func (s *Service) CreateSnapshot(ctx context.Context) (*SnapshotInfo, int, error) {
	s.backupMu.Lock()
	defer s.backupMu.Unlock()

	dir := s.backupsDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, 0, apierr.Internal(err)
	}
	stamp := time.Now().UTC().Format(snapshotLayout)
	tmp := filepath.Join(dir, fmt.Sprintf(".tmp-snapshot-%s.db", stamp))
	final := filepath.Join(dir, "aetherdrive-db-"+stamp+".db.gz")

	// Online snapshot: VACUUM INTO writes a compacted copy of the whole DB
	// without blocking readers. The path is server-generated (never user
	// input); single quotes are doubled for the SQL string literal.
	os.Remove(tmp) // same-second re-run: VACUUM INTO refuses an existing file
	lit := strings.ReplaceAll(filepath.ToSlash(tmp), "'", "''")
	if _, err := s.repo.Write.ExecContext(ctx, "VACUUM INTO '"+lit+"'"); err != nil {
		os.Remove(tmp)
		return nil, 0, apierr.Internal(fmt.Errorf("vacuum into: %w", err))
	}

	info, err := gzipSnapshot(tmp, final)
	os.Remove(tmp)
	if err != nil {
		return nil, 0, apierr.Internal(err)
	}
	removed := s.pruneSnapshots(ctx, dir)
	return info, removed, nil
}

// gzipSnapshot streams src through compress/gzip into dst (0640).
func gzipSnapshot(src, dst string) (*SnapshotInfo, error) {
	in, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	os.Remove(dst) // same-second re-run: replace, never fail
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, err
	}
	gw := gzip.NewWriter(out)
	if _, err := io.Copy(gw, in); err != nil {
		gw.Close()
		out.Close()
		os.Remove(dst)
		return nil, err
	}
	if err := gw.Close(); err != nil {
		out.Close()
		os.Remove(dst)
		return nil, err
	}
	if err := out.Close(); err != nil {
		return nil, err
	}
	fi, err := os.Stat(dst)
	if err != nil {
		return nil, err
	}
	return &SnapshotInfo{
		Filename:  filepath.Base(dst),
		SizeBytes: fi.Size(),
		CreatedAt: fi.ModTime().UTC().Format(time.RFC3339),
	}, nil
}

// pruneSnapshots deletes snapshots older than the retention window.
func (s *Service) pruneSnapshots(ctx context.Context, dir string) int {
	days, err := s.retentionDays(ctx)
	if err != nil || days <= 0 {
		return 0
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days)
	snapshots, _ := s.listSnapshotFiles(dir)
	removed := 0
	for _, sn := range snapshots {
		ts, perr := time.Parse(time.RFC3339, sn.CreatedAt)
		if perr != nil || ts.After(cutoff) {
			continue
		}
		if os.Remove(filepath.Join(dir, sn.Filename)) == nil {
			removed++
		}
	}
	return removed
}

func (s *Service) retentionDays(ctx context.Context) (int, error) {
	v, err := s.settings.Setting(ctx, store.KeyBackupRetentionDays)
	if err != nil {
		return 7, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 90 {
		return 7, nil
	}
	return n, nil
}

// OpenSnapshot validates the filename and opens the gzipped snapshot.
func (s *Service) OpenSnapshot(filename string) (*os.File, int64, error) {
	if !ValidateSnapshotName(filename) {
		return nil, 0, apierr.BadRequest("bad_request", "invalid snapshot filename")
	}
	path := filepath.Join(s.backupsDir(), filename)
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return nil, 0, apierr.NotFound("not_found", "snapshot not found")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, apierr.Internal(err)
	}
	return f, fi.Size(), nil
}

// DeleteSnapshot validates the filename and removes the snapshot file.
func (s *Service) DeleteSnapshot(filename string) error {
	if !ValidateSnapshotName(filename) {
		return apierr.BadRequest("bad_request", "invalid snapshot filename")
	}
	if err := os.Remove(filepath.Join(s.backupsDir(), filename)); err != nil {
		if os.IsNotExist(err) {
			return apierr.NotFound("not_found", "snapshot not found")
		}
		return apierr.Internal(err)
	}
	return nil
}
