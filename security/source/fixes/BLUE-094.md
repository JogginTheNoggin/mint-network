# BLUE-094: the pending set per credit lets go of what the pool-wide path is done with, and has an age bound

| Field | Value |
| --- | --- |
| Fixes | RED-209 |
| Branch | `claude/project-thread-h0luti` (PR against `main`) |
| Base | `main` @ `082e282` (Credit series round 63 Part A) |
| Code | `fb5bce5` |
| Decisions | D359 |
| Review | No wire change, no stored-format change (the set is in memory only), no new `node.json` key, no consensus change, no depth limit. Black C37: every pool-wide removal mirrored, carried transactions offered back, a timed age bound that only removes pending transactions and runs no Prune, `ctMu` never under `mu`. |

## Summary

- **`mempool.Pool.Track` / `Untrack`**: between them the pool-wide pool records each tid `Remove` drops (from `Revalidate`, `AddCarried`'s conflict eviction, or a direct call) and each carried transaction `AddCarried` takes. `Untrack` returns the removed tids not held again and the carried ones still held.
- **Engine** (`pkg/engine/engine.go`, `credittx.go`): `afterSwitch` brackets its `AddCarried` and `Revalidate` with them and returns a `creditSync`. `HandleEntry` and `HandleLayer` now wrap `handleEntry` and `handleLayer`, and call `syncCredits` once `mu` is released: it removes the let-go tids from the series' `mempool.Credits` under `ctMu`, then offers each carried transaction back with `holdCreditTx(own=false)`, checked at the credit's head only. `Build` goes through `HandleEntry`, so the node's own entries are covered too.
- **Age bound**: `mempool.Credits.SetAge` stamps each arrival; `PruneAged(now)` lets go those older than the age. `Engine.Config.PendingTxAge` (0: a day; below 0: none) comes from `credit.pending_age_seconds`, the existing setting (floor 600 s, ceiling 30 days). `Engine.PruneAgedCreditTx` runs it on every series' set; the node's one-minute aging timer (`pruneAged`) calls it first.
- **Full before the check**: a full set refuses a peer's transaction before `tx.Check`; an own one is checked first, then makes room.

## Paths (Black C37)

1. Included in a selected type 11 entry: `Revalidate` removes tids the history now holds. Own (`engine.Build` → `HandleEntry`) and a peer's (`HandleEntry`) are both tested.
2. The pool-wide pool's own drops: `Revalidate` (invalid at the tip) and `evictConflicts` (via `AddCarried`) both go through `Remove`, which `Track` records. The limit: `Pool.Add` refuses with `ErrFull` and never lets a held transaction go, so nothing to mirror.
3. Carried back: offered to the set; tested with a switch to a rival entry.
4. Age: on the timer, a bounded setting, pending transactions only, no Prune (C35).

## Tests

- `TestBlue094IncludedOnThePoolWidePathLeavesThePerCreditSet` (engine): for the node's own `Build` and a peer's entry, the included claim leaves the set, and the owner's spend of it is no longer `ErrDependsOnPending` (Red's measured answer).
- `TestBlue094IncludedClaimsDoNotFillTheSet` (engine): `MaxPending` 3, four claims each included before the next: none is `ErrFull` (Red's second test).
- `TestBlue094ASwitchCarriesATransactionBackToTheSet` (engine): entry A includes claim 1; a rival B with claim 2 is selected (by its own hash or layers); claim 1 is back in the set, claim 2 is gone.
- `TestBlue094PendingTxAge` (engine): at a 10-minute age, an 11-minute-old transaction goes and a 5-minute one stays; the pool-wide pool keeps both; sent again, the aged one is taken; with no age nothing goes.
- `TestBlue094FullSetRefusesAPeerBeforeTheCheck` (engine): a bad peer transaction into a full set is `ErrFull`; a bad own one is `ErrInvalid` and lets no peer's go.
- `TestBlue094TheTimerLetsAgedPendingTransactionsGo` (node): with a 10 ms timer and `credit.pending_age_seconds` 600, the timer alone lets the aged transaction go on an open node; a young one stays.
- `TestS801*` pass unchanged.

Each of these reverts makes a test fail:

- `syncCredits` not removing (3 tests);
- carried transactions not offered back;
- `PruneAgedCreditTx` pruning with a year-old cut (both age tests);
- the peer `ErrFull` check moved back after `tx.Check`;
- an own transaction making room before its check.

## Not done here

- A spend of an output a type 11 entry included is checked at the credit-path head, which a type 11 entry does not move, so the set answers with that head's own result until S8-02 and S8-19 (D357's two views). Red's first test's last line is met in that form.
- `RecheckCredits` re-adds a displaced credit entry's transactions with the full check (Red's optional note). Left as is: the batch version they were checked under may differ from the one now routing the credit.
