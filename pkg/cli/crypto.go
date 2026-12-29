package cli

import (
	"flag"
	"fmt"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"io"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// cryptoCmd lists the hashes, key algorithms and policy types this build
// knows, with the numbers a series names them by, and how many of each
// algorithm's signatures fit a witness ceiling (D170).
func cryptoCmd(args []string, out io.Writer) error {
	fs := newFlagSet("crypto", out)
	w := addWhere(fs) // read only for the key options of the node policy's series (D217)
	sid := fs.String("series", "", "the series whose key options to list (default: the node policy's only series, else the built-in default series)")
	maxWitness := fs.Uint("max-witness", series.ReserveMaxWitness, "the series witness ceiling to count signatures against (0: none; the default is the built-in default series')")
	o := addOutput(fs) // a table of the key algorithms reads at a glance (GREEN-052)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	if fs.NArg() != 0 || *maxWitness > 1<<32-1 {
		return fmt.Errorf("usage: poon crypto [-max-witness BYTES] [-o json|table]")
	}
	type named struct {
		ID   uint32 `json:"id"`
		Name string `json:"name"`
	}
	// An algorithm's number in the bytes is not shown: the only ids users
	// see are the series' key option positions, which -alg takes (D217).
	type alg struct {
		Name        string `json:"name"`
		QuantumSafe bool   `json:"quantum_safe"`
		PublicKey   int    `json:"public_key_bytes"`
		Signature   int    `json:"signature_bytes"`
		// MaxSigs is the largest k of a k-of-k policy of these keys whose
		// witness fits the ceiling (max_witness), at most 16 (D170).
		MaxSigs int `json:"max_signatures_per_witness"`
	}
	var v struct {
		MaxWitness uint    `json:"max_witness"`
		Hashes     []named `json:"hashes"`
		Algs       []alg   `json:"key_algs"`
		Types      []named `json:"policy_types"`
		// KeyOptions are the key options of Series, by the ids -alg takes.
		Series     string      `json:"series,omitempty"`
		KeyOptions []keyOption `json:"key_options,omitempty"`
	}
	v.MaxWitness = *maxWitness
	for _, id := range hash.IDs() {
		v.Hashes = append(v.Hashes, named{uint32(id), id.Name()})
	}
	for _, a := range policy.Default().Algs() {
		fit := policy.MaxK(a, int(*maxWitness))
		v.Algs = append(v.Algs, alg{a.Name(), policy.IsQuantumSafe(a.ID()), a.PublicKeySize(), a.SignatureSize(), fit})
	}
	for _, t := range policy.Default().Types() {
		v.Types = append(v.Types, named{uint32(t.ID()), t.Name()})
	}
	if s, err := keySeries(w, *sid); err == nil && s != nil {
		v.Series, v.KeyOptions = s.ID().String(), keyOptionsOf(s)
	} else if *sid != "" {
		return fmt.Errorf("series %s is not known here", *sid)
	}
	return o.write(out, v)
}

// number reads a decimal number, or looks a name up.
func number(kind, v string, byName func(string) (uint32, bool)) (uint32, error) {
	if n, err := strconv.ParseUint(v, 10, 32); err == nil {
		return uint32(n), nil
	}
	if n, ok := byName(v); ok {
		return n, nil
	}
	return 0, fmt.Errorf("unknown %s %q (poon crypto lists them)", kind, v)
}

func parseHash(v string) (hash.ID, error) {
	n, err := number("hash", v, func(s string) (uint32, bool) { id, ok := hash.ByName(s); return uint32(id), ok })
	if err == nil {
		if _, lerr := hash.Lookup(hash.ID(n)); lerr != nil {
			return 0, fmt.Errorf("unknown hash %q (poon crypto lists them)", v)
		}
	}
	return hash.ID(n), err
}

func parseAlg(v string) (policy.AlgID, error) { return algByName(v) }

func parseType(v string) (policy.TypeID, error) {
	n, err := number("policy type", v, func(s string) (uint32, bool) { id, ok := policy.Default().TypeByName(s); return uint32(id), ok })
	if err == nil && !policy.Default().HasType(policy.TypeID(n)) {
		return 0, fmt.Errorf("unknown policy type %q (poon crypto lists them)", v)
	}
	return policy.TypeID(n), err
}

// parseList reads a comma-separated list, sorted with repeats dropped, as
// a series wants it.
func parseList[T ~uint32](v string, parse func(string) (T, error)) ([]T, error) {
	seen := map[T]bool{}
	var out []T
	for _, f := range strings.Split(v, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		n, err := parse(f)
		if err != nil {
			return nil, err
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

// limitFlag is a u64 flag that also takes "none", for 2^64 − 1, the
// series' "no limit" (SB 2).
type limitFlag struct{ v *uint64 }

func (f limitFlag) String() string {
	if f.v == nil {
		return ""
	}
	if *f.v == series.NoLimit {
		return "none"
	}
	return strconv.FormatUint(*f.v, 10)
}

func (f limitFlag) Set(s string) error {
	if s == "none" {
		*f.v = series.NoLimit
		return nil
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return fmt.Errorf("%q is not a whole number or none", s)
	}
	*f.v = n
	return nil
}

// seriesNew prints the params of a new series, checked, starting from the
// worked example's and changed by the flags. With -testnet it starts from
// the quick testnet series' params instead and makes a test series, whose
// id can never equal a real series' id.
func seriesNew(args []string, out io.Writer) error {
	if err := oldSeriesFlag(args); err != nil {
		return err
	}
	ex := testutil.ExampleParams()
	fs := newFlagSet("series new", out)
	alias := fs.String("alias", "", "a label of at most 32 bytes that gives the same rules another id (always shown beside the issuer and id)")
	h := fs.String("hash", "sha256", "the series' hash, by name or number")
	algs := fs.String("algs", "ed25519", "allowed key algorithms, comma-separated")
	types := fs.String("types", "threshold", "allowed policy types, comma-separated")
	supply := fs.Uint64("supply-per-credit", ex.Supply, "units in every credit")
	poolSize := fs.Uint64("pool-size", ex.PoolSize, "credits per pool")
	minPools, maxPools, maxBatches, maxWitness := ex.MinPools, ex.MaxPools, ex.MaxBatches, uint64(series.ReserveMaxWitness)
	fs.Uint64Var(&minPools, "min-pools", minPools, "least pools a batch may hold")
	fs.Var(limitFlag{&maxPools}, "max-pools", "most pools a batch may hold, or none")
	fs.Var(limitFlag{&maxBatches}, "max-batches", "how many batches can ever exist, or none")
	minLayer := fs.Uint("min-layer-strength", 0, "layers below this strength are ignored")
	minEntry := fs.Uint("min-entry-strength", 0, "entries below this strength are invalid (0: none)")
	fs.Var(limitFlag{&maxWitness}, "max-witness", "largest witness in bytes, the series' witness ceiling, or none (which needs -any-ceiling)")
	anyCeiling := fs.Bool("any-ceiling", false, "allow no witness ceiling, or one above 4 MiB (D170)")
	open := fs.Bool("open", true, "allow open batches: claim address 0, anyone may claim")
	closed := fs.Bool("closed", false, "allow closed batches: each names a claim address that every claim pays")
	issuer := fs.String("issuer", "", "the issuer's address (hex): the series has an issuer, who signs batch 0 and the batches after it that need a release")
	rotation := fs.Bool("rotation", false, "a batch may name a different issuer (needs -issuer)")
	testnet := fs.Bool("testnet", false, "a test series, for trying out your own rules on the testnet: its id can never equal a real series' id. Flags not given take the quick testnet series' values")
	if err := fs.Parse(args); err != nil {
		return err
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if *minLayer > 256 || *minEntry > 256 {
		return fmt.Errorf("a flag is out of range")
	}
	if err := checkCeiling(maxWitness, *anyCeiling); err != nil {
		return err
	}
	p := series.Params{
		Alias: *alias, Supply: *supply, PoolSize: *poolSize,
		MinLayerStrength: uint16(*minLayer), MinEntryStrength: uint16(*minEntry),
		MaxWitness: maxWitness, MinPools: minPools, MaxPools: maxPools, MaxBatches: maxBatches,
		AllowOpen: *open, AllowClosed: *closed, AllowRotation: *rotation,
	}
	if *issuer != "" {
		iss, err := hash.Parse(*issuer)
		if err != nil {
			return fmt.Errorf("-issuer: %w", err)
		}
		p.AllowIssuer, p.Issuer = true, iss
	}
	var err error
	if p.HashID, err = parseHash(*h); err != nil {
		return err
	}
	if p.KeyAlgs, err = parseList(*algs, parseAlg); err != nil {
		return err
	}
	if p.PolicyTypes, err = parseList(*types, parseType); err != nil {
		return err
	}
	if *testnet {
		testnetDefaults(&p, given)
	}
	if _, err := series.New(p); err != nil {
		return err
	}
	return writeJSON(out, p)
}

// oldSeriesFlags are the flags poon series new took before the credit
// series (S8-12, G22.1), each with what to use instead. They are refused
// with that pointer rather than as an unknown flag.
var oldSeriesFlags = map[string]string{
	"mints":     "a credit series has no mint count: credits come in batches of pools (-pool-size, -min-pools, -max-pools, -max-batches)",
	"credits":   "a credit series has no credit count: credits come in batches of pools (-pool-size, -min-pools, -max-pools, -max-batches)",
	"supply":    "use -supply-per-credit, the units in every credit",
	"variable":  "every credit series can grow by batches: give -issuer and a -max-batches above 1, and poon batch new and sign release them",
	"part-size": "parts are batches now: use -min-pools and -max-pools, the pools a batch holds",
	"max-parts": "parts are batches now: use -max-batches",
}

// oldSeriesFlag refuses a flag of oldSeriesFlags among args.
func oldSeriesFlag(args []string) error {
	for _, a := range args {
		if a == "--" {
			return nil
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if why, ok := oldSeriesFlags[name]; ok {
			return fmt.Errorf("poon series new no longer takes -%s: %s (poon series new -h lists the flags)", name, why)
		}
	}
	return nil
}

// testnetDefaults makes p a test series and gives every rule whose flag
// was not given the quick testnet series' value.
func testnetDefaults(p *series.Params, given map[string]bool) {
	q := series.QuickTestnet()
	p.Test = true
	for flag, set := range map[string]func(){
		"hash":               func() { p.HashID = q.HashID },
		"algs":               func() { p.KeyAlgs = q.KeyAlgs },
		"types":              func() { p.PolicyTypes = q.PolicyTypes },
		"supply-per-credit":  func() { p.Supply = q.Supply },
		"pool-size":          func() { p.PoolSize = q.PoolSize },
		"min-pools":          func() { p.MinPools = q.MinPools },
		"max-pools":          func() { p.MaxPools = q.MaxPools },
		"max-batches":        func() { p.MaxBatches = q.MaxBatches },
		"min-layer-strength": func() { p.MinLayerStrength = q.MinLayerStrength },
		"min-entry-strength": func() { p.MinEntryStrength = q.MinEntryStrength },
		"max-witness":        func() { p.MaxWitness = q.MaxWitness },
	} {
		if !given[flag] {
			set()
		}
	}
}

// CeilingLimit is the largest witness ceiling poon series new and poon init
// take without -any-ceiling (Red's condition 1 as tool policy, D170).
const CeilingLimit = nodepolicy.CeilingLimit

// checkCeiling refuses a series witness ceiling that is not set or above
// CeilingLimit, unless the author forces it. It is tool policy, not a
// rule: "not set" stays a valid series (Proof of Ownership 16.1), but
// with no ceiling one witness can cost as much as a whole frame to check.
func checkCeiling(max uint64, force bool) error {
	switch {
	case force:
		return nil
	case max == series.NoLimit:
		return fmt.Errorf("the series sets no witness ceiling (max_witness_size none), so one witness could be as large as a frame; set -max-witness (the built-in default series uses %d), or pass -any-ceiling", series.ReserveMaxWitness)
	case max > CeilingLimit:
		return fmt.Errorf("the series' witness ceiling (max_witness_size %d) is above %d bytes, so one witness could take seconds to check; set a smaller -max-witness, or pass -any-ceiling", max, CeilingLimit)
	}
	return nil
}
