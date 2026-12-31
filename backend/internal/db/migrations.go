// Embedded SQL migration runner. Migrations live in migrations/*.sql, are
// named NNN_short_name.sql, and execute on the Write pool inside a
// transaction. Startup calls Migrate before any handler is registered.
//
// Phase 8C-2 hardening: EVERY migration runs idempotently on every boot.
// CREATE ... IF NOT EXISTS statements are naturally re-runnable; ALTER TABLE
// ADD COLUMN lines are skipped when the column already exists (so a database
// whose schema_migrations lied, or that was half-upgraded, heals cleanly).
// After the pass, healSchema verifies every required column exists.
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type migration struct {
	version int
	name    string
	body    string
}

const schemaMigrationsDDL = `CREATE TABLE IF NOT EXISTS schema_migrations (
	version  INTEGER PRIMARY KEY,
	name     TEXT NOT NULL,
	applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);`

// alterAddRe matches single-line "ALTER TABLE t ADD COLUMN c ...;" statements.
var alterAddRe = regexp.MustCompile(`(?im)^[ \t]*ALTER[ \t]+TABLE[ \t]+([A-Za-z_][A-Za-z0-9_]*)[ \t]+ADD[ \t]+COLUMN[ \t]+([A-Za-z_][A-Za-z0-9_]*)\b[^;]*;`)

// Migrate applies every embedded migration idempotently (see file header).
// It is safe to call on every boot and on any older database.
func Migrate(write *sql.DB) error {
	if _, err := write.Exec(schemaMigrationsDDL); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	recorded, err := appliedVersions(write)
	if err != nil {
		return err
	}
	for _, m := range migrations {
		if err := applyMigration(write, m, recorded[m.version]); err != nil {
			return fmt.Errorf("migration %03d_%s: %w", m.version, m.name, err)
		}
	}
	return nil
}

func loadMigrations() ([]migration, error) {
	dirEntries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}
	paths := make([]string, 0, len(dirEntries))
	for _, e := range dirEntries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			paths = append(paths, "migrations/"+e.Name())
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no embedded migrations found")
	}
	return parseMigrations(paths)
}

func parseMigrations(paths []string) ([]migration, error) {
	out := make([]migration, 0, len(paths))
	for _, p := range paths {
		base := filepath.Base(p)
		dot := strings.IndexByte(base, '_')
		if dot <= 0 {
			return nil, fmt.Errorf("migration file %q must be named NNN_name.sql", base)
		}
		version, err := strconv.Atoi(base[:dot])
		if err != nil {
			return nil, fmt.Errorf("migration %q: bad version prefix: %w", base, err)
		}
		body, err := migrationFS.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", base, err)
		}
		out = append(out, migration{
			version: version,
			name:    strings.TrimSuffix(base[dot+1:], ".sql"),
			body:    string(body),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	return out, nil
}

func appliedVersions(write *sql.DB) (map[int]bool, error) {
	rows, err := write.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("query schema_migrations: %w", err)
	}
	defer rows.Close()
	applied := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

// stripExistingAlters removes ALTER TABLE ... ADD COLUMN statements whose
// column already exists, so re-running a migration never trips
// "duplicate column name".
func stripExistingAlters(tx *sql.Tx, body string) (string, error) {
	var firstErr error
	out := alterAddRe.ReplaceAllStringFunc(body, func(stmt string) string {
		m := alterAddRe.FindStringSubmatch(stmt)
		if len(m) != 3 {
			return stmt
		}
		ok, err := columnExists(tx, m[1], m[2])
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			return ""
		}
		if ok {
			return ""
		}
		return stmt
	})
	return out, firstErr
}

func applyMigration(write *sql.DB, m migration, alreadyRecorded bool) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(80*attempt) * time.Millisecond)
		}
		lastErr = applyMigrationOnce(write, m, alreadyRecorded)
		if lastErr == nil {
			return nil
		}
		if !isTransientConnError(lastErr) {
			return lastErr
		}
	}
	return lastErr
}

func applyMigrationOnce(write *sql.DB, m migration, alreadyRecorded bool) error {
	tx, err := write.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	body, err := stripExistingAlters(tx, m.body)
	if err != nil {
		return err
	}
	if strings.TrimSpace(body) != "" {
		if _, err := tx.Exec(body); err != nil {
			return err
		}
	}
	if err := healSchema(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(
		"INSERT OR IGNORE INTO schema_migrations (version, name, applied_at) VALUES (?, ?, datetime('now'))",
		m.version, m.name); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if !alreadyRecorded {
		log.Printf("db: applied migration %03d_%s", m.version, m.name)
	}
	return nil
}
