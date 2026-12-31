// Uploads HTTP handlers. Chunk PUTs carry RAW bodies (never JSON): the
// body is hard-capped at the expected chunk size + 1024 bytes and streamed
// straight to the .part file at its offset — no RAM buffering.
package uploads

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// Handler serves the /api/v1/uploads/* endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the uploads handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Init handles POST /api/v1/uploads/init.
func (h *Handler) Init(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	var in InitInput
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.Init(req.Context(), user, in)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, result)
}

// Chunk handles PUT /api/v1/uploads/{id}/chunk/{index} — raw streamed body.
func (h *Handler) Chunk(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	id := req.PathValue("id")
	index, err := strconv.Atoi(req.PathValue("index"))
	if err != nil || index < 0 {
		apierr.Write(w, apierr.BadRequest("bad_request", "invalid chunk index"))
		return
	}

	sess, err := h.svc.getOwned(req.Context(), user.ID, id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	count := ChunkCount(sess.TotalSize, sess.ChunkSize)
	if index >= count {
		apierr.Write(w, apierr.BadRequest("bad_request", "chunk index out of range"))
		return
	}
	expected := ExpectedChunkSize(sess.TotalSize, sess.ChunkSize, index, count)

	// Hard cap: a malicious client can never flood more than the chunk.
	req.Body = http.MaxBytesReader(w, req.Body, expected+1024)
	n, err := h.svc.WriteChunk(req.Context(), user, id, index, req.Body)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge,
				"chunk_too_large", "chunk exceeds the declared chunk size"))
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "max bytes") ||
			strings.Contains(err.Error(), "chunk_too_large") {
			apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge,
				"chunk_too_large", "chunk exceeds the declared chunk size"))
			return
		}
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"chunk_index": index, "received_bytes": n})
}

// Status handles GET /api/v1/uploads/{id}/status (resume support).
func (h *Handler) Status(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	st, err := h.svc.Status(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, st)
}

// Complete handles POST /api/v1/uploads/{id}/complete.
func (h *Handler) Complete(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	f, err := h.svc.Complete(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, f)
}

// Abort handles DELETE /api/v1/uploads/{id}.
func (h *Handler) Abort(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.Abort(req.Context(), user, req.PathValue("id")); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"aborted": true})
}

func mustUser(req *http.Request) *authctx.User {
	user, _ := authctx.FromContext(req.Context())
	return user // RequireAuth guarantees non-nil on protected routes
}
