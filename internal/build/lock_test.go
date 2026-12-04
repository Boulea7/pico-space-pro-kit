package build

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLockPathDeterministicAndScoped(t *testing.T) {
	cache := "/tmp/spacepro-cache"
	p1 := LockPath(cache, "/Users/tester/Developer/Personal/vibelab-starter")
	p2 := LockPath(cache, "/Users/tester/Developer/Personal/vibelab-starter")
	p3 := LockPath(cache, "/Users/tester/Developer/Personal/other-app")
	if p1 != p2 {
		t.Fatalf("same project must map to same lock: %s vs %s", p1, p2)
	}
	if p1 == p3 {
		t.Fatalf("different projects must map to different locks: %s", p1)
	}
	if !strings.HasPrefix(p1, filepath.Join(cache, "locks", "build-")) || !strings.HasSuffix(p1, ".lock") {
		t.Fatalf("lock path shape wrong: %s", p1)
	}
	base := filepath.Base(p1)
	hash := strings.TrimSuffix(strings.TrimPrefix(base, "build-"), ".lock")
	if len(hash) != 16 {
		t.Fatalf("expected 16 hex hash chars, got %q", hash)
	}
}

func TestFileLockExclusiveAndRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "locks", "build-test.lock")
	first, err := AcquireLock(path)
	if err != nil {
		t.Fatalf("AcquireLock failed: %v", err)
	}
	if first.Path() != path {
		t.Fatalf("lock path = %q want %q", first.Path(), path)
	}

	// A second non-blocking acquisition on the same file must fail while held.
	busy, err := TryAcquireLock(path)
	if err == nil {
		_ = busy.Release()
		t.Fatal("expected lock contention error for second holder")
	}

	if err := first.Release(); err != nil {
		t.Fatalf("release first lock: %v", err)
	}

	// After release, a new acquisition succeeds.
	second, err := TryAcquireLock(path)
	if err != nil {
		t.Fatalf("acquire after release failed: %v", err)
	}
	if err := second.Release(); err != nil {
		t.Fatalf("release second lock: %v", err)
	}
}
