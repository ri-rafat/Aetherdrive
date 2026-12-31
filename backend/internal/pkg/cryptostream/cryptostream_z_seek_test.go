// cryptostream_z_seek_test.go \u2014 Phase 6A -z seek/Range + tamper tests
// (split from cryptostream_z_test.go for the 300-line budget).
package cryptostream

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestZRandomSeekAcrossBlocks(t *testing.T) {
	plain := repetitiveJSON(200 * 1024)
	path, dek, prefix, aad, _ := writeZFile(t, plain, true)
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer fh.Close()
	rs, err := NewZReadSeeker(fh, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("NewZReadSeeker: %v", err)
	}
	// SeekStart into the middle of block 2, read across into block 3.
	off := int64(2*PlainBlockSize + 12345)
	pos, err := rs.Seek(off, io.SeekStart)
	if err != nil || pos != off {
		t.Fatalf("SeekStart: pos=%d err=%v", pos, err)
	}
	buf := make([]byte, 60000) // spans blocks 2→3
	if _, err := io.ReadFull(rs, buf); err != nil {
		t.Fatalf("read across blocks: %v", err)
	}
	if !bytes.Equal(buf, plain[off:off+60000]) {
		t.Fatalf("SeekStart+read mismatch across compressed blocks")
	}
	// SeekCurrent backwards into block 1.
	pos, err = rs.Seek(-100000, io.SeekCurrent)
	if err != nil || pos != off+60000-100000 {
		t.Fatalf("SeekCurrent: pos=%d err=%v", pos, err)
	}
	small := make([]byte, 5000)
	if _, err := io.ReadFull(rs, small); err != nil {
		t.Fatalf("read after SeekCurrent: %v", err)
	}
	if !bytes.Equal(small, plain[pos:pos+5000]) {
		t.Fatalf("SeekCurrent read mismatch")
	}
	// SeekEnd backwards (HTTP Range tail), then SeekEnd itself = EOF.
	pos, err = rs.Seek(-1000, io.SeekEnd)
	if err != nil || pos != int64(len(plain))-1000 {
		t.Fatalf("SeekEnd: pos=%d err=%v", pos, err)
	}
	tail := make([]byte, 1000)
	if _, err := io.ReadFull(rs, tail); err != nil {
		t.Fatalf("tail read: %v", err)
	}
	if !bytes.Equal(tail, plain[len(plain)-1000:]) {
		t.Fatalf("SeekEnd tail mismatch")
	}
	if _, err := rs.Seek(5, io.SeekEnd); err == nil {
		t.Fatalf("expected error seeking past EOF")
	}
}

func TestZTamperFailsAuth(t *testing.T) {
	plain := repetitiveJSON(200 * 1024)
	path, dek, prefix, aad, _ := writeZFile(t, plain, true)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read blob: %v", err)
	}
	raw[len(raw)/3] ^= 0x01 // flip exactly 1 bit
	if err := os.WriteFile(path, raw, 0o640); err != nil {
		t.Fatalf("rewrite blob: %v", err)
	}
	fh, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer fh.Close()
	rs, err := NewReadSeekerFor(AlgorithmZ, fh, dek, prefix, aad, int64(len(plain)))
	if err != nil {
		t.Fatalf("NewReadSeekerFor: %v", err)
	}
	if _, err := io.ReadAll(rs); err == nil {
		t.Fatalf("expected authentication failure after 1-bit tamper, read succeeded")
	} else if !strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("tamper error = %q, want GCM auth failure", err.Error())
	}
}
