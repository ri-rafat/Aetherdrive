// Input validation shared by setup, register, login, and the admin-created
// user flow. Validation errors are 400 bad_request with a precise message.
package auth

import (
	"net/mail"
	"regexp"
	"strings"

	"aetherdrive/internal/pkg/apierr"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 128
	maxNameLen     = 64
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]+$`)

// NormalizeIdent lowercases and trims a username-or-email login identity.
func NormalizeIdent(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeUsername lowercases, trims, and validates username characters.
// Length + reserved-name rules live in policy.go (configurable per instance).
func NormalizeUsername(s string) (string, error) {
	u := strings.ToLower(strings.TrimSpace(s))
	if !usernamePattern.MatchString(u) {
		return "", apierr.BadRequest("bad_request",
			"username may only contain lowercase letters, digits, dot, underscore, and hyphen")
	}
	return u, nil
}

// NormalizeEmail lowercases, trims, and validates an email address.
func NormalizeEmail(s string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(s))
	if len(e) == 0 || len(e) > 254 {
		return "", apierr.BadRequest("bad_request", "email address is required")
	}
	if _, err := mail.ParseAddress(e); err != nil {
		return "", apierr.BadRequest("bad_request", "invalid email address")
	}
	return e, nil
}

// ValidatePassword enforces length bounds (no complexity theater).
func ValidatePassword(p string) error {
	if len(p) < minPasswordLen || len(p) > maxPasswordLen {
		return apierr.BadRequest("bad_request", "password must be 8-128 characters")
	}
	return nil
}

// NormalizeDisplayName trims and bounds the display name (may be empty).
func NormalizeDisplayName(s string) (string, error) {
	d := strings.TrimSpace(s)
	if len(d) > maxNameLen {
		return "", apierr.BadRequest("bad_request", "display name must be at most 64 characters")
	}
	return d, nil
}

// ValidateRole checks the admin|user role enum.
func ValidateRole(role string) error {
	if role != "admin" && role != "user" {
		return apierr.BadRequest("bad_request", "role must be 'admin' or 'user'")
	}
	return nil
}

// ValidateQuotaBytes checks quota bounds: -1 (unlimited) or a positive count.
func ValidateQuotaBytes(q int64) error {
	if q < -1 {
		return apierr.BadRequest("bad_request", "quota_bytes must be -1 (unlimited) or a positive integer")
	}
	return nil
}
