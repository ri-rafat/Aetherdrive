// reader.go — zero-RAM random-access io.ReadSeeker over an encrypted blob.
// Plaintext byte offsets drive HTTP Range/206, resumable downloads, and
// instant video seeking. Only the single active decrypted 64 KB block is
// cached in memory; every block's GCM tag is verified before any plaintext
// byte is returned.
package cryptostream

import (
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"os"
)

// ReadSeeker decrypts an encrypted blob on demand as an io.ReadSeeker over
// plaintext offsets 0..plainSize.
type ReadSeeker struct {
	f           *os.File
	aead        cipher.AEAD
	noncePrefix [4]byte
	aadContext  string
	plainSize   int64
	pos         int64
	cachedBlock int64
	cache       []byte // decrypted plaintext of cachedBlock
	ct          []byte // scratch buffer for one ciphertext block
}

// NewReadSeeker builds a random-access decrypting reader for f. The caller
// keeps ownership of f and must close it.
func NewReadSeeker(f *os.File, dek []byte, noncePrefix [4]byte, aadContext string, plainSize int64) (*ReadSeeker, error) {
	if f == nil {
		return nil, errors.New("cryptostream: nil source file")
	}
	if plainSize < 0 {
		return nil, errors.New("cryptostream: plainSize must not be negative")
	}
	aead, err := validateDek(dek)
	if err != nil {
		return nil, err
	}
	return &ReadSeeker{
		f:           f,
		aead:        aead,
		noncePrefix: noncePrefix,
		aadContext:  aadContext,
		plainSize:   plainSize,
		cachedBlock: -1,
		cache:       make([]byte, 0, PlainBlockSize),
		ct:          make([]byte, CipherBlockSize),
	}, nil
}

// Size returns the plaintext size in bytes.
func (rs *ReadSeeker) Size() int64 { return rs.plainSize }

// loadBlock reads, authenticates, and caches one 64 KB ciphertext block.
func (rs *ReadSeeker) loadBlock(blockIndex int64) error {
	base := blockIndex * PlainBlockSize
	plainLen := PlainBlockSize
	if rem := rs.plainSize - base; rem < int64(plainLen) {
		plainLen = int(rem)
	}
	if plainLen <= 0 {
		return io.EOF
	}
	cipherLen := plainLen + TagSize
	ct := rs.ct[:cipherLen]
	if _, err := rs.f.ReadAt(ct, blockIndex*CipherBlockSize); err != nil {
		return fmt.Errorf("cryptostream: read encrypted block %d: %w", blockIndex, err)
	}
	nonce := blockNonce(rs.noncePrefix, blockIndex)
	aad := blockAAD(rs.aadContext, blockIndex)
	plain, err := rs.aead.Open(rs.cache[:0], nonce, ct, aad)
	if err != nil {
		return fmt.Errorf("cryptostream: ciphertext authentication failed at block %d: %w", blockIndex, err)
	}
	rs.cache = plain
	rs.cachedBlock = blockIndex
	return nil
}

// Read decrypts plaintext bytes starting at the current plaintext offset.
func (rs *ReadSeeker) Read(p []byte) (int, error) {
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
func (rs *ReadSeeker) Seek(offset int64, whence int) (int64, error) {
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
