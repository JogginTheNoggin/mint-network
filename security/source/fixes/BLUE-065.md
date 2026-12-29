# BLUE-065: no switch the reload undoes, and every running pool routed

| Field | Value |
| --- | --- |
| Fixes | RED-171, RED-172 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `69ea367` (Credit series round 14 Part C) |
| Code | `db9bef8d` |
| Decisions | D273 |
| Review | No consensus change. The selection rule is unchanged: the node waits to act on a selection until the weight behind it survives a restart, and it routes more pools. |

## Summary

- **RED-171: a switch needs the restart's selection to agree.** `switchVersions` switches only when `Holder.Tip` (full weight) and the new `Holder.TipOnLayers` agree. `TipOnLayers` is what a start running the selected chain would select from the versions and batch layers alone, cached until a release, a batch layer or a Prune changes it. So pool weight held only in memory can no longer move the node into a reload that switches back and sets its own pools aside. The pool weight still keeps a lighter chain from being run (C13), and a disagreement is logged once per tip.
- **Rivals off the running chain.** `versions.json` and `sendReleases` now use `Holder.RivalsOf(running tip)`. Before, they used the versions off the selected chain, which would have dropped a rival selected on pool weight.
- **RED-172: every running pool routed.** A background worker in the node (`pkg/node/index.go`) calls the new `Holder.IndexStep` until it is done. Each step does bounded work under the versions' lock and takes no node lock. The running chain (passed in, since the versions may select another) and the selected chain are indexed whole, then rivals up to `Config.IndexRivals` (default 2^20). While indexing runs, an item of an unindexed pool id is `Unknown` with `Indexing` set and asks for nothing, so no ask is spent on a batch the node runs.
- **Not built:** parking items that arrive while indexing runs (they are dropped uncounted and taken when sent again). A start's `reselect` still weighs batch layers alone until G12.1 (the known D272 gap).

## Tests

- `pkg/node/blue065_test.go`:
  - `TestBlue065PoolWeightAloneDoesNotSwitch`: Red's case. Pool items for the rival are sent three times before and after two restarts. The node switches nothing, writes no void entries, and keeps its own pool store in place. The rival stays held. Batch layers on the rival then switch it, and two starts keep running the rival.
  - `TestBlue065RunningPoolsPastIndexPoolsAreWeighed`: a running batch of 1,100 pools. A pool entry and layer of pool 1,050 make no `WantBatchOf` ask, are taken once indexing reaches the pool, and the batch's pools weigh.
- `pkg/seriesver/blue065_test.go`:
  - `TestBlue065TipOnLayers`
  - `TestBlue065IndexStep`: 84 pool ids in steps of 16, then the item is taken. A rival stops at `IndexRivals`, past which an item asks again, unless it is named as the running chain, which is indexed whole.
- Each test fails when its guard is removed:
  - no `TipOnLayers` check: the pool entry switches;
  - rivals off the selected chain: the rival is lost over the restart;
  - no `Indexing` wait: a running pool asks `WantBatchOf`;
  - no worker: the pool is never indexed;
  - no rival cap: `IndexStep` does not stop.
