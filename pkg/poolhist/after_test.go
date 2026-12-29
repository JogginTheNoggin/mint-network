package poolhist_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
)

// S6-08 (D339): After gives the selected history after an anchor, oldest
// first, with each pool entry's credit entries, a page at a time with the
// more marker; an anchor off the selected history is not from it, and
// after a switch the rival's entries are given from the fork.
func TestAfterGivesTheSelectedHistory(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	root := poolentry.Root(f.h, f.pool)
	h1, h2 := p1.Hash(f.h), p2.Hash(f.h)
	es, cs, more, ok := f.ph.After(root, 10)
	if !ok || more || len(es) != 2 || es[0].Hash(f.h) != h1 || es[1].Hash(f.h) != h2 || len(cs[1]) != 2 || cs[1][0] != f.c2 {
		t.Fatalf("from the root: %d entries, more %v, ok %v", len(es), more, ok)
	}
	if es, _, more, ok := f.ph.After(root, 1); !ok || !more || len(es) != 1 || es[0].Hash(f.h) != h1 {
		t.Fatalf("a page of 1: %d, more %v", len(es), more)
	}
	if es, _, more, ok := f.ph.After(h1, 1); !ok || more || len(es) != 1 || es[0].Hash(f.h) != h2 {
		t.Fatalf("after p1: %d, more %v", len(es), more)
	}
	if es, _, more, ok := f.ph.After(h2, 5); !ok || more || len(es) != 0 {
		t.Fatalf("after the tip: %d, more %v", len(es), more)
	}
	if _, _, _, ok := f.ph.After(hash.Hash{9}, 5); ok {
		t.Fatal("an anchor not held is on the selected history")
	}
	// A rival from the root, selected once heavier: p1 is off the
	// selected history now, and from the root comes the rival.
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	if _, _, _, ok := f.ph.After(r1.Hash(f.h), 5); ok {
		t.Fatal("an inactive entry is on the selected history")
	}
	f.layerOn(t, layer.LevelPoolEntry, r1.Hash(f.h), 20)
	if f.ph.Reselect() == nil {
		t.Fatal("the heavier rival was not selected")
	}
	if _, _, _, ok := f.ph.After(h1, 5); ok {
		t.Fatal("an entry switched out is still on the selected history")
	}
	if es, _, _, ok := f.ph.After(root, 5); !ok || len(es) != 1 || es[0].Hash(f.h) != r1.Hash(f.h) {
		t.Fatalf("from the root after the switch: %d", len(es))
	}
}
