// service_sharing.go — Phase 5A admin sharing policies: validated
// persistence of the six sharing_* settings exposed in the Sharing card.
package admin

import (
	"context"
	"strconv"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

// applySharing validates + persists the sharing policy fields and returns
// the list of changed setting keys.
func (s *Service) applySharing(ctx context.Context, in UpdateSettingsInput) ([]string, error) {
	changed := make([]string, 0, 6)
	setBool := func(key string, v *bool) error {
		if v == nil {
			return nil
		}
		if err := s.settings.SetSetting(ctx, key, b2s(*v)); err != nil {
			return apierr.Internal(err)
		}
		changed = append(changed, key)
		return nil
	}
	setInt := func(key string, v *int64, max int64) error {
		if v == nil {
			return nil
		}
		if *v < 0 || *v > max {
			return apierr.BadRequest("bad_request", key+" must be between 0 and "+strconv.FormatInt(max, 10))
		}
		if err := s.settings.SetSetting(ctx, key, strconv.FormatInt(*v, 10)); err != nil {
			return apierr.Internal(err)
		}
		changed = append(changed, key)
		return nil
	}
	if err := setBool(store.KeySharingAllowPublicLinks, in.SharingAllowPublicLinks); err != nil {
		return nil, err
	}
	if err := setBool(store.KeySharingAllowPublicUpload, in.SharingAllowPublicUpload); err != nil {
		return nil, err
	}
	if err := setBool(store.KeySharingRequirePassword, in.SharingRequirePassword); err != nil {
		return nil, err
	}
	if err := setInt(store.KeySharingDefaultExpiryDays, in.SharingDefaultExpiryDays, 3650); err != nil {
		return nil, err
	}
	if err := setInt(store.KeySharingDefaultMaxDls, in.SharingDefaultMaxDownloads, 1000000); err != nil {
		return nil, err
	}
	if err := setBool(store.KeySharingAllowInternal, in.SharingAllowInternal); err != nil {
		return nil, err
	}
	if err := setBool(store.KeySharingAllowUserBranding, in.SharingAllowUserBranding); err != nil {
		return nil, err
	}
	return changed, nil
}
