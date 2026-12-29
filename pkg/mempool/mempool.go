// Package mempool holds a credit series' pending transactions per credit
// (Credits): valid transactions a node has taken but not yet seen in a
// credit entry its selected history holds. The pool-wide pending pool,
// one per pool, went with CO-12e (D625).
package mempool

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// DefaultLimit is the provisional default for how many pending
// transactions a series holds in all (node policy max_pending).
const DefaultLimit = 10000

var (
	// ErrKnown: the transaction is already pending. Not an offence.
	ErrKnown = errors.New("mempool: already pending")
	// ErrConflict: an earlier pending transaction spends the same portion
	// or claims the same credit.
	ErrConflict = errors.New("mempool: conflicts with a pending transaction")
	// ErrDependsOnPending: an input is an output of a pending transaction.
	ErrDependsOnPending = errors.New("mempool: spends an output of a pending transaction")
	// ErrFull: the set is at its limit.
	ErrFull = errors.New("mempool: full")
	// ErrInvalid wraps the reason a transaction is not valid at its
	// credit's head.
	ErrInvalid = errors.New("mempool: invalid at the selected tip")
)

// Item is a pending transaction and its tid.
type Item struct {
	TID hash.Hash
	Tx  *tx.Tx
}
