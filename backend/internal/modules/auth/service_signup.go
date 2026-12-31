// Auth service, signup flows: first-run admin creation (atomic, one-shot)
// and public registration under the approval gate. Split from service.go
// to keep every file well under the 300-line budget (00_AI_RULES.md §1).
package auth

import (
	"context"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/storage"
	"aetherdrive/internal/pkg/store"
)

// SetupInput is the first-run admin creation request body.
type SetupInput struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// RegisterInput is the public signup request body.
type RegisterInput struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Phone       string `json:"phone"`
	Password    string `json:"password"`
}

// RegisterResult reports signup outcome; PendingApproval means no session.
type RegisterResult struct {
	PendingApproval bool          `json:"pending_approval"`
	User            *authctx.User `json:"user"`
	Token           string        `json:"token,omitempty"`
	ExpiresAt       string        `json:"expires_at,omitempty"`
}

// Setup creates the first admin atomically (single guarded INSERT) and logs
// them in. Fails with 409 setup_completed once any user exists.
func (s *Service) Setup(ctx context.Context, in SetupInput, meta RequestMeta) (*LoginResult, error) {
	count, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if count > 0 {
		return nil, apierr.Conflict("setup_completed", "first-run setup has already been completed")
	}
	username, err := NormalizeUsername(in.Username)
	if err != nil {
		return nil, err
	}
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		return nil, err
	}
	// First-run setup enforces the same length/complexity rules but skips
	// the reserved-name blocklist (the bootstrap admin may use "root"/"admin").
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if err := ValidateUsernamePolicy(policy, username, true); err != nil {
		return nil, err
	}
	if err := ValidateEmailDomain(policy, email); err != nil {
		return nil, err
	}
	if err := ValidatePasswordPolicy(policy, in.Password); err != nil {
		return nil, err
	}
	display, err := NormalizeDisplayName(in.DisplayName)
	if err != nil {
		return nil, err
	}
	if display == "" {
		display = username
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	userID, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	// Create the storage dir before the DB row: a failure here leaves no
	// half-created user; an orphan dir from a lost race is harmless.
	if err := storage.EnsureUserDir(s.dataDir, userID); err != nil {
		return nil, apierr.Internal(err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	created, err := s.repo.InsertFirstAdmin(ctx, NewUserParams{
		ID: userID, Username: username, Email: email, DisplayName: display,
		PasswordHash: hash, Role: "admin", QuotaBytes: -1, // first admin: unlimited
		IsActive: true, IsApproved: true, Now: now,
	})
	if err != nil {
		if col, ok := IsConflict(err); ok {
			return nil, apierr.Conflict(col+"_taken", col+" already in use")
		}
		return nil, apierr.Internal(err)
	}
	if !created {
		return nil, apierr.Conflict("setup_completed", "first-run setup has already been completed")
	}

	_ = s.repo.AssignGroupByName(ctx, userID, "Users")
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, userID, "auth.setup", "", meta.IP)
	return s.issueSession(ctx, user, meta)
}

// Register signs a user up under the current registration policy. When
// require_admin_approval is on, the account is created unapproved and no
// session is issued (PendingApproval=true).
func (s *Service) Register(ctx context.Context, in RegisterInput, meta RequestMeta) (*RegisterResult, error) {
	allowed, err := s.settings.BoolSetting(ctx, store.KeyAllowRegistration)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if !allowed {
		return nil, apierr.Forbidden("registration_disabled", "public registration is disabled")
	}
	needApproval, err := s.settings.BoolSetting(ctx, store.KeyRequireAdminApproval)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	quota, err := s.DefaultQuotaBytes(ctx)
	if err != nil {
		return nil, err
	}

	username, err := NormalizeUsername(in.Username)
	if err != nil {
		return nil, err
	}
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		return nil, err
	}
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if err := ValidateCredentials(policy, username, email, in.Password); err != nil {
		return nil, err
	}
	display, err := NormalizeDisplayName(in.DisplayName)
	if err != nil {
		return nil, err
	}
	if display == "" {
		display = username
	}

	userTaken, emailTaken, err := s.repo.ExistsIdent(ctx, username, email)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if userTaken {
		return nil, apierr.Conflict("username_taken", "username is already taken")
	}
	if emailTaken {
		return nil, apierr.Conflict("email_taken", "email is already registered")
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	userID, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := storage.EnsureUserDir(s.dataDir, userID); err != nil {
		return nil, apierr.Internal(err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	err = s.repo.InsertUser(ctx, NewUserParams{
		ID: userID, Username: username, Email: email, DisplayName: display,
		PasswordHash: hash, Role: "user", QuotaBytes: quota,
		IsActive: true, IsApproved: !needApproval, Now: now,
	})
	if err != nil {
		if col, ok := IsConflict(err); ok && col != "" {
			return nil, apierr.Conflict(col+"_taken", col+" already in use")
		}
		return nil, apierr.Internal(err)
	}

	// phone + default group assignment
	if in.Phone != "" {
		ph := in.Phone
		_ = s.repo.UpdateProfileFields(ctx, userID, ProfileUpdate{Phone: &ph, Now: now})
	}
	if gname, e := s.settings.Setting(ctx, store.KeyDefaultUserGroup); e == nil && gname != "" {
		_ = s.repo.AssignGroupByName(ctx, userID, gname)
	} else {
		_ = s.repo.AssignGroupByName(ctx, userID, "Users")
	}
	s.settings.LogActivity(ctx, userID, "auth.register", "", meta.IP)
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if needApproval {
		// Phase 6A: tell every active admin a new account awaits approval.
		if s.notify != nil {
			s.notify.NotifyAdmins(ctx, notifier.Entry{
				Audience: "admin", Category: "approval", Severity: "info",
				Title:     "New account awaiting approval",
				Body:      display + " (@" + username + ") requested access",
				ActionURL: "/admin/accounts?status=pending",
			})
		}
		clone := user.User
		s.enrich(ctx, &clone)
		return &RegisterResult{PendingApproval: true, User: &clone}, nil
	}

	result, err := s.issueSession(ctx, user, meta)
	if err != nil {
		return nil, err
	}
	return &RegisterResult{
		PendingApproval: false,
		User:            result.User,
		Token:           result.Token,
		ExpiresAt:       result.ExpiresAt,
	}, nil
}
