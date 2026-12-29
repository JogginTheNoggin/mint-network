# pkg/state

## Summary

The state of one pool: which portions are unspent and which credits are
claimed. Applying a bundle returns an undo record so a switch can revert it
exactly. An overlay is a cheap child state over a base, used to check an
entry on another branch without touching the selected state.

## API

- `New`, `Overlay`; `Unspent`, `Claimed` (so `*State` is a `tx.View`).
- `Apply(items) Undo`, `ApplyTx(item, *Undo)`, `Revert(items, undo)`.
- `ForEach`, `Portions(serial)` (sorted), `Totals` (per credit), `Len`.
- `Item{TID, Tx}`, `Holding{Input, Portion}`, `Spent`, `Undo`.

## Guarantees

- `Apply` assumes the items were checked; a missing input panics, because it
  means a caller skipped validation.
- `Revert(Apply(x))` restores the exact previous state.
- An overlay never changes its base.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Holding` | Holding is one unspent portion with its name. |
| `Item` | Item is one transaction with its tid, as the state applies it. |
| `Spent` | Spent records one portion spent by an entry, so the entry can be undone. |
| `State` | State is the unspent portions and claims of one pool. |
| `Undo` | Undo holds what an entry consumed: the portions its transactions spent, in order. |
