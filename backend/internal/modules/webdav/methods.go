// WebDAV resource methods (Phase 5B): GET/HEAD streaming, PUT with
// automatic version snapshots on overwrite, MKCOL, soft DELETE (Trash),
// MOVE (with circular-move guard via the files service), and COPY.
package webdav

import (
	"net/http"
	"net/url"
	"path"
	"strings"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// get handles GET + HEAD: zero-RAM decrypted stream (Range-aware).
func (h *Handler) get(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	target, err := h.resolve(req.Context(), user, segs)
	if err != nil {
		writeErr(w, err)
		return
	}
	if target == nil {
		apierr.Write(w, apierr.NotFound("not_found", "resource not found"))
		return
	}
	if target.IsFolder {
		// Depth-0 PROPFIND-style bodies are not served; folders are collections.
		w.Header().Set("DAV", "1, 2")
		http.Error(w, "folder", http.StatusMethodNotAllowed)
		return
	}
	if err := h.files.ServeBlob(w, req, user.ID, target); err != nil {
		writeErr(w, err)
	}
}

// put streams the request body into the user's tree. Overwriting an
// existing file snapshots the previous blob into file_versions first
// (retention > 0) — FinalizeUploadedFile owns that decision.
func (h *Handler) put(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	if len(segs) == 0 {
		http.Error(w, "cannot PUT to the collection root", http.StatusMethodNotAllowed)
		return
	}
	parent, err := h.resolve(req.Context(), user, parentSegs(segs))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(parentSegs(segs)) > 0 && (parent == nil || !parent.IsFolder) {
		apierr.Write(w, apierr.New(http.StatusConflict, "parent_missing", "target folder does not exist"))
		return
	}
	name := childName(segs)
	existing, err := h.resolve(req.Context(), user, segs)
	if err != nil {
		writeErr(w, err)
		return
	}
	if existing != nil && existing.IsFolder {
		http.Error(w, "cannot overwrite a collection", http.StatusMethodNotAllowed)
		return
	}

	ingest, err := h.files.IngestUploadBody(req.Context(), user, name, req.Body, req.ContentLength)
	if err != nil {
		writeErr(w, err)
		return
	}
	source := "webdav"
	out, err := h.files.FinalizeUploadedFile(req.Context(), user, files.FinalizeParams{
		UserID: user.ID, ParentID: parentIDOf(parent), Name: name,
		StorageKey: ingest.StorageKey, SizeBytes: ingest.SizeBytes,
		SHA256: ingest.SHA256, MimeType: ingest.MimeType,
		EncAlg: ingest.EncAlg, EncKeyWrapped: ingest.EncKeyWrapped,
		EncNoncePrefix: ingest.EncNoncePrefix, EncAAD: ingest.EncAAD,
		Source: source,
	})
	if err != nil {
		h.files.RemoveBlobByKey(req.Context(), user.ID, ingest.StorageKey)
		writeErr(w, err)
		return
	}
	if existing == nil {
		w.WriteHeader(http.StatusCreated)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	_ = out
}

func parentIDOf(f *files.File) *string {
	if f == nil {
		return nil
	}
	id := f.ID
	return &id
}

// mkcol creates a folder (409 when the parent is missing, 405 on collision).
func (h *Handler) mkcol(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	if len(segs) == 0 {
		http.Error(w, "cannot MKCOL the collection root", http.StatusMethodNotAllowed)
		return
	}
	parent, err := h.resolve(req.Context(), user, parentSegs(segs))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(parentSegs(segs)) > 0 && (parent == nil || !parent.IsFolder) {
		apierr.Write(w, apierr.New(http.StatusConflict, "parent_missing", "target folder does not exist"))
		return
	}
	if _, err := h.files.CreateFolder(req.Context(), user, files.CreateFolderInput{
		ParentID: parentIDOf(parent), Name: childName(segs),
	}); err != nil {
		switch e := apierr.FromError(err); e.Code {
		case "already_exists":
			http.Error(w, "collection already exists", http.StatusMethodNotAllowed)
		default:
			writeErr(w, err)
		}
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// delete soft-deletes to Trash so desktop sync accidents stay recoverable.
func (h *Handler) delete(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	target, err := h.resolve(req.Context(), user, segs)
	if err != nil {
		writeErr(w, err)
		return
	}
	if target == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if _, err := h.files.Trash(req.Context(), user, target.ID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// moveCopy handles MOVE + COPY via the Destination header.
func (h *Handler) moveCopy(w http.ResponseWriter, req *http.Request, user *authctx.User, segs []string) {
	target, err := h.resolve(req.Context(), user, segs)
	if err != nil {
		writeErr(w, err)
		return
	}
	if target == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	destSegs, derr := destinationSegs(req)
	if derr != nil {
		writeErr(w, derr)
		return
	}
	destParent, err := h.resolve(req.Context(), user, parentSegs(destSegs))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(parentSegs(destSegs)) > 0 && (destParent == nil || !destParent.IsFolder) {
		apierr.Write(w, apierr.New(http.StatusConflict, "parent_missing", "destination folder does not exist"))
		return
	}
	destName := childName(destSegs)

	if req.Method == MethodCopy {
		if _, err := h.files.Copy(req.Context(), user, files.CopyInput{
			IDs: []string{target.ID}, ParentID: &files.MoveTarget{Set: true, ID: parentIDOf(destParent)},
		}); err != nil {
			writeErr(w, err)
			return
		}
		// Rename the fresh copy to the destination name when different.
		if !strings.EqualFold(destName, target.Name) {
			copies, _ := h.files.ListChildren(req.Context(), user.ID, parentIDOf(destParent))
			for _, c := range copies {
				if c.Name == destName {
					name := destName
					if _, perr := h.files.Patch(req.Context(), user, c.ID, files.PatchInput{Name: &name}); perr == nil {
						break
					}
				}
			}
		}
		w.WriteHeader(http.StatusCreated)
		return
	}

	// MOVE: rename (and re-parent) through the files service — its Patch
	// carries the circular-move guard and collision checks.
	name := destName
	move := files.PatchInput{ParentID: &files.MoveTarget{Set: true, ID: parentIDOf(destParent)}}
	if !strings.EqualFold(destName, target.Name) {
		move.Name = &name
	}
	if _, err := h.files.Patch(req.Context(), user, target.ID, move); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// destinationSegs parses the Destination header into path segments.
func destinationSegs(req *http.Request) ([]string, error) {
	dest := strings.TrimSpace(req.Header.Get("Destination"))
	if dest == "" {
		return nil, apierr.BadRequest("bad_request", "Destination header is required")
	}
	if u, err := url.Parse(dest); err == nil && u.Path != "" {
		dest = u.Path
	}
	dest = strings.TrimPrefix(dest, "/webdav/")
	dest = path.Clean("/" + strings.Trim(dest, "/"))
	if dest == "/" {
		return nil, apierr.BadRequest("bad_request", "invalid Destination")
	}
	return strings.Split(strings.Trim(dest, "/"), "/"), nil
}
