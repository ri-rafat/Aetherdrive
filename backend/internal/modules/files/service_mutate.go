// Files service, part 3: mutations — rename / star / move (with circular-
// move protection).
package files

import (
	"context"
	"encoding/json"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// MoveTarget decodes the parent_id JSON field so that an explicit null
// ("move to root") is distinguishable from an absent field.
// Wire form: {"set": true, "id": "<id>|null} or {"set": false}.
type MoveTarget struct {
	Set bool
	ID  *string
}

// UnmarshalJSON records presence and decodes the id (null → root).
func (m *MoveTarget) UnmarshalJSON(data []byte) error {
	m.Set = true // default: a present field means "apply the move"
	var raw struct {
		Set *bool   `json:"set"`
		ID  *string `json:"id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Set != nil {
		m.Set = *raw.Set
	}
	m.ID = raw.ID
	return nil
}

// PatchInput is the PATCH /files/{id} body.
type PatchInput struct {
	Name      *string     `json:"name"`
	IsStarred *bool       `json:"is_starred"`
	ParentID  *MoveTarget `json:"parent_id"`
}

// Patch applies rename, star toggle, and/or move to one file.
func (s *Service) Patch(ctx context.Context, user *authctx.User, id string, in PatchInput) (*File, error) {
	f, err := s.mustGet(ctx, user.ID, id)
	if err != nil {
		return nil, err
	}
	if f.TrashedAt != nil {
		return nil, apierr.Conflict("already_trashed", "item is in the trash — restore it first")
	}

	now := nowUTC()
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if err := s.validateFileName(name); err != nil {
			return nil, err
		}
		if name != f.Name {
			dup, derr := s.repo.FindSibling(ctx, user.ID, f.ParentID, name)
			if derr != nil {
				return nil, apierr.Internal(derr)
			}
			if dup != nil && dup.ID != f.ID {
				return nil, apierr.Conflict("already_exists", "an item with this name already exists here")
			}
			f.Name = name
		}
	}

	if in.ParentID != nil && in.ParentID.Set {
		target := in.ParentID.ID
		if target != nil && *target == f.ID {
			return nil, apierr.BadRequest("bad_request", "cannot move a folder into itself")
		}
		if err := s.validateParent(ctx, user.ID, target); err != nil {
			return nil, err
		}
		if f.IsFolder {
			if err := s.assertNoCircular(ctx, user.ID, f.ID, target); err != nil {
				return nil, err
			}
		}
		if target != nil {
			dup, derr := s.repo.FindSibling(ctx, user.ID, target, f.Name)
			if derr != nil {
				return nil, apierr.Internal(derr)
			}
			if dup != nil && dup.ID != f.ID {
				return nil, apierr.Conflict("already_exists", "an item with this name already exists in the target folder")
			}
		}
		if err := s.repo.SetParent(ctx, user.ID, f.ID, target, now); err != nil {
			return nil, mapConstraint(err)
		}
		f.ParentID = target
	}

	if in.Name != nil || in.IsStarred != nil {
		if err := s.repo.UpdateFields(ctx, user.ID, f.ID, in.Name, in.IsStarred, now); err != nil {
			return nil, mapConstraint(err)
		}
	}
	if in.IsStarred != nil {
		f.IsStarred = *in.IsStarred
	}
	f.UpdatedAt = now

	action := "files.update"
	switch {
	case in.ParentID != nil && in.ParentID.Set:
		action = "files.move"
	case in.Name != nil:
		action = "files.rename"
	case in.IsStarred != nil:
		action = "files.star"
	}
	s.settings.LogActivity(ctx, user.ID, action, f.Name, "")
	return f, nil
}

// assertNoCircular walks up from the target parent; if the moved folder is
// an ancestor of the target, the move would orphan the subtree → 422.
func (s *Service) assertNoCircular(ctx context.Context, userID, folderID string, target *string) error {
	if target == nil {
		return nil
	}
	cur := target
	for i := 0; cur != nil && i < 128; i++ {
		if *cur == folderID {
			return apierr.New(422, "circular_move", "cannot move a folder into itself or one of its own subfolders")
		}
		p, err := s.repo.Get(ctx, userID, *cur)
		if err != nil {
			return apierr.Internal(err)
		}
		if p == nil {
			break
		}
		cur = p.ParentID
	}
	return nil
}
