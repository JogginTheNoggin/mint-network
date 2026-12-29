// Package node is a full node with a data directory: the engine, the node
// policy that configures it, and the logs of the credit path.
//
// Opening a node reads its node policy, makes the accepted series known,
// applies what it follows, and reads back the credit path's logs (the
// batch versions, their pool items, the batch layers and the pending
// transactions) through the engine, so everything on disk is checked
// again. Every item the engine then keeps is appended to its log before
// the call returns.
//
// Data directory layout:
//
//	node.json                      the node policy
//	LOCK                           held while a node runs
//	versions.json, batchlayers.log the batch versions and their layers
//	poolitems/                     each batch version's pool items
//	creditpending.log              the pending transactions
//	rpc.token, rpc.addr            written by the RPC server (package rpc)
//
// Since CO-12d (D621) there are no pool logs: a pools directory an older
// build left is not read.
//
// A Node is safe for concurrent use. Calls that change state are
// serialized, so each store is in the order the engine accepted items.
package node

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/logging"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// ErrClosed is returned by calls on a closed node.
var ErrClosed = errors.New("node: closed")

// Options are settings that are not node policy.
type Options struct {
	// Log receives progress and warnings. Nil discards them.
	Log io.Writer
	// reopened: Open runs again after a switch of batch versions (D270).
	reopened bool
	// LogLevel and LogFormat override the node policy's log section for
	// this run ("" keeps the policy's; package logging).
	LogLevel, LogFormat string
	// Logger, if set, is used as it is instead of one made from Log.
	Logger *slog.Logger
	// SwitchSettle is how long the node waits, once its batch versions
	// select another chain, before it switches to the chain selected then
	// (RED-174, D277). 0: it switches at once, as a library caller or a
	// test wants; the daemon passes DefaultSwitchSettle. Held at most
	// MaxSwitchSettle. It only delays: the heavier chain is run when it
	// ends.
	SwitchSettle time.Duration
}

// settleTime is the settle time a node opened with opt's SwitchSettle
// uses: none when the caller asked for none (a library caller or test),
// else node.json's switch_settle_seconds, its default being
// DefaultSwitchSettle (D280); held at most MaxSwitchSettle.
func settleTime(opt time.Duration, pol nodepolicy.Policy) time.Duration {
	if opt <= 0 {
		return 0
	}
	if pol.SwitchSettleSeconds != 0 {
		opt = time.Duration(nodepolicy.BoundSwitchSettle.Or(pol.SwitchSettleSeconds)) * time.Second
	}
	return min(opt, MaxSwitchSettle)
}

// The default and bound of Options.SwitchSettle.
const (
	DefaultSwitchSettle = 10 * time.Second
	MaxSwitchSettle     = 10 * time.Minute
)

// Node is a running full node.
type Node struct {
	mu  sync.Mutex
	dir string
	pol nodepolicy.Policy
	// run is pol with the limits applied in place since Open (D168),
	// guarded by mu.
	run nodepolicy.Policy
	// policyMu: PolicyMu.
	policyMu sync.Mutex
	// versionsFileMu serialises the writes of versions.json (D266).
	// versionsMu guards the timed write: the series marked since the last
	// one, its timer, and whether Close has written (ORANGE-068), and the
	// series switching; it is never held across a write (ORANGE-069).
	versionsFileMu sync.Mutex
	versionsMu     sync.Mutex
	versionsDirty  map[hash.Hash]bool
	versionsTimer  *time.Timer
	versionsDone   bool
	// switched are the series switching to another chain of batch
	// versions until the reload (D270).
	switched map[hash.Hash]bool
	// switchedTo is the tip each switch wrote into node.json (RED-171).
	switchedTo map[hash.Hash]hash.Hash
	// settle is Options.SwitchSettle; settling are the series in their
	// settle time, settleDone is set by Close, settleWG waits for a
	// switch at the end of one, and switchHook is told of it (RED-174,
	// D277). All but settle and settleWG are guarded by versionsMu.
	settle     time.Duration
	settling   map[hash.Hash]*settleState
	settleDone bool
	settleWG   sync.WaitGroup
	switchHook func()
	// switchRetry are the series whose switch failed to be written
	// (RED-175), guarded by versionsMu.
	switchRetry map[hash.Hash]bool
	// items are the batch versions' pool item logs (D274).
	items poolItems
	// The pool ids of every held batch version are worked out in the
	// background, a bounded step at a time (RED-172, D273): indexKick
	// wakes the worker, indexStop stops it and indexDone is closed when
	// it has stopped. verIDs are the series with batch versions.
	indexKick chan struct{}
	indexStop chan struct{}
	indexDone chan struct{}
	verIDs    []hash.Hash
	// agingStop and agingDone stop the pending age timer (RED-206).
	agingStop, agingDone chan struct{}
	agingOnce            sync.Once
	// bl is the batch layer log (D272).
	bl batchLayers
	// cpend is the credit-only pending log (D405).
	cpend creditPending
	// reopen: configure switched a series, so Open opens again (D270).
	reopen bool
	eng    *engine.Engine
	log    *slog.Logger // the node's logger; Logger gives it to p2p and rpc
	unlock func()
	closed bool
	files  nodepolicy.FileLimit
	// skipped says which batches named by number the node does not
	// follow now, as they hold more pools than the follow list still
	// holds (RED-205, RED-217); noteBatchesNotFollowed sets it from the
	// engine whenever it is read, so a batch dropped or followed again
	// after a switch at runtime shows without a restart (RED-218, D435).
	// skippedMu guards it and skippedSeen.
	skippedMu sync.Mutex
	skipped   []string
	// skippedSeen holds the batches skipped has named, by series, batch
	// and pools, so each is logged once (RED-217).
	skippedSeen map[string]bool

	observers []func(Event)
	// creditObservers get the credit-path items the node builds (S8-02).
	creditObservers []func(CreditItem)
	// poolObservers get each credit-path item the node takes in, from
	// any sender, and each history or batch switch (S8-11).
	poolObservers []func(PoolEvent)
	// batchLayerObservers get each batch layer the node counts, from any
	// sender (S9-26).
	batchLayerObservers []func(hash.Hash, layer.Leveled)
}

// Open opens the node in dir. The directory must hold a node.json.
func Open(dir string, opt Options) (*Node, error) {
	pol, err := nodepolicy.Load(filepath.Join(dir, nodepolicy.FileName))
	if err != nil {
		return nil, err
	}
	lg := opt.Logger
	if lg == nil {
		level, format := pol.LogSettings()
		if opt.LogLevel != "" {
			level = opt.LogLevel
		}
		if opt.LogFormat != "" {
			format = opt.LogFormat
		}
		if lg, err = logging.New(opt.Log, level, format); err != nil {
			return nil, err
		}
	}
	for _, n := range pol.Lowered {
		lg.With(logging.Component, "node").Warn("policy value lowered", "file", nodepolicy.FileName, "note", n.String())
	}
	oldKept, kept := nodepolicy.Retired(pol.UnknownSettings())
	oldDropped, dropped := nodepolicy.Retired(pol.UnknownDropped())
	if old := append(oldKept, oldDropped...); len(old) > 0 {
		// Names a rename retired (D233), with no migration: not used,
		// and named as old rather than as written by a later release
		// (RED-151).
		lg.With(logging.Component, "node").Warn("node.json holds old names from before the renames; they are not used: write the new names", "file", nodepolicy.FileName, "count", len(old), "settings", nodepolicy.NameSome(old, 10))
	}
	if len(kept) > 0 {
		// Another release wrote them; they are kept on every save (W-1).
		lg.With(logging.Component, "node").Warn("node.json holds settings this release does not know; they are kept but not used", "file", nodepolicy.FileName, "count", len(kept), "settings", nodepolicy.NameSome(kept, 10))
	}
	if len(dropped) > 0 {
		// Inside a list entry or a map, Save cannot keep them (GREEN-057).
		lg.With(logging.Component, "node").Warn("node.json holds settings this release does not know inside list entries or over the keeping limits; the next save of node.json drops them", "file", nodepolicy.FileName, "count", len(dropped), "settings", nodepolicy.NameSome(dropped, 10))
	}
	for _, n := range pol.BuildNotes() {
		// A hand-written build section this release takes but does not
		// use as written (W-65, W-66): the rule it builds by is named.
		lg.With(logging.Component, "node").Warn("node.json's build section", "file", nodepolicy.FileName, "note", n, "rivals", string(pol.Build.Rule()), "default", string(creditpool.RuleTransactions))
	}
	if r := pol.RefusedJobs(); len(r) > 0 {
		// A grind job with a key or level this release does not know is
		// refused alone and kept byte for byte on every save (W-64, W-72).
		lg.With(logging.Component, "node").Warn("node.json holds grind jobs this release refuses; the other jobs start, and the refused ones are kept as written", "file", nodepolicy.FileName, "count", len(r), "jobs", strings.Join(r, "; "))
	}
	if f := pol.FoldedSettings(); len(f) > 0 {
		// Read as the setting they fold to; saved under its name (RED-093).
		lg.With(logging.Component, "node").Warn("node.json spells settings in another letter case; they are used as those settings and the next save writes their own names", "file", nodepolicy.FileName, "count", len(f), "settings", nodepolicy.NameSome(f, 10))
	}
	unlock, err := nodepolicy.Lock(dir)
	if err != nil {
		return nil, err
	}
	n := &Node{
		dir: dir, pol: pol, run: pol, log: lg, unlock: unlock,
		settle: settleTime(opt.SwitchSettle, pol),
	}
	n.eng = engine.New(pol.EngineConfig(versionsConfig))
	if err := n.configure(); err != nil {
		n.closeBatchLayers()
		n.closePoolItems()
		unlock()
		return nil, err
	}
	if n.reopen {
		n.closeBatchLayers()
		n.closePoolItems()
		unlock()
		if opt.reopened {
			return nil, fmt.Errorf("node: batch versions switched chains twice on one start")
		}
		opt.reopened = true
		return Open(dir, opt)
	}
	n.openCreditPending()
	n.startIndexing()
	n.startAging()
	// The batch versions' pool item logs are open, one a batch version:
	// say so before the file limit runs out (ORANGE-037, ORANGE-071 P3,
	// D276).
	n.items.mu.Lock()
	itemLogs := len(n.items.logs)
	n.items.mu.Unlock()
	n.files = nodepolicy.CheckFileLimit(uint64(itemLogs))
	if n.files.Low {
		n.logger().Warn("open file limit may be too low", "limit", n.files.Soft, "need", n.files.Need,
			"note", n.files.String()+"; raise it (ulimit -n, or LimitNOFILE= in a systemd unit) or follow fewer pools")
	}
	// An older build's pool logs are neither read nor changed: say they
	// are there, so the owner can remove them (W-79, D622).
	if b, ok := OldPools(dir); ok {
		n.logger().Warn(OldPoolsDirName+"/ holds an older build's pool logs, not read since CO-12d; remove it to free the space",
			"dir", filepath.Join(dir, OldPoolsDirName), "bytes", b)
	}
	return n, nil
}

// versionsConfig is the batch versions' configuration, their defaults
// (seriesver.Config) until node policy names them; a test sets it.
var versionsConfig seriesver.Config

// Logger returns the node's logger. Packages that serve the node (p2p,
// rpc, daemon) log through it, each under its own component.
func (n *Node) Logger() *slog.Logger { return n.log }

func (n *Node) logger() *slog.Logger { return n.log.With(logging.Component, "node") }

// configure makes accepted series known and applies the follow rules.
func (n *Node) configure() error {
	accepted, refused := n.pol.Accepted()
	for _, r := range refused {
		n.logger().Warn("series not accepted", "index", r.Index, "err", r.Reason)
	}
	// The releases just checked, kept for the next process (RED-075).
	nodepolicy.SaveChecked(n.dir, n.pol)
	byIssuer := map[hash.Hash][]hash.Hash{}
	for _, a := range accepted {
		if a.ReleaseErr != nil {
			n.logger().Warn("release in node.json not used; the series is followed with the parts proven without it (give it a valid one with poon batch add)", "series", a.Series.ID().Short(), "err", a.ReleaseErr)
		}
		n.eng.AddSeries(a.Series)
		if a.Issuer != nil {
			byIssuer[*a.Issuer] = append(byIssuer[*a.Issuer], a.Series.ID())
		}
	}
	// The rival batch versions kept by the last process, checked in full
	// again (D266), with their batch layers; a chain they select over the
	// one node.json runs is switched to, and Open opens again (D270).
	n.loadVersions()
	var ids []hash.Hash
	for _, a := range accepted {
		ids = append(ids, a.Series.ID())
		if _, ok := n.eng.Versions(a.Series.ID()); ok {
			n.verIDs = append(n.verIDs, a.Series.ID())
		}
	}
	// The pool items each batch version held, taken in again before the
	// versions select, so the pools weigh as they did (G12.1, C14, D274).
	for _, id := range n.verIDs {
		if hd, ok := n.eng.Versions(id); ok {
			n.loadPoolItems(id, hd)
		}
	}
	n.reopen = n.reselect(ids)
	for i, f := range n.pol.Follow {
		var err error
		switch {
		case f.Issuer != nil:
			ids := byIssuer[*f.Issuer]
			if len(ids) == 0 {
				n.logger().Warn("follow rule matches no accepted series", "follow", i, "issuer", f.Issuer.Short())
			}
			for _, id := range ids {
				if err = n.eng.FollowSeries(id); err != nil {
					break
				}
			}
		case len(f.Pools) == 0 && len(f.Batches) == 0 && len(f.Credits) == 0 && len(f.Except) == 0:
			err = n.eng.FollowSeries(*f.Series)
		case len(f.Pools) == 0 && len(f.Batches) == 0 && len(f.Credits) == 0:
			err = n.eng.FollowSeriesExcept(*f.Series, f.Except)
		default:
			// A batch followed is each pool of it (S6-25, D323); one not
			// released yet is followed from the next start after it is.
			if len(f.Batches) > 0 {
				s, ok := n.eng.Series(*f.Series)
				if !ok {
					err = engine.ErrUnknownSeries
				}
				for _, b := range f.Batches {
					if err != nil {
						break
					}
					if _, ok := s.ReleaseOf(b); !ok {
						n.logger().Warn("follow rule names a batch not released yet", "follow", i, "batch", b)
						continue
					}
					// Followed by number, not by these pools: the
					// engine reads the batch's pools from the selected
					// version each time, so a switch to a version with
					// other pools follows those without a restart
					// (D421). The batches share one budget, in the order
					// named: what the follow list's other sections leave
					// of MaxSections. A batch past it is not followed and
					// is named below, so a batch that grew on a switch
					// can never take the node past what it announces
					// (RED-205, RED-217, D427).
					err = n.eng.FollowBatch(*f.Series, b, nodepolicy.MaxSections)
				}
			}
			for _, k := range f.Pools {
				if err != nil {
					break
				}
				if err = n.eng.FollowPool(*f.Series, k); err != nil {
					break
				}
			}
			for _, s := range f.Credits {
				if err == nil {
					err = n.eng.FollowCredit(*f.Series, s)
				}
			}
		}
		if errors.Is(err, engine.ErrUnknownSeries) {
			// A series that was not accepted is not followed; the node
			// still starts.
			n.logger().Warn("follow rule names a series not known or not accepted", "follow", i, "series", f.Series.Short())
			continue
		}
		if err != nil {
			return fmt.Errorf("%w: follow %d: %v", nodepolicy.ErrInvalid, i, err)
		}
	}
	// The pool items each implied series' credit pools held, taken in
	// again once the follow rules say which pools those are (C46.4,
	// D448).
	for _, id := range ids {
		if _, ok := n.eng.Versions(id); !ok {
			n.loadImpliedPoolItems(id)
		}
	}
	n.noteBatchesNotFollowed()
	return nil
}

// noteBatchesNotFollowed logs, once each, the batches named by number that
// the node does not follow because they do not fit what the follow list
// holds, and sets skipped to them, as the selected versions have them now
// (RED-205, RED-217, D427). It runs at start, after every change of the
// selection the node acts on (switchVersions), on the aging timer and on
// every read of SkippedBatches, so a batch dropped after a switch at
// runtime is logged and listed without a restart, and one followed again
// leaves the list (RED-218, D435). The engine's answer comes from its
// batch cache, so this costs a lookup when nothing changed; the engine
// is never called back with its lock held (C45.4).
func (n *Node) noteBatchesNotFollowed() {
	nf := n.eng.BatchesNotFollowed()
	n.skippedMu.Lock()
	defer n.skippedMu.Unlock()
	var cur []string
	for _, b := range nf {
		cur = append(cur, fmt.Sprintf("series %s batch %d: not followed, it holds %d pools and the follow list holds at most %d more; follow the whole series, or the pools you want", b.Series.Short(), b.Batch, b.Pools, b.Room))
		key := fmt.Sprintf("%s/%d/%d", b.Series, b.Batch, b.Pools)
		if n.skippedSeen[key] {
			continue
		}
		if n.skippedSeen == nil {
			n.skippedSeen = map[string]bool{}
		}
		n.skippedSeen[key] = true
		n.logger().Warn("follow rule names a batch with more pools than the follow list still holds; not followed (follow the whole series, or the pools you want)", "series", b.Series.Short(), "batch", b.Batch, "pools", b.Pools, "room", b.Room, "max", nodepolicy.MaxSections)
	}
	n.skipped = cur
}

// Event reports a pending transaction the node took, after it is
// written to creditpending.log. The fsync that makes it survive a power
// loss may still be running: the Handle method that took it returns only
// after it (ORANGE-005). Since CO-12c (D619) the node takes no pool-wide
// entry or layer, so a transaction is the only item an Event reports;
// credit-path items are reported as PoolEvents.
type Event struct {
	Key    engine.PoolKey
	Tx     *tx.Tx
	Origin engine.Origin
	// From names the peer that sent the item, or is empty.
	From string
	// Forward is the engine's answer: whether the item must be passed on.
	Forward bool
}

// Observe registers f to receive an Event for every transaction the node
// takes from now on, in the order they were taken. f runs while the node's lock
// is held: it must return quickly and must not call the node.
func (n *Node) Observe(f func(Event)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.observers = append(n.observers, f)
}

func (n *Node) emit(ev Event) {
	for _, f := range n.observers {
		f(ev)
	}
}

// HandleTx takes in a transaction and stores it if the engine keeps it.
func (n *Node) HandleTx(t *tx.Tx, origin engine.Origin) (engine.TxResult, error) {
	return n.HandleTxFrom(t, origin, "")
}

// HandleTxFrom is HandleTx for an item sent by the named peer. It takes
// the transaction as SubmitTx does (engine.TakeTx), so a payment another
// node took spreads (S8-19, D404).
func (n *Node) HandleTxFrom(t *tx.Tx, origin engine.Origin, from string) (engine.TxResult, error) {
	return n.takeTx(t, origin, from, func() (engine.TxResult, error) { return n.eng.TakeTx(t, origin) })
}

// SubmitTx takes in a transaction sent to the node's interface
// (engine.SubmitTx, D388). It is
// held per credit and written to the credit-only pending log
// (CreditPendingFileName, D405), not the pool's log, and it is forwarded
// as any pending transaction is (D404).
func (n *Node) SubmitTx(t *tx.Tx) (engine.TxResult, error) {
	return n.takeTx(t, engine.Pushed, "", func() (engine.TxResult, error) { return n.eng.SubmitTx(t) })
}

// takeTx runs take, the engine's taking of t, under the node's lock, and
// stores and reports what it kept.
func (n *Node) takeTx(t *tx.Tx, origin engine.Origin, from string, take func() (engine.TxResult, error)) (engine.TxResult, error) {
	n.eng.PreverifyTx(t)
	var durable func() error
	res, err := func() (engine.TxResult, error) {
		n.mu.Lock()
		defer n.mu.Unlock()
		if n.closed {
			return engine.TxResult{}, ErrClosed
		}
		res, err := take()
		if err != nil {
			return res, err
		}
		// Every pending transaction is held per credit alone and kept in
		// the pending log, not a pool log (CO-12b, D617).
		durable = n.keepCreditPending(t)
		n.emit(Event{Key: res.Key, Tx: t, Origin: origin, From: from, Forward: res.Forward})
		return res, nil
	}()
	if err != nil {
		return res, err
	}
	return res, durable()
}

// Engine returns the engine, for reading. Changes must go through the
// node's own Handle calls, or they are not stored.
func (n *Node) Engine() *engine.Engine { return n.eng }

// Policy returns the node policy the node was opened with.
func (n *Node) Policy() nodepolicy.Policy { return n.pol }

// Running returns the node policy the node runs with now: the one it was
// opened with, with the limits applied in place since (D168).
func (n *Node) Running() nodepolicy.Policy {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.run
}

// SetRunning records p as the policy the node runs with, after its limits
// were applied in place (D168).
func (n *Node) SetRunning(p nodepolicy.Policy) {
	n.mu.Lock()
	n.run = p
	n.mu.Unlock()
}

// UpdateRunning changes the policy the node runs with in place, for an
// RPC edit that the running node applied itself (a manual peer it added
// to its book, a grind schedule it started), so that a later difference
// between node.json and the running policy means an edit nothing applied
// (RED-080).
func (n *Node) UpdateRunning(f func(*nodepolicy.Policy)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	run := n.run
	run.P2P.Peers = slices.Clone(run.P2P.Peers)
	f(&run)
	n.run = run
}

// Dir returns the data directory.
func (n *Node) Dir() string { return n.dir }

// FileLimit reports the open file limit checked at Open (ORANGE-037).
func (n *Node) FileLimit() nodepolicy.FileLimit { return n.files }

// SkippedBatches says which batches the follow rules name that the node
// does not follow now, because, as the selected versions have them, they
// hold more pools than the follow list still holds
// (nodepolicy.MaxSections), and why (RED-205, RED-217; current at each
// read, RED-218).
func (n *Node) SkippedBatches() []string {
	n.noteBatchesNotFollowed()
	n.skippedMu.Lock()
	defer n.skippedMu.Unlock()
	return append([]string(nil), n.skipped...)
}

func (n *Node) closeLogs() error {
	return errors.Join(n.closeBatchLayers(), n.closePoolItems(), n.closeCreditPending(n.eng.Err() == nil))
}

// Close closes the node's logs and releases the data directory.
func (n *Node) Close() error {
	n.stopSettle()
	// Before n.mu: an aging tick takes n.mu, and Close waits for it.
	n.stopAging()
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return nil
	}
	n.closed = true
	n.stopIndexing()
	n.closeVersions()
	err := n.closeLogs()
	n.unlock()
	return err
}
