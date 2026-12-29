package cli

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-213 (BLUE-097, Black C41.1), Red's "Test to keep": poon proof check
// on any proof that checks says the head matches that pool entry and
// names what it did not check: the pool entry's place in a history, its
// weight and whether it is selected. The example series has no minimum
// entry strength, so a made-up pool entry checks there; the output still
// says that only the match was checked.
func TestBlue097ProofCheckNamesWhatItDidNotCheck(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0", "-root", root)
	s := testutil.ExampleSeries()
	heads, err := poolentry.HeadsOf(s, 1)
	if err != nil {
		t.Fatal(err)
	}
	_, last := s.PoolRange(1)
	heads.Set(last, hash.Hash{0xde, 0xad, 0xbe, 0xef})
	e := &poolentry.Entry{Pool: s.PoolID(1), Previous: hash.Hash{1}, HeadRoot: heads.Root()}
	sib, _ := heads.Proof(last)
	head, _ := heads.Head(last)
	hp := rpc.HeadProof{Format: rpc.HeadProofFormat, Series: s.ID(), PoolEntry: hex.EncodeToString(e.Encode()),
		Proof: poolentry.Proof{Pool: s.PoolID(1), Serial: last, PoolEntry: e.Hash(s.Hash()), Head: head, Siblings: sib}}
	b, err := json.Marshal(hp)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "proof.json")
	must(t, os.WriteFile(file, b, 0o600))
	out := runOut(t, "proof", "check", "-root", root, file)
	var got proofChecked
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if !got.HeadMatchesPoolEntry || !reflect.DeepEqual(got.NotChecked, proofNotChecked) || got.Note != proofNote {
		t.Fatalf("proof check output: %s", out)
	}
	for _, want := range []string{`"head_matches_pool_entry": true`, "place in a history", "weight", "whether the pool entry is selected", "binds the head to this pool entry only"} {
		if !strings.Contains(out, want) {
			t.Errorf("proof check output lacks %q:\n%s", want, out)
		}
	}
}
