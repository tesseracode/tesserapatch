//go:build unix

package receiptslot

import (
	"errors"
	"io/fs"
	"syscall"
)

// linkCount is a file's hard-link count.
func linkCount(info fs.FileInfo) (uint64, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint64(st.Nlink), true
}

// searchDenied reports a lookup refused because a directory on the
// path cannot be searched.
func searchDenied(err error) bool { return errors.Is(err, syscall.EACCES) }
