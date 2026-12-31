-- 009_phase8c_recovery.sql — Phase 8C-2: dual-mode password recovery.
-- users.recovery_code_hash: Argon2id PHC of the user's personal 16-char
-- recovery code ('' = none generated yet).
-- password_resets: single-use reset records — kind 'email_otp' holds the
-- SHA-256 of a 6-digit OTP; kind 'admin_link' holds the SHA-256 of a 32-byte
-- URL-safe token. Every row expires after 15 minutes and is marked used_at
-- when consumed. Timestamps are RFC3339 UTC TEXT written by the app.

ALTER TABLE users ADD COLUMN recovery_code_hash TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS password_resets (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL CHECK (kind IN ('email_otp','admin_link')),
  code_hash  TEXT NOT NULL,
  attempts   INTEGER NOT NULL DEFAULT 0,
  expires_at DATETIME NOT NULL,
  used_at    DATETIME,
  created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_password_resets_user
  ON password_resets(user_id, kind, expires_at);
