// Notifications HTTP handlers: the authenticated inbox endpoints plus the
// admin broadcast composer. RequireAuth/RequireAdmin compose in routes.go.
package notifications

import (
	"net/http"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the /api/v1/notifications/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the notifications handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/v1/notifications.
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.List(req.Context(), user.ID)
	if err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	response.OK(w, payload)
}

// MarkRead handles POST /api/v1/notifications/{id}/read.
func (h *Handler) MarkRead(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.MarkRead(req.Context(), user.ID, req.PathValue("id")); err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	response.OK(w, map[string]bool{"read": true})
}

// MarkAllRead handles POST /api/v1/notifications/read-all.
func (h *Handler) MarkAllRead(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.MarkAllRead(req.Context(), user.ID); err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	response.OK(w, map[string]bool{"all_read": true})
}

// Delete handles DELETE /api/v1/notifications/{id}.
func (h *Handler) Delete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Delete(req.Context(), user.ID, req.PathValue("id")); err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	response.OK(w, map[string]bool{"deleted": true})
}

// BroadcastInput is the POST /admin/notifications/broadcast request body.
type BroadcastInput struct {
	Target   string `json:"target"`    // all | group | user
	TargetID string `json:"target_id"` // group id or user id
	Severity string `json:"severity"`  // info | warning | danger
	Title    string `json:"title"`
	Body     string `json:"body"`
}

// Broadcast handles POST /api/v1/admin/notifications/broadcast (admin only).
func (h *Handler) Broadcast(w http.ResponseWriter, req *http.Request) {
	var in BroadcastInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	in.Target = strings.ToLower(strings.TrimSpace(in.Target))
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	if in.Title == "" || in.Body == "" {
		apierr.Write(w, apierr.BadRequest("bad_request", "title and body are required"))
		return
	}
	if len(in.Title) > 120 || len(in.Body) > 1000 {
		apierr.Write(w, apierr.BadRequest("bad_request", "title must be ≤120 and body ≤1000 characters"))
		return
	}
	severity := strings.ToLower(strings.TrimSpace(in.Severity))
	if severity == "" {
		severity = "info"
	}
	if severity != "info" && severity != "warning" && severity != "danger" {
		apierr.Write(w, apierr.BadRequest("bad_request", "severity must be info, warning, or danger"))
		return
	}
	sent := h.svc.BroadcastAnnouncement(req.Context(), in.Target,
		strings.TrimSpace(in.TargetID), severity, in.Title, in.Body)
	if sent == 0 && in.Target != "" {
		apierr.Write(w, apierr.BadRequest("bad_request", "no active recipients for that target"))
		return
	}
	response.OK(w, map[string]interface{}{"sent": sent})
}

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAuth guarantees non-nil on protected routes
}
