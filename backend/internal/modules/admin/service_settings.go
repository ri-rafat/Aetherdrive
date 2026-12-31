// Admin service, instance settings: read and validated update of
// site_name, allow_registration, require_admin_approval, and
// default_quota_bytes. Values are stored as strings in the settings table.
package admin

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

var hexColorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// GetSettings returns all instance settings. The SMTP password is NEVER
// echoed back in plaintext: it is masked out and replaced with a boolean
// smtp_password_set flag.
func (s *Service) GetSettings(ctx context.Context) (map[string]string, error) {
	all, err := s.settings.AllSettings(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	delete(all, store.KeySMTPPassword)
	pw, _ := s.settings.Setting(ctx, store.KeySMTPPassword)
	all["smtp_password_set"] = b2s(pw != "")
	return all, nil
}

// UpdateSettingsInput is the PATCH /admin/settings request body.
type UpdateSettingsInput struct {
	SiteName             *string `json:"site_name"`
	SiteTagline          *string `json:"site_tagline"`
	AllowRegistration    *bool   `json:"allow_registration"`
	RequireAdminApproval *bool   `json:"require_admin_approval"`
	DefaultQuotaBytes    *int64  `json:"default_quota_bytes"`
	ThemePreset          *string `json:"theme_preset"`
	DefaultAccentHex     *string `json:"default_accent_hex"`
	DefaultNightMode     *string `json:"default_night_mode"`
	// Phase 4A theme lock + enterprise policies (validated in service_policies.go).
	AllowUserTheming       *bool   `json:"allow_user_theming"`
	UsernameMinLen         *int64  `json:"username_min_len"`
	UsernameMaxLen         *int64  `json:"username_max_len"`
	AllowedEmailDomains    *string `json:"allowed_email_domains"`
	PasswordMinLen         *int64  `json:"password_min_len"`
	PasswordRequireUpper   *bool   `json:"password_require_upper"`
	PasswordRequireLower   *bool   `json:"password_require_lower"`
	PasswordRequireNumber  *bool   `json:"password_require_number"`
	PasswordRequireSpecial *bool   `json:"password_require_special"`
	LoginMaxAttempts       *int64  `json:"login_max_attempts"`
	LoginLockoutMinutes    *int64  `json:"login_lockout_minutes"`
	SessionTTLDays         *int64  `json:"session_ttl_days"`
	MaxFileSizeMB          *int64  `json:"max_file_size_mb"`
	BlockedExtensions      *string `json:"blocked_extensions"`
	// Phase 4B enterprise settings (validated in service_enterprise.go).
	ServerCountryCode        *string `json:"server_country_code"`
	ServerCountryName        *string `json:"server_country_name"`
	ServerCity               *string `json:"server_city"`
	EnforceWindowsNames      *bool   `json:"enforce_windows_filenames"`
	SMTPEnabled              *bool   `json:"smtp_enabled"`
	SMTPHost                 *string `json:"smtp_host"`
	SMTPPort                 *int64  `json:"smtp_port"`
	SMTPEncryption           *string `json:"smtp_encryption"`
	SMTPFromAddress          *string `json:"smtp_from_address"`
	SMTPFromName             *string `json:"smtp_from_name"`
	SMTPAuthRequired         *bool   `json:"smtp_auth_required"`
	SMTPUsername             *string `json:"smtp_username"`
	SMTPPassword             *string `json:"smtp_password"`
	EmailDomainsMode         *string `json:"email_domains_mode"`
	ShowAllowedDomainsHint   *bool   `json:"show_allowed_domains_hint"`
	UsernameRegex            *string `json:"username_regex"`
	RegisterShowFullName     *bool   `json:"register_show_full_name"`
	RegisterShowPhone        *bool   `json:"register_show_phone"`
	RegistrationInstructions *string `json:"registration_instructions"`
	DefaultUserGroup         *string `json:"default_user_group"`
	// Phase 4C: encrypt new uploads at rest (existing encrypted files stay readable).
	EncryptionAtRest *bool `json:"encryption_at_rest"`
	// Phase 5A: admin sharing policies (validated in service_sharing.go).
	SharingAllowPublicLinks    *bool  `json:"sharing_allow_public_links"`
	SharingAllowPublicUpload   *bool  `json:"sharing_allow_public_upload"`
	SharingRequirePassword     *bool  `json:"sharing_require_password"`
	SharingDefaultExpiryDays   *int64 `json:"sharing_default_expiry_days"`
	SharingDefaultMaxDownloads *int64 `json:"sharing_default_max_downloads"`
	SharingAllowInternal       *bool  `json:"sharing_allow_internal"`
	// Phase 9C: allow users to brand their public share pages.
	SharingAllowUserBranding *bool `json:"sharing_allow_user_branding"`
	// Phase 5B: file versioning retention (0-50, 0 = disabled).
	MaxVersionsPerFile *int64 `json:"max_versions_per_file"`
	// Phase 6A: adaptive storage profile override + selective compression.
	StorageProfile     *string `json:"storage_profile"`     // auto | hdd | ssd
	CompressionEnabled *bool   `json:"compression_enabled"` // selective block compression
	// Phase 6B: admin backups & maintenance.
	BackupAutoDaily     *bool  `json:"backup_auto_daily"`     // daily snapshot worker
	BackupRetentionDays *int64 `json:"backup_retention_days"` // 1-90 days
	// Phase 11C: automatic Trash retention in days (0-365; 0 = never).
	TrashRetentionDays *int64 `json:"trash_retention_days"`
}

// UpdateSettings validates and persists setting changes, then audits.
func (s *Service) UpdateSettings(ctx context.Context, actor *authctx.User, in UpdateSettingsInput) (map[string]string, error) {
	changed := make([]string, 0, 4)

	if in.SiteName != nil {
		name := strings.TrimSpace(*in.SiteName)
		if name == "" || len(name) > 64 {
			return nil, apierr.BadRequest("bad_request", "site_name must be 1-64 characters")
		}
		if err := s.settings.SetSetting(ctx, store.KeySiteName, name); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeySiteName)
	}
	if in.SiteTagline != nil {
		tagline := strings.TrimSpace(*in.SiteTagline)
		if len(tagline) > 160 {
			return nil, apierr.BadRequest("bad_request", "site_tagline must be 160 characters or fewer")
		}
		if tagline == "" {
			tagline = store.Defaults[store.KeySiteTagline]
		}
		if err := s.settings.SetSetting(ctx, store.KeySiteTagline, tagline); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeySiteTagline)
	}
	if in.AllowRegistration != nil {
		if err := s.settings.SetSetting(ctx, store.KeyAllowRegistration, b2s(*in.AllowRegistration)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyAllowRegistration)
	}
	if in.RequireAdminApproval != nil {
		if err := s.settings.SetSetting(ctx, store.KeyRequireAdminApproval, b2s(*in.RequireAdminApproval)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyRequireAdminApproval)
	}
	if in.DefaultQuotaBytes != nil {
		if err := auth.ValidateQuotaBytes(*in.DefaultQuotaBytes); err != nil {
			return nil, err
		}
		if err := s.settings.SetSetting(ctx, store.KeyDefaultQuotaBytes,
			strconv.FormatInt(*in.DefaultQuotaBytes, 10)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyDefaultQuotaBytes)
	}
	if in.ThemePreset != nil {
		preset := strings.TrimSpace(*in.ThemePreset)
		if !store.ThemePresets[preset] {
			return nil, apierr.BadRequest("bad_request",
				"theme_preset must be one of: emerald, daylight, midnight")
		}
		if err := s.settings.SetSetting(ctx, store.KeyThemePreset, preset); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyThemePreset)
	}
	if in.DefaultAccentHex != nil {
		hex := strings.ToUpper(strings.TrimSpace(*in.DefaultAccentHex))
		if !hexColorRe.MatchString(hex) {
			return nil, apierr.BadRequest("bad_request", "default_accent_hex must be #RRGGBB")
		}
		if err := s.settings.SetSetting(ctx, store.KeyDefaultAccentHex, hex); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyDefaultAccentHex)
	}
	if in.DefaultNightMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*in.DefaultNightMode))
		if mode != "dark" && mode != "light" {
			return nil, apierr.BadRequest("bad_request", "default_night_mode must be dark or light")
		}
		if err := s.settings.SetSetting(ctx, store.KeyDefaultNightMode, mode); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyDefaultNightMode)
	}
	policyChanged, err := s.applyPolicies(ctx, in)
	if err != nil {
		return nil, err
	}
	changed = append(changed, policyChanged...)
	enterpriseChanged, err := s.applyEnterprise(ctx, in)
	if err != nil {
		return nil, err
	}
	changed = append(changed, enterpriseChanged...)
	sharingChanged, err := s.applySharing(ctx, in)
	if err != nil {
		return nil, err
	}
	changed = append(changed, sharingChanged...)
	versionChanged, err := s.applyVersioning(ctx, in)
	if err != nil {
		return nil, err
	}
	changed = append(changed, versionChanged...)
	if in.StorageProfile != nil {
		mode := strings.ToLower(strings.TrimSpace(*in.StorageProfile))
		if mode != "auto" && mode != "hdd" && mode != "ssd" {
			return nil, apierr.BadRequest("bad_request",
				"storage_profile must be one of: auto, hdd, ssd")
		}
		if err := s.settings.SetSetting(ctx, store.KeyStorageProfile, mode); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyStorageProfile)
	}
	if in.CompressionEnabled != nil {
		if err := s.settings.SetSetting(ctx, store.KeyCompressionEnabled, b2s(*in.CompressionEnabled)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyCompressionEnabled)
	}
	if in.BackupAutoDaily != nil {
		if err := s.settings.SetSetting(ctx, store.KeyBackupAutoDaily, b2s(*in.BackupAutoDaily)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyBackupAutoDaily)
	}
	if in.BackupRetentionDays != nil {
		if *in.BackupRetentionDays < 1 || *in.BackupRetentionDays > 90 {
			return nil, apierr.BadRequest("bad_request",
				"backup_retention_days must be between 1 and 90")
		}
		if err := s.settings.SetSetting(ctx, store.KeyBackupRetentionDays,
			strconv.FormatInt(*in.BackupRetentionDays, 10)); err != nil {
			return nil, apierr.Internal(err)
		}
		changed = append(changed, store.KeyBackupRetentionDays)
	}

if in.TrashRetentionDays != nil {
	if *in.TrashRetentionDays < 0 || *in.TrashRetentionDays > 365 {
		return nil, apierr.BadRequest("bad_request",
			"trash_retention_days must be between 0 and 365")
	}
	if err := s.settings.SetSetting(ctx, store.KeyTrashRetentionDays,
		strconv.FormatInt(*in.TrashRetentionDays, 10)); err != nil {
		return nil, apierr.Internal(err)
	}
	changed = append(changed, store.KeyTrashRetentionDays)
}

s.settings.LogActivity(ctx, actor.ID, "admin.settings_update", strings.Join(changed, ","), "")
	return s.GetSettings(ctx)
}

func b2s(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
