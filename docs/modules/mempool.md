# pkg/mempool

## Summary

A credit series' pending transactions per credit: valid at each
credit's head and not yet in a credit entry the selected history holds.
First seen wins per credit. The pool-wide pending pool (`Pool`, one per
pool, with carried transactions waiting on each other, D13, D72) went
with CO-12e (D625).

## API

- `DefaultLimit` (node policy `max_pending`); the errors `ErrKnown`,
  `ErrConflict`, `ErrDependsOnPending`, `ErrFull`, `ErrInvalid`;
  `Item` (a tid and its transaction).

## Pending transactions per credit (S8-01, D357)

`credits.go`: `Credits` holds a credit series' pending transactions by
credit_id, each checked at its credit's head (the `tx.View` the caller
passes, from `creditpool.Series.AtHead`).

- `NewCredits(perCredit, limit)`; `DefaultPerCredit` (64).
- `Add(s, v, t, tid, own)`: `ErrKnown`, `ErrConflict` (first seen wins,
  per credit), `ErrDependsOnPending`, `ErrInvalid` (wrapping the reason;
  the only refusal that says a rule is broken, B3.21), `ErrFull`. A full
  credit, or a full series, takes an own payment by letting the newest
  peer transaction of that credit (or of the credit holding the most)
  go, returned as `evicted` (RK10.1); a peer's never lets one go.
- `Recheck(s, credit, v)`: oldest first at the new head; returns the
  tids dropped (included or made invalid).
- `Items` (oldest first), `Held`, `Count`, `Has`, `Len`, `Remove`.
- RED-209 (D359): `SetAge(age, now)` stamps each transaction's arrival;
  `PruneAged(now)` lets go those held longer than the age (oldest first
  per credit) and returns their tids. A full set refuses a peer's
  transaction (`ErrFull`) before the check, so it costs no witness
  check; an own one is still checked before it lets a peer's go.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Credits` | Credits holds a credit series' pending transactions per credit (G13.1, G13.3, S8-01): each is valid at its credit's head in the selected history, the view the caller passes. |
| `Item` | Item is a pending transaction and its tid. |
