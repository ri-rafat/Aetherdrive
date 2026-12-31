//go:build linux

// Linux kernel page-cache hints (Phase 8C-2), zero CGO: pure syscall.
// AdviseSequential enables aggressive sequential read-ahead (boosts HDD
// throughput); AdviseDontNeed drops the file's pages after streaming so huge
// downloads never evict SQLite's hot page cache.
package fsopt

import (
	"os"
	"syscall"
)

const (
	fadvSequential = 2 // POSIX_FADV_SEQUENTIAL
	fadvDontNeed   = 4 // POSIX_FADV_DONTNEED
)

func fadvise(f *os.File, advice int) {
	if f == nil {
		return
	}
	// offset=0, len=0 applies the hint to the whole file.
	_, _, _ = syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, uintptr(advice), 0, 0)
}

// AdviseSequential hints sequential access for the whole file.
func AdviseSequential(f *os.File) { fadvise(f, fadvSequential) }

// AdviseDontNeed hints that the file's cached pages are no longer needed.
func AdviseDontNeed(f *os.File) { fadvise(f, fadvDontNeed) }
