//go:build darwin && !ios

package bindingcorrect

import (
	"io/fs"
	"syscall"
)

func sameChangeTime(a, b fs.FileInfo) bool {
	return a.Sys().(*syscall.Stat_t).Ctimespec == b.Sys().(*syscall.Stat_t).Ctimespec
}

// hostPathMax is the host's PATH_MAX, which counts the terminating NUL.
const hostPathMax = 1024
