//go:build (linux && !android) || (darwin && !ios)

package recipereceipt

import (
	"errors"
	"os"
	"syscall"
)

// nativeLaneHost reports that lane reads use descriptor-relative,
// no-follow opens on this host.
const nativeLaneHost = true

// laneDirFlags open only a directory: a link at the name fails (ELOOP
// or ENOTDIR) and a FIFO or device fails with ENOTDIR before any driver
// open, so a lane read never blocks on, or follows, a planted object.
func laneDirFlags() int {
	return os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK | syscall.O_DIRECTORY
}

// openLaneRoot opens the workspace root the caller resolved. A link at
// the root itself is followed (temporary directories sit below /var on
// macOS); every name below it is opened relative to its parent.
func openLaneRoot(root string) (*os.File, error) {
	return os.OpenFile(root, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NONBLOCK, 0)
}

// openLaneDir opens one directory component below parent without
// following a link. Errors are PathErrors naming logical, the
// workspace-relative path as DisplayPath renders it, and the returned
// file carries that name, so a planted name never reaches a diagnostic
// raw.
func openLaneDir(parent *os.File, name, logical string) (*os.File, error) {
	logical = DisplayPath(logical)
	if !laneComponent(name) {
		return nil, &os.PathError{Op: "openat", Path: logical, Err: syscall.EINVAL}
	}
	conn, err := parent.SyscallConn()
	if err != nil {
		return nil, &os.PathError{Op: "openat", Path: logical, Err: err}
	}
	fd := -1
	var openErr error
	err = conn.Control(func(parentFD uintptr) {
		for {
			fd, openErr = nativeLaneOpenAt(int(parentFD), name, laneDirFlags()|syscall.O_CLOEXEC)
			if !errors.Is(openErr, syscall.EINTR) {
				return
			}
		}
	})
	if err != nil {
		return nil, &os.PathError{Op: "openat", Path: logical, Err: err}
	}
	if openErr != nil {
		return nil, &os.PathError{Op: "openat", Path: logical, Err: openErr}
	}
	return os.NewFile(uintptr(fd), logical), nil
}

// isLaneShapeErr reports an open that found a link or a non-directory.
func isLaneShapeErr(err error) bool {
	return errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.ENOTDIR)
}
