package p2p_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-078 P1: a late host 300 pool entries behind catches up on one
// push. Each entry of a chain answer that waits notes an ask and is kept
// (D288), so with asks and kept items capped at 256 a peer the deepest
// were dropped, nothing above them could be taken, and the host never
// held the new entry.
func TestALateHostCatchesUpALongChain(t *testing.T) {
	if got := lateLine(t, 300, 1, 0, 20*time.Second); got[0] == 0 {
		t.Fatal("a host 300 pool entries behind did not take the new pool entry in 20 s")
	}
}

// TestOrange078LongLine (ORANGE078=1) times lateLine for O78_CHAIN pool
// entries (default 300), O78_HOPS late hosts (default 2) and
// O78_DELAY_MS each way (default 25).
func TestOrange078LongLine(t *testing.T) {
	if os.Getenv("ORANGE078") == "" {
		t.Skip("set ORANGE078=1")
	}
	env := func(k string, d int) int {
		if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
			return v
		}
		return d
	}
	n, hops, ms := env("O78_CHAIN", 300), env("O78_HOPS", 2), env("O78_DELAY_MS", 25)
	got := lateLine(t, n, hops, time.Duration(ms)*time.Millisecond, 60*time.Second)
	t.Logf("chain of %d behind, %d late hosts, %d ms each way: %v (0: not in 60 s)", n, hops, ms, got)
}

// pushChain has a raw peer push a chain of n pool entries, each with one
// credit entry, into in's first host, as lateLine does, and returns the
// pool entries' hashes, oldest first, once the host holds them all.
func pushChain(t *testing.T, in *itemNet, n int) []hash.Hash {
	t.Helper()
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	k := in.x[1].Batch.StartPool
	first, _ := run.PoolRange(k)
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	heads.Set(first, in.ce)
	last := map[uint64]hash.Hash{first: in.ce}
	prev := in.pe
	keys := testutil.NewKeys(run)
	r := in.raw(t, 0)
	var out []hash.Hash
	for i := 0; i < n; i++ {
		serial := first + uint64(i)%run.PoolSize()
		before, ok := last[serial]
		var txs []*tx.Tx
		if !ok {
			before = credit.Root(in.h, in.pid, serial)
			txs = []*tx.Tx{keys.Claim(serial, testutil.P("bob", 100))}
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
		last[serial], prev = ch, ph
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce.Encode()})
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: pe.Encode()})
		out = append(out, ph)
	}
	eventually(t, "a to take the chain", func() bool {
		hd, _ := a.n.Engine().Versions(in.id)
		_, ok := hd.PoolEntry(prev)
		return ok
	})
	return out
}

// TestOrange078AnswerSize (ORANGE078=1) measures what one ask for the
// newest pool entry of a chain of O78_CHAIN (default 120) brings back,
// from a host that holds it, to a peer listing credit-items v4: the
// entries, their bytes, and the time from the ask to the last of them.
func TestOrange078AnswerSize(t *testing.T) {
	if os.Getenv("ORANGE078") == "" {
		t.Skip("set ORANGE078=1")
	}
	n := 120
	if v, err := strconv.Atoi(os.Getenv("O78_CHAIN")); err == nil {
		n = v
	}
	in := newItemNet(t, 1, nil)
	pes := pushChain(t, in, n)
	a := in.nodes[0]
	r := dialRawWith(t, a, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verified(t, a, r)
	for _, depth := range []int{0, n / 2} {
		x := pes[len(pes)-1-depth]
		q := wire.CreditAsk{Kind: wire.AskPoolEntries, Hashes: []hash.Hash{x}}
		start := time.Now()
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: in.sec}, Body: q.Encode()})
		msgs, bytes := 0, 0
		var lastAt time.Duration
		deadline := time.Now().Add(time.Second)
		for {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				break
			}
			if m.Type == wire.TypeCreditEntry || m.Type == wire.TypePoolEntry {
				msgs++
				bytes += len(m.Body)
				lastAt = time.Since(start)
			}
		}
		t.Logf("chain of %d, ask %d from the newest: %d entries, %d bytes, last after %v", n, depth, msgs, bytes, lastAt)
	}
}
