-- Phase 9C: per-user public share branding + per-share after-download notes.
-- Every ALTER is single-line so the idempotent runner can skip existing
-- columns; the settings seed is INSERT OR IGNORE.

ALTER TABLE users ADD COLUMN share_brand_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN share_brand_bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN share_brand_url TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN share_logo_version TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN share_after_download_enabled BOOLEAN NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN share_after_download_note TEXT NOT NULL DEFAULT '';

ALTER TABLE shares ADD COLUMN after_download_enabled BOOLEAN NOT NULL DEFAULT 0;
ALTER TABLE shares ADD COLUMN after_download_note TEXT NOT NULL DEFAULT '';

INSERT OR IGNORE INTO settings (key, value, updated_at)
VALUES ('sharing_allow_user_branding', 'true', datetime('now'));
