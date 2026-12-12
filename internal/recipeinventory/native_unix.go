//go:build (linux && !android) || (darwin && !ios)

package recipeinventory

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

const supported = true

func regularFlags() int {
	return os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
}

func directoryFlags() int {
	return regularFlags() | syscall.O_DIRECTORY
}

func identity(info fs.FileInfo, regular bool) (Identity, error) {
	if info.Mode()&os.ModeSymlink != 0 ||
		(regular && (!info.Mode().IsRegular() || info.Mode()&^fs.ModePerm != 0)) {
		return Identity{}, fmt.Errorf("%w: not a plain regular file", ErrUnsafe)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil || st.Ino == 0 {
		return Identity{}, fmt.Errorf("%w: native identity unavailable", ErrUnsafe)
	}
	if regular && st.Nlink != 1 {
		return Identity{}, fmt.Errorf("%w: multiply-linked file", ErrUnsafe)
	}
	return Identity{Device: uint64(st.Dev), Inode: uint64(st.Ino)}, nil
}
