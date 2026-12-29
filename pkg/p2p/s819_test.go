package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-19's done test (S6-02, retire-types-11-14.md step 4, D401): nodes
// with the test-only setting that turns off types 11 to 14, 19, 20 to 28
// and 40 to 54 sync a series end to end, adopt a heavier rival from the
// pool root, and still meet C18.2. A node without it, beside them, takes
// everything as before. Nothing the credit path needs comes only by type
// 11 or 14.

// Since CO-02 (D596) the pool-wide path is gone, so every node runs the
// credit path alone, and these tests run once, at the default (CO-06
// folded the "setting on" runs into it, D605).

// S6-02 part 1 (releases, pools and layers): a holds four batches, each
// with a pool holding a chain of pool entries and layers on its tip's
// credit entry. b, empty, with the setting as a has, connects to a and
// takes every batch, chain and layer; so does c, without the setting.
// Neither a nor b writes a pool-wide type: the raw peer, at the
// credit-items floor (S9-23, D498), is sent no release as type 14; a
// type 14 pushed to b or c is taken by neither (D516), and the release
// pushed to c as 84 reaches b through c and a.
//
// Since CO-06 (D605) it runs once, at the default: a writes the raw peer,
// at the floor, nothing pool-wide (its releases go as type 84, S9-23); a
// type 14 pushed to b or c is taken by neither (D516).
func TestS819TwoNodesWithoutPoolWideSyncASeries(t *testing.T) {
	t.Parallel()
	s819Sync(t)
}

func s819Sync(t *testing.T) {
	const batchesN, chainN, layersN = 4, 3, 5
	p := testutil.OpenChainParams()
	all := testutil.ChainReleases(p, batchesN+1, func(uint64) uint64 { return 1 })
	x := all[:batchesN]
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats7) // raised to the floor; reads 84 as it is
	var wrote []wire.Type                               // pool-wide types a wrote to r
	batches84 := 0                                      // releases a wrote to r as type 84
	drain := func(d time.Duration) {
		m, _, err := r.readUntil(time.Now().Add(d))
		if err == nil && removedType(m.Type) {
			wrote = append(wrote, m.Type)
		}
		if err == nil && m.Type == wire.TypeBatch {
			batches84++
		}
	}
	eventually(t, "the raw peer to be verified", func() bool {
		drain(5 * time.Millisecond)
		for _, pr := range a.h.Peers() {
			if len(pr.Categories) > 0 {
				return true
			}
		}
		return false
	})
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	keys := testutil.NewKeys(run)
	var pools []catchupPool
	for _, rel := range x {
		k := rel.Batch.StartPool
		pid := run.PoolID(k)
		first, _ := run.PoolRange(k)
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		last := map[uint64]hash.Hash{}
		prev := poolentry.Root(h, pid)
		var ch hash.Hash
		for i := 0; i < chainN; i++ {
			serial := first + uint64(i)%run.PoolSize()
			before, ok := last[serial]
			var txs []*tx.Tx
			if !ok {
				before = credit.Root(h, pid, serial)
				txs = []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}
			}
			ce, c, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			heads.Set(serial, c)
			last[serial], prev, ch = c, ph, c
			push(wire.TypeCreditEntry, ce.Encode())
			push(wire.TypePoolEntry, pe.Encode())
		}
		pools = append(pools, catchupPool{batch: rel.Batch.ID(h), pid: pid, tip: prev, ce: ch})
	}
	for _, cp := range pools {
		cp := cp
		eventually(t, "a to hold every pool's chain", func() bool {
			drain(5 * time.Millisecond)
			return selectedTip(a, id, cp) == cp.tip
		})
	}
	min := max(run.MinLayerStrength(), 1)
	for _, cp := range pools {
		var next uint64
		for i := 0; i < layersN; i++ {
			l, ok := layer.GrindLeveled(h, layer.LevelCreditEntry, cp.ce, next, min, 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			next = l.Nonce + 1
			push(wire.TypeLeveled, wire.EncodeLeveled(cp.pid, l))
		}
	}
	for _, cp := range pools {
		cp := cp
		eventually(t, "a to count every layer", func() bool {
			drain(5 * time.Millisecond)
			return len(counted(a, id, cp.pid, layer.LevelCreditEntry, cp.ce)) == layersN
		})
	}

	b, _ := chainNode(t, "b", p, nil, nil)
	c, _ := chainNode(t, "c", p, nil, nil)
	b.connect(a)
	c.connect(a)
	for _, tn := range []*tnode{b, c} {
		tn := tn
		eventuallyFor(t, 30*time.Second, tn.name+" to take the four batches", func() bool {
			drain(time.Millisecond)
			return batches(tn, id) == batchesN
		})
		for _, cp := range pools {
			cp := cp
			eventuallyFor(t, 30*time.Second, tn.name+" to take each pool's chain", func() bool {
				drain(time.Millisecond)
				return selectedTip(tn, id, cp) == cp.tip
			})
			eventuallyFor(t, 30*time.Second, tn.name+" to count each tip's layers", func() bool {
				drain(time.Millisecond)
				return len(counted(tn, id, cp.pid, layer.LevelCreditEntry, cp.ce)) == layersN
			})
		}
		ha, _ := a.n.Engine().Versions(id)
		hv, _ := tn.n.Engine().Versions(id)
		if ha.Tip() != hv.Tip() {
			t.Fatalf("%s selects version %s, a %s", tn.name, hv.Tip(), ha.Tip())
		}
	}
	if len(wrote) > 0 {
		t.Fatalf("a wrote pool-wide types to the raw peer: %v", wrote)
	}
	if batches84 == 0 {
		t.Fatal("the raw peer at the floor was sent no release as type 84")
	}

	// The next release pushed as a raw type 14: since the retire plan's
	// step 3 (D516) neither b nor c takes it. Pushed to c as a batch (84), c takes it and passes it on
	// to a, and a to b.
	next := all[batchesN]
	var qc *rawPeer
	for _, tn := range []*tnode{b, c} {
		q := dialRawWith(t, tn, []wire.Section{sec}, feats7)
		verified(t, tn, q)
		q.writeWire(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: next.Encode()})
		qc = q
	}
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if batches(b, id) != batchesN || batches(c, id) != batchesN {
			t.Fatal("a release pushed as type 14 was taken")
		}
	}
	qc.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: next.Encode()}) // as 84
	eventuallyFor(t, 15*time.Second, "c to take the release pushed as 84", func() bool { return batches(c, id) == batchesN+1 })
	eventuallyFor(t, 15*time.Second, "b to take the release as a batch through c and a", func() bool { return batches(b, id) == batchesN+1 })
}

// S6-02 part 2 (as TestOrange083Adoption): a and b, both with the
// setting, hold a first pool history of three pool entries; a raw peer
// then pushes a heavier rival from the pool root to a, whose revert
// budget is 1, so most of the rival goes through the chase. Both select
// the rival, by the credit path only. S9-04 (D512): again with a and b
// at the default.
func TestS819TwoNodesWithoutPoolWideAdoptAHeavierRival(t *testing.T) {
	s819Adopt(t)
}

func s819Adopt(t *testing.T) {
	const light, heavyN = 3, 11
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
		must(t, err)
		c.Tracker = tr
		c.QueueLimit = 1 << 15
	})
	b, _ := chainNode(t, "b", p, x, nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verifiedN(t, a, 2, r)
	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	first, _ := run.PoolRange(k)
	keys := testutil.NewKeys(run)
	build := func(serial uint64, who string, n int) ([][2][]byte, hash.Hash) {
		t.Helper()
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		before, prev := credit.Root(h, pid, serial), poolentry.Root(h, pid)
		var out [][2][]byte
		for i := range n {
			var txs []*tx.Tx
			if i == 0 {
				txs = []*tx.Tx{keys.Claim(serial, testutil.P(who, 100))}
			}
			ce, ch, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			heads.Set(serial, ch)
			before, prev = ch, ph
			out = append(out, [2][]byte{ce.Encode(), pe.Encode()})
		}
		return out, prev
	}
	push := func(ms [][2][]byte) {
		for _, m := range ms {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: m[0]})
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: m[1]})
		}
	}
	selected := func(tn *tnode) hash.Hash {
		return selectedTip(tn, id, catchupPool{batch: x[1].Batch.ID(h), pid: pid})
	}
	lightMs, lighter := build(first, "alice", light)
	heavy, heavier := build(first+1, "carol", heavyN)
	push(lightMs)
	for _, tn := range []*tnode{a, b} {
		tn := tn
		eventuallyFor(t, 30*time.Second, tn.name+" to select the first history", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			return selected(tn) == lighter
		})
	}
	push(heavy)
	for _, tn := range []*tnode{a, b} {
		tn := tn
		eventuallyFor(t, 60*time.Second, tn.name+" to select the heavier rival from the pool root", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			return selected(tn) == heavier
		})
	}
	if a.h.ChaseItemsKept() == 0 {
		t.Fatal("a took the rival without the chase: the test no longer reaches the revert budget")
	}
}

// S6-02 part 3 (C18.2 with the setting on, as
// TestC18LongChainPastTheWaitBoundsIsTaken): a late host with 8 KiB to
// keep waiting items, too little for one chain answer, is pushed the
// newest pool entry of a chain of 300 it lacks, by a host that also has
// the setting on. It takes the whole chain by asks made again, and flags
// no one. S9-04 (D512): again with both hosts at the default.
func TestS819C18LongChainWithoutPoolWide(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain")
	}
	s819C18(t)
}

func s819C18(t *testing.T) {
	small := func(c *p2p.Config) {
		c.WaitBytes = 8 << 10
	}
	out, line := lateLineEach(t, 300, 1, 0, 60*time.Second, small, nil)
	if out[0] == 0 {
		t.Fatalf("a late host with the setting on never took a chain of 300:\n%s", line[1].log)
	}
	now := time.Now()
	for _, key := range line[1].h.Tracker().Keys() {
		if st := line[1].h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged: %.1f\n%s", key, st.FlagTotal, line[1].log)
		}
	}
	t.Logf("the late host took the chain after %v", out[0])
}

// removedType reports whether t is one of the pool-wide path's removed
// types (11 to 13, 20 to 28, 40 to 54; CO-02, D596): no node writes one.
func removedType(t wire.Type) bool {
	return (t >= 11 && t <= 13) || (t >= 20 && t <= 28) || (t >= 40 && t <= 54)
}
