package poolhist

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
)

// Errors of Proof.
var (
	// ErrNoProof: the pool holds no such pool entry or its body, or the
	// serial is not the pool's.
	ErrNoProof = errors.New("poolhist: no pool entry held to prove the head as of")
	// ErrProofTooOld: the pool entry is held but is not among the last
	// window pool entries of the selected history (RED-214, BLUE-097).
	ErrProofTooOld = errors.New("poolhist: the pool entry is not among the recent pool entries of the selected history")
)

// Proof returns the head proof of credit serial as of held pool entry at
// (the selected tip when at is zero), with that pool entry: its head there
// and the siblings that lead to the entry's head_root (S8-17, G22.7,
// D375). With window 0 or more, it answers only as of the selected tip or
// one of the window pool entries below it on the selected history, so a
// read moves the head table by at most window pool entries, there and
// back; anything older, or on another history, is ErrProofTooOld
// (RED-214, BLUE-097). Below 0: as of any held pool entry. The head table stands at the tip again when it
// returns, so the next reader pays no roll. It changes nothing else, and
// it limits what this node serves, never what it takes or selects.
func (p *Pool) Proof(serial uint64, at hash.Hash, window int) (poolentry.Proof, *poolentry.Entry, error) {
	n := p.tip
	if !at.IsZero() {
		n = p.nodes[at]
	}
	if n == nil || n.e == nil || p.tip == nil {
		return poolentry.Proof{}, nil, ErrNoProof
	}
	if window >= 0 && !p.recent(n, window) {
		return poolentry.Proof{}, nil, ErrProofTooOld
	}
	p.moveTo(n)
	defer p.moveTo(p.tip)
	head, ok := p.heads.Head(serial)
	if !ok {
		return poolentry.Proof{}, nil, ErrNoProof
	}
	sib, _ := p.heads.Proof(serial)
	return poolentry.Proof{Pool: p.heads.Pool(), Serial: serial, PoolEntry: n.hash, Head: head, Siblings: sib}, n.e, nil
}

// recent reports whether n is the selected tip or one of the window pool
// entries below it on the selected history. It walks at most window
// parents.
func (p *Pool) recent(n *node, window int) bool {
	x := p.tip
	for i := 0; x != nil; i++ {
		if x == n {
			return true
		}
		if i >= window {
			return false
		}
		x = x.parent
	}
	return false
}

// Below returns up to back pool entries of the selected history below its
// tip, oldest first, and the hash the oldest of them names as previous:
// the anchor the chain hangs from, the pool root when it reaches it
// (S8-07, D377). Below 0 walks to the pool root. It stops early below a
// pool entry whose body is not held, which is then the anchor. It
// walks at most back parents and moves nothing. With no selected pool
// entry it returns ErrNoProof.
func (p *Pool) Below(back int) ([]*poolentry.Entry, hash.Hash, error) {
	if p.tip == nil || p.tip.e == nil {
		return nil, hash.Hash{}, ErrNoProof
	}
	var out []*poolentry.Entry
	x := p.tip.parent
	for ; x != nil && (back < 0 || len(out) < back); x = x.parent {
		if x.e == nil {
			break
		}
		out = append(out, x.e)
	}
	anchor := p.tip.e.Previous
	if len(out) > 0 {
		anchor = out[len(out)-1].Previous
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, anchor, nil
}
