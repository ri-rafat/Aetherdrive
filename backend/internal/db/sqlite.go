// Package db opens and configures the SQLite database (pure-Go driver,
// zero CGO) with WAL-mode pragmas tuned for a dual-core server.
//
// Dual Pool (Phase 1): a single Write handle (MaxOpenConns=1, strict
// single-writer discipline) plus a Read handle (MaxOpenConns=8) pointing at
// the same WAL database. WAL lets readers run concurrently without queuing
// behind writes; the 8-conn read cap keeps a 30-reader burst from thrashing
// a dual-core box. Read-pool concurrency above 1 is explicitly approved by
// the Lead Architect for this phase (00_AI_RULES.md §2).
package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ReadPoolSize bounds concurrent reader connections (WAL readers).
const ReadPoolSize = 8

// Handle bundles the dual pools for data/aether.db.
type Handle struct {
	Write *sql.DB // single writer; all mutations go here
	Read  *sql.DB // up to ReadPoolSize concurrent readers
	Path  string
	checkpointStop chan struct{} // Phase 7: background WAL checkpoint stop signal
	closeOnce      sync.Once     // Phase 7: ensure Close() is idempotent
}

// Open prepares the data directory and opens data/aether.db with the
// canonical pragmas from architecture/02_DB_SCHEMA.md:
//
//	PRAGMA journal_mode=WAL;
//	PRAGMA synchronous=NORMAL;
//	PRAGMA foreign_keys=ON;
//	PRAGMA busy_timeout=5000;
//
// Per-connection pragmas (synchronous, foreign_keys, busy_timeout) are
// embedded in the DSN so every pooled connection (read or write) gets them.
// journal_mode=WAL is a persistent database property and is enabled ONCE,
// explicitly, on the write pool before the read pool is opened — issuing the
// mode switch from every new reader connection can collide with the writer
// (SQLITE_PROTOCOL) when a previous process is still rolling over its WAL.
func Open(dbPath string) (*Handle, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	dsn := buildDSN(dbPath)
	write, err := openPool(dsn, 1)
	if err != nil {
		return nil, err
	}
	if err := ensureWAL(write); err != nil {
		write.Close()
		return nil, err
	}
	read, err := openPool(dsn, ReadPoolSize)
	if err != nil {
		write.Close()
		return nil, err
	}

	// Phase 7: Start background passive WAL checkpoint every 10 minutes
	// to prevent the WAL file from growing unbounded during sustained traffic.
	h := &Handle{Write: write, Read: read, Path: dbPath, checkpointStop: make(chan struct{})}
	go h.startWALCheckpointer()

	return h, nil
}

func buildDSN(dbPath string) string {
	q := url.Values{}
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(ON)")
	q.Add("_pragma", "busy_timeout(5000)")
	// Phase 7: WAL hygiene — autocheckpoint after 1000 pages, cap WAL at 64 MB.
	q.Add("_pragma", "wal_autocheckpoint(1000)")
	q.Add("_pragma", "journal_size_limit(67108864)")
	return "file:" + filepath.ToSlash(dbPath) + "?" + q.Encode()
}

// openPool opens one pool and verifies it with a ping. Transient SQLite
// lock-protocol errors (e.g. a second pool initialising against a WAL file
// that another connection is still rolling over) are retried briefly.
// Phase 8C-2: uses the self-healing driver wrapper (selfheal.go) so a
// poisoned WAL connection is discarded + re-dialed instead of failing every
// query until restart; idle connections are recycled every 5 minutes.
func openPool(dsn string, maxConns int) (*sql.DB, error) {
	registerHealDriver()
	pool, err := sql.Open(healDriverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	pool.SetMaxOpenConns(maxConns)
	pool.SetMaxIdleConns(maxConns)
	pool.SetConnMaxLifetime(0)
	pool.SetConnMaxIdleTime(5 * time.Minute)

	var pingErr error
	for attempt := 0; attempt < 4; attempt++ {
		pingErr = pool.Ping()
		if pingErr == nil {
			return pool, nil
		}
		if !isTransientLock(pingErr) {
			break
		}
		time.Sleep(time.Duration(50*(attempt+1)) * time.Millisecond)
	}
	pool.Close()
	return nil, fmt.Errorf("ping database: %w", pingErr)
}

func isTransientLock(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "locking protocol") || strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "busy")
}

// ensureWAL switches the database file into WAL mode (persistent) and
// verifies it. Transient lock-protocol errors during WAL recovery by a
// freshly-exited previous process are retried briefly before giving up.
func ensureWAL(write *sql.DB) error {
	ctx := context.Background()
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		var mode string
		err := write.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode)
		if err == nil && strings.EqualFold(mode, "wal") {
			return nil
		}
		if err == nil {
			err = fmt.Errorf("journal_mode stayed %q", mode)
		}
		lastErr = err
		if !isTransientLock(err) {
			break
		}
		time.Sleep(time.Duration(60*(attempt+1)) * time.Millisecond)
	}
	return fmt.Errorf("enable WAL mode: %w", lastErr)
}

// Close shuts down both pools and stops the background WAL checkpoint.
// Phase 7: idempotent — safe to call multiple times (e.g., defer + explicit).
func (h *Handle) Close() error {
	var closeErr error
	h.closeOnce.Do(func() {
		// Stop background checkpoint goroutine.
		if h.checkpointStop != nil {
			close(h.checkpointStop)
		}

		wErr := h.Write.Close()
		rErr := h.Read.Close()
		if wErr != nil {
			closeErr = wErr
		} else {
			closeErr = rErr
		}
	})
	return closeErr
}

// startWALCheckpointer runs a background passive checkpoint every 10 minutes
// to prevent the WAL file from growing unbounded. Passive checkpoints don't
// block readers/writers — they just flush as many frames as possible.
func (h *Handle) startWALCheckpointer() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-h.checkpointStop:
			log.Printf("aetherdrive: WAL checkpointer stopped")
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if _, err := h.Write.ExecContext(ctx, "PRAGMA wal_checkpoint(PASSIVE);"); err != nil {
				log.Printf("aetherdrive: passive WAL checkpoint failed: %v", err)
			}
			cancel()
		}
	}
}

// WALMode reports whether the database is actually running in WAL mode.
func WALMode(handle *sql.DB) (bool, error) {
	var mode string
	err := handle.QueryRow("PRAGMA journal_mode").Scan(&mode)
	if err != nil {
		return false, err
	}
	return mode == "wal", nil
}
