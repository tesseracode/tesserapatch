//go:build darwin && !ios

package receiptpub

import (
	"fmt"
	"os"
	"syscall"
)

const mntLocal = 0x00001000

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
	name := make([]byte, 0, len(st.Fstypename))
	for _, c := range st.Fstypename {
		if c == 0 {
			break
		}
		name = append(name, byte(c))
	}
	local := st.Flags&mntLocal != 0
	return fsInfo{Name: string(name), Dev: id.Dev, Supported: string(name) == fsAPFS && local}, nil
}
