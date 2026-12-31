//go:build !linux

// prealloc_other.go — non-Linux pre-allocation fallback: a plain Truncate
// reserves the logical size (sparse where the filesystem supports it).
package uploads

import "os"

// preallocFile reserves size logical bytes for f (best-effort, no fallocate).
func preallocFile(f *os.File, size int64) error {
	if size <= 0 {
		return nil
	}
	return f.Truncate(size)
}
