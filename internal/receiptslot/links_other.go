//go:build !unix

package receiptslot

import "io/fs"

// linkCount is unknown here, so every existing file is compared with
// every slot.
func linkCount(fs.FileInfo) (uint64, bool) { return 0, false }

// searchDenied is never assumed here: an access failure leaves the
// answer open.
func searchDenied(error) bool { return false }
