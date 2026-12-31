// Files service, disk layer: every byte that moves between storage paths
// streams through a 32KB buffer (00_AI_RULES.md §3 — io.ReadAll on file
// bodies is strictly forbidden). Blob names are ULIDs; client filenames
// never reach the filesystem.
package files

import (
	"io"
	"os"
)

// copyBufferSize is the canonical 32KB streaming buffer.
const copyBufferSize = 32 * 1024

// copyStreamBlob streams src → dst through a 32KB buffer, creating dst with
// 0644 and truncating any existing file. Never buffers the body in RAM.
func copyStreamBlob(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, err
	}
	buf := make([]byte, copyBufferSize)
	n, err := io.CopyBuffer(out, in, buf)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}

// removeBlob deletes one storage blob (best-effort: missing files are fine).
func removeBlob(path string) {
	if path == "" {
		return
	}
	_ = os.Remove(path)
}

// subtreeBlobs deletes every blob in a subtree and returns the reclaimed
// byte total (folders carry no blob of their own).
func (s *Service) subtreeBlobs(userID string, nodes []File) int64 {
	var reclaimed int64
	for _, n := range nodes {
		if n.IsFolder || n.StorageKey == "" {
			continue
		}
		if fi, err := os.Stat(s.blobPath(userID, n.StorageKey)); err == nil {
			reclaimed += fi.Size()
		}
		removeBlob(s.blobPath(userID, n.StorageKey))
	}
	return reclaimed
}
