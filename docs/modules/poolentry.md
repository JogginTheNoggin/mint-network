# pkg/poolentry

## Summary

Pool entries and the head root (TE 2.7, 4.2, 4.5; the head root
addendum). Each pool keeps one chain of pool entries, from its
`pool_root = H("PO-pool-root" ∥ pool_id)`; a pool entry names at most one
credit entry per credit, in ascending serial order, and carries the head
root: the root of a tree with one leaf per credit, `H("PO-head-leaf" ∥
pool_id ∥ credit_serial_id ∥ head)`, padded to 2^d leaves with
`H("PO-head-empty" ∥ pool_id)` and joined by `H("PO-head-node" ∥ left ∥
right)`. Its hash is `H("PO-pool-entry" ∥ pool_id ∥ previous ∥ count ∥
hashes ∥ head_root ∥ nonce)` (D238). The engine moves to it in steps 4
and 5.

## API

- `Root(h, pool)`; `Entry{Pool, Previous, Credits, HeadRoot, Nonce}` with
  `Hash`, `Encode`, `EncodeTo`, `Size`, `Decode`, `DecodeFrom`.
- Heads (heads.go): `NewHeads(h, pool, start, size)` and `HeadsOf(s, k)`,
  the initial table with every credit at its credit root, or
  `ErrTooLarge` for a pool of 0 credits, of more than 2^`MaxDepth`
  (2^40), or too large for `int` (D239). The table holds heads and inner
  nodes, about 64 bytes a credit, and works a leaf out from its head when
  needed; `Root`, `Head`,
  `Has`, `Set` (d hashes per change), `Proof`; `Depth`, `Leaf`, `Empty`,
  `Node`; `Proof{Pool, Serial, PoolEntry, Head, Siblings}` and
  `CheckProof(h, start, size, p, root)` (`ErrOutside`, `ErrSiblings`,
  `ErrProof`).
- `Check(s, heads, previous, e, entries) (hash, Undo, error)`: the pool
  (`ErrWrongPool`), previous (`ErrPrevious`), each credit entry given and
  hashing to its listed hash (`ErrMissing`), of this pool
  (`ErrNotInPool`), ascending one per credit (`ErrOrder`), extending its
  head (`ErrNotHead`), the head root (`ErrHeadRoot`) and the strength
  (`ErrWeak`). On success the table is the one after e; `Heads.Revert(u)`
  sets it back (G8.4). On any error the table is unchanged.
- `Build(ctx, s, heads, previous, entries, start, maxTries)`: `Plan`
  then `Grind`. `Plan(s, heads, previous, entries)` is the entry with
  its credits sorted and its head root worked out, no nonce, heads left
  unchanged; `Grind(ctx, s, e, start, maxTries)` finds the nonce and
  returns a copy of e with it, so a caller plans under a pool's lock and
  grinds after (S8-02, D360).

## Guarantees

Each credit entry's own validity is `credit.Check`'s. The head root is the
same whatever order a pool entry's credit entries are applied in, an empty
pool entry repeats it, and a proof for padding or with the wrong number of
siblings is refused before it is walked.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Entry` | Entry is a pool entry. |
| `Heads` | Heads is a pool's head table and the head tree over it, after some pool entry: one leaf per credit in credit_serial_id order, padded to a power of two with the empty value. |
| `Proof` | Proof is a head proof (the head root addendum): as of one pool entry, a credit's head was a given credit entry, or its credit_root. |
| `Undo` | Undo is what applying a pool entry changed in a head table: each changed credit's head before, so a switch can set the table back (G8.4). |
