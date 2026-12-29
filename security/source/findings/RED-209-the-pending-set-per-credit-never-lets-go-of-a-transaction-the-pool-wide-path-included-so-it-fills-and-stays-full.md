# RED-209: the pending set per credit never lets go of a transaction the pool-wide path included, so it fills and stays full

| Field | Value |
| --- | --- |
| Severity | Low-medium. No fork and no refusal of a history. Today nothing reads the set's answer (`TxResult.Credit` changes nothing until S8-19), but on a running node the set S8-02's builder will build from fills with stale transactions and then refuses every peer transaction, and every credit with an included claim refuses its own later payments |
| Label (triage) | **In-round** (proposed): a correctness bug in this round's S8-01 code that any normal payment traffic triggers, with no attacker needed. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-094 (`fb5bce5`, D359) |
| Found | Credit-series Round 63 Part B, on `main` @ `082e282` (#769, S8-01 / D357) |
| Area | `pkg/engine/credittx.go` (`HandleTx`, `holdCreditTx`, `RecheckCredits`), `pkg/mempool/credits.go` |
| For Black | No consensus rule is touched. The fix only removes pending items; it never refuses a history (G17.4, C12.3) |
| Tested | Yes. Two throwaway `pkg/engine` tests (not committed) |

## What is wrong

D357 holds every transaction `HandleTx` takes in two places: the pool-wide pending pool and the new per-credit set (`mempool.Credits`). A transaction leaves the per-credit set in only two ways:

- `RecheckCredits` finds it spent or invalid after a **credit-path** head moves (a pool entry selected, a pool history switch, a batch switch);
- a local payment evicts it from a full set (`newestPeer`).

Nothing removes it when the **pool-wide** path is done with it. Today every payment a node makes or takes is still built and included as a type 11 entry (`node.Build`, `engine.Build`, step 8's start), and credit-path pool entries are built only by tests until S8-02. So on a real node:

1. A transaction included in a selected type 11 entry leaves the pool-wide pool but **stays in the per-credit set for ever** (until restart; the set is only in memory). The same goes for a transaction the pool-wide pool lets go by `evictConflicts`, `Revalidate` after a switch, or its own limit.
2. Because it stays, the next payment from that credit's output is refused per credit with `ErrDependsOnPending`, even this node's own payment.
3. The set has no age bound, so after `max_pending` (10,000 by default) transactions across the series it is full for good. From then on every peer transaction is `ErrFull`, and only local payments get in, each pushing out one stale peer transaction.

When S8-02 builds credit entries from `CreditPending`, it would build from this stale set: transactions already included on the pool-wide path, and none of the peers' newer ones.

## Measured

`testutil.ExampleSeries()` (8 credits, 2 pools), pool 0 followed, default config:

| Step | Pool-wide pending | Per-credit held | Per-credit answer |
| --- | --- | --- | --- |
| Claim of credit 1 taken (`Pushed`) | 1 | 1 | ok |
| `engine.Build` includes it in a type 11 entry | 0 | **1** | |
| The owner's spend of that claim's output (`Local`) | 1 | 1 | **`ErrDependsOnPending`** (pool-wide took it) |

Same series with `MaxPending = 3`, four claims of credits 0 to 3 in pool 0, each included by `engine.Build` before the next arrives:

| Claim | Pool-wide pending after build | Per-credit held | Per-credit answer |
| --- | --- | --- | --- |
| 0 | 0 | 1 | ok |
| 1 | 0 | 2 | ok |
| 2 | 0 | 3 | ok |
| 3 | 0 | 3 | **`ErrFull`** |

With the defaults the same happens after 10,000 transactions in a series, from honest traffic alone.

## Suggested fix (Red does not implement)

- Until S8-19 retires the pool-wide path, keep the two sets in step: wherever the pool-wide pool drops a tid (a selected entry includes it, `evictConflicts`, `Revalidate`, its limit), remove it from the series' `Credits` too. One place to hook this is where `HandleEntry` and `Build` take the pool-wide pool's removals, taking `ctMu` after `e.mu` is released (D357's lock order: `ctMu` before a credit pools' lock, before `e.mu`).
- Give pending transactions an age bound on a timer, as D351 and D352 gave pending credit entries (RED-206's lesson: run it on a timer, not only inside a rare walk). Then a transaction that no path ever includes still leaves. The setting needs a floor and a ceiling.
- Optionally: in `mempool.Credits.add`, check `ErrFull` for a peer transaction before `tx.Check`. Today the full check, witnesses included, runs before the room check, so a full set still pays for a signature check on every peer transaction it then refuses. `RecheckCredits` re-adds displaced transactions with `Add`, not `AddChecked`, which pays the same again on each switch.

## Test to keep

- In a credit series, a transaction taken by `HandleTx` and included in a selected type 11 entry (`engine.Build`, or `HandleEntry` of a peer's entry) is no longer in `CreditPending`. A spend of its output is then held per credit.
- With `MaxPending = 3`, four claims each included on the pool-wide path before the next: the fourth is held per credit (no `ErrFull`).
- If the age bound is added, a held transaction past the age leaves on the timer with no other call.

## Resolution

Fixed by [BLUE-094](../fixes/BLUE-094.md) (code `fb5bce5`, D359), with Black's C37 terms.

- Until S8-19 the set per credit follows the pool-wide pool: after each pool-wide switch (`afterSwitch`, from `HandleEntry`, so `Build` too, and `HandleLayer`), every tid the pool-wide pool let go (included in a selected type 11 entry, dropped by `Revalidate` or by a carried conflict) leaves the set, and each carried transaction it holds again is offered back. `ctMu` is taken only after `mu` is released.
- The pool-wide pool's limit never lets a held transaction go (it only refuses), so it needs no mirror.
- Age bound: `credit.pending_age_seconds` (600 s to 30 days, default a day) on the node's one-minute aging timer (`Engine.PruneAgedCreditTx`). Pending transactions only; no Prune.
- Optional part taken: a full set refuses a peer's transaction before `tx.Check`; an own one is still checked before it makes room.
- The two "Test to keep" items are in `pkg/engine/blue094_test.go`. The first one's last line holds in part: the spend is no longer `ErrDependsOnPending`, but the set checks it at the credit's head on the credit path, which a type 11 entry never moves, so it gets that head's answer (credit not claimed there) until S8-02 and S8-19. That is D357's two-view design, not this finding.
