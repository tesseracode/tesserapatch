//go:build linux && !android

package recipeinventory

import "syscall"

func nativeOpenAt(parent int, name string, flags int) (int, error) {
	return syscall.Openat(parent, name, flags, 0)
}
