// Files service, part 4: Trash lifecycle and bulk operations. Soft-delete
// trashes a whole subtree (original parent recorded per node); restore
// re-homes nodes into their original parent when it still exists (else
// root) and auto-rename-collides; permanent delete frees blobs and
// reclaims used_bytes atomically.
package files

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// nextAvailableName returns `name` or a collision-free variant under
// parentID ("name (restored)", "name (restored 2)", …). Folders keep the
// suffix as-is; files keep their extension.
func (s *Service) nextAvailableName(ctx context.Context, userID string, parentID *string, name string) (string, error) {
	dup, err := s.repo.FindSibling(ctx, userID, parentID, name)
	if err != nil {
		return "", apierr.Internal(err)
	}
	if dup == nil {
		return name, nil
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; i <= 100; i++ {
		suffix := " (restored)"
		if i > 1 {
			suffix = " (restored " + itoa(i) + ")"
		}
		candidate := stem + suffix + ext
		dup, err := s.repo.FindSibling(ctx, userID, parentID, candidate)
		if err != nil {
			return "", apierr.Internal(err)
		}
		if dup == nil {
			return candidate, nil
		}
	}
	return "", apierr.Conflict("already_exists", "too many name conflicts — clean up the folder first")
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [8]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}

// TrashInput is the DELETE /files/{id} target (permanent flag lives in the
// query string, handled by the handler).
// Trash soft-deletes id and its whole subtree; returns the affected count.
func (s *Service) Trash(ctx context.Context, user *authctx.User, id string) (int64, error) {
	f, err := s.mustGet(ctx, user.ID, id)
	if err != nil {
		return 0, err
	}
	if f.TrashedAt != nil {
		return 0, apierr.Conflict("already_trashed", "item is already in the trash")
	}
	now := nowUTC()
	n, err := s.repo.TrashSubtree(ctx, user.ID, id, now, now)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "files.trash", f.Name, "")
	return n, nil
}

// Restore brings a trashed item (and its subtree) back. Each node returns
// to its original parent when that parent still exists and is live —
// otherwise to the root. Name collisions are auto-resolved.
func (s *Service) Restore(ctx context.Context, user *authctx.User, id string) (*File, error) {
	f, err := s.mustGet(ctx, user.ID, id)
	if err != nil {
		return nil, err
	}
	if f.TrashedAt == nil {
		return nil, apierr.Conflict("not_trashed", "item is not in the trash")
	}

	nodes, err := s.repo.Subtree(ctx, user.ID, id)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	inSet := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		inSet[n.ID] = true
	}

	now := nowUTC()
	for i := range nodes {
		n := &nodes[i]
		target := n.OriginalParentID
		if target != nil && !inSet[*target] {
			p, perr := s.repo.Get(ctx, user.ID, *target)
			if perr != nil {
				return nil, apierr.Internal(perr)
			}
			if p == nil || p.TrashedAt != nil || !p.IsFolder {
				target = nil // original parent gone → root
			}
		}
		name := n.Name
		avail, nerr := s.nextAvailableName(ctx, user.ID, target, name)
		if nerr != nil {
			return nil, nerr
		}
		name = avail
		if name != n.Name {
			if err := s.repo.Rename(ctx, user.ID, n.ID, name, now); err != nil {
				return nil, mapConstraint(err)
			}
		}
		if err := s.repo.ClearTrashOne(ctx, user.ID, n.ID, target, now); err != nil {
			return nil, apierr.Internal(err)
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.restore", f.Name, "")
	f.TrashedAt = nil
	return f, nil
}

// PermanentDelete removes id + subtree from disk and database, reclaiming
// used_bytes. Works from Trash or on live items (bulk delete_permanent).
func (s *Service) PermanentDelete(ctx context.Context, user *authctx.User, id string) (int64, error) {
	f, err := s.mustGet(ctx, user.ID, id)
	if err != nil {
		return 0, err
	}
	nodes, err := s.repo.Subtree(ctx, user.ID, id)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	ids := make([]string, 0, len(nodes))
	var reclaim int64
	for _, n := range nodes {
		ids = append(ids, n.ID)
		if !n.IsFolder && n.StorageKey != "" {
			reclaim += blobSize(s.blobPath(user.ID, n.StorageKey))
		}
	}
	// Phase 5B: free every archived version blob + reclaim its bytes before
	// the rows (and their FK-cascaded file_versions rows) disappear.
	reclaim += s.reclaimVersionBytes(ctx, user.ID, ids)
	s.subtreeBlobs(user.ID, nodes)
	s.removeThumbs(ids)
	if err := s.repo.DeleteRowsHard(ctx, user.ID, ids); err != nil {
		return 0, apierr.Internal(err)
	}
	if reclaim > 0 {
		if err := s.repo.AdjustUsedBytes(ctx, user.ID, -reclaim); err != nil {
			return reclaim, apierr.Internal(err)
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.delete_permanent", f.Name, "")
	return reclaim, nil
}

// EmptyTrash permanently deletes everything in the user's trash and
// reclaims the freed bytes. Returns the reclaimed byte total.
func (s *Service) EmptyTrash(ctx context.Context, user *authctx.User) (int64, error) {
	trashed, err := s.repo.List(ctx, ListQuery{
		UserID: user.ID, View: "trash", Limit: 1000,
	})
	if err != nil {
		return 0, apierr.Internal(err)
	}
	if len(trashed) == 0 {
		return 0, nil
	}
	ids := make([]string, 0, len(trashed))
	var reclaim int64
	for _, n := range trashed {
		ids = append(ids, n.ID)
		if !n.IsFolder && n.StorageKey != "" {
			reclaim += blobSize(s.blobPath(user.ID, n.StorageKey))
		}
	}
	// Phase 5B: version blobs of trashed files go too.
	reclaim += s.reclaimVersionBytes(ctx, user.ID, ids)
	// Any non-trashed descendants of trashed folders would be orphans;
	// TrashSubtree guarantees the whole subtree is trashed, so the flat
	// list above is complete.
	s.removeBlobsFor(user.ID, trashed)
	s.removeThumbs(ids)
	if err := s.repo.DeleteRowsHard(ctx, user.ID, ids); err != nil {
		return 0, apierr.Internal(err)
	}
	if reclaim > 0 {
		if err := s.repo.AdjustUsedBytes(ctx, user.ID, -reclaim); err != nil {
			return reclaim, apierr.Internal(err)
		}
	}
	s.settings.LogActivity(ctx, user.ID, "files.trash_empty", itoa(len(trashed)), "")
	return reclaim, nil
}

// reclaimVersionBytes deletes the archived version blobs of the given file
// ids and returns their reclaimed size_bytes total (0 when the versions
// module is not wired).
func (s *Service) reclaimVersionBytes(ctx context.Context, userID string, fileIDs []string) int64 {
	if s.versions == nil || len(fileIDs) == 0 {
		return 0
	}
	n, err := s.versions.DeleteFileVersions(ctx, userID, fileIDs)
	if err != nil {
		return 0
	}
	return n
}

// removeBlobsFor deletes the blobs behind a set of file rows.
func (s *Service) removeBlobsFor(userID string, rows []File) {
	for _, n := range rows {
		if !n.IsFolder && n.StorageKey != "" {
			removeBlob(s.blobPath(userID, n.StorageKey))
		}
	}
}

func blobSize(path string) int64 {
	if fi, err := os.Stat(path); err == nil {
		return fi.Size()
	}
	return 0
}
