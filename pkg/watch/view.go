// Package watch lets a node's owner look at what the node holds and
// follow it live: the selected history of each pool, pending transactions,
// any transaction or address, and a stream of events as items arrive. Every
// view and the stream take a filter.Filter, so the command line, the RPC and
// any graphical front end select items the same way. Views are JSON-ready
// values; nothing here changes the node.
package watch

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Input is a spent portion, with the address it was paid to when the
// witness shows it.
type Input struct {
	TID     hash.Hash  `json:"tid"`
	Index   uint32     `json:"index"`
	Address *hash.Hash `json:"address,omitempty"`
}

// Output is a created portion.
type Output struct {
	Index   uint32    `json:"index"`
	Address hash.Hash `json:"address"`
	Amount  uint64    `json:"amount"`
}

// Tx is a transaction as the views show it.
type Tx struct {
	TID     hash.Hash `json:"tid"`
	Series  hash.Hash `json:"series"`
	Pool    hash.Hash `json:"pool_id"`
	Serial  uint64    `json:"credit_serial_id"`
	Claim   bool      `json:"claim"`
	Inputs  []Input   `json:"inputs"`
	Outputs []Output  `json:"outputs"`
	// Addresses are every address the transaction pays or spends from.
	Addresses []hash.Hash `json:"addresses"`
	Amount    uint64      `json:"amount"`
	Size      int         `json:"size"`
	// Raw is the transaction's byte form in hex.
	Raw string `json:"raw,omitempty"`
}

// TxOf returns the view of t in series s. Witness policies give the
// addresses of the portions a spend uses: each witness proves control of
// the address of the input at its position.
func TxOf(s *series.Series, t *tx.Tx) Tx {
	h := s.Hash()
	v := Tx{TID: t.TID(h), Series: s.ID(), Pool: t.Credit.Pool, Serial: t.Credit.Serial, Claim: t.IsClaim(), Inputs: []Input{}, Outputs: []Output{}}
	seen := map[hash.Hash]bool{}
	addAddr := func(a hash.Hash) {
		if !seen[a] {
			seen[a] = true
			v.Addresses = append(v.Addresses, a)
		}
	}
	for i, in := range t.Inputs {
		vi := Input{TID: in.TID, Index: in.Index}
		if !v.Claim && i < len(t.Witnesses) {
			a := policy.Address(h, t.Witnesses[i].Policy)
			vi.Address = &a
			addAddr(a)
		}
		v.Inputs = append(v.Inputs, vi)
	}
	for i, out := range t.Outputs {
		v.Outputs = append(v.Outputs, Output{Index: uint32(i), Address: out.Address, Amount: out.Amount})
		v.Amount += out.Amount
		addAddr(out.Address)
	}
	if v.Addresses == nil {
		v.Addresses = []hash.Hash{}
	}
	b := t.Encode()
	v.Size = len(b)
	return v
}

// Subject returns what a filter matches a transaction against.
func (v Tx) Subject(s *series.Series, k filter.Kind) filter.Subject {
	return filter.Subject{
		Series: v.Series, Hash: s.Hash(), Pool: s.PoolOf(v.Serial), HasPool: true,
		Serials: []uint64{v.Serial}, Addresses: v.Addresses, TIDs: []hash.Hash{v.TID}, Kind: k,
	}
}
