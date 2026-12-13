//go:build (!linux || android) && (!darwin || ios)

package recipereceipt

import (
	"errors"
	"os"
)

// nativeLaneHost is false where no qualified descriptor-relative,
// no-follow directory open exists; lane reads then take the portable
// path, which refuses any present lane root rather than read it.
const nativeLaneHost = false

func openLaneRoot(root string) (*os.File, error) {
	return nil, &os.PathError{Op: "open", Path: root, Err: errors.ErrUnsupported}
}

func openLaneDir(_ *os.File, _, logical string) (*os.File, error) {
	return nil, &os.PathError{Op: "openat", Path: DisplayPath(logical), Err: errors.ErrUnsupported}
}

func isLaneShapeErr(error) bool { return false }
