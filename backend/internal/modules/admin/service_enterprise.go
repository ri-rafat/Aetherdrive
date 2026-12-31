// Phase 4B enterprise settings: data residency, Windows filename
// enforcement, SMTP, and extended registration options. Invalid regex is
// rejected 400; smtp_password is stored but never read back by GetSettings.
package admin

import (
	"context"
	"net/mail"
	"regexp"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

var countryCodeRe = regexp.MustCompile(`^[A-Z]{2}$`)

// applyEnterprise validates and persists every Phase 4B field present in
// the input, returning the keys actually changed.
func (s *Service) applyEnterprise(ctx context.Context, in UpdateSettingsInput) ([]string, error) {
	changed := []string{}
	set := func(key, val string) error {
		if err := s.settings.SetSetting(ctx, key, val); err != nil {
			return apierr.Internal(err)
		}
		changed = append(changed, key)
		return nil
	}
	boolField := func(v *bool, key string) error {
		if v == nil {
			return nil
		}
		return set(key, b2s(*v))
	}
	strField := func(v *string, key, name string, max int) error {
		if v == nil {
			return nil
		}
		t := strings.TrimSpace(*v)
		if len(t) > max {
			return apierr.BadRequest("bad_request", name+" is too long (max "+strconv.Itoa(max)+" characters)")
		}
		return set(key, t)
	}

	// Data residency (2-letter uppercase ISO code).
	if in.ServerCountryCode != nil {
		cc := strings.ToUpper(strings.TrimSpace(*in.ServerCountryCode))
		if len(cc) != 2 || !countryCodeRe.MatchString(cc) {
			return nil, apierr.BadRequest("bad_request", "server_country_code must be a 2-letter ISO country code like BD")
		}
		if err := set(store.KeyServerCountryCode, cc); err != nil {
			return nil, err
		}
	}
	if err := strField(in.ServerCountryName, store.KeyServerCountryName, "server_country_name", 64); err != nil {
		return nil, err
	}
	if err := strField(in.ServerCity, store.KeyServerCity, "server_city", 64); err != nil {
		return nil, err
	}
	if err := boolField(in.EnforceWindowsNames, store.KeyEnforceWindowsNames); err != nil {
		return nil, err
	}

	// SMTP block.
	if err := boolField(in.SMTPEnabled, store.KeySMTPEnabled); err != nil {
		return nil, err
	}
	if err := strField(in.SMTPHost, store.KeySMTPHost, "smtp_host", 253); err != nil {
		return nil, err
	}
	if in.SMTPPort != nil {
		if *in.SMTPPort < 1 || *in.SMTPPort > 65535 {
			return nil, apierr.BadRequest("bad_request", "smtp_port must be between 1 and 65535")
		}
		if err := set(store.KeySMTPPort, strconv.FormatInt(*in.SMTPPort, 10)); err != nil {
			return nil, err
		}
	}
	if in.SMTPEncryption != nil {
		enc := strings.ToLower(strings.TrimSpace(*in.SMTPEncryption))
		if enc != "starttls" && enc != "tls" && enc != "none" {
			return nil, apierr.BadRequest("bad_request", "smtp_encryption must be starttls, tls, or none")
		}
		if err := set(store.KeySMTPEncryption, enc); err != nil {
			return nil, err
		}
	}
	if in.SMTPFromAddress != nil {
		fa := strings.TrimSpace(*in.SMTPFromAddress)
		if fa != "" {
			if _, err := mail.ParseAddress(fa); err != nil {
				return nil, apierr.BadRequest("bad_request", "smtp_from_address must be a valid email address")
			}
			fa = strings.ToLower(fa)
		}
		if err := set(store.KeySMTPFromAddress, fa); err != nil {
			return nil, err
		}
	}
	if err := strField(in.SMTPFromName, store.KeySMTPFromName, "smtp_from_name", 64); err != nil {
		return nil, err
	}
	if err := boolField(in.SMTPAuthRequired, store.KeySMTPAuthRequired); err != nil {
		return nil, err
	}
	if err := strField(in.SMTPUsername, store.KeySMTPUsername, "smtp_username", 128); err != nil {
		return nil, err
	}
	if in.SMTPPassword != nil {
		// Empty string clears; anything else stores as-is (masked in GET).
		if err := set(store.KeySMTPPassword, *in.SMTPPassword); err != nil {
			return nil, err
		}
	}

	// Extended registration settings.
	if in.EmailDomainsMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*in.EmailDomainsMode))
		if mode != "allow" && mode != "block" {
			return nil, apierr.BadRequest("bad_request", "email_domains_mode must be allow or block")
		}
		if err := set(store.KeyEmailDomainsMode, mode); err != nil {
			return nil, err
		}
	}
	if err := boolField(in.ShowAllowedDomainsHint, store.KeyShowAllowedDomainsHint); err != nil {
		return nil, err
	}
	if in.UsernameRegex != nil {
		re := strings.TrimSpace(*in.UsernameRegex)
		if re != "" {
			if _, err := regexp.Compile(re); err != nil {
				return nil, apierr.BadRequest("bad_request", "username_regex is not a valid regular expression")
			}
		}
		if err := set(store.KeyUsernameRegex, re); err != nil {
			return nil, err
		}
	}
	if err := boolField(in.RegisterShowFullName, store.KeyRegisterShowFullName); err != nil {
		return nil, err
	}
	if err := boolField(in.RegisterShowPhone, store.KeyRegisterShowPhone); err != nil {
		return nil, err
	}
	if err := strField(in.RegistrationInstructions, store.KeyRegistrationInstructions, "registration_instructions", 1000); err != nil {
		return nil, err
	}
	if in.DefaultUserGroup != nil {
		name := strings.TrimSpace(*in.DefaultUserGroup)
		g, err := s.repo.GetGroupByName(ctx, name)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if g == nil {
			return nil, apierr.BadRequest("bad_request", "default_user_group must be an existing group name")
		}
		if err := set(store.KeyDefaultUserGroup, g.Name); err != nil {
			return nil, err
		}
	}
	// Phase 4C: encryption_at_rest toggle (new uploads only; encrypted files
	// always stay readable regardless of this setting).
	if err := boolField(in.EncryptionAtRest, store.KeyEncryptionAtRest); err != nil {
		return nil, err
	}
	return changed, nil
}
