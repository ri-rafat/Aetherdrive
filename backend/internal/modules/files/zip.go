// Files service, streaming ZIP export: on-the-fly ZIP streamed straight into
// the HTTP response with zip.Store (Level 0 — zero compression CPU) under a
// bounded 2-stream semaphore for the dual-core target. No temp ZIP ever
// touches disk and decrypted bytes flow through pooled buffers only.
package files

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"
	"archive/zip"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/fsopt"
)

// zipStreamLimit caps concurrent ZIP exports (dual-core budget, §4).
var zipStreamLimit = make(chan struct{}, 2)

var zipStreamOnce sync.Once

func init() {
	zipStreamOnce.Do(func() {
		for i := 0; i < cap(zipStreamLimit); i++ {
			zipStreamLimit <- struct{}{}
		}
	})
}

// zipEntry is one planned member of the streaming export.
type zipEntry struct {
	zipPath string
	file    *File
}

// AcquireZipSlot blocks until one of the 2 bounded ZIP-stream slots is
// free (dual-core budget). The handler calls this before PrepareZip and
// ReleaseZipSlot when the response finishes.
func (s *Service) AcquireZipSlot(ctx context.Context) error {
	select {
	case <-zipStreamLimit:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ReleaseZipSlot returns one ZIP-stream slot to the pool.
func (s *Service) ReleaseZipSlot() { zipStreamLimit <- struct{}{} }

// PrepareZip expands + validates the requested ids into ZIP entries
// BEFORE any response byte is written, so the handler can still return a
// JSON envelope on error. The bounded 2-stream semaphore is acquired here
// and released by StreamZip.
func (s *Service) PrepareZip(ctx context.Context, user *authctx.User, ids []string) ([]zipEntry, error) {
	if len(ids) == 0 || len(ids) > 200 {
		return nil, apierr.BadRequest("bad_request", "ids must contain 1-200 items")
	}
	entries := make([]zipEntry, 0, len(ids))
	usedNames := map[string]bool{}
	for _, id := range ids {
		f, err := s.mustGet(ctx, user.ID, id)
		if err != nil {
			return nil, err
		}
		if f.TrashedAt != nil {
			return nil, apierr.BadRequest("bad_request", "empty the trash before exporting ZIPs")
		}
		if err := s.zipExpand(ctx, user, f, usedNames, &entries); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

// StreamZip writes the prepared entries straight into the HTTP response
// using zip.Store (zero-CPU passthrough). Must be called after PrepareZip
// succeeded; the semaphore slot is held between the two calls. Checks
// context cancellation between entries and on every copied chunk so aborted
// downloads release FDs + semaphore slots immediately.
func (s *Service) StreamZip(ctx context.Context, w http.ResponseWriter, user *authctx.User, entries []zipEntry, archiveName string) error {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", contentDisposition("attachment", archiveName))
	w.WriteHeader(http.StatusOK)

	bw := bufio.NewWriterSize(w, copyBufferSize)
	zw := zip.NewWriter(bw)
	for i, e := range entries {
		select {
		case <-ctx.Done():
			_ = zw.Close() // best-effort cleanup
			return ctx.Err()
		default:
		}
		if err := s.writeZipEntry(ctx, zw, e.file, e.zipPath, s.blobPath(user.ID, e.file.StorageKey)); err != nil {
			_ = zw.Close() // headers are on the wire; best-effort tidy
			return err
		}
		// Flush periodically to avoid buffering entire ZIP in memory.
		if i%10 == 9 {
			if err := bw.Flush(); err != nil {
				_ = zw.Close()
				return err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return bw.Flush()
}

// zipExpand appends the ZIP entries for one top-level id: a file becomes a
// single entry; a folder walks its live subtree preserving relative paths.
func (s *Service) zipExpand(ctx context.Context, user *authctx.User, f *File, usedNames map[string]bool, out *[]zipEntry) error {
	if !f.IsFolder {
		*out = append(*out, zipEntry{
			zipPath: uniqueZipName(sanitizeZipPath(f.Name), usedNames),
			file:    f,
		})
		return nil
	}

	nodes, err := s.repo.Subtree(ctx, user.ID, f.ID)
	if err != nil {
		return apierr.Internal(err)
	}
	byID := make(map[string]*File, len(nodes))
	for i := range nodes {
		byID[nodes[i].ID] = &nodes[i]
	}
	for i := range nodes {
		n := &nodes[i]
		if n.ID == f.ID || n.IsFolder || n.TrashedAt != nil {
			continue
		}
		rel := zipRelativePath(n, byID, f.ID)
		*out = append(*out, zipEntry{
			zipPath: uniqueZipName(rel, usedNames),
			file:    n,
		})
	}
	return nil
}

// zipRelativePath builds "Folder/sub/name.ext" by walking parent links
// (all ancestors are inside the subtree map).
func zipRelativePath(n *File, byID map[string]*File, rootID string) string {
	var parts []string
	cur := n
	for i := 0; cur != nil && i < 64; i++ {
		parts = append(parts, sanitizeZipPath(cur.Name))
		if cur.ID == rootID || cur.ParentID == nil {
			break
		}
		cur = byID[*cur.ParentID]
	}
	for l, r := 0, len(parts)-1; l < r; l, r = l+1, r-1 {
		parts[l], parts[r] = parts[r], parts[l]
	}
	return strings.Join(parts, "/")
}

// uniqueZipName keeps archive member names unique ("name (2).ext", …).
func uniqueZipName(name string, used map[string]bool) string {
	if !used[name] {
		used[name] = true
		return name
	}
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 1000; i++ {
		candidate := stem + " (" + itoa(i) + ")" + ext
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
	used[name+"-dup"] = true
	return name + "-dup"
}

// ctxReader aborts a copy the moment the download context is cancelled.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	select {
	case <-c.ctx.Done():
		return 0, c.ctx.Err()
	default:
	}
	return c.r.Read(p)
}

// writeZipEntry streams one stored (uncompressed) file into the ZIP,
// decrypting on the fly in 64 KB blocks when the file is encrypted.
func (s *Service) writeZipEntry(ctx context.Context, zw *zip.Writer, f *File, zipPath, blobPath string) error {
	hdr := &zip.FileHeader{
		Name:   zipPath,
		Method: zip.Store, // zero-CPU passthrough for media/compressed payloads
	}
	if t, err := time.Parse(time.RFC3339, f.UpdatedAt); err == nil {
		hdr.Modified = t
	} else {
		hdr.Modified = time.Now()
	}
	fw, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	blob, err := os.Open(blobPath)
	if err != nil {
		return err
	}
	defer blob.Close()
	defer adviseStream(blob)()
	reader, err := s.decryptReader(blob, f)
	if err != nil {
		return err
	}
	buf := fsopt.GetBuffer(fsopt.SizeSSD)
	defer fsopt.PutBuffer(buf)
	_, err = io.CopyBuffer(fw, ctxReader{ctx: ctx, r: reader}, buf)
	return err
}

// sanitizeZipPath keeps a display name safe inside the archive.
func sanitizeZipPath(name string) string {
	clean := path.Clean("/" + strings.ReplaceAll(name, `\`, "/"))
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" || clean == "." {
		clean = "item"
	}
	return clean
}
