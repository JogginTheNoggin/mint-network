package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/fsutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// VersionsFileName is the file in a node's directory that keeps the rival
// batch versions of its explicit series: the releases held off the chain
// the node runs, which node.json does not list (step 4d-3b-1, D266). A
// node takes them in again on start, each checked in full against the
// chain it names, so a damaged or edited file costs only the releases
// that no longer check.
const VersionsFileName = "versions.json"

type versionsEntry struct {
	Series   hash.Hash        `json:"series"`
	Releases []series.Release `json:"releases"`
	// Layers were the batch layers counted on the versions held (D270).
	// They are kept in batchlayers.log since D272; a file that still has
	// them is read once and they move there.
	Layers []layer.Leveled `json:"layers,omitempty"`
}

// RivalAdded is what TakeRival did with a release of another version.
type RivalAdded struct {
	// Added: the release was new and is now held, with its pools.
	Added bool
	// Known: the release was already held.
	Known bool
	// Dropped: the release is of a version a Prune dropped (RED-169). It
	// is not taken again here, nor rewarded or passed on: a peer counts it
	// as a repeat. It is taken again when it is stated heavier (SB 8.3),
	// which step 4d-3b-2 brings.
	Dropped bool
	// Switched: the versions now select the chain this release is on,
	// written to node.json; the node must be reloaded to run it (D270).
	Switched bool
	// SwitchErr: that switch could not be written; the node's own
	// failure, not the release's (RED-175, D277).
	SwitchErr error
}

// ErrRivalWaiting: a release of another version whose previous batch the
// node holds in no version yet. It is not held and not invalid; it is
// taken when it arrives again after that batch (C9.4).
var ErrRivalWaiting = errors.New("node: a release of another version whose previous batch is not held yet")

// TakeRival takes in r, a release of another version of an explicit
// chain than the one the node runs (series.ErrOtherVersion or
// series.ErrOtherChain), into the series' batch versions: it is checked
// in full against the chain it names and held with its pools, and kept in
// versions.json. A rival is never refused for being another version
// (lifting Black's C1 on the release path); the node runs the chain the
// versions select (switchVersions, after the settle time). An error is
// r's own invalidity (series.ErrRelease), ErrRivalWaiting, or the series
// having one version of each batch (series.ErrOtherVersion as before).
//
// The versions are pruned when PruneDue says so, not on each arrival, and
// a release of a version a Prune dropped is answered Dropped, not taken
// again, so rivals sent round and round are new only once (RED-169, D268).
func (n *Node) TakeRival(ctx context.Context, r series.Release) (RivalAdded, error) {
	id := r.Batch.Series
	hd, ok := n.eng.Versions(id)
	if !ok {
		return RivalAdded{}, fmt.Errorf("%w: batch %d", series.ErrOtherVersion, r.Batch.Serial)
	}
	if err := ctx.Err(); err != nil {
		return RivalAdded{}, err
	}
	n.syncVersions(id)
	if s, ok := n.eng.Series(id); ok {
		bid := r.Batch.ID(s.Hash())
		if hd.Has(bid) {
			return RivalAdded{Known: true}, nil
		}
		if hd.Dropped(bid) {
			// Sent again after a Prune dropped it: not new, so not a
			// first delivery, an announce or a write (RED-169).
			return RivalAdded{Dropped: true}, nil
		}
	}
	// Pruned by count, not on each arrival, so a rival taken stays at
	// least until PruneAfter more are taken (RED-169); the versions taken
	// since the last Prune are spared by it (C9.3).
	if hd.PruneDue() {
		n.pruneVersions(id, hd)
	}
	res, err := hd.AddRelease(r)
	switch {
	case err != nil:
		return RivalAdded{}, err
	case res.Known:
		return RivalAdded{Known: true}, nil
	case res.Missing:
		return RivalAdded{}, fmt.Errorf("%w: batch %d names %s", ErrRivalWaiting, r.Batch.Serial, r.Batch.Previous.Short())
	}
	n.versionsChanged(id)
	n.kickIndexing()
	n.emitRelease(r, true)
	// A release adds no weight, and ties keep the held chain, so a rival
	// is selected only when layers on it came first; then the node runs
	// it (D270).
	sw, serr := n.switchVersions(id)
	if serr != nil {
		n.logger().Warn("batch versions not switched; tried again on the next item or layer", "series", id.Short(), "err", serr)
	}
	return RivalAdded{Added: true, Switched: sw, SwitchErr: serr}, nil
}

// VersionsWriteDelay is how long after a new rival release the node
// writes versions.json, so the rivals a chase takes in a burst are written
// once, not once each (ORANGE-068). Close writes what is left. A rival
// lost on a crash before the write is only not held: it is taken again
// when a peer passes it on, as every peer does on connect (D266).
var VersionsWriteDelay = time.Second

// versionsChanged marks series id's rivals to be written, and starts the
// write unless one is due already.
func (n *Node) versionsChanged(id hash.Hash) {
	n.versionsMu.Lock()
	defer n.versionsMu.Unlock()
	if n.versionsDone {
		return // closed: Close wrote what it held
	}
	if n.versionsDirty == nil {
		n.versionsDirty = make(map[hash.Hash]bool)
	}
	n.versionsDirty[id] = true
	if n.versionsTimer == nil {
		n.versionsTimer = time.AfterFunc(VersionsWriteDelay, n.writeVersions)
	}
}

// writeVersions writes the rivals of every series marked since the last
// write.
func (n *Node) writeVersions() {
	n.versionsMu.Lock()
	n.versionsTimer = nil
	ids := make([]hash.Hash, 0, len(n.versionsDirty))
	for id := range n.versionsDirty {
		ids = append(ids, id)
	}
	n.versionsDirty = nil
	n.versionsMu.Unlock()
	// The write takes as long as the series' rivals and batch layers are
	// many; versionsMu, which every release and layer takes, is not held
	// meanwhile (ORANGE-069). A mark made during the write starts the
	// next one, which writes what the versions hold then.
	n.versionsFileMu.Lock()
	defer n.versionsFileMu.Unlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
	for _, id := range ids {
		if err := n.saveVersionsLocked(id); err != nil {
			n.logger().Warn("rival batch versions not written to "+VersionsFileName, "series", id.Short(), "err", err)
		}
	}
}

// closeVersions stops the timed write and writes what is marked, once.
func (n *Node) closeVersions() {
	n.versionsMu.Lock()
	if n.versionsTimer != nil {
		n.versionsTimer.Stop()
	}
	n.versionsDone = true
	n.versionsMu.Unlock()
	n.writeVersions()
}

// syncVersions brings the batch versions of series id up to the chain the
// node runs: the releases the running series took since, oldest first.
func (n *Node) syncVersions(id hash.Hash) {
	s, ok := n.eng.Series(id)
	if !ok {
		return
	}
	hd, ok := n.eng.Versions(id)
	if !ok {
		return
	}
	if id, ok := s.NewestID(); !ok || hd.Has(id) {
		// Up to date, as on every rival but the first after a release of
		// the running chain: the chain is not copied (ORANGE-068).
		return
	}
	rs := s.Releases()
	h := s.Hash()
	i := len(rs)
	for i > 0 && !hd.Has(rs[i-1].Batch.ID(h)) {
		i--
	}
	defer n.kickIndexing()
	for _, r := range rs[i:] {
		if _, err := hd.AddRelease(r); err != nil {
			n.logger().Warn("batch versions did not take a release of the running chain", "series", id.Short(), "batch", r.Batch.Serial, "err", err)
			return
		}
	}
}

func (n *Node) versionsPath() string { return filepath.Join(n.dir, VersionsFileName) }

func readVersions(path string) ([]versionsEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var es []versionsEntry
	if err := json.Unmarshal(b, &es); err != nil {
		return nil, err
	}
	return es, nil
}

// SaveVersions writes the rival releases held for series id into
// versions.json, beside those of the other series.
func (n *Node) SaveVersions(id hash.Hash) error {
	n.versionsFileMu.Lock()
	defer n.versionsFileMu.Unlock()
	return n.saveVersionsLocked(id)
}

func (n *Node) saveVersionsLocked(id hash.Hash) error {
	hd, ok := n.eng.Versions(id)
	if !ok {
		return nil
	}
	return n.writeVersionsEntry(id, hd)
}

// writeVersionsEntry writes series id's rivals into versions.json, beside
// the other series'. A "void" list an older build wrote is not read, and
// goes when the series' entry is written (RED-235, D622).
func (n *Node) writeVersionsEntry(id hash.Hash, hd *seriesver.Holder) error {
	rs := hd.RivalsOf(n.runningTip(id))
	es, err := readVersions(n.versionsPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		n.logger().Warn(VersionsFileName+" unreadable; written again", "err", err)
		es = nil
	}
	out := es[:0]
	for _, e := range es {
		if e.Series != id {
			out = append(out, e)
		}
	}
	if len(rs) > 0 {
		out = append(out, versionsEntry{Series: id, Releases: rs})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Series.Compare(out[j].Series) < 0 })
	if len(out) == 0 {
		if err := os.Remove(n.versionsPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(n.versionsPath(), append(b, '\n'), 0o600)
}

// loadVersions takes in the rival releases versions.json keeps, each
// checked in full by the series' batch versions; one that no longer
// checks, or whose series the node no longer runs, is left out.
func (n *Node) loadVersions() {
	es, err := readVersions(n.versionsPath())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			n.logger().Warn(VersionsFileName+" unreadable; rival versions not taken in", "err", err)
		}
		es = nil
	}
	for _, e := range es {
		hd, ok := n.eng.Versions(e.Series)
		if !ok {
			continue
		}
		for _, r := range e.Releases {
			if r.Batch.Series != e.Series {
				continue
			}
			if res, err := hd.AddRelease(r); err != nil || res.Missing {
				n.logger().Warn("rival release in "+VersionsFileName+" not taken in", "series", e.Series.Short(), "batch", r.Batch.Serial, "err", err)
			}
		}
	}
	// The batch layers, each checked again (strength, target held) as any
	// layer is; one that does not count is left out (D270, D272).
	n.openBatchLayers()
	for _, e := range es {
		hd, ok := n.eng.Versions(e.Series)
		if !ok {
			continue
		}
		// Layers an older versions.json kept move to the log; one the log
		// has counted already is not counted again.
		moved := false
		for _, l := range e.Layers {
			if counted, _, err := hd.AddBatchLayer(l); err == nil && counted {
				n.keepBatchLayer(e.Series, l)
				moved = true
			}
		}
		if moved {
			if err := n.SaveVersions(e.Series); err != nil {
				n.logger().Warn(VersionsFileName+" not written after its layers moved to "+BatchLayersFileName, "err", err)
			}
		}
	}
}

// pruneVersions prunes series id's versions hd, and drops what the
// dropped versions held.
func (n *Node) pruneVersions(id hash.Hash, hd *seriesver.Holder) seriesver.Pruned {
	pr := hd.Prune()
	n.batchLayersPruned(pr.Layers)
	n.dropPoolItems(id, pr.Dropped)
	// The kept versions' logs hold only what their pools still do
	// (RED-173, D275).
	if prunedPools(pr.Pools) {
		n.compactPoolItems(id, hd, nil)
	}
	return pr
}

// PruneRetaken judges the versions ids of series id, taken again on a
// peer's stated weight, once they have had their time to gain weight
// here: each held one is aged and judged by Prune's keep rules
// (Holder.PruneSome), so it is dropped again unless the weight this node
// holds keeps it, as any version is (RED-194, D332). A version heavier
// after its fork than the selected chain, or among the KeepVersions
// heaviest, stays. Only ids are judged and no new Prune count starts, so
// versions taken just before keep their grace; full Prunes stay where
// they were, at PruneDue (C23). It returns the versions dropped; none
// when no version of ids is held.
func (n *Node) PruneRetaken(id hash.Hash, ids []hash.Hash) []hash.Hash {
	hd, ok := n.eng.Versions(id)
	if !ok || hd.Age(ids) == 0 {
		return nil
	}
	pr := hd.PruneSome(ids)
	if len(pr.Dropped) == 0 {
		return nil
	}
	n.batchLayersPruned(pr.Layers)
	n.dropPoolItems(id, pr.Dropped)
	n.versionsChanged(id)
	return pr.Dropped
}
