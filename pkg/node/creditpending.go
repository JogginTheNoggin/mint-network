package node

import (
	"errors"
	"path/filepath"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// CreditPendingFileName is the file in a node's directory that keeps the
// node's pending transactions, so a restart holds them again (S8-19,
// D405). Every pending transaction is held in the sets per credit, so
// this file keeps all of them (CO-12b, D617).
//
// It is a log (package store) of KindTx records, each one transaction's
// encoding (tx.Encode), with nothing else: the transaction names its
// credit, and so its series and pool. A transaction the node takes is
// appended once. The log is written again with only those still held
// (engine.CreditPendingAll) on every start, on a clean close, and once it
// holds more than twice as many records as the sets per credit hold
// transactions (and at least CompactCreditPendingMin).
//
// On start each record is taken in again as a transaction from this
// node's store (origin Stored, so never forwarded) after the pool logs and
// the batch versions' pool items are read back: it is checked in full at
// its credit's head and held only if the set per credit takes it, under
// the same bounds as any transaction (credit.pending_tx_per_credit,
// max_pending). One that no longer applies, or does not decode, is
// dropped, so a damaged or edited file costs only pending transactions,
// which the wallet resends (RK10.2). A transaction held again counts as
// arriving at the start (its age bound starts again).
const CreditPendingFileName = "creditpending.log"

// CompactCreditPendingMin is the fewest records that make the
// pending log be written again while the node runs.
var CompactCreditPendingMin = 1024

// creditPending is the node's pending log.
type creditPending struct {
	mu  sync.Mutex
	log *store.Log
}

func (n *Node) creditPendingPath() string { return filepath.Join(n.dir, CreditPendingFileName) }

// openCreditPending reads the pending log back and takes each
// of its transactions in again, then writes it again with those held. It
// runs on start, after load.
func (n *Node) openCreditPending() {
	cp := &n.cpend
	cp.mu.Lock()
	defer cp.mu.Unlock()
	var txs []*tx.Tx
	dead := 0
	lg, op, err := store.OpenFunc(n.creditPendingPath(), store.Options{NoSync: n.pol.NoSync}, func(_ *store.Log, rec store.Record, _ store.Loc) error {
		if rec.Kind == store.KindTx {
			if t, err := tx.Decode(rec.Data); err == nil {
				txs = append(txs, t)
				return nil
			}
		}
		dead++
		return nil
	})
	if err != nil {
		n.logger().Warn(CreditPendingFileName+" not opened; pending payments are not kept", "err", err)
		return
	}
	if op.Cut > 0 {
		n.logger().Warn(CreditPendingFileName+": a damaged end was cut", "bytes", op.Cut)
	}
	cp.log = lg
	n.eng.WarmStored(txs)
	kept := 0
	for _, t := range txs {
		_, err := n.eng.TakeTx(t, engine.Stored)
		if err != nil {
			continue
		}
		kept++
	}
	if len(txs) > 0 || dead > 0 {
		n.logger().Info("pending payments read back", "file", CreditPendingFileName, "records", len(txs)+dead, "held", kept)
	}
	n.rewriteCreditPendingLocked()
}

// keepCreditPending appends t, just taken, and
// returns what waits until it is on disk. The log is written again first
// when it has grown well past what the sets hold. A failed write is
// logged, never returned: the transaction is held and sent on all the
// same, and only a restart loses it, as before D405.
func (n *Node) keepCreditPending(t *tx.Tx) func() error {
	cp := &n.cpend
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.log == nil {
		return func() error { return nil }
	}
	if r := cp.log.Records(); r >= CompactCreditPendingMin && r > 2*n.eng.CreditPendingTotal() {
		n.rewriteCreditPendingLocked()
		if cp.log == nil {
			return func() error { return nil }
		}
	}
	l := cp.log
	ticket, _, err := l.AppendLaterAt(store.Record{Kind: store.KindTx, Data: t.Encode()})
	if err != nil {
		n.logger().Warn("pending payment not kept in "+CreditPendingFileName, "err", err)
		return func() error { return nil }
	}
	return func() error {
		if err := l.Durable(ticket); err != nil {
			n.logger().Warn("pending payment not kept in "+CreditPendingFileName, "err", err)
		}
		return nil
	}
}

// rewriteCreditPendingLocked writes the log again with the transactions
// still held per credit. The caller holds cp.mu.
func (n *Node) rewriteCreditPendingLocked() {
	cp := &n.cpend
	if cp.log == nil {
		return
	}
	txs := n.eng.CreditPendingAll()
	if len(txs) == cp.log.Records() && len(txs) == 0 {
		return
	}
	if _, err := cp.log.RewriteFunc(len(txs), func(i int) (store.Record, error) {
		return store.Record{Kind: store.KindTx, Data: txs[i].Encode()}, nil
	}); err != nil {
		n.logger().Warn(CreditPendingFileName+" not written again", "err", err)
	}
}

// closeCreditPending writes the log again with what is held, unless the
// engine failed, and closes it.
func (n *Node) closeCreditPending(rewrite bool) error {
	cp := &n.cpend
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.log == nil {
		return nil
	}
	if rewrite {
		n.rewriteCreditPendingLocked()
	}
	err := cp.log.Close()
	cp.log = nil
	if errors.Is(err, store.ErrFailed) {
		return nil // logged when it failed
	}
	return err
}
