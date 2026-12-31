// stream.go — 64 KB block chunked AES-256-GCM writer and offset encryptor.
// Memory footprint is ~132 KB per active stream regardless of file size:
// one 64 KB plaintext buffer plus one sealed block buffer.
package cryptostream

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	// Algorithm is the stable encryption algorithm identifier persisted in DB.
	Algorithm = "aes-256-gcm-64k"
	// PlainBlockSize is the plaintext block size: 64 KB.
	PlainBlockSize = 65536
	// TagSize is the AES-GCM authentication tag size in bytes.
	TagSize = 16
	// CipherBlockSize is a full encrypted block: 65536 + 16 = 65552.
	CipherBlockSize = PlainBlockSize + TagSize
	// NonceSize is the AES-GCM standard nonce length.
	NonceSize = 12
)

// blockNonce builds the 12-byte nonce: noncePrefix[0:4] || uint64_be(blockIndex).
func blockNonce(prefix [4]byte, blockIndex int64) []byte {
	nonce := make([]byte, NonceSize)
	copy(nonce[:4], prefix[:])
	binary.BigEndian.PutUint64(nonce[4:], uint64(blockIndex))
	return nonce
}

// blockAAD binds each block to its file/upload context and block index so
// blocks can never be swapped or spliced across files.
func blockAAD(aadContext string, blockIndex int64) []byte {
	aad := make([]byte, len(aadContext)+8)
	copy(aad, aadContext)
	binary.BigEndian.PutUint64(aad[len(aadContext):], uint64(blockIndex))
	return aad
}

func validateDek(dek []byte) (cipher.AEAD, error) {
	if len(dek) != DEKSize {
		return nil, fmt.Errorf("cryptostream: DEK must be %d bytes", DEKSize)
	}
	return newGCM(dek)
}

// EncryptChunkAt encrypts expectedPlainLen plaintext bytes from src starting
// at plainOffset and writes the sealed 64 KB blocks directly into dst at
// blockIndex * CipherBlockSize. plainOffset must be a multiple of 64 KB
// (chunk sizes 1 MB–32 MB are exact multiples). Zero-byte input writes zero
// blocks. Memory: ~132 KB regardless of chunk size.
func EncryptChunkAt(dst *os.File, dek []byte, noncePrefix [4]byte, aadContext string, plainOffset int64, src io.Reader, expectedPlainLen int64) (int64, error) {
	if dst == nil {
		return 0, errors.New("cryptostream: nil destination file")
	}
	if src == nil {
		return 0, errors.New("cryptostream: nil source reader")
	}
	if plainOffset < 0 || plainOffset%PlainBlockSize != 0 {
		return 0, fmt.Errorf("cryptostream: plainOffset %d must be a multiple of %d", plainOffset, PlainBlockSize)
	}
	if expectedPlainLen < 0 {
		return 0, errors.New("cryptostream: expectedPlainLen must not be negative")
	}
	aead, err := validateDek(dek)
	if err != nil {
		return 0, err
	}
	if expectedPlainLen == 0 {
		return 0, nil
	}

	blockIndex := plainOffset / PlainBlockSize
	plainBuf := make([]byte, PlainBlockSize)
	var total int64
	for total < expectedPlainLen {
		want := int64(PlainBlockSize)
		if remaining := expectedPlainLen - total; remaining < want {
			want = remaining
		}
		buf := plainBuf[:int(want)]
		n, rerr := io.ReadFull(src, buf)
		if n > 0 {
			nonce := blockNonce(noncePrefix, blockIndex)
			aad := blockAAD(aadContext, blockIndex)
			sealed := aead.Seal(nil, nonce, buf[:n], aad)
			if _, werr := dst.WriteAt(sealed, blockIndex*CipherBlockSize); werr != nil {
				return total, werr
			}
			total += int64(n)
			blockIndex++
		}
		if rerr != nil {
			if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
				return total, fmt.Errorf("chunk too short: got %d bytes, want %d", total, expectedPlainLen)
			}
			return total, rerr
		}
	}
	// Reject trailing body bytes beyond the declared chunk length.
	var probe [1]byte
	if n, _ := src.Read(probe[:]); n > 0 {
		return total, fmt.Errorf("chunk exceeds expected size %d", expectedPlainLen)
	}
	return total, nil
}

// EncryptStreamToFile encrypts an entire stream (small notes, copies, and
// legacy-file migration) into dst starting at block 0. Uses one 64 KB
// plaintext buffer; never buffers the full file in RAM.
func EncryptStreamToFile(dst *os.File, dek []byte, noncePrefix [4]byte, aadContext string, src io.Reader) (int64, error) {
	if dst == nil {
		return 0, errors.New("cryptostream: nil destination file")
	}
	if src == nil {
		return 0, errors.New("cryptostream: nil source reader")
	}
	aead, err := validateDek(dek)
	if err != nil {
		return 0, err
	}
	plainBuf := make([]byte, PlainBlockSize)
	var total int64
	var blockIndex int64
	for {
		n, rerr := io.ReadFull(src, plainBuf)
		if n > 0 {
			nonce := blockNonce(noncePrefix, blockIndex)
			aad := blockAAD(aadContext, blockIndex)
			sealed := aead.Seal(nil, nonce, plainBuf[:n], aad)
			if _, werr := dst.WriteAt(sealed, blockIndex*CipherBlockSize); werr != nil {
				return total, werr
			}
			total += int64(n)
			blockIndex++
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return total, rerr
		}
		if n == 0 {
			break
		}
	}
	return total, nil
}

// ExpectedCipherSize returns the exact encrypted on-disk size for plainSize:
// 0 for empty files, otherwise fullBlocks*CipherBlockSize plus the final
// partial block (lastPlain + TagSize) when plainSize is not block-aligned.
func ExpectedCipherSize(plainSize int64) int64 {
	if plainSize <= 0 {
		return 0
	}
	full := plainSize / PlainBlockSize
	rem := plainSize % PlainBlockSize
	total := full * CipherBlockSize
	if rem > 0 {
		total += rem + TagSize
	}
	return total
}
