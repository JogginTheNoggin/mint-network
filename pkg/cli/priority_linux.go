//go:build linux

package cli

import (
	"os"
	"strconv"
	"syscall"
)

// lowerPriority sets the nice value of every thread of this process to n
// (D232). On Linux a nice value belongs to a thread, not the process:
// setpriority(PRIO_PROCESS, 0) changes only the calling thread, and the
// Go runtime's other threads, which run the sandbox's goroutines just as
// often, stayed at 0 (ORANGE-056 prototype). Threads started later are
// cloned from a thread already set, so they inherit n. A thread at a
// higher nice value is refused by the system (only a privileged process
// may lower it), and the sandbox goes on as it is.
func lowerPriority(n int) error {
	tasks, err := os.ReadDir("/proc/self/task")
	if err != nil {
		return syscall.Setpriority(syscall.PRIO_PROCESS, 0, n)
	}
	var first error
	for _, t := range tasks {
		tid, err := strconv.Atoi(t.Name())
		if err != nil {
			continue
		}
		if err := syscall.Setpriority(syscall.PRIO_PROCESS, tid, n); err != nil && first == nil {
			first = err
		}
	}
	return first
}
