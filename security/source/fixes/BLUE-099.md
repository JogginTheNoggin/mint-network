# BLUE-099: the batch-follow walk is cached and checked on every read, and a batch dropped at runtime shows in skipped

| Field | Value |
| --- | --- |
| Fixes | RED-218 |
| Branch | `claude/project-thread-fn4qce` (PR against `main`) |
| Base | `main` @ `2adf6ca` (Credit series round 76 Part A) |
| Code | `d9ce154` |
| Decisions | D435 |
| Review | No wire, byte-form, stored-format, setting or consensus change; no depth limit; no new limit. Black C45: the same answers as D427's walk on every path, checked on read against every input, lock order e.mu then the holder's, the skipped list current, nothing taken, checked, weighed or selected changes. |

## Summary

- **(a) Engine batch cache** (`pkg/engine/engine.go`): `batchCacheLocked` keeps what D427's walk (`batchWalkLocked`) gives: for each released batch named by number whether it is followed, the followed batches' pool ranges per series in the order named, and `BatchesNotFollowed`'s list. `batchHasLocked` is now a map lookup after `BatchOfPool`, and `eachBatchPoolLocked` reads the ranges, so `Follows`, `poolFor`, `unstated` (`Status`, `Tip`), `FollowedPools`, `ListedPools`, `EachFollowedPoolOf` and `FollowedCount` no longer walk every batch.
- **Checked on read** (C45.2): the cache is used only while its inputs are as they were: `followGen` (moved by `followRule`, which every follow call goes through, and by `AddSeries`), the number of batches named and the listed sections, and, for each series a batch is named in, the selected version (the same `*series.Series`) and the batches it holds (`Series.Batches`). A switch, a prune or an undrop that moves `Selected()` gives another series value; a release taken moves `Batches()`, also for an implied series with no batch versions, which takes releases into the same value. Any change rebuilds the cache on the next read. A rebuild reads each series' selected version and count first, then walks those same values, so a release or switch during it shows as a change next time.
- **(b) Node** (`pkg/node/node.go`, `switch.go`, `aging.go`): `noteBatchesNotFollowed` sets `skipped` to the engine's current list (under `skippedMu`) and logs each (series, batch, pools) once. It runs at start, in `switchVersions` (every selection change the node acts on: items, layers, rival releases, batch layers), on the one-minute aging timer, and on every `SkippedBatches` read, so the follow view's `skipped` is current: a batch dropped after a switch at runtime appears without a restart, and one followed again leaves it.
- D427's budget, order and whole-range count are unchanged; the walk's code is the same, now given the selected versions to read.

## Paths (Black C45)

- C45.1: every reader goes through `batchCacheLocked`; tests compare each answer with an uncached walk.
- C45.2: inputs above; no hook on a chosen call is relied on for the selection.
- C45.3: tests below.
- C45.4: the holder's lock is taken only under `e.mu` (`selectedLocked`, `Batches` is an atomic read); the engine never calls the node; the node polls.
- C45.5: `skipped` is the current list, bounded by the batches named; each key logged once.
- C45.6: nothing taken, checked, weighed or selected changes; the C44 sweep and the rival cursor are untouched; no new limit.

## Tests

- `TestBlue099BatchCacheAnswersAsTheWalkAfterEachChange` (engine): after each step every cached answer (`BatchesNotFollowed`, `Follows` of 6,100 pools, `FollowedCount`, `FollowedPools`, `ListedPools`, `EachFollowedPoolOf`) equals the uncached walk in `export_test.go`: start, a runtime switch to a larger rival, a switch back, a release taken onto the selected chain (before and after layers on it), a `FollowPool` that shrinks the budget, two prunes, a rule's `most` changed.
- `TestBlue099ReleaseIntoTheSameSeriesValue` (engine): an implied series with an issuer and no batch versions; releases of batches 1 and 2 move what batch 1 resolves to.
- `TestBlue099ManyBatchFollowsAreALookup` (engine), Red's test to keep: 4,096 batches of one pool, all followed by number. `Follows` of the last pool takes 264 ns (one batch: 206 ns; Red measured 442 µs), and `Status` over 4,096 pools 8.2 ms (32 batches: 7.1 ms; Red measured 0.9 s). Bounds: 5x a one-batch follow plus 2 µs, and 2x the 32-batch case plus 5 ms.
- `TestBlue099ASwitchAtRuntimeShowsInSkipped` (node), Red's test to keep: after batch layers select the rival inside the settle time, one log line names batch 1 and `SkippedBatches` names it with 2,049 pools and 95 left; a switch back empties it; a second switch lists it again without a second log line.
- `TestRED217*` (engine, node) pass unchanged.

Each of these mutations makes a test fail: no compare of the selected value; no compare of its batch count; no `followGen` move in `followRule`; the cache always taken; the ranges read for the wrong series; a full rebuild on every check (timing); no call in `switchVersions`; `skipped` appended to rather than set. Dropping the listed-sections compare alone fails nothing, because `followGen` moves on the same calls; it is kept as a second check.

## Not done here

- A callback from the engine to the node: the node polls instead (C45.4).
