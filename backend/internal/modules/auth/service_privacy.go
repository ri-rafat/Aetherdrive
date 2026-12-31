// Auth service, privacy payload (Phase 4C live encryption status): active
// administrators, data residency, and the current user's real encrypted file
// coverage. Split from service_profile.go to keep every file within budget.
package auth

import (
	"context"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/store"
)

// ShareCounter is implemented by the shares module (service-symbol
// interaction, 00_AI_RULES.md §1) and injected at boot so the Privacy
// payload can report REAL live sharing counts.
type ShareCounter interface {
	ShareCounts(ctx context.Context, userID string) (links int, people int, err error)
}

// SetShareCounter injects the shares module counter.
func (s *Service) SetShareCounter(c ShareCounter) { s.shares = c }

// Privacy returns GET /auth/privacy payload for the signed-in user.
func (s *Service) Privacy(ctx context.Context, userID string) (map[string]interface{}, error) {
	siteName, _ := s.settings.Setting(ctx, store.KeySiteName)
	cc, _ := s.settings.Setting(ctx, store.KeyServerCountryCode)
	cn, _ := s.settings.Setting(ctx, store.KeyServerCountryName)
	city, _ := s.settings.Setting(ctx, store.KeyServerCity)
	if cc == "" {
		cc = "BD"
	}
	if cn == "" {
		cn = "Bangladesh"
	}
	admins, err := s.repo.ListActiveAdmins(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	list := []map[string]interface{}{}
	for _, a := range admins {
		c := a.User
		s.enrich(ctx, &c)
		list = append(list, map[string]interface{}{
			"id": c.ID, "display_name": c.DisplayName, "username": c.Username,
			"has_avatar": c.HasAvatar, "avatar_url": c.AvatarURL,
		})
	}

	// Phase 5A: live sharing counters from the shares module.
	var sharedLinks, sharedPeople int
	if s.shares != nil {
		if l, p, cerr := s.shares.ShareCounts(ctx, userID); cerr == nil {
			sharedLinks, sharedPeople = l, p
		}
	}

	enabled, err := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest)
	if err != nil {
		enabled = true
	}
	encCount, totalCount, err := s.repo.FileEncryptionCounts(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	summary := "All new uploads are encrypted at rest with per-file AES-256-GCM envelope keys."
	if !enabled {
		summary = "Encryption is paused for new uploads; existing encrypted files remain protected and readable."
	}
	return map[string]interface{}{
		"site_name":      siteName,
		"administrators": list,
		"encryption": map[string]interface{}{
			"enabled":               enabled,
			"mode":                  cryptostream.Algorithm,
			"algorithm":             "AES-256-GCM (64 KB chunked, per-file keys)",
			"encrypted_files_count": encCount,
			"total_files_count":     totalCount,
			"summary":               summary,
		},
		"data_location":      map[string]interface{}{"country_code": cc, "country_name": cn, "city": city},
		"shared_links_count": sharedLinks,
		"shared_with_count":  sharedPeople,
	}, nil
}
