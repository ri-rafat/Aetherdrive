-- Phase 11C: auto-trash retention, TOTP 2FA columns, and revocable WebDAV
-- app passwords. Every ALTER is single-line so the idempotent runner can
-- skip existing columns; seeds use INSERT OR IGNORE.

INSERT OR IGNORE INTO settings (key, value, updated_at)
VALUES ('trash_retention_days', '30', datetime('now'));

ALTER TABLE users ADD COLUMN totp_secret_enc TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN totp_enabled BOOLEAN NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN totp_backup_hashes TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS app_passwords (
  id            TEXT PRIMARY KEY,
  user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  label         TEXT NOT NULL,
  token_prefix  TEXT NOT NULL,
  token_hash    TEXT NOT NULL,
  last_used_at  DATETIME,
  created_at    DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_app_passwords_user
  ON app_passwords(user_id, created_at DESC);
