// Transactional finalisation for the Phase 11A small-file batch endpoint.
// All valid rows are inserted and users.used_bytes is charged once.
package files

import (
	"context"
	"database/sql"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// BatchFinalizeParams describes one already-encrypted small file.
type BatchFinalizeParams struct {
	Field          string
	ParentID       *string
	Name           string
	StorageKey     string
	SizeBytes      int64
	SHA256         string
	MimeType       string
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
}

// BatchFinalizeResult reports the outcome of one batch item.
type BatchFinalizeResult struct {
	Field string
	ID    string
	Err   error
}

// FinalizeBatchUploadedFiles inserts every non-colliding item in ONE
// transaction and increments used_bytes once by the successful total.
func (s *Service) FinalizeBatchUploadedFiles(ctx context.Context, user *authctx.User, items []BatchFinalizeParams) ([]BatchFinalizeResult, error) {
	results := make([]BatchFinalizeResult, 0, len(items))
	tx, err := s.repo.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	defer tx.Rollback() //nolint:errcheck

	now := nowUTC()
	var total int64
	for _, p := range items {
		res := BatchFinalizeResult{Field: p.Field, ID: p.StorageKey}
		dup, derr := siblingInTx(ctx, tx, user.ID, p.ParentID, p.Name)
		if derr != nil {
			return nil, apierr.Internal(derr)
		}
		if dup {
			res.Err = apierr.Conflict("already_exists", "an item with this name already exists here")
			results = append(results, res)
			continue
		}
		_, ierr := tx.ExecContext(ctx, `
			INSERT INTO files (id, user_id, parent_id, name, is_folder, storage_key,
				size_bytes, mime_type, sha256, is_starred, created_at, updated_at,
				enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad)
			VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?)`,
			p.StorageKey, user.ID, p.ParentID, p.Name, p.StorageKey,
			p.SizeBytes, p.MimeType, p.SHA256, now, now,
			p.EncAlg, p.EncKeyWrapped, p.EncNoncePrefix, p.EncAAD)
		if ierr != nil {
			if strings.Contains(strings.ToLower(ierr.Error()), "unique constraint") {
				res.Err = apierr.Conflict("already_exists", "an item with this name already exists here")
				results = append(results, res)
				continue
			}
			return nil, apierr.Internal(ierr)
		}
		total += p.SizeBytes
		results = append(results, res)
	}
	if total > 0 {
		if _, err := tx.ExecContext(ctx,
			"UPDATE users SET used_bytes = used_bytes + ?, updated_at = ? WHERE id = ?",
			total, now, user.ID); err != nil {
			return nil, apierr.Internal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apierr.Internal(err)
	}
	if len(results) > 0 {
		s.settings.LogActivity(ctx, user.ID, "files.batch_upload", itoa(len(results)), "")
	}
	return results, nil
}

func siblingInTx(ctx context.Context, tx *sql.Tx, userID string, parentID *string, name string) (bool, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM files
		WHERE user_id = ? AND parent_id IS ? AND LOWER(name) = LOWER(?) AND trashed_at IS NULL`,
		userID, parentID, name).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
