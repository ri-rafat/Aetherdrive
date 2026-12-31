// Tags service: per-user labels with accent colors, and file attachment.
// Names are case-insensitively unique per user; colors are #RRGGBB.
package tags

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/entity"
	"aetherdrive/internal/pkg/idgen"
)

// DefaultColor is the signature teal (04_UI_DESIGN_SYSTEM.md).
const DefaultColor = "#14B8A6"

// Service is the tags module's business-logic core.
type Service struct {
	repo *Repo
}

// NewService builds the tags service over the dual pools.
func NewService(read, write *sql.DB) *Service {
	return &Service{repo: NewRepo(read, write)}
}

// Repo exposes the repository (wired as files.TagLister in cmd/server).
func (s *Service) Repo() *Repo { return s.repo }

// CreateTagInput is the POST /tags body.
type CreateTagInput struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// CreateTag validates and inserts a tag; duplicates surface as 409.
func (s *Service) CreateTag(ctx context.Context, user *authctx.User, in CreateTagInput) (*Tag, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 64 {
		return nil, apierr.BadRequest("bad_request", "tag name must be 1-64 characters")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return nil, apierr.BadRequest("bad_request", "tag name contains control characters")
		}
	}
	color := strings.TrimSpace(in.Color)
	if color == "" {
		color = DefaultColor
	}
	if !isHexColor(color) {
		return nil, apierr.BadRequest("bad_request", "color must be a #RRGGBB hex color")
	}
	id, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	t := &Tag{
		ID: id, UserID: user.ID, Name: name, Color: strings.ToLower(color),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.repo.Insert(ctx, t); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
			return nil, apierr.Conflict("tag_exists", "a tag with this name already exists")
		}
		return nil, apierr.Internal(err)
	}
	return t, nil
}

// List returns the user's tags.
func (s *Service) List(ctx context.Context, user *authctx.User) ([]Tag, error) {
	tags, err := s.repo.ListByUser(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	return tags, nil
}

// Delete removes a tag and detaches it everywhere (FK cascade).
func (s *Service) Delete(ctx context.Context, user *authctx.User, id string) error {
	t, err := s.repo.GetByID(ctx, user.ID, id)
	if err != nil {
		return apierr.Internal(err)
	}
	if t == nil {
		return apierr.NotFound("not_found", "tag not found")
	}
	if err := s.repo.Delete(ctx, user.ID, id); err != nil {
		return apierr.Internal(err)
	}
	return nil
}

// Attach links a tag to an owned file.
func (s *Service) Attach(ctx context.Context, user *authctx.User, fileID, tagID string) error {
	tag, err := s.repo.GetByID(ctx, user.ID, tagID)
	if err != nil {
		return apierr.Internal(err)
	}
	if tag == nil {
		return apierr.NotFound("not_found", "tag not found")
	}
	ok, err := s.repo.Attach(ctx, user.ID, fileID, tagID)
	if err != nil {
		return apierr.Internal(err)
	}
	if !ok {
		// Attach only fails when the file is missing/not owned (tag was
		// just verified) → the file does not exist for this user.
		return apierr.NotFound("not_found", "file not found")
	}
	return nil
}

// Detach unlinks a tag from an owned file.
func (s *Service) Detach(ctx context.Context, user *authctx.User, fileID, tagID string) error {
	if err := s.repo.Detach(ctx, user.ID, fileID, tagID); err != nil {
		return apierr.Internal(err)
	}
	return nil
}

// TagsByFile implements files.TagLister (grouped by file id).
func (s *Service) TagsByFile(ctx context.Context, userID string) (map[string][]entity.TagRef, error) {
	return s.repo.TagsByFile(ctx, userID)
}

// isHexColor validates #RRGGBB.
func isHexColor(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		r := c[i]
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// compile-time guard: the service satisfies the files module's lister.
var _ interface {
	TagsByFile(ctx context.Context, userID string) (map[string][]entity.TagRef, error)
} = (*Service)(nil)
