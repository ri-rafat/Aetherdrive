// WebDAV server (Phase 5B): a pure-Go virtual filesystem mapping
// /webdav/* onto the authenticated user's files tree. Mounted in main.go
// outside the SPA catch-all and the JSON BodyLimit middleware. Supported:
// OPTIONS, PROPFIND (Depth 0/1), GET, HEAD, PUT, MKCOL, DELETE (soft →
// Trash), MOVE, COPY. Everything else answers 405.
package webdav

import (
	"context"
	"io"
	"net/http"
	"strings"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// FilesAPI is the files-module surface the WebDAV handler uses (service
// symbols only — 00_AI_RULES.md §1).
type FilesAPI interface {
	GetFile(ctx context.Context, userID, id string) (*files.File, error)
	GetByPath(ctx context.Context, userID string, segs []string) (*files.File, error)
	ListChildren(ctx context.Context, userID string, parentID *string) ([]files.File, error)
	CreateFolder(ctx context.Context, user *authctx.User, in files.CreateFolderInput) (*files.File, error)
	FinalizeUploadedFile(ctx context.Context, user *authctx.User, p files.FinalizeParams) (*files.File, error)
	OverwriteExistingFile(ctx context.Context, user *authctx.User, p files.OverwriteParams) (*files.File, error)
	IngestUploadBody(ctx context.Context, user *authctx.User, filename string, body io.Reader, declared int64) (*files.IngestResult, error)
	RemoveBlobByKey(ctx context.Context, userID, storageKey string)
	ServeBlob(w http.ResponseWriter, req *http.Request, userID string, f *files.File) error
	Trash(ctx context.Context, user *authctx.User, id string) (int64, error)
	Patch(ctx context.Context, user *authctx.User, id string, in files.PatchInput) (*files.File, error)
	Copy(ctx context.Context, user *authctx.User, in files.CopyInput) ([]files.File, error)
}

// WebDAV method verbs (net/http defines no constants for these).
const (
	MethodPropfind = "PROPFIND"
	MethodMkcol    = "MKCOL"
	MethodMove     = "MOVE"
	MethodCopy     = "COPY"
)

// Handler is the /webdav root endpoint.
type Handler struct {
	auth  *CredAuth
	files FilesAPI
}

// NewHandler builds the WebDAV handler.
func NewHandler(auth Authenticator, filesSvc FilesAPI) *Handler {
	return &Handler{auth: NewCredAuth(auth), files: filesSvc}
}

// InvalidateCreds drops a user's cached Basic credentials immediately.
func (h *Handler) InvalidateCreds(userID string) { h.auth.InvalidateUser(userID) }

// ServeHTTP dispatches one WebDAV request.
func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("DAV", "1, 2")
	w.Header().Set("MS-Author-Via", "DAV")

	if req.URL.Path == "/webdav" {
		http.Redirect(w, req, "/webdav/", http.StatusMovedPermanently)
		return
	}
	user, ok := h.auth.Authenticate(w, req)
	if !ok {
		return
	}
	segs := pathSegments(req.URL.Path)

	switch req.Method {
	case http.MethodOptions:
		w.Header().Set("Allow", "OPTIONS, PROPFIND, GET, HEAD, PUT, MKCOL, DELETE, MOVE, COPY")
		w.WriteHeader(http.StatusOK)
	case MethodPropfind:
		h.propfind(w, req, user, segs)
	case http.MethodGet, http.MethodHead:
		h.get(w, req, user, segs)
	case http.MethodPut:
		h.put(w, req, user, segs)
	case MethodMkcol:
		h.mkcol(w, req, user, segs)
	case http.MethodDelete:
		h.delete(w, req, user, segs)
	case MethodMove, MethodCopy:
		h.moveCopy(w, req, user, segs)
	default:
		apierr.Write(w, apierr.New(http.StatusMethodNotAllowed, "not_allowed",
			req.Method+" is not supported by the AetherDrive WebDAV server"))
	}
}

// pathSegments splits the /webdav/... path into trimmed, non-empty parts.
func pathSegments(urlPath string) []string {
	trimmed := strings.TrimPrefix(urlPath, "/webdav/")
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

// resolve walks the path; parentOnly rejects a non-folder target.
func (h *Handler) resolve(ctx context.Context, user *authctx.User, segs []string) (*files.File, error) {
	if len(segs) == 0 {
		return nil, nil // the /webdav/ root collection
	}
	return h.files.GetByPath(ctx, user.ID, segs)
}

// childName is the last path segment (the resource name being addressed).
func childName(segs []string) string {
	if len(segs) == 0 {
		return ""
	}
	return segs[len(segs)-1]
}

// parentSegs is every segment except the last.
func parentSegs(segs []string) []string {
	if len(segs) <= 1 {
		return nil
	}
	return segs[:len(segs)-1]
}

// writeErr maps an apierr to its status (WebDAV has no JSON envelope
// contract — plain statuses + minimal bodies keep sync clients happy).
func writeErr(w http.ResponseWriter, err error) {
	ae := apierr.FromError(err)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.Error(w, ae.Message, ae.Status)
}
