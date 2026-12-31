//go:build !linux && !windows

// Package diskfree reports free/total bytes of the filesystem backing a
// path, for the admin overview panel.
package diskfree

// Statfs is unsupported on this platform: returns zeros (UI shows "n/a").
func Statfs(path string) (freeBytes, totalBytes int64, err error) {
	return 0, 0, nil
}
