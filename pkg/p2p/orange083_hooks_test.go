package p2p_test

import "github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"

// orange083Steps sets the chase's roll steps a second, where the build
// has the setting (D297).
func orange083Steps(c *p2p.Config, steps int) { c.ChaseStepRate = steps }

// orange083Rolls is how many rolls the chase let through, where the
// build counts them (D297).
func orange083Rolls(h *p2p.Host) uint64 { return h.ChaseRollsTaken() }
