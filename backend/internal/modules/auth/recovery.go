// Dual-mode password recovery (Phase 8C-2): SMTP 6-digit email OTP, personal
// Argon2id recovery code, and admin 1-time reset links. Business logic only;
// SQL lives in recovery_repo.go and HTTP in recovery_handler.go.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/mailer"
	"aetherdrive/internal/pkg/notifier"
)

const (
	resetTTL        = 15 * time.Minute
	otpMaxAttempts  = 5
	recoveryCharset = "ABCDEFGHJKMNPQRSTUVWXYZ23456789" // unambiguous, Crockford-like
	recoveryLen     = 16
)

// ResetInput is the POST /auth/reset-password request body.
type ResetInput struct {
	Identifier   string `json:"identifier"`
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
	Token        string `json:"token"`
	NewPassword  string `json:"new_password"`
}

// smtpEnabled reports whether SMTP email delivery is configured and usable.
func (s *Service) smtpEnabled(ctx context.Context) bool {
	return mailer.Load(ctx, s.settings).Enabled
}

// ForgotPassword issues a 6-digit email OTP when SMTP is enabled. It ALWAYS
// returns the same generic payload (zero account enumeration).
func (s *Service) ForgotPassword(ctx context.Context, ident, ip string) map[string]interface{} {
	cfg := mailer.Load(ctx, s.settings)
	if !cfg.Enabled {
		return map[string]interface{}{
			"ok": true, "mode": "disabled",
			"message": "Email reset is not enabled. Use your recovery code or ask an administrator.",
		}
	}
	generic := map[string]interface{}{
		"ok": true, "mode": "email",
		"message": "If an account matches, a 6-digit reset code has been sent to your email.",
	}
	ident = NormalizeIdent(ident)
	if ident == "" {
		return generic
	}
	user, err := s.repo.GetUserByIdent(ctx, ident)
	if err != nil {
		log.Printf("auth: forgot-password lookup failed: %v", err)
		return generic
	}
	if user == nil || !user.IsActive || !user.IsApproved || user.Email == "" {
		return generic
	}
	otp, err := generateOTP()
	if err != nil {
		log.Printf("auth: otp generation failed: %v", err)
		return generic
	}
	id, err := idgen.NewULID()
	if err != nil {
		log.Printf("auth: reset id failed: %v", err)
		return generic
	}
	now := time.Now().UTC()
	// Invalidate previous unused OTPs, then store the new one (15m TTL).
	_ = s.repo.InvalidateUserResets(ctx, user.ID, "email_otp", now.Format(time.RFC3339))
	if err := s.repo.InsertReset(ctx, id, user.ID, "email_otp", hashSecret(otp),
		now.Add(resetTTL).Format(time.RFC3339), now.Format(time.RFC3339)); err != nil {
		log.Printf("auth: reset insert failed: %v", err)
		return generic
	}
	siteName, _ := s.settings.Setting(ctx, "site_name")
	if siteName == "" {
		siteName = "AetherDrive"
	}
	subject := siteName + " password reset code"
	body := fmt.Sprintf("Your %s password reset code is: %s\n\n"+
		"This code expires in 15 minutes and can be used once.\n"+
		"If you did not request this, you can ignore this email.\n", siteName, otp)
	if err := mailer.Send(cfg, user.Email, subject, body); err != nil {
		log.Printf("auth: reset email send failed: %v", err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.password_reset_requested", "email_otp", ip)
	return generic
}

// ResetPassword completes a reset through any of the three methods:
// email OTP, personal recovery code, or an admin 1-time link token.
func (s *Service) ResetPassword(ctx context.Context, in ResetInput, ip string) (map[string]interface{}, error) {
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if err := ValidatePasswordPolicy(policy, in.NewPassword); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)
	var userID, method string
	recoveryUsed := false

	switch {
	case strings.TrimSpace(in.Token) != "":
		rec, err := s.repo.FindLiveResetByHash(ctx, "admin_link", hashSecret(strings.TrimSpace(in.Token)), nowStr)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if rec == nil || rec.Attempts >= otpMaxAttempts {
			return nil, apierr.BadRequest("invalid_token", "this reset link is invalid or has expired")
		}
		userID, method = rec.UserID, "admin_link"
		_ = s.repo.MarkResetUsed(ctx, rec.ID, nowStr)
	case strings.TrimSpace(in.RecoveryCode) != "":
		user, err := s.repo.GetUserByIdent(ctx, NormalizeIdent(in.Identifier))
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if user == nil || !user.IsActive || !user.IsApproved {
			return nil, apierr.BadRequest("invalid_recovery_code", "invalid username or recovery code")
		}
		stored, err := s.repo.GetRecoveryCodeHash(ctx, user.ID)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if stored == "" || !VerifyPassword(stored, NormalizeRecoveryCode(in.RecoveryCode)) {
			return nil, apierr.BadRequest("invalid_recovery_code", "invalid username or recovery code")
		}
		userID, method, recoveryUsed = user.ID, "recovery_code", true
		// One-time use: clear the consumed code immediately.
		if err := s.repo.SetRecoveryCodeHash(ctx, user.ID, "", nowStr); err != nil {
			return nil, apierr.Internal(err)
		}
	default:
		user, err := s.repo.GetUserByIdent(ctx, NormalizeIdent(in.Identifier))
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if user == nil || !user.IsActive || !user.IsApproved {
			return nil, apierr.BadRequest("invalid_code", "invalid or expired reset code")
		}
		rec, err := s.repo.LatestLiveOTP(ctx, user.ID, nowStr)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if rec == nil || rec.Attempts >= otpMaxAttempts {
			return nil, apierr.BadRequest("invalid_code", "invalid or expired reset code")
		}
		code := strings.TrimSpace(in.Code)
		if subtle.ConstantTimeCompare([]byte(hashSecret(code)), []byte(rec.CodeHash)) != 1 {
			_ = s.repo.BumpResetAttempt(ctx, rec.ID)
			return nil, apierr.BadRequest("invalid_code", "invalid or expired reset code")
		}
		userID, method = user.ID, "email_otp"
		_ = s.repo.MarkResetUsed(ctx, rec.ID, nowStr)
	}

	hash, err := HashPassword(in.NewPassword)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := s.repo.UpdatePassword(ctx, userID, hash, nowStr); err != nil {
		return nil, apierr.Internal(err)
	}
	_ = s.repo.InvalidateAllUserResets(ctx, userID, nowStr)
	if err := s.repo.DeleteAllUserSessions(ctx, userID); err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh, gerr := s.repo.GetUserByID(ctx, userID); gerr == nil && fresh != nil {
		s.lockout.RecordSuccess(fresh.Username)
		s.lockout.RecordSuccess(fresh.Email)
	}
	s.settings.LogActivity(ctx, userID, "auth.password_reset", method, ip)
	return map[string]interface{}{"reset": true, "method": method, "recovery_code_used": recoveryUsed}, nil
}

// GenerateRecoveryCode issues a fresh personal 16-char recovery code (returned
// once) after verifying the current password. Only its Argon2id hash is kept.
func (s *Service) GenerateRecoveryCode(ctx context.Context, user *authctx.User, currentPassword, ip string) (map[string]interface{}, error) {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil || !VerifyPassword(fresh.PasswordHash, currentPassword) {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "current password is incorrect")
	}
	code, err := generateRecoveryCode()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	hash, err := HashPassword(NormalizeRecoveryCode(code))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := s.repo.SetRecoveryCodeHash(ctx, user.ID, hash, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.recovery_code_generate", "", ip)
	return map[string]interface{}{"recovery_code": code}, nil
}

// RequestAdminReset notifies every active admin that a user asked for a
// password reset link. Always returns the same generic payload.
func (s *Service) RequestAdminReset(ctx context.Context, ident, note, ip string) map[string]interface{} {
	generic := map[string]interface{}{
		"ok": true, "message": "If an account matches, your administrator has been notified.",
	}
	ident = NormalizeIdent(ident)
	if ident == "" {
		return generic
	}
	user, err := s.repo.GetUserByIdent(ctx, ident)
	if err != nil || user == nil || !user.IsActive || !user.IsApproved {
		return generic
	}
	if s.notify != nil {
		display := user.DisplayName
		if display == "" {
			display = user.Username
		}
		s.notify.NotifyDeduplicated(ctx, notifier.Entry{
			Audience: "admin", Category: "security", Severity: "warning",
			Title: "Password reset requested",
			Body:  fmt.Sprintf("%s (@%s) requested a password reset link", display, user.Username),
			ActionURL: "admin:accounts", DedupKey: "pwreset:" + user.ID,
		})
	}
	s.settings.LogActivity(ctx, user.ID, "auth.password_reset_admin_request", truncate(note, 120), ip)
	return generic
}

// --- secret helpers ---------------------------------------------------------

func hashSecret(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// generateOTP returns a cryptographically random 6-digit code (000000-999999).
func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// generateRecoveryCode returns XXXX-XXXX-XXXX-XXXX (16 unambiguous chars).
func generateRecoveryCode() (string, error) {
	raw := make([]byte, recoveryLen)
	base := big.NewInt(int64(len(recoveryCharset)))
	for i := range raw {
		n, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", err
		}
		raw[i] = recoveryCharset[n.Int64()]
	}
	var b strings.Builder
	for i, ch := range raw {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(ch)
	}
	return b.String(), nil
}

// NormalizeRecoveryCode strips hyphens/spaces and uppercases the code.
func NormalizeRecoveryCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
