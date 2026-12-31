// Uploads chunk I/O — direct-offset single .part file engine.
// Every chunk PUT streams into data/tmp/uploads/{id}.part at the exact
// offset index*chunk_size through the adaptive profile buffer with WriteAt.
// No chunk is ever fully buffered in RAM, and completion is an O(1) atomic
// rename (zero merge pass) so 50 GB files commit in milliseconds.
// Phase 6C crash-hardening: every acknowledged chunk is fsync'd (fh.Sync)
// BEFORE the handler marks it received and returns 200, so a hard kill -9
// mid-upload can never lose or corrupt an acknowledged chunk.
package uploads

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"syscall"

	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/fsopt"
)

// copyBufferSize is the canonical 32KB streaming buffer.
const copyBufferSize = 32 * 1024

// partFileMode keeps every stored blob non-executable (0640).
const partFileMode os.FileMode = 0o640

// ChunkCount is the number of chunks a total_size splits into.
func ChunkCount(totalSize, chunkSize int64) int {
	if totalSize <= 0 {
		return 0
	}
	n := totalSize / chunkSize
	if totalSize%chunkSize != 0 {
		n++
	}
	return int(n)
}

// ExpectedChunkSize is the byte size chunk i must have.
func ExpectedChunkSize(totalSize, chunkSize int64, index, count int) int64 {
	if index == count-1 {
		return totalSize - chunkSize*int64(count-1)
	}
	return chunkSize
}

// CreatePartFile creates the single empty .part file for a session (0640).
func CreatePartFile(path string) error {
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, partFileMode)
	if err != nil {
		return err
	}
	return fh.Close()
}

// PreallocPartFile pre-allocates reserveSize contiguous bytes inside the
// existing .part file (Phase 6A: zero HDD fragmentation + instant rename).
func PreallocPartFile(path string, reserveSize int64) error {
	if reserveSize <= 0 {
		return nil
	}
	fh, err := os.OpenFile(path, os.O_RDWR, partFileMode)
	if err != nil {
		return err
	}
	defer fh.Close()
	return preallocFile(fh, reserveSize)
}

// WriteChunkAt streams the request body into the .part file at offset.
// It never holds more than one buffer in memory — bufSize is the adaptive
// profile stream buffer (256 KB on HDD, 64 KB on SSD). Returns the exact
// byte count written; the caller compares it to the expected chunk size.
func WriteChunkAt(path string, offset, expected int64, body io.Reader, bufSize int) (int64, error) {
	fh, err := os.OpenFile(path, os.O_RDWR, partFileMode)
	if err != nil {
		return 0, err
	}
	defer fh.Close()

	// Phase 8C-2: zero-churn pooled buffer (256 KB HDD / 64 KB SSD).
	buf := fsopt.GetBuffer(bufSize)
	defer fsopt.PutBuffer(buf)
	var written int64
	for {
		n, rerr := body.Read(buf)
		if n > 0 {
			if written+int64(n) > expected {
				return written, fmt.Errorf("chunk exceeds expected size %d", expected)
			}
			if _, werr := fh.WriteAt(buf[:n], offset+written); werr != nil {
				return written, werr
			}
			written += int64(n)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return written, rerr
		}
	}
	if written != expected {
		return written, fmt.Errorf("chunk too short: got %d bytes, want %d", written, expected)
	}
	// Phase 6C: flush the acknowledged chunk bytes to the disk before the
	// handler persists received_chunks and returns 200 (kill -9 safe).
	if err := fh.Sync(); err != nil {
		return written, err
	}
	return written, nil
}

// MissingChunks returns the indexes in 0..count-1 not present in received.
func MissingChunks(received []int, count int) []int {
	have := make(map[int]bool, len(received))
	for _, i := range received {
		have[i] = true
	}
	missing := make([]int, 0, 4)
	for i := 0; i < count; i++ {
		if !have[i] {
			missing = append(missing, i)
		}
	}
	sort.Ints(missing)
	return missing
}

// CommitPart moves the finished .part file to its final storage path with
// an O(1) atomic rename. Only if the rename crosses a filesystem boundary
// does it fall back to a 32KB buffered stream copy.
func CommitPart(partPath, dstPath string) error {
	if err := os.Rename(partPath, dstPath); err == nil {
		_ = os.Chmod(dstPath, partFileMode)
		return nil
	} else if !errors.Is(err, syscall.EXDEV) && !isCrossDevice(err) {
		return err
	}
	in, err := os.Open(partPath)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, partFileMode)
	if err != nil {
		return err
	}
	buf := make([]byte, copyBufferSize) // commit fallback: canonical 32 KB
	_, cerr := io.CopyBuffer(out, in, buf)
	if closeErr := out.Close(); cerr == nil {
		cerr = closeErr
	}
	if cerr == nil {
		_ = os.Remove(partPath)
	}
	return cerr
}

func isCrossDevice(err error) bool {
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		return errors.Is(linkErr.Err, syscall.EXDEV)
	}
	return false
}

// FileSHA256 streams one file through a 32KB buffer and returns its hex
// SHA-256 digest (used by the bounded 1-worker background hash queue).
func FileSHA256(path string) (string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer fh.Close()
	hasher := sha256.New()
	buf := make([]byte, copyBufferSize)
	if _, err := io.CopyBuffer(hasher, fh, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// encryptChunk unwraps the session DEK and streams one plaintext chunk into
// the .part file through 64 KB AES-256-GCM blocks at the exact cipher offset.
func (s *Service) encryptChunk(sess *Session, offset, expected int64, body io.Reader) (int64, error) {
	if s.keys == nil {
		return 0, errors.New("master key not loaded")
	}
	if offset%cryptostream.PlainBlockSize != 0 {
		return 0, errors.New("encrypted chunk offset is not 64 KB aligned")
	}
	dek, err := s.keys.UnwrapDEK(sess.EncKeyWrapped)
	if err != nil {
		return 0, err
	}
	prefix, err := cryptostream.NoncePrefixFromHex(sess.EncNoncePrefix)
	if err != nil {
		return 0, err
	}
	return WriteEncryptedChunkAt(sess.TempPath, dek, prefix, sess.EncAAD, offset, expected, body)
}

// WriteEncryptedChunkAt streams one chunk body into the .part file through
// the 64 KB AES-256-GCM chunk encryptor at ciphertext block offsets.
// Phase 6C: the finished chunk is fsync'd before returning so an
// acknowledged encrypted chunk survives a hard kill -9.
func WriteEncryptedChunkAt(path string, dek []byte, prefix [4]byte, aad string, plainOffset, expected int64, body io.Reader) (int64, error) {
	fh, err := os.OpenFile(path, os.O_RDWR, partFileMode)
	if err != nil {
		return 0, err
	}
	defer fh.Close()
	n, err := cryptostream.EncryptChunkAt(fh, dek, prefix, aad, plainOffset, body, expected)
	if err != nil {
		return n, err
	}
	if serr := fh.Sync(); serr != nil {
		return n, serr
	}
	return n, nil
}

// -z session writer routing lives in zchunks.go (300-line budget split).

// FileSHA256Encrypted hashes the plaintext of an encrypted blob by streaming
// it through the 64 KB block ReadSeeker — never buffering the file in RAM.
// alg selects the v1 fixed-block or v2 selective-compression layout.
func FileSHA256Encrypted(path, alg string, keys *cryptostream.KeyManager, wrapped, nonceHex, aad string, plainSize int64) (string, error) {
	if keys == nil {
		return "", errors.New("master key not loaded")
	}
	dek, err := keys.UnwrapDEK(wrapped)
	if err != nil {
		return "", err
	}
	prefix, err := cryptostream.NoncePrefixFromHex(nonceHex)
	if err != nil {
		return "", err
	}
	fh, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer fh.Close()
	rs, err := cryptostream.NewReadSeekerFor(alg, fh, dek, prefix, aad, plainSize)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	buf := make([]byte, cryptostream.PlainBlockSize)
	if _, err := io.CopyBuffer(hasher, rs, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// RemovePartFile deletes a session's .part file (best-effort).
func RemovePartFile(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}
