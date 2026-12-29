package node

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
)

// Step 4d-3b-2 (D270): the chain a node runs is the one its batch
// versions select by from(batch k), not the first it saw (the selection
// half of Black's C1). When the versions select another chain, the node
// writes it into node.json, keeps the chain it leaves as rivals in
// versions.json, drops the pending transactions of the batches moved out,
// whose pools are void (SB 7.4), and is reloaded, so the pools of the
// chain switched to start from what that chain holds. Nothing is moved on
// disk: the pool-wide stores that were set aside went in CO-12d (RED-235,
// D622).

// ErrSwitching: the node is switching series to another chain of batch
// versions and takes no release of it until it is reloaded.
var ErrSwitching = errors.New("node: switching to another chain of batch versions; reload the node")

// BatchLayerAdded is what AddBatchLayer did.
type BatchLayerAdded struct {
	// Counted: the layer was new, strong enough and on a batch held.
	Counted bool `json:"counted"`
	// Switched: it made the versions select another chain, now written to
	// node.json; the node must be reloaded to run it.
	Switched bool `json:"switched,omitempty"`
}

// AddBatchLayer counts l, a layer on a batch of explicit series id, in the
// series' batch versions and keeps it in batchlayers.log (D272). A layer on a
// batch held in no version does not count (C9.3). When the versions then
// select another chain the node switches to it (switchVersions) and
// reports Switched: the caller reloads the node.
func (n *Node) AddBatchLayer(id hash.Hash, l layer.Leveled) (BatchLayerAdded, error) {
	hd, ok := n.eng.Versions(id)
	if !ok {
		return BatchLayerAdded{}, fmt.Errorf("%w: %s", ErrNotKnown, id.Short())
	}
	if l.Level != layer.LevelBatch {
		return BatchLayerAdded{}, fmt.Errorf("node: a layer of level %d is not a batch layer", l.Level)
	}
	n.syncVersions(id)
	counted, _, err := hd.AddBatchLayer(l)
	if err != nil || !counted {
		return BatchLayerAdded{}, err
	}
	// Appended to batchlayers.log; versions.json is not written again for
	// a layer (ORANGE-069 P3, D272).
	n.keepBatchLayer(id, l)
	sw, err := n.switchVersions(id)
	n.emitBatchLayer(id, l)
	return BatchLayerAdded{Counted: true, Switched: sw}, err
}

// ObserveBatchLayers registers f to receive each batch layer the node
// counts from now on, from the RPC or from a peer, with its series: p2p
// tells its peers, so the layer reaches every node (S9-26, D487). The
// layers read back on start are not told. f must return quickly.
func (n *Node) ObserveBatchLayers(f func(id hash.Hash, l layer.Leveled)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.batchLayerObservers = append(n.batchLayerObservers, f)
}

func (n *Node) emitBatchLayer(id hash.Hash, l layer.Leveled) {
	n.mu.Lock()
	obs := slices.Clone(n.batchLayerObservers)
	n.mu.Unlock()
	for _, f := range obs {
		f(id, l)
	}
}

// retrySwitch reports whether a switch of series id failed to be written
// and is to be tried again on the next item, whether or not that item
// moves the selection (RED-175, D277).
func (n *Node) retrySwitch(id hash.Hash) bool {
	n.versionsMu.Lock()
	defer n.versionsMu.Unlock()
	return n.switchRetry[id]
}

// switching reports whether series id is switching to another chain.
func (n *Node) switching(id hash.Hash) bool {
	n.versionsMu.Lock()
	defer n.versionsMu.Unlock()
	return n.switched[id]
}

// runningTip returns the newest batch of the chain node.json runs for
// series id: the one a switch wrote, until the reload, else the running
// series'. The versions may select another on pool weight (RED-171,
// D273), so the rivals written and passed on are the versions off this
// chain, not off the selected one.
func (n *Node) runningTip(id hash.Hash) hash.Hash {
	n.versionsMu.Lock()
	tip, ok := n.switchedTo[id]
	n.versionsMu.Unlock()
	if ok {
		return tip
	}
	if s, ok := n.eng.Series(id); ok {
		tip, _ = s.NewestID()
	}
	return tip
}

// switchVersions acts on the batch versions of series id selecting
// another chain than the node runs, as an item, layer or rival release
// leaves them. With Options.SwitchSettle set it does not switch at once
// (RED-174, D277): the first time the selection leaves the running chain
// it starts the settle time, and when that ends the node switches to the
// chain selected then, if it is still not the one it runs, and calls the
// switch hook (SetSwitchHook) so the daemon reloads. Selection is never
// refused or held back past the settle time: items keep being taken and
// weighed meanwhile, and the chain heavier when it ends is run. A
// selection that flips back and forth inside the window costs nothing,
// and a node reloads at most once per window and series. With no settle
// time it switches at once and reports whether it did.
func (n *Node) switchVersions(id hash.Hash) (bool, error) {
	// The selection moved: the batches followed by number may now hold
	// other pools (RED-218, D435).
	n.noteBatchesNotFollowed()
	if n.settle <= 0 {
		return n.doSwitch(id)
	}
	n.settleLater(id)
	return false, nil
}

// settleLater starts series id's settle time unless it runs already, and
// counts each change of the selection seen during it.
func (n *Node) settleLater(id hash.Hash) {
	s, ok := n.eng.Series(id)
	if !ok {
		return
	}
	hd, ok := n.eng.Versions(id)
	if !ok {
		return
	}
	tip := hd.Tip()
	cur, ok := s.NewestID()
	n.versionsMu.Lock()
	defer n.versionsMu.Unlock()
	st := n.settling[id]
	if st == nil {
		if !ok || cur == tip || n.settleDone || n.switched[id] {
			return
		}
		if n.settling == nil {
			n.settling = map[hash.Hash]*settleState{}
		}
		st = &settleState{last: tip}
		n.settling[id] = st
		st.timer = time.AfterFunc(n.settle, func() { n.settled(id) })
		n.logger().Info("batch versions select another chain; switching when the settle time ends", "series", id.Short(), "selected", tip.Short(), "settle", n.settle)
		return
	}
	if tip != st.last {
		st.last = tip
		st.changes++
	}
}

// settleState is one series' settle time (RED-174).
type settleState struct {
	timer   *time.Timer
	last    hash.Hash // the tip selected when last looked at
	changes int       // changes of the selection seen since it started
}

// settled ends series id's settle time: the node switches to the chain
// the versions select now, if it is not the one it runs.
func (n *Node) settled(id hash.Hash) {
	n.versionsMu.Lock()
	st := n.settling[id]
	delete(n.settling, id)
	if n.settleDone {
		n.versionsMu.Unlock()
		return
	}
	n.settleWG.Add(1)
	hook := n.switchHook
	n.versionsMu.Unlock()
	defer n.settleWG.Done()
	if st != nil && st.changes > 0 {
		n.logger().Warn("batch versions changed their selection during the settle time", "series", id.Short(), "changes", st.changes)
	}
	sw, err := n.doSwitch(id)
	if err != nil {
		n.logger().Warn("batch versions not switched; tried again on the next item or layer", "series", id.Short(), "err", err)
		return
	}
	if sw && hook != nil {
		hook()
	}
}

// SetSwitchHook names f, called after a switch that ends a settle time
// (RED-174, D277) has written node.json: the caller reloads the node, as
// for a Switched result. A switch already written calls f at once.
func (n *Node) SetSwitchHook(f func()) {
	n.versionsMu.Lock()
	n.switchHook = f
	pending := false
	for _, on := range n.switched {
		pending = pending || on
	}
	n.versionsMu.Unlock()
	if pending && f != nil {
		f()
	}
}

// stopSettle stops the settle times and waits for a switch running at the
// end of one. Close calls it before taking the node's lock, which a
// switch takes.
func (n *Node) stopSettle() {
	n.versionsMu.Lock()
	n.settleDone = true
	for id, st := range n.settling {
		st.timer.Stop()
		delete(n.settling, id)
	}
	n.versionsMu.Unlock()
	n.settleWG.Wait()
}

// doSwitch moves series id to the chain its batch versions select,
// when that is not the chain the node runs. It writes versions.json (the
// chain it leaves, as rivals) first and node.json second, so a crash
// between the two leaves the old chain running, and the next start
// switches again. It reports whether it switched.
func (n *Node) doSwitch(id hash.Hash) (bool, error) {
	s, ok := n.eng.Series(id)
	if !ok {
		return false, nil
	}
	hd, ok := n.eng.Versions(id)
	if !ok {
		return false, nil
	}
	tip := hd.Tip()
	if cur, ok := s.NewestID(); !ok || cur == tip {
		return false, nil
	}
	// Until the reload every item and layer comes here again: one already
	// switching does nothing more, without the work below (ORANGE-071).
	if n.switching(id) {
		return false, nil
	}
	// Pool items are kept in the versions' logs and taken in again on
	// start before the versions select (G12.1, D274), so the reload weighs
	// what this selection weighed: the node switches on Tip alone (Black's
	// C14). TipOnLayers only says, in the log, that the pools decided it.
	if lt := hd.TipOnLayers(); lt != tip {
		n.logger().Info("batch versions select another chain on its pools' weight", "series", id.Short(), "selected", tip.Short(), "on_batch_layers", lt.Short())
	}
	// The items that selected it are on disk before node.json names it.
	if err := n.syncPoolItems(id); err != nil {
		return false, err
	}
	n.versionsMu.Lock()
	if n.switched[id] {
		n.versionsMu.Unlock()
		return false, nil
	}
	if n.switched == nil {
		n.switched = map[hash.Hash]bool{}
		n.switchedTo = map[hash.Hash]hash.Hash{}
	}
	n.switched[id] = true
	n.switchedTo[id] = tip
	n.versionsMu.Unlock()

	newRs := hd.Selected().Releases()
	oldRs := s.Releases()
	h := s.Hash()
	fork := 0
	for fork < len(newRs) && fork < len(oldRs) && newRs[fork].Batch.ID(h) == oldRs[fork].Batch.ID(h) {
		fork++
	}
	batches := make([]hash.Hash, 0, len(oldRs)-fork)
	for _, r := range oldRs[fork:] {
		batches = append(batches, r.Batch.ID(h))
	}
	// A write that fails leaves the series not switching, so the next
	// item, layer or settle time tries again once the disk takes it
	// (RED-175, D277).
	failed := func(err error) (bool, error) {
		n.versionsMu.Lock()
		delete(n.switched, id)
		delete(n.switchedTo, id)
		if n.switchRetry == nil {
			n.switchRetry = map[hash.Hash]bool{}
		}
		n.switchRetry[id] = true
		n.versionsMu.Unlock()
		return false, fmt.Errorf("node: switching batch versions: %w", err)
	}
	n.versionsFileMu.Lock()
	err := n.writeVersionsEntry(id, hd)
	n.versionsFileMu.Unlock()
	if err != nil {
		return failed(err)
	}
	n.policyMu.Lock()
	err = n.saveReleasesLocked(id, newRs)
	n.policyMu.Unlock()
	if err != nil {
		return failed(err)
	}
	n.versionsMu.Lock()
	delete(n.switchRetry, id)
	n.versionsMu.Unlock()
	// The pending transactions per credit of the batches moved out can
	// no longer be included on the chain switched to: they go now, so the
	// credit-only pending log written at close does not bring them back,
	// and watchers hear of each as void while their stream is still open
	// (S8-11, D414).
	dropped := n.eng.DropBatchPending(id, batches)
	n.emitVoid(id, dropped)
	n.logger().Warn("batch versions selected another chain: node.json now runs it; the node reloads to take it",
		"series", id.Short(), "fork_batch", fork, "from", len(oldRs), "to", len(newRs), "void_batches", len(batches), "void_pending", len(dropped))
	return true, nil
}

// reselect switches each explicit series whose batch versions select
// another chain than node.json runs, as on start after the versions and
// their layers are taken in. It reports whether any switched: the caller
// opens the node again on the new node.json.
func (n *Node) reselect(ids []hash.Hash) bool {
	any := false
	for _, id := range ids {
		sw, err := n.doSwitch(id)
		if err != nil {
			n.logger().Warn("batch versions not switched on start", "series", id.Short(), "err", err)
		}
		any = any || sw
	}
	return any
}
