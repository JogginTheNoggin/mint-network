package node

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// D280: node.json's switch_settle_seconds sets the settle time a node
// that settles at all (the daemon) uses; a library caller that asks for
// none keeps none, and the setting is held to its bound.
func TestSettleTimeFromNodeJSON(t *testing.T) {
	for _, c := range []struct {
		opt  time.Duration
		set  int
		want time.Duration
	}{
		{0, 30, 0},
		{DefaultSwitchSettle, 0, DefaultSwitchSettle},
		{DefaultSwitchSettle, 30, 30 * time.Second},
		{DefaultSwitchSettle, 600, MaxSwitchSettle},
		{time.Hour, 0, MaxSwitchSettle},
	} {
		if got := settleTime(c.opt, nodepolicy.Policy{SwitchSettleSeconds: c.set}); got != c.want {
			t.Errorf("option %v, setting %d: %v, want %v", c.opt, c.set, got, c.want)
		}
	}
	if err := nodepolicy.BoundSwitchSettle.Check(601); err == nil {
		t.Error("601 s taken")
	}
}
