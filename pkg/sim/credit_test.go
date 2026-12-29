package sim_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-05 (G24.1, D429): a busy network on the credit path. Payments are
// held per credit, built into credit entries and pool entries, and
// weighed by layers at the pool entry, credit entry and transaction
// levels; every node ends on the same tip and weight of every pool,
// supply is conserved on every credit chain, payments were included, and
// a run is repeatable.
func TestCreditLoadScenario(t *testing.T) {
	run := func() sim.LoadReport {
		r, err := sim.Load(3, sim.DefaultNet(), testutil.ExampleSeries(), 300, 60*sim.Second)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := run()
	t.Logf("%+v", r)
	if !r.Agree || !r.Conserve || r.Vacuous {
		t.Fatalf("credit load: %+v", r)
	}
	if r.Credit.CreditEntries == 0 || r.Credit.PoolEntries == 0 {
		t.Fatalf("no credit or pool entries taken: %+v", r.Credit)
	}
	for _, lv := range sim.AllLevels {
		if r.Credit.Layers[lv] == 0 {
			t.Fatalf("no layer counted at level %v: %+v", lv, r.Credit.Layers)
		}
	}
	if again := run(); again != r {
		t.Fatalf("not repeatable:\n%+v\n%+v", r, again)
	}
}

// S9-05: a switch with carried transactions. The two sides of a split
// build rival histories of one pool, each paying in its own credits; after
// the heal every node selects one history of each pool, the losing side's
// credit entries are displaced and their transactions carried back to
// pending, and every payment ends included.
func TestCreditSwitchScenario(t *testing.T) {
	carried := 0
	for seed := int64(0); seed < 3; seed++ {
		r, err := sim.Partition(seed, sim.DefaultNet(), testutil.ExampleSeries(), 30*sim.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%+v", r)
		if r.Vacuous || !r.Agree || !r.Conserve || r.Lost != 0 || r.Switches == 0 || r.Winner < 0 || r.Winner != r.HeavierSide {
			t.Fatalf("seed %d: %+v", seed, r)
		}
		carried += r.Carried
	}
	if carried == 0 {
		t.Fatal("no switch carried a transaction back to pending")
	}
}

// S9-05: a rival batch. The issuer releases a rival version of batch 1
// with two pools; once the held batch's builders move to it, the rival is
// the heavier version and every node selects it. With both versions built
// at once, every node still ends on whichever is heavier.
func TestRivalBatchScenario(t *testing.T) {
	_, rel, err := sim.RivalSeries()
	if err != nil {
		t.Fatal(err)
	}
	if rel.Batch.EndPool-rel.Batch.StartPool+1 != 2 {
		t.Fatal("the rival release is not of two pools")
	}
	n := sim.DefaultNet()
	for _, c := range []struct {
		name      string
		abandon   bool
		wantRival bool
	}{
		{"abandoned", true, true},
		{"both built", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := sim.RivalBatch(5, sim.RivalConfig{Net: n, Before: 15 * sim.Second, After: 30 * sim.Second, Abandon: c.abandon})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%+v", r)
			if r.Credit.Releases == 0 {
				t.Fatal("no node took the rival release")
			}
			if !r.Agree || r.OnHeavier != n.Nodes || !r.Conserve {
				t.Fatalf("not every node on the heavier version: %+v", r)
			}
			if c.wantRival && r.Heavier != r.Rival {
				t.Fatalf("the rival is not heavier after the builders moved: %+v", r)
			}
		})
	}
}
