// Upload init + Phase 4A upload guardrails. Split from service.go so every
// file stays within the 300-line budget. Policy checks (max single-file
// size, blocked extensions) run before quota/disk/session checks.
package uploads

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/diskfree"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/quota"
	"aetherdrive/internal/pkg/store"
)

// validateFilename rejects traversal, separators, null bytes, control
// characters, and names longer than 255 bytes (never silently strips).
// The Windows-filename rule (settings-driven) is applied by the caller via
// checkWindowsFilename.
func validateFilename(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > MaxFilenameLen {
		return "", apierr.BadRequest("bad_request", "filename must be 1-255 bytes")
	}
	if name == "." || name == ".." || strings.Contains(name, "..") {
		return "", apierr.BadRequest("bad_request", "filename must not contain path traversal")
	}
	if strings.ContainsAny(name, `/\`) {
		return "", apierr.BadRequest("bad_request", "filename must not contain path separators")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "", apierr.BadRequest("bad_request", "filename contains control characters")
		}
	}
	return name, nil
}

// checkWindowsFilename applies the opt-in Windows filename rule.
func (s *Service) checkWindowsFilename(ctx context.Context, name string) error {
	if s.settings == nil {
		return nil
	}
	if enforce, err := s.settings.BoolSetting(ctx, store.KeyEnforceWindowsNames); err == nil && enforce {
		return files.ValidateWindowsName(name)
	}
	return nil
}

// checkUploadPolicy enforces the admin-configured Phase 4A guardrails:
// max_file_size_mb (0 = unlimited) and blocked_extensions (case-insensitive).
func (s *Service) checkUploadPolicy(ctx context.Context, name string, totalSize int64) error {
	if s.settings == nil {
		return nil
	}
	maxStr, err := s.settings.Setting(ctx, store.KeyMaxFileSizeMB)
	if err != nil {
		return apierr.Internal(err)
	}
	maxMB, _ := strconv.ParseInt(strings.TrimSpace(maxStr), 10, 64)
	if maxMB > 0 && totalSize > maxMB*1024*1024 {
		return apierr.New(413, "FILE_TOO_LARGE",
			fmt.Sprintf("file exceeds the maximum allowed size of %d MB", maxMB))
	}
	blockedStr, err := s.settings.Setting(ctx, store.KeyBlockedExtensions)
	if err != nil {
		return apierr.Internal(err)
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext != "" {
		for _, part := range strings.Split(blockedStr, ",") {
			if strings.ToLower(strings.TrimSpace(part)) == ext {
				return apierr.New(403, "EXTENSION_BLOCKED",
					"files with extension "+ext+" are blocked by the administrator")
			}
		}
	}
	return nil
}

// Init opens a resumable upload session after validation, Phase 4A upload
// policy, session-cap, hard-quota, and disk free-space checks.
func (s *Service) Init(ctx context.Context, user *authctx.User, in InitInput) (*InitResult, error) {
	name, err := validateFilename(in.Filename)
	if err != nil {
		return nil, err
	}
	if in.TotalSize < 0 {
		return nil, apierr.BadRequest("bad_request", "invalid total_size")
	}
	if err := s.checkUploadPolicy(ctx, name, in.TotalSize); err != nil {
		return nil, err
	}
	if err := s.checkWindowsFilename(ctx, name); err != nil {
		return nil, err
	}
	chunkSize := in.ChunkSize
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
		if in.TotalSize > LargeFileThreshold {
			chunkSize = LargeChunkSize
		}
	}
	if chunkSize < MinChunkSize || chunkSize > MaxChunkSize {
		return nil, apierr.BadRequest("bad_request", "chunk_size out of bounds (1MB-32MB)")
	}
	// Encrypted chunk offsets must be exact 64 KB multiples. Standard sizes
	// (1/5/8/16/32 MB) already satisfy this; round unusual values up.
	chunkSize = ((chunkSize + cryptostream.PlainBlockSize - 1) / cryptostream.PlainBlockSize) * cryptostream.PlainBlockSize
	ok, err := s.filesSvc.FolderExists(ctx, user.ID, in.ParentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apierr.BadRequest("bad_request", "target folder does not exist")
	}

	// Max 5 concurrent active upload sessions per user (anti-flood).
	now := time.Now().UTC()
	active, err := s.repo.CountActive(ctx, user.ID, now.Format(time.RFC3339))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if active >= MaxActiveSessions {
		return nil, apierr.New(429, "too_many_uploads",
			"too many active upload sessions — wait for or cancel an existing upload")
	}

	// HARD QUOTA — reserved bytes of in-flight uploads count against the limit.
	used, limit, err := quota.UsedAndQuota(ctx, s.readDB, user.ID)
	if err != nil {
		return nil, err
	}
	reserved, err := quota.Reserved(ctx, s.readDB, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := quota.Check(used, reserved, in.TotalSize, limit); err != nil {
		return nil, err
	}

	// Disk free-space safety floor: never let an upload fill the OS disk.
	freeBytes, _, err := diskfree.Statfs(s.dataDir)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if freeBytes-in.TotalSize < DiskSafetyFloor {
		return nil, apierr.New(507, "insufficient_storage",
			"not enough free disk space (512 MB safety margin required)")
	}

	id, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	partPath := filepath.Join(s.tmpRoot, id+".part")
	if err := os.MkdirAll(s.tmpRoot, 0o755); err != nil {
		return nil, apierr.Internal(err)
	}
	if err := CreatePartFile(partPath); err != nil {
		return nil, apierr.Internal(err)
	}

	encOn := false
	compOn := true
	if s.settings != nil {
		if v, berr := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest); berr == nil && v {
			encOn = true
		}
		if v, berr := s.settings.BoolSetting(ctx, store.KeyCompressionEnabled); berr == nil {
			compOn = v
		}
	}
	var encAlg, encWrapped, encNonce, encAAD string
	if encOn {
		if s.keys == nil {
			RemovePartFile(partPath)
			return nil, apierr.Internal(errors.New("master key not loaded"))
		}
		_, prefix, wrapped, merr := s.keys.GenerateFileMaterial()
		if merr != nil {
			RemovePartFile(partPath)
			return nil, apierr.Internal(merr)
		}
		// Phase 6A selective compression, restart/parallel-safe by design:
		// -z (sequential-append + trailer index) is used ONLY for single-chunk
		// compressible files. Multi-chunk uploads (2 parallel XHR workers,
		// out-of-order delivery, pause/resume across restarts) always stay on
		// the deterministic fixed-offset v1 layout, whose cipher offset is a
		// pure function of the block index — resumable after any restart with
		// zero index state. Single-chunk -z additionally persists its index
		// to a sidecar (cryptostream.ZWriter) so even it survives restarts.
		if compOn && ChunkCount(in.TotalSize, chunkSize) == 1 &&
			cryptostream.ShouldCompress(name, files.GuessMime(name)) {
			encAlg = cryptostream.AlgorithmZ
		} else {
			encAlg = cryptostream.Algorithm
		}
		encWrapped = wrapped
		encNonce = cryptostream.NoncePrefixToHex(prefix)
		encAAD = id
	}

	// Phase 6A: contiguous pre-allocation of the exact final size — zero HDD
	// fragmentation and a 0 ms instant rename on /complete. Encrypted files
	// reserve the worst-case cipher size; legacy plaintext reserves plainSize
	// (Complete() verifies on-disk size against total_size, so over-reserving
	// plaintext parts would make every plaintext upload fail verification).
	// Best-effort: a filesystem without fallocate keeps the sparse fallback.
	reserve := in.TotalSize
	if encAlg != "" {
		reserve = cryptostream.ExpectedCipherSize(in.TotalSize)
	}
	_ = PreallocPartFile(partPath, reserve)

	sess := &Session{
		ID: id, UserID: user.ID, ParentID: in.ParentID, Filename: name,
		TotalSize: in.TotalSize, ChunkSize: chunkSize,
		ReceivedChunks: []int{}, TempPath: partPath,
		ExpiresAt: now.Add(SessionTTL).Format(time.RFC3339),
		CreatedAt: now.Format(time.RFC3339),
		EncAlg:    encAlg, EncKeyWrapped: encWrapped,
		EncNoncePrefix: encNonce, EncAAD: encAAD,
	}
	if err := s.repo.Insert(ctx, sess); err != nil {
		RemovePartFile(partPath)
		return nil, apierr.Internal(err)
	}
	return &InitResult{
		UploadID:               id,
		ChunkSize:              chunkSize,
		ChunkCount:             ChunkCount(in.TotalSize, chunkSize),
		RecommendedConcurrency: s.concurrency(ctx),
		ExpiresAt:              sess.ExpiresAt,
	}, nil
}
