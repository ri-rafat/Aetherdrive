// Auth service, part 0: public bootstrap status probe (GET /auth/status).
package auth

import (
	"context"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/mailer"
	"aetherdrive/internal/pkg/store"
)

// StatusPayload is the public bootstrap probe (GET /auth/status).
type StatusPayload struct {
	NeedsSetup               bool         `json:"needs_setup"`
	SetupRequired            bool         `json:"setup_required"` // alias of needs_setup
	AllowRegistration        bool         `json:"allow_registration"`
	RequireAdminApproval     bool         `json:"require_admin_approval"`
	SiteName                 string       `json:"site_name"`
	SiteTagline              string       `json:"site_tagline"`
	HasCustomLogo            bool         `json:"has_custom_logo"`
	LogoURL                  string       `json:"logo_url"`
	ThemePreset              string       `json:"theme_preset"` // legacy preset
	DefaultAccentHex         string       `json:"default_accent_hex"`
	DefaultNightMode         bool         `json:"default_night_mode"`
	AllowUserTheming         bool         `json:"allow_user_theming"`
	SMTPEnabled              bool         `json:"smtp_enabled"`                // Phase 8C-2: email reset available
	SharingAllowUserBranding bool         `json:"sharing_allow_user_branding"` // Phase 9C
	TrashRetentionDays       int          `json:"trash_retention_days"`       // Phase 11C (0 = never)
	Policy                   PublicPolicy `json:"policy"`
}

// LoginInput is the login request body (username or email + password).
type LoginInput struct {
	Identity string `json:"identity"`
	Password string `json:"password"`
}

// LoginResult is returned when a session was issued, or when a 2FA
// challenge is required (Requires2FA + ChallengeToken, no session token).
type LoginResult struct {
	Token          string        `json:"token,omitempty"`
	ExpiresAt      string        `json:"expires_at,omitempty"`
	User           *authctx.User `json:"user,omitempty"`
	Requires2FA    bool          `json:"requires_2fa,omitempty"`
	ChallengeToken string        `json:"challenge_token,omitempty"`
}

// Status reports bootstrap state for the SPA.
func (s *Service) Status(ctx context.Context) (*StatusPayload, error) {
	count, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	allowReg, err := s.settings.BoolSetting(ctx, store.KeyAllowRegistration)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	allowBranding, err := s.settings.BoolSetting(ctx, store.KeySharingAllowUserBranding)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	needApproval, err := s.settings.BoolSetting(ctx, store.KeyRequireAdminApproval)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	siteName, err := s.settings.Setting(ctx, store.KeySiteName)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	themePreset, err := s.settings.Setting(ctx, store.KeyThemePreset)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	accentHex, err := s.settings.Setting(ctx, store.KeyDefaultAccentHex)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	nightMode, err := s.settings.Setting(ctx, store.KeyDefaultNightMode)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	tagline, err := s.settings.Setting(ctx, store.KeySiteTagline)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	logoVersion, err := s.settings.Setting(ctx, store.KeyLogoVersion)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	policy, err := LoadPolicy(ctx, s.settings)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	hasLogo := logoVersion != "" && s.hasLogoFile()
	logoURL := ""
	if hasLogo {
		logoURL = "/api/v1/branding/logo?v=" + logoVersion
	}
	retention := 30
	if rv, rerr := s.settings.Setting(ctx, store.KeyTrashRetentionDays); rerr == nil {
		if n, cerr := strconv.Atoi(strings.TrimSpace(rv)); cerr == nil && n >= 0 && n <= 365 {
			retention = n
		}
	}
	smtpCfg := mailer.Load(ctx, s.settings)
	return &StatusPayload{
		NeedsSetup:               count == 0,
		SetupRequired:            count == 0,
		AllowRegistration:        allowReg,
		RequireAdminApproval:     needApproval,
		SiteName:                 siteName,
		SiteTagline:              tagline,
		HasCustomLogo:            hasLogo,
		LogoURL:                  logoURL,
		ThemePreset:              themePreset,
		DefaultAccentHex:         accentHex,
		DefaultNightMode:         nightMode != "light",
		AllowUserTheming:         policy.AllowUserTheming,
		SMTPEnabled:              smtpCfg.Enabled && smtpCfg.Host != "",
		SharingAllowUserBranding: allowBranding,
		TrashRetentionDays:       retention,
		Policy:                   policy.Public(),
	}, nil
}

