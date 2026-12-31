// Files service, upload finalisation: the single DB transaction that turns
// a fully-received, disk-merged blob into a visible files row and charges
// the user's quota. Called by the uploads module via this service symbol
// (00_AI_RULES.md §1 — modules interact through service symbols).
package files

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// FinalizeParams describes the completed upload blob.
type FinalizeParams struct {
	UserID     string
	ParentID   *string
	Name       string
	StorageKey string // ULID blob name already sitting in the user's dir
	SizeBytes  int64
	SHA256     string
	MimeType   string
	// Phase 4C envelope encryption metadata (empty for legacy plaintext).
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
	// Source tags the version snapshot created by a same-name overwrite
	// ("owner" | "webdav" | "share"). Defaults to "owner" when empty.
	Source string
}

// FinalizeUploadedFile inserts the files row and increments users.used_bytes
// in ONE transaction on the single-writer pool — the quota charge and the
// row can never disagree. A sibling-name collision rolls the whole thing
// back and surfaces 409 (the caller removes the orphan blob).
func (s *Service) FinalizeUploadedFile(ctx context.Context, user *authctx.User, p FinalizeParams) (*File, error) {
	now := nowUTC()
	// Phase 5B: a same-name live sibling means this upload replaces the
	// existing file — snapshot the old blob into file_versions and swap the
	// row instead of failing with 409.
	if dup, err := s.repo.FindSibling(ctx, user.ID, p.ParentID, p.Name); err != nil {
		return nil, apierr.Internal(err)
	} else if dup != nil {
		if dup.IsFolder {
			return nil, apierr.Conflict("already_exists", "an item with this name already exists here")
		}
		source := p.Source
		if source == "" {
			source = "owner"
		}
		return s.OverwriteExistingFile(ctx, user, OverwriteParams{
			FileID: dup.ID, StorageKey: p.StorageKey, SizeBytes: p.SizeBytes,
			MimeType: p.MimeType, SHA256: p.SHA256,
			EncAlg: p.EncAlg, EncKeyWrapped: p.EncKeyWrapped,
			EncNoncePrefix: p.EncNoncePrefix, EncAAD: p.EncAAD,
			Source: source,
		})
	}
	f := &File{
		ID: p.StorageKey, UserID: p.UserID, ParentID: p.ParentID, Name: p.Name,
		StorageKey: p.StorageKey, SizeBytes: p.SizeBytes, MimeType: p.MimeType,
		SHA256: p.SHA256, CreatedAt: now, UpdatedAt: now,
		EncAlg: p.EncAlg, EncKeyWrapped: p.EncKeyWrapped,
		EncNoncePrefix: p.EncNoncePrefix, EncAAD: p.EncAAD,
	}

	tx, err := s.repo.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback-after-commit is a no-op

	_, err = tx.ExecContext(ctx, `
		INSERT INTO files (id, user_id, parent_id, name, is_folder, storage_key,
			size_bytes, mime_type, sha256, is_starred, created_at, updated_at,
			enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad)
		VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
		f.ID, f.UserID, f.ParentID, f.Name, f.StorageKey,
		f.SizeBytes, f.MimeType, f.SHA256, f.CreatedAt, f.UpdatedAt,
		f.EncAlg, f.EncKeyWrapped, f.EncNoncePrefix, f.EncAAD)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
			return nil, apierr.Conflict("already_exists", "an item with this name already exists here")
		}
		return nil, apierr.Internal(err)
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE users SET used_bytes = used_bytes + ?, updated_at = ? WHERE id = ?",
		f.SizeBytes, now, f.UserID); err != nil {
		return nil, apierr.Internal(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apierr.Internal(err)
	}

	s.settings.LogActivity(ctx, f.UserID, "files.upload", f.Name, "")
	return f, nil
}

// SetSHA256 stores the asynchronously computed digest for a committed
// upload (owner-scoped). Called by the uploads module's hash worker.
func (s *Service) SetSHA256(ctx context.Context, userID, fileID, sha string) error {
	_, err := s.repo.Write.ExecContext(ctx,
		"UPDATE files SET sha256 = ? WHERE id = ? AND user_id = ?", sha, fileID, userID)
	return err
}
