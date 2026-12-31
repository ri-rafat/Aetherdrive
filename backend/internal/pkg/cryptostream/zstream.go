// zstream.go — Phase 6A selective-compression encrypted layout
// ("aes-256-gcm-64k-z"). Blocks are appended sequentially (compressed
// blocks are genuinely smaller on disk) and a trailer index at the end of
// the blob maps every 64 KB plaintext block to its (offset, length), so
// random-access decryption and HTTP Range still work.
//
// Blob layout:  [block 0][block 1]…[block N-1][index][footer]
// Each index entry is 16 bytes: uint64 BE offset || uint64 BE sealed length.
// Footer is 16 bytes: uint64 BE index offset || uint64 BE block count.
// Sealed payload = [1-byte header][payload]: 0x00 raw, 0x01 flate BestSpeed.
package cryptostream

import (
	"bytes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// AlgorithmZ is the selective-compression encryption identifier (v2).
const AlgorithmZ = "aes-256-gcm-64k-z"

const (
	indexEntrySize = 16
	footerSize     = 16
)

var errShortBlock = errors.New("cryptostream: compressed block length mismatch")

// ZWriter appends sealed blocks to a .part file and builds the trailer
// index. Chunk PUTs may arrive in any order; a per-writer mutex serializes
// appends and the index maps block number → offset, so order never matters.
type ZWriter struct {
	mu          sync.Mutex
	path        string
	aead        cipher.AEAD
	noncePrefix [4]byte
	aadContext  string
	plainSize   int64
	compress    bool
	index       map[int64][2]uint64 // block → {offset, sealedLen}
	dataEnd     uint64
	plainBuf    []byte
	compBuf     bytes.Buffer
}

// sidecarPath is the durable index snapshot next to the .part file. It is
// rewritten after every successful chunk PUT and removed by Finish, so a
// server restart mid-upload reloads the exact block→offset map instead of
// losing it (the in-memory index alone would make resume impossible).
func (w *ZWriter) sidecarPath() string { return w.path + ".zidx" }

// NewZWriter prepares the sequential-append writer for one upload session.
// When a sidecar from a previous (pre-restart) writer exists it is loaded so
// blocks appended before the restart stay addressable.
func NewZWriter(path string, dek []byte, noncePrefix [4]byte, aadContext string, plainSize int64, compress bool) (*ZWriter, error) {
	aead, err := validateDek(dek)
	if err != nil {
		return nil, err
	}
	w := &ZWriter{
		path: path, aead: aead, noncePrefix: noncePrefix, aadContext: aadContext,
		plainSize: plainSize, compress: compress,
		index: map[int64][2]uint64{}, plainBuf: make([]byte, PlainBlockSize),
	}
	w.loadSidecar()
	return w, nil
}

// persistIndexLocked snapshots {dataEnd, index} to the sidecar atomically
// (tmp + rename). Caller must hold w.mu. Called before a chunk PUT reports
// success, so DB "received" state never runs ahead of the durable index.
func (w *ZWriter) persistIndexLocked() error {
	blocks := make([]int64, 0, len(w.index))
	for b := range w.index {
		blocks = append(blocks, b)
	}
	for i := 1; i < len(blocks); i++ { // insertion sort (index is small)
		for j := i; j > 0 && blocks[j] < blocks[j-1]; j-- {
			blocks[j], blocks[j-1] = blocks[j-1], blocks[j]
		}
	}
	buf := make([]byte, 0, 28+len(blocks)*indexEntrySize)
	var u64 [8]byte
	buf = append(buf, 'A', 'Z', 'I', '1')
	binary.BigEndian.PutUint64(u64[:], uint64(w.plainSize))
	buf = append(buf, u64[:]...)
	binary.BigEndian.PutUint64(u64[:], w.dataEnd)
	buf = append(buf, u64[:]...)
	binary.BigEndian.PutUint64(u64[:], uint64(len(blocks)))
	buf = append(buf, u64[:]...)
	for _, b := range blocks {
		binary.BigEndian.PutUint64(u64[:], uint64(b))
		buf = append(buf, u64[:]...)
		binary.BigEndian.PutUint64(u64[:], w.index[b][0])
		buf = append(buf, u64[:]...)
		binary.BigEndian.PutUint64(u64[:], w.index[b][1])
		buf = append(buf, u64[:]...)
	}
	tmp := w.sidecarPath() + ".tmp"
	fh, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	if _, err := fh.Write(buf); err != nil {
		_ = fh.Close()
		return err
	}
	if err := fh.Sync(); err != nil {
		_ = fh.Close()
		return err
	}
	if err := fh.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, w.sidecarPath())
}

// loadSidecar restores a previously persisted index when it validates
// against this writer's plainSize; any mismatch starts fresh (index entries
// are hints — Finish re-verifies completeness before sealing the trailer).
func (w *ZWriter) loadSidecar() {
	raw, err := os.ReadFile(w.sidecarPath())
	if err != nil || len(raw) < 28 || string(raw[:4]) != "AZI1" {
		return
	}
	if int64(binary.BigEndian.Uint64(raw[4:12])) != w.plainSize {
		return
	}
	dataEnd := binary.BigEndian.Uint64(raw[12:20])
	count := binary.BigEndian.Uint64(raw[20:28])
	if count > uint64(len(raw)) || uint64(len(raw)) < 28+count*24 {
		return
	}
	index := make(map[int64][2]uint64, count)
	off := 28
	for i := uint64(0); i < count; i++ {
		b := int64(binary.BigEndian.Uint64(raw[off : off+8]))
		o := binary.BigEndian.Uint64(raw[off+8 : off+16])
		l := binary.BigEndian.Uint64(raw[off+16 : off+24])
		if b < 0 || o > dataEnd || l == 0 || o+l > dataEnd || o+l < o {
			return
		}
		index[b] = [2]uint64{o, l}
		off += 24
	}
	w.index, w.dataEnd = index, dataEnd
}

// WriteChunkAt seals the plaintext chunk starting at plainOffset and
// appends its blocks to the .part file, recording the trailer index.
func (w *ZWriter) WriteChunkAt(plainOffset int64, src io.Reader, expected int64) (int64, error) {
	if plainOffset < 0 || plainOffset%PlainBlockSize != 0 {
		return 0, fmt.Errorf("cryptostream: plainOffset %d not 64 KB aligned", plainOffset)
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	fh, err := os.OpenFile(w.path, os.O_RDWR, 0o640)
	if err != nil {
		return 0, err
	}
	defer fh.Close()

	blockIndex := plainOffset / PlainBlockSize
	var total int64
	for total < expected {
		want := int64(PlainBlockSize)
		if rem := expected - total; rem < want {
			want = rem
		}
		buf := w.plainBuf[:int(want)]
		n, rerr := io.ReadFull(src, buf)
		if n > 0 {
			sealed := w.seal(w.plainBuf[:n], blockIndex)
			off := int64(w.dataEnd)
			if _, werr := fh.WriteAt(sealed, off); werr != nil {
				return total, werr
			}
			w.index[blockIndex] = [2]uint64{uint64(off), uint64(len(sealed))}
			w.dataEnd += uint64(len(sealed))
			total += int64(n)
			blockIndex++
		}
		if rerr != nil {
			if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
				return total, fmt.Errorf("chunk too short: got %d bytes, want %d", total, expected)
			}
			return total, rerr
		}
	}
	var probe [1]byte
	if n, _ := src.Read(probe[:]); n > 0 {
		return total, fmt.Errorf("chunk exceeds expected size %d", expected)
	}
	// Durable index snapshot BEFORE reporting success (restart-safe resume).
	if err := w.persistIndexLocked(); err != nil {
		return total, err
	}
	return total, nil
}

// seal builds the [1-byte header][payload] bytes and AES-GCM-seals them.
// Compression is attempted only when the file is compressible and the block
// genuinely saves ≥ 64 bytes; otherwise the raw block is stored as-is.
func (w *ZWriter) seal(plain []byte, blockIndex int64) []byte {
	header := BlockRaw
	body := plain
	if w.compress && len(plain) > CompressionMinSaving {
		w.compBuf.Reset()
		flateBestSpeed(plain, &w.compBuf)
		if w.compBuf.Len() < len(plain)-CompressionMinSaving {
			header = BlockCompressed
			body = make([]byte, w.compBuf.Len())
			copy(body, w.compBuf.Bytes())
		}
	}
	sealedIn := make([]byte, 0, len(body)+1)
	sealedIn = append(sealedIn, header)
	sealedIn = append(sealedIn, body...)
	nonce := blockNonce(w.noncePrefix, blockIndex)
	aad := blockAAD(w.aadContext, blockIndex)
	return w.aead.Seal(nil, nonce, sealedIn, aad)
}

// Finish writes the trailer index + footer and truncates the file to its
// exact final size. Returns the final on-disk byte size.
func (w *ZWriter) Finish() (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	total := (w.plainSize + PlainBlockSize - 1) / PlainBlockSize
	if w.plainSize == 0 {
		total = 0
	}
	for i := int64(0); i < total; i++ {
		if _, ok := w.index[i]; !ok {
			return 0, fmt.Errorf("cryptostream: block %d missing — upload incomplete", i)
		}
	}
	fh, err := os.OpenFile(w.path, os.O_RDWR, 0o640)
	if err != nil {
		return 0, err
	}
	defer fh.Close()

	indexOffset := int64(w.dataEnd)
	idx := make([]byte, 0, int(total)*indexEntrySize)
	var entry [indexEntrySize]byte
	for i := int64(0); i < total; i++ {
		e := w.index[i]
		binary.BigEndian.PutUint64(entry[0:8], e[0])
		binary.BigEndian.PutUint64(entry[8:16], e[1])
		idx = append(idx, entry[:]...)
	}
	if _, err := fh.WriteAt(idx, indexOffset); err != nil {
		return 0, err
	}
	footOff := indexOffset + int64(len(idx))
	var footer [footerSize]byte
	binary.BigEndian.PutUint64(footer[0:8], uint64(indexOffset))
	binary.BigEndian.PutUint64(footer[8:16], uint64(total))
	if _, err := fh.WriteAt(footer[:], footOff); err != nil {
		return 0, err
	}
	final := footOff + footerSize
	// Truncate right after the trailer footer: the .part file was
	// pre-allocated (fallocate) to the worst-case v1 cipher size, so any
	// bytes past final would be trailing zeros that break EOF trailer seeks.
	if err := fh.Truncate(final); err != nil {
		return 0, err
	}
	_ = os.Remove(w.sidecarPath())
	return final, nil
}
