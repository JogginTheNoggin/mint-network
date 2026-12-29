package p2p

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
)

// The parts directory and its disk reserve, for credit items too large
// for one frame (creditpart.go). Moved here from the pool-wide chase when
// that path was removed (CO-02, C49 terms 2 and 6); the rules are
// unchanged (RED-022, D123, D124; RED-197).

// WaitDisk names the wait for disk space for an item sent in parts: poon
// doctor and the metrics show it, so a heavier history waiting on disk
// does not look like a healthy node (Black's RED-022 condition, D124).
// Since CO-02 it is read from DiskWaitSince, the credit path's wait (C49
// term 6), not from a chase group.
const WaitDisk = "waiting for disk space for a large entry"

// partsDir is where large entries' parts go.
func (h *Host) partsDir() string {
	if h.cfg.PartsDir != "" {
		return h.cfg.PartsDir
	}
	return os.TempDir()
}

// errPartsSpace ends a slice when the parts' disk is down to its reserve;
// st keeps the parts, and a later slice goes on once there is room.
var errPartsSpace = errors.New("the disk for large entries is down to its reserve")

// diskFn is statDisk, a seam for tests; atomic, as a test may put it back
// while a host's loops still read it.
var diskFn atomic.Pointer[func(dir string) (free, total uint64, err error)]

// diskSpace reads the free and total bytes of dir's disk.
func diskSpace(dir string) (free, total uint64, err error) {
	if f := diskFn.Load(); f != nil {
		return (*f)(dir)
	}
	return statDisk(dir)
}

// partsRoom reports whether the disk of the parts directory has room for
// n more bytes above its reserve: the larger of Config.PartsReserve and
// 2% of the disk, so a sender's claim never takes the room the store
// needs. When the space cannot be read, it has room (RED-022, D123).
func (h *Host) partsRoom(f *os.File, n uint64) bool {
	free, total, err := diskSpace(filepath.Dir(f.Name()))
	if err != nil {
		return true
	}
	reserve := max(h.cfg.PartsReserve, total/50)
	return free >= reserve && free-reserve >= n
}
