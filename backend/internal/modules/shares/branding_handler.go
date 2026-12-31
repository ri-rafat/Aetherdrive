// branding_handler.go — HTTP handlers for Phase 9C user share branding:
// authenticated read/update/logo endpoints plus the public, unauthenticated
// logo stream (gated on the admin toggle with nosniff + short cache).
package shares

import (
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

var shareLogoUserRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// BrandingGet handles GET /api/v1/shares/branding.
func (h *Handler) BrandingGet(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	out, err := h.svc.GetBranding(req.Context(), user.ID)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}

// BrandingPatch handles PATCH /api/v1/shares/branding.
func (h *Handler) BrandingPatch(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BrandingInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	if err := h.svc.UpdateBranding(req.Context(), user.ID, in); err != nil {
		apierr.Write(w, err)
		return
	}
	out, err := h.svc.GetBranding(req.Context(), user.ID)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}

// BrandingLogoUpload handles POST /api/v1/shares/branding/logo (multipart "file").
func (h *Handler) BrandingLogoUpload(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if !h.svc.BrandingAllowed(req.Context()) {
		apierr.Write(w, apierr.Forbidden("user_branding_disabled",
			"share page branding is disabled by the administrator"))
		return
	}
	req.Body = http.MaxBytesReader(w, req.Body, MaxShareLogoBytes+64*1024)
	if err := req.ParseMultipartForm(MaxShareLogoBytes); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge, "too_large",
				"logo must be 1 MB or smaller"))
			return
		}
		apierr.Write(w, apierr.BadRequest("bad_request", "invalid multipart form"))
		return
	}
	file, _, err := req.FormFile("file")
	if err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "missing multipart field: file"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxShareLogoBytes+1))
	if err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "could not read uploaded file"))
		return
	}
	url, err := h.svc.UploadShareLogo(req.Context(), user.ID, data)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"has_logo": true, "logo_url": url})
}

// BrandingLogoDelete handles DELETE /api/v1/shares/branding/logo.
func (h *Handler) BrandingLogoDelete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.DeleteShareLogo(req.Context(), user.ID); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"has_logo": false, "logo_url": ""})
}

// PublicLogo handles GET /api/v1/public/share-logos/{userId} (no auth).
func (h *PublicHandler) PublicLogo(w http.ResponseWriter, req *http.Request) {
	userID := req.PathValue("userId")
	if !shareLogoUserRe.MatchString(userID) || !h.svc.BrandingAllowed(req.Context()) {
		response.Fail(w, http.StatusNotFound, "not_found", "logo not available")
		return
	}
	path, contentType := h.svc.FindUserLogo(userID)
	if path == "" {
		response.Fail(w, http.StatusNotFound, "not_found", "logo not available")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		response.Fail(w, http.StatusNotFound, "not_found", "logo not available")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
