// Auth service — business logic core: status probe, login, and session
// issuance. Signup flows (setup/register) live in service_signup.go and
// the signed-in account flows in service_account.go. Sessions are opaque
// 32-byte tokens; only their SHA-256 hashes are stored. Argon2id hashing
// is capped at 2 concurrent calls by the semaphore in password.go.
package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/store"
)

// SessionTTL is how long an issued session stays valid (30 days).
const SessionTTL = 30 * 24 * time.Hour

// RequestMeta carries per-request audit data extracted by the handler.
type RequestMeta struct {
	UserAgent string
	IP        string
}

// Service is the auth module's business-logic core.
type Service struct {
	repo     *Repo
	settings *store.Store
	dataDir  string
	lockout  *lockoutTracker
	shares     ShareCounter        // Phase 5A live share counters (injected)
	notify     notifier.Notifier   // Phase 6A dual-role notification center (injected)
	presence   *Presence           // Phase 6A live online users tracker (injected)
	keys        *cryptostream.KeyManager // Phase 11C: seals TOTP secrets at rest
	challenges  *challengeStore          // Phase 11C: 5-minute 2FA login challenges
	revokeCreds func(userID string)      // Phase 11C: WebDAV credential cache purge
}

// NewService builds the auth service over the dual pools.
func NewService(read, write *sql.DB, settings *store.Store, dataDir string) *Service {
	return &Service{repo: NewRepo(read, write), settings: settings, dataDir: dataDir,
		lockout: newLockoutTracker(), challenges: newChallengeStore()}
}

// SetKeyManager injects the master KEK manager (Phase 11C TOTP sealing).
func (s *Service) SetKeyManager(k *cryptostream.KeyManager) { s.keys = k }

// SetCredentialRevoker registers the WebDAV cache invalidator (Phase 11C).
func (s *Service) SetCredentialRevoker(fn func(userID string)) { s.revokeCreds = fn }

// SetNotifier injects the Phase 6A notification service (optional).
func (s *Service) SetNotifier(n notifier.Notifier) { s.notify = n }

// SetPresence injects the Phase 6A live presence tracker (optional).
func (s *Service) SetPresence(p *Presence) { s.presence = p }

// CurrentPolicy resolves the live instance policy (used by admin module).
func (s *Service) CurrentPolicy(ctx context.Context) (Policy, error) {
	p, err := LoadPolicy(ctx, s.settings)
	if err != nil {
		return p, apierr.Internal(err)
	}
	return p, nil
}

// Login authenticates by username or email and issues a session. Account
// state errors use the distinct codes ACCOUNT_PENDING / ACCOUNT_DISABLED.
func (s *Service) Login(ctx context.Context, in LoginInput, meta RequestMeta) (*LoginResult, error) {
	ident := NormalizeIdent(in.Identity)
	if ident == "" || in.Password == "" {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "invalid username or password")
	}
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if secs := s.lockout.CheckLocked(ident, policy.LoginMaxAttempts, policy.LoginLockoutMinutes); secs > 0 {
		s.notifyLockout(ctx, ident)
		return nil, apierr.Locked(lockedMessage(secs), secs)
	}
	user, err := s.repo.GetUserByIdent(ctx, ident)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if user == nil || !VerifyPassword(user.PasswordHash, in.Password) {
		if secs := s.lockout.RecordFailure(ident, policy.LoginMaxAttempts, policy.LoginLockoutMinutes); secs > 0 {
			s.settings.LogActivity(ctx, "", "auth.account_lockout", ident, meta.IP)
			s.notifyLockout(ctx, ident)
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

	// Phase 11C: when TOTP 2FA is enabled, do NOT issue a session yet —
	// return a single-use 5-minute challenge for POST /auth/login/2fa.
	if user.TOTPEnabled {
		challenge, cerr := s.challenges.Create(user.ID)
		if cerr != nil {
			return nil, apierr.Internal(cerr)
		}
		return &LoginResult{Requires2FA: true, ChallengeToken: challenge}, nil
	}
	// Hygiene: drop expired sessions so the table stays small (best-effort).
	_ = s.repo.DeleteExpiredSessions(ctx, time.Now().UTC().Format(time.RFC3339))
	return s.issueSession(ctx, user, meta)
}

// issueSession creates the session row, stamps last_login_at, logs the
// event, and returns the raw token for the caller to hand to the client.
func (s *Service) issueSession(ctx context.Context, user *dbUser, meta RequestMeta) (*LoginResult, error) {
	rawToken, err := idgen.NewBase64URLToken(32)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	sessionID, err := idgen.NewHexToken(16)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	now := time.Now().UTC()
	ttl := SessionTTL
	if pol, err := LoadPolicy(ctx, s.settings); err == nil && pol.SessionTTLDays > 0 {
		ttl = time.Duration(pol.SessionTTLDays) * 24 * time.Hour
	}
	expires := now.Add(ttl)

	err = s.repo.InsertSession(ctx, SessionParams{
		ID: sessionID, UserID: user.ID, TokenHash: HashToken(rawToken),
		UserAgent: truncate(meta.UserAgent, 256), IPAddress: meta.IP,
		ExpiresAt: expires.Format(time.RFC3339), CreatedAt: now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := s.repo.TouchLastLogin(ctx, user.ID, now.Format(time.RFC3339)); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.login", sessionID, meta.IP)

	clone := user.User
	s.enrich(ctx, &clone)
	return &LoginResult{
		Token:     rawToken,
		ExpiresAt: expires.Format(time.RFC3339),
		User:      &clone,
	}, nil
}

// HashToken is the SHA-256 (hex) of an opaque session token — the only
// session secret that ever touches the database.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// DefaultQuotaBytes resolves the instance default quota setting, falling
// back to 5 GB if the stored value is corrupt. Exported for the admin module.
func (s *Service) DefaultQuotaBytes(ctx context.Context) (int64, error) {
	v, err := s.settings.Setting(ctx, store.KeyDefaultQuotaBytes)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	n, convErr := strconv.ParseInt(v, 10, 64)
	if convErr != nil || n < -1 {
		n = 5368709120 // fall back to the 5 GB default on corrupt config
	}
	return n, nil
}

// hasLogoFile reports whether one of the supported custom logo files exists.
func (s *Service) hasLogoFile() bool {
	for _, ext := range []string{".png", ".webp", ".jpg", ".svg"} {
		p := filepath.Join(s.dataDir, "branding", "logo"+ext)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
