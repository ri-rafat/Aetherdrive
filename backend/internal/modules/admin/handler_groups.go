// Admin HTTP handlers for groups + disconnect (Phase 4B).
package admin

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// ListGroups handles GET /api/v1/admin/groups.
func (h *Handler) ListGroups(w http.ResponseWriter, req *http.Request) {
	groups, err := h.svc.ListGroups(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"groups": groups})
}

// CreateGroup handles POST /api/v1/admin/groups.
func (h *Handler) CreateGroup(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var in CreateGroupInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	group, err := h.svc.CreateGroup(req.Context(), actor, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, group)
}

// DeleteGroup handles DELETE /api/v1/admin/groups/{id}.
func (h *Handler) DeleteGroup(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	if err := h.svc.DeleteGroup(req.Context(), actor, req.PathValue("id")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"deleted": true})
}

// DisconnectUser handles POST /api/v1/admin/users/{id}/disconnect.
func (h *Handler) DisconnectUser(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	n, err := h.svc.DisconnectUser(req.Context(), actor, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]int{"revoked_count": n})
}

// TestSMTP handles POST /api/v1/admin/smtp/test.
func (h *Handler) TestSMTP(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var body struct {
		ToEmail string `json:"to_email"`
	}
	if !httpx.DecodeJSON(w, req, &body) {
		return
	}
	if err := h.svc.TestSMTP(req.Context(), actor, body.ToEmail); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"ok": true})
}
