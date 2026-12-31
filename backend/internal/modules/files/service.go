// Files service core: construction, name validation, disk-path helpers,
// folder + note creation. Listing lives in service_list.go, mutations in
// service_mutate.go, upload finalisation in service_finalize.go. All
// endpoints are RequireAuth-scoped: every query carries user_id, and disk
// blobs are ULID-named — client filenames never touch the filesystem.
package files

import (
	"context"
	"database/sql"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/entity"
	"aetherdrive/internal/pkg/store"
)

// TagLister is implemented by the tags module and injected so listings can
// embed each file's tags (module interaction through a service symbol,
// 00_AI_RULES.md §1).
type TagLister interface {
	TagsByFile(ctx context.Context, userID string) (map[string][]entity.TagRef, error)
}

// Service is the files module's business-logic core.
type Service struct {
	repo     *Repo
	settings *store.Store
	readDB   *sql.DB
	dataDir  string
	tags     TagLister
	keys     *cryptostream.KeyManager
	migQ     *migrationQueue
	versions VersionArchiver // Phase 5B: injected by the versions module
}

// NewService builds the files service over the dual pools and starts the
// single legacy-encryption migration worker.
func NewService(read, write *sql.DB, settings *store.Store, dataDir string, keys *cryptostream.KeyManager) *Service {
	s := &Service{repo: NewRepo(read, write), settings: settings, readDB: read, dataDir: dataDir, keys: keys}
	s.migQ = newMigrationQueue(s)
	return s
}

// SetTagLister injects the tags module (optional; nil disables tag embeds).
func (s *Service) SetTagLister(t TagLister) { s.tags = t }

// --- creation ----------------------------------------------------------------

// CreateFolderInput is the POST /files/folder body.
type CreateFolderInput struct {
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
}

// CreateFolder makes a new folder under parent (nil = root), rejecting
// duplicate sibling names with 409.
func (s *Service) CreateFolder(ctx context.Context, user *authctx.User, in CreateFolderInput) (*File, error) {
	if err := s.validateFileName(in.Name); err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, user.ID, in.ParentID); err != nil {
		return nil, err
	}
	if dup, err := s.repo.FindSibling(ctx, user.ID, in.ParentID, in.Name); err != nil {
		return nil, apierr.Internal(err)
	} else if dup != nil {
		return nil, apierr.Conflict("already_exists", "an item with this name already exists here")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	f := &File{
		ID: id, UserID: user.ID, ParentID: in.ParentID,
		Name: strings.TrimSpace(in.Name), IsFolder: true,
		CreatedAt: nowUTC(), UpdatedAt: nowUTC(),
	}
	if err := s.repo.Insert(ctx, f); err != nil {
		return nil, mapConstraint(err)
	}
	s.settings.LogActivity(ctx, user.ID, "files.folder_create", f.Name, "")
	return f, nil
}

// NoteInput is the POST /files/note body ("+ New" quick file creation).
type NoteInput struct {
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"` // markdown | text
}

// CreateNote creates an empty .md/.txt file directly (no upload needed).
func (s *Service) CreateNote(ctx context.Context, user *authctx.User, in NoteInput) (*File, error) {
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind == "" {
		kind = "markdown"
	}
	ext, mimeT := ".txt", "text/plain"
	if kind == "markdown" || kind == "md" {
		ext, mimeT = ".md", "text/markdown"
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "untitled" + ext
	}
	if !strings.EqualFold(filepath.Ext(name), ext) {
		name += ext
	}
	if err := s.validateFileName(name); err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, user.ID, in.ParentID); err != nil {
		return nil, err
	}
	if dup, err := s.repo.FindSibling(ctx, user.ID, in.ParentID, name); err != nil {
		return nil, apierr.Internal(err)
	} else if dup != nil {
		return nil, apierr.Conflict("already_exists", "an item with this name already exists here")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	f := &File{
		ID: id, UserID: user.ID, ParentID: in.ParentID, Name: name,
		StorageKey: id, MimeType: mimeT, SizeBytes: 0,
		CreatedAt: nowUTC(), UpdatedAt: nowUTC(),
	}
	// Materialise the blob on disk; notes are encrypted when enabled.
	if err := os.MkdirAll(s.userDir(user.ID), 0o755); err != nil {
		return nil, apierr.Internal(err)
	}
	blobPath := s.blobPath(user.ID, f.StorageKey)
	fh, err := os.OpenFile(blobPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if s.encryptionEnabled(ctx) {
		dek, prefix, info, merr := s.newEncryptionInfo(f.ID)
		if merr != nil {
			fh.Close()
			_ = os.Remove(blobPath)
			return nil, apierr.Internal(merr)
		}
		if _, werr := cryptostream.EncryptStreamToFile(fh, dek, prefix, info.AAD, strings.NewReader("")); werr != nil {
			fh.Close()
			_ = os.Remove(blobPath)
			return nil, apierr.Internal(werr)
		}
		f.EncAlg, f.EncKeyWrapped, f.EncNoncePrefix, f.EncAAD = info.Alg, info.KeyWrapped, info.NoncePrefix, info.AAD
	}
	if err := fh.Close(); err != nil {
		_ = os.Remove(blobPath)
		return nil, apierr.Internal(err)
	}
	if err := s.repo.Insert(ctx, f); err != nil {
		_ = os.Remove(blobPath)
		return nil, mapConstraint(err)
	}
	s.settings.LogActivity(ctx, user.ID, "files.note_create", f.Name, "")
	return f, nil
}

// validateParent ensures the target parent exists, belongs to the user, is
// a live folder (nil parent = root is always valid).
func (s *Service) validateParent(ctx context.Context, userID string, parentID *string) error {
	if parentID == nil {
		return nil
	}
	p, err := s.repo.Get(ctx, userID, *parentID)
	if err != nil {
		return apierr.Internal(err)
	}
	if p == nil || !p.IsFolder || p.TrashedAt != nil {
		return apierr.BadRequest("bad_request", "target folder does not exist")
	}
	return nil
}

// FolderExists reports whether parentID names a live, owned folder. Used
// by the uploads module to validate upload targets (service-symbol
// interaction, 00_AI_RULES.md §1).
func (s *Service) FolderExists(ctx context.Context, userID string, parentID *string) (bool, error) {
	if parentID == nil {
		return true, nil
	}
	f, err := s.repo.Get(ctx, userID, *parentID)
	if err != nil {
		return false, apierr.Internal(err)
	}
	return f != nil && f.IsFolder && f.TrashedAt == nil, nil
}

// GuessMime maps a filename to its stored MIME hint (exported for the
// uploads module).
func GuessMime(name string) string { return guessMime(name) }

// mapConstraint turns the sibling unique-index violation into a clean 409.
func mapConstraint(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique constraint") || strings.Contains(msg, "uniq_files_sibling") {
		return apierr.Conflict("already_exists", "an item with this name already exists here")
	}
	return apierr.Internal(err)
}

// guessMime maps a filename extension to a MIME type (server-side hint for
// previews and type filters; unknown → application/octet-stream).
func guessMime(name string) string {
	if ext := strings.ToLower(filepath.Ext(name)); ext != "" {
		if t := mime.TypeByExtension(ext); t != "" {
			// Strip any "; charset=…" parameters for stable storage.
			if i := strings.IndexByte(t, ';'); i >= 0 {
				t = t[:i]
			}
			return t
		}
	}
	return "application/octet-stream"
}

// ErrNotFound is the shared "no such file for this user" error.
var ErrNotFound = apierr.NotFound("not_found", "file or folder not found")

// mustGet loads an owned, non-nil file or returns ErrNotFound.
func (s *Service) mustGet(ctx context.Context, userID, id string) (*File, error) {
	f, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if f == nil {
		return nil, ErrNotFound
	}
	return f, nil
}
