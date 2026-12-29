# BLUE-055: routing a transaction by pool id without the walk under the engine lock

| Field | Value |
| --- | --- |
| Fixes | RED-158 (low to medium) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `01733ea` (Credit series round 4 Part C) |
| Code | `dd15fbd` |
| Decisions | D242 |
| Review | No consensus change: the series and pool a transaction routes to, and every check, are unchanged. The cache never changes a result (implied ids follow from the series id alone) and is bounded. No depth limit. |

## Summary

- `Engine.KeyOf` lists the series under `e.mu` (`known`) and asks each one, by `tx.CheckCredit`, without the lock (`seriesOf(ss, m)`). `WarmStored` works its series out the same way before it takes the lock.
- `series` id chain: up to `recentIDs` (16,384) ids worked out from a mark are kept by batch, beside the marks and the last answer; when full, one is let go. Transactions and entries over pools of many far batches walk from a mark once per batch, including `HandleTx`'s second `CheckCredit` and entry checks under the lock.
- Not built: Red's `pool_id` → (series, pool) map for followed pools (see D242: a whole-series follow would need every pool id worked out ahead, or an unbounded map).

## Tests

- `pkg/series/blue055_internal_test.go`: `TestBlue055RecentIDsSpareTheWalk` (asked 100 more times over four far batches, the old chain walked 183,200 more hashes; now none; every id exact; the cache stays within its bound).
- The lock change is a code read; the engine and p2p tests cover that routing is unchanged.
