package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// D282 (Black's Round 18 note): a walk this node stopped by its own
// bounds counts as fresh for charging until its kept releases expire; a
// walk the peer stopped answering does not.
func TestWalkStoppedByOwnBoundIsNotCharged(t *testing.T) {
	now := time.Now()
	p := &peer{lastWalk: now.Add(-2 * askTTL)}
	if p.walkingLocked(now) {
		t.Fatal("a walk the peer left unanswered for 2×askTTL counts as fresh")
	}
	p.walkStopped = true
	if !p.walkingLocked(now) {
		t.Fatal("a walk stopped by this node's bound charges the peer")
	}
	p.lastWalk = now.Add(-4 * askTTL)
	if p.walkingLocked(now) {
		t.Fatal("a stopped walk still fresh once its kept releases expire")
	}
}

// D282: p2p.wait_mib and p2p.wait_total_mib set the waiting items' byte
// budgets.
func TestWaitBudgetsFromNodeJSON(t *testing.T) {
	var pol nodepolicy.Policy
	c := FromPolicy(pol)
	if c.WaitBytes != 4<<20 || c.WaitBytesTotal != 64<<20 {
		t.Fatalf("defaults: %d %d", c.WaitBytes, c.WaitBytesTotal)
	}
	pol.P2P.WaitMiB, pol.P2P.WaitTotalMiB = 8, 512
	c = FromPolicy(pol)
	if c.WaitBytes != 8<<20 || c.WaitBytesTotal != 512<<20 {
		t.Fatalf("set: %d %d", c.WaitBytes, c.WaitBytesTotal)
	}
}
