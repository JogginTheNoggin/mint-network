# BLUE-096: the builder ranks rivals on a head by the held pending transactions each includes

| Field | Value |
| --- | --- |
| Fixes | RED-211 |
| Branch | `claude/project-thread-h0luti` (PR against `main`) |
| Base | `main` @ `1f96b8c` (Credit series round 65 Part A) |
| Code | `a266b37` |
| Decisions | D366 |
| Review | No wire, stored-format, setting or consensus change; no depth limit. Black C39 (replaces C38's ranking, keeps its properties): the plan's choice only; the held tids read under `ctMu` before the credit pools' lock; owner-neutral; nothing stated read; an empty entry never beats a paying one. |

## Summary

- **`creditpool.Series.PlanPoolEntryHeld(k, held)`**: among the pending credit entries that extend a credit's head, `rank.better` names the one that includes the most of `held` (tids of the node's pending transactions per credit), then the one with more transactions, then the one kept first (`pendSeq`, unique per entry). `PlanPoolEntry(k)` is `PlanPoolEntryHeld(k, nil)`.
- **`Engine.BuildPoolEntry`**: `heldTIDs(id, pid)` collects, under `ctMu`, the tids the series' `mempool.Credits` holds for the credits of that pool, and releases `ctMu`. Then `PlanPoolEntryHeld` takes the credit pools' lock. D357's lock order holds.
- Before, D363's transaction count came first, so a co-holder of a credit could name a self-transfer of two portions over the entry holding another holder's pending payment, in any arrival order.

## Paths (Black C39)

1. The plan only: `makeRoom`, `AddCreditEntry`, `Prune` and selection are unchanged. An entry with no held transaction is still kept and taken.
2. Lock order: `ctMu` is taken and released before the pools' lock. A stale snapshot changes only what this node names.
3. Owner plays no part: no sender is read. Tested both ways.
4. Nothing stated is read: only the node's own pending tids, `len(e.Txs)` and `pendSeq`.
5. C38: an empty entry ranks (0, 0, seq), so it never beats a paying one. The BLUE-095 tests pass unchanged.

## Tests

- `TestBlue096ASelfTransferWithMoreTransactionsNeverKeepsAHeldPaymentOut` (engine): Red's cycle, three times. The node's entry with Alice's held payment (1 transaction) and Mallory's self-transfer of two portions (2 transactions, sent after) are pending on one head. Each pool entry names Alice's entry, and her payment leaves pending. Red measured Mallory's named in five of five cycles.
- `TestBlue096HeldPaymentsDecideNotWhoseEntryItIs` (engine): a peer's entry with both held payments beats the node's own with one. With the same held payments, a peer's first-seen entry beats the node's own later one, and 20 builds give the same pool entry.
- `TestBlue096AHeavierHistoryNamingTheSelfTransferStillWins` (engine): node b's own plan names Alice's entry, yet b takes and selects a heavier peer history naming Mallory's (C9).
- `TestBlue095*` and `TestS802*` pass unchanged.

Each of these reverts makes a test fail:

- the engine passing nothing held;
- transaction count ranked before held;
- the last seen as the tie-break;
- held tids read from the other pools' credits only.

## Not done here

- S8-03 (building choices, NP 10) will set the full rule; it must keep this ranking. Red suggests its RK6.3 test include a rival that carries more transactions but leaves out a held payment.
