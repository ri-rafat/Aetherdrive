// Phase 4A policy settings: validated persistence for username/email,
// password complexity, login security, and upload guardrail settings.
// Ranges mirror the spec; invalid values are 400 with a precise message.
package admin

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

var (
	domainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	extRe    = regexp.MustCompile(`^\.[a-z0-9]+$`)
)

func intRange(name string, v int64, lo, hi int64) (string, error) {
	if v < lo || v > hi {
		return "", apierr.BadRequest("bad_request",
			fmt.Sprintf("%s must be between %d and %d", name, lo, hi))
	}
	return strconv.FormatInt(v, 10), nil
}

func normalizeDomains(raw string) (string, error) {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		d := strings.ToLower(strings.TrimSpace(part))
		d = strings.TrimPrefix(d, "@")
		if d == "" {
			continue
		}
		if !domainRe.MatchString(d) {
			return "", apierr.BadRequest("bad_request",
				"allowed_email_domains entries must be domains like company.com")
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return strings.Join(out, ","), nil
}

func normalizeExtensions(raw string) (string, error) {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		e := strings.ToLower(strings.TrimSpace(part))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		if !extRe.MatchString(e) {
			return "", apierr.BadRequest("bad_request",
				"blocked_extensions entries must look like .exe, .bat, .sh")
		}
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	return strings.Join(out, ","), nil
}

// applyPolicies validates and persists every Phase 4A policy field present
// in the input, returning the keys actually changed.
func (s *Service) applyPolicies(ctx context.Context, in UpdateSettingsInput) ([]string, error) {
	changed := []string{}
	set := func(key, val string) error {
		if err := s.settings.SetSetting(ctx, key, val); err != nil {
			return apierr.Internal(err)
		}
		changed = append(changed, key)
		return nil
	}
	intField := func(v *int64, key, name string, lo, hi int64) error {
		if v == nil {
			return nil
		}
		val, err := intRange(name, *v, lo, hi)
		if err != nil {
			return err
		}
		return set(key, val)
	}
	boolField := func(v *bool, key string) error {
		if v == nil {
			return nil
		}
		return set(key, b2s(*v))
	}

	// Username length cross-check against the effective stored pair.
	if in.UsernameMinLen != nil || in.UsernameMaxLen != nil {
		minV, err := s.settings.Setting(ctx, store.KeyUsernameMinLen)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		maxV, err := s.settings.Setting(ctx, store.KeyUsernameMaxLen)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		lo, hi := atoiDef(minV, 3), atoiDef(maxV, 32)
		if in.UsernameMinLen != nil {
			lo = int(*in.UsernameMinLen)
		}
		if in.UsernameMaxLen != nil {
			hi = int(*in.UsernameMaxLen)
		}
		if lo > hi {
			return nil, apierr.BadRequest("bad_request",
				"username_min_len must be less than or equal to username_max_len")
		}
	}

	if err := boolField(in.AllowUserTheming, store.KeyAllowUserTheming); err != nil {
		return nil, err
	}
	if err := intField(in.UsernameMinLen, store.KeyUsernameMinLen, "username_min_len", 2, 32); err != nil {
		return nil, err
	}
	if err := intField(in.UsernameMaxLen, store.KeyUsernameMaxLen, "username_max_len", 8, 64); err != nil {
		return nil, err
	}
	if in.AllowedEmailDomains != nil {
		v, err := normalizeDomains(*in.AllowedEmailDomains)
		if err != nil {
			return nil, err
		}
		if err := set(store.KeyAllowedEmailDomains, v); err != nil {
			return nil, err
		}
	}
	if err := intField(in.PasswordMinLen, store.KeyPasswordMinLen, "password_min_len", 6, 64); err != nil {
		return nil, err
	}
	for _, bf := range []struct {
		v   *bool
		key string
	}{
		{in.PasswordRequireUpper, store.KeyPasswordRequireUpper},
		{in.PasswordRequireLower, store.KeyPasswordRequireLower},
		{in.PasswordRequireNumber, store.KeyPasswordRequireNum},
		{in.PasswordRequireSpecial, store.KeyPasswordRequireSpec},
	} {
		if err := boolField(bf.v, bf.key); err != nil {
			return nil, err
		}
	}
	if err := intField(in.LoginMaxAttempts, store.KeyLoginMaxAttempts, "login_max_attempts", 0, 20); err != nil {
		return nil, err
	}
	if err := intField(in.LoginLockoutMinutes, store.KeyLoginLockoutMinutes, "login_lockout_minutes", 1, 120); err != nil {
		return nil, err
	}
	if err := intField(in.SessionTTLDays, store.KeySessionTTLDays, "session_ttl_days", 1, 90); err != nil {
		return nil, err
	}
	if err := intField(in.MaxFileSizeMB, store.KeyMaxFileSizeMB, "max_file_size_mb", 0, 102400); err != nil {
		return nil, err
	}
	if in.BlockedExtensions != nil {
		v, err := normalizeExtensions(*in.BlockedExtensions)
		if err != nil {
			return nil, err
		}
		if err := set(store.KeyBlockedExtensions, v); err != nil {
			return nil, err
		}
	}
	return changed, nil
}

func atoiDef(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}
