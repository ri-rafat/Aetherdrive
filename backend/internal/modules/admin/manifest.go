// Phase 11C: dynamic PWA Web App Manifest. Uses the live site_name and
// default_accent_hex so "Add to Home Screen" matches the instance identity.
package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"aetherdrive/internal/pkg/store"
)

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

type manifestPayload struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description,omitempty"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	Orientation     string         `json:"orientation"`
	BackgroundColor string         `json:"background_color"`
	ThemeColor      string         `json:"theme_color"`
	Icons           []manifestIcon `json:"icons"`
}

// Manifest handles GET /manifest.webmanifest.
func (h *Handler) Manifest(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	siteName, _ := h.svc.settings.Setting(ctx, store.KeySiteName)
	siteName = strings.TrimSpace(siteName)
	if siteName == "" {
		siteName = "AetherDrive"
	}
	accent, _ := h.svc.settings.Setting(ctx, store.KeyDefaultAccentHex)
	if !hexColorRe.MatchString(accent) {
		accent = "#0D9488"
	}
	tagline, _ := h.svc.settings.Setting(ctx, store.KeySiteTagline)
	short := siteName
	if utf8.RuneCountInString(short) > 12 {
		short = string([]rune(short)[:12])
	}
	payload := manifestPayload{
		Name: siteName, ShortName: short, Description: tagline,
		StartURL: "/files", Scope: "/", Display: "standalone", Orientation: "any",
		BackgroundColor: "#0a2423", ThemeColor: strings.ToUpper(accent),
		Icons: []manifestIcon{
			{Src: "/pwa-icon.svg", Sizes: "any", Type: "image/svg+xml", Purpose: "any"},
			{Src: "/pwa-icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any maskable"},
			{Src: "/pwa-icon-512.png", Sizes: "512x512", Type: "image/png", Purpose: "any maskable"},
		},
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}

// PWAIcon serves a generated PNG app icon at the requested pixel size
// (192, 512, or 180 for apple-touch-icon), tinted with the live accent.
func (h *Handler) PWAIcon(size int) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		accent, _ := h.svc.settings.Setting(req.Context(), store.KeyDefaultAccentHex)
		if !hexColorRe.MatchString(accent) {
			accent = "#0D9488"
		}
		png := pwaIconPNG(size, accent)
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(png)
	}
}
