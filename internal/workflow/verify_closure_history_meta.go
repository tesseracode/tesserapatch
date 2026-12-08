package workflow

import (
	"errors"
	"io/fs"
	"os"
)

// a3DepClass maps one Root.Lstat result to AE3's dependency classes.
// sysOK=false means the platform metadata was not the expected type.
func a3DepClass(fi fs.FileInfo, err error, reparse, sysOK bool) string {
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "absent"
		}
		return "inconclusive"
	}
	if !sysOK {
		return "unsupported"
	}
	if reparse {
		return "other-type"
	}
	m := fi.Mode()
	switch {
	case m.IsDir():
		return "dir"
	case m.IsRegular():
		return "file"
	}
	return "other-type"
}

// a3RootLstat is the W observer's no-follow read of one dependency
// prefix; only A5-T120's "following-links" test mutation swaps in Stat.
func a3RootLstat(r interface {
	Lstat(string) (fs.FileInfo, error)
	Stat(string) (fs.FileInfo, error)
}, rel string) (fs.FileInfo, error) {
	if a3Mut("following-links") {
		return r.Stat(rel)
	}
	return r.Lstat(rel)
}

// a3OpenRootDefault is A3's one root opener (the W phases' confined
// handle); registered in the module-wide os.OpenRoot inventory.
func a3OpenRootDefault(path string) (*os.Root, error) { return os.OpenRoot(path) }
