// Versions service (Phase 5B): snapshot archiving, retention pruning,
// instant restore, and historical download. Implements the files module's
// VersionArchiver interface via service symbols (00_AI_RULES.md §1). All
// blobs live under data/storage/users/{user_id}/ keyed by their own ULID.
package versions

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/store"
)

// maxRetentionCeiling bounds the admin-configurable retention (0-50).
const maxRetentionCeiling = 50

// Service is the versions module's business-logic core.
type Service struct {
	repo     *Repo
	settings *store.Store
	fileSvc  *files.Service
	readDB   *sql.DB
	dataDir  string
	keys     *cryptostream.KeyManager
}

// NewService builds the versions service over the dual pools.
func NewService(read, write *sql.DB, settings *store.Store, dataDir string, keys *cryptostream.KeyManager, filesSvc *files.Service) *Service {
	return &Service{
		repo: NewRepo(read, write), settings: settings, fileSvc: filesSvc,
		readDB: read, dataDir: dataDir, keys: keys,
	}
}

// MaxVersions reads the live retention setting (0 = versioning disabled,
// values clamped to 0..50).
func (s *Service) MaxVersions(ctx context.Context) (int, error) {
	if s.settings == nil {
		return 0, nil
	}
	v, err := s.settings.Setting(ctx, store.KeyMaxVersionsPerFile)
	if err != nil {
		return 0, nil // fall back to "disabled" on corrupt settings
	}
	n, convErr := strconv.Atoi(v)
	if convErr != nil || n < 0 {
		n = 0
	}
	if n > maxRetentionCeiling {
		n = maxRetentionCeiling
	}
	return n, nil
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

func (s *Service) blobPath(userID, storageKey string) string {
	clean := filepath.Clean("/" + storageKey)
	return filepath.Join(s.dataDir, "storage", "users", userID, clean)
}

// ArchiveCurrent snapshots the live file's blob + envelope into
// file_versions as version_num = max + 1 (files.VersionArchiver impl).
func (s *Service) ArchiveCurrent(ctx context.Context, userID string, f *files.File, createdBy string) error {
	if f == nil || f.IsFolder || f.StorageKey == "" {
		return nil
	}
	maxNum, err := s.repo.MaxVersionNum(ctx, userID, f.ID)
	if err != nil {
		return apierr.Internal(err)
	}
	vid, err := idgen.NewULID()
	if err != nil {
		return apierr.Internal(err)
	}
	v := &Version{
		ID: vid, FileID: f.ID, UserID: userID, VersionNum: maxNum + 1,
		StorageKey: f.StorageKey, SizeBytes: f.SizeBytes, MimeType: f.MimeType,
		SHA256: f.SHA256, EncAlg: f.EncAlg, EncKeyWrapped: f.EncKeyWrapped,
		EncNoncePrefix: f.EncNoncePrefix, EncAAD: f.EncAAD,
		CreatedBy: createdBy, CreatedAt: nowUTC(),
	}
	if err := s.repo.Insert(ctx, v); err != nil {
		return apierr.Internal(err)
	}
	return nil
}

// PruneOldVersions deletes archived versions beyond the retention ceiling,
// frees their disk blobs, and returns the reclaimed size_bytes total.
func (s *Service) PruneOldVersions(ctx context.Context, userID, fileID string) (int64, error) {
	maxKeep, err := s.MaxVersions(ctx)
	if err != nil || maxKeep <= 0 {
		return 0, nil
	}
	excess, err := s.repo.ExcessRows(ctx, userID, fileID, maxKeep)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	var reclaimed int64
	for _, v := range excess {
		if err := s.repo.DeleteRow(ctx, userID, v.ID); err != nil {
			return reclaimed, apierr.Internal(err)
		}
		_ = os.Remove(s.blobPath(userID, v.StorageKey))
		reclaimed += v.SizeBytes
	}
	return reclaimed, nil
}

// DeleteFileVersions removes every archived version of the given files and
// frees their blobs (called by the files module before permanent delete /
// empty trash). Returns the reclaimed size_bytes total.
func (s *Service) DeleteFileVersions(ctx context.Context, userID string, fileIDs []string) (int64, error) {
	rows, err := s.repo.KeysForFiles(ctx, userID, fileIDs)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	var reclaimed int64
	for _, v := range rows {
		_ = os.Remove(s.blobPath(userID, v.StorageKey))
		reclaimed += v.SizeBytes
	}
	return reclaimed, nil // file_versions rows cascade with files(id)
}

// List returns the current-file summary plus the archived versions newest
// first (GET /files/{id}/versions).
func (s *Service) List(ctx context.Context, user *authctx.User, fileID string) (*VersionsPayload, error) {
	f, err := s.fileSvc.GetFile(ctx, user.ID, fileID)
	if err != nil {
		return nil, err
	}
	if f.IsFolder {
		return nil, apierr.BadRequest("bad_request", "folders have no versions")
	}
	vs, err := s.repo.ListByFile(ctx, user.ID, fileID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	maxPer, _ := s.MaxVersions(ctx)
	if vs == nil {
		vs = []Version{}
	}
	return &VersionsPayload{File: f, MaxPerFile: maxPer, Versions: vs}, nil
}

// prunes excess versions.
func (s *Service) Restore(ctx context.Context, user *authctx.User, fileID, versionID string) (*files.File, error) {
	f, err := s.fileSvc.GetFile(ctx, user.ID, fileID)
	if err != nil {
		return nil, err
	}
	if f.IsFolder || f.TrashedAt != nil {
		return nil, apierr.BadRequest("bad_request", "only live files can be restored")
	}
	v, err := s.repo.Get(ctx, user.ID, versionID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if v == nil || v.FileID != f.ID {
		return nil, apierr.NotFound("version_not_found", "no such archived version")
	}

	maxKeep, _ := s.MaxVersions(ctx)
	if maxKeep > 0 {
		if err := s.ArchiveCurrent(ctx, user.ID, f, "restore"); err != nil {
			return nil, err
		}
	}

	// Stream-copy the archived blob to a fresh ULID key: the archive row
	// keeps pointing at the original, so deleting it can never corrupt the
	// restored live file.
	newKey, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	src := s.blobPath(user.ID, v.StorageKey)
	dst := s.blobPath(user.ID, newKey)
	if _, cerr := copyBlob(src, dst); cerr != nil {
		_ = os.Remove(dst)
		return nil, apierr.Internal(cerr)
	}

	updated, err := s.fileSvc.OverwriteExistingFile(ctx, user, files.OverwriteParams{
		FileID: f.ID, StorageKey: newKey, SizeBytes: v.SizeBytes,
		MimeType: v.MimeType, SHA256: v.SHA256,
		EncAlg: v.EncAlg, EncKeyWrapped: v.EncKeyWrapped,
		EncNoncePrefix: v.EncNoncePrefix, EncAAD: v.EncAAD,
		Source: "restore", SkipSnapshot: true,
	})
	if err != nil {
		_ = os.Remove(dst)
		return nil, err
	}
	s.settings.LogActivity(ctx, user.ID, "files.version_restore", f.Name, "")
	return updated, nil
}

// DeleteVersion removes one archived version's row + blob and reclaims its
// size_bytes from the user quota.
func (s *Service) DeleteVersion(ctx context.Context, user *authctx.User, fileID, versionID string) error {
	v, err := s.repo.Get(ctx, user.ID, versionID)
	if err != nil {
		return apierr.Internal(err)
	}
	if v == nil || v.FileID != fileID {
		return apierr.NotFound("version_not_found", "no such archived version")
	}
	if err := s.repo.DeleteRow(ctx, user.ID, versionID); err != nil {
		return apierr.Internal(err)
	}
	_ = os.Remove(s.blobPath(user.ID, v.StorageKey))
	if err := s.fileSvc.ReclaimBytes(ctx, user.ID, -v.SizeBytes); err != nil {
		return err
	}
	s.settings.LogActivity(ctx, user.ID, "files.version_delete", fileID, "")
	return nil
}
