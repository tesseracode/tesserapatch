//go:build windows

package gitutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func openIndexObject(path string, writable, dir bool) (*os.File, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(abs, `\\?\`) {
		if strings.HasPrefix(abs, `\\`) {
			abs = `\\?\UNC\` + abs[2:]
		} else {
			abs = `\\?\` + abs
		}
	}
	name, err := syscall.UTF16PtrFromString(abs)
	if err != nil {
		return nil, err
	}
	var access uint32
	if writable {
		access = syscall.GENERIC_READ | syscall.GENERIC_WRITE
	}
	flags := uint32(syscall.FILE_FLAG_OPEN_REPARSE_POINT)
	if dir {
		flags |= syscall.FILE_FLAG_BACKUP_SEMANTICS
	}
	h, err := syscall.CreateFile(name, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, flags, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open index object", Path: path, Err: err}
	}
	var info syscall.ByHandleFileInformation
	err = syscall.GetFileInformationByHandle(h, &info)
	if err == nil && info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		err = fmt.Errorf("refusing index reparse point %q", path)
	}
	if err != nil {
		return nil, errors.Join(err, syscall.CloseHandle(h))
	}
	return os.NewFile(uintptr(h), path), nil
}

func flushIndexHandle(f *os.File) error {
	return syscall.FlushFileBuffers(syscall.Handle(f.Fd()))
}
