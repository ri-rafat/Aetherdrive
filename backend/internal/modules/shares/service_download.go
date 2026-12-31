// service_download.go — zero-RAM streaming delivery for shared items:
// single files (Range-aware via http.ServeContent), shared-folder child
// files, and on-the-fly ZIP exports. Encrypted blobs decrypt through
// cryptostream.NewReadSeeker in 64 KB blocks. The live tracker brackets
// every download; counters + analytics events land after the stream ends.
package shares

import (
	"archive/zip"
	"bufio"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
)

const copyBufferSize = 64 * 1024

// blobPath resolves the owner-scoped blob file for a files row.
func (s *Service) blobPath(userID, storageKey string) string {
	clean := filepath.Clean("/" + storageKey)
	return filepath.Join(s.dataDir, "storage", "users", userID, clean)
}

// openDecrypted returns a random-access plaintext reader for the blob,
// decrypting on demand when the row carries an encryption envelope.
func (s *Service) openDecrypted(meta *FileMeta) (*os.File, io.ReadSeeker, error) {
	fh, err := os.Open(s.blobPath(meta.UserID, meta.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apierr.NotFound("blob_missing", "stored file is missing from disk")
		}
		return nil, nil, apierr.Internal(err)
	}
	if meta.EncAlg == "" {
		return fh, fh, nil
	}
	if s.keys == nil {
		fh.Close()
		return nil, nil, apierr.Internal(io.ErrClosedPipe)
	}
	dek, derr := s.keys.UnwrapDEK(meta.EncKeyWrapp)
	if derr != nil {
		fh.Close()
		return nil, nil, apierr.Internal(derr)
	}
	prefix, perr := cryptostream.NoncePrefixFromHex(meta.EncNonce)
	if perr != nil {
		fh.Close()
		return nil, nil, apierr.Internal(perr)
	}
	rs, rerr := cryptostream.NewReadSeekerFor(meta.EncAlg, fh, dek, prefix, meta.EncAAD, meta.SizeBytes)
	if rerr != nil {
		fh.Close()
		return nil, nil, apierr.Internal(rerr)
	}
	return fh, rs, nil
}

// countingWriter tallies served bytes for the analytics log.
type countingWriter struct {
	http.ResponseWriter
	n int64
}

func (c *countingWriter) Write(b []byte) (int, error) {
	n, err := c.ResponseWriter.Write(b)
	c.n += int64(n)
	return n, err
}

// serveFile streams one file with Range support and logs the download.
func (s *Service) serveFile(w http.ResponseWriter, req *http.Request, sh *Share, meta *FileMeta, inline bool) error {
	fh, rs, err := s.openDecrypted(meta)
	if err != nil {
		return err
	}
	defer fh.Close()

	ct := contentTypeFor(meta)
	cw := &countingWriter{ResponseWriter: w}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Accept-Ranges", "bytes")
	disp := "attachment"
	if inline && !isDangerousType(ct, meta.Name) {
		disp = "inline"
	} else if inline {
		// Stored-XSS defense: force download under a locked CSP sandbox.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	}
	w.Header().Set("Content-Disposition", contentDisposition(disp, meta.Name))
	http.ServeContent(cw, req, meta.Name, timeNow(), rs)

	s.live.FinishDownload(sh.ID)
	if err := s.repo.TouchDownload(context.Background(), sh.ID, cw.n); err == nil {
		s.repo.LogEvent(context.Background(), sh.ID, "download", meta.Name, cw.n,
			req.Header.Get("X-Forwarded-For"), req.UserAgent())
	}
	return nil
}

// serveChild streams one descendant of a shared folder.
func (s *Service) serveChild(ctx context.Context, w http.ResponseWriter, req *http.Request, sh *Share, childID string, inline bool) error {
	meta, err := s.repo.GetFileMeta(ctx, childID)
	if err != nil {
		return apierr.Internal(err)
	}
	if meta == nil || meta.UserID != sh.OwnerID || meta.IsFolder || meta.TrashedAt != nil {
		return apierr.NotFound("not_found", "file not found in this share")
	}
	shared, err := s.repo.GetFileMeta(ctx, sh.FileID)
	if err != nil || shared == nil || !shared.IsFolder {
		return apierr.NotFound("not_found", "file not found in this share")
	}
	ok, derr := s.repo.IsDescendant(ctx, shared.ID, shared.UserID, meta.ID)
	if derr != nil {
		return apierr.Internal(derr)
	}
	if !ok {
		// Strict scope: the requested child is NOT part of the shared tree.
		return apierr.NotFound("not_found", "file not found in this share")
	}
	s.live.StartDownload(sh.ID)
	return s.serveFile(w, req, sh, meta, inline)
}

// servePublicDownload handles GET /public/shares/{token}/download.
func (s *Service) servePublicDownload(ctx context.Context, w http.ResponseWriter, req *http.Request, token, childID string, inline bool) error {
	sh, meta, err := s.ResolvePublic(ctx, token)
	if err != nil {
		return err
	}
	if sh.HasPassword && !s.Unlocked(sh, cookieFromRequest(req)) {
		return ErrShareLocked
	}
	if sh.LimitReached() {
		return apierr.New(410, "download_limit_reached", "this share link reached its download limit")
	}
	if sh.Permission == "upload_only" {
		return apierr.Forbidden("upload_only", "this share link only accepts uploads")
	}
	s.live.StartDownload(sh.ID)
	if childID != "" {
		return s.serveChild(ctx, w, req, sh, childID, inline)
	}
	if meta.IsFolder {
		return s.serveZIP(ctx, w, req, sh, meta)
	}
	return s.serveFile(w, req, sh, meta, inline)
}

// serveInternalDownload handles the recipient download endpoint.
func (s *Service) serveInternalDownload(ctx context.Context, w http.ResponseWriter, req *http.Request, user *authctx.User, shareID, childID string) error {
	sh, meta, err := s.recipientShare(ctx, user, shareID)
	if err != nil {
		return err
	}
	if sh.Permission == "upload_only" {
		return apierr.Forbidden("upload_only", "this share only accepts uploads")
	}
	if sh.Permission == "view" && sh.ShareType != "public" {
		// view-only internal grants may still stream (preview parity); keep
		// downloads open for any granted recipient.
		_ = sh
	}
	s.live.StartDownload(sh.ID)
	if childID != "" {
		return s.serveChild(ctx, w, req, sh, childID, false)
	}
	if meta.IsFolder {
		return s.serveZIP(ctx, w, req, sh, meta)
	}
	return s.serveFile(w, req, sh, meta, false)
}

// cookieFromRequest reads the scoped unlock cookie.
func cookieFromRequest(req *http.Request) string {
	name := req.PathValue("token")
	if c, err := req.Cookie(UnlockCookieName(name)); err == nil {
		return c.Value
	}
	return ""
}

// serveZIP streams a whole shared folder as an on-the-fly ZIP (stored,
// zero-CPU passthrough), decrypting each member in 64 KB blocks.
// Phase 7: checks context cancellation between entries to release FDs and
// live download counters immediately on aborted downloads.
func (s *Service) serveZIP(ctx context.Context, w http.ResponseWriter, req *http.Request, sh *Share, folder *FileMeta) error {
	children, err := s.repo.FolderChildren(ctx, folder.ID, folder.UserID)
	if err != nil {
		s.live.FinishDownload(sh.ID)
		return apierr.Internal(err)
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition("attachment", sanitizeZipName(folder.Name)+".zip"))
	w.WriteHeader(http.StatusOK)

	cw := &countingWriter{ResponseWriter: w}
	bw := bufio.NewWriterSize(cw, copyBufferSize)
	zw := zip.NewWriter(bw)
	used := map[string]bool{}
	for i, c := range children {
		// Phase 7: Check context cancellation between entries so aborted
		// ZIP downloads terminate immediately and release FDs + live counters.
		select {
		case <-ctx.Done():
			_ = zw.Close()
			s.live.FinishDownload(sh.ID)
			return ctx.Err()
		default:
		}
		if err := s.writeZIPEntry(zw, c, uniqueZIPName(c.Name, used), folder.UserID); err != nil {
			_ = zw.Close()
			s.live.FinishDownload(sh.ID)
			return err
		}
		// Flush periodically to avoid buffering entire ZIP in memory.
		if i%10 == 9 {
			if err := bw.Flush(); err != nil {
				_ = zw.Close()
				s.live.FinishDownload(sh.ID)
				return err
			}
		}
	}
	if err := zw.Close(); err != nil {
		s.live.FinishDownload(sh.ID)
		return err
	}
	if err := bw.Flush(); err != nil {
		s.live.FinishDownload(sh.ID)
		return err
	}
	s.live.FinishDownload(sh.ID)
	if err := s.repo.TouchDownload(context.Background(), sh.ID, cw.n); err == nil {
		s.repo.LogEvent(context.Background(), sh.ID, "download", folder.Name, cw.n,
			req.Header.Get("X-Forwarded-For"), req.UserAgent())
	}
	return nil
}

// writeZIPEntry streams one decrypted member into the ZIP.
func (s *Service) writeZIPEntry(zw *zip.Writer, c FileMeta, zipName, ownerID string) error {
	hdr := &zip.FileHeader{Name: zipName, Method: zip.Store}
	fh, rs, err := s.openDecrypted(&c)
	if err != nil {
		return err
	}
	defer fh.Close()
	fw, werr := zw.CreateHeader(hdr)
	if werr != nil {
		return werr
	}
	_, err = io.CopyBuffer(fw, rs, make([]byte, copyBufferSize))
	return err
}
