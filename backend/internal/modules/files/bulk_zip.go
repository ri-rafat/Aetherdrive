// Files service, Phase 11B: multi-item streaming ZIP export. Accepts a mix
// of file ids and folder ids, validates strict ownership + non-trash state
// BEFORE any byte is written, then streams zip.Store (Level 0) entries via
// the shared zip.go pipeline (zero compression CPU, zero temp disk).
package files

import (
	"context"
	"path"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// maxBulkZipItems caps the expanded archive member count to stop abuse.
const maxBulkZipItems = 2000

// BulkZipInput is the POST /files/bulk/download body.
type BulkZipInput struct {
	FileIDs     []string `json:"file_ids"`
	FolderIDs   []string `json:"folder_ids"`
	ArchiveName string   `json:"archive_name"`
}

// PrepareBulkZip validates every requested id (owner-scoped, non-trashed)
// and expands folders recursively preserving their relative paths. Any
// unknown or foreign id fails with 404 before the ZIP response begins.
func (s *Service) PrepareBulkZip(ctx context.Context, user *authctx.User, in BulkZipInput) ([]zipEntry, error) {
	ids := make([]string, 0, len(in.FileIDs)+len(in.FolderIDs))
	ids = append(ids, in.FileIDs...)
	ids = append(ids, in.FolderIDs...)
	if len(ids) == 0 || len(ids) > 200 {
		return nil, apierr.BadRequest("bad_request", "file_ids + folder_ids must contain 1-200 items")
	}
	entries := make([]zipEntry, 0, len(ids))
	usedNames := map[string]bool{}
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		f, err := s.mustGet(ctx, user.ID, id)
		if err != nil {
			return nil, err // ErrNotFound -> 404 (strict owner isolation)
		}
		if f.TrashedAt != nil {
			return nil, apierr.BadRequest("bad_request", "trashed items cannot be exported")
		}
		if err := s.zipExpand(ctx, user, f, usedNames, &entries); err != nil {
			return nil, err
		}
		if len(entries) > maxBulkZipItems {
			return nil, apierr.BadRequest("bad_request", "archive expands to more than 2000 items")
		}
	}
	if len(entries) == 0 {
		return nil, apierr.BadRequest("bad_request", "nothing to export")
	}
	return entries, nil
}

// CleanArchiveName keeps an archive filename safe (basename only, .zip).
func CleanArchiveName(name string) string {
	name = strings.TrimSpace(strings.ReplaceAll(name, `\`, "/"))
	if name == "" {
		return "aetherdrive-export.zip"
	}
	name = path.Base(name)
	name = sanitizeZipPath(name)
	if name == "." || name == "/" || name == "item" {
		name = "aetherdrive-export"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".zip") {
		name += ".zip"
	}
	if len(name) > 180 {
		name = name[:176] + ".zip"
	}
	return name
}
