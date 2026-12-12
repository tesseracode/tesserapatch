//go:build (!linux || android) && (!darwin || ios)

package recipeinventory

import (
	"io/fs"
	"os"
)

const supported = false

func regularFlags() int   { return 0 }
func directoryFlags() int { return 0 }

func identity(fs.FileInfo, bool) (Identity, error) {
	return Identity{}, ErrUnsupported
}

func openAt(*os.File, string, int) (*os.File, error) { return nil, ErrUnsupported }
func statAt(*os.File, string) (fs.FileInfo, error)   { return nil, ErrUnsupported }
