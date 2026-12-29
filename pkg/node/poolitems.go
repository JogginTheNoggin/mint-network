package node

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
)

// Step 5b (D274, Black's C14 and G12.1): the pool items a batch version
// holds, its credit entries, pool entries and leveled layers, are kept in
// a log of that version's own, versions/SERIES/BATCH.log, appended in the
// order they were taken. On start, after the releases and batch layers
// and before the versions select (reselect), each held version's log is
// taken in again through the same checks, parents' versions first, so a
// restart weighs the pools as the process before it did, and a switch the
// pools decided is not undone by the reload it needs.
//
// An item is written when the version takes it in (held, not known
// before). The log syncs before a switch writes node.json, so the reload
// that runs the new chain has the items that selected it; between
// switches an item lost in a power cut is only not held, and fetched
// again (C7). A version a Prune drops loses its log with it: it is
// fetched again when stated heavier (SB 8.3).
//
// A log keeps no more than its version's pools hold (RED-173, D275).
// Whenever the pools are pruned, after Holder.Prune, when a credit entry
// reports PruneDue (the pending set turned away more than MaxPending since
// the last Prune) and after a start takes the log in again, the logs that
// may hold records the pools let go are written again with only what the
// pools still hold, streamed from the old file. A credit entry the
// pending set turned away is still written when taken: a pool entry
// naming it may follow, and must find it after a restart. So the log is
// bounded as the pools are, and an entry sent again after a Prune is
// written again only until the next one. A log of a version not held on
// start is removed with the version's other state.

// Since S9-25 (C46.4, D448) an implied series, one version of each batch
// with its credit pools in the engine (D254) and no batch versions, keeps
// its pool items the same way: one log, versions/SERIES/credit-pools.log,
// in the same record format, written when the engine's credit pools take
// an item in, taken in again through the engine's full checks after the
// follow rules are applied on start, and written again when those pools
// are pruned. Inside this file such a log has the zero batch as its key
// (impliedBatch).

// PoolItemsDirName is the directory, in the node's data directory, of the
// batch versions' pool item logs.
const PoolItemsDirName = "versions"

// ImpliedPoolItemsName is the file name of an implied series' pool item
// log in its series directory (D448).
const ImpliedPoolItemsName = "credit-pools.log"

// impliedBatch is the key of an implied series' pool item log: no batch
// id is ever zero.
var impliedBatch hash.Hash

// poolItems are the open pool item logs.
type poolItems struct {
	mu   sync.Mutex
	logs map[poolItemsKey]*poolItemsLog
}

type poolItemsKey struct{ series, batch hash.Hash }

type poolItemsLog struct {
	log    *store.Log
	ticket uint64 // the last append, for Durable
}

// poolItemsKept reports whether kept record rec is still held by pools
// cp of a version of a series whose hash is h (RED-173): a credit entry
// or pool entry its pool holds, or a layer on a target the pools hold.
func poolItemsKept(cp *creditpool.Series, h hash.Func, rec store.Record) bool {
	switch rec.Kind {
	case store.KindCreditEntry, store.KindCreditEntryAt:
		data, _ := creditData(rec)
		e, err := credit.Decode(data)
		if err != nil {
			return false
		}
		k, ok := cp.PoolIndex(e.Pool)
		return ok && cp.HoldsCredit(k, credit.HashOf(h, e.Pool, e.Serial, e.Previous, e.TIDs(h), e.Nonce))
	case store.KindPoolEntry:
		e, err := poolentry.Decode(rec.Data)
		if err != nil {
			return false
		}
		k, ok := cp.PoolIndex(e.Pool)
		return ok && cp.HoldsPool(k, e.Hash(h))
	case store.KindLeveled:
		if len(rec.Data) != hash.Size+layer.LeveledSize {
			return false
		}
		rd := encoding.NewReader(rec.Data[hash.Size:])
		l := layer.DecodeLeveledFrom(rd)
		return rd.Finish() == nil && cp.Tally().Holders(l.Level, l.Target) > 0
	}
	return false
}

// compactPoolItems writes the logs of series id's versions named again
// (every open one when batches is nil) with only the records their pools
// still hold, when any is no longer held. The old file is read twice,
// once to find the records kept and once, record by record, to write
// them (store.RewriteFunc), so it is never all in memory.
func (n *Node) compactPoolItems(id hash.Hash, hd *seriesver.Holder, batches []hash.Hash) {
	s, ok := n.eng.Series(id)
	if !ok {
		return
	}
	h := s.Hash()
	pi := &n.items
	pi.mu.Lock()
	defer pi.mu.Unlock()
	if batches == nil {
		for k := range pi.logs {
			if k.series == id {
				batches = append(batches, k.batch)
			}
		}
	}
	for _, b := range batches {
		k := poolItemsKey{id, b}
		l := pi.logs[k]
		cp, held := n.itemPools(id, hd, b)
		if l == nil || !held {
			continue
		}
		path := l.log.Path()
		if err := l.log.Close(); err != nil {
			n.logger().Warn("pool items of a batch version not written again", "series", id.Short(), "batch", b.Short(), "err", err)
		}
		delete(pi.logs, k)
		var keep []store.Loc
		total := 0
		lg, _, err := store.OpenFunc(path, store.Options{}, func(_ *store.Log, rec store.Record, loc store.Loc) error {
			total++
			if poolItemsKept(cp, h, rec) {
				keep = append(keep, loc)
			}
			return nil
		})
		if err != nil {
			n.logger().Warn("pool items of a batch version not written again", "series", id.Short(), "batch", b.Short(), "err", err)
			continue
		}
		pi.logs[k] = &poolItemsLog{log: lg}
		if len(keep) == total {
			continue
		}
		if _, err := lg.RewriteFunc(len(keep), func(i int) (store.Record, error) { return lg.ReadAt(keep[i]) }); err != nil {
			n.logger().Warn("pool items of a batch version not written again", "series", id.Short(), "batch", b.Short(), "err", err)
			continue
		}
		n.logger().Debug("pool items of a batch version written again", "series", id.Short(), "batch", b.Short(), "kept", len(keep), "dropped", total-len(keep))
	}
}

// itemPools returns the credit pools that a pool item log of series id
// keeps items for: batch version b's in hd, or, for the implied batch key,
// the engine's credit pools of an implied series.
func (n *Node) itemPools(id hash.Hash, hd *seriesver.Holder, b hash.Hash) (*creditpool.Series, bool) {
	if b == impliedBatch {
		return n.eng.CreditPools(id)
	}
	if hd == nil {
		return nil, false
	}
	return hd.Pools(b)
}

// prunedPools reports whether pr dropped anything.
func prunedPools(pr creditpool.Pruned) bool {
	return pr.PoolEntries+pr.CreditEntries+pr.Pending > 0
}

// prunePoolsDue prunes, and writes the log of, each version a result says
// has pools due a Prune (RED-173): the pending set turned away more than
// MaxPending credit entries since the last one.
func (n *Node) prunePoolsDue(id hash.Hash, rs []seriesver.Result) {
	hd, ok := n.eng.Versions(id)
	if !ok {
		// An implied series: its one set of credit pools (D448).
		cp, ok := n.eng.CreditPools(id)
		if !ok {
			return
		}
		for _, r := range rs {
			if r.Pool.PruneDue {
				if prunedPools(cp.Prune()) {
					n.compactPoolItems(id, nil, []hash.Hash{impliedBatch})
				}
				return
			}
		}
		return
	}
	var due []hash.Hash
	for _, r := range rs {
		if r.Pool.PruneDue && r.Batch != (hash.Hash{}) {
			due = append(due, r.Batch)
		}
	}
	for _, b := range due {
		if pr, ok := hd.PrunePools(b); ok && prunedPools(pr) {
			n.compactPoolItems(id, hd, []hash.Hash{b})
		}
	}
}

func (n *Node) poolItemsPath(id, batch hash.Hash) string {
	if batch == impliedBatch {
		return filepath.Join(n.dir, PoolItemsDirName, id.String(), ImpliedPoolItemsName)
	}
	return filepath.Join(n.dir, PoolItemsDirName, id.String(), batch.String()+".log")
}

// keepPoolItem appends one item taken into batch version batch of series
// id.
func (n *Node) keepPoolItem(id, batch hash.Hash, rec store.Record) {
	pi := &n.items
	pi.mu.Lock()
	defer pi.mu.Unlock()
	k := poolItemsKey{id, batch}
	l := pi.logs[k]
	if l == nil {
		lg, _, err := store.OpenFunc(n.poolItemsPath(id, batch), store.Options{}, func(*store.Log, store.Record, store.Loc) error { return nil })
		if err != nil {
			n.logger().Warn("pool items of a batch version not kept", "series", id.Short(), "batch", batch.Short(), "err", err)
			return
		}
		if pi.logs == nil {
			pi.logs = map[poolItemsKey]*poolItemsLog{}
		}
		l = &poolItemsLog{log: lg}
		pi.logs[k] = l
	}
	t, err := l.log.AppendLater(rec)
	if err != nil {
		n.logger().Warn("pool item of a batch version not kept", "series", id.Short(), "batch", batch.Short(), "err", err)
		return
	}
	l.ticket = t
}

// syncPoolItems waits until every pool item kept for series id is on
// disk, before a switch writes node.json.
func (n *Node) syncPoolItems(id hash.Hash) error {
	pi := &n.items
	pi.mu.Lock()
	defer pi.mu.Unlock()
	var errs []error
	for k, l := range pi.logs {
		if k.series == id {
			errs = append(errs, l.log.Durable(l.ticket))
		}
	}
	return errors.Join(errs...)
}

// dropPoolItems closes and removes the logs of batch versions a Prune
// dropped.
func (n *Node) dropPoolItems(id hash.Hash, batches []hash.Hash) {
	pi := &n.items
	pi.mu.Lock()
	defer pi.mu.Unlock()
	for _, b := range batches {
		k := poolItemsKey{id, b}
		if l := pi.logs[k]; l != nil {
			l.log.Close()
			delete(pi.logs, k)
		}
		if err := os.Remove(n.poolItemsPath(id, b)); err != nil && !errors.Is(err, os.ErrNotExist) {
			n.logger().Warn("pool items of a dropped batch version not removed", "series", id.Short(), "batch", b.Short(), "err", err)
		}
	}
}

// closePoolItems closes the pool item logs.
func (n *Node) closePoolItems() error {
	pi := &n.items
	pi.mu.Lock()
	defer pi.mu.Unlock()
	var errs []error
	for k, l := range pi.logs {
		errs = append(errs, l.log.Close())
		delete(pi.logs, k)
	}
	return errors.Join(errs...)
}

// keepResults writes the items the versions took in: an item is kept when
// it went to a version (Batch set), or to an implied series' credit pools
// (D448), is not Unknown, and was taken (not known before, deferred or
// missing data).
func (n *Node) keepResults(id hash.Hash, rs []seriesver.Result, recs []store.Record, err error) {
	if err != nil && len(rs) == 0 {
		return
	}
	implied := false
	if _, ok := n.eng.Versions(id); !ok {
		_, implied = n.eng.CreditPools(id)
	}
	for i, r := range rs {
		if i >= len(recs) || r.Unknown || r.Pool.Known || r.Pool.Deferred || r.Pool.Missing {
			continue
		}
		switch {
		case r.Batch != impliedBatch:
			n.keepPoolItem(id, r.Batch, recs[i])
		case implied:
			n.keepPoolItem(id, impliedBatch, recs[i])
		}
	}
}

// loadImpliedPoolItems takes in again the pool items kept for implied
// series id (D448), each through the engine's full checks as on arrival
// (C46.4), after the follow rules, so an item of a pool no longer followed
// is left out. The pools are then pruned and the log written again when
// any of it is no longer held, as loadPoolItems does for a version.
func (n *Node) loadImpliedPoolItems(id hash.Hash) {
	cp, ok := n.eng.CreditPools(id)
	if !ok {
		return
	}
	path := n.poolItemsPath(id, impliedBatch)
	if _, err := os.Stat(path); err != nil {
		return
	}
	taken, left := 0, 0
	lg, op, err := store.OpenFunc(path, store.Options{}, func(_ *store.Log, rec store.Record, _ store.Loc) error {
		if n.takeImpliedItem(id, rec) {
			taken++
		} else {
			left++
		}
		return nil
	})
	if err != nil {
		n.logger().Warn("pool items of an implied series not taken in", "series", id.Short(), "err", err)
		return
	}
	if op.Cut > 0 || left > 0 {
		n.logger().Warn("pool items of an implied series left out on start", "series", id.Short(), "taken", taken, "left_out", left, "cut_bytes", op.Cut)
	}
	n.items.mu.Lock()
	if n.items.logs == nil {
		n.items.logs = map[poolItemsKey]*poolItemsLog{}
	}
	n.items.logs[poolItemsKey{id, impliedBatch}] = &poolItemsLog{log: lg}
	n.items.mu.Unlock()
	if prunedPools(cp.Prune()) || left > 0 {
		n.compactPoolItems(id, nil, []hash.Hash{impliedBatch})
	}
}

// takeImpliedItem takes one kept record of implied series id in again
// through the engine (Engine.AddCreditEntry, AddPoolPage, AddLayer: the
// same checks as an item from a peer, and the same pending-set recheck),
// and reports whether it was taken.
func (n *Node) takeImpliedItem(id hash.Hash, rec store.Record) bool {
	var local creditpool.Sender
	taken := func(r seriesver.Result, err error) bool {
		return err == nil && !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
	}
	switch rec.Kind {
	case store.KindCreditEntry, store.KindCreditEntryAt:
		data, at := creditData(rec)
		e, err := credit.Decode(data)
		if err != nil {
			return false
		}
		local.At = at
		return taken(n.eng.AddCreditEntry(id, e, local))
	case store.KindPoolEntry:
		e, err := poolentry.Decode(rec.Data)
		if err != nil {
			return false
		}
		rs, err := n.eng.AddPoolPage(id, []*poolentry.Entry{e}, local)
		return len(rs) == 1 && taken(rs[0], err)
	case store.KindLeveled:
		if len(rec.Data) != hash.Size+layer.LeveledSize {
			return false
		}
		var pid hash.Hash
		rd := encoding.NewReader(rec.Data)
		rd.Into(pid[:])
		l := layer.DecodeLeveledFrom(rd)
		if rd.Finish() != nil {
			return false
		}
		_, counted, err := n.eng.AddLayer(id, pid, l)
		return err == nil && counted
	}
	return false
}

// loadPoolItems takes in again the pool items kept for each version of
// series id's batch versions, oldest version first. Each version's pools
// are then pruned, so what the log brought back is bounded as on arrival,
// and the log is written again when any of it is no longer held. The log
// of a version not held is removed (RED-173): the version is fetched
// again with its pools when stated heavier (SB 8.3).
func (n *Node) loadPoolItems(id hash.Hash, hd *seriesver.Holder) {
	var local creditpool.Sender
	held := hd.Held()
	n.removeUnheldPoolItems(id, held)
	for _, b := range held {
		path := n.poolItemsPath(id, b)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		taken, left := 0, 0
		lg, op, err := store.OpenFunc(path, store.Options{}, func(_ *store.Log, rec store.Record, _ store.Loc) error {
			if takePoolItem(hd, rec, local) {
				taken++
			} else {
				left++
			}
			return nil
		})
		if err != nil {
			n.logger().Warn("pool items of a batch version not taken in", "series", id.Short(), "batch", b.Short(), "err", err)
			continue
		}
		if op.Cut > 0 || left > 0 {
			n.logger().Warn("pool items of a batch version left out on start", "series", id.Short(), "batch", b.Short(), "left_out", left, "cut_bytes", op.Cut)
		}
		n.items.mu.Lock()
		if n.items.logs == nil {
			n.items.logs = map[poolItemsKey]*poolItemsLog{}
		}
		n.items.logs[poolItemsKey{id, b}] = &poolItemsLog{log: lg}
		n.items.mu.Unlock()
		if pr, ok := hd.PrunePools(b); left > 0 || ok && prunedPools(pr) {
			n.compactPoolItems(id, hd, []hash.Hash{b})
		}
	}
}

// removeUnheldPoolItems removes the logs in series id's directory whose
// batch is not one of held.
func (n *Node) removeUnheldPoolItems(id hash.Hash, held []hash.Hash) {
	dir := filepath.Join(n.dir, PoolItemsDirName, id.String())
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	is := make(map[string]bool, len(held))
	for _, b := range held {
		is[b.String()+".log"] = true
	}
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".log") || is[name] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			n.logger().Warn("pool items of a batch version not held not removed", "series", id.Short(), "file", name, "err", err)
			continue
		}
		n.logger().Info("pool items of a batch version not held removed", "series", id.Short(), "file", name)
	}
}

// takePoolItem takes one kept record in again, checked as on arrival, and
// reports whether it was taken.
func takePoolItem(hd *seriesver.Holder, rec store.Record, from creditpool.Sender) bool {
	switch rec.Kind {
	case store.KindCreditEntry, store.KindCreditEntryAt:
		data, at := creditData(rec)
		e, err := credit.Decode(data)
		if err != nil {
			return false
		}
		from.At = at
		r, err := hd.AddCreditEntry(e, from)
		return err == nil && !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
	case store.KindPoolEntry:
		e, err := poolentry.Decode(rec.Data)
		if err != nil {
			return false
		}
		r, err := hd.AddPoolEntry(e, from)
		return err == nil && !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
	case store.KindLeveled:
		if len(rec.Data) != hash.Size+layer.LeveledSize {
			return false
		}
		var pid hash.Hash
		rd := encoding.NewReader(rec.Data)
		rd.Into(pid[:])
		l := layer.DecodeLeveledFrom(rd)
		if rd.Finish() != nil {
			return false
		}
		_, counted, err := hd.AddLayer(pid, l)
		return err == nil && counted
	}
	return false
}

// creditRecord is credit entry e as logged, with at, the time it arrived
// (RED-206).
func creditRecord(e *credit.Entry, at time.Time) store.Record {
	body := e.Encode()
	data := make([]byte, 8, 8+len(body))
	binary.BigEndian.PutUint64(data, uint64(at.UnixNano()))
	return store.Record{Kind: store.KindCreditEntryAt, Data: append(data, body...)}
}

// creditData returns the entry of a logged credit entry record and the
// time it arrived: zero for a record without one (KindCreditEntry, from
// before D352) or with one not after the unix epoch, which the pools read
// as now, never as past its age (C35.3).
func creditData(rec store.Record) ([]byte, time.Time) {
	if rec.Kind != store.KindCreditEntryAt {
		return rec.Data, time.Time{}
	}
	if len(rec.Data) < 8 {
		return nil, time.Time{}
	}
	ns := int64(binary.BigEndian.Uint64(rec.Data))
	if ns <= 0 {
		return rec.Data[8:], time.Time{}
	}
	return rec.Data[8:], time.Unix(0, ns)
}

func poolRecord(e *poolentry.Entry) store.Record {
	return store.Record{Kind: store.KindPoolEntry, Data: e.Encode()}
}

func leveledRecord(pid hash.Hash, l layer.Leveled) store.Record {
	w := encoding.NewWriter(hash.Size + layer.LeveledSize)
	w.Raw(pid[:])
	l.EncodeTo(w)
	return store.Record{Kind: store.KindLeveled, Data: w.Bytes()}
}
