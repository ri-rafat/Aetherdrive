// Admin HTTP handler, Phase 8C-2: create a 1-time password reset link.
package admin

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

// CreateResetLink handles POST /api/v1/admin/users/{id}/reset-link.
func (h *Handler) CreateResetLink(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	payload, err := h.svc.CreateResetLink(req.Context(), actor, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}
