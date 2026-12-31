//go:build linux

// prealloc_linux.go — contiguous disk pre-allocation for upload .part files.
// Fallocate reserves the exact final cipher size up front, so the blob is
// physically contiguous on HDD platters (zero filesystem fragmentation) and
// the /complete commit is a 0 ms instant os.Rename(). Filesystems without
// fallocate support fall back to a plain Truncate (sparse file).
package uploads

import (
	"os"
	"syscall"
)

// preallocFile reserves size bytes of contiguous space for f.
func preallocFile(f *os.File, size int64) error {
	if size <= 0 {
		return nil
	}
	if err := syscall.Fallocate(int(f.Fd()), 0, 0, size); err == nil {
		return nil
	}
	// Fallback: sparse truncate keeps the logical size exact.
	return f.Truncate(size)
}
