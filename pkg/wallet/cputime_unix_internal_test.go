//go:build unix

package wallet

import (
	"syscall"
	"time"
)

// cpuTime is the process's user and system CPU time so far: what the
// code being timed used, whatever else the box runs.
func cpuTime() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
