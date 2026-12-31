// Auth service, WebDAV basic-auth support (Phase 5B): an exported identity
// lookup (no password hash leaves the module) and a credential verifier
// that reuses the existing lockout tracker + the 2-slot Argon2id semaphore.
// The webdav module layers a 30s verified-credential cache on top so sync
// clients firing 50 requests/second never re-run Argon2id.
package auth

import (
	"context"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// FindUserForBasic resolves username-or-email to a user snapshot (nil when
// no such account). Used by the WebDAV cache-key builder.
func (s *Service) FindUserForBasic(ctx context.Context, ident string) (*authctx.User, error) {
	u, err := s.repo.GetUserByIdent(ctx, NormalizeIdent(ident))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if u == nil {
		return nil, nil
	}
	clone := u.User
	return &clone, nil
}

// VerifyWebDAVCredentials is the Phase 11C WebDAV Basic-auth entry point.
// Passwords starting with "ad_app_" are verified against the user's revocable
// app-password Argon2id hashes (works with TOTP 2FA enabled) and stamp
// last_used_at. A normal account password is rejected with a clear hint
// when TOTP 2FA is enabled; non-2FA accounts stay 100% compatible.
func (s *Service) VerifyWebDAVCredentials(ctx context.Context, ident, password string) (*authctx.User, error) {
	if strings.HasPrefix(password, appPasswordLead) {
		return s.verifyAppPassword(ctx, ident, password)
	}
	user, err := s.VerifyCredentials(ctx, ident, password)
	if err != nil {
		return nil, err
	}
	fresh, ferr := s.repo.GetUserByID(ctx, user.ID)
	if ferr != nil {
		return nil, apierr.Internal(ferr)
	}
	if fresh != nil && fresh.TOTPEnabled {
		return nil, apierr.Unauthorized("APP_PASSWORD_REQUIRED",
			"2FA is enabled — create and use an App Password for WebDAV")
	}
	return user, nil
}

func (s *Service) verifyAppPassword(ctx context.Context, ident, password string) (*authctx.User, error) {
	if len(password) < appPasswordPeek {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or app password")
	}
	user, err := s.repo.GetUserByIdent(ctx, NormalizeIdent(ident))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if user == nil {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or app password")
	}
	rows, err := s.repo.FindAppPasswordsByPrefix(ctx, user.ID, password[:appPasswordPeek])
	if err != nil {
		return nil, apierr.Internal(err)
	}
	matchedID := ""
	for _, row := range rows {
		if VerifyPassword(row.TokenHash, password) {
			matchedID = row.ID
			break
		}
	}
	if matchedID == "" {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or app password")
	}
	if !user.IsActive {
		return nil, apierr.Forbidden("ACCOUNT_DISABLED", "account has been disabled by an administrator")
	}
	if !user.IsApproved {
		return nil, apierr.Forbidden("ACCOUNT_PENDING", "account is awaiting administrator approval")
	}
	_ = s.repo.TouchAppPasswordUsed(ctx, matchedID, time.Now().UTC().Format(time.RFC3339))
	clone := user.User
	return &clone, nil
}

// VerifyCredentials authenticates username-or-email + password with the
// same lockout + Argon2id path as the web login. Returns 401
// INVALID_CREDENTIALS, 429 ACCOUNT_LOCKED, or 403 account-state errors.
func (s *Service) VerifyCredentials(ctx context.Context, ident, password string) (*authctx.User, error) {
	ident = NormalizeIdent(ident)
	if ident == "" || password == "" {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or password")
	}
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if secs := s.lockout.CheckLocked(ident, policy.LoginMaxAttempts, policy.LoginLockoutMinutes); secs > 0 {
		return nil, apierr.Locked(lockedMessage(secs), secs)
	}
	user, err := s.repo.GetUserByIdent(ctx, ident)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if user == nil || !VerifyPassword(user.PasswordHash, password) {
		if secs := s.lockout.RecordFailure(ident, policy.LoginMaxAttempts, policy.LoginLockoutMinutes); secs > 0 {
			s.settings.LogActivity(ctx, "", "auth.account_lockout", ident, "webdav")
			return nil, apierr.Locked(lockedMessage(secs), secs)
		}
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or password")
	}
	s.lockout.RecordSuccess(ident)
	if !user.IsActive {
		return nil, apierr.Forbidden("ACCOUNT_DISABLED", "account has been disabled by an administrator")
	}
	if !user.IsApproved {
		return nil, apierr.Forbidden("ACCOUNT_PENDING", "account is awaiting administrator approval")
	}
	clone := user.User
	return &clone, nil
}
