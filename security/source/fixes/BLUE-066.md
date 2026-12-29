# BLUE-066: the pool item logs hold what the pools hold

| Field | Value |
| --- | --- |
| Fixes | RED-173 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `69daa27` (Credit series round 15 Part C) |
| Code | `4c9c421d` |
| Decisions | D275 |
| Review | No consensus change. This changes only what a node keeps on disk and when it prunes its pools. |

## Summary

- **Logs are rewritten after every prune of a version's pools.** This happens in three places:
  - after `Holder.Prune` in `TakeRival`;
  - when a credit entry reports `PruneDue`, which prunes that version's pools alone (new `Holder.PrunePools`);
  - after a start takes a log in again, which then prunes that version's pools.

  The rewrite keeps only the credit entries and pool entries the pools still hold, and the layers whose targets they hold. It reads the old file once for the locations of what is kept, then copies the records one at a time (`store.RewriteFunc` with `ReadAt`).
- **Turned-away credit entries are still written.** A pool entry may name one later, and after a restart that pool entry would be `Missing` if the credit entry were not in the log. Each turned-away entry stays in the log only until the next prune, which `MaxPending` bounds through `PruneDue`.
- **Logs of versions not held are removed on start.**
- **No conflict with Orange.** ORANGE-071's early return in `switchVersions` is untouched.

## Tests

- `pkg/node/blue066_test.go`, `TestBlue066PoolItemLogsKeepWhatThePoolsHold`. The test sets `MaxPending` 40 and sends 300 rival first entries for one pool.
  - The log stays within the pending set plus `MaxPending` plus the pool entry, not 300 records.
  - A pool entry naming a turned-away entry is still held after three restarts.
  - Each start leaves only what is held in the log.
  - Sending the same 300 entries again after each start does not grow the log past the bound.
  - A log of a version that is not held is removed.
- Each of these changes fails the test:
  - no rewrite after a start;
  - no prune on `PruneDue`;
  - not writing turned-away entries (the pool entry is lost);
  - not removing logs of versions not held;
  - a rewrite that keeps everything.
- The rewrite after `Holder.Prune` uses the same code. No test reaches it, because it needs `PruneAfter` rival releases first.
