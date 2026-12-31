// zreader.go — random-access reader over a -z selective-compression blob:
// loads and VALIDATES the trailer index (block count must match plainSize,
// every entry must lie inside the data region) before serving plaintext.
package cryptostream

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// ZReadSeeker is the random-access plaintext reader over a -z blob: it
// loads the trailer index once, then decrypts+decompresses blocks on demand.
type ZReadSeeker struct {
	f           *os.File
	aead        cipher.AEAD
	noncePrefix [4]byte
	aadContext  string
	plainSize   int64
	pos         int64
	offs        []uint64
	lens        []uint64
	cachedBlock int64
	cache       []byte
	sealed      []byte
}

// NewZReadSeeker reads the trailer footer/index and prepares random access.
func NewZReadSeeker(f *os.File, dek []byte, noncePrefix [4]byte, aadContext string, plainSize int64) (*ZReadSeeker, error) {
	if f == nil {
		return nil, errors.New("cryptostream: nil source file")
	}
	aead, err := validateDek(dek)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if fi.Size() < footerSize {
		return nil, errors.New("cryptostream: -z blob is truncated (no footer)")
	}
	foot := make([]byte, footerSize)
	if _, err := f.ReadAt(foot, fi.Size()-footerSize); err != nil {
		return nil, fmt.Errorf("cryptostream: read -z footer: %w", err)
	}
	// Validate the footer BEFORE allocating: block count must match the
	// plaintext size exactly (a corrupt/hostile footer can never force a
	// giant allocation or out-of-bounds reads).
	if plainSize < 0 {
		return nil, errors.New("cryptostream: plainSize must not be negative")
	}
	wantCount := uint64(0)
	if plainSize > 0 {
		wantCount = uint64((plainSize + PlainBlockSize - 1) / PlainBlockSize)
	}
	count := binary.BigEndian.Uint64(foot[8:16])
	if count != wantCount {
		return nil, fmt.Errorf("cryptostream: -z footer block count %d, want %d", count, wantCount)
	}
	indexOffsetQ := binary.BigEndian.Uint64(foot[0:8])
	footOff := uint64(fi.Size() - footerSize)
	if count == 0 {
		if indexOffsetQ != 0 {
			return nil, errors.New("cryptostream: -z empty blob has nonzero index offset")
		}
		return &ZReadSeeker{f: f, aead: aead, noncePrefix: noncePrefix,
			aadContext: aadContext, plainSize: plainSize, cachedBlock: -1}, nil
	}
	// indexOffset + count*16 must end exactly at the footer.
	if indexOffsetQ > footOff || count*indexEntrySize > footOff-indexOffsetQ ||
		indexOffsetQ+count*indexEntrySize != footOff {
		return nil, errors.New("cryptostream: -z index does not end at footer")
	}
	indexOffset := int64(indexOffsetQ)
	idx := make([]byte, count*indexEntrySize)
	if _, err := f.ReadAt(idx, indexOffset); err != nil {
		return nil, fmt.Errorf("cryptostream: read -z index: %w", err)
	}
	z := &ZReadSeeker{f: f, aead: aead, noncePrefix: noncePrefix,
		aadContext: aadContext, plainSize: plainSize,
		offs: make([]uint64, count), lens: make([]uint64, count), cachedBlock: -1}
	for i := uint64(0); i < count; i++ {
		off := binary.BigEndian.Uint64(idx[i*indexEntrySize : i*indexEntrySize+8])
		ln := binary.BigEndian.Uint64(idx[i*indexEntrySize+8 : (i+1)*indexEntrySize])
		// Sealed block = 1 header + payload + 16-byte tag, fully inside data region.
		if ln < 1+TagSize || off > indexOffsetQ || ln > indexOffsetQ-off {
			return nil, fmt.Errorf("cryptostream: -z index entry %d out of bounds (off=%d len=%d)", i, off, ln)
		}
		z.offs[i], z.lens[i] = off, ln
	}
	return z, nil
}

// Size returns the plaintext size in bytes.
func (rs *ZReadSeeker) Size() int64 { return rs.plainSize }

// loadBlock decrypts (and decompresses) one block into the cache.
func (rs *ZReadSeeker) loadBlock(blockIndex int64) error {
	if blockIndex < 0 || blockIndex >= int64(len(rs.offs)) {
		return io.EOF
	}
	base := blockIndex * PlainBlockSize
	plainLen := PlainBlockSize
	if rem := rs.plainSize - base; rem < int64(plainLen) {
		plainLen = int(rem)
	}
	if plainLen <= 0 {
		return io.EOF
	}
	if rs.sealed == nil || int(rs.sealedCap()) < int(rs.lens[blockIndex]) {
		rs.sealed = make([]byte, rs.lens[blockIndex])
	} else {
		rs.sealed = rs.sealed[:rs.lens[blockIndex]]
	}
	if _, err := rs.f.ReadAt(rs.sealed, int64(rs.offs[blockIndex])); err != nil {
		return fmt.Errorf("cryptostream: read -z block %d: %w", blockIndex, err)
	}
	nonce := blockNonce(rs.noncePrefix, blockIndex)
	aad := blockAAD(rs.aadContext, blockIndex)
	opened, err := rs.aead.Open(rs.cache[:0], nonce, rs.sealed, aad)
	if err != nil {
		return fmt.Errorf("cryptostream: -z ciphertext authentication failed at block %d: %w", blockIndex, err)
	}
	if len(opened) < 1 {
		return errShortBlock
	}
	header, payload := opened[0], opened[1:]
	switch header {
	case BlockRaw:
		if len(payload) != plainLen {
			return errShortBlock
		}
		rs.cache = append([]byte(nil), payload...)
	case BlockCompressed:
		out, derr := flateExpand(payload, plainLen)
		if derr != nil {
			return derr
		}
		rs.cache = out
	default:
		return fmt.Errorf("cryptostream: unknown -z block header 0x%02x", header)
	}
	rs.cachedBlock = blockIndex
	return nil
}

func (rs *ZReadSeeker) sealedCap() int { return cap(rs.sealed) }

// Read decrypts plaintext bytes from the current plaintext offset.
func (rs *ZReadSeeker) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if rs.pos >= rs.plainSize {
		return 0, io.EOF
	}
	blockIndex := rs.pos / PlainBlockSize
	if blockIndex != rs.cachedBlock {
		if err := rs.loadBlock(blockIndex); err != nil {
			return 0, err
		}
	}
	inBlock := int(rs.pos % PlainBlockSize)
	n := len(p)
	if avail := len(rs.cache) - inBlock; n > avail {
		n = avail
	}
	if remaining := rs.plainSize - rs.pos; int64(n) > remaining {
		n = int(remaining)
	}
	copy(p[:n], rs.cache[inBlock:inBlock+n])
	rs.pos += int64(n)
	return n, nil
}

// Seek moves the plaintext cursor within 0..plainSize.
func (rs *ZReadSeeker) Seek(offset int64, whence int) (int64, error) {
	var next int64
	switch whence {
	case io.SeekStart:
		next = offset
	case io.SeekCurrent:
		next = rs.pos + offset
	case io.SeekEnd:
		next = rs.plainSize + offset
	default:
		return 0, errors.New("cryptostream: invalid seek whence")
	}
	if next < 0 || next > rs.plainSize {
		return 0, fmt.Errorf("cryptostream: seek offset %d out of range 0..%d", next, rs.plainSize)
	}
	rs.pos = next
	return next, nil
}

// NewReadSeekerFor builds the right decrypting reader for a stored enc_alg:
// "" = legacy plaintext, Algorithm = v1 fixed blocks, AlgorithmZ = v2
// selective-compression blocks. Backward compatible with all existing files.
func NewReadSeekerFor(alg string, f *os.File, dek []byte, noncePrefix [4]byte, aadContext string, plainSize int64) (io.ReadSeeker, error) {
	switch alg {
	case "":
		return f, nil
	case Algorithm:
		return NewReadSeeker(f, dek, noncePrefix, aadContext, plainSize)
	case AlgorithmZ:
		return NewZReadSeeker(f, dek, noncePrefix, aadContext, plainSize)
	default:
		return nil, fmt.Errorf("cryptostream: unsupported encryption algorithm %q", alg)
	}
}
