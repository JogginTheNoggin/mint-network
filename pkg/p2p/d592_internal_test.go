package p2p

import (
	"testing"
	"time"
)

// D592 (CU-13): maxTips and maxUnplaced became host settings that only a
// test lowers (Config.tipsMax, Config.unplacedMax), so the tests that
// lower them run in parallel, and a test can shorten a layers ask's wait
// (Config.layersAskTTL) or raise its release pace (Config.releasesPace).
// A real node's values are unchanged: 4,096 tips on connect, 65,536
// unplaced pools, askTTL's 30 s for a layers ask and 10 releases a
// second, with no Config field a user can set.
func TestD592HostBoundsKeepTheDefaults(t *testing.T) {
	if maxTips != 4096 || maxUnplaced != 1<<16 {
		t.Fatalf("defaults changed: maxTips %d, maxUnplaced %d", maxTips, maxUnplaced)
	}
	if releasePace != 10 {
		t.Fatalf("releasePace changed: %d", releasePace)
	}
	if askTTL != 30*time.Second {
		t.Fatalf("askTTL changed: %v", askTTL)
	}
	h := &Host{}
	if h.layersTTL() != askTTL || h.releasesPace() != 10 {
		t.Fatalf("a host with no test setting waits %v for a layers answer", h.layersTTL())
	}
	if h.tipsBound() != 4096 || h.unplacedBound() != 1<<16 {
		t.Fatalf("a host with no test setting uses %d tips and %d unplaced pools", h.tipsBound(), h.unplacedBound())
	}
	h.cfg.tipsMax, h.cfg.unplacedMax, h.cfg.layersAskTTL, h.cfg.releasesPace = 2, 1, time.Second, 300
	if h.tipsBound() != 2 || h.unplacedBound() != 1 || h.layersTTL() != time.Second || h.releasesPace() != 300 {
		t.Fatalf("the test setting is not used: %d, %d", h.tipsBound(), h.unplacedBound())
	}
	if (&Host{}).tipsBound() != 4096 {
		t.Fatal("one host's test setting reached another host")
	}
}
