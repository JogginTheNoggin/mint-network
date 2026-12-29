package p2p_test

import (
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// scope5Setup starts a node holding batches 0 to n-1 of a growing series
// and returns the releases of batches 1 to n+1, the series section, its
// hash, and raw peers of the series: one per feature list in fss.
func scope5Setup(t *testing.T, n int, fss ...[]wire.Feature) (a *tnode, rels []series.Release, sec wire.Section, h hash.Func, rs []*rawPeer) {
	t.Helper()
	info, s := growingInfo(t)
	id := s.ID()
	full := testutil.MustSeries(s.Params())
	for k := uint64(1); k <= uint64(n+1); k++ {
		rel := testutil.Release(full, k)
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
		rels = append(rels, rel)
	}
	info.Releases = rels[:n-1]
	a = startNodeInfo(t, "a", info, nodepolicy.Follow{Series: &id}, nil)
	sec = wire.SeriesSection(full.Params().Issuer, id)
	for _, fs := range fss {
		rs = append(rs, dialRawWith(t, a, []wire.Section{sec}, fs))
	}
	verifiedN(t, a, len(rs), rs...)
	return a, rels, sec, full.Hash(), rs
}

// readRelease reads from r until the release of batch serial k.
func readRelease(t *testing.T, a *tnode, r *rawPeer, k uint64) wire.Message {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no release of batch %d: %v\n%s", k, err, a.log)
		}
		if !m.Type.IsRelease() {
			continue
		}
		rel, err := series.DecodeRelease(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		if rel.Batch.Serial == k {
			return m
		}
	}
}

var (
	feats4 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	feats5 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}, {Name: wire.FeatureScope5, Ver: 1}}
)

// S6-01 (G14.1, D307), the done test: a release is scoped to its batch.
// A peer that lists scope5 gets it in the five-field section of that
// batch. One that does not, once served the four-field series section,
// is refused at the hello since W-71 (D515).
func TestScope5PeersGetBatchSections(t *testing.T) {
	a, rels, sec, h, rs := scope5Setup(t, 2, feats5, feats5)
	q, n5 := rs[0], rs[1]
	if !q.scope5 || !n5.scope5 {
		t.Fatalf("scope5 links: %v %v", q.scope5, n5.scope5)
	}
	rel := rels[1]
	bid := rel.Batch.ID(h)
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec, Batch: &bid}, Body: rel.Encode()})
	eventuallyFor(t, 20*time.Second, "a to take the pushed batch", func() bool { return batches(a, sec.Series) == 3 })

	m := readRelease(t, a, n5, rel.Batch.Serial)
	s5, ok := m.Scope5()
	if !ok || s5 != wire.BatchSection5(sec.Issuer, sec.Series, bid) || m.Section != sec {
		t.Fatalf("scope5 peer got section %+v batch %v (%+v, %v)", m.Section, m.BatchID(), s5, ok)
	}
	if closed, _ := dialBelowFloor(t, a, floorsWithout(wire.FeatureScope5), 5*time.Second); !closed {
		t.Fatal("a peer without scope5 was kept")
	}
}

// A release whose five-field section names another batch is outside its
// section: refused, and not taken. The same release in its own batch's
// section, or in the four-field form, is taken.
func TestScope5ReleaseInAnotherBatchIsRefused(t *testing.T) {
	a, rels, sec, h, rs := scope5Setup(t, 2, feats5, feats5)
	q, n5 := rs[0], rs[1]
	rel := rels[1]
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec, Batch: ptr(rels[0].Batch.ID(h))}, Body: rel.Encode()})
	eventuallyFor(t, 10*time.Second, "the refusal", func() bool {
		return strings.Contains(a.log.String(), "outside the batch section")
	})
	if got := batches(a, sec.Series); got != 2 {
		t.Fatalf("a took the release: %d batches", got)
	}
	n5.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec, Batch: ptr(rel.Batch.ID(h))}, Body: rel.Encode()})
	eventuallyFor(t, 20*time.Second, "a to take the release in its own section", func() bool { return batches(a, sec.Series) == 3 })
}

func ptr(h hash.Hash) *hash.Hash { return &h }
