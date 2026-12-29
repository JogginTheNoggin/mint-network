package nodepolicy

import (
	"runtime"
	"testing"
)

func TestCheckFileLimit(t *testing.T) {
	f := CheckFileLimit(0)
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" || runtime.GOOS == "js" {
		if f.Known {
			t.Fatalf("%+v on %s", f, runtime.GOOS)
		}
		return
	}
	if !f.Known || f.Need != FileRoom || f.Low != (f.Soft < FileRoom) {
		t.Fatalf("%+v", f)
	}
	if g := CheckFileLimit(f.Soft); !g.Low || g.String() == "" {
		t.Fatalf("a limit below the need is not low: %+v", g)
	}
}
