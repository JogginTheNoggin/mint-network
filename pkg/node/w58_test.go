package node_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
)

// W-58 (White R57 D, D424): a pool items log written before D352 holds
// credit entries as kind 5 records, with no arrival time. Loaded on
// start, such an entry comes back pending with its age starting at the
// start, never as past its age (C35.3). A kind 8 record shorter than its
// 8-byte time is left out and the load goes on to the records after it;
// the log is then written again without it.
func TestW58OldCreditEntryRecordAndShortTimedRecordOnLoad(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	t.Cleanup(node.SetVersionsConfig(seriesver.Config{Pools: creditpool.Config{PendingAge: 10 * time.Minute, Now: func() time.Time { return now }}}))
	sf := newSwitchFixture(t)
	sv, err := sf.s.Version(sf.x)
	if err != nil {
		t.Fatal(err)
	}
	r := sf.x[0]
	ce, _ := poolItems(t, sv, r.Batch.StartPool)
	m := ce.Hash(sv)
	// A first start makes the node's state; the log is written while it
	// is closed, as a node from before D352 left it.
	if err := sf.open().Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sf.dir, node.PoolItemsDirName, sf.id.String(), sf.bid(r).String()+".log")
	lg, _, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range []store.Record{
		{Kind: store.KindCreditEntryAt, Data: []byte{0, 0, 0, 0, 1}}, // shorter than its time
		{Kind: store.KindCreditEntry, Data: ce.Encode()},             // before D352: no time
	} {
		if err := lg.Append(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := lg.Close(); err != nil {
		t.Fatal(err)
	}

	// Started an hour after it was written: the old record is held and
	// pending (sent again it is known and pending), its age from now.
	now = now.Add(time.Hour)
	n := sf.open()
	hd, _ := n.Engine().Versions(sf.id)
	if _, ok := hd.CreditEntry(m); !ok {
		t.Fatal("the kind 5 credit entry was not taken in after the short record")
	}
	res, err := n.AddCreditEntry(sf.id, ce, creditpool.Sender{})
	if err != nil || !res.Results[0].Pool.Known || !res.Results[0].Pool.Pending {
		t.Fatalf("the kind 5 credit entry sent again: %+v %v, want known and pending", res, err)
	}
	now = now.Add(6 * time.Minute)
	node.PruneAged(n)
	if _, ok := hd.CreditEntry(m); !ok {
		t.Fatal("the kind 5 credit entry let go 6 minutes after the start: its age did not start at the start")
	}
	now = now.Add(5 * time.Minute)
	node.PruneAged(n)
	if _, ok := hd.CreditEntry(m); ok {
		t.Fatal("the kind 5 credit entry still held 11 minutes after the start")
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	// The short record was left out when the log was written again on
	// start.
	lg, op, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer lg.Close()
	for _, rec := range op.Records {
		if rec.Kind == store.KindCreditEntryAt && len(rec.Data) < 8 {
			t.Fatal("the short kind 8 record is still in the log")
		}
	}
}
