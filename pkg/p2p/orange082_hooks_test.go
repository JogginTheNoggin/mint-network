package p2p_test

import "github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"

// orange082Rate sets the chase's pace, where the build has one (D296).
func orange082Rate(c *p2p.Config, rate int) { c.ChaseItemRate = rate }

// orange082Kept is how many entries the host kept for the chase.
func orange082Kept(h *p2p.Host) uint64 { return h.ChaseItemsKept() }
