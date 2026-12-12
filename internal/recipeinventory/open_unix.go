//go:build (linux && !android) || (darwin && !ios)

package recipeinventory

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

func openAt(parent *os.File, name string, flags int) (*os.File, error) {
	if name == "" || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return nil, ErrUnsafe
	}
	conn, err := parent.SyscallConn()
	if err != nil {
		return nil, err
	}
	var fd int
	var openErr error
	err = conn.Control(func(parentFD uintptr) {
		for {
			fd, openErr = nativeOpenAt(int(parentFD), name, flags|syscall.O_CLOEXEC)
			if !errors.Is(openErr, syscall.EINTR) {
				break
			}
		}
	})
	if err != nil {
		return nil, err
	}
	if openErr != nil {
		return nil, &os.PathError{Op: "openat", Path: name, Err: openErr}
	}
	return os.NewFile(uintptr(fd), name), nil
}

// Inspection itself uses a no-follow, nonblocking open; a special file is
// classified by fstat without reading it. No rooted wrapper may retry links.
func statAt(parent *os.File, name string) (info fs.FileInfo, err error) {
	f, err := openAt(parent, name, regularFlags())
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	return f.Stat()
}
