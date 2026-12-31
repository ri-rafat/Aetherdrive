// versions/download.go — historical version streaming: the zero-RAM
// decrypting ReadSeeker + Range-aware http.ServeContent download, and the
// blob copy helper used by the restore flow. Split from service.go to keep
// every module file focused and within the 300-line budget.
package versions

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
)

// Download streams one archived version's plaintext (zero-RAM ReadSeeker +
// http.ServeContent, Range-aware).
func (s *Service) Download(ctx context.Context, w http.ResponseWriter, req *http.Request, user *authctx.User, fileID, versionID string) error {
	f, err := s.fileSvc.GetFile(ctx, user.ID, fileID)
	if err != nil {
		return err
	}
	v, err := s.repo.Get(ctx, user.ID, versionID)
	if err != nil {
		return apierr.Internal(err)
	}
	if v == nil || v.FileID != f.ID {
		return apierr.NotFound("version_not_found", "no such archived version")
	}
	blob, err := os.Open(s.blobPath(user.ID, v.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return apierr.NotFound("blob_missing", "stored version is missing from disk")
		}
		return apierr.Internal(err)
	}
	defer blob.Close()
	reader, err := s.decryptReadSeeker(blob, v)
	if err != nil {
		return apierr.New(500, "decryption_failed", "encrypted version failed integrity verification")
	}
	contentType := v.MimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", f.Name))
	w.Header().Set("Accept-Ranges", "bytes")
	if v.SHA256 != "" {
		w.Header().Set("X-Content-SHA256", v.SHA256)
	}
	http.ServeContent(w, req, f.Name, time.Now(), reader)
	return nil
}

// Restore snapshots the current live file, promotes the selected version's
// blob (stream-copied to a fresh key so history is never aliased), and
// decryptReadSeeker builds the zero-RAM decrypting reader for one version.
func (s *Service) decryptReadSeeker(fh *os.File, v *Version) (io.ReadSeeker, error) {
	if v.EncAlg == "" {
		return fh, nil
	}
	if s.keys == nil {
		return nil, fmt.Errorf("master key not loaded")
	}
	dek, err := s.keys.UnwrapDEK(v.EncKeyWrapped)
	if err != nil {
		return nil, err
	}
	prefix, err := cryptostream.NoncePrefixFromHex(v.EncNoncePrefix)
	if err != nil {
		return nil, err
	}
	return cryptostream.NewReadSeekerFor(v.EncAlg, fh, dek, prefix, v.EncAAD, v.SizeBytes)
}

func copyBlob(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, err
	}
	buf := make([]byte, 32*1024)
	n, err := io.CopyBuffer(out, in, buf)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}
