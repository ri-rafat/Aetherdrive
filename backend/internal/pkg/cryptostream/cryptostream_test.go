package cryptostream

import (
	"bytes"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func testKeyManager(t *testing.T) *KeyManager {
	t.Helper()
	km, err := LoadKeyManager(t.TempDir())
	if err != nil {
		t.Fatalf("LoadKeyManager: %v", err)
	}
	if !km.Loaded() || km.KeySource() != "file" {
		t.Fatalf("unexpected key manager state: loaded=%v source=%q", km.Loaded(), km.KeySource())
	}
	return km
}

func randBytes(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return b
}

func roundTripFile(t *testing.T, plain []byte) (dir, path string, dek []byte, prefix [4]byte, aad string) {
	t.Helper()
	km := testKeyManager(t)
	var wrapped string
	var err error
	dek, prefix, wrapped, err = km.GenerateFileMaterial()
	if err != nil {
		t.Fatalf("GenerateFileMaterial: %v", err)
	}
	if got, err := km.UnwrapDEK(wrapped); err != nil || !bytes.Equal(got, dek) {
		t.Fatalf("UnwrapDEK mismatch: err=%v", err)
	}
	aad = "file-roundtrip"
	dir = t.TempDir()
	path = filepath.Join(dir, "blob")
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o640)
	if err != nil {
		t.Fatalf("create blob: %v", err)
	}
	n, err := EncryptStreamToFile(fh, dek, prefix, aad, bytes.NewReader(plain))
	if err != nil {
		t.Fatalf("EncryptStreamToFile: %v", err)
	}
	if n != int64(len(plain)) {
		t.Fatalf("EncryptStreamToFile wrote %d plain bytes, want %d", n, len(plain))
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("close blob: %v", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat blob: %v", err)
	}
	if fi.Size() != ExpectedCipherSize(int64(len(plain))) {
		t.Fatalf("cipher file size %d, want %d", fi.Size(), ExpectedCipherSize(int64(len(plain))))
	}
	return dir, path, dek, prefix, aad
}

func readAllPlain(t *testing.T, path string, dek []byte, prefix [4]byte, aad string, plainSize int64) ([]byte, error) {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open blob: %v", err)
	}
	defer fh.Close()
	rs, err := NewReadSeeker(fh, dek, prefix, aad, plainSize)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(rs)
}

func TestRoundTripSizes(t *testing.T) {
	for _, size := range []int{0, 137, PlainBlockSize, PlainBlockSize + 1, 3*PlainBlockSize + 500} {
		plain := randBytes(t, size)
		_, path, dek, prefix, aad := roundTripFile(t, plain)
		got, err := readAllPlain(t, path, dek, prefix, aad, int64(size))
		if err != nil {
			t.Fatalf("size %d: read: %v", size, err)
		}
		if !bytes.Equal(got, plain) {
			t.Fatalf("size %d: round-trip mismatch (got %d bytes)", size, len(got))
		}
	}
}

func TestEncryptChunkAtOutOfOrder5MB(t *testing.T) {
	km := testKeyManager(t)
	dek, prefix, wrapped, err := km.GenerateFileMaterial()
	if err != nil {
		t.Fatalf("GenerateFileMaterial: %v", err)
	}
	if _, err := km.UnwrapDEK(wrapped); err != nil {
		t.Fatalf("UnwrapDEK: %v", err)
	}

	const chunkSize = 1024 * 1024 // exact multiple of 64 KB
	plain := randBytes(t, 5*1024*1024+12345)
	aad := "upload-chunked-5mb"
	path := filepath.Join(t.TempDir(), "chunked.part")
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o640)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}

	// Write chunks out of order (3, 0, 5, 1, 4, 2).
	order := []int{3, 0, 5, 1, 4, 2}
	for _, idx := range order {
		start := idx * chunkSize
		end := start + chunkSize
		if end > len(plain) {
			end = len(plain)
		}
		if start >= len(plain) {
			continue
		}
		part := bytes.NewReader(plain[start:end])
		n, err := EncryptChunkAt(fh, dek, prefix, aad, int64(start), part, int64(end-start))
		if err != nil {
			t.Fatalf("EncryptChunkAt chunk %d: %v", idx, err)
		}
		if n != int64(end-start) {
			t.Fatalf("chunk %d wrote %d, want %d", idx, n, end-start)
		}
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if fi.Size() != ExpectedCipherSize(int64(len(plain))) {
		t.Fatalf("disk size %d, want %d", fi.Size(), ExpectedCipherSize(int64(len(plain))))
	}
	got, err := readAllPlain(t, path, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("out-of-order 5MB round-trip mismatch")
	}

	// Non-aligned offset must be rejected.
	if _, err := EncryptChunkAt(fh, dek, prefix, aad, 123, bytes.NewReader(nil), 0); err == nil {
		t.Fatalf("expected error for non-block-aligned plainOffset")
	}
}
