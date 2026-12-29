# BLUE-093: the pending age bound runs on a timer, and a restart keeps each entry's age

| Field | Value |
| --- | --- |
| Fixes | RED-206 |
| Branch | `claude/project-thread-q8wxy9` (PR against `main`) |
| Base | `main` @ `9adacac` (Credit series round 57 Part A) |
| Code | `83d0b0f` |
| Decisions | D352 |
| Review | No wire change, no consensus change, no depth limit. One stored-format addition: pool-items log record kind 8 (White). Black C35: the timer is the age drop alone, so no pool entry or version loses its spare round; C7, C12.3 and C29 hold. |

## Summary

- **`creditpool.Series.PruneAged`**: in every pool, `dropAged` (the pending entries past `PendingAge` that no pending entry builds on, newest first), then `dropChains` (the credit chain drop, factored out of `Prune` unchanged: an entry stays while it is pending or a held pool entry names it, C7). It touches no pool history and leaves `fresh`, the turned-away count and the rest of the work to `Prune`. A pool it changes is marked so the next `Prune` judges it whole.
- **`seriesver.Holder.PruneAgedPools`** runs it on every held version and returns the versions that let something go. It drops no version.
- **Node timer** (`pkg/node/aging.go`): every `agingEvery` (one minute; the age's floor is ten minutes), `pruneAged` runs it for each series with batch versions and writes those versions' logs again (`compactPoolItems`). It stops on `Close`.
- **Ages kept across a restart**: a credit entry is logged as `store.KindCreditEntryAt` (8): its arrival time in unix nanoseconds, 8 bytes big-endian, then the entry. At start the time is passed back as `creditpool.Sender.At`. `holdPending` reads a zero time, or one later than now, as now. An old `KindCreditEntry` record, or a time that cannot be read (≤ 0), gives zero. So a missing or bad time never counts as past its age (C35.3).

## Tests

- `TestBlue093AgedPendingEntriesGoOnTheTimerAlone` (creditpool):
  - A young pending entry survives a tick.
  - Past its age, C2 and C1 go from the tip back and leave their chain.
  - D1, named by held pool entry P1, stays (C7).
  - P1 stays fresh through six ticks, and only a real `Prune` uses its spare round (C9.3, C23).
  - C1 sent again is taken as new and kept pending (C12.3).
- `TestBlue093ArrivalTimeSetsThePendingAge` (creditpool): an entry that arrived an hour ago goes at the first tick. With a zero time, or one 10 days ahead, the entry counts as arriving now and goes only 10 minutes later.
- `TestBlue093PendingAgeOnARunningNodeAndAcrossARestart` (node):
  - Below every pending bound, the timer's work lets the aged entry go and keeps the young one.
  - Sent again, the aged entry is taken as new.
  - After a restart past both entries' logged arrivals, both go at the start Prune.
- `TestBlue093TheTimerLetsAgedEntriesGo` (node): with a 10 ms timer, an open node lets an aged entry go with no call from the test.
- `TestS704PendingEntriesPastTheirAgeGoAndComeBack` and `TestC7*` pass unchanged.

Each of these reverts makes a test fail:

- `PruneAged` not dropping;
- start dropping the logged time;
- a zero time not read as now;
- a future time not read as now;
- `PruneAged` clearing the fresh set;
- the timer not calling `pruneAged`.

## Compatibility (for White)

A node with this change writes every credit entry it takes to `versions/SERIES/BATCH.log` as kind 8, not only pending ones. An older node reading such a log (a downgrade) leaves all kind 8 records out (`takePoolItem` does not know the kind), logs "pool items of a batch version left out on start", and writes the log again without them. Its pool entries are then replayed without their credit entries, so it fetches those again from peers (C7) and drops the pending ones until they are sent again. That is slower, never a fork: no rule changes, and what it fetches is checked as on arrival. Kind 5 records already logged are still read by this node, as arriving at start. White judges the downgrade path (Black, R57 D early read).

## Not done here

The series without batch versions (`engine`'s `credits` pools) are never pruned at all, before or after this change. The node keeps every credit series with versions, so this path holds no pending entries on a running node.
