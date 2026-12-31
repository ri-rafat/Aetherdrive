// Schema self-heal (Phase 8C-2): after the idempotent migration pass, verify
// that every column added by later phases ACTUALLY exists on the live file.
// Older/half-applied databases (e.g. schema_migrations rows present while
// the ALTER never landed) are repaired in place so no query can fail with
// "no such column" and no login can return 500.
package db

import (
	"database/sql"
	"fmt"
)

// requiredColumn is one column that must exist, with the idempotent DDL that
// adds it when missing.
type requiredColumn struct {
	table  string
	column string
	ddl    string
}

var requiredColumns = []requiredColumn{
	{"users", "phone", "ALTER TABLE users ADD COLUMN phone TEXT NOT NULL DEFAULT ''"},
	{"users", "bio", "ALTER TABLE users ADD COLUMN bio TEXT NOT NULL DEFAULT ''"},
	{"users", "timezone", "ALTER TABLE users ADD COLUMN timezone TEXT NOT NULL DEFAULT 'UTC'"},
	{"users", "avatar_version", "ALTER TABLE users ADD COLUMN avatar_version TEXT NOT NULL DEFAULT ''"},
	{"users", "last_seen_at", "ALTER TABLE users ADD COLUMN last_seen_at TEXT NOT NULL DEFAULT ''"},
	{"users", "recovery_code_hash", "ALTER TABLE users ADD COLUMN recovery_code_hash TEXT NOT NULL DEFAULT ''"},
	{"files", "enc_alg", "ALTER TABLE files ADD COLUMN enc_alg TEXT NOT NULL DEFAULT ''"},
	{"files", "enc_key_wrapped", "ALTER TABLE files ADD COLUMN enc_key_wrapped TEXT NOT NULL DEFAULT ''"},
	{"files", "enc_nonce_prefix", "ALTER TABLE files ADD COLUMN enc_nonce_prefix TEXT NOT NULL DEFAULT ''"},
	{"files", "enc_aad", "ALTER TABLE files ADD COLUMN enc_aad TEXT NOT NULL DEFAULT ''"},
	{"upload_sessions", "enc_alg", "ALTER TABLE upload_sessions ADD COLUMN enc_alg TEXT NOT NULL DEFAULT ''"},
	{"upload_sessions", "enc_key_wrapped", "ALTER TABLE upload_sessions ADD COLUMN enc_key_wrapped TEXT NOT NULL DEFAULT ''"},
	{"upload_sessions", "enc_nonce_prefix", "ALTER TABLE upload_sessions ADD COLUMN enc_nonce_prefix TEXT NOT NULL DEFAULT ''"},
	{"upload_sessions", "enc_aad", "ALTER TABLE upload_sessions ADD COLUMN enc_aad TEXT NOT NULL DEFAULT ''"},
	{"users", "share_brand_name", "ALTER TABLE users ADD COLUMN share_brand_name TEXT NOT NULL DEFAULT ''"},
	{"users", "share_brand_bio", "ALTER TABLE users ADD COLUMN share_brand_bio TEXT NOT NULL DEFAULT ''"},
	{"users", "share_brand_url", "ALTER TABLE users ADD COLUMN share_brand_url TEXT NOT NULL DEFAULT ''"},
	{"users", "share_logo_version", "ALTER TABLE users ADD COLUMN share_logo_version TEXT NOT NULL DEFAULT ''"},
	{"users", "share_after_download_enabled", "ALTER TABLE users ADD COLUMN share_after_download_enabled BOOLEAN NOT NULL DEFAULT 0"},
	{"users", "share_after_download_note", "ALTER TABLE users ADD COLUMN share_after_download_note TEXT NOT NULL DEFAULT ''"},
	{"shares", "after_download_enabled", "ALTER TABLE shares ADD COLUMN after_download_enabled BOOLEAN NOT NULL DEFAULT 0"},
	{"shares", "after_download_note", "ALTER TABLE shares ADD COLUMN after_download_note TEXT NOT NULL DEFAULT ''"},
	{"users", "totp_secret_enc", "ALTER TABLE users ADD COLUMN totp_secret_enc TEXT NOT NULL DEFAULT ''"},
	{"users", "totp_enabled", "ALTER TABLE users ADD COLUMN totp_enabled BOOLEAN NOT NULL DEFAULT 0"},
	{"users", "totp_backup_hashes", "ALTER TABLE users ADD COLUMN totp_backup_hashes TEXT NOT NULL DEFAULT ''"},
}

// columnExists checks a column on the current transaction connection (so it
// always sees uncommitted DDL from the same migration pass).
func columnExists(tx *sql.Tx, table, column string) (bool, error) {
	var n int
	err := tx.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, column).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("pragma_table_info(%s): %w", table, err)
	}
	return n > 0, nil
}

// tableExists reports whether table exists on the transaction connection.
func tableExists(tx *sql.Tx, table string) (bool, error) {
	var n int
	err := tx.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// healSchema adds any missing required column inside tx. Safe on every boot
// and after any partial migration pass: tables not created yet are skipped
// (their own migration creates them with every column).
func healSchema(tx *sql.Tx) error {
	for _, rc := range requiredColumns {
		hasTable, err := tableExists(tx, rc.table)
		if err != nil {
			return err
		}
		if !hasTable {
			continue
		}
		ok, err := columnExists(tx, rc.table, rc.column)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := tx.Exec(rc.ddl); err != nil {
			return fmt.Errorf("heal %s.%s: %w", rc.table, rc.column, err)
		}
	}
	return nil
}
