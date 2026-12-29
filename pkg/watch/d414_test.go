package watch_test

import (
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

// S8-11's last item (D414): a node running batches 0 and 1 of an open
// explicit chain switches to a rival chain that shares batch 0 and has
// another batch 1, on layers on the rival's batch 1. The pending
// transaction of a credit in the batch moved out is let go of and told
// once as void (its transaction, no credit entry displaced), filtered as
// a transaction; the one of a credit in the shared batch stays pending,
// across the reload too, and the one let go of does not come back.
func TestD414BatchSwitchToldAsVoid(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 2, func(k uint64) uint64 { return 1 + k })
	s, err := series.New(p)
	must(t, err)
	id, h := s.ID(), s.Hash()
	if x[0].Batch.ID(h) != y[0].Batch.ID(h) || x[1].Batch.ID(h) == y[1].Batch.ID(h) {
		t.Fatal("the rival chain does not fork at batch 1")
	}
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen = "off"
	dir := t.TempDir()
	must(t, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol))
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	defer func() { n.Close() }()
	hub := watch.NewHub(n)
	defer hub.Close()
	all := hub.Subscribe(filter.Filter{}, 0)
	voids := hub.Subscribe(filter.Filter{Kinds: []filter.Kind{filter.KindVoid}}, 0)

	run, _ := n.Engine().Series(id)
	keys := testutil.NewKeys(run)
	serial0, _ := run.PoolRange(x[0].Batch.StartPool)
	serial1, _ := run.PoolRange(x[1].Batch.StartPool)
	stay := keys.Claim(serial0, testutil.P("alice", 100))
	gone := keys.Claim(serial1, testutil.P("bob", 100))
	for _, c := range []struct {
		t      string
		serial uint64
	}{{"stay", serial0}, {"gone", serial1}} {
		tt := stay
		if c.t == "gone" {
			tt = gone
		}
		if _, err := n.SubmitTx(tt); err != nil {
			t.Fatalf("%s: %v", c.t, err)
		}
		if got := n.Engine().CreditPending(id, run.Credit(c.serial)); len(got) != 1 {
			t.Fatalf("%s: %d pending per credit, want 1", c.t, len(got))
		}
	}
	m0, m1 := run.Credit(serial0), run.Credit(serial1)
	byAddr := hub.Subscribe(filter.Filter{Addresses: []hash.Hash{keys.Addr("bob")}}, 0)
	other := hub.Subscribe(filter.Filter{Addresses: []hash.Hash{keys.Addr("alice")}, Kinds: []filter.Kind{filter.KindVoid}}, 0)

	if _, err := n.AddRelease(y[1]); err != nil {
		t.Fatal(err)
	}
	var res node.BatchLayerAdded
	start := uint64(0)
	for i := 0; !res.Switched; i++ {
		if i == 50 {
			t.Fatal("fifty layers on the rival did not switch the node")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, y[1].Batch.ID(h), start, run.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if res, err = n.AddBatchLayer(id, l); err != nil || !res.Counted {
			t.Fatalf("layer %d: %+v %v", i, res, err)
		}
	}

	gtid := gone.TID(h)
	pid1 := run.PoolID(x[1].Batch.StartPool)
	check := func(name string, evs []watch.Event, want int) {
		t.Helper()
		got := 0
		for _, e := range evs {
			if e.Kind != filter.KindVoid {
				continue
			}
			got++
			if e.TID == nil || *e.TID != gtid || e.Tx == nil || e.Tx.TID != gtid || e.DisplacedFrom != nil ||
				e.PoolID == nil || *e.PoolID != pid1 || e.Pool != x[1].Batch.StartPool {
				t.Fatalf("%s: void event %+v", name, e)
			}
		}
		if got != want {
			t.Fatalf("%s: %d void events, want %d (%v)", name, got, want, kinds(evs))
		}
	}
	check("all", drain(all), 1)
	check("-kind void", drain(voids), 1)
	check("-address bob", drain(byAddr), 1)
	check("-address alice -kind void", drain(other), 0)
	if got := n.Engine().CreditPending(id, m1); len(got) != 0 {
		t.Fatalf("the moved-out batch's credit still holds %d pending", len(got))
	}
	if got := n.Engine().CreditPending(id, m0); len(got) != 1 || got[0].TID != stay.TID(h) {
		t.Fatalf("the shared batch's credit holds %v, want its claim", got)
	}

	// The reload runs the rival chain: the shared batch's claim is still
	// pending, the one let go of is pending nowhere.
	hub.Close()
	must(t, n.Close())
	n, err = node.Open(dir, node.Options{})
	must(t, err)
	if now, _ := n.Engine().Series(id); now == nil {
		t.Fatal("the series is not run after the reload")
	} else if tip, _ := now.NewestID(); tip != y[1].Batch.ID(h) {
		t.Fatal("the reload does not run the rival chain")
	}
	if got := n.Engine().CreditPending(id, m0); len(got) != 1 || got[0].TID != stay.TID(h) {
		t.Fatalf("after the reload the shared batch's credit holds %v", got)
	}
	if got := n.Engine().CreditPending(id, m1); len(got) != 0 {
		t.Fatalf("after the reload the moved-out credit holds %d pending", len(got))
	}
}
