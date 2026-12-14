//go:build (!linux && !darwin) || android || ios

package receiptpub

import (
	"fmt"
	"os"
	"runtime"
)

// platformStatfs qualifies nothing: only Linux ext4 and macOS APFS are
// qualified for this protocol (ADR-024 A10 Q6, OL-D107 decision 7).
func platformStatfs(*os.File) (fsInfo, error) {
	return fsInfo{Name: "unqualified-platform-" + runtime.GOOS}, fmt.Errorf("publication is not qualified on %s", runtime.GOOS)
}
