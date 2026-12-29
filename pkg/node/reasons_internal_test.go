package node

import (
	"testing"
)

// The release status shows is the one SetRelease named (W-10, D184).
func TestRunningRelease(t *testing.T) {
	old := running
	t.Cleanup(func() { running = old })
	SetRelease("1.2.3", "abc123")
	if r := RunningRelease(); r.Version != "1.2.3" || r.Commit != "abc123" {
		t.Fatalf("%+v", r)
	}
}
