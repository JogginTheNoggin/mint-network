package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-09 (G20.2, D386): poon bounty post -target -level posts an offer for
// a layer at a level on the credit path; the grinder works it (grinding at
// that level, its maximum strength stated), the payer pays it from its
// wallet with poon bounty pay, and the grinder is told the tid. Bad flag
// sets, and a target the node does not hold, are refused.
func TestS809BountyAtALevelIsPostedWorkedAndPaid(t *testing.T) {
	createIterations = 1
	defer func() { createIterations = 0 }()
	t.Setenv("POON_PASSPHRASE", "pw")
	payer, grinder := t.TempDir(), t.TempDir()
	pr, gr := []string{"-root", payer}, []string{"-root", grinder}
	gAddr := freeAddr(t)
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", freeAddr(t)}, pr...)...)
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", gAddr}, gr...)...)
	pdir, gdir := filepath.Join(payer, "policies", "default"), filepath.Join(grinder, "policies", "default")
	editPolicy(t, pdir, func(p *nodepolicy.Policy) {
		p.Bounty = &nodepolicy.Bounty{Post: true, MaxAmount: 100, Budget: 100}
		p.P2P.Peers = []string{gAddr}
		p.P2P.AllowLocalPeers = true
	})
	editPolicy(t, gdir, func(p *nodepolicy.Policy) {
		p.Bounty = &nodepolicy.Bounty{Take: true}
		p.P2P.AllowLocalPeers = true
	})
	defer startNode(t, gdir)()
	defer startNode(t, pdir)()

	// The payer's funds, worked in, and a credit entry and pool entry on
	// the credit path to offer on.
	pw := append([]string{"-wallet", filepath.Join(payer, "w.json")}, pr...)
	cli(t, nil, append([]string{"wallet", "create"}, pw...)...)
	cli(t, nil, append([]string{"wallet", "watch", "-serial", "5"}, pw...)...)
	cli(t, nil, append([]string{"wallet", "claim", "-serial", "5"}, pw...)...)
	creditWork(t, pr, "1")
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "6"}, pr...)...)
	var ce, pe rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "6"}, pr...)...)
	cli(t, &pe, append([]string{"build", "pool", "-serial", "6"}, pr...)...)

	h := strings.Repeat("ab", 32)
	for _, bad := range [][]string{
		{"bounty", "post", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-target", h, "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-level", "credit-entry", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-entry", h, "-target", h, "-level", "credit-entry", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-target", h, "-level", "credit", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-target", h, "-level", "batch", "-pool", "1", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-target", h, "-level", "credit-entry", "-strength", "8", "-amount", "10"},
		// A target the node does not hold is not offered on.
		{"bounty", "post", "-target", h, "-level", "credit-entry", "-pool", "1", "-strength", "8", "-amount", "10"},
		{"bounty", "post", "-target", h, "-level", "batch", "-strength", "8", "-amount", "10"},
	} {
		if _, err := runErr(append(bad, pr...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}

	waitBountyPeer(t, pr)
	var posted, found rpc.BountyPostReply
	cli(t, &posted, append([]string{"bounty", "post", "-pool", "1", "-target", ce.Hash.String(), "-level", "credit-entry", "-strength", "8", "-amount", "10"}, pr...)...)
	if o := posted.Offer.Offer; o.Kind != bounty.KindLeveled || o.Level != 2 || o.Entry != ce.Hash || o.PoolID != ce.PoolID || o.Pool == nil || *o.Pool != 1 {
		t.Fatalf("post %+v", posted)
	}
	// The pool named by a serial in it.
	cli(t, &found, append([]string{"bounty", "post", "-serial", "6", "-target", pe.Hash.String(), "-level", "pool-entry", "-strength", "8", "-amount", "10"}, pr...)...)
	if o := found.Offer.Offer; o.Level != 1 || o.Pool == nil || *o.Pool != 1 || o.PoolID != pe.PoolID {
		t.Fatalf("post by serial %+v", found)
	}

	BountyAskWait = 500 * time.Millisecond
	defer func() { BountyAskWait = 2 * time.Second }()
	var seen rpc.BountyReply
	for i := 0; i < 20 && len(seen.Held) < 2; i++ {
		cli(t, &seen, append([]string{"bounty", "list", "-ask"}, gr...)...)
	}
	if len(seen.Held) != 2 {
		t.Fatalf("held %+v", seen.Held)
	}
	// CU-18: each offer's level by name beside the number, in the
	// grinder's held offers and the payer's own, and never in the payer's
	// bounties.json, which keeps the offer as it was posted.
	names := map[uint8]string{1: "pool-entry", 2: "credit-entry"}
	for _, h := range seen.Held {
		if o := h.Offer; o.LevelName != names[o.Level] {
			t.Fatalf("held offer at level %d named %q", o.Level, o.LevelName)
		}
		// RED-232 (BLUE-110, D616): the grinder shows a peer's offer's
		// pool from its pool id, by its own series; no pool number
		// travels in the offer.
		if o := h.Offer; o.Pool == nil || *o.Pool != 1 {
			t.Fatalf("held offer's pool, from its pool id: %+v", o)
		}
	}
	var own rpc.BountyReply
	cli(t, &own, append([]string{"bounty", "list"}, pr...)...)
	if len(own.Mine) != 2 || own.Mine[0].Offer.LevelName != "credit-entry" || own.Mine[1].Offer.LevelName != "pool-entry" {
		t.Fatalf("own offers' level names: %+v", own.Mine)
	}
	if b, err := os.ReadFile(filepath.Join(pdir, bounty.FileName)); err != nil || !strings.Contains(string(b), posted.Offer.ID.String()) || strings.Contains(string(b), "level_name") || strings.Contains(string(b), `"pool":`) {
		t.Fatalf("%s: %v\n%s", bounty.FileName, err, b)
	}
	gw := append([]string{"-wallet", filepath.Join(grinder, "w.json")}, gr...)
	cli(t, nil, append([]string{"wallet", "create"}, gw...)...)
	var addr struct{ Address string }
	cli(t, &addr, append([]string{"wallet", "address"}, gw...)...)

	// A grinder whose maximum strength is under the offer's gets no lease.
	if out, err := runErr(append([]string{"bounty", "work", posted.Offer.ID.String(), "-to", addr.Address, "-max-strength", "7"}, gr...)...); err == nil && !strings.Contains(out, `"seconds": 0`) {
		t.Fatalf("worked above the grinder's maximum strength:\n%s", out)
	}
	var worked rpc.BountyWorkReply
	cli(t, &worked, append([]string{"bounty", "work", posted.Offer.ID.String(), "-to", addr.Address, "-max-strength", "12"}, gr...)...)
	if worked.Grant.Seconds == 0 || !worked.Found || worked.Outcome != "accepted" || worked.Strength < 8 {
		t.Fatalf("work %+v", worked)
	}

	var paid BountyPayReply
	cli(t, &paid, append([]string{"bounty", "pay", posted.Offer.ID.String()}, pw...)...)
	if !paid.Told || paid.Amount != 10 || paid.Nonce != worked.Nonce || paid.Sent == nil || len(paid.Sent.Legs) == 0 {
		t.Fatalf("pay %+v", paid)
	}
	var acked rpc.BountyReply
	var acks []bounty.Ack
	for i := 0; i < 50; i++ {
		cli(t, &acked, append([]string{"bounty", "list"}, gr...)...)
		for _, hd := range acked.Held {
			if hd.ID == posted.Offer.ID {
				acks = hd.Acks
			}
		}
		if n := len(acks); n > 0 && acks[n-1].Outcome == bounty.Paid {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if n := len(acks); n != 2 || acks[1].Outcome != bounty.Paid || acks[1].TIDs[0] != paid.Sent.Legs[0].TID {
		t.Fatalf("grinder's acks %+v", acks)
	}
}

// waitBountyPeer waits until the node at r is connected to a peer that
// lists the bounty feature.
func waitBountyPeer(t *testing.T, r []string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var ps struct {
			Peers []struct {
				ClaimedFeatures []struct{ Name string } `json:"claimed_features"`
			}
		}
		cli(t, &ps, append([]string{"peers"}, r...)...)
		for _, p := range ps.Peers {
			for _, f := range p.ClaimedFeatures {
				if f.Name == "bounty" {
					return
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the nodes did not connect with the bounty feature: %+v", ps)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
