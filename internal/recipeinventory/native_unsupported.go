//go:build (!linux || android) && (!darwin || ios)

package recipeinventory

import "io/fs"

const supported = false

func regularFlags() int   { return 0 }
func directoryFlags() int { return 0 }

func identity(fs.FileInfo, bool) (Identity, error) {
	return Identity{}, ErrUnsupported
}
