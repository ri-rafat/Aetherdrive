// Admin HTTP handlers for custom branding: public logo serving plus
// admin-only multipart upload and reset. Public GET serves the stored file
// with its exact Content-Type and a 5-minute public cache.
package admin

import (
	"errors"
	"io"
	"net/http"
	"os"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

// GetLogo handles GET /api/v1/branding/logo (public, no auth).
func (h *Handler) GetLogo(w http.ResponseWriter, req *http.Request) {
	path, contentType := h.svc.FindCustomLogo()
	if path == "" {
		response.Fail(w, http.StatusNotFound, "not_found", "no custom logo configured")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		response.Fail(w, http.StatusNotFound, "not_found", "no custom logo configured")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// UploadLogo handles POST /api/v1/admin/branding/logo (multipart field "file").
func (h *Handler) UploadLogo(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	req.Body = http.MaxBytesReader(w, req.Body, MaxLogoBytes+64*1024)
	if err := req.ParseMultipartForm(MaxLogoBytes); err != nil {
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
	data, err := io.ReadAll(io.LimitReader(file, MaxLogoBytes+1))
	if err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "could not read uploaded file"))
		return
	}
	if len(data) > MaxLogoBytes {
		apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge, "too_large",
			"logo must be 1 MB or smaller"))
		return
	}
	url, err := h.svc.UploadLogo(req.Context(), actor, "", data)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"has_custom_logo": true, "logo_url": url})
}

// DeleteLogo handles DELETE /api/v1/admin/branding/logo (reset to default).
func (h *Handler) DeleteLogo(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	if err := h.svc.DeleteLogo(req.Context(), actor); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"has_custom_logo": false, "logo_url": ""})
}
