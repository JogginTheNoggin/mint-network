package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// deepRival has host a, running a chain of run batches, take a rival
// version of depth batches forked after batch 0, by walking it back
// (C16): a raw peer pushes items of the rival's newest batch and answers
// a's asks as a host holding the rival would (the 64 releases back from
// each batch asked for, oldest first). It returns when a held the whole
// version, when it held the items (sent again every 100 ms once the
// version is held, when repush is set; otherwise items is 0 unless a held
// them within 3 s of the version), and the asks a sent.
func deepRival(t *testing.T, run, depth int, d time.Duration, repush bool) (version, items time.Duration, asks int) {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, run, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, generous)
	id := s.ID()
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ry.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	var y []series.Release
	for i := 0; i < depth; i++ {
		pools := uint64(1)
		if i == 0 {
			pools = 2
		}
		b, err := ry.NextBatch(pools, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(ry, b, "issuer")
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	h := ry.Hash()
	idx := make(map[hash.Hash]int, depth)
	for i, r := range y {
		idx[r.Batch.ID(h)] = i
	}
	newest := y[depth-1]
	k := newest.Batch.StartPool
	pid := ry.PoolID(k)
	serial, _ := ry.PoolRange(k)
	ce, _, err := credit.Build(context.Background(), ry, serial, credit.Root(h, pid, serial), []*tx.Tx{testutil.NewKeys(ry).Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(ry, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), ry, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	ph := pe.Hash(h)
	hd, _ := a.n.Engine().Versions(id)
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, a, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	answer := func(i int) { // the releases back from y[i], oldest first
		for j := max(0, i-63); j <= i; j++ {
			push(wire.TypeRelease, y[j].Encode())
		}
	}
	held := func() bool {
		cp, ok := hd.Pools(newest.Batch.ID(h))
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	start := time.Now()
	push(wire.TypeCreditEntry, ce.Encode())
	push(wire.TypePoolEntry, pe.Encode())
	lastItems := time.Now()
	for time.Since(start) < d {
		if version == 0 && hd.Has(newest.Batch.ID(h)) {
			version = time.Since(start)
		}
		if held() {
			return version, time.Since(start), asks
		}
		if version != 0 && !repush && time.Since(start) > version+3*time.Second {
			break
		}
		if version != 0 && repush && time.Since(lastItems) > 100*time.Millisecond {
			push(wire.TypeCreditEntry, ce.Encode())
			push(wire.TypePoolEntry, pe.Encode())
			lastItems = time.Now()
		}
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil || m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		asks++
		for _, x := range q.Hashes {
			switch q.Kind {
			case wire.AskBatchOf:
				if x == pid {
					answer(depth - 1)
				}
			case wire.AskReleases:
				if i, ok := idx[x]; ok {
					answer(i)
				}
			}
		}
	}
	return version, 0, asks
}

// TestOrange074DeepRival (ORANGE074=1) times deepRival for a rival of
// O74_DEPTH batches (default 640) beside a running chain of O74_RUN
// (default depth+10); O74_ONCE=1 sends the items only once.
func TestOrange074DeepRival(t *testing.T) {
	if testing.Short() || envInt("ORANGE074", 0) == 0 {
		t.Skip("ORANGE-074 measurement: set ORANGE074=1")
	}
	depth := envInt("O74_DEPTH", 640)
	run := envInt("O74_RUN", depth+10)
	once := envInt("O74_ONCE", 0) != 0
	v, it, asks := deepRival(t, run, depth, 5*time.Minute, !once)
	t.Logf("rival of %d batches beside %d (items once: %v): whole version held after %v, items after %v (0: never), %d asks", depth, run, once, v, it, asks)
}

// Items pushed while their version is walked back are taken once it is
// held, without being sent again (ORANGE-074 P2).
func TestRivalItemsTakenAfterTheWalk(t *testing.T) {
	v, it, _ := deepRival(t, 80, 70, time.Minute, false)
	if v == 0 || it == 0 {
		t.Fatalf("version held after %v, items after %v (0: never)", v, it)
	}
}
