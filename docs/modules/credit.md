# pkg/credit

## Summary

Credit entries (TE 2.6, 4.1, 4.4): each credit keeps one chain of
entries, its credit chain. A credit entry holds transactions of that one
credit, in ascending tid order, and the hash of the credit's entry before
it, or its `credit_root = H("PO-credit" ∥ pool_id ∥ credit_serial_id)`.
Its hash is `H("PO-credit-entry" ∥ pool_id ∥ credit_serial_id ∥ previous
∥ count ∥ tids ∥ nonce)`, with `count` a u32 and the nonce always there
(D238). The pool-wide entries (`pkg/entry`) went with CO-12e (D625).

## API

- `Root(h, pool, serial)`; `Entry{Pool, Serial, Previous, Txs, Nonce}`
  with `TIDs`, `Hash`, `Encode`, `EncodeTo`, `Size`, `Decode`,
  `DecodeFrom`; `HashOf`.
- `CheckForm(s, e) (hash, items, error)`: the credit is in a batch that
  exists (`ErrWaiting` otherwise) and its pool is `e.Pool`
  (`ErrWrongPool`); every transaction names this credit
  (`ErrOtherCredit`) and passes `tx.CheckForm`; tids strictly ascending
  (`ErrOrder`); the first entry holds the claim and nothing else
  (`ErrFirst`), no later one holds a claim (`ErrLateClaim`); no
  transaction spends what another of the entry creates (`ErrDependent`)
  and no two spend one portion (`ErrConflict`); the hash meets the
  minimum entry strength (`ErrWeak`).
- `Check(s, view, e)`: `CheckForm`, then each transaction against the
  credit's state after previous, witnesses included (`tx.Check`).
  `CheckHashed(s, view, e, eh, tids)` is the same for a caller that has
  already worked out the entry's hash and tids from it, so neither is
  hashed again (ORANGE-063 P2, D254).
- `Choose(h, pending)`: the transactions one entry may hold, first seen
  winning a conflict and dependents left for the next entry (TE 4.4).
- `Build(ctx, s, serial, previous, txs, start, maxTries)`: sorts by tid and
  varies the nonce until the hash is strong enough (`ErrNotFound`).

## Guarantees

The hash covers tids, never witnesses. An empty entry is valid after the
first. Transactions of one entry neither depend on nor conflict with each
other, so each is checked against the same state, and their tid order is
the only one.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Entry` | Entry is a credit entry. |
| `Item` | Item pairs a transaction with its tid. |
