//go:build windows

package build

import (
	"os"

	"golang.org/x/sys/windows"
)

// flockExclusive acquires an exclusive byte-range lock on the first byte of f
// via LockFileEx. When nonBlocking is true it passes LOCKFILE_FAIL_IMMEDIATELY
// so a contended lock returns an error instead of blocking. This is the Windows
// counterpart of the Unix flock(2) advisory lock used by lock_unix.go.
func flockExclusive(f *os.File, nonBlocking bool) error {
	handle := windows.Handle(f.Fd())
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if nonBlocking {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	var overlapped windows.Overlapped
	return windows.LockFileEx(handle, flags, 0, 1, 0, &overlapped)
}

// flockUnlock releases the byte-range lock acquired by flockExclusive. The
// range (one byte at offset zero) and OVERLAPPED layout must match the lock.
func flockUnlock(f *os.File) error {
	handle := windows.Handle(f.Fd())
	var overlapped windows.Overlapped
	return windows.UnlockFileEx(handle, 0, 1, 0, &overlapped)
}
