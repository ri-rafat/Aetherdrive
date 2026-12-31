// Files service, Phase 11B: owner-scoped bulk actions over mixed file ids
// and folder ids. Every requested id is validated BEFORE any mutation so a
// foreign id returns 404 and a circular folder move returns 400 cleanly.
package files

import (
	"context"
	"fmt"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// BulkSelection is the shared {file_ids, folder_ids} request payload.
type BulkSelection struct {
	FileIDs   []string `json:"file_ids"`
	FolderIDs []string `json:"folder_ids"`
}

// BulkMoveInput adds the destination folder for POST /files/bulk/move.
type BulkMoveInput struct {
	FileIDs        []string `json:"file_ids"`
	FolderIDs      []string `json:"folder_ids"`
	TargetFolderID *string  `json:"target_folder_id"`
}

// BulkStarInput adds the desired star state for POST /files/bulk/star.
type BulkStarInput struct {
	FileIDs   []string `json:"file_ids"`
	FolderIDs []string `json:"folder_ids"`
	Starred   bool     `json:"starred"`
}

// bulkIDs flattens + validates the combined id list and loads each owned,
// non-trashed item (any unknown/foreign id -> 404).
func (s *Service) bulkIDs(ctx context.Context, user *authctx.User, fileIDs, folderIDs []string) ([]*File, error) {
	ids := make([]string, 0, len(fileIDs)+len(folderIDs))
	ids = append(ids, fileIDs...)
	ids = append(ids, folderIDs...)
	if len(ids) == 0 || len(ids) > 500 {
		return nil, apierr.BadRequest("bad_request", "file_ids + folder_ids must contain 1-500 items")
	}
	items := make([]*File, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		f, err := s.mustGet(ctx, user.ID, id)
		if err != nil {
			return nil, err
		}
		if f.TrashedAt != nil {
			return nil, apierr.BadRequest("bad_request", "item is already in the trash")
		}
		items = append(items, f)
	}
	if len(items) == 0 {
		return nil, apierr.BadRequest("bad_request", "no items selected")
	}
	return items, nil
}

// BulkTrash moves each selected item (and its subtree) to Trash.
func (s *Service) BulkTrash(ctx context.Context, user *authctx.User, in BulkSelection) (*BulkResult, error) {
	items, err := s.bulkIDs(ctx, user, in.FileIDs, in.FolderIDs)
	if err != nil {
		return nil, err
	}
	affected := 0
	for _, f := range items {
		if n, err := s.Trash(ctx, user, f.ID); err == nil {
			affected += int(n)
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.bulk_trash", fmt.Sprintf("%d items", len(items)), "")
	return &BulkResult{Affected: affected}, nil
}

// BulkStar sets is_starred on each selected item.
func (s *Service) BulkStar(ctx context.Context, user *authctx.User, in BulkStarInput) (*BulkResult, error) {
	items, err := s.bulkIDs(ctx, user, in.FileIDs, in.FolderIDs)
	if err != nil {
		return nil, err
	}
	star := in.Starred
	affected := 0
	for _, f := range items {
		if err := s.repo.UpdateFields(ctx, user.ID, f.ID, nil, &star, nowUTC()); err == nil {
			affected++
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.bulk_star", fmt.Sprintf("%d items", len(items)), "")
	return &BulkResult{Affected: affected}, nil
}

// BulkMove moves each selected item into target_folder_id. A folder moved
// into itself or one of its descendants is rejected with 400 BEFORE any
// mutation (previously the legacy bulk path silently skipped it).
func (s *Service) BulkMove(ctx context.Context, user *authctx.User, in BulkMoveInput) (*BulkResult, error) {
	items, err := s.bulkIDs(ctx, user, in.FileIDs, in.FolderIDs)
	if err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, user.ID, in.TargetFolderID); err != nil {
		return nil, err
	}
	for _, f := range items {
		if !f.IsFolder {
			continue
		}
		if err := s.assertNoCircular(ctx, user.ID, f.ID, in.TargetFolderID); err != nil {
			return nil, apierr.BadRequest("bad_request", "cannot move a folder into itself or one of its own subfolders")
		}
	}
	affected := 0
	for _, f := range items {
		if err := s.moveOne(ctx, user, f.ID, in.TargetFolderID); err == nil {
			affected++
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.bulk_move", fmt.Sprintf("%d items", len(items)), "")
	return &BulkResult{Affected: affected}, nil
}
