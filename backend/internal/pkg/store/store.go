// Package store is shared instance-wide plumbing: the settings key/value
// table and the activity log. Used by both the auth and admin modules, so
// it lives in internal/pkg (00_AI_RULES.md §1). SQL only — no business rules.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Setting keys seeded by migrations 001/002.
const (
	KeySiteName                 = "site_name"
	KeyAllowRegistration        = "allow_registration"
	KeyRequireAdminApproval     = "require_admin_approval"
	KeyDefaultQuotaBytes        = "default_quota_bytes"
	KeyThemePreset              = "theme_preset" // legacy preset (kept for compatibility)
	KeyDefaultAccentHex         = "default_accent_hex"
	KeyDefaultNightMode         = "default_night_mode" // dark | light
	KeySiteTagline              = "site_tagline"
	KeyLogoVersion              = "logo_version" // cache-busting stamp, empty = no custom logo
	KeyAllowUserTheming         = "allow_user_theming"
	KeyUsernameMinLen           = "username_min_len"
	KeyUsernameMaxLen           = "username_max_len"
	KeyAllowedEmailDomains      = "allowed_email_domains"
	KeyPasswordMinLen           = "password_min_len"
	KeyPasswordRequireUpper     = "password_require_upper"
	KeyPasswordRequireLower     = "password_require_lower"
	KeyPasswordRequireNum       = "password_require_number"
	KeyPasswordRequireSpec      = "password_require_special"
	KeyLoginMaxAttempts         = "login_max_attempts"
	KeyLoginLockoutMinutes      = "login_lockout_minutes"
	KeySessionTTLDays           = "session_ttl_days"
	KeyMaxFileSizeMB            = "max_file_size_mb"
	KeyBlockedExtensions        = "blocked_extensions"
	KeyServerCountryCode        = "server_country_code"
	KeyServerCountryName        = "server_country_name"
	KeyServerCity               = "server_city"
	KeyEnforceWindowsNames      = "enforce_windows_filenames"
	KeySMTPEnabled              = "smtp_enabled"
	KeySMTPHost                 = "smtp_host"
	KeySMTPPort                 = "smtp_port"
	KeySMTPEncryption           = "smtp_encryption"
	KeySMTPFromAddress          = "smtp_from_address"
	KeySMTPFromName             = "smtp_from_name"
	KeySMTPAuthRequired         = "smtp_auth_required"
	KeySMTPUsername             = "smtp_username"
	KeySMTPPassword             = "smtp_password"
	KeyEmailDomainsMode         = "email_domains_mode"
	KeyShowAllowedDomainsHint   = "show_allowed_domains_hint"
	KeyUsernameRegex            = "username_regex"
	KeyRegisterShowFullName     = "register_show_full_name"
	KeyRegisterShowPhone        = "register_show_phone"
	KeyRegistrationInstructions = "registration_instructions"
	KeyDefaultUserGroup         = "default_user_group"
	KeyEncryptionAtRest         = "encryption_at_rest"
	// Phase 5B file versioning retention (0-50; 0 = disabled).
	KeyMaxVersionsPerFile = "max_versions_per_file"
	// Phase 6A adaptive storage + selective block compression.
	KeyStorageProfile     = "storage_profile" // auto | hdd | ssd
	KeyCompressionEnabled = "compression_enabled"
	// Phase 6B admin backups & maintenance.
	KeyBackupAutoDaily     = "backup_auto_daily"     // "true" | "false"
	KeyBackupRetentionDays = "backup_retention_days" // 1-90
	// Phase 5A sharing policies.
	KeySharingAllowPublicLinks  = "sharing_allow_public_links"
	KeySharingAllowPublicUpload = "sharing_allow_public_upload"
	KeySharingRequirePassword   = "sharing_require_password"
	KeySharingDefaultExpiryDays = "sharing_default_expiry_days"
	KeySharingDefaultMaxDls     = "sharing_default_max_downloads"
	KeySharingAllowInternal     = "sharing_allow_internal"
	// Phase 9C: lets users brand their own public share pages.
	KeySharingAllowUserBranding = "sharing_allow_user_branding"
	// Phase 11C: automatic trash retention in days (0-365; 0 = never).
	KeyTrashRetentionDays = "trash_retention_days"
)

// Defaults mirror the migration seed; used when a key is somehow missing.
var Defaults = map[string]string{
	KeySiteName:                 "AetherDrive",
	KeyAllowRegistration:        "true",
	KeyRequireAdminApproval:     "true",
	KeyDefaultQuotaBytes:        "5368709120", // 5 GB
	KeyThemePreset:              "emerald",
	KeyDefaultAccentHex:         "#0D9488",
	KeyDefaultNightMode:         "dark",
	KeySiteTagline:              "Store, stream, and share your files with automatic AES-256 encryption — hosted privately under your own control.",
	KeyLogoVersion:              "",
	KeyAllowUserTheming:         "true",
	KeyUsernameMinLen:           "3",
	KeyUsernameMaxLen:           "32",
	KeyAllowedEmailDomains:      "",
	KeyPasswordMinLen:           "8",
	KeyPasswordRequireUpper:     "false",
	KeyPasswordRequireLower:     "false",
	KeyPasswordRequireNum:       "false",
	KeyPasswordRequireSpec:      "false",
	KeyLoginMaxAttempts:         "5",
	KeyLoginLockoutMinutes:      "15",
	KeySessionTTLDays:           "7",
	KeyMaxFileSizeMB:            "0",
	KeyBlockedExtensions:        "",
	KeyServerCountryCode:        "BD",
	KeyServerCountryName:        "Bangladesh",
	KeyServerCity:               "",
	KeyEnforceWindowsNames:      "true",
	KeySMTPEnabled:              "false",
	KeySMTPHost:                 "",
	KeySMTPPort:                 "587",
	KeySMTPEncryption:           "starttls",
	KeySMTPFromAddress:          "",
	KeySMTPFromName:             "AetherDrive",
	KeySMTPAuthRequired:         "true",
	KeySMTPUsername:             "",
	KeySMTPPassword:             "",
	KeyEmailDomainsMode:         "allow",
	KeyShowAllowedDomainsHint:   "false",
	KeyUsernameRegex:            "",
	KeyRegisterShowFullName:     "true",
	KeyRegisterShowPhone:        "false",
	KeyRegistrationInstructions: "",
	KeyDefaultUserGroup:         "Users",
	KeyEncryptionAtRest:         "true",
	KeyMaxVersionsPerFile:       "5",
	KeySharingAllowPublicLinks:  "true",
	KeySharingAllowPublicUpload: "true",
	KeySharingRequirePassword:   "false",
	KeySharingDefaultExpiryDays: "0",
	KeySharingDefaultMaxDls:     "0",
	KeySharingAllowInternal:     "true",
	KeySharingAllowUserBranding: "true",
	KeyStorageProfile:           "auto",
	KeyCompressionEnabled:       "true",
	KeyBackupAutoDaily:          "true",
	KeyBackupRetentionDays:      "7",
	KeyTrashRetentionDays:       "30",
}

// ThemePresets are the locked branding themes (04_UI_DESIGN_SYSTEM.md).
var ThemePresets = map[string]bool{"emerald": true, "daylight": true, "midnight": true}

// Store reads settings from the read pool and writes via the write pool.
type Store struct {
	Read  *sql.DB
	Write *sql.DB
}

// New creates a Store over the dual pools.
func New(read, write *sql.DB) *Store {
	return &Store{Read: read, Write: write}
}

func nowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }

// Setting returns one setting value, falling back to the built-in default.
func (s *Store) Setting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.Read.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		if def, ok := Defaults[key]; ok {
			return def, nil
		}
		return "", sql.ErrNoRows
	}
	if err != nil {
		return "", fmt.Errorf("settings get %s: %w", key, err)
	}
	return value, nil
}

// BoolSetting reads a "true"/"false" setting.
func (s *Store) BoolSetting(ctx context.Context, key string) (bool, error) {
	v, err := s.Setting(ctx, key)
	if err != nil {
		return false, err
	}
	return v == "true", nil
}

// AllSettings returns every setting merged over the built-in defaults.
func (s *Store) AllSettings(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string, len(Defaults))
	for k, v := range Defaults {
		out[k] = v
	}
	rows, err := s.Read.QueryContext(ctx, "SELECT key, value FROM settings")
	if err != nil {
		return nil, fmt.Errorf("settings all: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// SetSetting upserts one setting on the write pool.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, nowRFC3339())
	if err != nil {
		return fmt.Errorf("settings set %s: %w", key, err)
	}
	return nil
}

// LogActivity appends an audit row. userID may be "" for anonymous events.
// Logging is best-effort: a failure is surfaced in the server log but never
// breaks the request that triggered it.
func (s *Store) LogActivity(ctx context.Context, userID, action, target, ip string) {
	var arg interface{}
	if userID != "" {
		arg = userID
	}
	_, err := s.Write.ExecContext(ctx, `
		INSERT INTO activity_logs (user_id, action, target, ip_address, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		arg, action, target, ip, nowRFC3339())
	if err != nil {
		log.Printf("store: activity log failed: %v", err)
	}
}
