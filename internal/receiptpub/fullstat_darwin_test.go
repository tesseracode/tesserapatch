//go:build darwin

package receiptpub

import (
	"io/fs"
	"syscall"
)

// statAttrs returns the kernel attributes the no-op guarantee covers.
// Access time is deliberately absent (OL-D110).
func statAttrs(info fs.FileInfo) (attrs, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return attrs{}, false
	}
	return attrs{
		Uid: st.Uid, Gid: st.Gid, Dev: uint64(st.Dev), Ino: st.Ino, Nlink: uint64(st.Nlink),
		MTime: st.Mtimespec.Nano(), CTime: st.Ctimespec.Nano(), Birth: st.Birthtimespec.Nano(), HasBirth: true,
	}, true
}
