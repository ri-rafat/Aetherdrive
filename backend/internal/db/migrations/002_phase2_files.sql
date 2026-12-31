-- 002_phase2_files.sql
-- Phase 2: the high-concurrency core file engine.
-- files: virtual folder tree + blob metadata. storage_key is the RELATIVE
-- path under data/storage/users/{user_id}/ (always the ULID file id — raw
-- filenames never touch the filesystem). IDs are ULIDs (TEXT); timestamps
-- are RFC3339 UTC written by the app.

CREATE TABLE IF NOT EXISTS files (
  id            TEXT PRIMARY KEY,
  user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  parent_id     TEXT REFERENCES files(id) ON DELETE CASCADE,
  name          TEXT NOT NULL,
  is_folder     INTEGER NOT NULL DEFAULT 0,
  storage_key   TEXT NOT NULL DEFAULT '',            -- '' for folders
  size_bytes    INTEGER NOT NULL DEFAULT 0,
  mime_type     TEXT NOT NULL DEFAULT '',
  sha256        TEXT NOT NULL DEFAULT '',
  is_starred    INTEGER NOT NULL DEFAULT 0,
  trashed_at    TEXT,                                -- NULL = live; set = in Trash
  original_parent_id TEXT,                           -- parent at trash time (restore hint)
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL
);

-- Listing / tree / recent / trash access paths.
CREATE INDEX IF NOT EXISTS idx_files_list   ON files(user_id, parent_id, trashed_at);
CREATE INDEX IF NOT EXISTS idx_files_star   ON files(user_id, is_starred);
CREATE INDEX IF NOT EXISTS idx_files_recent ON files(user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_files_trash  ON files(user_id, trashed_at);

-- Non-trashed siblings may never share a name (case-insensitive).
CREATE UNIQUE INDEX IF NOT EXISTS uniq_files_sibling
  ON files(user_id, COALESCE(parent_id, ''), LOWER(name))
  WHERE trashed_at IS NULL;

-- Instant filename search: SQLite FTS5 (verified available in modernc.org/sqlite
-- v1.34.4), kept in sync with `files` by the triggers below.
CREATE VIRTUAL TABLE IF NOT EXISTS files_fts USING fts5(file_id, user_id UNINDEXED, name);

CREATE TRIGGER IF NOT EXISTS files_fts_insert AFTER INSERT ON files BEGIN
  INSERT INTO files_fts(rowid, file_id, user_id, name)
  VALUES (new.rowid, new.id, new.user_id, new.name);
END;

CREATE TRIGGER IF NOT EXISTS files_fts_update AFTER UPDATE OF name ON files BEGIN
  DELETE FROM files_fts WHERE rowid = old.rowid;
  INSERT INTO files_fts(rowid, file_id, user_id, name)
  VALUES (new.rowid, new.id, new.user_id, new.name);
END;

CREATE TRIGGER IF NOT EXISTS files_fts_delete AFTER DELETE ON files BEGIN
  DELETE FROM files_fts WHERE rowid = old.rowid;
END;

-- Tags: per-user labels with an accent color (default signature teal).
CREATE TABLE IF NOT EXISTS tags (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  color      TEXT NOT NULL DEFAULT '#14B8A6',
  created_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tags_name ON tags(user_id, LOWER(name));

CREATE TABLE IF NOT EXISTS file_tags (
  file_id TEXT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
  tag_id  TEXT NOT NULL REFERENCES tags(id)  ON DELETE CASCADE,
  PRIMARY KEY (file_id, tag_id)
);
CREATE INDEX IF NOT EXISTS idx_file_tags_tag ON file_tags(tag_id);

-- Resumable chunked uploads: chunk bodies stream straight to
-- data/tmp/uploads/{id}/{index}.chunk — never through RAM. total_size is
-- reserved against the user quota the moment a session is created.
CREATE TABLE IF NOT EXISTS upload_sessions (
  id              TEXT PRIMARY KEY,
  user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  parent_id       TEXT,
  filename        TEXT NOT NULL,
  total_size      INTEGER NOT NULL DEFAULT 0,
  chunk_size      INTEGER NOT NULL DEFAULT 5242880,
  received_chunks TEXT NOT NULL DEFAULT '[]',        -- JSON array of received indexes
  temp_path       TEXT NOT NULL DEFAULT '',
  expires_at      TEXT NOT NULL,
  created_at      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_upload_sessions_user ON upload_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_upload_sessions_exp  ON upload_sessions(expires_at);

-- Seed the admin-configurable default branding theme (idempotent).
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('theme_preset', 'emerald', datetime('now'));
