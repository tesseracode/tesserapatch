//go:build windows

package workflow

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	a3Kernel32          = syscall.NewLazyDLL("kernel32.dll")
	a3ProcGetFileInfoEx = a3Kernel32.NewProc("GetFileInformationByHandleEx")
)

const (
	a3FileIDInfoClass      = 0x12
	a3FileAttrDirectory    = 0x10
	a3FileAttrReparsePoint = 0x400
	a3FileReadAttributes   = 0x80
	a3OpenReparsePointFlag = 0x00200000
	a3BackupSemanticsFlag  = 0x02000000
)

type a3FileIDInfo struct {
	VolumeSerialNumber uint64
	FileID             [16]byte
}

type windowsRootMeta struct{}

func defaultRootMeta() rootMeta { return a3RootAdapter{raw: windowsRootMeta{}} }

func (windowsRootMeta) classify(o a3RawObject) (a3RawClass, error) {
	var bhfi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(o.handle), &bhfi); err != nil {
		return a3RawClass{}, err
	}
	return a3RawClass{attributes: bhfi.FileAttributes, windows: true}, nil
}

func (windowsRootMeta) fileID(o a3RawObject) (a3RawID, error) {
	var raw a3RawID
	if err := a3ProcGetFileInfoEx.Find(); err != nil {
		return raw, err
	}
	var info a3FileIDInfo
	r1, _, _ := a3ProcGetFileInfoEx.Call(o.handle, a3FileIDInfoClass, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	if r1 == 0 {
		return raw, fmt.Errorf("GetFileInformationByHandleEx failed")
	}
	raw.exVol = info.VolumeSerialNumber
	raw.exID = info.FileID
	raw.exOK = true
	return raw, nil
}

// pathOpen opens one no-follow handle (m6 site).
func (m windowsRootMeta) pathOpen(path string) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return syscall.InvalidHandle, err
	}
	return syscall.CreateFile(p, a3FileReadAttributes,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, a3BackupSemanticsFlag|a3OpenReparsePointFlag, 0)
}

// closeDot closes the file owner, not its borrowed Fd (m5 site).
func (windowsRootMeta) closeDot(f *os.File) error {
	return f.Close()
}

func (m windowsRootMeta) pathLstat(path string) (a3RawObject, error) {
	h, err := m.pathOpen(path)
	return a3RawObject{handle: uintptr(h)}, err
}

func (windowsRootMeta) openRoot(path string) (*os.Root, error) { return a3OpenRootDefault(path) }

func (windowsRootMeta) closeRoot(r *os.Root) error { return r.Close() }

func (windowsRootMeta) rootStat(r *os.Root) (a3RawObject, error) {
	f, err := r.Open(".")
	if err != nil {
		return a3RawObject{}, err
	}
	return a3RawObject{file: f, handle: f.Fd()}, nil
}

func (m windowsRootMeta) closeObject(o a3RawObject) error {
	if o.file != nil {
		return m.closeDot(o.file)
	}
	return syscall.CloseHandle(syscall.Handle(o.handle))
}

func (windowsRootMeta) depLstat(r *os.Root, rel string) string {
	fi, err := a3RootLstat(r, rel)
	reparse, sysOK := false, false
	if err == nil {
		if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
			sysOK = true
			reparse = d.FileAttributes&a3FileAttrReparsePoint != 0
		}
	}
	return a3DepClass(fi, err, reparse, sysOK)
}
