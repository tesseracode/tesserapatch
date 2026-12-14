//go:build !unix

package receiptpub

import "io/fs"

// identitySupported is false: this platform exposes no device/inode
// identity through os.FileInfo, so ownership cannot be proved and every
// journal-bearing state classifies as a conflict.
const identitySupported = false

func idOf(fs.FileInfo) (fileID, bool) { return fileID{}, false }
