package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// C50.3 (Black, R90 D; C49 term 6's last step): poon doctor reads the
// credit path's disk wait. With GET /v1/chases' disk_wait_since set, the
// p2p check warns, names the wait and when it began, and says to free disk
// space; with it unset, nothing is added.
func TestC50DoctorWarnsOnTheDiskWait(t *testing.T) {
	since := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	warn, notes, fix := chasesNotes(rpc.ChasesReply{DiskWaitSince: &since})
	if !warn {
		t.Fatal("doctor does not warn while the node waits for disk space")
	}
	if len(notes) != 1 || !strings.Contains(notes[0], p2p.WaitDisk) || !strings.Contains(notes[0], since.Format(time.RFC3339)) {
		t.Fatalf("notes %q", notes)
	}
	if !strings.Contains(fix, "free disk space") {
		t.Fatalf("fix %q", fix)
	}
	if warn, notes, fix := chasesNotes(rpc.ChasesReply{}); warn || len(notes) != 0 || fix != "" {
		t.Fatalf("no disk wait: %v %q %q", warn, notes, fix)
	}
}
