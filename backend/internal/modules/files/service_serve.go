// Files service, blob serving (Phase 5B): the exported zero-RAM streaming
// path reused by the WebDAV GET/HEAD handler — decrypting ReadSeeker over
// the 64 KB block cache + http.ServeContent for Range/206 support.
package files

import (
	"net/http"
	"os"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/fsopt"
)

// fadviseThresholdBytes: files >= 4 MB get sequential read-ahead + cache drop.
const fadviseThresholdBytes = 4 * 1024 * 1024

// ServeBlob streams one file's decrypted plaintext into the response.
// The caller keeps no ownership of the blob handle.
func (s *Service) ServeBlob(w http.ResponseWriter, req *http.Request, userID string, f *File) error {
	if f.IsFolder {
		return apierr.BadRequest("bad_request", "cannot stream a folder")
	}
	blob, err := os.Open(s.blobPath(userID, f.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return apierr.NotFound("blob_missing", "stored file is missing from disk")
		}
		return apierr.Internal(err)
	}
	defer blob.Close()
	defer adviseStream(blob)()

	reader, rerr := s.openDecoder(blob, f)
	if rerr != nil {
		return apierr.New(500, "decryption_failed", "encrypted file failed integrity verification")
	}

	modTime := time.Now()
	if fi, statErr := blob.Stat(); statErr == nil {
		modTime = fi.ModTime()
	}
	contentType := f.MimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Accept-Ranges", "bytes")
	if f.SHA256 != "" {
		w.Header().Set("X-Content-SHA256", f.SHA256)
	}
	http.ServeContent(w, req, f.Name, modTime, reader)
	return nil
}

// adviseStream applies sequential read-ahead for files >= 4 MB and drops
// their cached pages when the returned cleanup runs (deferred).
func adviseStream(f *os.File) func() {
	if fi, err := f.Stat(); err == nil && fi.Size() >= fadviseThresholdBytes {
		fsopt.AdviseSequential(f)
		return func() { fsopt.AdviseDontNeed(f) }
	}
	return func() {}
}
