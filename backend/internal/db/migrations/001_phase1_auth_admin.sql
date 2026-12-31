-- 001_phase1_auth_admin.sql
-- Phase 1: users, sessions, settings, activity_logs.
-- IDs are ULIDs (TEXT); all timestamps written by the app are RFC3339 UTC.
-- quota_bytes: -1 = unlimited. Settings seeded idempotently.

CREATE TABLE IF NOT EXISTS users (
  id            TEXT PRIMARY KEY,
  username      TEXT NOT NULL UNIQUE,               -- stored lowercase
  email         TEXT NOT NULL UNIQUE,               -- stored lowercase
  display_name  TEXT NOT NULL DEFAULT '',
  password_hash TEXT NOT NULL,                      -- argon2id (PHC string)
  role          TEXT NOT NULL DEFAULT 'user'
                CHECK (role IN ('admin','user')),
  quota_bytes   INTEGER NOT NULL DEFAULT 5368709120, -- -1 = unlimited
  used_bytes    INTEGER NOT NULL DEFAULT 0,
  is_active     INTEGER NOT NULL DEFAULT 1,
  is_approved   INTEGER NOT NULL DEFAULT 1,
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  last_login_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(is_active, is_approved);
CREATE INDEX IF NOT EXISTS idx_users_role   ON users(role);

CREATE TABLE IF NOT EXISTS sessions (
  id         TEXT PRIMARY KEY,                      -- random 16-byte hex
  user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,                  -- SHA-256 of opaque token
  user_agent TEXT NOT NULL DEFAULT '',
  ip_address TEXT NOT NULL DEFAULT '',
  expires_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_user   ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expiry ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS settings (
  key        TEXT PRIMARY KEY,
  value      TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS activity_logs (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    TEXT REFERENCES users(id) ON DELETE SET NULL,
  action     TEXT NOT NULL,
  target     TEXT NOT NULL DEFAULT '',
  ip_address TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_activity_user_time ON activity_logs(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_activity_action    ON activity_logs(action, created_at);

-- Seed defaults (idempotent — never overwrite an existing value).
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('site_name',              'AetherDrive',  datetime('now')),
  ('allow_registration',     'true',         datetime('now')),
  ('require_admin_approval', 'true',         datetime('now')),
  ('default_quota_bytes',    '5368709120',   datetime('now'));
