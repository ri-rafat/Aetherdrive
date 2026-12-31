// Endpoint core: POST /api/v1/folders/ensure-tree.
package folders

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/store"
)

// EnsureInput is the request body for ensure-tree.
type EnsureInput struct {
	ParentID *string  `json:"parent_id"`
	Paths    []string `json:"paths"`
}

// EnsureResult maps every relative folder path to its ULID.
type EnsureResult struct {
	Folders map[string]string `json:"folders"`
}

const maxEnsurePaths = 500

type pathSpec struct {
	full  string
	parts []string
}

// EnsureTree creates missing folders idempotently inside one transaction.
func (s *Service) EnsureTree(ctx context.Context, user *authctx.User, in EnsureInput) (*EnsureResult, error) {
	if len(in.Paths) > maxEnsurePaths {
		return nil, apierr.BadRequest("bad_request", "at most 500 paths per request")
	}
	if err := s.validateParent(ctx, user.ID, in.ParentID); err != nil {
		return nil, err
	}
	enforceWin := true
	if s.settings != nil {
		if v, err := s.settings.BoolSetting(ctx, store.KeyEnforceWindowsNames); err == nil {
			enforceWin = v
		}
	}
	seen := make(map[string]bool, len(in.Paths))
	specs := make([]pathSpec, 0, len(in.Paths))
	for _, raw := range in.Paths {
		full, parts, err := normalizePath(raw, enforceWin)
		if err != nil {
			return nil, err
		}
		if seen[full] {
			continue
		}
		seen[full] = true
		specs = append(specs, pathSpec{full: full, parts: parts})
	}
	sort.Slice(specs, func(i, j int) bool {
		if len(specs[i].parts) != len(specs[j].parts) {
			return len(specs[i].parts) < len(specs[j].parts)
		}
		return specs[i].full < specs[j].full
	})
	return s.ensureAll(ctx, user.ID, in.ParentID, specs)
}

func (s *Service) ensureAll(ctx context.Context, userID string, base *string, specs []pathSpec) (*EnsureResult, error) {
	tx, err := s.write.BeginTx(ctx, nil)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	defer tx.Rollback() //nolint:errcheck

	folders := make(map[string]string, len(specs))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, sp := range specs {
		parentID := base
		parentPath := ""
		for _, part := range sp.parts {
			full := part
			if parentPath != "" {
				full = parentPath + "/" + part
			}
			if id, ok := folders[full]; ok {
				parentID, parentPath = &id, full
				continue
			}
			id, err := resolveFolder(ctx, tx, userID, parentID, part, now)
			if err != nil {
				return nil, err
			}
			folders[full] = id
			parentID, parentPath = &id, full
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apierr.Internal(err)
	}
	return &EnsureResult{Folders: folders}, nil
}

func resolveFolder(ctx context.Context, tx *sql.Tx, userID string, parentID *string, name, now string) (string, error) {
	var id string
	var isFolder int
	err := tx.QueryRowContext(ctx, `
		SELECT id, is_folder FROM files
		WHERE user_id = ? AND parent_id IS ? AND LOWER(name) = LOWER(?) AND trashed_at IS NULL`,
		userID, parentID, name).Scan(&id, &isFolder)
	if err == nil {
		if isFolder == 0 {
			return "", apierr.Conflict("already_exists", "a file with this name blocks folder creation")
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", apierr.Internal(err)
	}
	id, err = idgen.NewULID()
	if err != nil {
		return "", apierr.Internal(err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO files (id, user_id, parent_id, name, is_folder, storage_key,
			size_bytes, mime_type, sha256, is_starred, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, '', 0, '', '', 0, ?, ?)`,
		id, userID, parentID, name, now, now)
	if err != nil {
		return "", apierr.Internal(err)
	}
	return id, nil
}
