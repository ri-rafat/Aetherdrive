// Admin service, groups: CRUD + membership for the Accounts hub.
package admin

import (
	"context"
	"regexp"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
)

var groupNameRe = regexp.MustCompile(`^[A-Za-z0-9 ._&'-]{2,64}$`)

// ListGroups returns all groups with member counts.
func (s *Service) ListGroups(ctx context.Context) ([]Group, error) {
	gs, err := s.repo.ListGroups(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	return gs, nil
}

// CreateGroupInput is the POST /admin/groups body.
type CreateGroupInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CreateGroup validates and inserts a new group.
func (s *Service) CreateGroup(ctx context.Context, actor *authctx.User, in CreateGroupInput) (*Group, error) {
	name := strings.TrimSpace(in.Name)
	if !groupNameRe.MatchString(name) {
		return nil, apierr.BadRequest("bad_request",
			"group name must be 2-64 characters (letters, digits, space, dot, underscore, hyphen, ampersand, apostrophe)")
	}
	if len(in.Description) > 200 {
		return nil, apierr.BadRequest("bad_request", "description must be 200 characters or fewer")
	}
	existing, err := s.repo.GetGroupByName(ctx, name)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if existing != nil {
		return nil, apierr.Conflict("group_exists", "a group with this name already exists")
	}
	id, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.InsertGroup(ctx, id, name, strings.TrimSpace(in.Description), now); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.group_create", name, "")
	return &Group{ID: id, Name: name, Description: strings.TrimSpace(in.Description), CreatedAt: now, MemberCount: 0}, nil
}

// DeleteGroup removes a custom group; the seeded "Users" group is protected.
func (s *Service) DeleteGroup(ctx context.Context, actor *authctx.User, id string) error {
	g, err := s.repo.GetGroup(ctx, id)
	if err != nil {
		return apierr.Internal(err)
	}
	if g == nil {
		return apierr.NotFound("not_found", "group not found")
	}
	if strings.EqualFold(g.Name, "Users") {
		return apierr.Conflict("default_group", "the default 'Users' group cannot be deleted")
	}
	if err := s.repo.DeleteGroup(ctx, id); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.group_delete", g.Name, "")
	return nil
}

// DisconnectUser instantly revokes ALL sessions of one user.
func (s *Service) DisconnectUser(ctx context.Context, actor *authctx.User, userID string) (int, error) {
	target, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	if target == nil {
		return 0, apierr.NotFound("not_found", "user not found")
	}
	n, err := s.repo.DeleteUserSessions(ctx, userID)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.user_disconnect", userID, "")
	return int(n), nil
}
