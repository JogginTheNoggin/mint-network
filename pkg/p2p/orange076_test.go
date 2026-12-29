package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// rivalChain returns depth releases of a rival of p forked after the
// releases base, the first with pools pools.
func rivalChain(t *testing.T, p series.Params, base []series.Release, depth int, pools uint64) (*series.Series, []series.Release) {
	t.Helper()
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range base {
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	var y []series.Release
	for i := 0; i < depth; i++ {
		n := uint64(1)
		if i == 0 {
			n = pools
		}
		b, err := ry.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(ry, b, "issuer")
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	return ry, y
}

// walkThenAnswer has host a walk back a rival of depth batches from a raw
// peer listing credit-items v3, which marks its answers (type 19). Then
// the peer pushes an item of the second batch of another rival, z, and
// answers a's batch-of ask with z's two releases, marked. A second raw
// peer watches what a announces. It reports whether a announced z's first
// release, an answer it was marked as (C17, D284).
func walkThenAnswer(t *testing.T, depth int) bool {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, depth+10, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, generous)
	id := s.ID()
	ry, y := rivalChain(t, p, x[:1], depth, 2)
	rz, z := rivalChain(t, p, x[:2], 2, 2)
	h := ry.Hash()
	idx := make(map[hash.Hash]int, depth)
	for i, r := range y {
		idx[r.Batch.ID(h)] = i
	}
	hd, _ := a.n.Engine().Versions(id)
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	fs := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 3}}
	r := dialRawWith(t, a, []wire.Section{sec}, fs)
	verified(t, a, r)
	w := dialRawWith(t, a, []wire.Section{sec}, fs)
	verified(t, a, w)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	answer := func(rs []series.Release) {
		for _, x := range rs {
			push(wire.TypeAnswerRelease, x.Encode())
		}
	}
	claim := func(rs *series.Series, k uint64) []byte {
		pid := rs.PoolID(k)
		serial, _ := rs.PoolRange(k)
		ce, _, err := credit.Build(context.Background(), rs, serial, credit.Root(rs.Hash(), pid, serial), []*tx.Tx{testutil.NewKeys(rs).Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return ce.Encode()
	}
	// The walk: answered as a host holding y would, 64 back from each batch.
	ypid := ry.PoolID(y[depth-1].Batch.StartPool)
	push(wire.TypeCreditEntry, claim(ry, y[depth-1].Batch.StartPool))
	newest := y[depth-1].Batch.ID(h)
	for end := time.Now().Add(time.Minute); !hd.Has(newest); {
		if time.Now().After(end) {
			t.Fatal("the walk did not finish")
		}
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil || m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range q.Hashes {
			i, ok := -1, false
			switch q.Kind {
			case wire.AskBatchOf:
				i, ok = depth-1, x == ypid
			case wire.AskReleases:
				i, ok = idx[x]
			}
			if ok {
				answer(y[max(0, i-63) : i+1])
			}
		}
	}
	// z: an item of its second batch, then the batch-of answer, marked.
	zpid := rz.PoolID(z[1].Batch.StartPool)
	push(wire.TypeCreditEntry, claim(rz, z[1].Batch.StartPool))
	for end := time.Now().Add(10 * time.Second); ; {
		if time.Now().After(end) {
			t.Fatal("no batch-of ask for z")
		}
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil || m.Type != wire.TypeCreditAsk {
			continue
		}
		if q, err := wire.DecodeCreditAsk(m.Body); err == nil && q.Kind == wire.AskBatchOf && len(q.Hashes) > 0 && q.Hashes[0] == zpid {
			break
		}
	}
	answer(z)
	zb := z[0].Batch.ID(h)
	eventually(t, "a to hold z", func() bool { return hd.Has(z[1].Batch.ID(h)) })
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		m, _, err := w.readUntil(time.Now().Add(50 * time.Millisecond))
		if err != nil || !m.Type.IsRelease() {
			continue
		}
		if rr, err := series.DecodeRelease(m.Body); err == nil && rr.Batch.ID(h) == zb {
			return true
		}
	}
	return false
}

// A marked answer is taken as asked for, after a walk longer than the
// answers a peer may have noted (answerCap, 256): the marks of releases
// a walk kept, or this node held, are not left noted (ORANGE-076 P1).
func TestMarkedAnswersAfterADeepWalk(t *testing.T) {
	t.Parallel()
	if walkThenAnswer(t, 300) {
		t.Fatal("a marked answer was announced as a push after a walk of 300")
	}
}

// The same with a walk shorter than answerCap passes on main too.
func TestMarkedAnswersAfterAShortWalk(t *testing.T) {
	t.Parallel()
	if walkThenAnswer(t, 100) {
		t.Fatal("a marked answer was announced as a push after a walk of 100")
	}
}
