// Uploads service: the 50 GB-safe direct-offset upload engine.
//
// Lifecycle: init (validation + quota + disk floor + session cap → one
// .part file) → N parallel chunk PUTs streamed with WriteAt at exact
// offsets → complete (verify + O(1) atomic rename + one DB transaction,
// SHA-256 deferred to a bounded 1-worker queue) or abort.
package uploads

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aetherdrive/internal/config"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/store"
)

// Engine tuning constants (sizes are int64 bytes everywhere).
const (
	DefaultChunkSize   = 8 * 1024 * 1024  // 8 MB default
	LargeChunkSize     = 16 * 1024 * 1024 // 16 MB for files > 2 GB
	LargeFileThreshold = 2 * 1024 * 1024 * 1024
	MinChunkSize       = 1 * 1024 * 1024  // 1 MB floor
	MaxChunkSize       = 32 * 1024 * 1024 // 32 MB ceiling
	SessionTTL         = 24 * time.Hour
	MaxFilenameLen     = 255
	MaxActiveSessions  = 5
	DiskSafetyFloor    = 512 * 1024 * 1024 // never let an upload fill the OS disk
)

// ErrNotFound is the shared "no such upload session" error.
var ErrNotFound = apierr.NotFound("upload_not_found", "upload session not found or expired")

// Service is the uploads module's business-logic core.
type Service struct {
	repo        *Repo
	filesSvc    *files.Service
	readDB      *sql.DB
	settings    *store.Store // Phase 4A upload guardrails (size/extension policy)
	dataDir     string
	tmpRoot     string // data/tmp/uploads
	storageRoot string // data/storage/users
	hashQ       *HashQueue
	keys        *cryptostream.KeyManager
	profile     *config.Resolver  // Phase 6A adaptive HDD/SSD I/O profile
	notify      notifier.Notifier // Phase 6A dual-role notification center
	zMu         sync.Mutex        // serializes -z writer creation per session
	zWriters    sync.Map          // session ID → *zHolder (compression index)
}

// NewService builds the uploads service and starts its single hash worker.
// profile resolves the adaptive HDD/SSD I/O profile (Phase 6A).
func NewService(read, write *sql.DB, filesSvc *files.Service, dataDir string, settings *store.Store, keys *cryptostream.KeyManager, profile *config.Resolver) *Service {
	s := &Service{
		repo:        NewRepo(read, write),
		filesSvc:    filesSvc,
		readDB:      read,
		settings:    settings,
		dataDir:     dataDir,
		tmpRoot:     filepath.Join(dataDir, "tmp", "uploads"),
		storageRoot: filepath.Join(dataDir, "storage", "users"),
		keys:        keys,
		profile:     profile,
	}
	s.hashQ = NewHashQueue(keys, func(userID, fileID, sha string) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := filesSvc.SetSHA256(ctx, userID, fileID, sha); err != nil {
			_ = err
		}
	})
	return s
}

// InitInput is the POST /uploads/init body.
type InitInput struct {
	ParentID  *string `json:"parent_id"`
	Filename  string  `json:"filename"`
	TotalSize int64   `json:"total_size"`
	ChunkSize int64   `json:"chunk_size"`
}

// InitResult is the POST /uploads/init response body.
type InitResult struct {
	UploadID               string `json:"upload_id"`
	ChunkSize              int64  `json:"chunk_size"`
	ChunkCount             int    `json:"chunk_count"`
	RecommendedConcurrency int    `json:"recommended_concurrency"`
	ExpiresAt              string `json:"expires_at"`
}

// StatusResult is the GET /uploads/{id}/status response body.
type StatusResult struct {
	UploadID       string `json:"upload_id"`
	TotalSize      int64  `json:"total_size"`
	ChunkSize      int64  `json:"chunk_size"`
	ChunkCount     int    `json:"chunk_count"`
	ReceivedChunks         []int  `json:"received_chunks"`
	MissingChunks          []int  `json:"missing_chunks"`
	RecommendedConcurrency int    `json:"recommended_concurrency"`
	ExpiresAt              string `json:"expires_at"`
}

// SetNotifier injects the Phase 6A notification service (optional).
func (s *Service) SetNotifier(n notifier.Notifier) { s.notify = n }

// bufSize returns the adaptive stream buffer for the resolved storage
// profile: 256 KB track-aligned on HDD, 64 KB on SSD (32 KB fallback).
func (s *Service) bufSize(ctx context.Context) int {
	if s.profile == nil {
		return copyBufferSize
	}
	return s.profile.Get(ctx).StreamBufferBytes
}

// concurrency returns the profile's parallel chunk upload hint: 1 on HDD
// (strictly sequential disk writes, no platter head thrash), 2 on SSD.
func (s *Service) concurrency(ctx context.Context) int {
	if s.profile == nil {
		return 2
	}
	return s.profile.Get(ctx).RecommendedConcurrency
}

// Init and validateFilename live in service_init.go (Phase 4A split).

// WriteChunk streams one chunk body directly into the .part file at its
// exact byte offset (zero full-chunk RAM buffering).
func (s *Service) WriteChunk(ctx context.Context, user *authctx.User, id string, index int, body io.Reader) (int64, error) {
	sess, err := s.getOwned(ctx, user.ID, id)
	if err != nil {
		return 0, err
	}
	count := ChunkCount(sess.TotalSize, sess.ChunkSize)
	if index < 0 || index >= count {
		return 0, apierr.BadRequest("bad_request", "chunk index out of range")
	}
	expected := ExpectedChunkSize(sess.TotalSize, sess.ChunkSize, index, count)
	offset := int64(index) * sess.ChunkSize
	var (
		n    int64
		werr error
	)
	switch sess.EncAlg {
	case cryptostream.AlgorithmZ:
		n, werr = s.writeZChunk(sess, offset, expected, body)
	case cryptostream.Algorithm:
		n, werr = s.encryptChunk(sess, offset, expected, body)
	default:
		n, werr = WriteChunkAt(sess.TempPath, offset, expected, body, s.bufSize(ctx))
	}
	if werr != nil {
		msg := werr.Error()
		if strings.Contains(msg, "too short") {
			return 0, apierr.BadRequest("bad_request", msg)
		}
		if strings.Contains(msg, "exceeds expected") {
			return 0, apierr.New(413, "chunk_too_large", msg)
		}
		return 0, apierr.Internal(werr)
	}
	if err := s.repo.MarkChunkReceived(ctx, user.ID, id, index); err != nil {
		return 0, apierr.Internal(err)
	}
	return n, nil
}

// Status reports received/missing chunks so interrupted uploads resume
// without re-uploading finished chunks.
func (s *Service) Status(ctx context.Context, user *authctx.User, id string) (*StatusResult, error) {
	sess, err := s.getOwned(ctx, user.ID, id)
	if err != nil {
		return nil, err
	}
	count := ChunkCount(sess.TotalSize, sess.ChunkSize)
	missing := MissingChunks(sess.ReceivedChunks, count)
	return &StatusResult{
		UploadID:       sess.ID,
		TotalSize:      sess.TotalSize,
		ChunkSize:      sess.ChunkSize,
		ChunkCount:     count,
		ReceivedChunks:         sess.ReceivedChunks,
		MissingChunks:          missing,
		RecommendedConcurrency: s.concurrency(ctx),
		ExpiresAt:              sess.ExpiresAt,
	}, nil
}

// Complete verifies the upload, atomically renames .part into storage
// (O(1) even for 50 GB), commits the files row + quota in one transaction,
// and enqueues SHA-256 on the single background worker.
func (s *Service) Complete(ctx context.Context, user *authctx.User, id string) (*files.File, error) {
	sess, err := s.getOwned(ctx, user.ID, id)
	if err != nil {
		return nil, err
	}
	count := ChunkCount(sess.TotalSize, sess.ChunkSize)
	if missing := MissingChunks(sess.ReceivedChunks, count); len(missing) > 0 {
		return nil, apierr.Conflict("upload_incomplete",
			"missing chunks: "+itoaList(missing))
	}
	fi, err := os.Stat(sess.TempPath)
	if err != nil {
		return nil, apierr.Conflict("upload_incomplete", "upload data file is missing")
	}
	if sess.EncAlg == cryptostream.AlgorithmZ {
		// Variable-size compressed blocks: seal the trailer index + footer and
		// truncate the pre-allocated reserve away (instant rename follows).
		if err := s.finishZWriter(sess); err != nil {
			return nil, err
		}
	} else {
		expectedDisk := sess.TotalSize
		if sess.EncAlg == cryptostream.Algorithm {
			expectedDisk = cryptostream.ExpectedCipherSize(sess.TotalSize)
		}
		if fi.Size() != expectedDisk {
			return nil, apierr.Conflict("upload_incomplete",
				"upload size does not match total_size")
		}
	}

	fileID, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	dstDir := filepath.Join(s.storageRoot, user.ID)
	if err := os.MkdirAll(dstDir, 0o750); err != nil {
		return nil, apierr.Internal(err)
	}
	dst := filepath.Join(dstDir, fileID)
	if err := CommitPart(sess.TempPath, dst); err != nil {
		return nil, apierr.Internal(err)
	}

	f, err := s.filesSvc.FinalizeUploadedFile(ctx, user, files.FinalizeParams{
		UserID:         user.ID,
		ParentID:       sess.ParentID,
		Name:           sess.Filename,
		StorageKey:     fileID,
		SizeBytes:      sess.TotalSize,
		SHA256:         "", // computed asynchronously by the 1-worker queue
		MimeType:       files.GuessMime(sess.Filename),
		EncAlg:         sess.EncAlg,
		EncKeyWrapped:  sess.EncKeyWrapped,
		EncNoncePrefix: sess.EncNoncePrefix,
		EncAAD:         sess.EncAAD,
	})
	if err != nil {
		_ = os.Remove(dst) // orphan blob cleanup (e.g. 409 name collision)
		return nil, err
	}

	_ = s.repo.Delete(ctx, user.ID, id)
	// Phase 5B: on a same-name overwrite the row id differs from the blob
	// key — always hash against the returned row id.
	s.hashQ.Enqueue(user.ID, f.ID, dst, sess.EncAlg, sess.EncKeyWrapped,
		sess.EncNoncePrefix, sess.EncAAD, sess.TotalSize)
	s.maybeQuotaWarning(ctx, user.ID)
	return f, nil
}
