// Versions HTTP handlers (Phase 5B): GET list, GET historical download,
// POST restore, DELETE one version, and POST raw-body version upload.
// Every route is composed behind RequireAuth in cmd/server/routes.go; the
// authenticated user scopes every query, so a user can never touch another
// user's archived versions.
package versions

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the /api/v1/files/{id}/versions* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the versions handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/v1/files/{id}/versions.
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.List(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// DownloadVersion handles GET /api/v1/files/{id}/versions/{versionId}/download.
func (h *Handler) DownloadVersion(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Download(req.Context(), w, req, user,
		req.PathValue("id"), req.PathValue("versionId")); err != nil {
		apierr.Write(w, err)
	}
}

// Restore handles POST /api/v1/files/{id}/versions/{versionId}/restore.
func (h *Handler) Restore(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	out, err := h.svc.Restore(req.Context(), user,
		req.PathValue("id"), req.PathValue("versionId"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, RestorePayload{Restored: out})
}

// DeleteVersion handles DELETE /api/v1/files/{id}/versions/{versionId}.
func (h *Handler) DeleteVersion(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.DeleteVersion(req.Context(), user,
		req.PathValue("id"), req.PathValue("versionId")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"deleted": true})
}

// UploadVersion handles POST /api/v1/files/{id}/versions with a raw
// application/octet-stream body: the incoming bytes replace the live file
// content, snapshotting the previous blob into file_versions first.
func (h *Handler) UploadVersion(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	f, err := h.svc.UploadNewVersion(req, user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, f)
}

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user
}
