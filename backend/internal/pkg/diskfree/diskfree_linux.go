//go:build linux

// Package diskfree reports free/total bytes of the filesystem backing a
// path, for the admin overview panel.
package diskfree

import "syscall"

// Statfs returns available and total bytes on the filesystem holding path.
func Statfs(path string) (freeBytes, totalBytes int64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	// Bavail: free blocks available to unprivileged users — the honest
	// "free space" number for a dashboard.
	return int64(st.Bavail) * int64(st.Frsize), int64(st.Blocks) * int64(st.Frsize), nil
}
