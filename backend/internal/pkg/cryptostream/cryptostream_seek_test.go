package cryptostream

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRandomSeekAcrossBlocks(t *testing.T) {
	plain := randBytes(t, 4*PlainBlockSize+321)
	_, path, dek, prefix, aad := roundTripFile(t, plain)
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer fh.Close()
	rs, err := NewReadSeeker(fh, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("NewReadSeeker: %v", err)
	}

	// SeekEnd(-100) → last 100 bytes.
	if pos, err := rs.Seek(-100, io.SeekEnd); err != nil || pos != int64(len(plain)-100) {
		t.Fatalf("SeekEnd: pos=%d err=%v", pos, err)
	}
	tail := make([]byte, 100)
	if _, err := io.ReadFull(rs, tail); err != nil {
		t.Fatalf("read tail: %v", err)
	}
	if !bytes.Equal(tail, plain[len(plain)-100:]) {
		t.Fatalf("SeekEnd tail mismatch")
	}

	// SeekStart directly at block boundaries and mid-block offsets.
	positions := []int64{0, 1, PlainBlockSize - 1, PlainBlockSize, PlainBlockSize + 7,
		2*PlainBlockSize + 123, 3 * PlainBlockSize, int64(len(plain)) - 1}
	for _, pos := range positions {
		if got, err := rs.Seek(pos, io.SeekStart); err != nil || got != pos {
			t.Fatalf("SeekStart(%d): got=%d err=%v", pos, got, err)
		}
		want := 64
		if int64(want) > int64(len(plain))-pos {
			want = len(plain) - int(pos)
		}
		buf := make([]byte, want)
		if _, err := io.ReadFull(rs, buf); err != nil {
			t.Fatalf("read at %d: %v", pos, err)
		}
		if !bytes.Equal(buf, plain[pos:pos+int64(want)]) {
			t.Fatalf("bytes mismatch at plaintext offset %d", pos)
		}
	}

	// SeekCurrent across a block boundary.
	if _, err := rs.Seek(PlainBlockSize-10, io.SeekStart); err != nil {
		t.Fatalf("seek: %v", err)
	}
	buf := make([]byte, 20)
	if _, err := io.ReadFull(rs, buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(buf, plain[PlainBlockSize-10:PlainBlockSize+10]) {
		t.Fatalf("cross-boundary read mismatch")
	}
	if pos, err := rs.Seek(5, io.SeekCurrent); err != nil || pos != PlainBlockSize+15 {
		t.Fatalf("SeekCurrent: pos=%d err=%v", pos, err)
	}
	if _, err := rs.Seek(-1, io.SeekStart); err == nil {
		t.Fatalf("expected error seeking before 0")
	}
	if _, err := rs.Seek(1, io.SeekEnd); err == nil {
		t.Fatalf("expected error seeking past end")
	}
}

func TestTamperDetection(t *testing.T) {
	plain := randBytes(t, 2*PlainBlockSize+50)
	_, path, dek, prefix, aad := roundTripFile(t, plain)

	// Flip one bit in the ciphertext of the second block on disk.
	fh, err := os.OpenFile(path, os.O_RDWR, 0o640)
	if err != nil {
		t.Fatalf("open rw: %v", err)
	}
	off := int64(CipherBlockSize + 100)
	var b [1]byte
	if _, err := fh.ReadAt(b[:], off); err != nil {
		t.Fatalf("read byte: %v", err)
	}
	if _, err := fh.WriteAt([]byte{b[0] ^ 0x01}, off); err != nil {
		t.Fatalf("write flipped byte: %v", err)
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// Reading block 0 still works; reaching block 1 must fail auth.
	rfh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open read: %v", err)
	}
	defer rfh.Close()
	rs, err := NewReadSeeker(rfh, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("NewReadSeeker: %v", err)
	}
	first := make([]byte, PlainBlockSize)
	if _, err := io.ReadFull(rs, first); err != nil {
		t.Fatalf("first block should still decrypt: %v", err)
	}
	if !bytes.Equal(first, plain[:PlainBlockSize]) {
		t.Fatalf("first block plaintext mismatch")
	}
	_, err = rs.Read(make([]byte, 16))
	if err == nil {
		t.Fatalf("expected authentication error after tampering second block")
	}
}

func TestCiphertextOpacity(t *testing.T) {
	secret := []byte("SUPER_SECRET_PLAINTEXT_MARKER_999")
	plain := append([]byte("prefix-"), secret...)
	plain = append(plain, bytes.Repeat([]byte(" padding data "), 20000)...)
	plain = append(plain, secret...)

	_, path, _, _, _ := roundTripFile(t, plain)
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read ciphertext: %v", err)
	}
	if bytes.Contains(disk, secret) {
		t.Fatalf("plaintext secret marker leaked into on-disk ciphertext")
	}
	if bytes.Contains(disk, []byte("prefix-")) {
		t.Fatalf("plaintext prefix leaked into on-disk ciphertext")
	}
}

func TestKeyManagerEnvAndFileMode(t *testing.T) {
	dir := t.TempDir()
	km, err := LoadKeyManager(dir)
	if err != nil {
		t.Fatalf("LoadKeyManager: %v", err)
	}
	keyPath := filepath.Join(dir, MasterKeyFile)
	fi, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("stat key file: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %o, want 600", fi.Mode().Perm())
	}
	if !km.KeyFileModeOK() {
		t.Fatalf("KeyFileModeOK should be true for 0600 file")
	}
	// Reload must reuse the same key.
	km2, err := LoadKeyManager(dir)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	dek, _, wrapped, err := km.GenerateFileMaterial()
	if err != nil {
		t.Fatalf("GenerateFileMaterial: %v", err)
	}
	got, err := km2.UnwrapDEK(wrapped)
	if err != nil || !bytes.Equal(got, dek) {
		t.Fatalf("reloaded key manager failed to unwrap DEK: %v", err)
	}

	// Env key wins over file.
	envHex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	t.Setenv(MasterKeyEnv, envHex)
	km3, err := LoadKeyManager(dir)
	if err != nil {
		t.Fatalf("env LoadKeyManager: %v", err)
	}
	if km3.KeySource() != "env" || !km3.Loaded() || !km3.KeyFileModeOK() {
		t.Fatalf("env key manager state: source=%q loaded=%v", km3.KeySource(), km3.Loaded())
	}
	if _, err := km3.UnwrapDEK(wrapped); err == nil {
		t.Fatalf("env key must not unwrap a DEK wrapped by the file key")
	}
}
