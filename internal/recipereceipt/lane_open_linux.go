//go:build linux && !android

package recipereceipt

import "syscall"

func nativeLaneOpenAt(parent int, name string, flags int) (int, error) {
	return syscall.Openat(parent, name, flags, 0)
}
