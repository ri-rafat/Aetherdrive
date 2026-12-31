// Admin HTTP handlers for Phase 4C encryption at rest.
package admin

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

// EncryptionStatus handles GET /api/v1/admin/encryption/status.
func (h *Handler) EncryptionStatus(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.EncryptionStatus(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// MigrateLegacy handles POST /api/v1/admin/encryption/migrate-legacy.
func (h *Handler) MigrateLegacy(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	result, err := h.svc.TriggerLegacyMigration(req.Context(), actor)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}
