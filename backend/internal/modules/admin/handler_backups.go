// Admin HTTP handlers, Phase 6B: backups & maintenance endpoints. Every
// route is composed behind the RequireAdmin-gated adminOnly wrapper in
// cmd/server/routes.go, exactly like the rest of the admin surface.
package admin

import (
	"io"
	"net/http"
	"strconv"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

const backupCopyBuf = 32 * 1024

// ListBackups handles GET /api/v1/admin/backups.
func (h *Handler) ListBackups(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.BackupsStatus(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// CreateBackup handles POST /api/v1/admin/backups: an immediate gzipped
// SQLite snapshot plus retention pruning, audited to activity_logs.
func (h *Handler) CreateBackup(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	if _, _, err := h.svc.CreateSnapshot(req.Context()); err != nil {
		apierr.Write(w, err)
		return
	}
	h.svc.settings.LogActivity(req.Context(), actor.ID, "admin.backup_create", "", "")
	h.writeBackupsStatus(w, req)
}

// DownloadBackup streams a validated snapshot as an attachment. The regex
// guard in OpenSnapshot makes path traversal impossible.
func (h *Handler) DownloadBackup(w http.ResponseWriter, req *http.Request) {
	name := req.PathValue("filename")
	f, size, err := h.svc.OpenSnapshot(name)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	_, _ = io.CopyBuffer(w, f, make([]byte, backupCopyBuf))
}

// DeleteBackup handles DELETE /api/v1/admin/backups/{filename}.
func (h *Handler) DeleteBackup(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	name := req.PathValue("filename")
	if err := h.svc.DeleteSnapshot(name); err != nil {
		apierr.Write(w, err)
		return
	}
	h.svc.settings.LogActivity(req.Context(), actor.ID, "admin.backup_delete", name, "")
	response.OK(w, map[string]bool{"deleted": true})
}

// CleanTemp handles POST /api/v1/admin/maintenance/clean-temp.
func (h *Handler) CleanTemp(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	res, err := h.svc.CleanTempUploads(req.Context(), actor)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, res)
}

// RecalcQuotas handles POST /api/v1/admin/maintenance/recalculate-quotas.
func (h *Handler) RecalcQuotas(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	res, err := h.svc.RecalculateQuotas(req.Context(), actor)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, res)
}

func (h *Handler) writeBackupsStatus(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.BackupsStatus(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}
