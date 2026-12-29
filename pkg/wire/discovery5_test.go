package wire

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// S6-15 (D319): the scope lists of direct discovery replies on a
// discovery5 link carry a form byte; a five-field list reads back with
// its four-field form beside it, batch scopes left out of that; the
// four-field body is unchanged.
func TestDiscovery5Forms(t *testing.T) {
	var iss, ser, bat, pool hash.Hash
	iss[0], ser[0], bat[0], pool[0] = 1, 2, 3, 4
	s4 := Section{Depth: 3, Issuer: iss, Series: ser, Pool: pool}
	p5 := s4.To5(bat)
	b5 := BatchSection5(iss, ser, bat)
	f := FollowReply{
		Contact:   Contact{Addr: "127.0.0.1:7733"},
		Policies:  []Section{s4},
		Policies5: []Section5{b5, p5},
		More:      true,
		Peers:     []PeerInfo{{Contact: Contact{Addr: "127.0.0.1:7734"}, Policies: []Section{s4}, Policies5: []Section5{p5}}},
	}
	got, err := DecodeFollowReplyFor(f.EncodeFor(true), true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Policies5, f.Policies5) || !reflect.DeepEqual(got.Policies, []Section{s4}) ||
		!reflect.DeepEqual(got.Peers[0].Policies5, []Section5{p5}) || !reflect.DeepEqual(got.Peers[0].Policies, []Section{s4}) || !got.More {
		t.Fatalf("five-field round trip: %+v", got)
	}
	// No five-field form given: the four-field form behind form byte 4.
	f4 := FollowReply{Policies: []Section{s4}}
	got, err = DecodeFollowReplyFor(f4.EncodeFor(true), true)
	if err != nil || got.Policies5 != nil || !reflect.DeepEqual(got.Policies, []Section{s4}) {
		t.Fatalf("form 4: %+v %v", got, err)
	}
	// Off a discovery5 link, the body is the one before D319.
	plain := FollowReply{Contact: f.Contact, Policies: f.Policies, More: true, Peers: []PeerInfo{{Contact: f.Peers[0].Contact, Policies: f.Peers[0].Policies}}}
	if !bytes.Equal(f.EncodeFor(false), plain.Encode()) {
		t.Fatal("a four-field body changed")
	}
	// An unknown form byte is malformed.
	b := FollowReply{}.EncodeFor(true)
	b[1] = 6 // after the contact's Bool
	if _, err := DecodeFollowReplyFor(b, true); err == nil {
		t.Fatal("form 6 read")
	}
	pr := PongReply{Policies: []Section{s4}, Policies5: []Section5{p5}}
	if got, err := DecodePongReply(pr.Encode()); err != nil || !reflect.DeepEqual(got.Policies5, pr.Policies5) {
		t.Fatalf("pong: %+v %v", got, err)
	}
	pl := PeerListChunk{Peers: f.Peers}
	if got, err := DecodePeerListChunk(pl.Encode()); err != nil || !reflect.DeepEqual(got.Peers[0].Policies5, []Section5{p5}) {
		t.Fatalf("peer list: %+v %v", got, err)
	}
}

func FuzzDiscovery5Reply(f *testing.F) {
	var h hash.Hash
	f.Add(FollowReply{Policies5: []Section5{BatchSection5(h, h, h)}}.EncodeFor(true))
	f.Add(FollowReply{Policies: []Section{{Depth: 1}}}.EncodeFor(true))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := DecodeFollowReplyFor(b, true)
		if err != nil {
			return
		}
		again, err := DecodeFollowReplyFor(r.EncodeFor(true), true)
		if err != nil {
			t.Fatalf("re-read: %v", err)
		}
		if len(again.Policies) != len(r.Policies) || len(again.Policies5) != len(r.Policies5) {
			t.Fatalf("round trip %+v, %+v", r, again)
		}
	})
}
