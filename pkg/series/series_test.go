package series

import (
	"crypto/sha256"
	"errors"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// base is a small series with every batch implied: 1 batch of 2 pools of
// 4 credits.
func base() Params {
	return Params{
		HashID:      hash.SHA256,
		Supply:      100,
		PoolSize:    4,
		PolicyTypes: []policy.TypeID{policy.TypeThreshold},
		KeyAlgs:     []policy.AlgID{policy.AlgEd25519},
		MaxWitness:  NoLimit,
		MinPools:    2,
		MaxPools:    2,
		MaxBatches:  1,
		AllowOpen:   true,
	}
}

// issued is base with an issuer and room for explicit batches.
func issued(iss hash.Hash) Params {
	p := base()
	p.MaxPools, p.MaxBatches = 8, NoLimit
	p.AllowClosed, p.AllowIssuer, p.AllowRotation = true, true, true
	p.Issuer = iss
	return p
}

func TestPools(t *testing.T) {
	cases := []struct{ batches, perBatch, p uint64 }{
		{1, 100, 1},
		{10, 1, 10},
		{3, 7, 5},
		{32, 32, 32},
	}
	for _, c := range cases {
		p := base()
		p.MaxBatches, p.MinPools, p.MaxPools, p.PoolSize = c.batches, c.perBatch, c.perBatch, c.p
		s, err := New(p)
		if err != nil {
			t.Fatal(err)
		}
		pools := c.batches * c.perBatch
		if s.PoolCount() != pools || s.Credits() != pools*c.p || s.Batches() != c.batches {
			t.Errorf("%+v: %d pools, %d credits, %d batches", c, s.PoolCount(), s.Credits(), s.Batches())
		}
		f, l := s.PoolRange(pools - 1)
		if f != (pools-1)*c.p || l != pools*c.p-1 {
			t.Errorf("%+v: last pool %d..%d", c, f, l)
		}
		if s.PoolOf(pools*c.p-1) != pools-1 || s.PoolOf(0) != 0 {
			t.Errorf("PoolOf wrong")
		}
		if c, ok := p.Ceiling(); !ok || c != s.Credits() {
			t.Errorf("ceiling %d %v, credits %d", c, ok, s.Credits())
		}
	}
}

func TestIDChangesWithEveryField(t *testing.T) {
	s0, err := New(base())
	if err != nil {
		t.Fatal(err)
	}
	iss := hash.MustParse("1111111111111111111111111111111111111111111111111111111111111111")
	mutations := map[string]func(*Params){
		"alias":      func(p *Params) { p.Alias = "x" },
		"hash":       func(p *Params) { p.HashID = hash.SHA512_256 },
		"supply":     func(p *Params) { p.Supply = 101 },
		"pool size":  func(p *Params) { p.PoolSize = 2 },
		"min layer":  func(p *Params) { p.MinLayerStrength = 1 },
		"min entry":  func(p *Params) { p.MinEntryStrength = 1 },
		"types":      func(p *Params) { p.PolicyTypes = []policy.TypeID{policy.TypeThreshold, policy.TypeKOfPolicies} },
		"algs":       func(p *Params) { p.KeyAlgs = []policy.AlgID{policy.AlgEd25519, policy.AlgMLDSA65} },
		"witness":    func(p *Params) { p.MaxWitness = 500 },
		"pools":      func(p *Params) { p.MinPools, p.MaxPools = 3, 3 },
		"batches":    func(p *Params) { p.MaxBatches = 2 },
		"issuer":     func(p *Params) { p.AllowIssuer, p.Issuer = true, iss },
		"closed":     func(p *Params) { *p = issued(iss); p.AllowClosed = false },
		"open":       func(p *Params) { *p = issued(iss); p.AllowOpen = false },
		"rotation":   func(p *Params) { *p = issued(iss); p.AllowRotation = false },
		"max pools":  func(p *Params) { *p = issued(iss); p.MaxPools = NoLimit },
		"other key":  func(p *Params) { *p = issued(hash.Hash{9}) },
		"test":       func(p *Params) { p.Test = true },
		"no witness": func(p *Params) { p.MaxWitness = NoLimit - 1 },
	}
	seen := map[hash.Hash]string{s0.ID(): "base"}
	for name, m := range mutations {
		p := base()
		m(&p)
		s, err := New(p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if other, ok := seen[s.ID()]; ok {
			t.Errorf("%s: id equals %s's", name, other)
		}
		seen[s.ID()] = name
	}
	// Same rules, same id.
	again, _ := New(base())
	if again.ID() != s0.ID() {
		t.Error("id not deterministic")
	}
}

// series_id = H("PO-series" ∥ definition), and a test series' id is
// H(series_id ∥ "test") (SB 2).
func TestIDRule(t *testing.T) {
	p := base()
	s, _ := New(p)
	want := hash.Hash(sha256.Sum256(append([]byte("PO-series"), p.Encode()...)))
	if s.ID() != want {
		t.Fatalf("series id %s, want %s", s.ID(), want)
	}
	p.Test = true
	ts, _ := New(p)
	if ts.ID() != hash.Hash(sha256.Sum256(append(want[:], "test"...))) {
		t.Fatalf("test series id %s", ts.ID())
	}
}

// The byte form is the 18 fields in order (SB 2).
func TestByteForm(t *testing.T) {
	p := issued(hash.Hash{7})
	p.Alias = "ab"
	b := p.Encode()
	want := 1 + AliasSize + 4 + 8 + 8 + 2 + 2 + (4 + 4) + (4 + 4) + 8*4 + 4 + hash.Size
	if len(b) != want {
		t.Fatalf("%d bytes, want %d", len(b), want)
	}
	if b[0] != FormatVersion || string(b[1:3]) != "ab" || b[3] != 0 || b[1+AliasSize-1] != 0 {
		t.Fatalf("version or alias: %x", b[:1+AliasSize])
	}
	if b[len(b)-hash.Size] != 7 {
		t.Fatal("the issuer is not last")
	}
	flags := b[len(b)-hash.Size-4 : len(b)-hash.Size]
	if string(flags) != "\x01\x01\x01\x01" {
		t.Fatalf("flags %x", flags)
	}
	// With no issuer the field is still written, as 32 zero bytes.
	if q := base().Encode(); len(q) != want || q[len(q)-1] != 0 {
		t.Fatal("no issuer: the field is not written")
	}
}

func TestEncodeDecode(t *testing.T) {
	iss := hash.MustParse("2222222222222222222222222222222222222222222222222222222222222222")
	p := issued(iss)
	p.Alias = "my series ✓"
	p.MinEntryStrength = 3
	back, err := DecodeParams(p.Encode())
	if err != nil {
		t.Fatal(err)
	}
	s1, _ := New(p)
	s2, err := New(back)
	if err != nil {
		t.Fatal(err)
	}
	if s1.ID() != s2.ID() || back.Issuer != iss || back.Alias != p.Alias {
		t.Fatal("round trip changed the series")
	}
	if _, err := DecodeParams(append(p.Encode(), 0)); !errors.Is(err, ErrInvalid) {
		t.Fatal("trailing bytes must be refused")
	}
	for _, v := range []byte{1, 2, 4} {
		bad := p.Encode()
		bad[0] = v
		if _, err := DecodeParams(bad); !errors.Is(err, ErrUnreadable) {
			t.Fatalf("format version %d must be unreadable: %v", v, err)
		}
	}
	// An alias with text after its first zero, or not UTF-8, is invalid.
	bad := p.Encode()
	bad[1+AliasSize-1] = 'x'
	if _, err := DecodeParams(bad); !errors.Is(err, ErrInvalid) {
		t.Fatalf("text after the alias's zero: %v", err)
	}
	bad = p.Encode()
	bad[1] = 0xff
	if _, err := DecodeParams(bad); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an alias that is not UTF-8: %v", err)
	}
}

func TestInvalidAndUnreadable(t *testing.T) {
	iss := hash.Hash{3}
	invalid := map[string]func(*Params){
		"no supply":         func(p *Params) { p.Supply = 0 },
		"pool zero":         func(p *Params) { p.PoolSize = 0 },
		"no min pools":      func(p *Params) { p.MinPools, p.MaxPools = 0, 0 },
		"no batches":        func(p *Params) { p.MaxBatches = 0 },
		"max below min":     func(p *Params) { *p = issued(iss); p.MinPools, p.MaxPools = 3, 2 },
		"neither claim":     func(p *Params) { *p = issued(iss); p.AllowOpen, p.AllowClosed = false, false },
		"rotation no iss":   func(p *Params) { p.AllowRotation = true },
		"strength":          func(p *Params) { p.MinEntryStrength = 257 },
		"no types":          func(p *Params) { p.PolicyTypes = nil },
		"no algs":           func(p *Params) { p.KeyAlgs = nil },
		"unsorted types":    func(p *Params) { p.PolicyTypes = []policy.TypeID{2, 1} },
		"repeated algs":     func(p *Params) { p.KeyAlgs = []policy.AlgID{1, 1} },
		"alias too long":    func(p *Params) { p.Alias = strings.Repeat("a", 33) },
		"alias zero":        func(p *Params) { p.Alias = "a\x00b" },
		"alias not utf8":    func(p *Params) { p.Alias = "\xff" },
		"B1.4 pools vary":   func(p *Params) { p.MaxPools = 3 },
		"B1.4 closed":       func(p *Params) { p.AllowClosed = true },
		"B1.4 closed only":  func(p *Params) { p.AllowOpen, p.AllowClosed = false, true },
		"B1.4 no limit":     func(p *Params) { p.MaxBatches = NoLimit },
		"B1.4 pools no max": func(p *Params) { p.MaxPools = NoLimit },
	}
	for name, m := range invalid {
		p := base()
		m(&p)
		if _, err := New(p); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", name, err)
		}
	}
	unreadable := map[string]func(*Params){
		"hash": func(p *Params) { p.HashID = 99 },
		"type": func(p *Params) { p.PolicyTypes = []policy.TypeID{1, 99} },
		"alg":  func(p *Params) { p.KeyAlgs = []policy.AlgID{1, 99} },
	}
	for name, m := range unreadable {
		p := base()
		m(&p)
		if _, err := New(p); !errors.Is(err, ErrUnreadable) {
			t.Errorf("%s: want ErrUnreadable, got %v", name, err)
		}
	}
	// A 32-byte alias fits, and an issuer series may leave the fields
	// free.
	p := base()
	p.Alias = strings.Repeat("é", 16)
	if _, err := New(p); err != nil {
		t.Fatalf("a 32-byte alias: %v", err)
	}
	if _, err := New(issued(iss)); err != nil {
		t.Fatal(err)
	}
}

func TestPoolIDsDiffer(t *testing.T) {
	s, _ := New(base())
	if s.PoolID(0) == s.PoolID(1) || s.PoolID(0) == hash.Zero {
		t.Fatal("pool ids must differ")
	}
	if s.PoolID(2) != hash.Zero {
		t.Fatal("a pool past the series has an id")
	}
	p := base()
	p.Supply = 50
	other, _ := New(p)
	if other.PoolID(0) == s.PoolID(0) {
		t.Fatal("pool ids of different series must differ")
	}
}

func TestIssuerWitness(t *testing.T) {
	seed := sha256.Sum256([]byte("issuer"))
	signer, _ := policy.NewEd25519Signer(seed[:])
	pol := policy.SingleKey(policy.AlgEd25519, signer.Public())
	p := base()
	s0, _ := New(p)
	addr := s0.Address(pol)
	p.AllowIssuer, p.Issuer = true, addr
	s, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	w := policy.SingleKeyWitness(signer, s.IssuerMessageTID())
	if err := s.CheckIssuer(w); err != nil {
		t.Fatalf("valid issuer witness refused: %v", err)
	}
	// A witness over another series fails.
	p2 := p
	p2.Supply = 7
	s2, _ := New(p2)
	if err := s2.CheckIssuer(w); err == nil {
		t.Fatal("issuer witness must be bound to its series")
	}
	if err := s0.CheckIssuer(w); err == nil {
		t.Fatal("series without issuer must refuse")
	}
}
