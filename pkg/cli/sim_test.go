package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

func TestSimCommand(t *testing.T) {
	var load struct {
		Agree, Conserve bool
		Included        int
	}
	cli(t, &load, "sim", "load", "-series", "example", "-nodes", "6", "-duration", "10000")
	if !load.Agree || !load.Conserve || load.Included == 0 {
		t.Fatalf("load %+v", load)
	}
	var parts []struct {
		Agree       bool
		Winner      int
		HeavierSide int `json:"heavier_side"`
	}
	cli(t, &parts, "sim", "partition", "-series", "example", "-nodes", "6", "-runs", "2", "-split", "10000")
	if len(parts) != 2 || !parts[0].Agree || !parts[1].Agree || parts[0].Winner != parts[0].HeavierSide || parts[1].Winner != parts[1].HeavierSide {
		t.Fatalf("partition %+v", parts)
	}
	// attack and sizing measured a payment by the pool-wide from(e),
	// which went with D603: like any other name, they are unknown
	// scenarios now (CO-10, D623, D597).
	var out bytes.Buffer
	for _, sc := range []string{"nope", "attack", "sizing"} {
		if err := run([]string{"sim", sc}, &out); err == nil || !strings.Contains(err.Error(), "unknown scenario") {
			t.Fatalf("scenario %s: %v", sc, err)
		}
	}
}

// D223: poon sim takes a series by name, the default series by default;
// other floors run on a test copy with its own id, all else the same.
func TestSimSeries(t *testing.T) {
	type rep struct {
		Series struct {
			Name             string
			ID               string
			Base             string `json:"base_id"`
			Test             bool
			MinEntryStrength uint16 `json:"min_entry_strength"`
			MinLayerStrength uint16 `json:"min_layer_strength"`
			Pools            uint64
			PoolsTotal       uint64 `json:"pools_total"`
			Tries            uint64
		}
		Agree, Conserve bool
		Included        int
		Restarts        int
	}
	var r rep
	cli(t, &r, "sim", "load", "-nodes", "6", "-duration", "8000", "-min-entry-strength", "6", "-min-layer-strength", "10")
	sr := r.Series
	if sr.Name != "default" || sr.Base != series.ReserveID || !sr.Test || sr.ID == series.ReserveID || sr.MinEntryStrength != 6 || sr.MinLayerStrength != 10 || sr.Pools != 2 || sr.PoolsTotal != 1024 || sr.Tries != 256 {
		t.Fatalf("series %+v", sr)
	}
	if !r.Agree || !r.Conserve || r.Included == 0 {
		t.Fatalf("load on the default series' copy: %+v", r)
	}
	// The copy is the default series' rules with the test mark and the
	// two floors: nothing else.
	p := series.Reserve()
	p.Test, p.MinEntryStrength, p.MinLayerStrength = true, 6, 10
	if s, _ := series.New(p); s.ID().String() != sr.ID {
		t.Fatalf("copy id %s, want %s", sr.ID, s.ID())
	}
	// Floors equal to the series' own make no copy.
	r = rep{}
	cli(t, &r, "sim", "churn", "-series", "testnet-quick", "-min-layer-strength", "16", "-min-entry-strength", "12", "-nodes", "4", "-duration", "3000", "-churn-every", "1000", "-down", "1000")
	if r.Series.ID != series.QuickTestnetID || r.Series.Base != "" || !r.Agree || !r.Conserve {
		t.Fatalf("churn on the quick testnet: %+v", r)
	}
	for _, bad := range [][]string{{"-series", "nope.json"}, {"-min-layer-strength", "300"}} {
		if _, err := runErr(append([]string{"sim", "partition"}, bad...)...); err == nil {
			t.Fatalf("sim partition %v accepted", bad)
		}
	}
}

// D223: poon sim cluster runs real nodes over real sockets with kills and
// junk, and they end on one history.
func TestSimCluster(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	var r struct {
		Agree, Conserve     bool
		Claims, Sent, Kills int
		Restarts, Layers    int
		Junk                int `json:"junk_connections"`
		// The credit path's counts: cluster builds it alone by default
		// since S9-27, so layers is 0 and leveled_layers counts the
		// layers made (D510).
		CreditEntries int  `json:"credit_entries"`
		LeveledLayers int  `json:"leveled_layers"`
		PoolWide      bool `json:"pool_wide"`
	}
	// -settle covers one regular check (a minute) and some: a node that
	// comes back far behind and catches up by asking may end up the
	// heaviest, with its own layers as well, and what it took by asking
	// is not passed on (FW 8), so its peers find it at their next check
	// (D510). Most runs agree within seconds.
	cli(t, &r, "sim", "cluster", "-nodes", "4", "-for", "6s", "-kill-every", "2s", "-down", "1s", "-series", "testnet-quick", "-min-entry-strength", "2", "-min-layer-strength", "6", "-settle", "90s")
	if !r.Agree || !r.Conserve || r.Claims != 32 || r.Sent == 0 || r.Kills == 0 || r.Restarts != r.Kills || r.PoolWide || r.Layers != 0 || r.CreditEntries == 0 || r.LeveledLayers == 0 || r.Junk == 0 {
		t.Fatalf("cluster %+v", r)
	}
}

// Black R103 D note: two tips of a pool with exactly the same weight are
// a tie each node keeps as it holds it (TE 5.1, D248), not a
// disagreement. Load reports it under "tied" with agree true (seed 1 of
// the quick test series ends on such a tie in pool 1).
func TestSimLoadCountsATieApart(t *testing.T) {
	var load struct {
		Agree, Conserve bool
		Tied            int
	}
	cli(t, &load, "sim", "load", "-series", "testnet-quick", "-seed", "1")
	if !load.Agree || !load.Conserve || load.Tied != 1 {
		t.Fatalf("load %+v, want agree, conserved and one pool tied", load)
	}
}
