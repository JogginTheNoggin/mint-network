//go:build !unix

package p2p_test

import "time"

// cpuTime is not measured here: the measurement logs 0.
func cpuTime() time.Duration { return 0 }
