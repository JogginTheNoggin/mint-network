package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// poon batch (S8-13, G22.2, D358): an issuer's tools for a series' batches
// under one command (the old series subcommands they replaced went in
// S9-03). Each step is its own subcommand: new makes
// the unsigned batch, sign makes its release, info shows a batch or
// release, check runs the full check, list shows the chain and add gives
// a release to the node.

const batchUsage = `usage: poon batch new|sign|info|check|list|add ...
  poon batch new FILE -batch K | -next -pools N [-new-issuer ADDR] [-claim ADDR] [-releases F]
                     the unsigned batch to release (series FILE)
  poon batch sign FILE BATCH|- [-releases F] [-seed-file F] [-alg NAME]
  poon batch sign FILE -batch K [-releases F] [-seed-file F|-] [-alg NAME]
                     the release of a batch poon batch new printed, or of
                     batch K of a series whose batches follow from it,
                     signed by the issuer in force
  poon batch info FILE RELEASE|-
                     a batch's or release's fields, id and units (no check)
  poon batch check FILE RELEASE|- [-releases F]
                     the full check of a release; what it releases
  poon batch list FILE [-from K] [-to K] [-releases F] [-versions] [-o table]
                     the series' batch chain: serials, pools and batch ids;
                     -versions adds every version the running node holds
                     of each batch, selected or rival, with its weights
  poon batch add RELEASE|-
                     give the node a release (the full check, refused under
                     batch_sources.no_import)`

func batchCmd(args []string, out io.Writer) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprintln(out, batchUsage)
		if len(args) == 0 {
			return errors.New("batch needs a subcommand: new, sign, info, check, list or add")
		}
		return nil
	}
	switch args[0] {
	case "new":
		return batchNew(args[1:], out)
	case "sign":
		return batchSign(args[1:], out)
	case "info":
		return batchInfo(args[1:], out)
	case "check":
		return batchCheck(args[1:], out)
	case "list":
		return listBatches("batch list", args[1:], out)
	case "add":
		return batchAdd(args[1:], out)
	}
	return fmt.Errorf("batch has no subcommand %q: new, sign, info, check, list or add", args[0])
}

// readBatch reads what poon batch new printed (a batch with no witness)
// or a release, and reports whether it is signed.
func readBatch(out io.Writer, file string) (series.Release, bool, error) {
	var b []byte
	var err error
	if file == "-" {
		b, err = io.ReadAll(inputOf(out))
	} else {
		b, err = os.ReadFile(file)
	}
	if err != nil {
		return series.Release{}, false, err
	}
	var shape struct {
		Batch   json.RawMessage `json:"batch"`
		Witness string          `json:"witness"`
	}
	if err := json.Unmarshal(b, &shape); err != nil || len(shape.Batch) == 0 {
		return series.Release{}, false, fmt.Errorf("%s: not a batch or release (poon batch new or sign prints one)", file)
	}
	if shape.Witness != "" {
		var r series.Release
		if err := json.Unmarshal(b, &r); err != nil {
			return series.Release{}, false, fmt.Errorf("%s: not a release: %w", file, err)
		}
		return r, true, nil
	}
	var r series.Release
	if err := json.Unmarshal(shape.Batch, &r.Batch); err != nil {
		return series.Release{}, false, fmt.Errorf("%s: not a batch: %w", file, err)
	}
	return r, false, nil
}

func isHelp(a string) bool { return a == "help" || a == "-h" || a == "-help" || a == "--help" }

// growingSeries reads series file and its earlier releases, and refuses a
// series whose every batch is implied.
func growingSeries(file, releases string) (*series.Series, error) {
	s, err := readSeriesFile(file)
	if err != nil {
		return nil, err
	}
	if !s.Grows() {
		return nil, fmt.Errorf("series %s has every batch implied: nothing to release", s.ID().Short())
	}
	if err := withReleases(s, releases); err != nil {
		return nil, err
	}
	return s, nil
}

// batchNew is poon batch new: the unsigned batch, in a release's form
// with no witness, so poon batch sign and info read it as they read a
// release.
func batchNew(args []string, out io.Writer) error {
	fs := newFlagSet("batch new", out)
	batch := fs.Uint64("batch", 0, "the batch to release, when the series' batches follow from it (batch 0 is implied)")
	next := fs.Bool("next", false, "build the next batch from -pools, -new-issuer and -claim, when the series' batches name their own fields")
	pools := fs.Uint64("pools", 0, "with -next: the pools the batch holds")
	newIssuer := fs.String("new-issuer", "", "with -next: the issuer the batch names, who signs the next batch (default: the issuer in force; 0 closes the series)")
	claim := fs.String("claim", "", "with -next: the batch's claim address (default: none, an open batch)")
	releases := fs.String("releases", "", "a file with the series' earlier releases, in order (a JSON list)")
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || (*batch != 0) == *next {
		return errors.New("usage: poon batch new FILE -batch K [-releases F], or poon batch new FILE -next -pools N [-new-issuer ADDR] [-claim ADDR] [-releases F]")
	}
	s, err := growingSeries(pos[0], *releases)
	if err != nil {
		return err
	}
	b, _, err := buildBatch(out, s, *batch, *next, *pools, *newIssuer, *claim)
	if err != nil {
		return err
	}
	return writeJSON(out, struct {
		Batch   series.Batch `json:"batch"`
		BatchID string       `json:"batch_id"`
		Units   string       `json:"units"`
	}{b, b.ID(s.Hash()).String(), batchUnits(s, b)})
}

// issuerInForce is the issuer who signs batch b: the issuer the batch
// before it names, or the series' own for its first batch or one that
// follows from the series.
func issuerInForce(s *series.Series, b series.Batch) hash.Hash {
	if b.Serial > 0 {
		if prev, ok := s.Batch(b.Serial - 1); ok {
			return prev.Issuer
		}
	}
	return s.Params().Issuer
}

// batchSign is poon batch sign: the release of a batch, signed by the
// issuer in force and checked before it is printed.
func batchSign(args []string, out io.Writer) error {
	fs := newFlagSet("batch sign", out)
	releases := fs.String("releases", "", "a file with the series' earlier releases, in order (a JSON list)")
	batch := fs.Uint64("batch", 0, "sign batch K of a series whose batches follow from it, built as poon batch new -batch K builds it, in place of a BATCH file (so the seed can come from standard input, -seed-file -)")
	seed := addSeed(fs, "the issuer's key's seed")
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) >= 1 && len(pos) <= 2 && isAlgQuery(*seed.alg) {
		s, err := readSeriesFile(pos[0])
		if err != nil {
			return err
		}
		_, err = seed.forSeries(out, s, pos[1:])
		return err
	}
	if (*batch == 0 && len(pos) != 2) || (*batch != 0 && len(pos) != 1) {
		return errors.New("usage: poon batch sign FILE BATCH|- [-releases F] [-seed-file F] [-alg ID|NAME|list|info ID] (BATCH: what poon batch new printed), or poon batch sign FILE -batch K [-releases F] [-seed-file F|-] [-alg ID|NAME]")
	}
	s, err := growingSeries(pos[0], *releases)
	if err != nil {
		return err
	}
	var b series.Batch
	if *batch != 0 {
		if b, _, err = buildBatch(out, s, *batch, false, 0, "", ""); err != nil {
			return err
		}
	} else {
		in, _, err := readBatch(out, pos[1])
		if err != nil {
			return err
		}
		b = in.Batch
	}
	if b.Series != s.ID() {
		return fmt.Errorf("the batch is of series %s, not %s", b.Series.Short(), s.ID().Short())
	}
	signer, err := issuerSignerFor(seed, s, issuerInForce(s, b), out)
	if err != nil {
		return err
	}
	r := series.Release{Batch: b, Witness: policy.SingleKeyMessageWitness(signer, series.ReleaseMessage(b.ID(s.Hash())))}
	if err := s.CheckReleaseContext(contextOf(out), r); err != nil {
		return err
	}
	return writeJSON(out, releaseOut(s, r))
}

// batchInfo is poon batch info: a batch's or release's own fields, id
// and units, with no check (poon batch check runs it).
func batchInfo(args []string, out io.Writer) error {
	fs := newFlagSet("batch info", out)
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return errors.New("usage: poon batch info FILE RELEASE|- (a batch poon batch new printed, or a release)")
	}
	s, err := readSeriesFile(pos[0])
	if err != nil {
		return err
	}
	r, signed, err := readBatch(out, pos[1])
	if err != nil {
		return err
	}
	b := r.Batch
	return writeJSON(out, struct {
		Batch   series.Batch `json:"batch"`
		BatchID string       `json:"batch_id"`
		Units   string       `json:"units"`
		Signed  bool         `json:"signed"`
		Summary string       `json:"summary"`
	}{b, b.ID(s.Hash()).String(), batchUnits(s, b), signed,
		fmt.Sprintf("batch %d: credits %d to %d in pools %d to %d; not checked (poon batch check)", b.Serial, b.StartCredit, b.EndCredit, b.StartPool, b.EndPool)})
}

// batchCheck is poon batch check: the full check of a release against the
// series and its earlier releases.
func batchCheck(args []string, out io.Writer) error {
	fs := newFlagSet("batch check", out)
	releases := fs.String("releases", "", "a file with the series' earlier releases, in order (a JSON list)")
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return errors.New("usage: poon batch check FILE RELEASE|- [-releases F]")
	}
	s, err := growingSeries(pos[0], *releases)
	if err != nil {
		return err
	}
	r, err := readRelease(out, pos[1])
	if err != nil {
		return err
	}
	if err := s.CheckReleaseContext(contextOf(out), r); err != nil {
		return err
	}
	return writeJSON(out, releaseReport(s, r))
}

// batchAdd is poon batch add: give the node a release (addRelease).
func batchAdd(args []string, out io.Writer) error {
	fs := newFlagSet("batch add", out)
	w := addWhere(fs)
	o := addOutput(fs)
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: poon batch add RELEASE|- (a release poon batch sign printed)")
	}
	if err := o.check(); err != nil {
		return err
	}
	if viewOnlyOf(out) {
		return errViewOnly("batch add")
	}
	r, err := readRelease(out, pos[0])
	if err != nil {
		return err
	}
	return addRelease(out, w.resolve(), o, r)
}
