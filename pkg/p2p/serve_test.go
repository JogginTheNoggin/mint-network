package p2p_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// rawPeer is a hand-driven connection to a node, for checking exactly what
// the node sends.
type rawPeer struct {
	t        *testing.T
	c        net.Conn
	r        *bufio.Reader
	n        uint64
	coverage []wire.Section
	silent   bool // do not answer the node's follow requests and pings
	scope5   bool // its hello lists FeatureScope5, as the node's does
	disc5    bool // its hello lists FeatureDiscovery5, as the node's does
	id       hash.Hash
	theirs   wire.Hello // the node's hello
	// unbatch is set when the test's hello listed credit-items below
	// type 84's version, or not at all (atFloor raised it): the test was
	// written to read releases as types 14 and 19, so readUntil turns
	// each batch push back into the release type it stands for. The
	// wire carries 84 all the same (D498).
	unbatch bool
	// closing is set by the test's cleanup before it closes the
	// connection: a sender goroutine still writing then stops quietly
	// instead of failing a test that has passed (B5's CI flake).
	closing atomic.Bool
}

func poolSection() wire.Section {
	return wire.PoolSection(hash.Zero, exSeries.ID(), exSeries.PoolID(exKey.Index))
}

// dialRaw connects to tn and exchanges hellos. The raw peer answers the
// node's follow requests and pings with a yes for anything its coverage
// includes, as it reads.
func dialRaw(t *testing.T, tn *tnode, coverage []wire.Section) *rawPeer {
	t.Helper()
	return dialRawWith(t, tn, coverage, nil)
}

// dialRawWith is dialRaw with a hello that lists features fs.
func dialRawWith(t *testing.T, tn *tnode, coverage []wire.Section, fs []wire.Feature) *rawPeer {
	t.Helper()
	return dialRawExt(t, tn, coverage, fs, nil)
}

// dialRawExt is dialRawWith with a hello that carries extensions es.
func dialRawExt(t *testing.T, tn *tnode, coverage []wire.Section, fs []wire.Feature, es []wire.Ext) *rawPeer {
	t.Helper()
	return dialRawRelease(t, tn, coverage, fs, es, "")
}

// dialRawRelease is dialRawExt with a hello that names release (C50.2).
func dialRawRelease(t *testing.T, tn *tnode, coverage []wire.Section, fs []wire.Feature, es []wire.Ext, release string) *rawPeer {
	t.Helper()
	c, err := net.Dial("tcp", tn.h.Addr())
	if err != nil {
		t.Fatal(err)
	}
	var id hash.Hash
	rand.Read(id[:])
	fs, unbatch := atFloor(fs)
	hello := wire.Hello{Protocol: 1, NodeID: id, Agent: "raw", Release: release, Features: fs, Ext: es}
	r := &rawPeer{t: t, c: c, r: bufio.NewReader(c), coverage: coverage, id: id, unbatch: unbatch}
	t.Cleanup(func() { r.closing.Store(true); c.Close() })
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeHello}, Body: hello.Encode()})
	m, _, err := r.read()
	if err != nil || m.Type != wire.TypeHello {
		t.Fatalf("no hello back: %v %v", m.Type, err)
	}
	theirs, err := wire.DecodeHello(m.Body)
	if err != nil {
		t.Fatal(err)
	}
	r.scope5 = wire.Has(fs, wire.FeatureScope5, 1) && wire.Has(theirs.Features, wire.FeatureScope5, 1)
	r.disc5 = wire.Has(fs, wire.FeatureDiscovery5, 1) && wire.Has(theirs.Features, wire.FeatureDiscovery5, 1)
	r.theirs = theirs
	return r
}

// write sends m. A release written as type 14 or 19 goes as type 84
// (mark 0 or 1), as a node writes it: since the retire plan's step 3 a
// node takes releases only as 84 (D516), and the tests written for 14
// still push the same release. writeWire sends m exactly as given.
func (r *rawPeer) write(m wire.Message) {
	r.t.Helper()
	r.writeWire(wire.AsBatch(m))
}

// writeWire sends m with its type as given, 14 and 19 included.
func (r *rawPeer) writeWire(m wire.Message) {
	r.t.Helper()
	if err := wire.WriteFrameFor(r.c, m, r.scope5); err != nil && !r.closing.Load() {
		r.t.Fatal(err)
	}
}

func (r *rawPeer) read() (wire.Message, int, error) {
	return r.readUntil(time.Now().Add(5 * time.Second))
}

// readUntil reads the next message the test should see, answering the
// node's follow requests and pings on the way.
func (r *rawPeer) readUntil(deadline time.Time) (wire.Message, int, error) {
	for {
		r.c.SetReadDeadline(deadline)
		m, n, err := wire.ReadFrameFor(r.r, wire.MaxFrame, r.scope5)
		if err == nil && r.unbatch && m.Type == wire.TypeBatch {
			if rm, _, berr := wire.FromBatch(m); berr == nil {
				m = rm
			}
		}
		if err != nil || r.silent || (m.Type != wire.TypeFollowReq && m.Type != wire.TypePing) {
			return m, n, err
		}
		for _, c := range r.coverage {
			if c.Contains(m.Section) {
				t := wire.TypeFollowYes
				body := wire.FollowReply{}.EncodeFor(r.disc5)
				if m.Type == wire.TypePing {
					t, body = wire.TypePong, wire.PongReply{}.Encode()
				}
				wire.WriteFrameFor(r.c, wire.Message{Header: wire.Header{Type: t, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: body}, r.scope5)
				break
			}
		}
	}
}

// atFloor returns fs with every feature of wire.Floors at its version at
// least: a node keeps no peer below one (credit-items: S9-23, D498; the
// other four: W-71, D515), so every raw peer a test keeps lists them. A
// test's lower version, or none, is raised to the floor, and
// unbatch reports whether it was below type 84's version (the test reads
// releases as 14 and 19). A test of the refusal itself dials with
// dialBelowFloor instead.
func atFloor(fs []wire.Feature) ([]wire.Feature, bool) {
	out := make([]wire.Feature, 0, len(fs)+len(wire.Floors))
	unbatch := true
	listed := map[string]bool{}
	for _, f := range fs {
		if f.Name == wire.FeatureCreditItems {
			unbatch = f.Ver < wire.BatchVersion
		}
		for _, fl := range wire.Floors {
			if f.Name == fl.Name && f.Ver < fl.Ver {
				f.Ver = fl.Ver
			}
		}
		listed[f.Name] = true
		out = append(out, f)
	}
	for _, fl := range wire.Floors {
		if !listed[fl.Name] {
			out = append(out, fl)
		}
	}
	// Sorted by name, as a hello's features are (wire.Has searches).
	slices.SortFunc(out, func(a, b wire.Feature) int { return strings.Compare(a.Name, b.Name) })
	return out, unbatch
}

// expectClosed reads until the node closes the connection.
func (r *rawPeer) expectClosed() {
	r.t.Helper()
	for {
		if _, _, err := r.read(); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				r.t.Fatal("connection still open")
			}
			return
		}
	}
}

// RED-009: a transaction whose witness does not satisfy its input is an
// offence, unlike the honest reasons a transaction is refused for.
func TestBadWitnessTxIsOffence(t *testing.T) {
	tr, err := tracking.New(tracking.Config{LoopbackAsOne: true}, "")
	must(t, err)
	a := startNode(t, "a", func(c *p2p.Config) { c.Tracker = tr })
	// Since CO-12b (D617) a transaction is checked at its credit's head
	// alone, so the claim is built on the credit path there.
	prev, owner := exKeys.Claim(4, P("alice", 100)), "alice"
	_, err = a.n.HandleTx(prev, engine.Local)
	must(t, err)
	ctx := context.Background()
	_, _, err = a.n.BuildCredit(ctx, exSeries.ID(), 4, 1<<20)
	must(t, err)
	_, _, err = a.n.BuildPool(ctx, exSeries.ID(), exSeries.PoolOf(4), 1<<20)
	must(t, err)
	sec := poolSection()
	r := dialRaw(t, a, []wire.Section{sec})
	push := func(t2 *tx.Tx) {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: sec}, Body: t2.Encode()})
	}
	// A spend of a portion that does not exist is refused, honestly.
	push(exKeys.Spend(4, []testutil.In{{Input: tx.Input{TID: hash.Hash{9}}, Owner: owner}}, P("bob", 100)))
	time.Sleep(200 * time.Millisecond)
	if st := tr.Status("127.0.0.1:1", time.Now()); st.FlagTotal != 0 {
		t.Fatalf("a refused spend was an offence: %+v", st)
	}
	// A spend whose witness signs another transaction is an offence.
	bad := exKeys.Spend(4, []testutil.In{exKeys.Out(prev, 0, owner)}, P("bob", 100))
	other := exKeys.Spend(4, []testutil.In{exKeys.Out(prev, 0, owner)}, P("carol", 100))
	bad.Witnesses[0] = other.Witnesses[0]
	push(bad)
	eventually(t, "a flag for a bad witness", func() bool { return tr.Status("127.0.0.1:1", time.Now()).FlagTotal > 0 })
}
func TestMalformedMessageDisconnects(t *testing.T) {
	a := startNode(t, "a", nil)
	sec := poolSection()
	r := dialRaw(t, a, []wire.Section{sec})
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: sec}, Body: []byte{1, 2, 3}})
	r.expectClosed()

	r = dialRaw(t, a, []wire.Section{sec})
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeHello}, Body: wire.Hello{Protocol: 1}.Encode()})
	r.expectClosed()

	// Raw bytes that are not a message at all.
	r = dialRaw(t, a, []wire.Section{sec})
	w := encoding.NewWriter(8)
	w.U32(3).Raw([]byte{9, 9, 9})
	r.c.Write(w.Bytes())
	r.expectClosed()
}
