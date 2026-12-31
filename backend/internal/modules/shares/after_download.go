// after_download.go — Phase 9C: per-share after-download note inheritance.
// A new public share keeps the owner's saved default note when the request
// omitted both after_download_* fields.
package shares

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
)

// applyAfterDownloadDefaults fills a new public share's after-download note
// from the owner's saved default when the request omitted both fields.
func (s *Service) applyAfterDownloadDefaults(ctx context.Context, ownerID string, in CreateInput, sh *Share) error {
	note := ""
	if in.AfterDownloadNote != nil {
		note = strings.TrimSpace(*in.AfterDownloadNote)
		if len([]rune(note)) > 500 {
			return apierr.BadRequest("bad_request", "after-download note must be 500 characters or fewer")
		}
	}
	if in.AfterDownloadEnabled == nil && in.AfterDownloadNote == nil {
		ub, err := s.repo.GetUserBranding(ctx, ownerID)
		if err != nil {
			return apierr.Internal(err)
		}
		sh.AfterDownloadEnabled = ub.AfterDownloadEnabled
		sh.AfterDownloadNote = ub.AfterDownloadNote
		return nil
	}
	if in.AfterDownloadEnabled != nil {
		sh.AfterDownloadEnabled = *in.AfterDownloadEnabled
	}
	sh.AfterDownloadNote = note
	return nil
}
