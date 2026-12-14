//go:build darwin && !ios

package cli

import "syscall"

func cbStatTimes(_ string, st *syscall.Stat_t) (ctime int64, birth cbBirth) {
	return st.Ctimespec.Nano(), cbBirth{ns: st.Birthtimespec.Nano(), known: true}
}
