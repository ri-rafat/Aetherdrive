//go:build windows

// Package diskfree reports free/total bytes of the filesystem backing a
// path, for the admin overview panel.
package diskfree

import "golang.org/x/sys/windows"

// Statfs returns available and total bytes on the filesystem holding path.
func Statfs(path string) (freeBytes, totalBytes int64, err error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var freeAvail, total, free uint64
	err = windows.GetDiskFreeSpaceEx(p, &freeAvail, &total, &free)
	if err != nil {
		return 0, 0, err
	}
	return int64(freeAvail), int64(total), nil
}
