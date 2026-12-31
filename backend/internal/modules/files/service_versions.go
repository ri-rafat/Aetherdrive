// Files service, Phase 5B versioning bridge: the VersionArchiver seam
// (implemented by the versions module via service symbols), the exported
// owner-scoped helpers other modules need, and the blob-swap overwrite
// flow shared by uploads, WebDAV PUT, and version restore.
package files

import (
	"context"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// VersionArchiver is implemented by the versions module and injected so
// file mutations can snapshot + prune history (00_AI_RULES.md §1).
type VersionArchiver interface {
	MaxVersions(ctx context.Context) (int, error)
	ArchiveCurrent(ctx context.Context, userID string, f *File, createdBy string) error
	PruneOldVersions(ctx context.Context, userID, fileID string) (int64, error)
	DeleteFileVersions(ctx context.Context, userID string, fileIDs []string) (int64, error)
}

// SetVersionArchiver injects the versions module (optional; nil disables
// snapshotting — overwrites then replace blobs outright).
func (s *Service) SetVersionArchiver(v VersionArchiver) { s.versions = v }

// GetFile loads one owned file (ErrNotFound when missing). Exported for
// the versions and webdav modules.
func (s *Service) GetFile(ctx context.Context, userID, id string) (*File, error) {
	return s.mustGet(ctx, userID, id)
}

// ReclaimBytes adjusts a user's used_bytes by delta (negative = reclaim).
func (s *Service) ReclaimBytes(ctx context.Context, userID string, delta int64) error {
	if delta == 0 {
		return nil
	}
	return s.repo.AdjustUsedBytes(ctx, userID, delta)
}

// RemoveBlobByKey best-effort deletes one blob by storage key.
func (s *Service) RemoveBlobByKey(ctx context.Context, userID, storageKey string) {
	removeBlob(s.blobPath(userID, storageKey))
}

// GetByPath walks live path segments (WebDAV resolution): every segment
// except the last must be a live folder; the last may be a file or folder.
// Returns nil when any segment is missing.
func (s *Service) GetByPath(ctx context.Context, userID string, segs []string) (*File, error) {
	if len(segs) == 0 {
		return nil, nil
	}
	parent := (*string)(nil)
	var cur *File
	for i, seg := range segs {
		found, err := s.repo.FindSibling(ctx, userID, parent, seg)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if found == nil {
			return nil, nil
		}
		if i < len(segs)-1 && !found.IsFolder {
			return nil, nil
		}
		cur = found
		id := cur.ID
		parent = &id
	}
	return cur, nil
}

// ListChildren returns the live children of one folder (nil = root).
func (s *Service) ListChildren(ctx context.Context, userID string, parentID *string) ([]File, error) {
	return s.repo.List(ctx, ListQuery{UserID: userID, ParentID: parentID, View: "all", Limit: 2000})
}

// MaxVersions reports the live retention ceiling (0 = disabled).
func (s *Service) MaxVersions(ctx context.Context) int {
	if s.versions == nil {
		return 0
	}
	n, err := s.versions.MaxVersions(ctx)
	if err != nil {
		return 0
	}
	return n
}

// OverwriteParams describes the new blob replacing a live file's content.
type OverwriteParams struct {
	FileID         string
	StorageKey     string
	SizeBytes      int64
	MimeType       string
	SHA256         string
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
	Source         string // "owner" | "webdav" | "share" | "restore"
	SkipSnapshot   bool   // caller already snapshotted (restore flow)
}

// OverwriteExistingFile points a live file row at a freshly uploaded blob:
// archive the previous blob into file_versions (retention > 0), swap the
// row, charge the new bytes, and prune excess versions — or, when retention
// is disabled, delete the old blob and net the quota difference.
func (s *Service) OverwriteExistingFile(ctx context.Context, user *authctx.User, p OverwriteParams) (*File, error) {
	f, err := s.mustGet(ctx, user.ID, p.FileID)
	if err != nil {
		return nil, err
	}
	if f.IsFolder {
		return nil, apierr.BadRequest("bad_request", "cannot overwrite a folder")
	}
	if f.TrashedAt != nil {
		return nil, apierr.Conflict("already_trashed", "item is in the trash — restore it first")
	}
	oldKey, oldSize := f.StorageKey, f.SizeBytes

	maxKeep := s.MaxVersions(ctx)
	if maxKeep > 0 && !p.SkipSnapshot && oldKey != "" && s.versions != nil {
		if err := s.versions.ArchiveCurrent(ctx, user.ID, f, p.Source); err != nil {
			return nil, err
		}
	}

	now := nowUTC()
	if err := s.repo.UpdateBlob(ctx, user.ID, f.ID, p.StorageKey, p.SizeBytes,
		p.MimeType, p.SHA256, p.EncAlg, p.EncKeyWrapped, p.EncNoncePrefix, p.EncAAD, now); err != nil {
		return nil, apierr.Internal(err)
	}
	if err := s.repo.AdjustUsedBytes(ctx, user.ID, p.SizeBytes); err != nil {
		return nil, apierr.Internal(err)
	}

	var reclaimed int64
	if maxKeep > 0 {
		if s.versions != nil {
			reclaimed, err = s.versions.PruneOldVersions(ctx, user.ID, f.ID)
			if err != nil {
				return nil, err
			}
		}
	} else if oldKey != "" && oldKey != p.StorageKey {
		removeBlob(s.blobPath(user.ID, oldKey))
		reclaimed = oldSize
	}
	if reclaimed > 0 {
		if err := s.repo.AdjustUsedBytes(ctx, user.ID, -reclaimed); err != nil {
			return nil, apierr.Internal(err)
		}
	}

	f.StorageKey, f.SizeBytes, f.MimeType = p.StorageKey, p.SizeBytes, p.MimeType
	f.SHA256, f.UpdatedAt = p.SHA256, now
	f.EncAlg, f.EncKeyWrapped = p.EncAlg, p.EncKeyWrapped
	f.EncNoncePrefix, f.EncAAD = p.EncNoncePrefix, p.EncAAD
	s.settings.LogActivity(ctx, user.ID, "files.version_replace", f.Name, "")
	return f, nil
}
