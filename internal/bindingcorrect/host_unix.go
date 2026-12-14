//go:build (linux && !android) || (darwin && !ios)

package bindingcorrect

import (
	"errors"
	"syscall"
)

// hostSupported reports a host whose native snapshot (no-follow
// descriptor walks, device/inode identity) is qualified for assessment
// (OL-D107 decision 7: linux and darwin only). It is a variable only so
// tests can exercise the refusal on a qualified host.
var hostSupported = true

// isShapeRefusal reports a no-follow open that met a symbolic link or a
// non-directory where a directory was required.
func isShapeRefusal(err error) bool {
	return errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.ENOTDIR)
}
