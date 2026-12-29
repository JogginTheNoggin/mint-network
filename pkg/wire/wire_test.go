package wire_test

import (
	"bufio"
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

var (
	iss = hash.Hash{1}
	s1  = hash.Hash{2}
	s2  = hash.Hash{3}
	p1  = hash.Hash{4}
	p2  = hash.Hash{5}
)

func TestCovers(t *testing.T) {
	cases := []struct {
		follow, msg wire.Section
		want        wire.Coverage
	}{
		{wire.SeriesSection(iss, s1), wire.SeriesSection(iss, s1), wire.Full},
		{wire.SeriesSection(iss, s1), wire.PoolSection(iss, s1, p1), wire.Full},
		{wire.SeriesSection(iss, s1), wire.CreditSection(iss, s1, p1, 7), wire.Full},
		{wire.PoolSection(iss, s1, p1), wire.SeriesSection(iss, s1), wire.Partial},
		{wire.SeriesSection(iss, s2), wire.SeriesSection(iss, s1), wire.None},
		{wire.PoolSection(iss, s1, p2), wire.PoolSection(iss, s1, p1), wire.None},
		{wire.CreditSection(iss, s1, p1, 3), wire.PoolSection(iss, s1, p1), wire.Partial},
		{wire.CreditSection(iss, s1, p1, 3), wire.CreditSection(iss, s1, p1, 4), wire.None},
		{wire.All, wire.CreditSection(iss, s1, p1, 4), wire.Full},
		{wire.IssuerSection(iss), wire.All, wire.Partial},
		{wire.IssuerSection(hash.Hash{9}), wire.PoolSection(iss, s1, p1), wire.None},
	}
	for i, c := range cases {
		if got := c.follow.Covers(c.msg); got != c.want {
			t.Errorf("%d: %s covers %s = %d, want %d", i, c.follow, c.msg, got, c.want)
		}
	}
	if !wire.SeriesSection(iss, s1).Contains(wire.PoolSection(iss, s1, p1)) {
		t.Fatal("Contains")
	}
	if wire.All.String() != "*/*/*/*" || wire.CreditSection(iss, s1, p1, 4).String() == "" {
		t.Fatal("String")
	}
}

func roundTrip(t *testing.T, m wire.Message) wire.Message {
	t.Helper()
	var buf bytes.Buffer
	if err := wire.WriteFrame(&buf, m); err != nil {
		t.Fatal(err)
	}
	got, n, err := wire.ReadFrame(bufio.NewReader(&buf), 0)
	if err != nil {
		t.Fatal(err)
	}
	if n != buf.Cap()-buf.Len() && n <= 0 {
		t.Fatalf("read %d bytes", n)
	}
	return got
}

func TestMalformedHeaders(t *testing.T) {
	good := wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: wire.PoolSection(iss, s1, p1)}}.Encode()
	bad := [][]byte{
		{},
		append([]byte{2}, good[1:]...),           // wire version
		append(append([]byte{}, good[:3]...), 5), // section depth 5
		good[:20],                                // cut in the section
	}
	flags := append([]byte{}, good...)
	flags[3+1+96+32+4] = 0x80 // unknown flag
	bad = append(bad, flags)
	// The header carries no stated weight since W-74 (D604): a cut in the
	// hop count is malformed.
	bad = append(bad, good[:3+1+96+32+4+1+1])
	for i, b := range bad {
		if _, err := wire.Decode(b); !errors.Is(err, wire.ErrMalformed) {
			t.Errorf("%d: err = %v", i, err)
		}
	}
	if _, err := wire.Decode(good); err != nil {
		t.Fatal(err)
	}
}

func TestFrameLimit(t *testing.T) {
	var buf bytes.Buffer
	m := wire.Message{Header: wire.Header{Type: wire.TypeTx}, Body: make([]byte, 1000)}
	wire.WriteFrame(&buf, m)
	if _, _, err := wire.ReadFrame(bufio.NewReader(&buf), 500); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("err = %v", err)
	}
	if err := wire.WriteFrame(&buf, wire.Message{Body: make([]byte, wire.MaxFrame)}); err == nil {
		t.Fatal("oversized frame written")
	}
}

func TestHello(t *testing.T) {
	h := wire.Hello{Protocol: 1, NodeID: hash.Hash{8}, Agent: "poon/test"}
	got, err := wire.DecodeHello(h.Encode())
	if err != nil || !reflect.DeepEqual(got, h) {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := wire.DecodeHello(append(h.Encode(), 0)); !errors.Is(err, wire.ErrMalformed) {
		t.Fatal("trailing byte accepted")
	}
}

func TestTypeNames(t *testing.T) {
	if wire.TypeHello.String() != "hello" || wire.Type(999).String() != "type(999)" {
		t.Fatal("names")
	}
}
func TestHeaderRoundTrip(t *testing.T) {
	for _, s := range []wire.Section{wire.All, wire.IssuerSection(iss), wire.SeriesSection(iss, s1), wire.PoolSection(iss, s1, p1), wire.CreditSection(iss, s1, p1, 99)} {
		m := wire.Message{Header: wire.Header{
			Type: wire.TypeTx, Section: s, RequestID: hash.Hash{7}, Chunk: 3,
			Flags: wire.FlagLast | wire.FlagMore, Hops: 0,
		}, Body: []byte("body")}
		got := roundTrip(t, m)
		if got.Type != m.Type || got.Section != s || got.RequestID != m.RequestID || got.Chunk != 3 ||
			!got.Last() || !got.More() || string(got.Body) != "body" {
			t.Fatalf("got %+v", got)
		}
	}
}

// Fuzz targets: every decoder must return an error, never panic, on any
// input. `go test` runs the seeds; `go test -fuzz` explores.
func FuzzDecode(f *testing.F) {
	f.Add(wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: wire.PoolSection(iss, s1, p1)}, Body: []byte{1, 2}}.Encode())
	f.Add([]byte{1, 0, 1, 4})
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := wire.Decode(b)
		if err != nil {
			return
		}
		// Whatever decodes must re-encode to the same bytes.
		if !bytes.Equal(m.Encode(), b) {
			t.Fatalf("re-encoding differs")
		}
	})
}

func FuzzBodies(f *testing.F) {
	f.Add(uint16(wire.TypeHello), wire.Hello{Agent: "x"}.Encode())
	f.Add(uint16(wire.TypeHello), wire.Hello{Agent: "poon", Release: "0.1.0", Features: wire.OwnFeatures, Ext: []wire.Ext{{Tag: 1, Value: []byte("v")}}}.Encode())
	f.Add(uint16(wire.TypePing), wire.Ping{Nonce: 1, Ext: []wire.Ext{{Tag: 3}}}.Encode())
	f.Add(uint16(wire.TypePong), wire.PongReply{Ext: []wire.Ext{{Tag: 3}}}.Encode())
	f.Add(uint16(wire.TypeFollowReq), wire.FollowReq{Contact: wire.Contact{Addr: "a:1"}}.Encode())
	f.Add(uint16(wire.TypeFollowYes), wire.FollowReply{Peers: []wire.PeerInfo{{Contact: wire.Contact{Addr: "a:1"}}}}.Encode())
	f.Fuzz(func(t *testing.T, typ uint16, b []byte) {
		switch wire.Type(typ) {
		case wire.TypeHello:
			wire.DecodeHello(b)
		case wire.TypeFollowReq:
			wire.DecodeFollowReq(b)
		case wire.TypePeerListReq:
			wire.DecodePeerListReq(b)
		case wire.TypePing:
			wire.DecodePing(b)
		case wire.TypeMissingChunksReq:
			wire.DecodeMissingChunksReq(b)
		case wire.TypeFollowYes, wire.TypePartialYes:
			wire.DecodeFollowReply(b)
		case wire.TypePong, wire.TypePartialPong:
			wire.DecodePongReply(b)
		case wire.TypePeerList:
			wire.DecodePeerListChunk(b)
		}
	})
}
