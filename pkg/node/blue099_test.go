package node_test

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// lockedBuf is a log sink safe for the node's goroutines.
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// BLUE-099 (RED-218, D435), Red's test to keep and Black's C45.5: a node
// follows batches 0 and 1 by number (2,000 pools each, and the
// fixture's own pool). It takes the issuer's rival chain (batch 0 of
// 4,000, batch 1 of 2,049) and batch layers on it until its versions
// select it, inside the settle time, so the node runs on with no
// restart. The node then logs one line naming batch 1 and SkippedBatches
// (the follow view's "skipped") names it. Layers back on the held chain
// follow batch 1 again: it leaves the list, and is not logged again.
func TestBlue099ASwitchAtRuntimeShowsInSkipped(t *testing.T) {
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, 8192
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 { return []uint64{2000, 2000}[k] })
	base := testutil.MustSeries(p)
	id := base.ID()
	h := base.Hash()
	var y []series.Release
	rs := testutil.MustSeries(p)
	for _, n := range []uint64{4000, 2049} {
		b, err := rs.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(rs, b, "issuer")
		if _, err := rs.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id, Batches: []uint64{0, 1}})
	})
	var logs lockedBuf
	n, err := node.Open(f.dir, node.Options{SwitchSettle: time.Hour, Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()
	if sk := n.SkippedBatches(); len(sk) != 0 {
		t.Fatalf("skipped at start: %q", sk)
	}
	hd, ok := n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	for _, r := range y {
		if _, err := n.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	nonce := map[hash.Hash]uint64{}
	layersUntil := func(tip hash.Hash) {
		t.Helper()
		for i := 0; hd.Tip() != tip; i++ {
			if i == 80 {
				t.Fatal("eighty batch layers did not move the selection")
			}
			l, ok := layer.GrindLeveled(h, layer.LevelBatch, tip, nonce[tip], base.MinLayerStrength(), 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			nonce[tip] = l.Nonce + 1
			res, err := n.AddBatchLayer(id, l)
			if err != nil || !res.Counted || res.Switched {
				t.Fatalf("batch layer: %+v %v", res, err)
			}
		}
	}
	const line = "follow rule names a batch with more pools than the follow list still holds"
	layersUntil(y[1].Batch.ID(h))
	// Logged from the switch itself, before anything reads the list.
	if c := strings.Count(logs.String(), line); c != 1 {
		t.Fatalf("logged %d lines naming a batch not followed after the switch, want 1:\n%s", c, logs.String())
	}
	if !strings.Contains(logs.String(), "batch=1") {
		t.Fatalf("the line does not name batch 1:\n%s", logs.String())
	}
	sk := n.SkippedBatches()
	if len(sk) != 1 || !strings.Contains(sk[0], "batch 1") || !strings.Contains(sk[0], "2049 pools") || !strings.Contains(sk[0], "at most 95 more") {
		t.Fatalf("skipped %q, want batch 1 with 2,049 pools and the 95 left", sk)
	}
	if got := n.Engine().FollowedCount(); got != 1+4000 {
		t.Fatalf("followed %d, want the fixture's 1 and batch 0's 4,000", got)
	}

	layersUntil(x[1].Batch.ID(h))
	if sk := n.SkippedBatches(); len(sk) != 0 {
		t.Fatalf("skipped %q after the switch back, want none", sk)
	}
	if got := n.Engine().FollowedCount(); got != 1+4000 {
		t.Fatalf("followed %d after the switch back, want 4,001", got)
	}
	layersUntil(y[1].Batch.ID(h))
	if c := strings.Count(logs.String(), line); c != 1 {
		t.Fatalf("logged %d lines after a second switch to the rival, want the first only", c)
	}
	if sk := n.SkippedBatches(); len(sk) != 1 {
		t.Fatalf("skipped %q after a second switch, want batch 1", sk)
	}
}
