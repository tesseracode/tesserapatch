//go:build linux

package receiptpub

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

const ext4SuperMagic = 0xEF53

const maxMountinfoBytes = 8 << 20

func platformStatfs(f *os.File) (fsInfo, error) {
	info, err := f.Stat()
	if err != nil {
		return fsInfo{}, err
	}
	id, ok := idOf(info)
	if !ok {
		return fsInfo{}, fmt.Errorf("no device identity")
	}
	conn, err := f.SyscallConn()
	if err != nil {
		return fsInfo{}, err
	}
	var st syscall.Statfs_t
	var statErr error
	if err := conn.Control(func(fd uintptr) { statErr = syscall.Fstatfs(int(fd), &st) }); err != nil {
		return fsInfo{}, err
	}
	if statErr != nil {
		return fsInfo{}, statErr
	}
	if uint32(st.Type) != ext4SuperMagic {
		return fsInfo{Name: fmt.Sprintf("magic-%#x", uint32(st.Type)), Dev: id.Dev}, nil
	}
	mounts, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return fsInfo{}, err
	}
	defer mounts.Close()
	table, err := io.ReadAll(io.LimitReader(mounts, maxMountinfoBytes))
	if err != nil {
		return fsInfo{}, err
	}
	name, ok := ext4FromMountinfo(table, id.Dev)
	return fsInfo{Name: name, Dev: id.Dev, Supported: ok}, nil
}
