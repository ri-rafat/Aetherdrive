// Files service, streaming delivery: Range-aware single-file download via
// http.ServeContent (video seeking, resumable transfers — zero RAM). ZIP
// export lives in zip.go / bulk_zip.go (zip.Store, zero temp disk).
package files

import (
	"net/http"
	"os"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// Download streams one file to the client. ?inline=1 serves it for browser
// preview (img/video/audio/iframe); the default forces a download.
func (s *Service) Download(w http.ResponseWriter, req *http.Request, user *authctx.User, id string, inline bool) error {
	f, err := s.mustGet(req.Context(), user.ID, id)
	if err != nil {
		return err
	}
	if f.IsFolder {
		return apierr.BadRequest("bad_request", "folders are downloaded as ZIP — use the ZIP export")
	}
	if f.TrashedAt != nil {
		return apierr.Conflict("already_trashed", "item is in the trash — restore it first")
	}
	blob, err := os.Open(s.blobPath(user.ID, f.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return apierr.NotFound("blob_missing", "stored file is missing from disk")
		}
		return apierr.Internal(err)
	}
	defer blob.Close()
	defer adviseStream(blob)()

	// Encrypted blobs decrypt on demand through a 64 KB block ReadSeeker;
	// legacy plaintext blobs serve straight from the file handle.
	reader, rerr := s.openDecoder(blob, f)
	if rerr != nil {
		return apierr.New(500, "decryption_failed", "encrypted file failed integrity verification")
	}

	fi, statErr := blob.Stat()
	modTime := time.Now()
	if statErr == nil {
		modTime = fi.ModTime()
	}

	contentType := f.MimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	isInline := inline && !isExecutableType(contentType, f.Name)
	disposition := "attachment"
	if isInline {
		disposition = "inline"
	} else if inline {
		// Stored-XSS defense: HTML/SVG/JS can never render inline under the
		// AetherDrive origin — force download + locked-down CSP sandbox.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	}
	w.Header().Set("Content-Disposition", contentDisposition(disposition, f.Name))
	w.Header().Set("Accept-Ranges", "bytes")
	applyPrivateCacheHeaders(w, f)
	if f.SHA256 != "" {
		w.Header().Set("X-Content-SHA256", f.SHA256)
	}

	// ServeContent handles Range/206, If-*, and streams through its own
	// bounded buffer — the file body never lands in a large heap
	// allocation (00_AI_RULES.md §3).
	http.ServeContent(w, req, f.Name, modTime, reader)
	return nil
}

// isExecutableType + contentDisposition live in download_headers.go.
