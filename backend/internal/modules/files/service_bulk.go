// Files service, part 5: bulk operations (trash / restore / delete_permanent
// / move / star / unstar) over an id list. Each item is independently
// validated; failures on one item never abort the others (Nextcloud
// semantics).
package files

import (
	"context"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// BulkInput is the POST /files/bulk body.
type BulkInput struct {
	Action   string   `json:"action"`
	IDs      []string `json:"ids"`
	ParentID *string  `json:"parent_id"`
}

// BulkResult is the POST /files/bulk response body.
type BulkResult struct {
	Affected int `json:"affected"`
}

// Bulk runs trash / restore / delete_permanent / move / star / unstar over
// an id list. Each item is independently validated; failures on one item
// never abort the others (Nextcloud semantics).
func (s *Service) Bulk(ctx context.Context, user *authctx.User, in BulkInput) (*BulkResult, error) {
	if len(in.IDs) == 0 || len(in.IDs) > 500 {
		return nil, apierr.BadRequest("bad_request", "ids must contain 1-500 items")
	}
	affected := 0
	switch in.Action {
	case "trash":
		for _, id := range in.IDs {
			if n, err := s.Trash(ctx, user, id); err == nil {
				affected += int(n)
			}
		}
	case "restore":
		for _, id := range in.IDs {
			if _, err := s.Restore(ctx, user, id); err == nil {
				affected++
			}
		}
	case "delete_permanent":
		for _, id := range in.IDs {
			if _, err := s.PermanentDelete(ctx, user, id); err == nil {
				affected++
			}
		}
	case "move":
		if err := s.validateParent(ctx, user.ID, in.ParentID); err != nil {
			return nil, err
		}
		for _, id := range in.IDs {
			if err := s.moveOne(ctx, user, id, in.ParentID); err == nil {
				affected++
			}
		}
	case "star", "unstar":
		star := in.Action == "star"
		for _, id := range in.IDs {
			if err := s.repo.UpdateFields(ctx, user.ID, id, nil, &star, nowUTC()); err == nil {
				affected++
			}
		}
	default:
		return nil, apierr.BadRequest("bad_request", "unknown bulk action")
	}
	return &BulkResult{Affected: affected}, nil
}

// moveOne is the per-item move used by bulk (skips circular/collisions).
func (s *Service) moveOne(ctx context.Context, user *authctx.User, id string, target *string) error {
	f, err := s.repo.Get(ctx, user.ID, id)
	if err != nil {
		return err
	}
	if f == nil || f.TrashedAt != nil {
		return ErrNotFound
	}
	if target != nil {
		if f.IsFolder {
			if err := s.assertNoCircular(ctx, user.ID, f.ID, target); err != nil {
				return err
			}
		}
		dup, derr := s.repo.FindSibling(ctx, user.ID, target, f.Name)
		if derr != nil {
			return derr
		}
		if dup != nil && dup.ID != f.ID {
			return apierr.Conflict("already_exists", "name conflict in target folder")
		}
	}
	return s.repo.SetParent(ctx, user.ID, f.ID, target, nowUTC())
}
