//go:build darwin && !ios

package recipereceipt

import (
	"syscall"
	"unsafe"
)

// Darwin's openat BSD syscall is 463. The frozen stdlib syscall package
// does not export Openat; Syscall6 preserves the kernel's no-follow result.
const darwinLaneOpenat = 463

func nativeLaneOpenAt(parent int, name string, flags int) (int, error) {
	p, err := syscall.BytePtrFromString(name)
	if err != nil {
		return -1, err
	}
	fd, _, errno := syscall.Syscall6(darwinLaneOpenat, uintptr(parent),
		uintptr(unsafe.Pointer(p)), uintptr(flags), 0, 0, 0)
	if errno != 0 {
		return -1, errno
	}
	return int(fd), nil
}
