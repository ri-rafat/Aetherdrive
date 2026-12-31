// Admin service, custom branding logo storage. Files live at
// data/branding/logo.<ext> (png | svg | webp | jpg), max 1 MB, validated by
// magic bytes (and a conservative safe-SVG check). Uploads are atomic
// (temp file + rename) and stamp the logo_version setting used for
// cache-busting by GET /api/v1/auth/status.
package admin

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

// MaxLogoBytes is the hard limit for an uploaded custom logo (1 MB).
const MaxLogoBytes = 1 << 20

type logoFormat struct {
	ext         string
	contentType string
}

// Supported logo formats, in lookup order.
var logoFormats = []logoFormat{
	{ext: ".png", contentType: "image/png"},
	{ext: ".webp", contentType: "image/webp"},
	{ext: ".jpg", contentType: "image/jpeg"},
	{ext: ".svg", contentType: "image/svg+xml"},
}

var svgEventAttr = regexp.MustCompile(`\son[a-z]+\s*=`)

func (s *Service) brandingDir() string {
	return filepath.Join(s.dataDir, "branding")
}

// FindCustomLogo returns the stored logo path + exact Content-Type, or
// empty strings when no custom logo exists.
func (s *Service) FindCustomLogo() (string, string) {
	for _, f := range logoFormats {
		p := filepath.Join(s.brandingDir(), "logo"+f.ext)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
			return p, f.contentType
		}
	}
	return "", ""
}

// LogoURL builds the public cache-busted logo URL for a version stamp.
func LogoURL(version string) string {
	if version == "" {
		return ""
	}
	return "/api/v1/branding/logo?v=" + version
}

// detectLogo validates magic bytes / SVG text and picks the stored extension.
func detectLogo(data []byte) (logoFormat, bool) {
	if len(data) == 0 {
		return logoFormat{}, false
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return logoFormats[0], true
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return logoFormats[1], true
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return logoFormats[2], true
	}
	trimmed := bytes.TrimSpace(data)
	lower := strings.ToLower(string(trimmed))
	if (strings.HasPrefix(lower, "<svg") ||
		(strings.HasPrefix(lower, "<?xml") && strings.Contains(lower, "<svg"))) && safeSVG(lower) {
		return logoFormats[3], true
	}
	return logoFormat{}, false
}

// safeSVG rejects scripts, event handlers, entities and foreign objects.
func safeSVG(lower string) bool {
	forbidden := []string{
		"<script", "javascript:", "<foreignobject", "<!entity",
		"<iframe", "<object", "<embed", "data:text/html",
	}
	for _, bad := range forbidden {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return !svgEventAttr.MatchString(lower)
}

// UploadLogo validates, stores atomically, and bumps logo_version.
func (s *Service) UploadLogo(
	ctx context.Context, actor *authctx.User, filename string, data []byte,
) (string, error) {
	_ = filename
	if len(data) == 0 {
		return "", apierr.BadRequest("bad_request", "logo file is empty")
	}
	if len(data) > MaxLogoBytes {
		return "", apierr.New(http.StatusRequestEntityTooLarge, "too_large", "logo must be 1 MB or smaller")
	}
	format, ok := detectLogo(data)
	if !ok {
		return "", apierr.BadRequest("bad_request", "logo must be a valid PNG, SVG, WebP, or JPEG image")
	}
	dir := s.brandingDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", apierr.Internal(err)
	}
	stamp := strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	tmp := filepath.Join(dir, ".upload-"+stamp+format.ext)
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return "", apierr.Internal(err)
	}
	for _, f := range logoFormats {
		if f.ext != format.ext {
			_ = os.Remove(filepath.Join(dir, "logo"+f.ext))
		}
	}
	dst := filepath.Join(dir, "logo"+format.ext)
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", apierr.Internal(err)
	}
	version := strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	if err := s.settings.SetSetting(ctx, store.KeyLogoVersion, version); err != nil {
		return "", apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.branding_logo_update", format.ext, "")
	return LogoURL(version), nil
}

// DeleteLogo removes any stored custom logo and clears logo_version.
func (s *Service) DeleteLogo(ctx context.Context, actor *authctx.User) error {
	dir := s.brandingDir()
	for _, f := range logoFormats {
		if err := os.Remove(filepath.Join(dir, "logo"+f.ext)); err != nil && !os.IsNotExist(err) {
			return apierr.Internal(err)
		}
	}
	if err := s.settings.SetSetting(ctx, store.KeyLogoVersion, ""); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.branding_logo_reset", "", "")
	return nil
}
