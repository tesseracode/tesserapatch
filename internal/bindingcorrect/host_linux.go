//go:build linux && !android

package bindingcorrect

import (
	"io/fs"
	"syscall"
)

func sameChangeTime(a, b fs.FileInfo) bool {
	return a.Sys().(*syscall.Stat_t).Ctim == b.Sys().(*syscall.Stat_t).Ctim
}

// hostPathMax is the host's PATH_MAX, which counts the terminating NUL.
const hostPathMax = 4096
