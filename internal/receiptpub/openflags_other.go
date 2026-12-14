//go:build !unix

package receiptpub

import "os"

const readFlags = os.O_RDONLY
