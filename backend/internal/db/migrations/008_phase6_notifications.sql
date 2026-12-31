-- 008_phase6_notifications.sql — Phase 6A: dual-role notification center,
-- live presence column, adaptive storage profile + compression settings.
-- notifications: one row per in-app alert. audience routes the row to the
-- user's Personal or Admin inbox; dedup_key powers the 30-minute anti-spam
-- window (NotifyDeduplicated updates the row in place instead of spamming).
-- is_read uses INTEGER 0/1 to match the users table boolean convention.

CREATE TABLE IF NOT EXISTS notifications (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  audience   TEXT NOT NULL DEFAULT 'user'
             CHECK (audience IN ('user','admin')),
  category   TEXT NOT NULL DEFAULT 'system'
             CHECK (category IN ('approval','security','system','share','upload','quota','announcement')),
  severity   TEXT NOT NULL DEFAULT 'info'
             CHECK (severity IN ('info','warning','danger')),
  title      TEXT NOT NULL,
  body       TEXT NOT NULL,
  action_url TEXT NOT NULL DEFAULT '',
  dedup_key  TEXT NOT NULL DEFAULT '',
  is_read    INTEGER NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notifications_user
  ON notifications(user_id, is_read, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_dedup
  ON notifications(dedup_key, created_at DESC);

-- Live presence: last DB-flushed sighting of each user (in-memory tracker
-- touches at most once per 60 s; see internal/modules/auth/presence.go).
ALTER TABLE users ADD COLUMN last_seen_at TEXT NOT NULL DEFAULT '';

-- Phase 6A settings: adaptive HDD/SSD profile + selective block compression.
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('storage_profile', 'auto', datetime('now')),
  ('compression_enabled', 'true', datetime('now'));