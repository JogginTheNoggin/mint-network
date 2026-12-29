package node

import (
	"errors"
	"path/filepath"
	"sort"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
)

// BatchLayersFileName is the file in a node's directory that keeps the
// batch layers counted on the batch versions of its explicit series, so a
// restart selects the same chain (D270). It is a log (package store): a
// layer counted is appended as one record, series id ∥ level ∥ target ∥
// nonce, rather than versions.json being written again with every layer
// (ORANGE-069 P3, D272). It is written again, with only the layers the
// versions still hold, once more than half of it is layers of versions
// pruned since (and at least CompactBatchLayersMin of them).
//
// Each record is checked again on start as any batch layer is (strength,
// a batch held), so a damaged or edited file costs only layers. The log
// is not synced after each record: a layer lost in a power cut is only
// not counted, and fetched again from peers (C7).
const BatchLayersFileName = "batchlayers.log"

// CompactBatchLayersMin is the fewest dead records that make the batch
// layer log be written again.
var CompactBatchLayersMin = 1024

const batchLayerRecordSize = hash.Size + layer.LeveledSize

// batchLayers is the node's batch layer log.
type batchLayers struct {
	mu   sync.Mutex
	log  *store.Log
	live int // records of layers the versions hold
	dead int // records of layers not counted, or of versions pruned since
	// series are those with records in the log, to write again.
	series map[hash.Hash]bool
}

func (n *Node) batchLayersPath() string { return filepath.Join(n.dir, BatchLayersFileName) }

func encodeBatchLayer(id hash.Hash, l layer.Leveled) []byte {
	w := encoding.NewWriter(batchLayerRecordSize)
	w.Raw(id[:])
	l.EncodeTo(w)
	return w.Bytes()
}

func decodeBatchLayer(b []byte) (hash.Hash, layer.Leveled, error) {
	var id hash.Hash
	r := encoding.NewReader(b)
	r.Into(id[:])
	l := layer.DecodeLeveledFrom(r)
	return id, l, r.Finish()
}

// openBatchLayers opens the batch layer log and counts each of its layers
// again in its series' batch versions; a record that does not decode, or
// whose layer does not count, is dead.
func (n *Node) openBatchLayers() {
	bl := &n.bl
	bl.mu.Lock()
	defer bl.mu.Unlock()
	bl.series = map[hash.Hash]bool{}
	lg, op, err := store.OpenFunc(n.batchLayersPath(), store.Options{NoSync: true}, func(_ *store.Log, rec store.Record, _ store.Loc) error {
		if rec.Kind == store.KindLayer {
			if id, l, err := decodeBatchLayer(rec.Data); err == nil && l.Level == layer.LevelBatch {
				if hd, ok := n.eng.Versions(id); ok {
					if counted, _, err := hd.AddBatchLayer(l); err == nil && counted {
						bl.live++
						bl.series[id] = true
						return nil
					}
				}
			}
		}
		bl.dead++
		return nil
	})
	if err != nil {
		n.logger().Warn(BatchLayersFileName+" not opened; batch layers are not kept", "err", err)
		return
	}
	if op.Cut > 0 {
		n.logger().Warn(BatchLayersFileName+": a damaged end was cut", "bytes", op.Cut)
	}
	bl.log = lg
	n.compactBatchLayersLocked()
}

// keepBatchLayer appends batch layer l of series id, just counted.
func (n *Node) keepBatchLayer(id hash.Hash, l layer.Leveled) {
	bl := &n.bl
	bl.mu.Lock()
	defer bl.mu.Unlock()
	if bl.log == nil {
		return
	}
	if err := bl.log.Append(store.Record{Kind: store.KindLayer, Data: encodeBatchLayer(id, l)}); err != nil {
		n.logger().Warn("batch layer not kept in "+BatchLayersFileName, "series", id.Short(), "err", err)
		return
	}
	bl.live++
	bl.series[id] = true
}

// batchLayersPruned counts the layers of versions a Prune dropped as dead,
// and writes the log again when they are more than half of it.
func (n *Node) batchLayersPruned(dropped int) {
	if dropped == 0 {
		return
	}
	bl := &n.bl
	bl.mu.Lock()
	defer bl.mu.Unlock()
	if dropped > bl.live {
		dropped = bl.live
	}
	bl.live -= dropped
	bl.dead += dropped
	n.compactBatchLayersLocked()
}

// compactBatchLayersLocked writes the log again with the layers the
// versions hold, when enough of it is dead. The caller holds bl.mu.
func (n *Node) compactBatchLayersLocked() {
	bl := &n.bl
	if bl.log == nil || bl.dead < CompactBatchLayersMin || bl.dead <= bl.live {
		return
	}
	ids := make([]hash.Hash, 0, len(bl.series))
	for id := range bl.series {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
	// The layers are listed, and each record encoded as it is written
	// (RewriteFunc), not all held as records at once (ORANGE-070 P2).
	type kept struct {
		id hash.Hash
		ls []layer.Leveled
	}
	var all []kept
	total := 0
	series := map[hash.Hash]bool{}
	for _, id := range ids {
		hd, ok := n.eng.Versions(id)
		if !ok {
			continue
		}
		if ls := hd.BatchLayers(); len(ls) > 0 {
			all = append(all, kept{id, ls})
			total += len(ls)
			series[id] = true
		}
	}
	si, li := 0, 0
	_, err := bl.log.RewriteFunc(total, func(int) (store.Record, error) {
		for li >= len(all[si].ls) {
			si, li = si+1, 0
		}
		rec := store.Record{Kind: store.KindLayer, Data: encodeBatchLayer(all[si].id, all[si].ls[li])}
		li++
		return rec, nil
	})
	if err != nil {
		n.logger().Warn(BatchLayersFileName+" not written again", "err", err)
		return
	}
	bl.live, bl.dead, bl.series = total, 0, series
}

// closeBatchLayers closes the batch layer log.
func (n *Node) closeBatchLayers() error {
	bl := &n.bl
	bl.mu.Lock()
	defer bl.mu.Unlock()
	if bl.log == nil {
		return nil
	}
	err := bl.log.Close()
	bl.log = nil
	if errors.Is(err, store.ErrFailed) {
		return nil // logged when it failed
	}
	return err
}
