package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/fsutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// poon proof (S8-17, G22.7, D375): a credit's head proof as of a pool
// entry, from the running node, and its check with no node, against the
// series in the node policy. poon proof credit (S8-07, D377) adds the
// credit proof a wallet keeps and hands on.

const proofUsage = `poon proof head -serial N [-at POOL_ENTRY]
                              credit N's head proof as of a pool entry
                              (default: its pool's selected tip), as JSON
poon proof credit -serial N [-back N|all] [-since CREDIT_ENTRY] [-tid TID] [-wallet FILE] [-out FILE]
                              credit N's credit proof, as JSON: its head
                              proof at the pool's selected tip, its credit
                              chain, and the pool entries below that tip
                              back to an anchor; -since carries only the
                              credit chain after a credit entry the
                              receiver kept; -wallet keeps the full proof
                              beside the wallet
poon proof check FILE|- [-anchor POOL_ENTRY] [-tid TID] [-kept FILE] [-wallet FILE] [-max-mib N]
                              check a head or credit proof against the
                              series in the node policy, with no node; a
                              head proof's place in a history, its weight
                              and whether it is selected are not checked,
                              and a credit proof names what it could not
                              check; a proof made with -since checks
                              against the full proof kept before (-kept,
                              or the one kept beside -wallet), and
                              -wallet keeps the checked proof, joined
                              into a full one`

func proofCmd(args []string, out io.Writer) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprintln(out, proofUsage)
		if len(args) == 0 {
			return errors.New("proof needs a subcommand: head, credit or check")
		}
		return nil
	}
	switch args[0] {
	case "head":
		return proofHead(args[1:], out)
	case "credit":
		return proofCredit(args[1:], out)
	case "check":
		return proofCheck(args[1:], out)
	}
	return fmt.Errorf("proof has no subcommand %q: head, credit or check", args[0])
}

func proofHead(args []string, out io.Writer) error {
	fs := newFlagSet("proof head", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (needed)")
	at := fs.String("at", "", "the pool entry to prove the head as of (default: the pool's selected tip)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: poon proof head -serial N [-at POOL_ENTRY]")
	}
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == "serial" })
	if !set {
		return errors.New("poon proof head needs -serial N")
	}
	var ph hash.Hash
	if *at != "" {
		h, err := hash.Parse(*at)
		if err != nil {
			return fmt.Errorf("-at: %w", err)
		}
		ph = h
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	p, err := cl.HeadProof(s.ID(), *serial, ph)
	if err != nil {
		return err
	}
	return writeJSON(out, p)
}

// proofChecked is what poon proof check prints for a proof that checks.
// OK says only that every check it lists passed: the head matches that
// pool entry, which is of the credit's pool and strong enough. What it
// could not check offline is named beside it, never left out (RED-213,
// C41.1).
type proofChecked struct {
	OK                   bool      `json:"ok"`
	HeadMatchesPoolEntry bool      `json:"head_matches_pool_entry"`
	Series               hash.Hash `json:"series"`
	Serial               uint64    `json:"serial"`
	Head                 hash.Hash `json:"head"`
	PoolEntry            hash.Hash `json:"pool_entry"`
	HeadRoot             hash.Hash `json:"head_root"`
	NotChecked           []string  `json:"not_checked"`
	Note                 string    `json:"note"`
}

// proofNotChecked is what a head proof cannot show offline (RED-213).
var proofNotChecked = []string{
	"the pool entry's place in a history",
	"the pool entry's weight",
	"whether the pool entry is selected",
}

// proofNote says what a checked head proof binds.
const proofNote = "the proof binds the head to this pool entry only; learn separately that the pool entry is selected (from a node you trust, or from the pool entries and weight above it) before taking it as the credit's head"

func proofCheck(args []string, out io.Writer) error {
	fs := newFlagSet("proof check", out)
	w := addWhere(fs)
	anchor := fs.String("anchor", "", "a pool entry you trust: a credit proof's pool chain must hold it, and its work is counted above it")
	tidFlag := fs.String("tid", "", "a transaction a credit proof's credit chain must hold, such as a payment to you")
	keptFile := fs.String("kept", "", "a full credit proof of the same credit you checked before: a proof made with -since checks against it")
	walletFile := fs.String("wallet", "", "read the kept proof of the credit from beside this wallet file, and keep the checked proof there, joined into a full one")
	maxMiB := fs.Int("max-mib", maxProofBytes>>20, fmt.Sprintf("the most MiB of a proof file to read (%d to %d)", maxProofBytes>>20, maxProofMiB))
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: poon proof check FILE|- [-anchor POOL_ENTRY] [-tid TID] [-kept FILE] [-wallet FILE] [-max-mib N]")
	}
	if *maxMiB < maxProofBytes>>20 || *maxMiB > maxProofMiB {
		return fmt.Errorf("-max-mib must be %d to %d", maxProofBytes>>20, maxProofMiB)
	}
	if *keptFile != "" && *walletFile != "" {
		return errors.New("-kept and -wallet both name the kept proof: give one")
	}
	limit := int64(*maxMiB) << 20
	var trusted, tid hash.Hash
	if *anchor != "" {
		if trusted, err = hash.Parse(*anchor); err != nil {
			return fmt.Errorf("-anchor: %w", err)
		}
	}
	if *tidFlag != "" {
		if tid, err = hash.Parse(*tidFlag); err != nil {
			return fmt.Errorf("-tid: %w", err)
		}
	}
	var b []byte
	if pos[0] == "-" {
		b, err = io.ReadAll(io.LimitReader(inputOf(out), limit+1))
	} else {
		b, err = readLimited(pos[0], limit)
	}
	if err != nil {
		return err
	}
	if int64(len(b)) > limit {
		return fmt.Errorf("the proof is over %d MiB; check it with a larger -max-mib (up to %d), or ask for one made with -since a credit entry of a proof you kept", *maxMiB, maxProofMiB)
	}
	hp, cp, err := rpc.DecodeProof(b)
	if err != nil {
		return err
	}
	if cp != nil {
		s, err := proofSeries(w.resolve(), cp.Series)
		if err != nil {
			return err
		}
		var kept *rpc.CreditProof
		switch {
		case *keptFile != "":
			if kept, err = readKeptProof(*keptFile, limit); err != nil {
				return fmt.Errorf("-kept: %w", err)
			}
		case *walletFile != "":
			kb, err := wallet.KeptProof(*walletFile, cp.Series, cp.Head.Proof.Serial)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err == nil {
				if int64(len(kb)) > limit {
					return fmt.Errorf("the kept proof is over %d MiB; check with a larger -max-mib (up to %d)", *maxMiB, maxProofMiB)
				}
				if kept, err = decodeKept(kb); err != nil {
					return fmt.Errorf("the kept proof: %w", err)
				}
			}
		}
		var c *rpc.CreditProofCheck
		if kept != nil {
			c, err = rpc.CheckCreditProofKept(s, *cp, *kept, trusted)
		} else {
			c, err = rpc.CheckCreditProof(s, *cp, trusted)
		}
		if err != nil {
			return fmt.Errorf("the credit proof does not check: %w", err)
		}
		r := creditChecked(c, tid)
		if *walletFile != "" && r.OK {
			full := *cp
			if kept != nil {
				if full, err = rpc.JoinCreditProof(*cp, *kept); err != nil {
					return err
				}
			}
			fb, err := json.MarshalIndent(full, "", "  ")
			if err != nil {
				return err
			}
			fb = append(fb, '\n')
			if r.Kept, err = wallet.KeepProof(*walletFile, full.Series, full.Head.Proof.Serial, fb); err != nil {
				return err
			}
			r.Warning = sizeWarning("the kept proof", len(fb))
		}
		return writeJSON(out, r)
	}
	if !trusted.IsZero() || !tid.IsZero() || *keptFile != "" || *walletFile != "" {
		return errors.New("-anchor, -tid, -kept and -wallet need a credit proof (poon proof credit); this is a head proof")
	}
	s, err := proofSeries(w.resolve(), hp.Series)
	if err != nil {
		return err
	}
	e, err := rpc.CheckHeadProof(s, *hp)
	if err != nil {
		return fmt.Errorf("the head proof does not check: %w", err)
	}
	return writeJSON(out, proofChecked{OK: true, HeadMatchesPoolEntry: true, Series: s.ID(), Serial: hp.Proof.Serial, Head: hp.Proof.Head, PoolEntry: hp.Proof.PoolEntry, HeadRoot: e.HeadRoot,
		NotChecked: proofNotChecked, Note: proofNote})
}

// creditProofChecked is what poon proof check prints for a credit proof
// that checks. OK says only that every check it lists passed; what a
// credit proof cannot show offline is named beside it (C41.1, Black's R69
// D note).
type creditProofChecked struct {
	OK                   bool `json:"ok"`
	HeadMatchesPoolEntry bool `json:"head_matches_pool_entry"`
	// ChainReplayed: every credit entry from the credit root to the head
	// was checked in full against the credit's state, so Holdings are the
	// credit's portions at that head.
	ChainReplayed bool `json:"chain_replayed"`
	// PoolChainLinked: the pool entries from the anchor up to the proved
	// one each name the one before and reach the series' minimum
	// strength.
	PoolChainLinked bool `json:"pool_chain_linked"`
	*rpc.CreditProofCheck
	TID         *hash.Hash `json:"tid,omitempty"`
	TIDIncluded *bool      `json:"tid_included,omitempty"`
	NotChecked  []string   `json:"not_checked"`
	Note        string     `json:"note"`
	// Kept is where poon proof check -wallet kept the checked proof, and
	// Warning says when a proof is over half of what a check reads by
	// default (RED-215, D392).
	Kept    string `json:"kept,omitempty"`
	Warning string `json:"warning,omitempty"`
}

// creditNotChecked is what a credit proof cannot show offline.
var creditNotChecked = []string{
	"whether a heavier rival history of the pool exists",
	"the layers on the pool entries",
	"the credit entries of other credits that the pool entries include",
}

// creditNote says what a checked credit proof shows.
const creditNote = "the credit's holdings were replayed from its credit root, and the pool chain carries work_above_anchor of work above the anchor; compare the anchor and that work with a pool entry you trust before taking the holdings as the credit's"

// creditSinceNote is creditNote for a proof that starts after a since
// entry (D391).
const creditSinceNote = "the credit's holdings were replayed from its credit root: through the kept proof's credit chain to since, then the proof's own entries after it; the pool chain carries work_above_anchor of work above the anchor; compare the anchor and that work with a pool entry you trust before taking the holdings as the credit's"

func creditChecked(c *rpc.CreditProofCheck, tid hash.Hash) creditProofChecked {
	r := creditProofChecked{OK: true, HeadMatchesPoolEntry: true, ChainReplayed: true, PoolChainLinked: true, CreditProofCheck: c,
		NotChecked: append([]string(nil), creditNotChecked...), Note: creditNote}
	if c.Since != nil {
		r.Note = creditSinceNote
	}
	if !c.ReachesPoolRoot && !c.AnchorTrusted {
		r.NotChecked = append(r.NotChecked, "that the anchor is on the pool's selected history: give -anchor with a pool entry you trust, or ask for the proof with -back all")
	}
	if !tid.IsZero() {
		in := c.Includes(tid)
		r.TID, r.TIDIncluded = &tid, &in
		if !in {
			r.OK = false
		}
	}
	return r
}

// proofCredit fetches a credit proof from the running node, checks it
// against the series in the node policy, and writes it; with -wallet it
// keeps it beside the wallet (S8-07, D377).
func proofCredit(args []string, out io.Writer) error {
	fs := newFlagSet("proof credit", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (needed)")
	back := fs.String("back", "", "pool entries below the selected tip to carry, or all to reach the pool root (default: the node's credit.proof_window)")
	tidFlag := fs.String("tid", "", "a transaction the credit chain must hold, such as a payment the proof is for")
	sinceFlag := fs.String("since", "", "carry only the credit chain after this credit entry, one on a proof the receiver kept")
	walletFile := fs.String("wallet", "", "keep the full proof beside this wallet file, as the credit's latest")
	outFile := fs.String("out", "", "write the proof to this file and print what was checked")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: poon proof credit -serial N [-back N|all] [-since CREDIT_ENTRY] [-tid TID] [-wallet FILE] [-out FILE]")
	}
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == "serial" })
	if !set {
		return errors.New("poon proof credit needs -serial N")
	}
	n := creditpool.BackWindow
	switch *back {
	case "":
	case "all":
		n = creditpool.BackAll
	default:
		v, err := strconv.ParseUint(*back, 10, 31)
		if err != nil {
			return errors.New("-back: a count of pool entries, or all")
		}
		n = int(v)
	}
	var tid, since hash.Hash
	if *tidFlag != "" {
		var err error
		if tid, err = hash.Parse(*tidFlag); err != nil {
			return fmt.Errorf("-tid: %w", err)
		}
	}
	if *sinceFlag != "" {
		var err error
		if since, err = hash.Parse(*sinceFlag); err != nil {
			return fmt.Errorf("-since: %w", err)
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
	cp, err := cl.CreditProofSince(s.ID(), *serial, n, since)
	if err != nil {
		return err
	}
	// A proof is checked here as its receiver will check it, so nothing
	// that would fail there is kept or handed on.
	ps, err := proofSeries(c.w.resolve(), s.ID())
	if err != nil {
		return err
	}
	chk, full, err := checkMade(cl, ps, *serial, n, cp, *walletFile)
	if err != nil {
		return fmt.Errorf("the node's credit proof does not check: %w", err)
	}
	if !tid.IsZero() && !chk.Includes(tid) {
		return fmt.Errorf("transaction %s is not in credit %d's chain at the selected tip (still pending, of another credit, or not held)", tid, *serial)
	}
	b, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	warn := sizeWarning("the proof", len(b))
	if *outFile == "" && *walletFile == "" {
		if warn != "" {
			fmt.Fprintf(errOf(out), "poon proof credit: warning: %s\n", warn)
		}
		_, err := out.Write(b)
		return err
	}
	rep := creditProofReport{Check: creditChecked(chk, tid), Warning: warn}
	if *walletFile != "" {
		fb := b
		if cp.Since != nil {
			// The wallet keeps the full proof, so a later proof with since
			// checks against it.
			if fb, err = json.MarshalIndent(full, "", "  "); err != nil {
				return err
			}
			fb = append(fb, '\n')
		}
		if rep.Kept, err = wallet.KeepProof(*walletFile, s.ID(), *serial, fb); err != nil {
			return err
		}
		if w := sizeWarning("the kept proof", len(fb)); w != "" && rep.Warning == "" {
			rep.Warning = w
		}
	}
	if *outFile != "" {
		if err := fsutil.WriteFile(*outFile, b, 0o600); err != nil {
			return err
		}
		rep.Wrote = *outFile
	}
	return writeJSON(out, rep)
}

// creditProofReport is what poon proof credit prints when it writes or
// keeps the proof.
type creditProofReport struct {
	Wrote   string             `json:"wrote,omitempty"`
	Kept    string             `json:"kept,omitempty"`
	Warning string             `json:"warning,omitempty"`
	Check   creditProofChecked `json:"check"`
}

// checkMade checks cp, the node's proof, as its receiver will. A proof
// with since checks against a full proof of the credit: the one kept
// beside walletFile when it holds since, else the node's full proof with
// the same back, read now. It returns the check and cp as a full proof.
func checkMade(cl *rpc.Client, s *series.Series, serial uint64, back int, cp rpc.CreditProof, walletFile string) (*rpc.CreditProofCheck, rpc.CreditProof, error) {
	if cp.Since == nil {
		c, err := rpc.CheckCreditProof(s, cp, hash.Hash{})
		return c, cp, err
	}
	if walletFile != "" {
		if kb, err := wallet.KeptProof(walletFile, s.ID(), serial); err == nil {
			if kept, err := decodeKept(kb); err == nil {
				if c, err := rpc.CheckCreditProofKept(s, cp, *kept, hash.Hash{}); err == nil {
					full, err := rpc.JoinCreditProof(cp, *kept)
					return c, full, err
				}
			}
		}
	}
	// No kept proof holds since: the node's full proof is the base. The
	// tip may move between the two reads, so a failed check is read again
	// once.
	var err error
	for range 2 {
		var base rpc.CreditProof
		if base, err = cl.CreditProof(s.ID(), serial, back); err != nil {
			return nil, rpc.CreditProof{}, err
		}
		var c *rpc.CreditProofCheck
		if c, err = rpc.CheckCreditProofKept(s, cp, base, hash.Hash{}); err == nil {
			full, err := rpc.JoinCreditProof(cp, base)
			return c, full, err
		}
	}
	return nil, rpc.CreditProof{}, err
}

// decodeKept reads a kept proof file: a credit proof.
func decodeKept(b []byte) (*rpc.CreditProof, error) {
	_, cp, err := rpc.DecodeProof(b)
	if err != nil {
		return nil, err
	}
	if cp == nil {
		return nil, errors.New("a head proof, not a credit proof")
	}
	return cp, nil
}

// readKeptProof reads the kept proof file at path, at most limit bytes.
func readKeptProof(path string, limit int64) (*rpc.CreditProof, error) {
	b, err := readLimited(path, limit)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("the kept proof is over %d MiB; check with a larger -max-mib (up to %d)", limit>>20, maxProofMiB)
	}
	return decodeKept(b)
}

// maxProofBytes is how much of a proof file poon proof check reads by
// default: a pool entry naming every credit of the largest pool, and the
// siblings of the deepest table, fit well within it (RK13.2). A credit
// proof's credit chain grows with the credit's life (RED-215), so
// -max-mib raises it up to maxProofMiB, and proofs made with -since stay
// small (D391, D392).
const (
	maxProofBytes = 64 << 20
	maxProofMiB   = 4096
)

// sizeWarning says when a proof of n bytes is over half of what poon proof
// check reads by default, so no proof the node makes is refused
// unannounced (RED-215, D392); "" otherwise.
func sizeWarning(what string, n int) string {
	if n <= maxProofBytes/2 {
		return ""
	}
	return fmt.Sprintf("%s is %d bytes, over half of the %d MiB poon proof check reads by default; hand on a proof made with -since (a credit entry of a proof the receiver kept), or the receiver checks it with -max-mib (up to %d)", what, n, maxProofBytes>>20, maxProofMiB)
}

// readLimited reads at most max+1 bytes of path.
func readLimited(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, max+1))
}

// proofSeries returns series id as the node policy in dir lists it, with
// its releases, reading nothing else.
func proofSeries(dir string, id hash.Hash) (*series.Series, error) {
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		return nil, err
	}
	accepted, _ := p.Accepted()
	for _, a := range accepted {
		if a.Series.ID() == id {
			return a.Series, nil
		}
	}
	return nil, fmt.Errorf("%s does not list series %s, the proof's", path, id)
}
