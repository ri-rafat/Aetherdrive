// Phase 11C: RFC 6238 TOTP 2FA service — setup, enable (8 one-time backup
// codes), disable, and the login challenge verification flow.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
	"aetherdrive/internal/pkg/totp"
)

const (
	backupCodeCount = 8
	backupAlphabet  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O/1/I ambiguity
)

// Setup2FAResult is returned by POST /auth/2fa/setup (not yet enabled).
type Setup2FAResult struct {
	Secret     string `json:"secret"`
	OtpauthURI string `json:"otpauth_uri"`
}

// Enable2FAInput is the POST /auth/2fa/enable body.
type Enable2FAInput struct {
	Secret          string `json:"secret"`
	Code            string `json:"code"`
	CurrentPassword string `json:"current_password"`
}

// Enable2FAResult carries the one-time backup codes (shown ONCE).
type Enable2FAResult struct {
	Enabled     bool     `json:"enabled"`
	BackupCodes []string `json:"backup_codes"`
}

// Disable2FAInput is the POST /auth/2fa/disable body.
type Disable2FAInput struct {
	CurrentPassword string `json:"current_password"`
	Code            string `json:"code"`
}

// Login2FAInput is the POST /auth/login/2fa body.
type Login2FAInput struct {
	ChallengeToken string `json:"challenge_token"`
	Code           string `json:"code"`
}

// Setup2FA generates a fresh Base32 secret and otpauth:// URI without
// persisting anything yet.
func (s *Service) Setup2FA(ctx context.Context, user *authctx.User) (*Setup2FAResult, error) {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil {
		return nil, apierr.Unauthorized("unauthorized", "account no longer exists")
	}
	secret, err := totp.GenerateSecret()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	issuer, _ := s.settings.Setting(ctx, store.KeySiteName)
	if strings.TrimSpace(issuer) == "" {
		issuer = "AetherDrive"
	}
	return &Setup2FAResult{Secret: secret, OtpauthURI: totp.URI(issuer, fresh.Email, secret)}, nil
}

// Enable2FA verifies the password + code, seals the secret with the master
// KEK, stores Argon2id backup-code hashes, and turns TOTP on.
func (s *Service) Enable2FA(ctx context.Context, user *authctx.User, in Enable2FAInput, ip string) (*Enable2FAResult, error) {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil || !VerifyPassword(fresh.PasswordHash, in.CurrentPassword) {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "current password is incorrect")
	}
	secret := strings.ToUpper(strings.TrimSpace(in.Secret))
	if secret == "" {
		return nil, apierr.BadRequest("bad_request", "secret is required")
	}
	if !totp.Verify(secret, in.Code, time.Now()) {
		return nil, apierr.BadRequest("invalid_code", "invalid authenticator code")
	}
	if s.keys == nil {
		return nil, apierr.Internal(nil)
	}
	enc, err := s.keys.SealString(secret)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	codes := generateBackupCodes()
	hashes := make([]string, 0, len(codes))
	for _, c := range codes {
		h, herr := HashPassword(normalizeBackupCode(c))
		if herr != nil {
			return nil, apierr.Internal(herr)
		}
		hashes = append(hashes, h)
	}
	raw, err := json.Marshal(hashes)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.SetTOTPState(ctx, fresh.ID, enc, string(raw), true, now); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, fresh.ID, "auth.2fa_enable", "", ip)
	return &Enable2FAResult{Enabled: true, BackupCodes: codes}, nil
}

// Disable2FA verifies the password plus a current TOTP or unused backup
// code, then clears every TOTP column.
func (s *Service) Disable2FA(ctx context.Context, user *authctx.User, in Disable2FAInput, ip string) error {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return apierr.Internal(err)
	}
	if fresh == nil || !VerifyPassword(fresh.PasswordHash, in.CurrentPassword) {
		return apierr.Unauthorized("INVALID_CREDENTIALS", "current password is incorrect")
	}
	if !fresh.TOTPEnabled {
		return nil
	}
	valid := s.totpMatches(fresh, in.Code)
	if !valid {
		_, ok, cerr := s.consumeBackupCode(ctx, fresh, in.Code)
		if cerr != nil {
			return apierr.Internal(cerr)
		}
		valid = ok
	}
	if !valid {
		return apierr.Unauthorized("INVALID_CODE", "invalid authentication code")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.SetTOTPState(ctx, fresh.ID, "", "", false, now); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, fresh.ID, "auth.2fa_disable", "", ip)
	return nil
}

// Login2FA verifies the second factor against a live challenge and issues
// the normal session. Backup codes are single-use.
func (s *Service) Login2FA(ctx context.Context, in Login2FAInput, meta RequestMeta) (*LoginResult, error) {
	token := strings.TrimSpace(in.ChallengeToken)
	userID, ok := s.challenges.Peek(token)
	if token == "" || !ok {
		return nil, apierr.Unauthorized("INVALID_CHALLENGE", "invalid or expired verification challenge")
	}
	fresh, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil || !fresh.TOTPEnabled {
		s.challenges.Consume(token)
		return nil, apierr.Unauthorized("INVALID_CHALLENGE", "invalid or expired verification challenge")
	}
	valid := s.totpMatches(fresh, in.Code)
	if !valid {
		_, used, cerr := s.consumeBackupCode(ctx, fresh, in.Code)
		if cerr != nil {
			return nil, apierr.Internal(cerr)
		}
		valid = used
	}
	if !valid {
		s.challenges.FailAttempt(token)
		return nil, apierr.Unauthorized("INVALID_CODE", "invalid authentication code")
	}
	if !fresh.IsActive {
		s.challenges.Consume(token)
		return nil, apierr.Forbidden("ACCOUNT_DISABLED", "account has been disabled by an administrator")
	}
	if !fresh.IsApproved {
		s.challenges.Consume(token)
		return nil, apierr.Forbidden("ACCOUNT_PENDING", "account is awaiting administrator approval")
	}
	s.challenges.Consume(token)
	_ = s.repo.DeleteExpiredSessions(ctx, time.Now().UTC().Format(time.RFC3339))
	result, err := s.issueSession(ctx, fresh, meta)
	if err != nil {
		return nil, err
	}
	s.settings.LogActivity(ctx, fresh.ID, "auth.login_2fa", "", meta.IP)
	return result, nil
}

// totpMatches decrypts the stored secret and checks a 6-digit code.
func (s *Service) totpMatches(u *dbUser, code string) bool {
	if s.keys == nil || u.TOTPSecretEnc == "" {
		return false
	}
	secret, err := s.keys.OpenString(u.TOTPSecretEnc)
	if err != nil {
		return false
	}
	return totp.Verify(secret, code, time.Now())
}

// consumeBackupCode checks a normalized backup code against the stored
// Argon2id hashes and removes it on match. Returns the updated JSON.
func (s *Service) consumeBackupCode(ctx context.Context, u *dbUser, code string) (string, bool, error) {
	norm := normalizeBackupCode(code)
	if len(norm) != 8 || u.TOTPBackupHashes == "" {
		return "", false, nil
	}
	var hashes []string
	if err := json.Unmarshal([]byte(u.TOTPBackupHashes), &hashes); err != nil {
		return "", false, nil
	}
	for i, h := range hashes {
		if !VerifyPassword(h, norm) {
			continue
		}
		rest := append(append([]string{}, hashes[:i]...), hashes[i+1:]...)
		raw, _ := json.Marshal(rest)
		now := time.Now().UTC().Format(time.RFC3339)
		if err := s.repo.SetTOTPState(ctx, u.ID, u.TOTPSecretEnc, string(raw), true, now); err != nil {
			return "", false, err
		}
		u.TOTPBackupHashes = string(raw)
		return string(raw), true, nil
	}
	return "", false, nil
}

func generateBackupCodes() []string {
	buf := make([]byte, backupCodeCount*8)
	_, _ = rand.Read(buf)
	codes := make([]string, 0, backupCodeCount)
	pos := 0
	for i := 0; i < backupCodeCount; i++ {
		var b strings.Builder
		for j := 0; j < 8; j++ {
			if j == 4 {
				b.WriteByte('-')
			}
			b.WriteByte(backupAlphabet[int(buf[pos])&31])
			pos++
		}
		codes = append(codes, b.String())
	}
	return codes
}

func normalizeBackupCode(code string) string {
	r := strings.NewReplacer("-", "", " ", "")
	return strings.ToUpper(r.Replace(strings.TrimSpace(code)))
}
