package node_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// RED-235 and W-79 (BLUE-113, D622): a data directory holding an older
// build's pools/ starts, the start log says pools/ is there and not read,
// and every file in it is left byte for byte. PoolItemLogs, which poon
// doctor reads, counts the pool item logs the node keeps open, so doctor's
// open file need is the node's.
func TestBlue113OldPoolsAreNamedAndLeft(t *testing.T) {
	f := newFixture(t)
	old := filepath.Join(f.dir, node.OldPoolsDirName, f.s.ID().String(), "1.log")
	if err := os.MkdirAll(filepath.Dir(old), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("an older build's pool log"), 0o600); err != nil {
		t.Fatal(err)
	}
	// An implied series' pool item log, which the node opens on start.
	items := filepath.Join(f.dir, node.PoolItemsDirName, f.s.ID().String(), node.ImpliedPoolItemsName)
	if err := os.MkdirAll(filepath.Dir(items), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(items, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	var logs lockedBuf
	n, err := node.Open(f.dir, node.Options{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()
	if !strings.Contains(logs.String(), "pools/ holds an older build's pool logs") || !strings.Contains(logs.String(), "bytes=25") {
		t.Fatalf("the start log does not name pools/:\n%s", logs.String())
	}
	if b, err := os.ReadFile(old); err != nil || string(b) != "an older build's pool log" {
		t.Fatalf("pools/ was changed: %q %v", b, err)
	}
	if b, ok := node.OldPools(f.dir); !ok || b != 25 {
		t.Fatalf("OldPools: %d %v", b, ok)
	}
	if fl := n.FileLimit(); fl.Known {
		if got := node.PoolItemLogs(f.dir); got != 1 || fl.Need != got+nodepolicy.FileRoom {
			t.Fatalf("PoolItemLogs %d; the node needs %d", got, fl.Need)
		}
	}

	// Without pools/, nothing is said.
	g := newFixture(t)
	var quiet lockedBuf
	m, err := node.Open(g.dir, node.Options{Logger: slog.New(slog.NewTextHandler(&quiet, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if strings.Contains(quiet.String(), "pools/") {
		t.Fatalf("a directory with no pools/ is named:\n%s", quiet.String())
	}
	if _, ok := node.OldPools(g.dir); ok {
		t.Fatal("OldPools reports a pools/ that is not there")
	}
}
