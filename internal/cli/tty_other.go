//go:build !darwin && !freebsd && !netbsd && !openbsd && !linux

package cli

import "os"

func isFileTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
