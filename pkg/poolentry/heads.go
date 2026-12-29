package poolentry

import (
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Errors returned by CheckProof.
var (
	ErrOutside  = errors.New("poolentry: the credit is not in the pool's credit range")
	ErrSiblings = errors.New("poolentry: a head proof must hold exactly one sibling per level")
	ErrProof    = errors.New("poolentry: the head proof does not lead to the head root")
)

// Depth returns the head tree's depth for a pool of size credits: the
// smallest d with 2^d ≥ size (the head root addendum).
func Depth(size uint64) int {
	if size <= 1 {
		return 0
	}
	return bits.Len64(size - 1)
}

// Leaf returns H("PO-head-leaf" ∥ pool_id ∥ credit_serial_id ∥ head).
func Leaf(h hash.Func, pool hash.Hash, serial uint64, head hash.Hash) hash.Hash {
	return h(hash.TagHeadLeaf, pool[:], encoding.NewWriter(8).U64(serial).Bytes(), head[:])
}

// Empty returns H("PO-head-empty" ∥ pool_id), every padding leaf's value.
func Empty(h hash.Func, pool hash.Hash) hash.Hash { return h(hash.TagHeadEmpty, pool[:]) }

// Node returns H("PO-head-node" ∥ left ∥ right).
func Node(h hash.Func, left, right hash.Hash) hash.Hash {
	return h(hash.TagHeadNode, left[:], right[:])
}

// MaxDepth is the deepest head tree a node builds: a pool of at most
// 2^40 credits. A larger pool's table could not be held (about 64 bytes a
// credit), so NewHeads refuses it with ErrTooLarge rather than failing to
// allocate (RED-156). Which pools a node follows is its node policy
// (pool_ceiling), far below this.
const MaxDepth = 40

// ErrTooLarge: the pool's head table is too large to hold.
var ErrTooLarge = errors.New("poolentry: the pool is too large to hold its head table")

// Heads is a pool's head table and the head tree over it, after some pool
// entry: one leaf per credit in credit_serial_id order, padded to a power
// of two with the empty value. It holds the heads and the inner nodes;
// a leaf is worked out from its head when needed (one hash), which saves a
// third of the memory (RED-156). The root is the head root.
type Heads struct {
	h     hash.Func
	pool  hash.Hash
	empty hash.Hash
	start uint64
	size  uint64
	depth int
	heads []hash.Hash   // by position
	tree  [][]hash.Hash // tree[l] the nodes l levels above the leaves; tree[0] is unused
	root  hash.Hash
}

// NewHeads returns the initial head table of the pool: every credit at its
// credit_root. start is the pool's first credit_serial_id. A pool deeper
// than MaxDepth is ErrTooLarge.
func NewHeads(h hash.Func, pool hash.Hash, start, size uint64) (*Heads, error) {
	d := Depth(size)
	// 64 bytes a credit, below what an int can count on a 32-bit build.
	if size == 0 || d > MaxDepth || size > uint64(math.MaxInt)/64 {
		return nil, fmt.Errorf("%w: %d credits; at most 2^%d", ErrTooLarge, size, MaxDepth)
	}
	t := &Heads{h: h, pool: pool, empty: Empty(h, pool), start: start, size: size, depth: d, heads: make([]hash.Hash, size)}
	for i := range t.heads {
		t.heads[i] = credit.Root(h, pool, start+uint64(i))
	}
	t.tree = make([][]hash.Hash, d+1)
	for l := 1; l <= d; l++ {
		t.tree[l] = make([]hash.Hash, 1<<(d-l))
		for j := range uint64(len(t.tree[l])) {
			t.tree[l][j] = Node(h, t.at(l-1, 2*j), t.at(l-1, 2*j+1))
		}
	}
	t.root = t.at(d, 0)
	return t, nil
}

// at returns node j of level l: a leaf, worked out from its head, at
// level 0.
func (t *Heads) at(l int, j uint64) hash.Hash {
	if l > 0 {
		return t.tree[l][j]
	}
	if j < t.size {
		return Leaf(t.h, t.pool, t.start+j, t.heads[j])
	}
	return t.empty
}

// Pool returns the pool's id.
func (t *Heads) Pool() hash.Hash { return t.pool }

// Root returns the head root.
func (t *Heads) Root() hash.Hash { return t.root }

// Has reports whether serial is one of the pool's credits.
func (t *Heads) Has(serial uint64) bool { return serial >= t.start && serial-t.start < t.size }

// Head returns the credit's head: its newest credit entry, or its
// credit_root. ok is false for a serial outside the pool.
func (t *Heads) Head(serial uint64) (hash.Hash, bool) {
	if !t.Has(serial) {
		return hash.Hash{}, false
	}
	return t.heads[serial-t.start], true
}

// Set makes head the credit's head and updates the d nodes above its leaf.
// It returns the head before. serial must be in the pool.
func (t *Heads) Set(serial uint64, head hash.Hash) hash.Hash {
	i := serial - t.start
	old := t.heads[i]
	t.heads[i] = head
	for l := 1; l <= t.depth; l++ {
		i /= 2
		t.tree[l][i] = Node(t.h, t.at(l-1, 2*i), t.at(l-1, 2*i+1))
	}
	t.root = t.at(t.depth, 0)
	return old
}

// Proof returns the d siblings that lead from serial's leaf to the root.
func (t *Heads) Proof(serial uint64) ([]hash.Hash, bool) {
	if !t.Has(serial) {
		return nil, false
	}
	i := serial - t.start
	sib := make([]hash.Hash, t.depth)
	for l := 0; l < t.depth; l++ {
		sib[l] = t.at(l, i^1)
		i /= 2
	}
	return sib, true
}

// Proof is a head proof (the head root addendum): as of one pool entry, a
// credit's head was a given credit entry, or its credit_root.
type Proof struct {
	Pool      hash.Hash   `json:"pool_id"`
	Serial    uint64      `json:"credit_serial_id"`
	PoolEntry hash.Hash   `json:"pool_entry"`
	Head      hash.Hash   `json:"head"`
	Siblings  []hash.Hash `json:"siblings"`
}

// CheckProof checks p against root, the head_root of the pool entry it
// names, for a pool whose credits are start to start + size − 1. A serial
// outside them, padding included, is refused before any hashing, and the
// proof must hold exactly d siblings.
func CheckProof(h hash.Func, start, size uint64, p Proof, root hash.Hash) error {
	if p.Serial < start || p.Serial-start >= size {
		return ErrOutside
	}
	d := Depth(size)
	if len(p.Siblings) != d {
		return fmt.Errorf("%w: %d for depth %d", ErrSiblings, len(p.Siblings), d)
	}
	i := p.Serial - start
	v := Leaf(h, p.Pool, p.Serial, p.Head)
	for _, s := range p.Siblings {
		if i&1 == 0 {
			v = Node(h, v, s)
		} else {
			v = Node(h, s, v)
		}
		i /= 2
	}
	if v != root {
		return ErrProof
	}
	return nil
}
