//go:build linux && !android

package bindingcorrect

import (
	"runtime"
	"syscall"
	"unsafe"
)

// statTimes reads birth time through statx(2): syscall.Stat_t does not
// carry it. Where statx is unavailable (an unknown architecture, an old
// kernel) or the filesystem does not report STATX_BTIME, birth time is
// explicitly unknown, never zero.
func statTimes(path string, st *syscall.Stat_t) (atime, ctime int64, birth birthTime) {
	return st.Atim.Nano(), st.Ctim.Nano(), statxBirth(path)
}

type statxTimestamp struct {
	sec  int64
	nsec uint32
	_    int32
}

// statxBuf is struct statx (256 bytes).
type statxBuf struct {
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
	atime          statxTimestamp
	btime          statxTimestamp
	ctime          statxTimestamp
	mtime          statxTimestamp
	_              [16]uint64
}

// struct statx is 256 bytes with btime at offset 80 on every
// architecture; a layout mistake fails the build.
var (
	_ [256 - unsafe.Sizeof(statxBuf{})]byte
	_ [unsafe.Sizeof(statxBuf{}) - 256]byte
	_ [80 - unsafe.Offsetof(statxBuf{}.btime)]byte
	_ [unsafe.Offsetof(statxBuf{}.btime) - 80]byte
)

const (
	statxBtime        = 0x800
	atSymlinkNoFollow = 0x100
	atFDCWD           = -100
)

func statxNumber() (uintptr, bool) {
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

func statxBirth(path string) birthTime {
	nr, ok := statxNumber()
	if !ok {
		return birthTime{}
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return birthTime{}
	}
	var buf statxBuf
	dirfd := atFDCWD
	_, _, errno := syscall.Syscall6(nr, uintptr(dirfd), uintptr(unsafe.Pointer(p)), atSymlinkNoFollow, statxBtime, uintptr(unsafe.Pointer(&buf)), 0)
	if errno != 0 || buf.mask&statxBtime == 0 {
		return birthTime{}
	}
	return birthTime{ns: buf.btime.sec*1e9 + int64(buf.btime.nsec), known: true}
}
