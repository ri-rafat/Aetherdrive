// HTTP handler for the folders module.
package folders

import (
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves /api/v1/folders/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the folders handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// EnsureTree handles POST /api/v1/folders/ensure-tree.
func (h *Handler) EnsureTree(w http.ResponseWriter, req *http.Request) {
	user, _ := authctx.FromContext(req.Context())
	var in EnsureInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	out, err := h.svc.EnsureTree(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}
