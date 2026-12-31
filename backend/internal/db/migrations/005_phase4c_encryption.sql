-- 005_phase4c_encryption.sql
-- Phase 4C: AES-256-GCM 64 KB chunked encryption at rest (envelope keys).
-- enc_alg = '' means legacy plaintext; 'aes-256-gcm-64k' means encrypted.
-- enc_key_wrapped is the base64 KEK-wrapped per-file DEK; enc_nonce_prefix
-- is the 8-char hex of the 4-byte nonce prefix; enc_aad is the stable AAD
-- context (upload id / file id). upload_sessions carries the same columns
-- so chunks are encrypted while in flight into the .part file.

ALTER TABLE files ADD COLUMN enc_alg TEXT NOT NULL DEFAULT '';
ALTER TABLE files ADD COLUMN enc_key_wrapped TEXT NOT NULL DEFAULT '';
ALTER TABLE files ADD COLUMN enc_nonce_prefix TEXT NOT NULL DEFAULT '';
ALTER TABLE files ADD COLUMN enc_aad TEXT NOT NULL DEFAULT '';

ALTER TABLE upload_sessions ADD COLUMN enc_alg TEXT NOT NULL DEFAULT '';
ALTER TABLE upload_sessions ADD COLUMN enc_key_wrapped TEXT NOT NULL DEFAULT '';
ALTER TABLE upload_sessions ADD COLUMN enc_nonce_prefix TEXT NOT NULL DEFAULT '';
ALTER TABLE upload_sessions ADD COLUMN enc_aad TEXT NOT NULL DEFAULT '';

-- Enable encryption at rest by default: every new upload is encrypted.
INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES
  ('encryption_at_rest', 'true', datetime('now'));
