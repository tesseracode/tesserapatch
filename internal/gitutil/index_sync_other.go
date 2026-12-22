//go:build !windows

package gitutil

import (
	"fmt"
	"os"
)

func openIndexObject(path string, _ bool, dir bool) (*os.File, error) {
	if !dir {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("retained index %q is not regular", path)
		}
	}
	return os.Open(path)
}

func flushIndexHandle(f *os.File) error { return f.Sync() }
