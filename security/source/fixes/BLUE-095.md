# BLUE-095: the builder names the credit entry carrying the most transactions on a head

| Field | Value |
| --- | --- |
| Fixes | RED-210 |
| Branch | `claude/project-thread-h0luti` (PR against `main`) |
| Base | `main` @ `561bd89` (Credit series round 64 Part A) |
| Code | `e570ba6` |
| Decisions | D363 |
| Review | No wire, stored-format, setting or consensus change; no depth limit. Black C38: the choice is only what this node names in its own pool entry, reads what the entry carries and its arrival order (never its sender or a stated weight), and is deterministic. |

## Summary

- **`creditpool.Series.PlanPoolEntry`**: among the pending credit entries that extend a credit's head, `better` names the one with more transactions, then the one with the lower `pendSeq` (kept first). Before, it was the lowest `pendSeq` alone, so a stranger's empty credit entry (no key needed) sent first was named in every pool entry the node built.
- Nothing else changes: `makeRoom`, `AddCreditEntry`, `Prune` and selection are as they were. An empty entry is still kept pending and still selected when a heavier history names it.

## Paths (Black C38)

1. `PlanPoolEntry` only.
2. Owner plays no part: no sender is read. Tested both ways.
3. No stated weight or total is read (RK6.3): only `len(e.Txs)` and `pendSeq`.
4. Deterministic: `pendSeq` is unique per kept entry, so ties never fall to map order. Tested over 20 plans.

## Tests

- `TestBlue095AStrangersEmptyEntryNeverKeepsAPaymentOut` (engine): three cycles. In each, a stranger's empty entry on credit 1's head comes first, then the node builds its paying entry and a pool entry. The pool entry names the paying entry, and the payment leaves pending. Red measured the empty entry named in five of five cycles.
- `TestBlue095WhatAnEntryCarriesDecidesNotWhoseItIs` (engine): a peer's paying entry is named over the node's own empty entry that came first. Of two one-transaction entries, the first seen (a peer's) is named over the node's own later one, the same in 20 plans.
- `TestBlue095AHeavierHistoryNamingTheEmptyEntryStillWins` (engine): node b's own plan names the paying entry, yet b takes and selects a heavier peer history whose pool entry names the empty one (C9).
- `TestS802*` pass unchanged.

Each of these reverts makes a test fail:

- first seen alone (all three);
- the last seen as the tie-break;
- fewer transactions first.

## Not done here

- S8-03 (building choices, NP 10) will set the full rule; it must keep this property. Red suggests its RK6.3 test include an empty rival that arrived first.
