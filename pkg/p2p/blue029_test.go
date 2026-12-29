package p2p_test

import (
	"os"
	"testing"
)

// damageLog flips one byte in every 50 of a pool log, in place, so the
// node's open file reads the damage back.
func damageLog(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for i := 40; i < len(b); i += 50 {
		if _, err := f.WriteAt([]byte{b[i] ^ 0xff}, int64(i)); err != nil {
			t.Fatal(err)
		}
	}
}
