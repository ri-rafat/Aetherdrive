// Admin service, Phase 5B: the max_versions_per_file retention policy
// (0-50, 0 = versioning disabled) validated on PATCH /admin/settings.
package admin

import (
	"context"
	"strconv"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

const maxVersionsCeiling = 50

// applyVersioning validates + persists the versioning retention setting.
// Returns the changed setting keys (empty when the field was absent).
func (s *Service) applyVersioning(ctx context.Context, in UpdateSettingsInput) ([]string, error) {
	if in.MaxVersionsPerFile == nil {
		return nil, nil
	}
	n := *in.MaxVersionsPerFile
	if n < 0 || n > maxVersionsCeiling {
		return nil, apierr.BadRequest("bad_request",
			"max_versions_per_file must be between 0 and "+strconv.Itoa(maxVersionsCeiling))
	}
	if err := s.settings.SetSetting(ctx, store.KeyMaxVersionsPerFile,
		strconv.FormatInt(n, 10)); err != nil {
		return nil, apierr.Internal(err)
	}
	return []string{store.KeyMaxVersionsPerFile}, nil
}
