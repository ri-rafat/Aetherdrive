// Legacy plaintext → AES-256-GCM migration worker. One fixed goroutine
// (MAX_WORKERS=1): scans files where is_folder = 0 AND enc_alg = ”, encrypts
// each blob to a same-directory temp file with a fresh DEK, atomically
// replaces the blob with os.Rename, then updates the files row. Memory is
// bounded to 64 KB blocks per file so active traffic is never blocked.
package files

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"aetherdrive/internal/pkg/cryptostream"
)

type migrationQueue struct {
	svc     *Service
	mu      sync.Mutex
	queued  bool
	running bool
	wake    chan struct{}
}

func newMigrationQueue(svc *Service) *migrationQueue {
	q := &migrationQueue{svc: svc, wake: make(chan struct{}, 1)}
	go q.run()
	return q
}

// Active reports whether a migration job is queued or currently running.
func (q *migrationQueue) Active() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.queued || q.running
}

// Start counts legacy files and schedules the worker when idle.
func (q *migrationQueue) Start() (int, error) {
	q.mu.Lock()
	if q.queued || q.running {
		q.mu.Unlock()
		return 0, nil
	}
	var n int
	err := q.svc.repo.Read.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM files WHERE is_folder = 0 AND enc_alg = ''").Scan(&n)
	if err != nil {
		q.mu.Unlock()
		return 0, err
	}
	if n == 0 {
		q.mu.Unlock()
		return 0, nil
	}
	q.queued = true
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return n, nil
}

func (q *migrationQueue) run() {
	for range q.wake {
		q.mu.Lock()
		q.queued = false
		q.running = true
		q.mu.Unlock()
		q.processAll()
		q.mu.Lock()
		q.running = false
		q.mu.Unlock()
	}
}

func (q *migrationQueue) processAll() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	rows, err := q.svc.repo.Read.QueryContext(ctx,
		"SELECT "+fileCols+" FROM files WHERE is_folder = 0 AND enc_alg = '' ORDER BY created_at, id")
	if err != nil {
		log.Printf("files: legacy encryption scan failed: %v", err)
		return
	}
	list := make([]File, 0, 16)
	for rows.Next() {
		f, serr := scanFile(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if serr != nil {
			log.Printf("files: legacy encryption scan row failed: %v", serr)
			continue
		}
		list = append(list, *f)
	}
	_ = rows.Close()

	migrated, failed := 0, 0
	for i := range list {
		if err := q.svc.encryptLegacyBlob(ctx, &list[i]); err != nil {
			log.Printf("files: legacy encryption failed for %s: %v", list[i].ID, err)
			failed++
			continue
		}
		migrated++
	}
	log.Printf("files: legacy encryption migration finished — migrated=%d failed=%d", migrated, failed)
}

// encryptLegacyBlob encrypts one plaintext blob into a same-directory temp
// file, atomically replaces it, then persists the envelope metadata.
func (s *Service) encryptLegacyBlob(ctx context.Context, f *File) error {
	if s.keys == nil {
		return errors.New("master key not loaded")
	}
	if f.StorageKey == "" {
		return nil
	}
	src, err := os.Open(s.blobPath(f.UserID, f.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return nil // orphan row without a blob — nothing to encrypt
		}
		return err
	}
	defer src.Close()
	fi, err := src.Stat()
	if err != nil {
		return err
	}
	if fi.Size() != f.SizeBytes {
		return errors.New("blob size does not match recorded plaintext size")
	}

	dek, prefix, info, err := s.newEncryptionInfo(f.ID)
	if err != nil {
		return err
	}
	dstPath := s.blobPath(f.UserID, f.StorageKey)
	tmp, err := os.CreateTemp(filepath.Dir(dstPath), ".migrate-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o640); err != nil {
		_ = tmp.Close()
		return err
	}
	plainBytes, err := cryptostream.EncryptStreamToFile(tmp, dek, prefix, info.AAD, src)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if plainBytes != fi.Size() {
		return errors.New("migration read a different byte count than the blob size")
	}
	if err := os.Rename(tmpName, dstPath); err != nil {
		return err
	}
	committed = true
	_ = os.Chmod(dstPath, 0o640)

	_, err = s.repo.Write.ExecContext(ctx, `
		UPDATE files SET enc_alg = ?, enc_key_wrapped = ?, enc_nonce_prefix = ?, enc_aad = ?
		WHERE id = ? AND user_id = ? AND enc_alg = ''`,
		info.Alg, info.KeyWrapped, info.NoncePrefix, info.AAD, f.ID, f.UserID)
	return err
}
