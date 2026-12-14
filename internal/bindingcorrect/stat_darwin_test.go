//go:build darwin

package bindingcorrect

import "syscall"

func statTimes(st *syscall.Stat_t) (atime, ctime, birth int64) {
	return st.Atimespec.Nano(), st.Ctimespec.Nano(), st.Birthtimespec.Nano()
}
