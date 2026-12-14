//go:build linux

package bindingcorrect

import "syscall"

// statTimes has no birth time on Linux: syscall.Stat_t does not carry
// it and statx is outside the standard library.
func statTimes(st *syscall.Stat_t) (atime, ctime, birth int64) {
	return st.Atim.Nano(), st.Ctim.Nano(), 0
}
