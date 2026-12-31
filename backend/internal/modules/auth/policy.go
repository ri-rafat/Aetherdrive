// Enterprise credential policy (Phase 4A): username/email/password rules
// loaded from the settings table and enforced on register, password change,
// and admin-created users. Every rejection carries a specific message.
package auth

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

// Policy is the resolved instance credential + login/session policy.
type Policy struct {
	AllowUserTheming         bool
	UsernameMinLen           int
	UsernameMaxLen           int
	AllowedEmailDomains      string
	PasswordMinLen           int
	RequireUpper             bool
	RequireLower             bool
	RequireNumber            bool
	RequireSpecial           bool
	LoginMaxAttempts         int
	LoginLockoutMinutes      int
	SessionTTLDays           int
	EmailDomainsMode         string
	ShowAllowedDomainsHint   bool
	UsernameRegex            string
	RegisterShowFullName     bool
	RegisterShowPhone        bool
	RegistrationInstructions string
}

var usernameCharsRe = regexp.MustCompile(`^[a-z0-9._-]+$`)

// ReservedUsernames cannot be registered (setup/dev "admin" is exempt).
var ReservedUsernames = map[string]bool{
	"root": true, "system": true, "support": true, "api": true,
	"null": true, "undefined": true, "admin": true,
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

// LoadPolicy resolves the current policy from settings (defensive defaults).
func LoadPolicy(ctx context.Context, st *store.Store) (Policy, error) {
	get := func(k string) (string, error) { return st.Setting(ctx, k) }
	boolOf := func(k string) (bool, error) {
		v, err := get(k)
		return v == "true", err
	}
	var p Policy
	var err error
	if p.AllowUserTheming, err = boolOf(store.KeyAllowUserTheming); err != nil {
		return p, err
	}
	if p.RequireUpper, err = boolOf(store.KeyPasswordRequireUpper); err != nil {
		return p, err
	}
	if p.RequireLower, err = boolOf(store.KeyPasswordRequireLower); err != nil {
		return p, err
	}
	if p.RequireNumber, err = boolOf(store.KeyPasswordRequireNum); err != nil {
		return p, err
	}
	if p.RequireSpecial, err = boolOf(store.KeyPasswordRequireSpec); err != nil {
		return p, err
	}
	ints := []struct {
		key string
		dst *int
		def int
	}{
		{store.KeyUsernameMinLen, &p.UsernameMinLen, 3},
		{store.KeyUsernameMaxLen, &p.UsernameMaxLen, 32},
		{store.KeyPasswordMinLen, &p.PasswordMinLen, 8},
		{store.KeyLoginMaxAttempts, &p.LoginMaxAttempts, 5},
		{store.KeyLoginLockoutMinutes, &p.LoginLockoutMinutes, 15},
		{store.KeySessionTTLDays, &p.SessionTTLDays, 7},
	}
	for _, it := range ints {
		v, err := get(it.key)
		if err != nil {
			return p, err
		}
		*it.dst = atoiDefault(v, it.def)
	}
	if p.AllowedEmailDomains, err = get(store.KeyAllowedEmailDomains); err != nil {
		return p, err
	}
	if p.EmailDomainsMode, err = get(store.KeyEmailDomainsMode); err != nil {
		return p, err
	}
	if p.EmailDomainsMode == "" {
		p.EmailDomainsMode = "allow"
	}
	if p.ShowAllowedDomainsHint, err = boolOf(store.KeyShowAllowedDomainsHint); err != nil {
		return p, err
	}
	if p.UsernameRegex, err = get(store.KeyUsernameRegex); err != nil {
		return p, err
	}
	if p.RegisterShowFullName, err = boolOf(store.KeyRegisterShowFullName); err != nil {
		return p, err
	}
	// Default true when key missing: boolOf returns false on "", so check raw.
	if v, e := get(store.KeyRegisterShowFullName); e == nil && v == "" {
		p.RegisterShowFullName = true
	}
	if p.RegisterShowPhone, err = boolOf(store.KeyRegisterShowPhone); err != nil {
		return p, err
	}
	if p.RegistrationInstructions, err = get(store.KeyRegistrationInstructions); err != nil {
		return p, err
	}
	if p.UsernameMinLen < 1 {
		p.UsernameMinLen = 3
	}
	if p.UsernameMaxLen < p.UsernameMinLen {
		p.UsernameMaxLen = 32
	}
	if p.PasswordMinLen < 1 {
		p.PasswordMinLen = 8
	}
	if p.SessionTTLDays < 1 {
		p.SessionTTLDays = 7
	}
	return p, nil
}

// PublicPolicy is the subset exposed in GET /auth/status for live checklists.
type PublicPolicy struct {
	UsernameMinLen           int    `json:"username_min_len"`
	UsernameMaxLen           int    `json:"username_max_len"`
	AllowedEmailDomains      string `json:"allowed_email_domains"`
	PasswordMinLen           int    `json:"password_min_len"`
	RequireUpper             bool   `json:"password_require_upper"`
	RequireLower             bool   `json:"password_require_lower"`
	RequireNumber            bool   `json:"password_require_number"`
	RequireSpecial           bool   `json:"password_require_special"`
	EmailDomainsMode         string `json:"email_domains_mode"`
	ShowAllowedDomainsHint   bool   `json:"show_allowed_domains_hint"`
	RegisterShowFullName     bool   `json:"register_show_full_name"`
	RegisterShowPhone        bool   `json:"register_show_phone"`
	RegistrationInstructions string `json:"registration_instructions"`
}

// Public projects the policy to its public summary form.
func (p Policy) Public() PublicPolicy {
	return PublicPolicy{
		UsernameMinLen: p.UsernameMinLen, UsernameMaxLen: p.UsernameMaxLen,
		AllowedEmailDomains: p.AllowedEmailDomains, PasswordMinLen: p.PasswordMinLen,
		RequireUpper: p.RequireUpper, RequireLower: p.RequireLower,
		RequireNumber: p.RequireNumber, RequireSpecial: p.RequireSpecial,
		EmailDomainsMode: p.EmailDomainsMode, ShowAllowedDomainsHint: p.ShowAllowedDomainsHint,
		RegisterShowFullName: p.RegisterShowFullName, RegisterShowPhone: p.RegisterShowPhone,
		RegistrationInstructions: p.RegistrationInstructions,
	}
}

// ValidateUsernamePolicy enforces length, character set, and reserved names.
// skipReserved is true only for the first-run setup flow.
func ValidateUsernamePolicy(p Policy, username string, skipReserved bool) error {
	u := strings.ToLower(strings.TrimSpace(username))
	if len(u) < p.UsernameMinLen {
		return apierr.BadRequest("bad_request",
			fmt.Sprintf("username must be at least %d characters", p.UsernameMinLen))
	}
	if len(u) > p.UsernameMaxLen {
		return apierr.BadRequest("bad_request",
			fmt.Sprintf("username must be at most %d characters", p.UsernameMaxLen))
	}
	if !usernameCharsRe.MatchString(u) {
		return apierr.BadRequest("bad_request",
			"username may only contain lowercase letters, digits, dot, underscore, and hyphen")
	}
	if !skipReserved && ReservedUsernames[u] {
		return apierr.BadRequest("bad_request", "that username is reserved and cannot be used")
	}
	if p.UsernameRegex != "" {
		re, err := regexp.Compile(p.UsernameRegex)
		if err == nil && !re.MatchString(u) {
			return apierr.BadRequest("bad_request", "username does not match the required pattern")
		}
	}
	return nil
}

// ValidateEmailDomain enforces allow/block domain lists.
func ValidateEmailDomain(p Policy, email string) error {
	list := splitCSV(p.AllowedEmailDomains)
	if len(list) == 0 {
		return nil
	}
	at := strings.LastIndex(email, "@")
	if at < 0 || at == len(email)-1 {
		return apierr.BadRequest("bad_request", "invalid email address")
	}
	domain := strings.ToLower(email[at+1:])
	found := false
	for _, d := range list {
		if domain == d {
			found = true
		}
	}
	if p.EmailDomainsMode == "block" {
		if found {
			return apierr.BadRequest("bad_request", "email domain "+domain+" is blocked")
		}
		return nil
	}
	if found {
		return nil
	}
	return apierr.BadRequest("bad_request",
		"email domain "+domain+" is not allowed — use one of: "+strings.Join(list, ", "))
}

// ValidatePasswordPolicy enforces length plus every enabled complexity rule.
func ValidatePasswordPolicy(p Policy, password string) error {
	if len(password) < p.PasswordMinLen {
		return apierr.BadRequest("bad_request",
			fmt.Sprintf("password must be at least %d characters", p.PasswordMinLen))
	}
	if len(password) > maxPasswordLen {
		return apierr.BadRequest("bad_request", "password must be at most 128 characters")
	}
	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasNumber = true
		case !unicode.IsLetter(r) && !unicode.IsSpace(r):
			hasSpecial = true
		}
	}
	if p.RequireUpper && !hasUpper {
		return apierr.BadRequest("bad_request", "password must contain at least one uppercase letter")
	}
	if p.RequireLower && !hasLower {
		return apierr.BadRequest("bad_request", "password must contain at least one lowercase letter")
	}
	if p.RequireNumber && !hasNumber {
		return apierr.BadRequest("bad_request", "password must contain at least one number")
	}
	if p.RequireSpecial && !hasSpecial {
		return apierr.BadRequest("bad_request", "password must contain at least one special character (e.g. !@#$%)")
	}
	return nil
}

// ValidateCredentials applies username + email-domain + password rules.
func ValidateCredentials(p Policy, username, email, password string) error {
	if err := ValidateUsernamePolicy(p, username, false); err != nil {
		return err
	}
	if err := ValidateEmailDomain(p, email); err != nil {
		return err
	}
	return ValidatePasswordPolicy(p, password)
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
