//go:build unix && !linux

package cli

import "syscall"

// lowerPriority sets this process's nice value to n (D232), so the
// sandbox gives way to the person's own node when the CPU is busy. A
// process already at a higher nice value is refused by the system (only
// a privileged process may lower it), and the sandbox goes on as it is.
func lowerPriority(n int) error {
	return syscall.Setpriority(syscall.PRIO_PROCESS, 0, n)
}
