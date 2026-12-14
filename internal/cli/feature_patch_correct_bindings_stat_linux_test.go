//go:build linux && !android

package cli

import (
	"runtime"
	"syscall"
	"unsafe"
)

// cbStatTimes reads birth time through statx(2): syscall.Stat_t does
// not carry it. Where statx is unavailable (an unknown architecture, an
// old kernel) or the filesystem does not report STATX_BTIME, birth time
// is explicitly unknown, never zero. It mirrors the bindingcorrect
// package's test facility.
func cbStatTimes(path string, st *syscall.Stat_t) (ctime int64, birth cbBirth) {
	return st.Ctim.Nano(), cbStatxBirth(path)
}

type cbStatxTimestamp struct {
	sec  int64
	nsec uint32
	_    int32
}

// cbStatxBuf is struct statx (256 bytes).
type cbStatxBuf struct {
	mask           uint32
	blksize        uint32
	attributes     uint64
	nlink          uint32
	uid            uint32
	gid            uint32
	mode           uint16
	_              uint16
	ino            uint64
	size           uint64
	blocks         uint64
	attributesMask uint64
	atime          cbStatxTimestamp
	btime          cbStatxTimestamp
	ctime          cbStatxTimestamp
	mtime          cbStatxTimestamp
	_              [16]uint64
}

// struct statx is 256 bytes with btime at offset 80 on every
// architecture; a layout mistake fails the build.
var (
	_ [256 - unsafe.Sizeof(cbStatxBuf{})]byte
	_ [unsafe.Sizeof(cbStatxBuf{}) - 256]byte
	_ [80 - unsafe.Offsetof(cbStatxBuf{}.btime)]byte
	_ [unsafe.Offsetof(cbStatxBuf{}.btime) - 80]byte
)

const (
	cbStatxBtime        = 0x800
	cbAtSymlinkNoFollow = 0x100
	cbAtFDCWD           = -100
)

func cbStatxNumber() (uintptr, bool) {
	switch runtime.GOARCH {
	case "amd64":
		return 332, true
	case "386", "ppc64", "ppc64le":
		return 383, true
	case "arm":
		return 397, true
	case "arm64", "riscv64", "loong64":
		return 291, true
	case "s390x":
		return 379, true
	}
	return 0, false
}

func cbStatxBirth(path string) cbBirth {
	nr, ok := cbStatxNumber()
	if !ok {
		return cbBirth{}
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return cbBirth{}
	}
	var buf cbStatxBuf
	dirfd := cbAtFDCWD
	_, _, errno := syscall.Syscall6(nr, uintptr(dirfd), uintptr(unsafe.Pointer(p)), cbAtSymlinkNoFollow, cbStatxBtime, uintptr(unsafe.Pointer(&buf)), 0)
	if errno != 0 || buf.mask&cbStatxBtime == 0 {
		return cbBirth{}
	}
	return cbBirth{ns: buf.btime.sec*1e9 + int64(buf.btime.nsec), known: true}
}
