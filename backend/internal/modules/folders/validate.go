// Path + parent validation helpers for ensure-tree.
package folders

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
)

func (s *Service) validateParent(ctx context.Context, userID string, parentID *string) error {
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		return nil
	}
	var isFolder int
	err := s.read.QueryRowContext(ctx, `
		SELECT is_folder FROM files
		WHERE id = ? AND user_id = ? AND trashed_at IS NULL`,
		*parentID, userID).Scan(&isFolder)
	if errors.Is(err, sql.ErrNoRows) || isFolder == 0 {
		return apierr.BadRequest("bad_request", "target parent folder does not exist")
	}
	if err != nil {
		return apierr.Internal(err)
	}
	return nil
}

func normalizePath(raw string, enforceWindows bool) (string, []string, error) {
	raw = strings.Trim(strings.TrimSpace(raw), "/")
	if raw == "" {
		return "", nil, apierr.BadRequest("bad_request", "folder path must not be empty")
	}
	if strings.Contains(raw, `\`) {
		return "", nil, apierr.BadRequest("bad_request", "folder path must use '/' separators")
	}
	parts := strings.Split(raw, "/")
	for _, part := range parts {
		if err := files.ValidateName(part); err != nil {
			return "", nil, err
		}
		if enforceWindows {
			if err := files.ValidateWindowsName(part); err != nil {
				return "", nil, err
			}
		}
	}
	return strings.Join(parts, "/"), parts, nil
}
