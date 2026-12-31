// handler.go — authenticated /api/v1/shares/* handlers. Every route is
// composed behind RequireAuth in cmd/server/routes.go; the authenticated
// user from authctx scopes every query, so owners only ever touch their
// own shares and recipients only see grants made to them.
package shares

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the shares endpoints.
type Handler struct{ svc *Service }

// NewHandler creates the shares handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user
}

// List handles GET /api/v1/shares?scope=by_link|by_me|with_me&file_id=...
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	q := req.URL.Query()
	list, err := h.svc.List(req.Context(), user, q.Get("scope"), q.Get("file_id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"shares": list})
}

// Create handles POST /api/v1/shares.
func (h *Handler) Create(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in CreateInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	sh, err := h.svc.Create(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, sh)
}

// Patch handles PATCH /api/v1/shares/{id}.
func (h *Handler) Patch(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in PatchInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	sh, err := h.svc.Patch(req.Context(), user, req.PathValue("id"), in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, sh)
}

// Delete handles DELETE /api/v1/shares/{id} (immediate revocation).
func (h *Handler) Delete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Revoke(req.Context(), user, req.PathValue("id")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"revoked": true})
}

// Analytics handles GET /api/v1/shares/{id}/analytics.
func (h *Handler) Analytics(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.Analytics(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// Recipients handles GET /api/v1/shares/recipients?q=...
func (h *Handler) Recipients(w http.ResponseWriter, req *http.Request) {
	out, err := h.svc.Recipients(req.Context(), req.URL.Query().Get("q"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}

// SharedWithMeFiles handles GET /api/v1/shares/shared-with-me/{shareId}/files
func (h *Handler) SharedWithMeFiles(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	out, err := h.svc.SharedWithMeFiles(req.Context(), user, req.PathValue("shareId"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}

// SharedWithMeDownload handles
// GET /api/v1/shares/shared-with-me/{shareId}/download?file_id=...
func (h *Handler) SharedWithMeDownload(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	err := h.svc.serveInternalDownload(req.Context(), w, req, user,
		req.PathValue("shareId"), req.URL.Query().Get("file_id"))
	if err != nil {
		apierr.Write(w, err)
	}
}
