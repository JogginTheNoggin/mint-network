package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// An issuer's tools for a series: sign it, list its batches and release
// the next one. All of them are offline: a release is published outside
// the network, as a series is, and nodes pass it on (SB 8.2).

// readSeriesFile reads a series' params from a JSON file, as poon series new
// prints them, and builds the series.
func readSeriesFile(file string) (*series.Series, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	// A params file or a signed series file (poon series sign) both read.
	info, err := readSeriesInfo(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return series.New(info.Params)
}

// issuerSigner reads the issuer's seed and checks that its 1-of-1
// address is the series' issuer, so a wrong key is refused before
// anything is printed.
func issuerSigner(seed *seedFlags, s *series.Series, out io.Writer) (policy.Signer, error) {
	return issuerSignerFor(seed, s, s.Params().Issuer, out)
}

// issuerSignerFor is issuerSigner for the issuer iss, the issuer in force
// for the batch to sign.
func issuerSignerFor(seed *seedFlags, s *series.Series, iss hash.Hash, out io.Writer) (policy.Signer, error) {
	if !s.Params().AllowIssuer {
		return nil, errors.New("the series has no issuer (poon series new -issuer ADDR)")
	}
	if iss == hash.Zero {
		return nil, errors.New("no issuer is in force: a batch named issuer 0, which closed the series to later batches")
	}
	seed.within, seed.set = s, true
	signer, err := seed.signer(out)
	if err != nil {
		return nil, err
	}
	if a := s.Address(policy.SingleKey(signer.Alg(), signer.Public())); a != iss {
		// The same seed under another algorithm is another key: name the
		// one that is the issuer, if any is (GREEN-051).
		hint := ""
		for _, k := range policy.Default().Algs() {
			if k.ID() == signer.Alg() {
				continue
			}
			if o, err := policy.NewSigner(k.ID(), seed.seed); err == nil && s.Address(policy.SingleKey(o.Alg(), o.Public())) == iss {
				hint = fmt.Sprintf("; this seed's %s key is the issuer: add -alg %s", k.Name(), k.Name())
			}
		}
		return nil, fmt.Errorf("this key's 1-of-1 address is %s (%s), not the issuer in force %s%s", a, algName(signer.Alg()), iss, hint)
	}
	return signer, nil
}

// seriesSign is poon series sign: the issuer witness over the series'
// issuer message, in the hex node.json takes as issuer_witness.
func seriesSign(args []string, out io.Writer) error {
	fs := newFlagSet("series sign", out)
	seed := addSeed(fs, "the issuer's key's seed")
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 1 || len(pos) > 2 || (len(pos) == 2 && !strings.HasPrefix(*seed.alg, "info")) {
		return errors.New("usage: poon series sign FILE [-seed-file F] [-alg ID|NAME|list|info ID]")
	}
	s, err := readSeriesFile(pos[0])
	if err != nil {
		return err
	}
	if done, err := seed.forSeries(out, s, pos[1:]); done {
		return err
	}
	signer, err := issuerSigner(seed, s, out)
	if err != nil {
		return err
	}
	w := policy.SingleKeyWitness(signer, s.IssuerMessageTID())
	// The series with its witness: poon init -series takes this file, and
	// node.json's issuer_witness is the witness.
	return writeJSON(out, signedSeries{ID: s.ID().String(), Params: s.Params(), IssuerWitness: nodepolicy.EncodeWitness(w)})
}

// readReleases reads a releases file: a JSON list of releases in order,
// as poon batch -releases takes, or one release.
func readReleases(file string) ([]series.Release, error) {
	if file == "" {
		return nil, nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var list []series.Release
	if err := json.Unmarshal(b, &list); err != nil {
		var one series.Release
		if err1 := json.Unmarshal(b, &one); err1 != nil {
			return nil, fmt.Errorf("%s: not a list of releases: %w", file, err)
		}
		list = []series.Release{one}
	}
	return list, nil
}

// withReleases adds the releases in file to s, in order.
func withReleases(s *series.Series, file string) error {
	list, err := readReleases(file)
	if err != nil {
		return err
	}
	for _, r := range list {
		if _, err := s.AddRelease(r); err != nil {
			return fmt.Errorf("%s: release of batch %d: %w", file, r.Batch.Serial, err)
		}
	}
	return nil
}

// readRelease reads a release from file, or from standard input for -
// (GUI-027: a caller can check one it has just signed without writing it
// to disk).
func readRelease(out io.Writer, file string) (series.Release, error) {
	var b []byte
	var err error
	if file == "-" {
		b, err = io.ReadAll(inputOf(out))
	} else {
		b, err = os.ReadFile(file)
	}
	if err != nil {
		return series.Release{}, err
	}
	var r series.Release
	if err := json.Unmarshal(b, &r); err != nil {
		return series.Release{}, fmt.Errorf("%s: not a release: %w", file, err)
	}
	return r, nil
}

// buildBatch makes the unsigned batch to release: batch k of a series
// whose batches follow from it, or with next the batch after the last
// that exists, from pools, newIssuer and claim. It also returns the
// issuer in force, who signs it.
func buildBatch(out io.Writer, s *series.Series, k uint64, next bool, pools uint64, newIssuer, claim string) (series.Batch, hash.Hash, error) {
	var b series.Batch
	var inForce hash.Hash
	var err error
	if next {
		k := s.Batches()
		inForce = s.Params().Issuer
		if k > 0 {
			prev, _ := s.Batch(k - 1)
			inForce = prev.Issuer
		}
		iss, cl := inForce, hash.Zero
		if newIssuer != "" {
			if iss, err = parseAddressOrZero(newIssuer); err != nil {
				return series.Batch{}, hash.Hash{}, fmt.Errorf("-new-issuer: %w", err)
			}
		}
		if claim != "" {
			if cl, err = parseAddressOrZero(claim); err != nil {
				return series.Batch{}, hash.Hash{}, fmt.Errorf("-claim: %w", err)
			}
		}
		if b, err = s.NextBatch(pools, iss, cl); err != nil {
			return series.Batch{}, hash.Hash{}, err
		}
	} else {
		if b, err = s.UnsignedContext(contextOf(out), k); err != nil {
			return series.Batch{}, hash.Hash{}, err
		}
		inForce = s.Params().Issuer
	}
	return b, inForce, nil
}

// parseAddressOrZero reads an address in hex, or 0 for none.
func parseAddressOrZero(s string) (hash.Hash, error) {
	if s == "0" {
		return hash.Zero, nil
	}
	return hash.Parse(s)
}

// releaseOut is a release as poon batch sign prints it: the release's
// own fields, which are what -check and a node read, then the batch's id
// and units for people and the GUI's preview. A reader ignores the extra
// keys and works them out again.
func releaseOut(s *series.Series, r series.Release) any {
	w := encoding.NewWriter(r.Witness.Size())
	r.Witness.Encode(w)
	return struct {
		Batch   series.Batch `json:"batch"`
		Witness string       `json:"witness"`
		BatchID string       `json:"batch_id"`
		Units   string       `json:"units"`
	}{r.Batch, hex.EncodeToString(w.Bytes()), r.Batch.ID(s.Hash()).String(), batchUnits(s, r.Batch)}
}

// batchUnits is a batch's credits × supply_per_credit, in decimal.
func batchUnits(s *series.Series, b series.Batch) string {
	n := new(big.Int).SetUint64(b.EndCredit - b.StartCredit)
	n.Add(n, big.NewInt(1))
	return n.Mul(n, new(big.Int).SetUint64(s.Supply())).String()
}

// releaseInfo is what a valid release proves.
type releaseInfo struct {
	Valid   bool   `json:"valid"`
	Batch   uint64 `json:"batch"`
	BatchID string `json:"batch_id"`
	// The batch's credit and pool serial ranges under the names series.Batch
	// and poon batch new print; the old names (first_serial, last_serial,
	// first_pool, last_pool) went once the GUI read the new ones (CU-09).
	StartCredit uint64 `json:"start_credit_serial_id"`
	EndCredit   uint64 `json:"end_credit_serial_id"`
	StartPool   uint64 `json:"start_pool_serial_id"`
	EndPool     uint64 `json:"end_pool_serial_id"`
	Summary     string `json:"summary"`
}

func releaseReport(s *series.Series, r series.Release) releaseInfo {
	b := r.Batch
	return releaseInfo{Valid: true, Batch: b.Serial, BatchID: b.ID(s.Hash()).String(), StartCredit: b.StartCredit, EndCredit: b.EndCredit,
		StartPool: b.StartPool, EndPool: b.EndPool,
		Summary: fmt.Sprintf("releases batch %d, credits %d to %d in pools %d to %d; credits 0 to %d exist once it is taken", b.Serial, b.StartCredit, b.EndCredit, b.StartPool, b.EndPool, b.EndCredit)}
}

// listBatches is poon batch list.
func listBatches(name string, args []string, out io.Writer) error {
	fs := newFlagSet(name, out)
	from := fs.Uint64("from", 0, "the first batch to list")
	to := fs.Uint64("to", 0, "the last batch to list (default: from + 9, or the last batch)")
	releases := fs.String("releases", "", "a file with the series' releases, in order (a JSON list)")
	o := addOutput(fs)
	// poon batch list alone asks the running node for each batch's
	// versions, the selected one and its rivals (S8-13, D383).
	var versions *bool
	var w *where
	if name == "batch list" {
		versions = fs.Bool("versions", false, "also list every version the running node holds of each batch, the selected one and its rivals, with their weights (at most 100 batches)")
		w = addWhere(fs)
	}
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	if len(pos) != 1 {
		if versions != nil {
			return fmt.Errorf("usage: poon %s FILE [-from K] [-to K] [-releases F] [-versions] [-o json|table] (batches count from 0)", name)
		}
		return fmt.Errorf("usage: poon %s FILE [-from K] [-to K] [-releases F] [-o json|table] (batches count from 0)", name)
	}
	s, err := readSeriesFile(pos[0])
	if err != nil {
		return err
	}
	if err := withReleases(s, *releases); err != nil {
		return err
	}
	last := *to
	if last == 0 {
		last = *from + 9
	}
	if last < *from || last-*from >= 1000 {
		return errors.New("-to must be from -from to -from + 999")
	}
	withVersions := versions != nil && *versions
	if withVersions && last-*from >= rpc.MaxVersionsBatches {
		return fmt.Errorf("with -versions, -to must be from -from to -from + %d", rpc.MaxVersionsBatches-1)
	}
	info := struct {
		ID       string       `json:"series_id"`
		Batches  uint64       `json:"batches"`
		Rows     []batchRow   `json:"rows"`
		Versions []versionRow `json:"versions,omitempty"`
	}{ID: s.ID().String(), Batches: s.Batches()}
	if info.Rows, err = batchRows(contextOf(out), s, *from, last); err != nil {
		return err
	}
	if withVersions {
		if info.Versions, err = versionRows(out, w.resolve(), s.ID(), *from, last); err != nil {
			return err
		}
	}
	return o.write(out, info)
}

// versionRow is one batch version the running node holds, as poon batch
// list -versions prints it: one short row, the release left out (S8-13,
// D383). Weight is weight(batch k) and From from(batch k), the weight the
// node selects versions on; both are empty for a series with one version
// of each batch.
type versionRow struct {
	Batch    uint64 `json:"batch"`
	ID       string `json:"batch_id"`
	Previous string `json:"previous"`
	Selected bool   `json:"selected"`
	Weight   string `json:"weight,omitempty"`
	From     string `json:"from,omitempty"`
	Layers   int    `json:"batch_layers"`
}

// versionRows asks the node in dir for the versions of batches from to
// last of series id.
func versionRows(out io.Writer, dir string, id hash.Hash, from, last uint64) ([]versionRow, error) {
	cl, err := dialNode(out, dir)
	if err != nil {
		return nil, err
	}
	rep, err := cl.BatchVersions(id, from, int(last-from+1))
	if err != nil {
		return nil, err
	}
	rows := []versionRow{}
	for _, b := range rep.Batches {
		for _, v := range b.Versions {
			r := versionRow{Batch: v.Batch, ID: v.ID.String(), Previous: v.Previous.String(), Selected: v.Selected, Layers: v.LayerCount}
			if v.Weight != nil {
				r.Weight = v.Weight.String()
			}
			if v.From != nil {
				r.From = v.From.String()
			}
			rows = append(rows, r)
		}
	}
	return rows, nil
}

// batchRow is one batch as the tools print it: its credits and pools as
// ranges, never as lists, so a batch of any size is one short row (GUI
// ORANGE-018, ORANGE-034).
type batchRow struct {
	Batch uint64 `json:"batch"`
	// The ranges under the names series.Batch and poon batch new print;
	// the old names went once the GUI read the new ones (CU-09).
	StartCredit uint64 `json:"start_credit_serial_id"`
	EndCredit   uint64 `json:"end_credit_serial_id"`
	StartPool   uint64 `json:"start_pool_serial_id"`
	EndPool     uint64 `json:"end_pool_serial_id"`
	Units       string `json:"units"`
	ID          string `json:"batch_id"`
	Issuer      string `json:"issuer,omitempty"`
	Claim       string `json:"claim_address,omitempty"`
	// Exists says the batch exists at this tool's copy of the series:
	// implied, or released by a release given.
	Exists bool `json:"exists"`
}

// batchRowOf returns batch k's row, and false when the batch is neither
// held nor worked out from the series.
func batchRowOf(ctx context.Context, s *series.Series, k uint64) (batchRow, bool, error) {
	b, ok := s.Batch(k)
	exists := ok
	if !ok {
		if !s.Params().FieldsFollow() {
			return batchRow{}, false, nil
		}
		var err error
		if b, err = s.UnsignedContext(ctx, k); err != nil {
			if errors.Is(err, series.ErrNoBatch) {
				return batchRow{}, false, nil
			}
			return batchRow{}, false, err
		}
	}
	r := batchRow{Batch: k, StartCredit: b.StartCredit, EndCredit: b.EndCredit, StartPool: b.StartPool, EndPool: b.EndPool,
		Units: batchUnits(s, b), ID: b.ID(s.Hash()).String(), Exists: exists}
	if b.Issuer != hash.Zero {
		r.Issuer = b.Issuer.String()
	}
	if !b.Open() {
		r.Claim = b.ClaimAddress.String()
	}
	return r, true, nil
}

// batchRows returns the rows of batches from to last, stopping early at
// the last batch known or worked out.
func batchRows(ctx context.Context, s *series.Series, from, last uint64) ([]batchRow, error) {
	rows := []batchRow{}
	for k := from; k <= last; k++ {
		r, ok, err := batchRowOf(ctx, s, k)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// addRelease gives the running node release r, or, with no node running,
// adds it to the node policy in dir under its lock: either way with the
// full check, and refused while batch_sources.no_import is set (S7-02).
func addRelease(out io.Writer, dir string, o *outputFlags, r series.Release) error {
	var nodeErr error
	if cl, err := dialThroughReload(out, dir); err == nil {
		req := rpc.ReleaseRequest{Release: r}
		rep, err := callThroughReload(out, dir, cl, func(c *rpc.Client) (rpc.ReleaseReply, error) { return c.AddRelease(req) })
		if err == nil {
			return o.write(out, releaseNote(rep))
		}
		var re *rpc.Error
		if errors.As(err, &re) {
			return err
		}
		nodeErr = err
	}
	unlock, err := lockPolicy(dir, "node policy", nodeErr)
	if err != nil {
		return err
	}
	defer unlock()
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		return err
	}
	if err := p.CheckImport(); err != nil { // S7-02, D353
		return err
	}
	// Checked first, cancellably: a far implied batch can take long the
	// first time (GUI-028). AddRelease then finds the ids worked out.
	if err := p.CheckReleaseContext(contextOf(out), r); err != nil {
		return err
	}
	res, err := p.AddRelease(r)
	if err != nil {
		return err
	}
	rep := rpc.ReleaseReply{ReleaseAdded: res}
	if res.Added {
		if err := nodepolicy.Save(path, p); err != nil {
			return err
		}
		rep.Saved = true
	}
	return o.write(out, releaseNote(rep))
}

// seriesFollowed is poon series followed: the series the running node
// follows, as GET /v1/series gives them, each with what this node knows
// of its batches: how many exist, the next one a release could add, the
// credits and units so far, and the releases kept. It reads and works in
// view-only mode.
func seriesFollowed(args []string, out io.Writer) error {
	fs := newFlagSet("series followed", out)
	w := addWhere(fs)
	o := addOutput(fs)
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return errors.New("usage: poon series followed [-o json|table] (the series the running node follows)")
	}
	if err := o.check(); err != nil {
		return err
	}
	cl, err := dialNode(out, w.resolve())
	if err != nil {
		return err
	}
	known, err := cl.Series()
	if err != nil {
		return err
	}
	if known == nil {
		known = []rpc.SeriesInfo{}
	}
	if *o.format == "table" {
		// The params are fourteen fields, which a table cell can only
		// count ({14}); a row says what a reader asks of a followed
		// series instead. The JSON, which the GUI reads, is unchanged
		// (GREEN-050).
		return o.write(out, struct {
			Series []followedRow `json:"series"`
		}{followedRows(known)})
	}
	return o.write(out, struct {
		Series []rpc.SeriesInfo `json:"series"`
	}{known})
}

// followedRow is one followed series in poon series followed -o table.
type followedRow struct {
	ID        hash.Hash `json:"id"`
	Alias     string    `json:"alias,omitempty"`
	Supply    string    `json:"supply"`
	Batches   uint64    `json:"batches"`
	Pools     uint64    `json:"pools"`
	Credits   uint64    `json:"credits"`
	Units     string    `json:"units"`
	Ceiling   string    `json:"ceiling"`
	NextBatch *uint64   `json:"next_batch,omitempty"`
	Builtin   string    `json:"builtin,omitempty"`
	Warning   string    `json:"warning,omitempty"`
}

func followedRows(known []rpc.SeriesInfo) []followedRow {
	rows := make([]followedRow, 0, len(known))
	for _, k := range known {
		r := followedRow{ID: k.ID, Alias: k.Params.Alias, Supply: "fixed", Pools: k.Pools, Builtin: k.Builtin, Warning: k.Warning}
		if v := k.Batches; v != nil {
			if v.Grows {
				r.Supply = "grows"
			}
			r.Batches, r.Credits, r.Units, r.Ceiling, r.NextBatch = v.Batches, v.Credits, v.Units, v.Ceiling, v.NextBatch
		}
		rows = append(rows, r)
	}
	return rows
}

// addedOut is poon batch add's reply, with a note when the
// release changed nothing, so "added": false is not read as a refusal
// (GREEN-050).
type addedOut struct {
	rpc.ReleaseReply
	Note string `json:"note,omitempty"`
}

func releaseNote(rep rpc.ReleaseReply) addedOut {
	o := addedOut{ReleaseReply: rep}
	switch {
	case rep.Rival && rep.Added:
		o.Note = fmt.Sprintf("another version of batch %d: held beside the chain the node runs and kept in %s; the node keeps running its chain", rep.Batch, node.VersionsFileName)
	case rep.Rival:
		o.Note = fmt.Sprintf("this version of batch %d is already held here; nothing changed", rep.Batch)
	case !rep.Added:
		o.Note = fmt.Sprintf("batch %d is already held here; nothing changed", rep.Batch)
	}
	return o
}

// seriesExample is poon series example: the worked example's series (one
// implied batch), or with -batches the multi-batch example of SB 9.1,
// whose three releases of SB 9.2 -releases prints as the JSON list that
// -releases flags take (S9-09, D433).
func seriesExample(args []string, out io.Writer) error {
	fs := newFlagSet("series example", out)
	// Taken and unused, as before the flags: the GUI and scripts send the
	// node policy's place with every command, and the example needs none.
	addWhere(fs)
	batches := fs.Bool("batches", false, "print the multi-batch example (SB 9.1): issuer A, pools of 100, batches that name their own pool counts")
	releases := fs.Bool("releases", false, "print the multi-batch example's three releases (SB 9.2), in order, as a JSON list for -releases")
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return errors.New("usage: poon series example [-batches] [-releases]")
	}
	switch {
	case *releases:
		return writeJSON(out, testutil.MultiBatchReleases())
	case *batches:
		return writeJSON(out, testutil.MultiBatchParams())
	}
	return writeJSON(out, testutil.ExampleParams())
}
