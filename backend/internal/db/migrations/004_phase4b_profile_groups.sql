-- 004_phase4b_profile_groups.sql
-- Phase 4B: editable profile fields, user avatars, groups, enterprise settings.

ALTER TABLE users ADD COLUMN phone TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN timezone TEXT NOT NULL DEFAULT 'UTC';
ALTER TABLE users ADD COLUMN avatar_version TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS groups (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS user_groups (
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  group_id TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  PRIMARY KEY(user_id, group_id)
);
CREATE INDEX IF NOT EXISTS idx_user_groups_group ON user_groups(group_id);
CREATE INDEX IF NOT EXISTS idx_user_groups_user ON user_groups(user_id);

INSERT OR IGNORE INTO groups (id, name, description, created_at)
  VALUES ('grp_default0000000000000001', 'Users', 'Default group for all registered users', datetime('now'));

INSERT OR IGNORE INTO user_groups (user_id, group_id)
  SELECT id, 'grp_default0000000000000001' FROM users;

INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('server_country_code', 'BD', datetime('now')),
  ('server_country_name', 'Bangladesh', datetime('now')),
  ('server_city', '', datetime('now')),
  ('enforce_windows_filenames', 'true', datetime('now')),
  ('smtp_enabled', 'false', datetime('now')),
  ('smtp_host', '', datetime('now')),
  ('smtp_port', '587', datetime('now')),
  ('smtp_encryption', 'starttls', datetime('now')),
  ('smtp_from_address', '', datetime('now')),
  ('smtp_from_name', 'AetherDrive', datetime('now')),
  ('smtp_auth_required', 'true', datetime('now')),
  ('smtp_username', '', datetime('now')),
  ('smtp_password', '', datetime('now')),
  ('email_domains_mode', 'allow', datetime('now')),
  ('show_allowed_domains_hint', 'false', datetime('now')),
  ('username_regex', '', datetime('now')),
  ('register_show_full_name', 'true', datetime('now')),
  ('register_show_phone', 'false', datetime('now')),
  ('registration_instructions', '', datetime('now')),
  ('default_user_group', 'Users', datetime('now'));
