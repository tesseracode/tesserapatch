//go:build !windows

package workflow

import (
	"fmt"
	"os"
	"syscall"
)

type unixRootMeta struct{}

func defaultRootMeta() rootMeta { return a3RootAdapter{raw: unixRootMeta{}} }

func (unixRootMeta) classify(o a3RawObject) (a3RawClass, error) {
	if o.info == nil {
		return a3RawClass{}, fmt.Errorf("missing Unix metadata")
	}
	return a3RawClass{mode: o.info.Mode()}, nil
}

func (unixRootMeta) fileID(o a3RawObject) (a3RawID, error) {
	st, ok := o.info.Sys().(*syscall.Stat_t)
	if !ok {
		return a3RawID{}, fmt.Errorf("unsupported Unix metadata")
	}
	var raw a3RawID
	raw.exVol = uint64(st.Dev)
	ino := uint64(st.Ino)
	for i := 0; i < 8; i++ {
		raw.exID[i] = byte(ino >> (8 * i))
	}
	raw.exID[15] = 1 // a valid Unix tuple is never all-zero
	raw.exOK = true
	return raw, nil
}

func (unixRootMeta) pathLstat(path string) (a3RawObject, error) {
	fi, err := os.Lstat(path)
	return a3RawObject{info: fi}, err
}

func (unixRootMeta) openRoot(path string) (*os.Root, error) { return a3OpenRootDefault(path) }

func (unixRootMeta) closeRoot(r *os.Root) error { return r.Close() }

func (unixRootMeta) rootStat(r *os.Root) (a3RawObject, error) {
	fi, err := r.Stat(".")
	return a3RawObject{info: fi}, err
}

func (unixRootMeta) closeObject(a3RawObject) error { return nil }

func (unixRootMeta) depLstat(r *os.Root, rel string) string {
	fi, err := a3RootLstat(r, rel)
	sysOK := false
	if err == nil {
		_, sysOK = fi.Sys().(*syscall.Stat_t)
	}
	return a3DepClass(fi, err, false, sysOK)
}
