// branding.go — Phase 9C per-user public-share branding: validated
// persistence of the brand name/bio/link, atomic magic-byte-checked logo
// storage (PNG/JPG/WebP only — NO SVG), and the default after-download note.
// Every field is validated here; handlers only decode/route.
package shares

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/store"
)

// MaxShareLogoBytes is the hard limit for a user share logo (1 MB).
const MaxShareLogoBytes = 1 << 20

type shareLogoFormat struct{ ext, contentType string }

// Supported share logo formats (SVG deliberately excluded to kill XSS risk).
var shareLogoFormats = []shareLogoFormat{
	{".png", "image/png"},
	{".webp", "image/webp"},
	{".jpg", "image/jpeg"},
}

// BrandingPayload is the GET /shares/branding response.
type BrandingPayload struct {
	AllowedByAdmin       bool   `json:"allowed_by_admin"`
	BrandName            string `json:"brand_name"`
	BrandBio             string `json:"brand_bio"`
	BrandURL             string `json:"brand_url"`
	HasLogo              bool   `json:"has_logo"`
	LogoURL              string `json:"logo_url"`
	AfterDownloadEnabled bool   `json:"after_download_enabled"`
	AfterDownloadNote    string `json:"after_download_note"`
}

// BrandingInput is the PATCH /shares/branding body (nil = unchanged).
type BrandingInput struct {
	BrandName            *string `json:"brand_name"`
	BrandBio             *string `json:"brand_bio"`
	BrandURL             *string `json:"brand_url"`
	AfterDownloadEnabled *bool   `json:"after_download_enabled"`
	AfterDownloadNote    *string `json:"after_download_note"`
}

func (s *Service) shareLogoDir() string { return filepath.Join(s.dataDir, "share_logos") }

// BrandingAllowed reports whether the admin permits user share branding.
func (s *Service) BrandingAllowed(ctx context.Context) bool {
	ok, err := s.settings.BoolSetting(ctx, store.KeySharingAllowUserBranding)
	return err == nil && ok
}

// ShareLogoURL builds the public cache-busted logo URL for a version stamp.
func ShareLogoURL(userID, version string) string {
	if version == "" {
		return ""
	}
	return "/api/v1/public/share-logos/" + userID + "?v=" + version
}

// detectShareLogo validates PNG/WebP/JPEG magic bytes.
func detectShareLogo(data []byte) (shareLogoFormat, bool) {
	if len(data) == 0 {
		return shareLogoFormat{}, false
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return shareLogoFormats[0], true
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return shareLogoFormats[1], true
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return shareLogoFormats[2], true
	}
	return shareLogoFormat{}, false
}

// FindUserLogo returns the stored logo path + Content-Type, or empty strings.
func (s *Service) FindUserLogo(userID string) (string, string) {
	for _, f := range shareLogoFormats {
		p := filepath.Join(s.shareLogoDir(), userID+f.ext)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
			return p, f.contentType
		}
	}
	return "", ""
}

// GetBranding returns the caller's current share branding state.
func (s *Service) GetBranding(ctx context.Context, userID string) (*BrandingPayload, error) {
	b, err := s.repo.GetUserBranding(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	_, ct := s.FindUserLogo(userID)
	return &BrandingPayload{
		AllowedByAdmin:       s.BrandingAllowed(ctx),
		BrandName:            b.BrandName,
		BrandBio:             b.BrandBio,
		BrandURL:             b.BrandURL,
		HasLogo:              ct != "",
		LogoURL:              ShareLogoURL(userID, b.LogoVersion),
		AfterDownloadEnabled: b.AfterDownloadEnabled,
		AfterDownloadNote:    b.AfterDownloadNote,
	}, nil
}

// UpdateBranding validates and persists the caller's share branding.
func (s *Service) UpdateBranding(ctx context.Context, userID string, in BrandingInput) error {
	touchedBrand := in.BrandName != nil || in.BrandBio != nil || in.BrandURL != nil
	if touchedBrand && !s.BrandingAllowed(ctx) {
		return apierr.Forbidden("user_branding_disabled", "share page branding is disabled by the administrator")
	}
	sets := make([]string, 0, 5)
	args := make([]interface{}, 0, 5)
	if in.BrandName != nil {
		v := strings.TrimSpace(*in.BrandName)
		if len([]rune(v)) > 80 {
			return apierr.BadRequest("bad_request", "brand name must be 80 characters or fewer")
		}
		sets, args = append(sets, "share_brand_name = ?"), append(args, v)
	}
	if in.BrandBio != nil {
		v := strings.TrimSpace(*in.BrandBio)
		if len([]rune(v)) > 180 {
			return apierr.BadRequest("bad_request", "brand bio must be 180 characters or fewer")
		}
		sets, args = append(sets, "share_brand_bio = ?"), append(args, v)
	}
	if in.BrandURL != nil {
		v := strings.TrimSpace(*in.BrandURL)
		if v != "" {
			lower := strings.ToLower(v)
			if (len(v) > 200) || !(strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")) {
				return apierr.BadRequest("invalid_url", "website link must start with http:// or https:// (max 200 chars)")
			}
		}
		sets, args = append(sets, "share_brand_url = ?"), append(args, v)
	}
	if in.AfterDownloadEnabled != nil {
		sets = append(sets, "share_after_download_enabled = ?")
		args = append(args, b2i(*in.AfterDownloadEnabled))
	}
	if in.AfterDownloadNote != nil {
		v := strings.TrimSpace(*in.AfterDownloadNote)
		if len([]rune(v)) > 500 {
			return apierr.BadRequest("bad_request", "after-download note must be 500 characters or fewer")
		}
		sets, args = append(sets, "share_after_download_note = ?"), append(args, v)
	}
	if err := s.repo.UpdateUserBranding(ctx, userID, sets, args...); err != nil {
		return apierr.Internal(err)
	}
	return nil
}

// UploadShareLogo validates, stores atomically, and bumps the logo version.
func (s *Service) UploadShareLogo(ctx context.Context, userID string, data []byte) (string, error) {
	if !s.BrandingAllowed(ctx) {
		return "", apierr.Forbidden("user_branding_disabled", "share page branding is disabled by the administrator")
	}
	if len(data) == 0 {
		return "", apierr.BadRequest("bad_request", "logo file is empty")
	}
	if len(data) > MaxShareLogoBytes {
		return "", apierr.New(http.StatusRequestEntityTooLarge, "too_large", "logo must be 1 MB or smaller")
	}
	format, ok := detectShareLogo(data)
	if !ok {
		return "", apierr.BadRequest("bad_request", "logo must be a valid PNG, WebP, or JPEG image")
	}
	dir := s.shareLogoDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", apierr.Internal(err)
	}
	stamp := strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	tmp := filepath.Join(dir, ".upload-"+userID+"-"+stamp+format.ext)
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		return "", apierr.Internal(err)
	}
	for _, f := range shareLogoFormats {
		if f.ext != format.ext {
			_ = os.Remove(filepath.Join(dir, userID+f.ext))
		}
	}
	if err := os.Rename(tmp, filepath.Join(dir, userID+format.ext)); err != nil {
		_ = os.Remove(tmp)
		return "", apierr.Internal(err)
	}
	if err := s.repo.UpdateUserBranding(ctx, userID,
		[]string{"share_logo_version = ?"}, stamp); err != nil {
		return "", apierr.Internal(err)
	}
	return ShareLogoURL(userID, stamp), nil
}

// DeleteShareLogo removes any stored logo and clears the version stamp.
func (s *Service) DeleteShareLogo(ctx context.Context, userID string) error {
	dir := s.shareLogoDir()
	for _, f := range shareLogoFormats {
		if err := os.Remove(filepath.Join(dir, userID+f.ext)); err != nil && !os.IsNotExist(err) {
			return apierr.Internal(err)
		}
	}
	if err := s.repo.UpdateUserBranding(ctx, userID,
		[]string{"share_logo_version = ''"}); err != nil {
		return apierr.Internal(err)
	}
	return nil
}
