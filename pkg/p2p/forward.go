package p2p

import (
	"errors"
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// onKept runs, under the node's lock, for every item the node keeps. It
// only queues messages: it must not block or call the node.
func (h *Host) onKept(ev node.Event) {
	pi := h.poolByKey(ev.Key)
	if pi == nil {
		s := h.big[ev.Key.Series]
		if s == nil {
			return
		}
		// A pool of a large series followed whole comes into use.
		pi = h.index(h.makePool(s, ev.Key))
	}
	// Only a pending transaction is pushed (type 10): the credit path
	// carries payments that way (D404). Credit items go by their own
	// types (creditpush.go). The pool-wide entry, layer and notice (11 to
	// 13) are gone (CO-02, D596).
	if !ev.Forward || ev.Tx == nil {
		return
	}
	if ev.Tx.Size() > h.cfg.PartsOver {
		// A pending transaction this large travels only inside an entry
		// (D117).
		return
	}
	m := wire.Message{Header: wire.Header{Section: pi.section}, Body: ev.Tx.Encode()}
	m.Type = wire.TypeTx
	to := h.peersFor(pi.section, ev.From)
	if len(to) == 0 {
		// Nobody to send it to: it goes to the next peer verified
		// (resendPending, RED-145).
		h.stranded.add(pi.key, ev.Tx.TID(pi.s.Hash()), time.Now())
	}
	for _, p := range to {
		p.send(m)
	}
}

// poolFor returns the followed pool a message's section names, or nil.
func (h *Host) poolFor(s wire.Section) *poolInfo {
	if s.Depth < 3 {
		return nil
	}
	pi := h.poolByID(s.Pool)
	if pi == nil || pi.section.Issuer != s.Issuer || pi.section.Series != s.Series {
		return nil
	}
	return pi
}

// handlePushed takes in a transaction a peer sent without being asked.
// A malformed message disconnects the peer. A new valid transaction
// rewards the peer with a first delivery; one already held counts as a
// repeat.
func (h *Host) handlePushed(p *peer, m wire.Message) error {
	t, err := wire.DecodeTx(m.Body)
	if err != nil {
		return err
	}
	pi := h.poolFor(m.Section)
	if pi == nil && h.big[m.Section.Series] != nil {
		// A pool of a large series followed whole that is not in use yet:
		// a transaction names it by a credit serial.
		pi = h.resolveBig(m.Section, t.Credit.Serial)
	}
	if pi == nil {
		return nil // not a pool this node follows
	}
	now := time.Now()
	k, err := h.n.Engine().KeyOf(t)
	if err != nil || k != pi.key {
		return fmt.Errorf("%w: transaction outside the section it was sent in", wire.ErrMalformed)
	}
	// A transaction can be refused for many honest reasons (a race with a
	// spend, a full pool); none of them is the peer's fault. A witness
	// that does not satisfy its address is: no honest node forwards one
	// (RED-009).
	_, err = h.n.HandleTxFrom(t, engine.Pushed, p.id)
	if errors.Is(err, engine.ErrSeen) || errors.Is(err, mempool.ErrKnown) {
		// Held already: if it was stranded here and this peer was not
		// sent it, it spread (RED-148, D413).
		h.stranded.seen(pi.key, t.TID(pi.s.Hash()), h.tr.Key(p.key))
	}
	if errors.Is(err, tx.ErrWitness) {
		return invalidItem{err: fmt.Errorf("sent a transaction with a bad witness: %w", err), kind: "tx"}
	}
	h.reward(p, pi.section.Text(), "tx", err, now)
	return nil
}

// reward records the outcome of a pushed item: a first delivery when it
// was new and kept, a repeat when it was held already.
func (h *Host) reward(p *peer, section, kind string, err error, now time.Time) {
	switch {
	case err == nil:
		h.tr.FirstDelivery(p.key, section, kind, now)
	case errors.Is(err, engine.ErrSeen):
		h.tr.Item(p.key, section, kind, now)
		if a := h.tr.Repeat(p.key, now); a != tracking.None {
			h.act(p, a)
		}
	}
}
