//go:build !windows

package build

import (
	"os"
	"syscall"
)

// flockExclusive acquires an exclusive advisory flock on f. When
// nonBlocking is true it uses LOCK_NB and returns immediately with an error
// if the lock is held by another process.
func flockExclusive(f *os.File, nonBlocking bool) error {
	flags := syscall.LOCK_EX
	if nonBlocking {
		flags |= syscall.LOCK_NB
	}
	return syscall.Flock(int(f.Fd()), flags)
}

// flockUnlock releases an advisory flock held on f.
func flockUnlock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
