-- 006_phase5_sharing.sql — Phase 5A: public sharing, internal shares,
-- live download analytics, and admin sharing policy defaults.
-- shares: one row per share link / internal grant. token is the public
-- URL secret (24-char URL-safe); timestamps are RFC3339 UTC TEXT written
-- by the app (project convention).
CREATE TABLE IF NOT EXISTS shares (
  id            TEXT PRIMARY KEY,
  file_id       TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
  owner_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  share_type    TEXT NOT NULL DEFAULT 'public',  -- public | user | group
  token         TEXT UNIQUE,                     -- public link secret (NULL for internal)
  target_user_id  TEXT REFERENCES users(id) ON DELETE CASCADE,
  target_group_id TEXT REFERENCES groups(id) ON DELETE CASCADE,
  permission    TEXT NOT NULL DEFAULT 'view',    -- view | download | edit | upload_only
  label         TEXT NOT NULL DEFAULT '',
  note          TEXT NOT NULL DEFAULT '',
  password_hash TEXT NOT NULL DEFAULT '',        -- Argon2id PHC when protected
  expires_at    TEXT,                            -- NULL = never
  max_downloads INTEGER NOT NULL DEFAULT 0,      -- 0 = unlimited
  download_count INTEGER NOT NULL DEFAULT 0,
  view_count    INTEGER NOT NULL DEFAULT 0,
  total_bytes_served INTEGER NOT NULL DEFAULT 0,
  last_accessed_at TEXT,
  is_active     INTEGER NOT NULL DEFAULT 1,
  created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_shares_token ON shares(token);
CREATE INDEX IF NOT EXISTS idx_shares_owner ON shares(owner_id, share_type);
CREATE INDEX IF NOT EXISTS idx_shares_file ON shares(file_id);
CREATE INDEX IF NOT EXISTS idx_shares_target_user ON shares(target_user_id);
CREATE INDEX IF NOT EXISTS idx_shares_target_group ON shares(target_group_id);

-- Lightweight analytics log, auto-pruned to the last 200 events per share.
CREATE TABLE IF NOT EXISTS share_events (
  id          TEXT PRIMARY KEY,
  share_id    TEXT NOT NULL REFERENCES shares(id) ON DELETE CASCADE,
  event_type  TEXT NOT NULL,                     -- view | download | upload
  file_name   TEXT NOT NULL DEFAULT '',
  bytes_transferred INTEGER NOT NULL DEFAULT 0,
  ip_address  TEXT NOT NULL DEFAULT '',
  user_agent  TEXT NOT NULL DEFAULT '',
  created_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_share_events_share ON share_events(share_id, created_at DESC);

-- Admin sharing policy defaults (Phase 5A).
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('sharing_allow_public_links', 'true', datetime('now')),
  ('sharing_allow_public_upload', 'true', datetime('now')),
  ('sharing_require_password', 'false', datetime('now')),
  ('sharing_default_expiry_days', '0', datetime('now')),
  ('sharing_default_max_downloads', '0', datetime('now')),
  ('sharing_allow_internal', 'true', datetime('now'));