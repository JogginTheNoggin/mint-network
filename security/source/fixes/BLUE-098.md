# BLUE-098: the margin read looks up conflicts by branch, and the spends index is a set

| Field | Value |
| --- | --- |
| Fixes | RED-216 |
| Branch | `claude/project-thread-h0luti` (PR against `main`) |
| Base | `main` @ `d7ed13d` (Credit series round 71 Part A) |
| Code | `6c066c9` |
| Decisions | D398 |
| Review | No wire, byte-form, stored-format, setting or consensus change; no depth limit. Black C42.1 (same answers, linear cost, O(1) drop, no cap, nothing else changes) and C42.2 (the margin's scope in docs). |

## Summary

- **`Pool.rival`**: the conflicting spends are grouped by branch (`branchConflicts`: positions sorted, running lowest tid). Each held tip walks `y.br.base` and calls `lowestUpTo(y.pos)` per branch. Cost: conflicts·log + tips·forks·log, where it used to be conflicts × tips × forks.
- **`Pool.spends`**: `map[spendKey]map[spender]struct{}`. `indexSpends` adds or deletes one `(n, tid)` per key in O(1).
- **C42.2**: `rpc.MarginReply` and `docs/modules/rpc.md` say that a missing margin means no rival on the transaction's own inputs is held, not that the payment is safe. The bar is the safe bound (PP 7.5).

## Tests

- `TestBlue098ManySiblingRivalsReadInLinearTime`: 16,000 siblings. `Settle` takes 24 ms (bound 50 ms; Red measured 1.53 s) and names the same rival as `RivalPairs`, the pairwise read kept in `export_test.go`. Two Prunes take about 250 ms, the same as on `cd43cc9` before D393. The index is left holding one spender per kept entry.
- `TestBlue098ALeafUnderTwoConflictsOnTwoBranchesCountsOnce`: the conflicts on two branches or on one, with the lower tid on either side. The tip is counted once and named with the lower tid, as the pairwise read does.
- `TestBlue098BranchConflictsLowestUpTo` (internal): random positions, checked against a scan.
- The timing bounds scale 15x under `-race`.
- The `TestS806*` margin tests and `TestRed212*` pass unchanged.

Each of these mutations makes a test fail: the tip's own position left out; no running lowest tid; positions not sorted; the first branch's tid taken instead of the lowest; the walk stopping at the first branch without a conflict; a drop leaving its spenders; positions off by one.

## Not done here

- A cache of the rival per (pool, tid), and a cap on the count (both optional in Red's suggestion and C42).
