// Phase 11A: client-generated image thumbnails. The server stores bytes
// produced by the browser and never decodes images itself.
package files

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

const maxThumbBytes = 128 * 1024

func (s *Service) thumbDir() string { return filepath.Join(s.dataDir, "thumbs") }

func (s *Service) thumbPath(id string) string {
	return filepath.Join(s.thumbDir(), filepath.Base(id)+".webp")
}

// PutThumb handles PUT /api/v1/files/{id}/thumb.
func (h *Handler) PutThumb(w http.ResponseWriter, req *http.Request) {
	user, _ := authctx.FromContext(req.Context())
	id := req.PathValue("id")
	if !safeThumbID(id) {
		apierr.Write(w, apierr.NotFound("not_found", "file not found"))
		return
	}
	f, err := h.svc.repo.Get(req.Context(), user.ID, id)
	if err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	if f == nil || f.TrashedAt != nil {
		apierr.Write(w, apierr.NotFound("not_found", "file not found"))
		return
	}
	req.Body = http.MaxBytesReader(w, req.Body, maxThumbBytes)
	data, err := io.ReadAll(req.Body)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			apierr.Write(w, apierr.New(413, "thumb_too_large", "thumbnail exceeds 128 KB"))
			return
		}
		apierr.Write(w, apierr.BadRequest("bad_request", "could not read thumbnail"))
		return
	}
	if len(data) == 0 || len(data) > maxThumbBytes {
		apierr.Write(w, apierr.BadRequest("bad_request", "thumbnail must be 1-128 KB"))
		return
	}
	if sniffThumbType(data) == "" {
		apierr.Write(w, apierr.BadRequest("bad_request", "thumbnail must be WebP, JPEG, or PNG"))
		return
	}
	if err := h.svc.writeThumbAtomically(id, data); err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

// GetThumb handles GET /api/v1/files/{id}/thumb.
func (h *Handler) GetThumb(w http.ResponseWriter, req *http.Request) {
	user, _ := authctx.FromContext(req.Context())
	id := req.PathValue("id")
	if !safeThumbID(id) {
		apierr.Write(w, apierr.NotFound("not_found", "thumbnail not found"))
		return
	}
	f, err := h.svc.repo.Get(req.Context(), user.ID, id)
	if err != nil {
		apierr.Write(w, apierr.Internal(err))
		return
	}
	if f == nil || f.TrashedAt != nil {
		apierr.Write(w, apierr.NotFound("not_found", "thumbnail not found"))
		return
	}
	data, err := os.ReadFile(h.svc.thumbPath(id))
	if err != nil {
		apierr.Write(w, apierr.NotFound("not_found", "thumbnail not found"))
		return
	}
	ct := sniffThumbType(data)
	if ct == "" {
		apierr.Write(w, apierr.NotFound("not_found", "thumbnail not found"))
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Service) writeThumbAtomically(id string, data []byte) error {
	if err := os.MkdirAll(s.thumbDir(), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.thumbDir(), ".thumb-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Chmod(0o640); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, s.thumbPath(id)); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

