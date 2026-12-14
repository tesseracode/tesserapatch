//go:build unix

package receiptpub

import "syscall"

// readFlags never blocks on a FIFO swapped in after the no-follow
// type check; the opened descriptor is then rejected as non-regular.
const readFlags = syscall.O_RDONLY | syscall.O_NONBLOCK
