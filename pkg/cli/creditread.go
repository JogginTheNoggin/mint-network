package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path reads the GUI shows (S9-03, D478): the pool history
// (GET /v1/pool/history, D384), the layers counted at a level (GET
// /v1/layers/level, D385), a payment's settlement (GET /v1/settlement)
// and a credit's chain (GET /v1/credit/chain). Each prints the RPC's
// reply as it is, as JSON, so the GUI, which runs only poon (D86), reads
// what the RPC says. poon credit batch prints the batch holding a credit
// and its kind, from the node's copy of the series.

// seriesIDOf returns sid, or the node's only followed series when sid is
// nil.
func seriesIDOf(cl *rpc.Client, sid *hash.Hash) (hash.Hash, error) {
	if sid != nil {
		return *sid, nil
	}
	none := ""
	s, err := (&clientFlags{series: &none}).seriesOf(cl)
	if err != nil {
		return hash.Hash{}, err
	}
	return s.ID(), nil
}

// creditHistory is poon history: a page of pool k's selected
// history of pool entries, with each one's head root (D384).
func creditHistory(out io.Writer, cl *rpc.Client, sid *hash.Hash, v *viewFlags, q rpc.PoolHistoryQuery) error {
	switch {
	case len(v.f.Pools) != 1:
		return errors.New("poon history needs one -pool")
	case q.Limit < 0 || q.Limit > rpc.MaxHistoryPage:
		return fmt.Errorf("-limit must be 0 to %d pool entries", rpc.MaxHistoryPage)
	case q.Rivals < 0 || q.Rivals > rpc.MaxHistoryRivals:
		return fmt.Errorf("-rivals must be 0 to %d", rpc.MaxHistoryRivals)
	case q.Heads < 0 || q.Heads > rpc.MaxHistoryHeads:
		return fmt.Errorf("-heads must be 0 to %d", rpc.MaxHistoryHeads)
	case q.Heads == 0 && q.HeadsFrom != 0:
		return errors.New("-heads-from goes with -heads")
	}
	id, err := seriesIDOf(cl, sid)
	if err != nil {
		return err
	}
	r, err := cl.PoolHistory(id, v.f.Pools[0], q)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

// levelLayers is poon layers -level: the layers series counts on target
// at a level, of one pool below the batch level (D385).
func levelLayers(out io.Writer, cl *rpc.Client, sid *hash.Hash, v *viewFlags, level, target string, from, limit int) error {
	known := false
	for _, l := range rpc.LayerLevels {
		known = known || l == level
	}
	if !known {
		return fmt.Errorf("-level must be %s, not %q", strings.Join(rpc.LayerLevels, ", "), level)
	}
	t, err := hash.Parse(target)
	if err != nil {
		return fmt.Errorf("-target: %w", err)
	}
	var k uint64
	switch {
	case level == engine.LevelBatch && len(v.f.Pools) > 0:
		return errors.New("-level batch counts on a batch version, in no pool: leave -pool out")
	case level != engine.LevelBatch && len(v.f.Pools) != 1:
		return fmt.Errorf("-level %s needs the target's -pool", level)
	case level != engine.LevelBatch:
		k = v.f.Pools[0]
	}
	if from < 0 {
		return errors.New("-from must be 0 or more")
	}
	if limit < 0 || limit > rpc.MaxLayersPage {
		return fmt.Errorf("-limit must be 0 to %d layers with -level", rpc.MaxLayersPage)
	}
	id, err := seriesIDOf(cl, sid)
	if err != nil {
		return err
	}
	r, err := cl.LevelLayers(id, level, t, k, from, limit)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

const settlementUsage = "usage: poon settlement -serial N -tid TID [-at LEVEL -threshold W] [-series ID]"

// settlementCmd is poon settlement: what protects a payment, at every
// level, with the bar and the margin against a known rival.
func settlementCmd(args []string, out io.Writer) error {
	fs := newFlagSet("settlement", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (needed)")
	tid := fs.String("tid", "", "the transaction's id (needed)")
	at := fs.String("at", "", "with -threshold: also say whether it is settled at this level: "+strings.Join(engine.SettleLevels, ", "))
	threshold := fs.String("threshold", "", "with -at: the weight the level must carry for settled")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !flagSet(fs, "serial") || *tid == "" {
		return errors.New(settlementUsage)
	}
	t, err := hash.Parse(*tid)
	if err != nil {
		return fmt.Errorf("-tid: %w", err)
	}
	if (*at == "") != (*threshold == "") {
		return errors.New("-at and -threshold go together")
	}
	th := weight.Zero
	if *at != "" {
		ok := false
		for _, l := range engine.SettleLevels {
			ok = ok || l == *at
		}
		if !ok {
			return fmt.Errorf("-at must be %s, not %q", strings.Join(engine.SettleLevels, ", "), *at)
		}
		if err := th.UnmarshalText([]byte(*threshold)); err != nil {
			return fmt.Errorf("-threshold: %w", err)
		}
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	r, err := cl.Settlement(s.ID(), *serial, t, *at, th)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

const creditUsage = `poon credit chain -serial N [-from N] [-limit N]
                              credit N's credit chain to its head, a page
                              of raw credit entries at a time
poon credit batch -serial N   the batch holding credit N and its kind: open,
                              or closed with its claim address`

// creditCmd is poon credit: reads of one credit on the credit path.
func creditCmd(args []string, out io.Writer) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprintln(out, creditUsage)
		if len(args) == 0 {
			return errors.New("credit needs a subcommand: chain or batch")
		}
		return nil
	}
	switch args[0] {
	case "chain":
		return creditChain(args[1:], out)
	case "batch":
		return creditBatch(args[1:], out)
	}
	return fmt.Errorf("credit has no subcommand %q: chain or batch", args[0])
}

func creditChain(args []string, out io.Writer) error {
	fs := newFlagSet("credit chain", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (needed)")
	from := fs.Uint64("from", 0, "the first credit entry to print, counted from the credit's root (a reply's from + length)")
	limit := fs.Int("limit", 0, fmt.Sprintf("at most this many credit entries (default %d, at most %d)", rpc.DefaultCreditChainPage, rpc.MaxCreditChainPage))
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !flagSet(fs, "serial") {
		return errors.New("usage: poon credit chain -serial N [-from N] [-limit N] [-series ID]")
	}
	if *limit < 0 || *limit > rpc.MaxCreditChainPage {
		return fmt.Errorf("-limit must be 0 to %d credit entries", rpc.MaxCreditChainPage)
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	r, err := cl.CreditChainPage(s.ID(), *serial, *from, *limit)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

// creditBatchOut is what poon credit batch prints: the batch that holds
// a credit at the running node, so a claim form says open or closed (and
// to which address) without working it out (GUI White S8 note).
type creditBatchOut struct {
	Series hash.Hash `json:"series"`
	Serial uint64    `json:"credit_serial_id"`
	Pool   uint64    `json:"pool"`
	PoolID hash.Hash `json:"pool_id"`
	// Held: the node holds the batch (implied, or released); when not,
	// the rest is left out and a claim waits for the release.
	Held    bool       `json:"held"`
	Batch   *uint64    `json:"batch,omitempty"`
	BatchID *hash.Hash `json:"batch_id,omitempty"`
	// Kind is open (anyone may claim a credit) or closed (a claim goes to
	// ClaimAddress).
	Kind         string     `json:"kind,omitempty"`
	ClaimAddress *hash.Hash `json:"claim_address,omitempty"`
	Issuer       *hash.Hash `json:"issuer,omitempty"`
	StartCredit  uint64     `json:"start_credit_serial_id"`
	EndCredit    uint64     `json:"end_credit_serial_id"`
	StartPool    uint64     `json:"start_pool_serial_id"`
	EndPool      uint64     `json:"end_pool_serial_id"`
	Note         string     `json:"note,omitempty"`
}

func creditBatch(args []string, out io.Writer) error {
	fs := newFlagSet("credit batch", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (needed)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !flagSet(fs, "serial") {
		return errors.New("usage: poon credit batch -serial N [-series ID]")
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	return writeJSON(out, creditBatchOf(s, *serial))
}

// creditBatchOf is credit serial's batch in s, as poon credit batch
// prints it.
func creditBatchOf(s *series.Series, serial uint64) creditBatchOut {
	k := s.PoolOf(serial)
	o := creditBatchOut{Series: s.ID(), Serial: serial, Pool: k}
	if k < s.PoolCount() {
		o.PoolID = s.PoolID(k)
	}
	b, ok := s.BatchOfPool(k)
	if !ok {
		o.Note = "the node holds no batch with this credit yet: a claim of it waits for the batch's release"
		return o
	}
	id := b.ID(s.Hash())
	o.Held, o.Batch, o.BatchID = true, &b.Serial, &id
	o.StartCredit, o.EndCredit, o.StartPool, o.EndPool = b.StartCredit, b.EndCredit, b.StartPool, b.EndPool
	o.Kind = "open"
	if !b.Open() {
		ca := b.ClaimAddress
		o.Kind, o.ClaimAddress = "closed", &ca
	}
	if b.Issuer != hash.Zero {
		iss := b.Issuer
		o.Issuer = &iss
	}
	return o
}
