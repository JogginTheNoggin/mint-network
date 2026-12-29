//go:build !unix

package wallet

import "time"

// cpuTime is the wall clock where CPU time is not read: only differences
// are used.
func cpuTime() time.Duration { return time.Duration(time.Now().UnixNano()) }
