package vectors

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Entries are the vectors of credit entries, pool entries, the head root
// and leveled layers (TE 2.6 to 2.8, the head root addendum; step 3,
// D238), in testdata/entries.json, over pool 0 of the example series (4
// credits of 100): Alice claims credit 1 (C1), then pays Bob 30 and keeps
// 70 (C2), and Carol claims credit 2 (D1). Pool entry P1 includes C1, P2
// includes C2 and D1, and P3 is empty.
type Entries struct {
	PoolID          string            `json:"pool_id"`
	PoolRoot        string            `json:"pool_root"`
	Credit1Root     string            `json:"credit_1_root"`
	InitialHeadRoot string            `json:"initial_head_root"`
	CreditEntries   []EntryVector     `json:"credit_entries"`
	PoolEntries     []EntryVector     `json:"pool_entries"`
	HeadRoots       []string          `json:"head_roots"`
	Proof           poolentry.Proof   `json:"head_proof_credit_1_after_p2"`
	Layers          []LeveledVector   `json:"layers"`
	Weights         map[string]string `json:"weights"`
	ClosedClaim     map[string]string `json:"closed_claim"`
	// HeadTree is the head tree's three hashes (G26.1, D434): leaves and
	// nodes of pool 0 after P2, rebuilt by hand to its head root, and the
	// empty value, padding pool 4 of the multi-batch example (100 credits
	// in a tree of 128 leaves) to its initial head root.
	HeadTree map[string]string `json:"head_tree"`
	// WitnessMessage is the bytes every signature in C1's claim covers,
	// "PO-witness-v1" ∥ tid (G26.1, D434).
	WitnessMessage map[string]string `json:"witness_message"`
}

// EntryVector is one entry: its byte form and its hash.
type EntryVector struct {
	Name     string `json:"name"`
	Encoding string `json:"encoding"`
	Hash     string `json:"hash"`
}

// LeveledVector is one leveled layer: its byte form and its hash.
type LeveledVector struct {
	Level    string `json:"level"`
	Encoding string `json:"encoding"`
	Hash     string `json:"hash"`
}

// ComputeEntries builds the entry vectors.
func ComputeEntries() Entries {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	ctx := context.Background()
	pool := s.PoolID(0)
	mk := func(serial uint64, prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(ctx, s, serial, prev, txs, 0, 1)
		if err != nil {
			panic(err)
		}
		return e
	}
	claim := k.Claim(1, testutil.P("alice", 100))
	c1 := mk(1, credit.Root(h, pool, 1), claim)
	c2 := mk(1, c1.Hash(s), k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice2", 70)))
	d1 := mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("carol", 100)))
	heads, err := poolentry.HeadsOf(s, 0)
	if err != nil {
		panic(err)
	}
	out := Entries{
		PoolID: pool.String(), PoolRoot: poolentry.Root(h, pool).String(),
		Credit1Root: credit.Root(h, pool, 1).String(), InitialHeadRoot: heads.Root().String(),
	}
	for _, c := range []struct {
		name string
		e    *credit.Entry
	}{{"C1", c1}, {"C2", c2}, {"D1", d1}} {
		out.CreditEntries = append(out.CreditEntries, EntryVector{Name: c.name, Encoding: hex.EncodeToString(c.e.Encode()), Hash: c.e.Hash(s).String()})
	}
	prev := poolentry.Root(h, pool)
	for i, ces := range [][]*credit.Entry{{c1}, {c2, d1}, nil} {
		p, ph, err := poolentry.Build(ctx, s, heads, prev, ces, 0, 1)
		if err != nil {
			panic(err)
		}
		if _, _, err := poolentry.Check(s, heads, prev, p, ces); err != nil {
			panic(err)
		}
		out.PoolEntries = append(out.PoolEntries, EntryVector{Name: []string{"P1", "P2", "P3"}[i], Encoding: hex.EncodeToString(p.Encode()), Hash: ph.String()})
		out.HeadRoots = append(out.HeadRoots, heads.Root().String())
		if i == 1 {
			sib, _ := heads.Proof(1)
			out.Proof = poolentry.Proof{Pool: pool, Serial: 1, PoolEntry: ph, Head: c2.Hash(s), Siblings: sib}
		}
		prev = ph
	}
	b0, _ := s.BatchID(0)
	targets := []hash.Hash{b0, prev, c2.Hash(s), claim.TID(h)}
	tl := tally.New(h, 0) // every layer counts here, whatever its strength
	for v := layer.LevelBatch; v <= layer.LevelTx; v++ {
		l := layer.Leveled{Level: v, Target: targets[v], Nonce: 1}
		out.Layers = append(out.Layers, LeveledVector{Level: v.String(), Encoding: hex.EncodeToString(l.Encode()), Hash: l.Hash(h).String()})
		if _, err := tl.Add(l); err != nil {
			panic(err)
		}
	}
	// own(m), own(p) and the pool history's weight (TE 5, step 4b), with
	// the four layers above counted at a floor of 0.
	credits := map[string]tally.Credit{}
	out.Weights = map[string]string{}
	for _, c := range []struct {
		name string
		e    *credit.Entry
	}{{"C1", c1}, {"C2", c2}, {"D1", d1}} {
		m := tally.Credit{Hash: c.e.Hash(s), TIDs: c.e.TIDs(h)}
		credits[c.name] = m
		out.Weights["own("+c.name+")"] = tl.OwnCredit(m).String()
	}
	var pools []tally.Pool
	for i, names := range [][]string{{"C1"}, {"C2", "D1"}, nil} {
		ph, err := hash.Parse(out.PoolEntries[i].Hash)
		if err != nil {
			panic(err)
		}
		p := tally.Pool{Hash: ph}
		for _, n := range names {
			p.Credits = append(p.Credits, credits[n])
		}
		pools = append(pools, p)
		out.Weights["own("+out.PoolEntries[i].Name+")"] = tl.OwnPool(p.Hash, p.Credits).String()
	}
	out.Weights["pool history P1 to P3"] = tl.History(pools).String()
	// A claim on closed batch 0 of the SB 9.1 series, which pays the whole
	// supply to the claim address X.
	bs := testutil.MustSeries(testutil.MultiBatchParams())
	bt, err := bs.NextBatch(4, testutil.NewKey(bs, "A").Address, testutil.NewKey(bs, "X").Address)
	if err != nil {
		panic(err)
	}
	if _, err := bs.AddRelease(testutil.SignBatch(bs, bt, "A")); err != nil {
		panic(err)
	}
	ct := testutil.NewKeys(bs).Claim(0, testutil.P("X", 1_000))
	if err := tx.CheckStateless(bs, ct, ct.TID(bs.Hash())); err != nil {
		panic(err)
	}
	out.ClosedClaim = map[string]string{"encoding": hex.EncodeToString(ct.Encode()), "tid": ct.TID(bs.Hash()).String()}
	out.HeadTree = headTree(h, pool, []hash.Hash{credit.Root(h, pool, 0), c2.Hash(s), d1.Hash(s), credit.Root(h, pool, 3)}, out.HeadRoots[1])
	tid := claim.TID(h)
	out.WitnessMessage = map[string]string{"tid C1 claim": tid.String(), "message": hex.EncodeToString(policy.Message(tid))}
	if err := s.Registry().CheckMessage(h, s, claim.Witnesses[0], k.Get("alice").Address, policy.Message(tid)); err != nil {
		panic(err)
	}
	return out
}

// headTree builds the head tree vectors: the leaves and nodes of pool 0
// (4 credits, heads after P2) rebuilt by hand, which must give the head
// root after P2, and the empty value padding pool 4 of the multi-batch
// example, whose initial head root is rebuilt by hand the same way.
func headTree(h hash.Func, pool hash.Hash, heads []hash.Hash, root string) map[string]string {
	out := map[string]string{}
	var leaves []hash.Hash
	for i, head := range heads {
		l := poolentry.Leaf(h, pool, uint64(i), head)
		leaves = append(leaves, l)
		out[fmt.Sprintf("pool 0 leaf %d after P2", i)] = l.String()
	}
	n01, n23 := poolentry.Node(h, leaves[0], leaves[1]), poolentry.Node(h, leaves[2], leaves[3])
	out["pool 0 node 0-1 after P2"], out["pool 0 node 2-3 after P2"] = n01.String(), n23.String()
	if r := poolentry.Node(h, n01, n23); r.String() != root {
		panic("head tree: the nodes do not give the head root after P2")
	}
	out["pool 0 empty"] = poolentry.Empty(h, pool).String()
	// Pool 4, the first pool of batch 1: 100 credits, depth 7, so 28
	// empty leaves pad it to 128.
	ms := testutil.MultiBatchSeries()
	mh, mp := ms.Hash(), ms.PoolID(4)
	first, _ := ms.PoolRange(4)
	level := make([]hash.Hash, 1<<poolentry.Depth(ms.PoolSize()))
	for i := range level {
		if uint64(i) < ms.PoolSize() {
			level[i] = poolentry.Leaf(mh, mp, first+uint64(i), credit.Root(mh, mp, first+uint64(i)))
		} else {
			level[i] = poolentry.Empty(mh, mp)
		}
	}
	for len(level) > 1 {
		next := make([]hash.Hash, len(level)/2)
		for j := range next {
			next[j] = poolentry.Node(mh, level[2*j], level[2*j+1])
		}
		level = next
	}
	t, err := poolentry.HeadsOf(ms, 4)
	if err != nil || t.Root() != level[0] {
		panic(fmt.Sprintf("head tree: pool 4's head root rebuilt by hand differs: %v", err))
	}
	out["multi-batch pool 4 id"] = mp.String()
	out["multi-batch pool 4 empty"] = poolentry.Empty(mh, mp).String()
	out["multi-batch pool 4 initial head root"] = t.Root().String()
	return out
}
