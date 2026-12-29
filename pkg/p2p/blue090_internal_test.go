package p2p

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

type pickKey struct {
	series, bid hash.Hash
	k           uint64
	p           int
}

// collect runs rounds of n picks over rivals with peers until every pool
// of every version listed has been asked of every peer, and returns how
// many rounds it took (0: not within max).
func collect(t *testing.T, rc *rivalCursors, rivals []rivalVer, peers, n, max int) int {
	t.Helper()
	want := 0
	for _, r := range rivals {
		want += int(r.count) * peers
	}
	seen := map[pickKey]bool{}
	for round := 1; round <= max; round++ {
		for _, pk := range rc.picks(rivals, peers, n) {
			r := rivals[pk.v]
			if pk.k >= r.count || pk.p < 0 || pk.p >= peers {
				t.Fatalf("a pick past its version: %+v of %d pools", pk, r.count)
			}
			seen[pickKey{r.series, r.bid, pk.k, pk.p}] = true
		}
		if len(seen) == want {
			return round
		}
	}
	return 0
}

// RED-202 (C31, D345): the rival cursors reach every pool of every
// contested version, of every series, with every peer, in the number of
// rounds the asks allow: past 65,536 pools of one version, in the second
// and later versions, and across series. The versions take turns, so the
// second version's first pool is asked in the first round.
func TestBlue090RivalCursorsReachEveryPool(t *testing.T) {
	v := func(s, b byte, n uint64) rivalVer {
		return rivalVer{series: hash.Hash{s}, bid: hash.Hash{s, b}, count: n}
	}
	rivals := []rivalVer{v(1, 1, 70000), v(1, 2, 70001), v(2, 1, 3)}
	var rc rivalCursors
	first := rc.picks(rivals, 1, 3)
	if len(first) != 3 || first[0].v != 0 || first[1].v != 1 || first[2].v != 2 {
		t.Fatalf("first round %+v, want one ask of each version in turn", first)
	}
	rc = rivalCursors{}
	const n = 32
	total := 70000 + 70001 + 3
	// Interleaved, the largest version sets the pace: about
	// 3 versions × 70001 pools / n rounds, then the rest of it alone.
	limit := (3*70001+n-1)/n + 1
	if got := collect(t, &rc, rivals, 1, n, 2*total/n+10); got == 0 || got > limit {
		t.Fatalf("every pool asked after %d rounds, want within %d", got, limit)
	}
	// With two peers, each pool is asked of both.
	rc = rivalCursors{}
	small := []rivalVer{v(1, 1, 5), v(1, 2, 7), v(3, 1, 1)}
	if got := collect(t, &rc, small, 2, 4, 100); got == 0 || got > (3*7*2+3)/4+1 {
		t.Fatalf("every (pool, peer) after %d rounds", got)
	}
}

// RED-202 (C31, D345): a version that comes mid-walk, or goes, moves no
// other version's cursor, and fewer peers skip no pool: a peer pushing
// rival versions cannot starve the pools after them.
func TestBlue090ANewVersionMidWalkMovesNoOtherCursor(t *testing.T) {
	a := rivalVer{series: hash.Hash{1}, bid: hash.Hash{1, 1}, count: 100}
	b := rivalVer{series: hash.Hash{1}, bid: hash.Hash{1, 2}, count: 100}
	var rc rivalCursors
	for range 10 {
		rc.picks([]rivalVer{a, b}, 1, 4) // a and b at pool 20 each
	}
	ca, cb := *rc.at[rivalKey{a.series, a.bid}], *rc.at[rivalKey{b.series, b.bid}]
	if ca.k != 20 || cb.k != 20 {
		t.Fatalf("cursors at %d and %d, want 20 and 20", ca.k, cb.k)
	}
	// Ten new versions, put first, each round.
	var rivals []rivalVer
	for i := range 10 {
		rivals = append(rivals, rivalVer{series: hash.Hash{1}, bid: hash.Hash{1, 9, byte(i)}, count: 1000})
	}
	rivals = append(rivals, a, b)
	got := map[uint64]bool{}
	for range 30 {
		for _, pk := range rc.picks(rivals, 1, 4) {
			if rivals[pk.v].bid == a.bid {
				got[pk.k] = true
			}
		}
	}
	for k := uint64(20); k < 30; k++ {
		if !got[k] {
			t.Fatalf("a's pool %d not asked after new versions came (asked %v)", k, got)
		}
	}
	if got[0] {
		t.Fatal("a's cursor went back to its first pool")
	}
	// Fewer peers: the pool the cursor is on is still asked.
	var rc2 rivalCursors
	one := []rivalVer{a}
	rc2.picks(one, 3, 2) // pool 0 of peers 0 and 1; next pool 0, peer 2
	p := rc2.picks(one, 2, 1)
	if len(p) != 1 || p[0].k != 0 {
		t.Fatalf("with fewer peers the next ask is %+v, want pool 0", p)
	}
	// A version that goes drops its cursor.
	rc.picks([]rivalVer{b}, 1, 1)
	if _, ok := rc.at[rivalKey{a.series, a.bid}]; ok {
		t.Fatal("a version no longer listed kept its cursor")
	}
}

// RED-202 (C31, D345): with rivals, followed pools take at most half a
// round and rival pools the rest, so many followed pools cannot starve
// the rivals, nor many rival pools the followed; with none, followed
// pools take the round.
func TestBlue090FollowedAndRivalPoolsShareTheRound(t *testing.T) {
	for _, c := range []struct {
		pairs  int
		rivals bool
		f, r   int
	}{
		{1000, true, ccPerRound / 2, ccPerRound / 2},
		{3, true, 3, ccPerRound - 3},
		{1000, false, ccPerRound, 0},
		{0, true, 0, ccPerRound},
	} {
		if f, r := ccShares(c.pairs, c.rivals); f != c.f || r != c.r {
			t.Fatalf("%d followed pairs, rivals %v: %d and %d, want %d and %d", c.pairs, c.rivals, f, r, c.f, c.r)
		}
	}
}
