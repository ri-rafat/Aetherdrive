// Admin HTTP handlers — parse, call service, write envelope. Every route
// is composed behind RequireAdmin+RequireAuth in cmd/server/routes.go.
package admin

import (
	"net/http"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the /api/v1/admin/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the admin handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Overview handles GET /api/v1/admin/overview.
func (h *Handler) Overview(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.Overview(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// ListUsers handles GET /api/v1/admin/users?status=&q=&limit=&offset=.
func (h *Handler) ListUsers(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	f := ListFilter{
		Status:  query.Get("status"),
		Query:   query.Get("q"),
		GroupID: query.Get("group_id"),
		Limit:   atoiDefault(query.Get("limit"), 50),
		Offset:  atoiDefault(query.Get("offset"), 0),
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	payload, err := h.svc.ListUsers(req.Context(), f)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// CreateUser handles POST /api/v1/admin/users.
func (h *Handler) CreateUser(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var in CreateUserInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	user, err := h.svc.CreateUser(req.Context(), actor, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, user)
}

// UpdateUser handles PATCH /api/v1/admin/users/{id}.
func (h *Handler) UpdateUser(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var in UpdateUserInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	user, err := h.svc.UpdateUser(req.Context(), actor, req.PathValue("id"), in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, user)
}

// ResetPassword handles POST /api/v1/admin/users/{id}/reset-password.
func (h *Handler) ResetPassword(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var body struct {
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, req, &body) {
		return
	}
	if err := h.svc.ResetPassword(req.Context(), actor, req.PathValue("id"), body.Password); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"reset": true})
}

// DeleteUser handles DELETE /api/v1/admin/users/{id}.
func (h *Handler) DeleteUser(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	if err := h.svc.DeleteUser(req.Context(), actor, req.PathValue("id")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"deleted": true})
}

// GetSettings handles GET /api/v1/admin/settings.
func (h *Handler) GetSettings(w http.ResponseWriter, req *http.Request) {
	settings, err := h.svc.GetSettings(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"settings": settings})
}

// UpdateSettings handles PATCH /api/v1/admin/settings.
func (h *Handler) UpdateSettings(w http.ResponseWriter, req *http.Request) {
	actor := mustUser(req)
	var in UpdateSettingsInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	settings, err := h.svc.UpdateSettings(req.Context(), actor, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"settings": settings})
}

// ListLogs handles GET /api/v1/admin/logs?limit=&offset=&user_id=&action=.
func (h *Handler) ListLogs(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	in := LogsInput{
		UserID: query.Get("user_id"),
		Action: query.Get("action"),
		Limit:  atoiDefault(query.Get("limit"), 50),
		Offset: atoiDefault(query.Get("offset"), 0),
	}
	payload, err := h.svc.Logs(req.Context(), in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// HealthChecks handles GET /api/v1/admin/health-checks.
func (h *Handler) HealthChecks(w http.ResponseWriter, req *http.Request) {
	secure := req.TLS != nil ||
		strings.EqualFold(req.Header.Get("X-Forwarded-Proto"), "https")
	payload, err := h.svc.HealthChecks(req.Context(), HealthChecksInput{Secure: secure})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// OnlineUsers handles GET /api/v1/admin/online-users (strictly admin).
func (h *Handler) OnlineUsers(w http.ResponseWriter, req *http.Request) {
	payload, err := h.svc.OnlineUsers(req.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// --- helpers ---------------------------------------------------------------

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAdmin guarantees a non-nil admin user
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
