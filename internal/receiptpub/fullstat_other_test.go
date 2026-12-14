//go:build !darwin && !linux

package receiptpub

import "io/fs"

// statAttrs is unsupported here; full-attribute tests skip.
func statAttrs(fs.FileInfo) (attrs, bool) { return attrs{}, false }
