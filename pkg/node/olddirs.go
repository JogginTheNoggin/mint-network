package node

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// OldPoolsDirName is the directory where builds before CO-12d (D621) kept
// the node's pool-wide logs and snapshots. Nothing reads, moves or deletes
// it now; the node and poon doctor only say it is there (W-79, D622).
const OldPoolsDirName = "pools"

// OldPools reports whether dir, a node's data directory, holds an older
// build's pools/ directory, and the bytes of the files in it.
func OldPools(dir string) (bytes int64, ok bool) {
	root := filepath.Join(dir, OldPoolsDirName)
	if fi, err := os.Lstat(root); err != nil || !fi.IsDir() {
		return 0, false
	}
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if fi, err := d.Info(); err == nil && fi.Mode().IsRegular() {
			bytes += fi.Size()
		}
		return nil
	})
	return bytes, true
}

// PoolItemLogs counts the pool item logs dir, a node's data directory,
// holds: one per batch version (versions/SERIES/BATCH.log) and one per
// implied series (credit-pools.log). They are the stores a node keeps
// open, so poon doctor checks the open file limit against them as the
// node does (RED-235, D622).
func PoolItemLogs(dir string) uint64 {
	series, err := os.ReadDir(filepath.Join(dir, PoolItemsDirName))
	if err != nil {
		return 0
	}
	var n uint64
	for _, s := range series {
		if _, err := hash.Parse(s.Name()); err != nil || !s.IsDir() {
			continue
		}
		logs, err := os.ReadDir(filepath.Join(dir, PoolItemsDirName, s.Name()))
		if err != nil {
			continue
		}
		for _, l := range logs {
			name := l.Name()
			if name == ImpliedPoolItemsName {
				n++
			} else if b, ok := strings.CutSuffix(name, ".log"); ok {
				if _, err := hash.Parse(b); err == nil {
					n++
				}
			}
		}
	}
	return n
}
