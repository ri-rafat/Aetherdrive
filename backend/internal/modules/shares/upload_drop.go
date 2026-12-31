// upload_drop.go — File Drop: unauthenticated multipart upload into an
// upload_only shared folder. Lands in the OWNER's drive under the owner's
// quota, encrypted with AES-256-GCM when encryption_at_rest is on, and
// guarded by the live upload policies (max size, blocked extensions,
// Windows filename rules). Streams through a 64 KB buffer — zero RAM.
package shares

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/quota"
	"aetherdrive/internal/pkg/response"
	"aetherdrive/internal/pkg/store"
)

// maxDropNameLen matches the files module name budget.
const maxDropNameLen = 255

// Upload handles POST /api/v1/public/shares/{token}/upload.
func (h *PublicHandler) Upload(w http.ResponseWriter, req *http.Request) {
	sh, meta, err := h.svc.ResolvePublic(req.Context(), req.PathValue("token"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	if sh.Permission != "upload_only" || !meta.IsFolder {
		apierr.Write(w, apierr.Forbidden("not_a_file_drop", "this share does not accept uploads"))
		return
	}
	if sh.HasPassword && !h.svc.Unlocked(sh, cookieFromRequest(req)) {
		apierr.Write(w, ErrShareLocked)
		return
	}
	if err := h.svc.dropUpload(req.Context(), w, req, sh, meta); err != nil {
		apierr.Write(w, err)
	}
}

// dropUpload streams one multipart file into the owner's folder.
func (s *Service) dropUpload(ctx context.Context, w http.ResponseWriter, req *http.Request, sh *Share, folder *FileMeta) error {
	maxMB, _ := s.settingInt(ctx, store.KeyMaxFileSizeMB)
	var limit int64 = 8 << 30 // 8 GB hard ceiling when unlimited
	if maxMB > 0 {
		limit = int64(maxMB) << 20
	}
	req.Body = http.MaxBytesReader(w, req.Body, limit+(1<<20))

	if err := req.ParseMultipartForm(1 << 20); err != nil {
		if strings.Contains(err.Error(), "message too long") || strings.Contains(err.Error(), "request body too large") {
			return apierr.New(413, "file_too_large", "uploaded file exceeds the maximum allowed size")
		}
		return apierr.BadRequest("bad_request", "expected a multipart/form-data upload with field 'file'")
	}
	file, header, err := req.FormFile("file")
	if err != nil {
		return apierr.BadRequest("bad_request", "expected a multipart/form-data upload with field 'file'")
	}
	defer file.Close()

	name, err := s.validateDropName(ctx, header.Filename)
	if err != nil {
		return err
	}

	// HARD QUOTA on the owner — check before writing a single byte.
	used, quotaLimit, qerr := quota.UsedAndQuota(ctx, s.repo.Read, sh.OwnerID)
	if qerr != nil {
		return qerr
	}
	if header.Size > 0 && !quota.Fits(used, 0, header.Size, quotaLimit) {
		return quota.Exceeded()
	}

	// Stream straight to the encrypted (or plain) blob under a fresh ULID.
	id, err := newULID()
	if err != nil {
		return apierr.Internal(err)
	}
	if err := os.MkdirAll(filepath.Join(s.dataDir, "storage", "users", sh.OwnerID), 0o755); err != nil {
		return apierr.Internal(err)
	}
	blobPath := s.blobPath(sh.OwnerID, id)
	fh, err := os.OpenFile(blobPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return apierr.Internal(err)
	}

	encOn, _ := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest)
	var alg, wrapped, nonce, aad string
	if encOn && s.keys != nil {
		dek, prefix, wrappedDEK, merr := s.keys.GenerateFileMaterial()
		if merr != nil {
			fh.Close()
			_ = os.Remove(blobPath)
			return apierr.Internal(merr)
		}
		if _, werr := cryptostream.EncryptStreamToFile(fh, dek, prefix, id, file); werr != nil {
			fh.Close()
			_ = os.Remove(blobPath)
			return apierr.Internal(werr)
		}
		alg, wrapped = cryptostream.Algorithm, wrappedDEK
		nonce, aad = cryptostream.NoncePrefixToHex(prefix), id
	} else {
		if _, werr := io.Copy(fh, io.LimitReader(file, limit)); werr != nil {
			fh.Close()
			_ = os.Remove(blobPath)
			return apierr.Internal(werr)
		}
	}
	if cerr := fh.Close(); cerr != nil {
		_ = os.Remove(blobPath)
		return apierr.Internal(cerr)
	}

	owner := &authctx.User{ID: sh.OwnerID}
	f, err := s.files.FinalizeUploadedFile(ctx, owner, files.FinalizeParams{
		UserID: sh.OwnerID, ParentID: &folder.ID, Name: name,
		StorageKey: id, SizeBytes: header.Size, MimeType: files.GuessMime(name),
		EncAlg: alg, EncKeyWrapped: wrapped, EncNoncePrefix: nonce, EncAAD: aad,
	})
	if err != nil {
		_ = os.Remove(blobPath)
		return err
	}
	s.repo.LogEvent(ctx, sh.ID, "upload", f.Name, f.SizeBytes,
		middleware.ClientIP(req), req.UserAgent())
	// Phase 6A: tell the folder owner someone dropped a file in.
	if s.notify != nil {
		s.notify.NotifyUser(ctx, notifier.Entry{
			UserID: sh.OwnerID, Audience: "user", Category: "upload", Severity: "info",
			Title:     "New file drop upload",
			Body:      "\"" + f.Name + "\" was uploaded to your \"" + folder.Name + "\" file drop.",
			ActionURL: "/files?view=all",
		})
	}
	response.Created(w, map[string]interface{}{"uploaded": true, "name": f.Name, "size_bytes": f.SizeBytes})
	return nil
}

// validateDropName enforces the upload guardrails on a drop filename.
func (s *Service) validateDropName(ctx context.Context, raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > maxDropNameLen {
		return "", apierr.BadRequest("bad_request", "filename must be 1-255 bytes")
	}
	if name == "." || name == ".." || strings.Contains(name, "..") || strings.ContainsAny(name, `/\\`) {
		return "", apierr.BadRequest("bad_request", "filename must not contain path separators")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "", apierr.BadRequest("bad_request", "filename contains control characters")
		}
	}
	if files.ValidateWindowsName(name) != nil {
		if enforce, _ := s.settings.BoolSetting(ctx, store.KeyEnforceWindowsNames); enforce {
			return "", apierr.BadRequest("INVALID_FILENAME", "filename must be Windows-compatible")
		}
	}
	blocked, _ := s.settings.Setting(ctx, store.KeyBlockedExtensions)
	if blocked != "" {
		lower := strings.ToLower(name)
		for _, b := range strings.Split(blocked, ",") {
			b = strings.ToLower(strings.TrimSpace(b))
			if b != "" && strings.HasSuffix(lower, b) {
				return "", apierr.Forbidden("extension_blocked", "this file type is not allowed on this instance")
			}
		}
	}
	return name, nil
}
