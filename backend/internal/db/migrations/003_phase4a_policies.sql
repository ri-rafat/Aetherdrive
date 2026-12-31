-- 003_phase4a_policies.sql
-- Phase 4A: admin theme lock + enterprise registration/password/login/upload policies.
-- Seeded idempotently (never overwrite an existing value).

INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('allow_user_theming',        'true', datetime('now')),
  ('username_min_len',          '3',    datetime('now')),
  ('username_max_len',          '32',   datetime('now')),
  ('allowed_email_domains',     '',     datetime('now')),
  ('password_min_len',          '8',    datetime('now')),
  ('password_require_upper',    'false', datetime('now')),
  ('password_require_lower',    'false', datetime('now')),
  ('password_require_number',   'false', datetime('now')),
  ('password_require_special',  'false', datetime('now')),
  ('login_max_attempts',        '5',    datetime('now')),
  ('login_lockout_minutes',     '15',   datetime('now')),
  ('session_ttl_days',          '7',    datetime('now')),
  ('max_file_size_mb',          '0',    datetime('now')),
  ('blocked_extensions',        '',     datetime('now'));
