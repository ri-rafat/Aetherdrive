// Files HTTP handlers, Phase 11B: streaming bulk ZIP download plus clean
// owner-scoped bulk action endpoints (trash / move / star) over mixed file
// and folder ids. All routes sit behind RequireAuth (authed).
package files

import (
	"log"
	"net/http"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// BulkDownload handles POST /api/v1/files/bulk/download — validates every
// requested id before streaming a zip.Store archive.
func (h *Handler) BulkDownload(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BulkZipInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	if err := h.svc.AcquireZipSlot(req.Context()); err != nil {
		apierr.Write(w, err)
		return
	}
	defer h.svc.ReleaseZipSlot()

	entries, err := h.svc.PrepareBulkZip(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	// Past this point the response is a raw ZIP stream; mid-stream errors
	// can only be logged (headers are already committed).
	if err := h.svc.StreamZip(req.Context(), w, user, entries, CleanArchiveName(in.ArchiveName)); err != nil {
		log.Printf("files: bulk zip stream aborted: %v", err)
	}
}

// BulkTrash handles POST /api/v1/files/bulk/trash.
func (h *Handler) BulkTrash(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BulkSelection
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.BulkTrash(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}

// BulkMove handles POST /api/v1/files/bulk/move.
func (h *Handler) BulkMove(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BulkMoveInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.BulkMove(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}

// BulkStar handles POST /api/v1/files/bulk/star.
func (h *Handler) BulkStar(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in BulkStarInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.BulkStar(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, result)
}
