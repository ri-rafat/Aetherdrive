// Auth service, part 2: session lifecycle for the signed-in user, profile
// and quota summary, password change, and the shared user-creation entry
// point used by the admin module.
package auth

import (
	"context"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/storage"
	"aetherdrive/internal/pkg/store"
)

// MePayload is the GET /auth/me response body.
type MePayload struct {
	User            *authctx.User `json:"user"`
	Quota           QuotaSummary  `json:"quota"`
	HasRecoveryCode bool          `json:"has_recovery_code"` // Phase 8C-2
	TOTPEnabled     bool          `json:"totp_enabled"`      // Phase 11C
}

// QuotaSummary is the hard-quota metadata shown in the sidebar ring.
type QuotaSummary struct {
	UsedBytes  int64    `json:"used_bytes"`
	QuotaBytes int64    `json:"quota_bytes"`
	Percent    *float64 `json:"percent"` // nil = unlimited
}

// SessionView is one row of GET /auth/sessions.
type SessionView struct {
	ID        string `json:"id"`
	UserAgent string `json:"user_agent"`
	IPAddress string `json:"ip_address"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
	Current   bool   `json:"current"`
}

// ChangePasswordInput is the PATCH /auth/password request body.
type ChangePasswordInput struct {
	CurrentPassword     string `json:"current_password"`
	NewPassword         string `json:"new_password"`
	RevokeOtherSessions bool   `json:"revoke_other_sessions"`
}

// Logout deletes the caller's current session.
func (s *Service) Logout(ctx context.Context, user *authctx.User, ip string) error {
	if _, err := s.repo.DeleteSession(ctx, user.SessionID, user.ID); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.logout", user.SessionID, ip)
	return nil
}

// Me returns the fresh profile plus quota summary.
func (s *Service) Me(ctx context.Context, user *authctx.User) (*MePayload, error) {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil {
		return nil, apierr.Unauthorized("unauthorized", "account no longer exists")
	}
	clone := fresh.User
	s.enrich(ctx, &clone)
	recoveryHash, _ := s.repo.GetRecoveryCodeHash(ctx, user.ID)
	return &MePayload{
		User: &clone,
		Quota: QuotaSummary{
			UsedBytes:  clone.UsedBytes,
			QuotaBytes: clone.QuotaBytes,
			Percent:    clone.QuotaPercent(),
		},
		HasRecoveryCode: recoveryHash != "",
		TOTPEnabled:     fresh.TOTPEnabled,
	}, nil
}

// ChangePassword verifies the current password, stores the new one, and
// optionally revokes every other session.
func (s *Service) ChangePassword(ctx context.Context, user *authctx.User, in ChangePasswordInput, ip string) error {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return apierr.Internal(err)
	}
	if fresh == nil || !VerifyPassword(fresh.PasswordHash, in.CurrentPassword) {
		return apierr.Unauthorized("INVALID_CREDENTIALS", "current password is incorrect")
	}
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return err
	}
	if err := ValidatePasswordPolicy(policy, in.NewPassword); err != nil {
		return err
	}
	hash, err := HashPassword(in.NewPassword)
	if err != nil {
		return apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.UpdatePassword(ctx, user.ID, hash, now); err != nil {
		return apierr.Internal(err)
	}
	if in.RevokeOtherSessions {
		if _, err := s.repo.DeleteSessionsExcept(ctx, user.ID, user.SessionID); err != nil {
			return apierr.Internal(err)
		}
	}
	s.settings.LogActivity(ctx, user.ID, "auth.password_change", "", ip)
	return nil
}

// ListSessions returns the user's active sessions, newest first.
func (s *Service) ListSessions(ctx context.Context, user *authctx.User) ([]SessionView, error) {
	rows, err := s.repo.ListUserSessions(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	views := make([]SessionView, 0, len(rows))
	for _, r := range rows {
		views = append(views, SessionView{
			ID: r.ID, UserAgent: r.UserAgent, IPAddress: r.IPAddress,
			CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt, Current: r.ID == user.SessionID,
		})
	}
	return views, nil
}

// RevokeSession deletes one of the caller's sessions by id.
func (s *Service) RevokeSession(ctx context.Context, user *authctx.User, sessionID string) error {
	n, err := s.repo.DeleteSession(ctx, sessionID, user.ID)
	if err != nil {
		return apierr.Internal(err)
	}
	if n == 0 {
		return apierr.NotFound("not_found", "session not found")
	}
	s.settings.LogActivity(ctx, user.ID, "auth.session_revoke", sessionID, "")
	return nil
}

// ValidateSession implements middleware.SessionValidator: resolves a raw
// token to a user, rejecting expired sessions and instantly revoking
// disabled or unapproved accounts.
func (s *Service) ValidateSession(ctx context.Context, rawToken string) (*authctx.User, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, apierr.Unauthorized("unauthorized", "empty session token")
	}
	row, err := s.repo.GetSessionForValidation(ctx, HashToken(rawToken))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if row == nil || row.User == nil {
		return nil, apierr.Unauthorized("unauthorized", "invalid session")
	}
	expiresAt, parseErr := time.Parse(time.RFC3339, row.ExpiresAt)
	if parseErr != nil || !expiresAt.After(time.Now()) {
		return nil, apierr.Unauthorized("unauthorized", "session expired")
	}
	if !row.User.IsActive {
		return nil, apierr.Unauthorized("unauthorized", "account disabled")
	}
	if !row.User.IsApproved {
		return nil, apierr.Unauthorized("unauthorized", "account not approved")
	}
	clone := row.User.User
	clone.SessionID = row.ID
	return &clone, nil
}

// CreateUserInput is the fully-resolved user creation request (used by
// setup, register, and the admin module).
type CreateUserInput struct {
	Username, Email, DisplayName, Password, Role string
	QuotaBytes                                   int64
	IsActive, IsApproved                         bool
}

// CreateUser validates, hashes, inserts, and provisions storage for a new
// user. Exported so the admin module reuses the exact same creation path.
func (s *Service) CreateUser(ctx context.Context, in CreateUserInput) (*authctx.User, error) {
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
	if err := ValidateRole(in.Role); err != nil {
		return nil, err
	}
	if err := ValidateQuotaBytes(in.QuotaBytes); err != nil {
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
		PasswordHash: hash, Role: in.Role, QuotaBytes: in.QuotaBytes,
		IsActive: in.IsActive, IsApproved: in.IsApproved, Now: now,
	})
	if err != nil {
		if col, ok := IsConflict(err); ok && col != "" {
			return nil, apierr.Conflict(col+"_taken", col+" already in use")
		}
		return nil, apierr.Internal(err)
	}

	// Assign default group (settings-driven).
	if gname, e := s.settings.Setting(ctx, store.KeyDefaultUserGroup); e == nil && gname != "" {
		_ = s.repo.AssignGroupByName(ctx, userID, gname)
	} else {
		_ = s.repo.AssignGroupByName(ctx, userID, "Users")
	}
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	clone := user.User
	s.enrich(ctx, &clone)
	return &clone, nil
}
