package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-17 (G22.7, D375): poon proof head writes a credit's head proof from
// the running node, and poon proof check checks it on another root with
// no node running, against the series in that root's node policy; an
// edited proof does not check.
func TestS817ProofHeadAndCheckOffline(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "5"}, r...)...)
	var ce rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)

	out := runOut(t, append([]string{"proof", "head", "-serial", "5"}, r...)...)
	file := filepath.Join(t.TempDir(), "proof.json")
	must(t, os.WriteFile(file, []byte(out), 0o600))

	other := t.TempDir()
	cli(t, nil, "init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0", "-root", other)
	var ok proofChecked
	cli(t, &ok, "proof", "check", "-root", other, file)
	if !ok.OK || ok.Serial != 5 || ok.Head != ce.Hash {
		t.Fatalf("proof check: %+v", ok)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	must(t, os.WriteFile(bad, []byte(strings.Replace(out, `"credit_serial_id": 5`, `"credit_serial_id": 6`, 1)), 0o600))
	if _, err := runErr("proof", "check", "-root", other, bad); err == nil || !strings.Contains(err.Error(), "does not check") {
		t.Fatalf("an edited proof: %v", err)
	}
	for _, args := range [][]string{
		{"proof", "head"},
		{"proof", "head", "-serial", "5", "-at", "zz"},
		{"proof", "check"},
		{"proof", "nothing"},
	} {
		if _, err := runErr(append(args, r...)...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}
