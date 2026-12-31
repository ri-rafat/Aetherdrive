// Files encryption-at-rest helpers: envelope material generation, decrypting
// readers, stats, and legacy migration entry points. All reads stream in
// 64 KB blocks through the cryptostream package — never whole-file RAM.
package files

import (
	"context"
	"fmt"
	"io"
	"os"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/store"
)

// EncryptionInfo is the envelope metadata stored on a file row.
type EncryptionInfo struct {
	Alg         string
	KeyWrapped  string
	NoncePrefix string
	AAD         string
}

// EncryptionStats aggregates instance-wide encryption coverage.
type EncryptionStats struct {
	EncryptedFilesCount  int64 `json:"encrypted_files_count"`
	LegacyPlaintextCount int64 `json:"legacy_plaintext_count"`
	EncryptedBytes       int64 `json:"encrypted_bytes"`
	PlaintextBytes       int64 `json:"plaintext_bytes"`
}

// encryptionEnabled reports the live encryption_at_rest setting.
func (s *Service) encryptionEnabled(ctx context.Context) bool {
	if s.settings == nil || s.keys == nil {
		return false
	}
	on, err := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest)
	return err == nil && on
}

// newEncryptionInfo generates a fresh per-file DEK + nonce prefix and wraps
// the DEK with the master KEK. aadContext binds every block to this file.
func (s *Service) newEncryptionInfo(aadContext string) ([]byte, [4]byte, EncryptionInfo, error) {
	var prefix [4]byte
	var info EncryptionInfo
	if s.keys == nil {
		return nil, prefix, info, fmt.Errorf("master key not loaded")
	}
	dek, prefix, wrapped, err := s.keys.GenerateFileMaterial()
	if err != nil {
		return nil, prefix, info, err
	}
	info = EncryptionInfo{
		Alg:         cryptostream.Algorithm,
		KeyWrapped:  wrapped,
		NoncePrefix: cryptostream.NoncePrefixToHex(prefix),
		AAD:         aadContext,
	}
	return dek, prefix, info, nil
}

// decryptReadSeeker returns fh directly for legacy plaintext files, or a
// random-access decrypting io.ReadSeeker for encrypted files (v1 fixed
// blocks or v2 selective-compression blocks — backward compatible).
func (s *Service) decryptReadSeeker(fh *os.File, f *File) (io.ReadSeeker, error) {
	if f.EncAlg == "" {
		return fh, nil
	}
	if s.keys == nil {
		return nil, fmt.Errorf("master key not loaded")
	}
	dek, err := s.keys.UnwrapDEK(f.EncKeyWrapped)
	if err != nil {
		return nil, err
	}
	prefix, err := cryptostream.NoncePrefixFromHex(f.EncNoncePrefix)
	if err != nil {
		return nil, err
	}
	return cryptostream.NewReadSeekerFor(f.EncAlg, fh, dek, prefix, f.EncAAD, f.SizeBytes)
}

// decryptReader is the io.Reader form used by copy and ZIP streaming.
func (s *Service) decryptReader(fh *os.File, f *File) (io.Reader, error) {
	return s.decryptReadSeeker(fh, f)
}

// probeFirstBlock authenticates the first 64 KB block before HTTP headers
// are written, so a tampered blob fails with a clean error response.
func probeFirstBlock(rs io.ReadSeeker, plainSize int64) error {
	if plainSize <= 0 {
		return nil
	}
	var one [1]byte
	if _, err := rs.Read(one[:]); err != nil {
		return err
	}
	_, err := rs.Seek(0, io.SeekStart)
	return err
}

// openDecoder wraps a blob file for HTTP serving, verifying the first
// ciphertext block before any response header is written.
func (s *Service) openDecoder(fh *os.File, f *File) (io.ReadSeeker, error) {
	if f.EncAlg == "" {
		return fh, nil
	}
	rs, err := s.decryptReadSeeker(fh, f)
	if err != nil {
		return nil, err
	}
	if err := probeFirstBlock(rs, f.SizeBytes); err != nil {
		return nil, err
	}
	return rs, nil
}

// copyFileBlob duplicates one blob. Encrypted sources (or copies while
// encryption_at_rest is on) always receive a brand-new independent DEK and
// stream-decrypt → stream-encrypt in 64 KB blocks.
func (s *Service) copyFileBlob(ctx context.Context, src *File, newFileID, srcPath, dstPath string, dstRow *File) error {
	if s.keys == nil || (src.EncAlg == "" && !s.encryptionEnabled(ctx)) {
		_, err := copyStreamBlob(srcPath, dstPath)
		return err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	reader, err := s.decryptReader(in, src)
	if err != nil {
		return err
	}
	dek, prefix, info, err := s.newEncryptionInfo(newFileID)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	plain, werr := cryptostream.EncryptStreamToFile(out, dek, prefix, info.AAD, reader)
	if cerr := out.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	if plain != src.SizeBytes {
		return fmt.Errorf("copy read %d plaintext bytes, want %d", plain, src.SizeBytes)
	}
	dstRow.EncAlg, dstRow.EncKeyWrapped = info.Alg, info.KeyWrapped
	dstRow.EncNoncePrefix, dstRow.EncAAD = info.NoncePrefix, info.AAD
	return nil
}

// EncryptionStats counts encrypted vs legacy plaintext files and bytes.
func (s *Service) EncryptionStats(ctx context.Context) (*EncryptionStats, error) {
	var st EncryptionStats
	err := s.repo.Read.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN is_folder = 0 AND enc_alg <> '' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_folder = 0 AND enc_alg = '' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_folder = 0 AND enc_alg <> '' THEN size_bytes ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_folder = 0 AND enc_alg = '' THEN size_bytes ELSE 0 END), 0)
		FROM files`).
		Scan(&st.EncryptedFilesCount, &st.LegacyPlaintextCount, &st.EncryptedBytes, &st.PlaintextBytes)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	return &st, nil
}

// Migrating reports whether a legacy migration job is queued or running.
func (s *Service) Migrating() bool { return s.migQ != nil && s.migQ.Active() }

// StartLegacyMigration enqueues the single-worker background migration of
// all legacy plaintext blobs. Idempotent: returns 0 when one is active or
// when no legacy file exists.
func (s *Service) StartLegacyMigration() (int, error) {
	if s.migQ == nil {
		return 0, fmt.Errorf("migration queue not initialised")
	}
	return s.migQ.Start()
}
