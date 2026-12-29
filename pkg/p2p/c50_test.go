package p2p_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// c50Heavier gives a, through a raw peer whose hello lists fs and names
// release, a rival claim of b's credit (bob's, from the pool root) with
// layers on its tip, so a's history is heavier than b's alice chain. It
// returns the rival's tip once a selects it.
func c50Heavier(t *testing.T, cs *creditSeries, a *tnode, fs []wire.Feature, release string) hash.Hash {
	t.Helper()
	items, tip := cs.chain(t, cs.first, "bob", 3, true, 1)
	r := dialRawRelease(t, a, []wire.Section{cs.sec}, fs, nil, release)
	verified(t, a, r)
	for _, it := range items {
		r.write(wire.Message{Header: wire.Header{Type: it.ty, Section: cs.sec}, Body: it.body})
	}
	var next uint64
	for i := 0; i < 3; i++ {
		l, ok := layer.GrindLeveled(cs.h, layer.LevelPoolEntry, tip, next, max(cs.run.MinLayerStrength(), 1), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: cs.sec}, Body: wire.EncodeLeveled(cs.pid, l)})
	}
	eventuallyFor(t, 30*time.Second, a.name+" to select the heavier rival claim its peer sent", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return cs.selected(a) == tip
	})
	return tip
}

// C50.1 (Black, R90 D; RED-043 on the credit path): every bounded node
// setting, which a -settings bundle can carry, at its floor and at its
// ceiling, with chunk_size at its smallest and largest (k, which kept the
// pool-wide branches, went in CO-12d, D621), still
// lets b reach a's heavier credit-path history: a rival claim of the
// credit b holds, from the pool root, with layers on its tip. b's p2p
// settings come from its node.json (p2p.FromPolicy, BookLimits,
// TrackingConfig), as a node's do (RED-227).
func TestC50BundleSettingsCannotRefuseAHeavierCreditHistory(t *testing.T) {
	t.Parallel()
	for _, floor := range []bool{true, false} {
		t.Run(step8End(floor), func(t *testing.T) {
			t.Parallel()
			cs := creditKinds[0].series(t, 2)
			var bpol nodepolicy.Policy
			cs.at = func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy {
				pol := nodepolicy.Default()
				pol.Series = []nodepolicy.SeriesInfo{info}
				pol.Follow = []nodepolicy.Follow{{Series: &id}}
				return pol
			}
			a := cs.node(t, "a", func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond })
			cs.at = func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy {
				pol := nodepolicy.Default()
				pol.Series = []nodepolicy.SeriesInfo{info}
				pol.Follow = []nodepolicy.Follow{{Series: &id}}
				set := map[string]int{}
				for _, b := range nodepolicy.Bounds() {
					set[b.Name] = b.Max
					if floor {
						set[b.Name] = b.Min
					}
				}
				if _, err := pol.SetLimits(set); err != nil {
					t.Fatal(err)
				}
				pol.P2P.ChunkSize = 1
				if !floor {
					pol.P2P.ChunkSize = 1<<32 - 1
				}
				if err := pol.Validate(); err != nil {
					t.Fatalf("the settings at the %s: %v", step8End(floor), err)
				}
				bpol = pol
				return pol
			}
			// b's host is built as the daemon builds it (daemon.go: FromPolicy,
			// a book from BookLimits, a tracker from TrackingConfig), so the
			// peer book, tracking, discovery, registry and port-map bounds run
			// at the floor and ceiling too (RED-227, BLUE-105). Overrides, each
			// what a test host needs (Black R93 D term 2):
			//   - Listen, Advertise, AllowLocalPeers, Log: the test's loopback
			//     address and log;
			//   - Registries nil: no registry is dialled from a test;
			//   - CheckEvery 300 ms: p2p.check_seconds is not run at its ends.
			//     A check interval is a pace, never an end (D153), so a
			//     slower check only delays b; the test keeps its time;
			//   - ManageEvery, PingEvery, FollowTimeout: the test's timings.
			//     They are not bounded settings (not in nodepolicy.Bounds).
			b := cs.node(t, "b", func(c *p2p.Config) {
				fp := p2p.FromPolicy(bpol)
				fp.Listen, fp.Advertise, fp.AllowLocalPeers = c.Listen, c.Advertise, true
				fp.ManageEvery, fp.PingEvery, fp.FollowTimeout, fp.Log = c.ManageEvery, c.PingEvery, c.FollowTimeout, c.Log
				fp.CheckEvery, fp.Registries = 300*time.Millisecond, nil
				book, err := peers.Open(filepath.Join(t.TempDir(), peers.FileName), bpol.BookLimits())
				if err != nil {
					t.Fatal(err)
				}
				tr, err := tracking.New(bpol.TrackingConfig(), "")
				if err != nil {
					t.Fatal(err)
				}
				fp.Book, fp.Tracker = book, tr
				*c = fp
			})
			// b's host runs with the policy's book and tracker (RED-227).
			if got, want := b.h.Book().Limits(), bpol.BookLimits(); got != want {
				t.Fatalf("b's book limits %+v, want %+v", got, want)
			}
			if got, want := b.h.Tracker().Config().Retain, bpol.TrackingConfig().Retain; got != want {
				t.Fatalf("b's tracker keeps %+v, want %+v (the tracking bounds)", got, want)
			}
			items, own := cs.chain(t, cs.first, "alice", 3, true, 1)
			cs.feed(t, b, items, own)
			tip := c50Heavier(t, cs, a, feats9, "")
			want := cs.poolWeightOf(a)
			if !want.Greater(cs.poolWeightOf(b)) {
				t.Fatal("setup: a's rival is not heavier than b's history")
			}
			b.connect(a)
			eventuallyFor(t, 3*time.Minute, "b, with every setting at the "+step8End(floor)+", to reach a's heavier rival claim", func() bool {
				return cs.selected(b) == tip && cs.poolWeightOf(b).Cmp(want) == 0
			}, a, b)
		})
	}
}

// C50.2 (Black, R90 D; D186 term 3 on the credit path): what a hello
// claims never decides what is taken. A peer whose hello lists only
// wire.Floors, and one that lies (an odd release, a credit-items version
// above any real one and unknown features around the floors), each send
// b a heavier rival claim of the credit b holds, and b takes and selects
// it. Neither is refused, flagged or marked bad.
func TestC50HeavierWhateverTheHelloClaims(t *testing.T) {
	t.Parallel()
	lies := append([]wire.Feature{{Name: "aaa-unknown", Ver: 7}, {Name: "zzz-unknown", Ver: 65535}}, wire.Floors...)
	for i := range lies {
		if lies[i].Name == wire.FeatureCreditItems {
			lies[i].Ver = 999
		}
	}
	for _, c := range []struct {
		name    string
		fs      []wire.Feature
		release string
	}{
		{"floors-only", wire.Floors, ""},
		{"lying", lies, "99.0.0-odd"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cs := creditKinds[0].series(t, 2)
			b := cs.node(t, "b", nil)
			items, own := cs.chain(t, cs.first, "alice", 3, true, 1)
			cs.feed(t, b, items, own)
			c50Heavier(t, cs, b, c.fs, c.release)
			for _, ad := range b.h.Peers() {
				noMark(t, b, ad.Addr)
			}
		})
	}
}
