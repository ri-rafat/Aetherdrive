// Zero-churn streaming buffers (Phase 8C-2): sync.Pool-backed 256 KB (HDD)
// and 64 KB (SSD) []byte buffers keep GC pauses and RAM spikes flat under
// 30+ concurrent transfers. Non-standard sizes allocate normally.
package fsopt

import "sync"

const (
	// SizeHDD is the 256 KB track-friendly streaming buffer for HDD profiles.
	SizeHDD = 256 * 1024
	// SizeSSD is the 64 KB streaming buffer for SSD profiles.
	SizeSSD = 64 * 1024
)

var (
	poolHDD = sync.Pool{New: func() any { b := make([]byte, SizeHDD); return &b }}
	poolSSD = sync.Pool{New: func() any { b := make([]byte, SizeSSD); return &b }}
)

// GetBuffer returns a reusable buffer of exactly size bytes. Supported pooled
// sizes: 256 KB and 64 KB; any other size is freshly allocated.
func GetBuffer(size int) []byte {
	switch {
	case size == SizeHDD:
		return (*poolHDD.Get().(*[]byte))[:SizeHDD]
	case size == SizeSSD:
		return (*poolSSD.Get().(*[]byte))[:SizeSSD]
	case size <= 0:
		return make([]byte, SizeSSD)
	default:
		return make([]byte, size)
	}
}

// PutBuffer returns a pooled buffer to its pool. Buffers of other sizes are
// simply dropped for the GC.
func PutBuffer(b []byte) {
	if b == nil {
		return
	}
	switch cap(b) {
	case SizeHDD:
		bb := b[:SizeHDD]
		poolHDD.Put(&bb)
	case SizeSSD:
		bb := b[:SizeSSD]
		poolSSD.Put(&bb)
	}
}
