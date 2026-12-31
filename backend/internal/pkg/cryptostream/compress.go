// compress.go — Phase 6A selective block compression classifier and fast
// compress/flate Level-1 (BestSpeed) helpers. Zero-CPU-waste design: files
// that are already compressed (archives, media, images, office docs) are
// detected by extension/MIME and bypass compression entirely (0% CPU).
package cryptostream

import (
	"bytes"
	"compress/flate"
	"io"
	"path/filepath"
	"strings"
)

// Block header bytes stored as the first byte INSIDE the sealed payload.
const (
	// BlockRaw marks a verbatim uncompressed block.
	BlockRaw byte = 0x00
	// BlockCompressed marks a flate BestSpeed compressed block.
	BlockCompressed byte = 0x01
	// CompressionMinSaving is the minimum bytes a compressed block must
	// save over the raw block to be worth storing compressed.
	CompressionMinSaving = 64
)

// incompressibleExts are already-compressed formats: never burn CPU on them.
var incompressibleExts = map[string]bool{
	".zip": true, ".gz": true, ".7z": true, ".rar": true, ".xz": true,
	".zst": true, ".mp4": true, ".mkv": true, ".webm": true, ".avi": true,
	".mov": true, ".mp3": true, ".aac": true, ".flac": true, ".ogg": true,
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
	".pdf": true, ".docx": true, ".xlsx": true, ".pptx": true, ".apk": true,
	".iso": true, ".bz2": true, ".tgz": true, ".wav": true, ".avif": true,
}

// compressibleExts are text/source formats that squeeze very well.
var compressibleExts = map[string]bool{
	".txt": true, ".md": true, ".json": true, ".csv": true, ".xml": true,
	".sql": true, ".log": true, ".svg": true, ".html": true, ".css": true,
	".js": true, ".ts": true, ".tsx": true, ".go": true, ".py": true,
	".yaml": true, ".yml": true, ".sh": true, ".conf": true, ".ini": true,
	".toml": true, ".jsx": true, ".mjs": true, ".rst": true, ".env": true,
}

// incompressibleMimePrefixes cover media types without a known extension.
var incompressibleMimePrefixes = []string{
	"video/", "audio/", "image/",
}

// ShouldCompress reports whether a file's plaintext blocks are worth
// attempting flate compression on. Extension wins; then MIME; otherwise
// text/* and json MIME types compress, everything else bypasses (0% CPU).
func ShouldCompress(filename, mimeType string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	if incompressibleExts[ext] {
		return false
	}
	if compressibleExts[ext] {
		return true
	}
	mime := strings.ToLower(strings.TrimSpace(mimeType))
	if mime == "" {
		return false // unknown type: skip compression, stay zero-CPU
	}
	for _, p := range incompressibleMimePrefixes {
		if strings.HasPrefix(mime, p) {
			return false
		}
	}
	if strings.HasPrefix(mime, "text/") ||
		strings.Contains(mime, "json") || strings.Contains(mime, "xml") ||
		strings.Contains(mime, "javascript") || strings.Contains(mime, "yaml") {
		return true
	}
	return false
}

// flateBestSpeed compresses src at Level 1 (BestSpeed — fast, low CPU).
func flateBestSpeed(src []byte, dst *bytes.Buffer) {
	w, _ := flate.NewWriter(dst, flate.BestSpeed)
	_, _ = w.Write(src)
	_ = w.Close()
}

// flateExpand decompresses a self-delimiting BestSpeed flate stream and
// returns exactly want bytes (error when the stream is short or long).
func flateExpand(payload []byte, want int) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(payload))
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, int64(want)+1))
	if err != nil {
		return nil, err
	}
	if len(out) != want {
		return nil, errShortBlock
	}
	return out, nil
}
