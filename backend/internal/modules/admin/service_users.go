// Admin service, user administration: listing, creation (delegated to the
// auth service), field updates with last-admin protection, password
// resets, and deletion with storage cleanup.
package admin

import (
	"context"
	"log"
	"time"

	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/storage"
)

// UserListPayload is one page of the admin user table.
type UserListPayload struct {
	Users  []authctx.User `json:"users"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// ListUsers returns a filtered, searched page of users.
func (s *Service) ListUsers(ctx context.Context, f ListFilter) (*UserListPayload, error) {
	users, total, err := s.repo.ListUsers(ctx, f)
	if err != nil {
		log.Printf("admin: ListUsers failed (status=%q group=%q q=%q): %v", f.Status, f.GroupID, f.Query, err)
		return nil, apierr.Internal(err)
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return &UserListPayload{Users: users, Total: total, Limit: limit, Offset: f.Offset}, nil
}

// CreateUserInput is the admin "create user" request body.
type CreateUserInput struct {
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	DisplayName string   `json:"display_name"`
	Password    string   `json:"password"`
	Role        *string  `json:"role"`
	QuotaBytes  *int64   `json:"quota_bytes"`
	GroupIDs    []string `json:"group_ids"`
}

// CreateUser creates a user directly (auto-approved + active) via the auth
// service's shared creation path, then audits the event.
func (s *Service) CreateUser(ctx context.Context, actor *authctx.User, in CreateUserInput) (*authctx.User, error) {
	role := "user"
	if in.Role != nil {
		if err := auth.ValidateRole(*in.Role); err != nil {
			return nil, err
		}
		role = *in.Role
	}
	quota := int64(-1)
	if in.QuotaBytes != nil {
		quota = *in.QuotaBytes
		if err := auth.ValidateQuotaBytes(quota); err != nil {
			return nil, err
		}
	} else {
		var err error
		quota, err = s.authSvc.DefaultQuotaBytes(ctx)
		if err != nil {
			return nil, err
		}
	}

	user, err := s.authSvc.CreateUser(ctx, auth.CreateUserInput{
		Username: in.Username, Email: in.Email, DisplayName: in.DisplayName,
		Password: in.Password, Role: role, QuotaBytes: quota,
		IsActive: true, IsApproved: true,
	})
	if err != nil {
		return nil, err
	}
	if len(in.GroupIDs) == 0 {
		// Default: the instance default group (Users).
		def, derr := s.repo.GetGroupByName(ctx, "Users")
		if derr == nil && def != nil {
			in.GroupIDs = []string{def.ID}
		}
	}
	if len(in.GroupIDs) > 0 {
		if err := s.repo.SetUserGroups(ctx, user.ID, in.GroupIDs); err != nil {
			return nil, apierr.Internal(err)
		}
		user.Groups = s.groupNamesOf(ctx, in.GroupIDs)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.user_create", user.ID, "")
	return user, nil
}

// groupNamesOf maps group ids to names (best-effort for response bodies).
func (s *Service) groupNamesOf(ctx context.Context, ids []string) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		g, err := s.repo.GetGroup(ctx, id)
		if err == nil && g != nil {
			names = append(names, g.Name)
		}
	}
	return names
}

// UpdateUserInput is the PATCH /admin/users/{id} request body.
type UpdateUserInput struct {
	DisplayName *string  `json:"display_name"`
	Role        *string  `json:"role"`
	QuotaBytes  *int64   `json:"quota_bytes"`
	IsActive    *bool    `json:"is_active"`
	IsApproved  *bool    `json:"is_approved"`
	GroupIDs    []string `json:"group_ids"`
}

// UpdateUser applies field changes with last-admin protection. Disabling a
// user immediately deletes all of their sessions (instant revocation).
func (s *Service) UpdateUser(ctx context.Context, actor *authctx.User, userID string, in UpdateUserInput) (*authctx.User, error) {
	target, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if target == nil {
		return nil, apierr.NotFound("not_found", "user not found")
	}

	if in.Role != nil {
		if err := auth.ValidateRole(*in.Role); err != nil {
			return nil, err
		}
	}
	if in.QuotaBytes != nil {
		if err := auth.ValidateQuotaBytes(*in.QuotaBytes); err != nil {
			return nil, err
		}
	}
	if in.DisplayName != nil {
		if _, err := auth.NormalizeDisplayName(*in.DisplayName); err != nil {
			return nil, err
		}
	}

	// Last-admin protection: block changes that would strip the only
	// active+approved admin of admin privileges.
	if target.Role == "admin" && target.IsActive && target.IsApproved {
		stripsAdmin := (in.Role != nil && *in.Role != "admin") ||
			(in.IsActive != nil && !*in.IsActive) ||
			(in.IsApproved != nil && !*in.IsApproved)
		if stripsAdmin {
			admins, err := s.repo.CountActiveAdmins(ctx)
			if err != nil {
				return nil, apierr.Internal(err)
			}
			if admins <= 1 {
				return nil, apierr.Conflict("last_admin",
					"cannot demote, disable, or unapprove the last active admin")
			}
		}
	}

	err = s.repo.UpdateUser(ctx, userID, UserUpdate{
		DisplayName: in.DisplayName, Role: in.Role, QuotaBytes: in.QuotaBytes,
		IsActive: in.IsActive, IsApproved: in.IsApproved,
		Now: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if in.IsActive != nil && !*in.IsActive {
		// Belt-and-braces with the middleware's per-request check.
		if _, err := s.repo.DeleteUserSessions(ctx, userID); err != nil {
			return nil, apierr.Internal(err)
		}
	}
	if in.GroupIDs != nil {
		if err := s.repo.SetUserGroups(ctx, userID, in.GroupIDs); err != nil {
			return nil, apierr.Internal(err)
		}
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.user_update", userID, "")

	// Phase 6A: welcome notification when a pending account gets approved.
	if in.IsApproved != nil && *in.IsApproved && !target.IsApproved && s.notify != nil {
		s.notify.NotifyUser(ctx, notifier.Entry{
			UserID: userID, Audience: "user", Category: "system", Severity: "info",
			Title:     "Your account is approved",
			Body:      "An administrator approved your AetherDrive account. Welcome aboard — you can sign in now.",
			ActionURL: "/files?view=all",
		})
	}

	updated, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if updated != nil {
		ids, gerr := s.repo.GroupIDsOfUser(ctx, userID)
		if gerr == nil {
			updated.Groups = s.groupNamesOf(ctx, ids)
		}
	}
	return updated, nil
}

// ResetPassword sets a new password for a user and invalidates all of that
// user's existing sessions.
func (s *Service) ResetPassword(ctx context.Context, actor *authctx.User, userID, password string) error {
	target, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return apierr.Internal(err)
	}
	if target == nil {
		return apierr.NotFound("not_found", "user not found")
	}
	policy, err := s.authSvc.CurrentPolicy(ctx)
	if err != nil {
		return err
	}
	if err := auth.ValidatePasswordPolicy(policy, password); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdatePassword(ctx, userID, hash, now); err != nil {
		return apierr.Internal(err)
	}
	if _, err := s.repo.DeleteUserSessions(ctx, userID); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.password_reset", userID, "")
	return nil
}

// DeleteUser removes a user: DB row (sessions cascade) plus the user's
// storage directory. Self-deletion and last-admin deletion are refused.
func (s *Service) DeleteUser(ctx context.Context, actor *authctx.User, userID string) error {
	if actor.ID == userID {
		return apierr.Forbidden("cannot_delete_self", "you cannot delete your own account")
	}
	target, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return apierr.Internal(err)
	}
	if target == nil {
		return apierr.NotFound("not_found", "user not found")
	}
	if target.Role == "admin" && target.IsActive && target.IsApproved {
		admins, err := s.repo.CountActiveAdmins(ctx)
		if err != nil {
			return apierr.Internal(err)
		}
		if admins <= 1 {
			return apierr.Conflict("last_admin", "cannot delete the last active admin")
		}
	}

	if s.filesSvc != nil {
		s.filesSvc.RemoveThumbsForUser(ctx, userID)
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return apierr.Internal(err)
	}
	// DB row is gone; a storage-dir failure leaves a harmless orphan that
	// is logged for cleanup rather than failing the whole operation.
	if err := storage.RemoveUserDir(s.dataDir, userID); err != nil {
		log.Printf("admin: orphaned storage dir for user %s: %v", userID, err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.user_delete", userID, "")
	return nil
}
