package cli

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// editPolicy changes the node policy in dir.
func editPolicy(t *testing.T, dir string, f func(*nodepolicy.Policy)) {
	t.Helper()
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	f(&p)
	if err := nodepolicy.Save(path, p); err != nil {
		t.Fatal(err)
	}
}

// D196: the bounty market between two nodes. The payer posts an offer for
// a layer on its tip; the grinder asks for offers, leases the offer,
// grinds the layer and claims it; the payer keeps the layer, pays from its
// wallet, and the grinder is told the payment's tid. Nothing about the
// history changes: the layer and the payment are ordinary ones.
func TestBountyMarket(t *testing.T) {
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

	// The payer's funds: credit 5, claimed and worked in.
	pw := append([]string{"-wallet", filepath.Join(payer, "w.json")}, pr...)
	cli(t, nil, append([]string{"wallet", "create"}, pw...)...)
	cli(t, nil, append([]string{"wallet", "watch", "-serial", "5"}, pw...)...)
	cli(t, nil, append([]string{"wallet", "claim", "-serial", "5"}, pw...)...)
	creditWork(t, pr, "1")
	// The offer is on a pool entry on the credit path: a pool-wide offer
	// does not travel (RED-228, D608).
	built := creditPoolEntry(t, pr, "6")

	// Wait until the two are connected and both list the feature.
	deadline := time.Now().Add(20 * time.Second)
	for {
		var ps struct {
			Peers []struct {
				ClaimedFeatures []struct{ Name string } `json:"claimed_features"`
			}
		}
		cli(t, &ps, append([]string{"peers"}, pr...)...)
		ok := false
		for _, p := range ps.Peers {
			for _, f := range p.ClaimedFeatures {
				ok = ok || f.Name == "bounty"
			}
		}
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the nodes did not connect with the bounty feature: %+v", ps)
		}
		time.Sleep(200 * time.Millisecond)
	}

	posted, err := levelOffer(t, payer, built, 8, 10, 1)
	must(t, err)
	if posted.Offer.Offer.Amount != 10 {
		t.Fatalf("post %+v", posted)
	}
	// Over the budget: refused.
	if _, err := levelOffer(t, payer, built, 8, 10, 10); err == nil {
		t.Fatal("an offer over the budget was posted")
	}

	// The grinder asks, and holds the offer.
	BountyAskWait = 500 * time.Millisecond
	defer func() { BountyAskWait = 2 * time.Second }()
	var seen rpc.BountyReply
	for i := 0; i < 20; i++ {
		cli(t, &seen, append([]string{"bounty", "list", "-ask"}, gr...)...)
		if len(seen.Held) > 0 {
			break
		}
	}
	if len(seen.Held) != 1 || seen.Held[0].ID != posted.Offer.ID {
		t.Fatalf("held %+v", seen.Held)
	}
	if seen.Asked == nil || *seen.Asked != 1 { // GUI-GREEN-065
		t.Fatalf("asked %v, want 1 peer", seen.Asked)
	}
	gw := append([]string{"-wallet", filepath.Join(grinder, "w.json")}, gr...)
	cli(t, nil, append([]string{"wallet", "create"}, gw...)...)
	var addr struct{ Address string }
	cli(t, &addr, append([]string{"wallet", "address"}, gw...)...)

	var worked rpc.BountyWorkReply
	cli(t, &worked, append([]string{"bounty", "work", posted.Offer.ID.String(), "-to", addr.Address}, gr...)...)
	if worked.Grant.Seconds == 0 || !worked.Found || worked.Outcome != "accepted" || worked.Strength < 8 {
		t.Fatalf("work %+v", worked)
	}

	// The payer holds the claim, and pays it.
	var mine rpc.BountyReply
	cli(t, &mine, append([]string{"bounty", "list"}, pr...)...)
	if len(mine.Mine) != 1 || len(mine.Mine[0].Claims) != 1 || mine.Mine[0].Claims[0].PayTo.String() != addr.Address {
		t.Fatalf("payer's offers %+v", mine.Mine)
	}
	// The node fails to record the payment (its done file cannot be
	// written): the wallet sent it, so the next pay records that payment
	// and sends nothing (RED-119). The balance check below shows one
	// payment, not two.
	donePath := filepath.Join(pdir, bounty.DoneFileName)
	if err := os.Mkdir(donePath, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := runErr(append([]string{"bounty", "pay", posted.Offer.ID.String()}, pw...)...); err == nil || !strings.Contains(err.Error(), "did not record") {
		t.Fatalf("a failed record: %v\n%s", err, out)
	}
	if err := os.Remove(donePath); err != nil {
		t.Fatal(err)
	}
	// The wallet then reads its leg as dropped (as after a refresh while
	// the node had lost it). Pay asks the node again and sends it again
	// rather than paying anew (RED-120); the node holds it, so it is
	// recorded as it is.
	wpath := filepath.Join(payer, "w.json")
	wraw, err := os.ReadFile(wpath)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`"state":\s*"pending"`)
	if !re.Match(wraw) {
		t.Fatalf("no pending leg in the wallet:\n%s", wraw)
	}
	if err := os.WriteFile(wpath, re.ReplaceAll(wraw, []byte(`"state": "dropped"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	var paid BountyPayReply
	cli(t, &paid, append([]string{"bounty", "pay", posted.Offer.ID.String()}, pw...)...)
	if !paid.Told || !paid.Recorded || paid.Amount != 10 || paid.Sent == nil || len(paid.Sent.Legs) == 0 {
		t.Fatalf("pay %+v", paid)
	}
	if _, err := runErr(append([]string{"bounty", "pay", posted.Offer.ID.String()}, pw...)...); err == nil {
		t.Fatal("paid twice")
	}

	// The grinder is told, with the tid.
	var acked rpc.BountyReply
	for i := 0; i < 50; i++ {
		cli(t, &acked, append([]string{"bounty", "list"}, gr...)...)
		if n := len(acked.Held[0].Acks); n > 0 && acked.Held[0].Acks[n-1].Outcome == bounty.Paid {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	acks := acked.Held[0].Acks
	if len(acks) != 2 || acks[1].Outcome != bounty.Paid || acks[1].TIDs[0] != paid.Sent.Legs[0].TID {
		t.Fatalf("grinder's acks %+v", acks)
	}
	if p := acked.Payers; len(p) != 1 {
		t.Fatalf("payer record %+v", p)
	}

	// Worked in at the payer, the grinder's address holds the amount.
	creditWork(t, pr, "1")
	var held struct{ Balance uint64 }
	cli(t, &held, append(append([]string{"address"}, pr...), addr.Address)...)
	if held.Balance != 10 {
		t.Fatalf("the grinder's address holds %d at the payer, want 10", held.Balance)
	}

	// An offer for two layers on the same pool entry is filled by two work
	// calls: each starts at a random nonce, so the second finds another
	// layer, and neither is one the payer holds (RED-109, RED-110).
	two, err := levelOffer(t, payer, built, 8, 10, 2)
	must(t, err)
	for i := 0; i < 50; i++ {
		cli(t, &seen, append([]string{"bounty", "list", "-ask"}, gr...)...)
		if len(seen.Held) > 1 {
			break
		}
	}
	nonces := map[uint64]bool{worked.Nonce: true}
	for i := range 2 {
		var w rpc.BountyWorkReply
		cli(t, &w, append([]string{"bounty", "work", two.Offer.ID.String(), "-to", addr.Address}, gr...)...)
		if w.Outcome != "accepted" || nonces[w.Nonce] {
			t.Fatalf("work %d on the two-layer offer: %+v (nonces so far %v)", i, w, nonces)
		}
		nonces[w.Nonce] = true
	}

	// A node with the market off refuses the commands.
	if _, err := runErr(append([]string{"bounty", "cancel", posted.Offer.ID.String()}, gr...)...); err == nil {
		t.Fatal("a grinder cancelled the payer's offer")
	}
	// The first offer, filled and paid, needs nothing more: it moved to
	// the done file and is no longer listed (ORANGE-046 P1). The second is
	// filled and unpaid, so it stays, says so, and cancelling it (still
	// filled, D200) keeps
	// its claims owed (GUI-GREEN-062).
	var listed rpc.BountyReply
	cli(t, &listed, append([]string{"bounty", "list"}, pr...)...)
	if len(listed.Mine) != 1 || listed.Mine[0].ID != two.Offer.ID || listed.Mine[0].State != bounty.StateFilled || listed.Mine[0].Closes == nil {
		t.Fatalf("listed %+v", listed.Mine)
	}
	if _, err := runErr(append([]string{"bounty", "cancel", posted.Offer.ID.String()}, pr...)...); err == nil {
		t.Fatal("a done offer was cancelled")
	}
	var closed bounty.Mine
	cli(t, &closed, append([]string{"bounty", "cancel", two.Offer.ID.String()}, pr...)...)
	if closed.State != bounty.StateFilled || !closed.Closed || closed.Owed() != 20 {
		t.Fatalf("cancelled %+v, owes %d", closed, closed.Owed())
	}
	var st rpc.StatusReply
	cli(t, &st, append([]string{"status"}, pr...)...)
	if done, err := os.ReadFile(filepath.Join(pdir, bounty.DoneFileName)); err != nil || !strings.Contains(string(done), posted.Offer.ID.String()) {
		t.Fatalf("the done file: %v", err)
	}
	if !st.Bounty.Post || st.Bounty.Take {
		t.Fatalf("status bounty %+v", st.Bounty)
	}

	// RED-228's pool-wide offer check went with build -pool-wide (CO-04,
	// D613): no command makes a pool-wide entry to offer on; the kind 1
	// offer itself goes in CO-05b.
	cli(t, &seen, append([]string{"bounty", "list", "-ask"}, gr...)...)
	if len(seen.Held) == 0 {
		t.Fatal("the grinder holds nothing: the ask did not run")
	}
}

// creditPoolEntry claims serial with a test seed and builds a credit
// entry and a pool entry on the credit path in pool 1, and returns the
// pool entry's hash.
func creditPoolEntry(t *testing.T, r []string, serial string) string {
	t.Helper()
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", serial}, r...)...)
	var ce, pe rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", serial}, r...)...)
	cli(t, &pe, append([]string{"build", "pool", "-serial", serial}, r...)...)
	return pe.Hash.String()
}

// levelOffer posts an offer for a pool-entry layer on target in pool 1
// through the RPC, as poon bounty post -level pool-entry does.
func levelOffer(t *testing.T, root, target string, strength uint8, amount uint64, count uint16) (rpc.BountyPostReply, error) {
	t.Helper()
	cl, err := dialNode(io.Discard, filepath.Join(root, "policies", "default"))
	if err != nil {
		t.Fatal(err)
	}
	none := ""
	s, err := (&clientFlags{series: &none}).seriesOf(cl)
	if err != nil {
		t.Fatal(err)
	}
	e, err := hash.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	return cl.BountyPost(rpc.BountyPostRequest{PoolRef: rpc.PoolRef{Series: s.ID(), Pool: 1}, Target: e, Level: "pool-entry", Strength: strength, Amount: amount, Count: count, OpenSeconds: 3600})
}
