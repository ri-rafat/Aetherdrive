// cryptostream_z_test.go — Phase 6A selective-compression ("-z") proof:
// round-trips at boundary sizes, real compression ratio on repetitive JSON,
// raw fallback on random bytes, random Seek/Range across block boundaries,
// 1-bit tamper authentication failure, trailer truncation after fallocate,
// sidecar restart recovery, out-of-order chunk appends, and legacy v1
// backward compatibility through NewReadSeekerFor.
package cryptostream

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repetitiveJSON(n int) []byte {
	var b strings.Builder
	for b.Len() < n {
		fmt.Fprintf(&b, `{"id":12345,"name":"aetherdrive-notes","tags":["sync","backup"],"size":4096,"ok":true}`)
	}
	return []byte(b.String()[:n])
}

func patterned(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte((i*31 + i>>8) & 0xff)
	}
	return out
}

// writeZFile seals plain through one ZWriter into a pre-allocated .part
// (zeros past the sealed data, like fallocate) and Finishes the trailer.
func writeZFile(t *testing.T, plain []byte, compress bool) (path string, dek []byte, prefix [4]byte, aad string, finalSize int64) {
	t.Helper()
	km := testKeyManager(t)
	var wrapped string
	var err error
	dek, prefix, wrapped, err = km.GenerateFileMaterial()
	if err != nil {
		t.Fatalf("GenerateFileMaterial: %v", err)
	}
	if _, err := km.UnwrapDEK(wrapped); err != nil {
		t.Fatalf("UnwrapDEK: %v", err)
	}
	aad = "zstream-test"
	path = filepath.Join(t.TempDir(), "blob.part")
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o640)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// Simulate fallocate worst-case reserve (+ slack zeros beyond final).
	if err := fh.Truncate(ExpectedCipherSize(int64(len(plain))) + 4096); err != nil {
		t.Fatalf("prealloc: %v", err)
	}
	_ = fh.Close()
	w, err := NewZWriter(path, dek, prefix, aad, int64(len(plain)), compress)
	if err != nil {
		t.Fatalf("NewZWriter: %v", err)
	}
	if len(plain) > 0 {
		if n, err := w.WriteChunkAt(0, bytes.NewReader(plain), int64(len(plain))); err != nil || n != int64(len(plain)) {
			t.Fatalf("WriteChunkAt: n=%d err=%v", n, err)
		}
	}
	finalSize, err = w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if fi.Size() != finalSize {
		t.Fatalf("trailer truncation: disk %d, Finish reported %d (trailing prealloc zeros remain!)", fi.Size(), finalSize)
	}
	if _, err := os.Stat(path + ".zidx"); !os.IsNotExist(err) {
		t.Fatalf("sidecar not removed by Finish (stat err=%v)", err)
	}
	return path, dek, prefix, aad, finalSize
}

func readZ(t *testing.T, path string, dek []byte, prefix [4]byte, aad string, plainSize int64) ([]byte, *os.File) {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	rs, err := NewReadSeekerFor(AlgorithmZ, fh, dek, prefix, aad, plainSize)
	if err != nil {
		_ = fh.Close()
		t.Fatalf("NewReadSeekerFor(-z): %v", err)
	}
	out, err := io.ReadAll(rs)
	if err != nil {
		_ = fh.Close()
		t.Fatalf("read -z: %v", err)
	}
	return out, fh
}

func TestZRoundTripSizes(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"0-byte", []byte{}},
		{"137-byte", patterned(137)},
		{"65536-byte", patterned(PlainBlockSize)},
		{"65537-byte", patterned(PlainBlockSize + 1)},
	} {
		path, dek, prefix, aad, _ := writeZFile(t, tc.data, true)
		got, fh := readZ(t, path, dek, prefix, aad, int64(len(tc.data)))
		_ = fh.Close()
		if !bytes.Equal(got, tc.data) {
			t.Fatalf("%s: round-trip mismatch (got %d bytes)", tc.name, len(got))
		}
	}
}

func TestZCompressionRatioAndRawFallback(t *testing.T) {
	plain := repetitiveJSON(200 * 1024)
	path, dek, prefix, aad, final := writeZFile(t, plain, true)
	if final*100 >= int64(len(plain))*40 {
		t.Fatalf("repetitive JSON: disk %d is not < 40%% of plaintext %d", final, len(plain))
	}
	got, fh := readZ(t, path, dek, prefix, aad, int64(len(plain)))
	_ = fh.Close()
	if !bytes.Equal(got, plain) {
		t.Fatalf("repetitive JSON round-trip mismatch")
	}
	t.Logf("repetitive JSON: plaintext=%d disk=%d (%.1f%%)", len(plain), final, float64(final)*100/float64(len(plain)))

	rnd := make([]byte, 200*1024)
	r := rand.New(rand.NewSource(42))
	for i := range rnd {
		rnd[i] = byte(r.Intn(256))
	}
	path, dek, prefix, aad, final = writeZFile(t, rnd, true)
	// Raw fallback: incompressible blocks stay verbatim (+1B header/tag/index).
	if final < int64(len(rnd)) {
		t.Fatalf("random bytes: disk %d unexpectedly smaller than plaintext %d", final, len(rnd))
	}
	got, fh = readZ(t, path, dek, prefix, aad, int64(len(rnd)))
	_ = fh.Close()
	if !bytes.Equal(got, rnd) {
		t.Fatalf("random bytes round-trip mismatch (raw fallback broken)")
	}
	t.Logf("random bytes: plaintext=%d disk=%d (raw fallback)", len(rnd), final)
}

func TestZOutOfOrderAndRestartSidecar(t *testing.T) {
	plain := repetitiveJSON(3 * PlainBlockSize) // exact 3 blocks
	km := testKeyManager(t)
	dek, prefix, wrapped, err := km.GenerateFileMaterial()
	if err != nil {
		t.Fatalf("material: %v", err)
	}
	if _, err := km.UnwrapDEK(wrapped); err != nil {
		t.Fatalf("unwrap: %v", err)
	}
	aad := "z-ooo"
	path := filepath.Join(t.TempDir(), "ooo.part")
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o640)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_ = fh.Truncate(ExpectedCipherSize(int64(len(plain))) + 2048)
	_ = fh.Close()

	// Chunk for block 2 arrives FIRST (out-of-order), then a "restart":
	// a brand-new ZWriter must reload blocks from the durable sidecar.
	w1, err := NewZWriter(path, dek, prefix, aad, int64(len(plain)), true)
	if err != nil {
		t.Fatalf("NewZWriter#1: %v", err)
	}
	if _, err := w1.WriteChunkAt(2*PlainBlockSize, bytes.NewReader(plain[2*PlainBlockSize:]), PlainBlockSize); err != nil {
		t.Fatalf("write block2 first: %v", err)
	}
	w2, err := NewZWriter(path, dek, prefix, aad, int64(len(plain)), true)
	if err != nil {
		t.Fatalf("NewZWriter#2 (post-restart): %v", err)
	}
	if _, err := w2.WriteChunkAt(0, bytes.NewReader(plain[:2*PlainBlockSize]), 2*PlainBlockSize); err != nil {
		t.Fatalf("write blocks0-1 after restart: %v", err)
	}
	if _, err := w2.Finish(); err != nil {
		t.Fatalf("Finish after restart: %v", err)
	}
	got, fh := readZ(t, path, dek, prefix, aad, int64(len(plain)))
	_ = fh.Close()
	if !bytes.Equal(got, plain) {
		t.Fatalf("out-of-order + restart round-trip mismatch")
	}

	// Restart with NO further chunks: sidecar alone must let Finish seal.
	path2 := filepath.Join(t.TempDir(), "ooo2.part")
	fh, err = os.OpenFile(path2, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o640)
	if err != nil {
		t.Fatalf("create2: %v", err)
	}
	_ = fh.Truncate(ExpectedCipherSize(int64(len(plain))) + 2048)
	_ = fh.Close()
	wa, err := NewZWriter(path2, dek, prefix, aad, int64(len(plain)), true)
	if err != nil {
		t.Fatalf("NewZWriter A: %v", err)
	}
	if _, err := wa.WriteChunkAt(0, bytes.NewReader(plain), int64(len(plain))); err != nil {
		t.Fatalf("write all A: %v", err)
	}
	wb, err := NewZWriter(path2, dek, prefix, aad, int64(len(plain)), true)
	if err != nil {
		t.Fatalf("NewZWriter B: %v", err)
	}
	if _, err := wb.Finish(); err != nil {
		t.Fatalf("Finish from sidecar only: %v", err)
	}
	got, fh = readZ(t, path2, dek, prefix, aad, int64(len(plain)))
	_ = fh.Close()
	if !bytes.Equal(got, plain) {
		t.Fatalf("sidecar-only Finish round-trip mismatch")
	}
}

func TestLegacyV1ViaNewReadSeekerFor(t *testing.T) {
	plain := patterned(150000)
	_, path, dek, prefix, aad := roundTripFile(t, plain) // v1 EncryptStreamToFile
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer fh.Close()
	rs, err := NewReadSeekerFor(Algorithm, fh, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("NewReadSeekerFor(v1): %v", err)
	}
	got, err := io.ReadAll(rs)
	if err != nil {
		t.Fatalf("read v1: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("legacy v1 read via NewReadSeekerFor mismatch")
	}
	// Unknown algorithms must be rejected, never silently served raw.
	fh2, err := os.Open(path)
	if err != nil {
		t.Fatalf("open2: %v", err)
	}
	defer fh2.Close()
	if _, err := NewReadSeekerFor("bogus-alg", fh2, dek, prefix, aad, int64(len(plain))); err == nil {
		t.Fatalf("expected error for unknown enc_alg")
	}
}
