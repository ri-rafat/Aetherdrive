// Tags HTTP handlers — /api/v1/tags/* and the file-tag attachment routes
// under /api/v1/files/{id}/tags. All routes sit behind RequireAuth.
package tags

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the tags endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the tags handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/v1/tags.
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	tags, err := h.svc.List(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"tags": tags})
}

// Create handles POST /api/v1/tags.
func (h *Handler) Create(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in CreateTagInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	t, err := h.svc.CreateTag(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, t)
}

// Delete handles DELETE /api/v1/tags/{id}.
func (h *Handler) Delete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Delete(req.Context(), user, req.PathValue("id")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"deleted": true})
}

// AttachFile handles POST /api/v1/files/{id}/tags.
func (h *Handler) AttachFile(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in struct {
		TagID string `json:"tag_id"`
	}
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	if in.TagID == "" {
		apierr.Write(w, apierr.BadRequest("bad_request", "tag_id is required"))
		return
	}
	if err := h.svc.Attach(req.Context(), user, req.PathValue("id"), in.TagID); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"tagged": true})
}

// DetachFile handles DELETE /api/v1/files/{id}/tags/{tagId}.
func (h *Handler) DetachFile(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Detach(req.Context(), user, req.PathValue("id"), req.PathValue("tagId")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"untagged": true})
}

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAuth guarantees non-nil on protected routes
}
