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

// S8-07 (G19.5, PoO 17.6, D377): poon proof credit fetches a credit proof
// from the running node, checks it, writes it and keeps it beside a
// wallet; poon proof check checks it on another root with no node, says
// what it could not check, finds a trusted pool entry and a transaction,
// and refuses a trusted entry not on the chain. W-67: a proof file with
// no format, or a later one, is refused with a clear message.
func TestS807ProofCreditKeptAndCheckedOffline(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	var claimed map[string]any
	cli(t, &claimed, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "5"}, r...)...)
	tid, _ := claimed["tid"].(string)
	if tid == "" {
		t.Fatalf("the claim's reply names no tid: %v", claimed)
	}
	var ce rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	var pe1 rpc.BuiltReply
	cli(t, &pe1, append([]string{"build", "pool", "-pool", "1"}, r...)...)
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("b2", 32)), "-serial", "6"}, r...)...)
	cli(t, nil, append([]string{"build", "credit", "-serial", "6"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)

	wf := filepath.Join(t.TempDir(), "w.json")
	file := filepath.Join(t.TempDir(), "credit.json")
	var rep creditProofReport
	cli(t, &rep, append([]string{"proof", "credit", "-serial", "5", "-back", "all", "-tid", tid, "-wallet", wf, "-out", file}, r...)...)
	if rep.Wrote != file || rep.Kept == "" || !rep.Check.OK || !rep.Check.ReachesPoolRoot || rep.Check.Head != ce.Hash || rep.Check.PoolEntries != 2 {
		t.Fatalf("poon proof credit: %+v %+v", rep, rep.Check.CreditProofCheck)
	}
	kept, err := os.ReadFile(rep.Kept)
	must(t, err)
	written, err := os.ReadFile(file)
	must(t, err)
	if string(kept) != string(written) {
		t.Fatal("the kept proof is not the written one")
	}
	var cp rpc.CreditProof
	must(t, json.Unmarshal(kept, &cp))
	if b, err := wallet.KeptProof(wf, cp.Series, 5); err != nil || string(b) != string(kept) {
		t.Fatalf("the wallet's kept proof: %v", err)
	}
	if !strings.HasPrefix(rep.Kept, wallet.ProofDir(wf)) {
		t.Fatalf("kept outside the wallet's proof folder: %s", rep.Kept)
	}

	other := t.TempDir()
	cli(t, nil, "init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0", "-root", other)
	var ok creditProofChecked
	cli(t, &ok, "proof", "check", "-root", other, file)
	if !ok.OK || !ok.ChainReplayed || !ok.PoolChainLinked || ok.Serial != 5 || ok.Head != ce.Hash || len(ok.Holdings) != 1 || len(ok.NotChecked) != 3 || ok.Note == "" {
		t.Fatalf("proof check: %+v %+v", ok, ok.CreditProofCheck)
	}
	var trusted creditProofChecked
	cli(t, &trusted, "proof", "check", "-root", other, file, "-anchor", pe1.Hash.String())
	if !trusted.AnchorTrusted || trusted.Anchor != pe1.Hash || trusted.PoolEntries != 1 {
		t.Fatalf("with a trusted anchor: %+v", trusted.CreditProofCheck)
	}
	var withTID creditProofChecked
	cli(t, &withTID, "proof", "check", "-root", other, file, "-tid", tid)
	if withTID.TIDIncluded == nil || !*withTID.TIDIncluded || !withTID.OK {
		t.Fatalf("the claim's tid: %+v", withTID)
	}
	var missing creditProofChecked
	cli(t, &missing, "proof", "check", "-root", other, file, "-tid", hash.Hash{9}.String())
	if missing.OK || missing.TIDIncluded == nil || *missing.TIDIncluded {
		t.Fatalf("a tid not in the chain: %+v", missing)
	}
	if _, err := runErr("proof", "check", "-root", other, file, "-anchor", hash.Hash{7}.String()); err == nil || !strings.Contains(err.Error(), "trusted pool entry") {
		t.Fatalf("a trusted entry not on the chain: %v", err)
	}
	// One below the tip with the default window: the anchor is not the
	// root and not trusted, so check says so.
	var near map[string]any
	near1 := runOut(t, append([]string{"proof", "credit", "-serial", "5", "-back", "0"}, r...)...)
	nf := filepath.Join(t.TempDir(), "near.json")
	must(t, os.WriteFile(nf, []byte(near1), 0o600))
	cli(t, &near, "proof", "check", "-root", other, nf)
	if nc, _ := near["not_checked"].([]any); len(nc) != 4 {
		t.Fatalf("an untrusted anchor is named as not checked: %v", near["not_checked"])
	}

	// W-67: no format, a later format.
	var m map[string]any
	must(t, json.Unmarshal(written, &m))
	for name, edit := range map[string]func(){
		"no format":       func() { delete(m, "format") },
		"format 2":        func() { m["format"] = 2; m["later"] = true },
		"head, no format": func() { m = map[string]any{"series": cp.Series, "later": true} },
	} {
		edit()
		b, _ := json.Marshal(m)
		f := filepath.Join(t.TempDir(), "p.json")
		must(t, os.WriteFile(f, b, 0o600))
		if _, err := runErr("proof", "check", "-root", other, f); err == nil || !strings.Contains(err.Error(), "format") || strings.Contains(err.Error(), "unknown field") {
			t.Errorf("%s: %v", name, err)
		}
		must(t, json.Unmarshal(written, &m))
	}
	for _, args := range [][]string{
		{"proof", "credit"},
		{"proof", "credit", "-serial", "5", "-back", "x"},
		{"proof", "credit", "-serial", "5", "-tid", hash.Hash{9}.String()},
	} {
		if _, err := runErr(append(args, r...)...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}
