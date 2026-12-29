package p2p_test

import (
	"os"
	"testing"
)

func partsFiles(t *testing.T, dir string) int {
	t.Helper()
	es, err := os.ReadDir(dir)
	must(t, err)
	return len(es)
}
