# BLUE-088: a stated entry weight is kept only past its item's gate, and the oldest goes first with no scan

| Field | Value |
| --- | --- |
| Fixes | RED-198 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `7820535` (Credit series round 51 Part A) |
| Code | `0730041`, `b59bf47` (rework, Black #706) |
| Decisions | D341 |
| Review | No consensus change. No depth limit. A stated weight is never counted and never changes acceptance (B1.7). |

## Summary

- **`dispatch`** decodes a type 90 stated item (`wire.DecodeStatedItem`), takes the item as its own type, and keeps only the stat aside. Past the item's own gate (the credit item branch: `extOpen` or `Within`), the stat goes with the item to the inbox (`job.stat`, through `handleSafe`, `handle`, `handleCreditItem`).
- **`takeCreditItemFree`** keeps the stat once the item is taken for a pool this node holds (no error, result not `Unknown`), with the hash worked out for the item (`hashed`), then runs a pool entry's `checkPoolStat`.
- **`keepStatedItem`** (was `noteStatedItem`) keeps the stat only from a peer verified for the item's section (`peer.covers`), after the Total check.
- **`keepStatLocked`** keeps stats in arrival order (`peer.statQ`, `statKey`): at `maxStats` the oldest is looked at once (`dropStaleFrontLocked` skips keys whose stat is gone or noted again) and goes only if past `statTTL`, else the new stat is not kept; the order is compacted once it holds twice `maxStats`.

## Tests

- `TestBlue088StatsGoOldestFirstWithNoScan` (unit): full, a new stat is not kept while the oldest waits; four times the bound past it costs about what filling it did; past `statTTL` the oldest goes for a new one; the order stays bounded when stats are noted again.
- `TestBlue088AStatIsKeptOnlyPastItsItemsGate`: an unverified peer's stated items keep no stat; a verified peer's keep theirs, but not one for an entry of a pool not held.
- `TestALateHostLeavesASlowPeerForAQuickerOne` under `-race`: a first cut looked the pool up on the read loop and went past the bound in 18 of 20 runs (3 of 20 on `main`). Reworked (Black, #706): 15 runs of the same walk (`TestOrange080Failover`, slow) give the same bytes as `main` (values 1.30 to 2.09 MB on both).
- `TestS610*` pass unchanged.

Each of these reverts makes a test fail:

- no verified check;
- no pool-held check;
- a scan of the map when full;
- no eviction of the oldest past `statTTL`;
- no compaction of the order.
