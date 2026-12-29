package p2p_test

import (
	"os"
	"testing"
)

func partsBytes(t *testing.T, dir string) uint64 {
	t.Helper()
	es, err := os.ReadDir(dir)
	must(t, err)
	var n uint64
	for _, e := range es {
		if fi, err := e.Info(); err == nil {
			n += uint64(fi.Size())
		}
	}
	return n
}
