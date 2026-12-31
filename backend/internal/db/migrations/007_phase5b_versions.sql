-- 007_phase5b_versions.sql — Phase 5B: file versioning & instant restore.
-- file_versions: one row per archived snapshot. storage_key is a separate
-- ULID blob under data/storage/users/{user_id}/ carrying the ciphertext
-- (or legacy plaintext) plus its full encryption envelope, so a version can
-- be streamed and decrypted on its own. version_num counts snapshots per
-- file (1 = oldest archived). created_by records the mutation source:
-- "owner" (web/UI), "webdav" (sync clients), or "share".

CREATE TABLE IF NOT EXISTS file_versions (
  id               TEXT PRIMARY KEY,
  file_id          TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
  user_id          TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  version_num      INTEGER NOT NULL,
  storage_key      TEXT NOT NULL,
  size_bytes       INTEGER NOT NULL,
  mime_type        TEXT NOT NULL DEFAULT '',
  sha256           TEXT NOT NULL DEFAULT '',
  enc_alg          TEXT NOT NULL DEFAULT '',
  enc_key_wrapped  TEXT NOT NULL DEFAULT '',
  enc_nonce_prefix TEXT NOT NULL DEFAULT '',
  enc_aad          TEXT NOT NULL DEFAULT '',
  created_by       TEXT NOT NULL DEFAULT '',
  created_at       TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_file_versions_file
  ON file_versions(file_id, version_num DESC);
CREATE INDEX IF NOT EXISTS idx_file_versions_user ON file_versions(user_id);

-- Phase 5B: versioning retention (0-50, 0 = versioning disabled).
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('max_versions_per_file', '5', datetime('now'));