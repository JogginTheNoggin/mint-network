package rpc

import (
	"encoding/hex"
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// WalletNode is a wallet.Node over this interface: a wallet reading from
// and sending to a running node, on the credit path (S8-14, D373; the
// only read since CO-12a removed the pool-wide one).
type WalletNode struct {
	C      *Client
	series hash.Hash
	tidOf  func(*tx.Tx) hash.Hash
}

// NewCreditWalletNode returns the node behind c for a wallet of series
// sid; tidOf computes a transaction's tid under that series. Holdings
// come from each credit's chain at its head in its pool's selected
// history, and a payment's standing from the settlement read (S8-14,
// D373). The node holds each transaction sent in its pending set per
// credit for the credit-path builder (D388).
func NewCreditWalletNode(c *Client, sid hash.Hash, tidOf func(*tx.Tx) hash.Hash) *WalletNode {
	return &WalletNode{C: c, series: sid, tidOf: tidOf}
}

// Holdings implements wallet.Node.
func (n *WalletNode) Holdings(series hash.Hash, serial uint64) ([]wallet.Portion, error) {
	hs, err := n.C.CreditHoldings(series, serial)
	if err != nil {
		return nil, err
	}
	out := make([]wallet.Portion, len(hs))
	for i, h := range hs {
		out[i] = wallet.Portion{Input: tx.Input{TID: h.TID, Index: h.Index}, Address: h.Address, Amount: h.Amount}
	}
	return out, nil
}

// Payment implements wallet.Node.
func (n *WalletNode) Payment(series hash.Hash, serial uint64, tid hash.Hash) (wallet.Status, error) {
	return n.creditPayment(series, serial, tid)
}

// Submit implements wallet.Node. A transaction the node already holds
// counts as sent.
func (n *WalletNode) Submit(t *tx.Tx) error {
	_, err := n.C.SubmitTx(t)
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) && e.Code == CodeConflict && n.tidOf != nil {
		// Asked on the path the wallet reads, so a transaction held only
		// per credit (D388) counts as sent too.
		tid := n.tidOf(t)
		if st, perr := n.Payment(n.series, t.Credit.Serial, tid); perr == nil && (st.Pending || st.Selected) {
			return nil
		}
	}
	return err
}

var _ wallet.Node = (*WalletNode)(nil)

// creditPayment is Payment from the settlement read: selected once a
// selected pool entry in a batch version on the selected chain includes
// the transaction, with that pool entry and from(p); pending while the
// pending set or a pending credit entry holds it. The margin against a
// known rival (PP 7.3) is the node's to show; the wallet takes none
// (RED-230, D611).
func (n *WalletNode) creditPayment(series hash.Hash, serial uint64, tid hash.Hash) (wallet.Status, error) {
	r, err := n.C.Settlement(series, serial, tid, "", weight.Zero)
	if err != nil {
		return wallet.Status{}, err
	}
	// A pool entry of a batch version off the selected chain is not
	// selected, but the transaction is not dropped either: pending.
	st := wallet.Status{Pending: r.TxPending || r.PendingEntry != nil || r.Selected}
	if r.Selected && r.BatchSelected && r.PoolEntry != nil && r.From != nil {
		st.Pending, st.Selected, st.Entry, st.From = false, true, *r.PoolEntry, *r.From
	}
	if st.Pending || st.Selected {
		// The transaction itself, which a receipt reads its amounts from,
		// as the pool-wide read gave it before CO-12a removed that read.
		t, err := n.creditTxOf(series, serial, tid)
		if err != nil {
			return st, err
		}
		st.Tx = t
	}
	return st, nil
}

// creditTxOf is the transaction tid of credit serial as the node holds it
// on the credit path (GET /v1/credit/tx with its bytes), or nil when the
// node does not return it.
func (n *WalletNode) creditTxOf(series hash.Hash, serial uint64, tid hash.Hash) (*tx.Tx, error) {
	r, err := n.C.CreditTx(series, &serial, tid)
	if err != nil {
		return nil, err
	}
	if r.Tx == nil || r.Tx.Raw == "" {
		return nil, nil
	}
	b, err := hex.DecodeString(r.Tx.Raw)
	if err != nil {
		return nil, err
	}
	t, err := tx.Decode(b)
	if err != nil {
		return nil, err
	}
	if n.tidOf != nil && n.tidOf(t) != tid {
		return nil, errors.New("rpc: the node returned another transaction")
	}
	return t, nil
}
