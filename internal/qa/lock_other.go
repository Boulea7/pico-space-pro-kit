//go:build !darwin && !linux

package qa

// lockFile is a no-op on platforms without flock. In-process mutexes and
// O_APPEND single-line writes still keep ledger appends atomic.
func lockFile(path string) (func(), error) {
	return func() {}, nil
}
