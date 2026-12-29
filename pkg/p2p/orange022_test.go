package p2p_test

func restarts(offsets []uint64) int {
	n := 0
	for i, o := range offsets {
		if o == 0 && i > 0 {
			n++
		}
	}
	return n
}
