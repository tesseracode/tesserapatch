//go:build unix

package receiptpub

import (
	"io/fs"
	"syscall"
)

// identitySupported reports whether device/inode identities and link
// counts are available, so ownership and directory replacement can be
// proved.
const identitySupported = true

func idOf(info fs.FileInfo) (fileID, bool) {
	if info == nil {
		return fileID{}, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileID{}, false
	}
	return fileID{Dev: uint64(st.Dev), Ino: uint64(st.Ino), Nlink: uint64(st.Nlink)}, true
}
