// service_patch.go — owner updates, revocation, and the analytics payload
// for the ShareAnalyticsDrawer (summary KPIs + recent events).
package shares

import (
	"context"
	"strings"

	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// PatchInput is the PATCH /shares/{id} body.
type PatchInput struct {
	Label        *string `json:"label"`
	Note         *string `json:"note"`
	Permission   *string `json:"permission"`
	Password     *string `json:"password"` // "" clears; non-empty sets
	ExpiresAt    *string `json:"expires_at"`
	MaxDownloads *int    `json:"max_downloads"`
	IsActive     *bool   `json:"is_active"`
	// Phase 9C: per-share after-download note.
	AfterDownloadEnabled *bool   `json:"after_download_enabled"`
	AfterDownloadNote    *string `json:"after_download_note"`
}

// Patch applies the owner's edits to one share.
func (s *Service) Patch(ctx context.Context, user *authctx.User, id string, in PatchInput) (*Share, error) {
	if _, err := s.mustOwn(ctx, user, id); err != nil {
		return nil, err
	}
	sets := make([]string, 0, 6)
	args := make([]interface{}, 0, 6)
	if in.Label != nil {
		sets = append(sets, "label = ?")
		args = append(args, strings.TrimSpace(*in.Label))
	}
	if in.Note != nil {
		sets = append(sets, "note = ?")
		args = append(args, strings.TrimSpace(*in.Note))
	}
	if in.Permission != nil {
		perm := strings.ToLower(strings.TrimSpace(*in.Permission))
		switch perm {
		case "view", "download", "edit", "upload_only":
			sets = append(sets, "permission = ?")
			args = append(args, perm)
		default:
			return nil, apierr.BadRequest("bad_request", "permission must be view, download, edit, or upload_only")
		}
	}
	if in.Password != nil {
		if strings.TrimSpace(*in.Password) == "" {
			sets = append(sets, "password_hash = ''")
		} else {
			if err := s.enforcePasswordPolicy(*in.Password); err != nil {
				return nil, err
			}
			hash, herr := auth.HashPassword(*in.Password)
			if herr != nil {
				return nil, apierr.Internal(herr)
			}
			sets = append(sets, "password_hash = ?")
			args = append(args, hash)
		}
	}
	if in.ExpiresAt != nil {
		if v := strings.TrimSpace(*in.ExpiresAt); v == "" {
			sets = append(sets, "expires_at = NULL")
		} else {
			sets = append(sets, "expires_at = ?")
			args = append(args, v)
		}
	}
	if in.MaxDownloads != nil {
		n := *in.MaxDownloads
		if n < 0 {
			n = 0
		}
		sets = append(sets, "max_downloads = ?")
		args = append(args, n)
	}
	if in.IsActive != nil {
		sets = append(sets, "is_active = ?")
		args = append(args, b2i(*in.IsActive))
	}
	if in.AfterDownloadEnabled != nil {
		sets = append(sets, "after_download_enabled = ?")
		args = append(args, b2i(*in.AfterDownloadEnabled))
	}
	if in.AfterDownloadNote != nil {
		note := strings.TrimSpace(*in.AfterDownloadNote)
		if len([]rune(note)) > 500 {
			return nil, apierr.BadRequest("bad_request", "after-download note must be 500 characters or fewer")
		}
		sets = append(sets, "after_download_note = ?")
		args = append(args, note)
	}
	if err := s.repo.PatchFields(ctx, user.ID, id, sets, args...); err != nil {
		return nil, apierr.Internal(err)
	}
	return s.reload(ctx, user, id)
}

// Revoke deletes one share — the public link dies immediately.
func (s *Service) Revoke(ctx context.Context, user *authctx.User, id string) error {
	if _, err := s.mustOwn(ctx, user, id); err != nil {
		return err
	}
	n, err := s.repo.DeleteOne(ctx, user.ID, id)
	if err != nil {
		return apierr.Internal(err)
	}
	if n == 0 {
		return apierr.NotFound("not_found", "share not found")
	}
	return nil
}

// mustOwn loads a share owned by the caller.
func (s *Service) mustOwn(ctx context.Context, user *authctx.User, id string) (*Share, error) {
	sh, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if sh == nil || sh.OwnerID != user.ID {
		return nil, apierr.NotFound("not_found", "share not found")
	}
	return sh, nil
}

// reload re-reads one owned share with live metrics filled in.
func (s *Service) reload(ctx context.Context, user *authctx.User, id string) (*Share, error) {
	sh, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if sh == nil || sh.OwnerID != user.ID {
		return nil, apierr.NotFound("not_found", "share not found")
	}
	sh.ActiveDownloads = s.live.ActiveDownloads(sh.ID)
	sh.Remaining = sh.DownloadsRemaining()
	return sh, nil
}

// AnalyticsPayload is the GET /shares/{id}/analytics response.
type AnalyticsPayload struct {
	ShareID     string       `json:"share_id"`
	Views       int          `json:"views"`
	Downloads   int          `json:"downloads"`
	Active      int          `json:"active_downloads"`
	BytesServed int64        `json:"total_bytes_served"`
	UniqueIPs   int          `json:"unique_ips"`
	MaxDls      int          `json:"max_downloads"`
	LastAccess  *string      `json:"last_accessed_at"`
	Events      []ShareEvent `json:"events"`
}

// Analytics returns the owner-facing analytics for one share.
func (s *Service) Analytics(ctx context.Context, user *authctx.User, id string) (*AnalyticsPayload, error) {
	sh, err := s.mustOwn(ctx, user, id)
	if err != nil {
		return nil, err
	}
	ips, err := s.repo.UniqueIPs(ctx, sh.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	events, err := s.repo.ListEvents(ctx, sh.ID, 50)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	return &AnalyticsPayload{
		ShareID: sh.ID, Views: sh.ViewCount, Downloads: sh.DownloadCount,
		Active: s.live.ActiveDownloads(sh.ID), BytesServed: sh.TotalBytes,
		UniqueIPs: ips, MaxDls: sh.MaxDownloads, LastAccess: sh.LastAccessed,
		Events: events,
	}, nil
}

// ShareCounts returns the Privacy page live counters (links, people).
func (s *Service) ShareCounts(ctx context.Context, userID string) (int, int, error) {
	links, people, err := s.repo.ShareCounts(ctx, userID)
	if err != nil {
		return 0, 0, apierr.Internal(err)
	}
	return links, people, nil
}
