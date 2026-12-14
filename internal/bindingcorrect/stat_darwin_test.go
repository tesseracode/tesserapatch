//go:build darwin && !ios

package bindingcorrect

import "syscall"

func statTimes(_ string, st *syscall.Stat_t) (atime, ctime int64, birth birthTime) {
	return st.Atimespec.Nano(), st.Ctimespec.Nano(), birthTime{ns: st.Birthtimespec.Nano(), known: true}
}
