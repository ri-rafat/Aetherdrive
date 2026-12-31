// service_public.go — unauthenticated public-share access: token
// resolution with expiry/trash guards, the password-locked metadata
// envelope (zero filename leakage until unlocked), Argon2id unlock +
// scoped cookie issuance, and internal recipient access checks.
package shares

import (
	"context"
	"strings"

	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

// UnlockTTLSecs is the 24h validity of a share-unlock cookie.
const UnlockTTLSecs = 86400

// ErrShareLocked signals the password envelope must be shown.
var ErrShareLocked = apierr.New(401, "password_required", "this share is password protected")

// ResolvePublic loads the share behind a public token, enforcing the
// active / not-trashed / not-expired guards.
func (s *Service) ResolvePublic(ctx context.Context, token string) (*Share, *FileMeta, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	sh, err := s.repo.GetByToken(ctx, token)
	if err != nil {
		return nil, nil, apierr.Internal(err)
	}
	if sh == nil || !sh.IsActive {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	if sh.Expired() {
		return nil, nil, apierr.New(410, "share_expired", "this share link has expired")
	}
	meta, err := s.repo.GetFileMeta(ctx, sh.FileID)
	if err != nil {
		return nil, nil, apierr.Internal(err)
	}
	if meta == nil || meta.TrashedAt != nil {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	return sh, meta, nil
}

// Unlocked reports whether the request carries a valid unlock cookie.
func (s *Service) Unlocked(sh *Share, cookie string) bool {
	if !sh.HasPassword || cookie == "" {
		return !sh.HasPassword
	}
	return s.live.ValidateUnlock(cookie, sh.ID)
}

// PublicMeta builds the GET /public/shares/{token} payload. When the share
// is password-protected and not unlocked it returns ONLY the locked
// envelope — zero filename or content metadata leaks before unlock.
func (s *Service) PublicMeta(ctx context.Context, sh *Share, meta *FileMeta, cookie string, ip, ua string) (map[string]interface{}, error) {
	locked := !s.Unlocked(sh, cookie)
	out := map[string]interface{}{
		"site_name":         s.settingOr(ctx, store.KeySiteName, "AetherDrive"),
		"site_tagline":      s.settingOr(ctx, store.KeySiteTagline, ""),
		"requires_password": sh.HasPassword,
		"locked":            locked,
	}
	logoVer := s.settingOr(ctx, store.KeyLogoVersion, "")
	out["has_custom_logo"] = logoVer != ""
	if logoVer != "" {
		out["logo_url"] = "/api/v1/branding/logo?v=" + logoVer
	}
	out["default_accent_hex"] = s.settingOr(ctx, store.KeyDefaultAccentHex, "#0D9488")
	out["default_night_mode"] = s.settingOr(ctx, store.KeyDefaultNightMode, "dark") == "dark"
	// Phase 9C: the public page needs to know whether to offer registration.
	out["branding"] = map[string]interface{}{
		"allow_registration": s.settingOr(ctx, store.KeyAllowRegistration, "true") == "true",
	}

	if locked {
		// Zero content leakage: only the label the owner chose to show.
		out["label"] = sh.Label
		return out, nil
	}

	// Unlocked (or unprotected): record the view and expose metadata.
	if err := s.repo.TouchView(ctx, sh.ID); err == nil {
		s.repo.LogEvent(ctx, sh.ID, "view", meta.Name, 0, ip, ua)
	}
	out["file_name"] = meta.Name
	out["is_folder"] = meta.IsFolder
	out["size_bytes"] = meta.SizeBytes
	out["mime_type"] = meta.MimeType
	out["permission"] = sh.Permission
	out["note"] = sh.Note
	out["label"] = sh.Label
	out["shared_by_name"] = sh.OwnerName
	out["expires_at"] = sh.ExpiresAt
	out["max_downloads"] = sh.MaxDownloads
	out["download_count"] = sh.DownloadCount
	out["downloads_remaining"] = sh.DownloadsRemaining()
	out["active_downloads"] = s.live.ActiveDownloads(sh.ID)
	s.attachBrandingAndNote(ctx, sh, out)
	if meta.IsFolder && sh.Permission != "upload_only" {
		children, cerr := s.repo.FolderChildren(ctx, meta.ID, meta.UserID)
		if cerr == nil {
			list := make([]map[string]interface{}, 0, len(children))
			for _, c := range children {
				list = append(list, map[string]interface{}{
					"id": c.ID, "name": c.Name, "size_bytes": c.SizeBytes,
					"mime_type": c.MimeType,
				})
			}
			out["children"] = list
		}
	}
	return out, nil
}

// attachBrandingAndNote adds the sharer's branding card (only when the admin
// permits it and the owner set something) plus the resolved after-download note.
func (s *Service) attachBrandingAndNote(ctx context.Context, sh *Share, out map[string]interface{}) {
	var branding interface{}
	var ub *UserBranding
	if s.BrandingAllowed(ctx) {
		if b, err := s.repo.GetUserBranding(ctx, sh.OwnerID); err == nil {
			ub = b
			_, ct := s.FindUserLogo(sh.OwnerID)
			logoURL := ""
			if ct != "" {
				logoURL = ShareLogoURL(sh.OwnerID, b.LogoVersion)
			}
			if b.BrandName != "" || b.BrandBio != "" || b.BrandURL != "" || ct != "" {
				branding = map[string]interface{}{
					"brand_name": b.BrandName, "brand_bio": b.BrandBio,
					"brand_url": b.BrandURL, "has_logo": ct != "", "logo_url": logoURL,
				}
			}
		}
	}
	out["sharer_branding"] = branding

	note := strings.TrimSpace(sh.AfterDownloadNote)
	if sh.AfterDownloadEnabled && note == "" && ub != nil {
		note = strings.TrimSpace(ub.AfterDownloadNote)
	}
	out["after_download"] = map[string]interface{}{
		"enabled": sh.AfterDownloadEnabled, "note": note,
	}
}

// settingOr reads one setting with a fallback.
func (s *Service) settingOr(ctx context.Context, key, def string) string {
	v, err := s.settings.Setting(ctx, key)
	if err != nil || v == "" {
		return def
	}
	return v
}

// UnlockCookieName is the scoped HttpOnly cookie set after a correct
// password (24h TTL).
func UnlockCookieName(token string) string { return "aether_share_" + token }

// Unlock verifies the share password and issues the unlock cookie value.
func (s *Service) Unlock(ctx context.Context, sh *Share, password string) (string, error) {
	if !sh.HasPassword {
		return "", apierr.BadRequest("bad_request", "this share is not password protected")
	}
	if strings.TrimSpace(password) == "" {
		return "", apierr.BadRequest("bad_request", "password is required")
	}
	if !auth.VerifyPassword(sh.PasswordHash, password) {
		return "", apierr.Unauthorized("invalid_password", "incorrect password")
	}
	cookieVal, err := newULID()
	if err != nil {
		return "", apierr.Internal(err)
	}
	s.live.IssueUnlock(cookieVal, sh.ID, UnlockTTLSecs)
	return cookieVal, nil
}

// CanAccessInternal reports whether user may use a recipient grant, and
// returns the share when allowed.
func (s *Service) recipientShare(ctx context.Context, user *authctx.User, shareID string) (*Share, *FileMeta, error) {
	sh, err := s.repo.GetByID(ctx, shareID)
	if err != nil {
		return nil, nil, apierr.Internal(err)
	}
	if sh == nil || !sh.IsActive {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	allowed := false
	if sh.TargetUserID != nil && *sh.TargetUserID == user.ID {
		allowed = true
	}
	if sh.TargetGroup != nil {
		groups, gerr := s.repo.userGroupIDs(ctx, user.ID)
		if gerr == nil {
			for _, g := range groups {
				if g == *sh.TargetGroup {
					allowed = true
					break
				}
			}
		}
	}
	if !allowed {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	if sh.Expired() {
		return nil, nil, apierr.New(410, "share_expired", "this share has expired")
	}
	meta, err := s.repo.GetFileMeta(ctx, sh.FileID)
	if err != nil {
		return nil, nil, apierr.Internal(err)
	}
	if meta == nil || meta.TrashedAt != nil {
		return nil, nil, apierr.NotFound("not_found", "share not found")
	}
	return sh, meta, nil
}

// SharedWithMeFiles lists what a recipient can browse/download.
func (s *Service) SharedWithMeFiles(ctx context.Context, user *authctx.User, shareID string) (map[string]interface{}, error) {
	sh, meta, err := s.recipientShare(ctx, user, shareID)
	if err != nil {
		return nil, err
	}
	out := map[string]interface{}{
		"share_id": sh.ID, "file_name": meta.Name, "is_folder": meta.IsFolder,
		"size_bytes": meta.SizeBytes, "mime_type": meta.MimeType,
		"permission": sh.Permission, "shared_by_name": sh.OwnerName,
		"active_downloads": s.live.ActiveDownloads(sh.ID),
	}
	items := make([]map[string]interface{}, 0, 8)
	if meta.IsFolder {
		children, cerr := s.repo.FolderChildren(ctx, meta.ID, meta.UserID)
		if cerr != nil {
			return nil, apierr.Internal(cerr)
		}
		for _, c := range children {
			items = append(items, map[string]interface{}{
				"id": c.ID, "name": c.Name, "size_bytes": c.SizeBytes,
				"mime_type": c.MimeType,
			})
		}
	} else {
		items = append(items, map[string]interface{}{
			"id": meta.ID, "name": meta.Name, "size_bytes": meta.SizeBytes,
			"mime_type": meta.MimeType,
		})
	}
	out["items"] = items
	return out, nil
}

// Recipients returns safe user/group autocomplete matches when internal
// sharing is allowed by the admin policy.
func (s *Service) Recipients(ctx context.Context, q string) (map[string]interface{}, error) {
	allow, err := s.settings.BoolSetting(ctx, store.KeySharingAllowInternal)
	if err == nil && !allow {
		return map[string]interface{}{"users": []interface{}{}, "groups": []interface{}{}}, nil
	}
	q = strings.TrimSpace(q)
	users := []RecipientUser{}
	groups := []RecipientGroup{}
	if q != "" {
		users, err = s.repo.SearchUsers(ctx, q)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		groups, err = s.repo.SearchGroups(ctx, q)
		if err != nil {
			return nil, apierr.Internal(err)
		}
	}
	return map[string]interface{}{"users": users, "groups": groups}, nil
}
