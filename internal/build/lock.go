package build

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// projectHash returns the first 8 bytes of the SHA-256 of the absolute
// project path as 16 hex chars. It correlates lock files and log file names
// for the same project without exposing the full path.
func projectHash(projectAbs string) string {
	sum := sha256.Sum256([]byte(projectAbs))
	return hex.EncodeToString(sum[:8])
}

// LockPath returns the per-project build lock path under <cacheDir>/locks.
// The hash is derived from the absolute project path so parallel agents
// building the same checkout serialize on one flock while different projects
// build concurrently.
func LockPath(cacheDir, projectAbs string) string {
	return filepath.Join(cacheDir, "locks", "build-"+projectHash(projectAbs)+".lock")
}

// FileLock is an exclusive advisory flock held for the duration of a build.
type FileLock struct {
	file *os.File
	path string
}

// AcquireLock creates the lock directory/file and blocks until the exclusive
// lock is acquired (another build of the same project finishes first).
func AcquireLock(path string) (*FileLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create build lock directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open build lock %s: %w", path, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("acquire build lock %s: %w", path, err)
	}
	return &FileLock{file: f, path: path}, nil
}

// TryAcquireLock is the non-blocking variant used by tests and conflict probes.
func TryAcquireLock(path string) (*FileLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create build lock directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open build lock %s: %w", path, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("lock busy: %w", err)
	}
	return &FileLock{file: f, path: path}, nil
}

// Release releases the flock and closes the lock file.
func (l *FileLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	return l.file.Close()
}

// Path returns the lock file path.
func (l *FileLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}
