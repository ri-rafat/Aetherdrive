// Files HTTP handlers — parse, call service, write envelope (00_AI_RULES
// §1). Every route is composed behind RequireAuth in cmd/server/routes.go;
// the authenticated user from authctx scopes every query, so a user can
// never reach another user's rows, blobs, or upload sessions.
package files

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the /api/v1/files/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the files handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/v1/files (explorer listing).
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	q := req.URL.Query()
	parentID, perr := optionalID(q.Get("parent_id"))
	if perr != nil {
		apierr.Write(w, perr)
		return
	}
	payload, err := h.svc.List(req.Context(), user, ListInput{
		ParentID: parentID,
		View:     q.Get("view"),
		Type:     q.Get("type"),
		Modified: q.Get("modified"),
		TagID:    q.Get("tag_id"),
		Q:        q.Get("q"),
		Sort:     q.Get("sort"),
		Order:    q.Get("order"),
		Limit:    atoiDefault(q.Get("limit"), 500),
		Offset:   atoiDefault(q.Get("offset"), 0),
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// Tree handles GET /api/v1/files/tree (sidebar folder tree).
func (h *Handler) Tree(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.Tree(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}

// CreateFolder handles POST /api/v1/files/folder.
func (h *Handler) CreateFolder(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in CreateFolderInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	f, err := h.svc.CreateFolder(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, f)
}

// CreateNote handles POST /api/v1/files/note (quick .md/.txt creation).
func (h *Handler) CreateNote(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in NoteInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	f, err := h.svc.CreateNote(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, f)
}

// Patch handles PATCH /api/v1/files/{id} (rename / star / move).
func (h *Handler) Patch(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in PatchInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	f, err := h.svc.Patch(req.Context(), user, req.PathValue("id"), in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, f)
}

// Copy handles POST /api/v1/files/copy.
func (h *Handler) Copy(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in CopyInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	out, err := h.svc.Copy(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"copied": out})
}

// Delete handles DELETE /api/v1/files/{id} — soft-delete to Trash by
// default; ?permanent=true hard-deletes blobs + rows and reclaims quota.
func (h *Handler) Delete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	id := req.PathValue("id")
	permanent := strings.EqualFold(req.URL.Query().Get("permanent"), "true")
	if permanent {
		reclaimed, err := h.svc.PermanentDelete(req.Context(), user, id)
		if err != nil {
			apierr.Write(w, err)
			return
		}
		response.OK(w, map[string]interface{}{"deleted": true, "reclaimed_bytes": reclaimed})
		return
	}
	n, err := h.svc.Trash(req.Context(), user, id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"trashed": true, "items": n})
}

// Restore handles POST /api/v1/files/{id}/restore.
func (h *Handler) Restore(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	f, err := h.svc.Restore(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, f)
}

// EmptyTrash handles DELETE /api/v1/files/trash/empty.
func (h *Handler) EmptyTrash(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	reclaimed, err := h.svc.EmptyTrash(req.Context(), user)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"emptied": true, "reclaimed_bytes": reclaimed})
}

// Bulk handles POST /api/v1/files/bulk.
func (h *Handler) Bulk(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BulkInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Bulk(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}

// Download handles GET /api/v1/files/{id}/download (Range-aware stream).
func (h *Handler) Download(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	inline := strings.EqualFold(req.URL.Query().Get("inline"), "1") ||
		strings.EqualFold(req.URL.Query().Get("inline"), "true")
	if err := h.svc.Download(w, req, user, req.PathValue("id"), inline); err != nil {
		apierr.Write(w, err)
	}
}

// DownloadZIP handles POST /api/v1/files/download-zip (streamed export).
func (h *Handler) DownloadZIP(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in struct {
		IDs []string `json:"ids"`
	}
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	if err := h.svc.AcquireZipSlot(req.Context()); err != nil {
		apierr.Write(w, err)
		return
	}
	defer h.svc.ReleaseZipSlot()

	entries, err := h.svc.PrepareZip(req.Context(), user, in.IDs)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	// Past this point the response is a raw ZIP stream; mid-stream errors
	// can only be logged (headers are already committed). Phase 7: pass
	// context so aborted downloads release FDs + semaphore immediately.
	if err := h.svc.StreamZip(req.Context(), w, user, entries, "aetherdrive-export.zip"); err != nil {
		log.Printf("files: zip stream aborted: %v", err)
	}
}

// --- helpers ---------------------------------------------------------------

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAuth guarantees non-nil on protected routes
}

func optionalID(s string) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "root" || strings.EqualFold(s, "null") {
		return nil, nil
	}
	return &s, nil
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
