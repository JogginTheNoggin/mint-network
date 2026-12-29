# BLUE-114: grind jobs on a large series followed whole find the pools in use; the entry-grinding threads go

| Field | Value |
| --- | --- |
| Fixes | RED-236 items 1 and 2 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `47e0ee2` (Source round 103 Part A, CO-10, D623) |
| Decisions | D624 |

## Summary

1. **Pools in use.**
   - New `engine.PoolsInUse(id)` lists a series' pools in use on the credit path: those whose credit pools hold a pool entry, a credit entry or a pending credit entry, under any held batch version of the selected chain (new `creditpool.Series.TouchedPools`), and those holding a pending transaction per credit.
   - For a series of `ListAll` pools or more followed whole, `ListedPools` adds those pools (filtered by the follow rule, each once) to the pools followed by index or batch. The credit pools take the engine's lock to ask what it follows, so they are read with the lock let go.
   - Grind jobs (`Manager.targets`), status and p2p's start-up index all read `ListedPools`, so all three now see the pools in use.
   - When a job on such a series finds none, `idle` says "no pool of this series is in use yet", with a hint on how a pool comes into use, instead of "follow the pool".
   - Docs: `engine.md`, `creditpool.md`, `p2p.md` and the host comment.
2. **Leftovers.** `engine.Grind.EntryWorkers`, `entryWorkers()`, `grind.Plan.entryThreads` and `Origin.checksSeen` go. They served only the removed pool-wide entry grinding; credit and pool entries are built by `node.BuildPending`'s own search. `grind.md`'s Entries bullet and the `FEATURES.md` row are updated, and `opencl_test.go` no longer checks `entryThreads`.

Not done (Red's item 3, a note for CO-12e): naming `layer.GrindSearchChunk`, `weight.OfHashes` and `sim.Sim.Pool` in S10 or S15. That is left to Grey.

## Tests

- `engine.TestBlue114ListedPoolsOfALargeSeriesAreThoseInUse` (new): on a series of 70,536 pools followed whole, plus pool 3 by index, `ListedPools` lists only pool 3 at first. With claims pending in pools 3 and 70,000, it lists 3 and 70,000, each once. After pool 70,000's credit entry and pool entry, with nothing pending there, it still lists both. With `TouchedPools` left out of `PoolsInUse`, it fails ("PoolsInUse [3] without pool 70000").
- `grind.TestBlue114PendingJobWorksALargeSeriesFollowedWhole` (new): on that series, a pending job first waits with "no pool of this series is in use yet". With a claim pending in pool 70,000 it builds the credit entry and pool entry (2 entries), and the pool has a credit-path tip. With `ListedPools` not reading `PoolsInUse`, it fails, because the job never builds. With the new idle case off, it fails ("no followed pool matches").
