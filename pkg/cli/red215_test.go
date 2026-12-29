package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// RED-215 (D391, D392): poon proof credit -since makes a proof carrying
// only the credit chain after an entry, checked before it is written
// (against the wallet's kept proof, or the node's full one); the wallet
// keeps the full proof. poon proof check refuses it alone, checks it
// against -kept or the proof kept beside -wallet with the full proof's
// holdings, and -wallet keeps it joined into a full proof. -max-mib has a
// floor and a ceiling, and a proof over half the default limit is warned
// of.
func TestRED215ProofSinceKeptAndChecked(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "5"}, r...)...)
	var ce rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)

	wf := filepath.Join(t.TempDir(), "w.json")
	fullFile := filepath.Join(t.TempDir(), "full.json")
	var rep creditProofReport
	cli(t, &rep, append([]string{"proof", "credit", "-serial", "5", "-back", "all", "-wallet", wf, "-out", fullFile}, r...)...)
	if rep.Kept == "" || rep.Warning != "" || rep.Check.Since != nil {
		t.Fatalf("the full proof: %+v", rep)
	}

	// Since the head: no credit entry to carry, checked against the kept
	// proof; the wallet keeps the full one again.
	since := filepath.Join(t.TempDir(), "since.json")
	cli(t, &rep, append([]string{"proof", "credit", "-serial", "5", "-back", "all", "-since", ce.Hash.String(), "-wallet", wf, "-out", since}, r...)...)
	if !rep.Check.OK || rep.Check.Since == nil || *rep.Check.Since != ce.Hash || rep.Check.SinceEntries != 0 || rep.Check.CreditEntries != 1 || len(rep.Check.Holdings) != 1 {
		t.Fatalf("since the head: %+v %+v", rep, rep.Check.CreditProofCheck)
	}
	var cp rpc.CreditProof
	b, err := os.ReadFile(since)
	must(t, err)
	must(t, json.Unmarshal(b, &cp))
	if cp.Since == nil || len(cp.Chain) != 0 {
		t.Fatalf("the written proof is the trimmed one: %+v", cp)
	}
	kb, err := wallet.KeptProof(wf, cp.Series, 5)
	must(t, err)
	var kept rpc.CreditProof
	must(t, json.Unmarshal(kb, &kept))
	if kept.Since != nil || len(kept.Chain) != 1 {
		t.Fatalf("the wallet keeps the full proof: %+v", kept)
	}
	// With no wallet, the node's full proof is the base.
	var norep creditProofReport
	cli(t, &norep, append([]string{"proof", "credit", "-serial", "5", "-back", "all", "-since", ce.Hash.String(), "-out", filepath.Join(t.TempDir(), "s2.json")}, r...)...)
	if !norep.Check.OK || norep.Check.Since == nil {
		t.Fatalf("since, no wallet: %+v", norep)
	}
	if _, err := runErr(append([]string{"proof", "credit", "-serial", "5", "-since", hash.Hash{7}.String()}, r...)...); err == nil {
		t.Fatal("a since not on the chain was made")
	}
	if _, err := runErr(append([]string{"proof", "credit", "-serial", "5", "-since", "zz"}, r...)...); err == nil {
		t.Fatal("-since zz accepted")
	}

	other := t.TempDir()
	cli(t, nil, "init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0", "-root", other)
	if _, err := runErr("proof", "check", "-root", other, since); err == nil || !strings.Contains(err.Error(), "kept proof") {
		t.Fatalf("a trimmed proof alone: %v", err)
	}
	var ok creditProofChecked
	cli(t, &ok, "proof", "check", "-root", other, since, "-kept", fullFile)
	if !ok.OK || ok.Since == nil || ok.CreditEntries != 1 || len(ok.Holdings) != 1 || ok.Note != creditSinceNote {
		t.Fatalf("against -kept: %+v %+v", ok, ok.CreditProofCheck)
	}
	// A receiver's wallet: first the full proof, kept; then the trimmed
	// one, checked against it and kept joined.
	rw := filepath.Join(t.TempDir(), "r.json")
	var first creditProofChecked
	cli(t, &first, "proof", "check", "-root", other, fullFile, "-wallet", rw)
	if first.Kept == "" {
		t.Fatalf("the receiver keeps the full proof: %+v", first)
	}
	var second creditProofChecked
	cli(t, &second, "proof", "check", "-root", other, since, "-wallet", rw)
	if !second.OK || second.Since == nil || second.Kept == "" {
		t.Fatalf("against the receiver's kept proof: %+v", second)
	}
	jb, err := os.ReadFile(second.Kept)
	must(t, err)
	var joined rpc.CreditProof
	must(t, json.Unmarshal(jb, &joined))
	if joined.Since != nil || len(joined.Chain) != 1 {
		t.Fatalf("kept joined: %+v", joined)
	}
	for _, args := range [][]string{
		{"proof", "check", "-root", other, since, "-max-mib", "63"},
		{"proof", "check", "-root", other, since, "-max-mib", "4097"},
		{"proof", "check", "-root", other, since, "-kept", fullFile, "-wallet", rw},
	} {
		if _, err := runErr(args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	var big creditProofChecked
	cli(t, &big, "proof", "check", "-root", other, fullFile, "-max-mib", "4096")
	if !big.OK {
		t.Fatalf("-max-mib at its ceiling: %+v", big)
	}

	// The warning: over half of what a check reads by default.
	if sizeWarning("the proof", maxProofBytes/2) != "" {
		t.Fatal("half the limit is warned of")
	}
	if w := sizeWarning("the proof", maxProofBytes/2+1); !strings.Contains(w, "-since") || !strings.Contains(w, "-max-mib") {
		t.Fatalf("over half: %q", w)
	}
}
