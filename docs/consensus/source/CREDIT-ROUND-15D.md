# Credit-series Round 15, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 15 as it stands for Part D:

- `main` at `69daa27`:
  - #549: Round 14 merged. #546 (ORANGE-070), #547 (BLUE-065, D273) and
    Black's CREDIT-ROUND-14D.
  - #550: step 5b (D274). Each batch version keeps its pool items in its
    own log, `versions/SERIES/BATCH.log`. They are taken in again on
    start before the versions select. Every log of the series is on disk
    before node.json names a new chain. D273's switch gate is removed, so
    the switch acts on `Holder.Tip` alone (C14).
- Red's PR #551 (RED-173: the pool item logs kept every credit entry
  ever taken, and were never written again).
- Orange's PR #552 (ORANGE-071: a series already switching skips the
  switch work until the reload).
- Blue's PR #553 (BLUE-066, D275: the pool item logs are written again
  after every prune, keeping what the pools hold).

**Result: 12 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **C14 is met.**
  - Pool items survive a restart (C14.1). Every item a version holds is
    logged, and taken in again through the same checks before
    `reselect`.
  - The gate is gone (C14.2). `switchVersions` switches on the full
    weight. `TipOnLayers` only writes an Info line saying the pools
    decided it.
  - Nothing replaced the gate (C14.3): no switch, switch-back or
    fork-depth limit.
  - `TestC14PoolWeightSwitchSurvivesRestart` is C14.4's test.

  A chain heavier only by its pools is now run, across restarts too.
- **A restart weighs what the process before it weighed.** The items
  logged are those a version holds: not `Known`, not `Deferred`, not
  `Missing`. A `Missing` or `Deferred` item holds nothing and comes back
  when given again. The start's prune after the replay uses the same
  `Prune` cleared in Rounds 8 and 9: it never drops a history heavier
  after its fork, and drops a credit entry only when nothing held or
  pending names it. So it drops no weight that selection counts.
- **Logs are durable where it matters.** The logs are synced before
  node.json is written for a switch, so the reload has the items that
  selected the new chain. A rewrite goes through a temporary file, a sync
  and a rename (`store.RewriteFunc`). An item lost between switches is
  only not held, and fetched again (C7).
- **The version logs sit apart from `pools/`.** A void (SB 7.4) moves
  the old chain's pool stores, never a version's items. The chain left
  behind keeps its log as a rival, so it can be weighed again.
- **BLUE-066 and ORANGE-071 are storage and speed.** What's kept and
  rewritten tracks what the pools hold, plus credit entries turned away
  since the last prune. That way a pool entry that later names one still
  finds it after a restart. Logs of versions not held are removed on
  start. Those versions are fetched again when stated heavier (SB 8.3,
  C12).
- **The wire still doesn't call the pool item methods.** That is step 6.
  C14 had to hold first, and now it does. The wire's own conditions
  carry forward (Notes).
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `store`, `batchver`, `seriesver`, `series`,
  `poolentry`, `creditpool`, `creditchain`, `poolhist`, `tally`,
  `credit`, `engine` and `p2p` pass on both. Black's step 2 id tests pass
  on both, so the series, batch and pool ids are unchanged. #552 and
  #553 merge with no conflict.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #549: #546, #547, CREDIT-ROUND-14D merged | clear | As reviewed in CREDIT-ROUND-14D |
| 2 | #550, D274: each version's pool items in `versions/SERIES/BATCH.log` (record kinds 5 to 7) | clear | `keepResults` logs only items the version holds (not `Unknown`, `Known`, `Deferred` or `Missing`). A pruned version loses its log and is fetched again when stated heavier (SB 8.3). New record kinds in a local log are not wire or consensus bytes |
| 3 | #550: logs taken in again before `reselect`, parents first, then in the order taken | clear (C14.1 met) | `takePoolItem` runs each record through the same `Holder` checks. One that no longer checks is left out and logged, a lack of information. Order taken keeps a credit entry before the pool entry that names it, and a target before its layers |
| 4 | #550: every log synced before node.json names a new chain | clear | The reload has the items that selected it, so it selects the same chain. Between switches a lost item is only not held (C7) |
| 5 | #550: the switch gate removed, switch on `Holder.Tip` alone | clear (C14.2 and C14.3 met) | No refusal, limit or count takes its place. `TipOnLayers` is only logged. `TestC14PoolWeightSwitchSurvivesRestart` switches on pool weight, restarts, still runs that chain, and switches back when the other side gets heavier (C14.4) |
| 6 | #550: ORANGE-070 P2, the batch layer log's compaction streamed through `RewriteFunc` | clear | Same records kept, written one at a time. The rewrite is a temporary file, a sync and a rename |
| 7 | #551, RED-173 (finding only) | clear | Storage and start time. Red asks for no rule |
| 8 | #552, ORANGE-071: a series already switching returns early from `switchVersions` | clear | After a switch, node.json names the new chain and the reload selects again on everything held. The early return skips only repeated work, the same as the later `switched` check |
| 9 | #553, D275: a version's log written again after each prune, keeping what its pools hold | clear | `HoldsCredit`, `HoldsPool` and `Tally.Holders` decide what is kept. The pools already decided that, so the log matches memory after the prune. Pruning only delays (C7) |
| 10 | #553: credit entries turned away by the pending set are still logged until the next prune | clear | A held pool entry may name one later. Without it in the log, that pool entry would be `Missing` after a restart, and the restart would weigh less than the process before it (C14). Bounded by `MaxPending` through `PruneDue` |
| 11 | #553: the start prunes after taking a log in; logs of versions not held are removed on start | clear | The prune is the same as on arrival and never drops a heavier history. A version not held is fetched again when stated heavier, with its layers and pools asked again (C9, C12) |
| 12 | #553: `Holder.PrunePools` prunes one version's pools when a credit entry reports `PruneDue` | clear | Same `creditpool.Prune`, on one version. Selection reweighs as after any prune |

## Notes

- **#552 and #553** merge cleanly (`git merge-tree`), in either order.
- **For step 6 (the wire calls the pool item methods).** Black will check
  these then:
  - **C3 and C13.2:** pools the node doesn't follow are counted through
    the claim chase.
  - **C8:** nothing uncounted, `Missing`, `Deferred` or `Indexing` goes
    on a seen or known-bad list.
  - **C10 and C11:** an unknown pool id, or one not yet indexed, is asked
    for and never counted as junk before that.
  - **C12, the wire parts:** a `Dropped` version stated heavier is taken
    again. `ErrRivalWaiting` asks for the previous batch and walks back.
    No repeat count may cut off a peer stated heavier before the chase
    has asked it.
- **Carried conditions:**
  - C1, C4, C13.1 and C14: met.
  - C3 and C13.2, C8, C10, C11, and C12's wire parts: step 6.
  - C5 to C7 and C9: hold.

  All still hold.

## How Black checked

- Read #549 and #550 on `main` at `69daa27`: D274, `pkg/node/poolitems.go`
  (`keepResults`, `loadPoolItems`, `takePoolItem`, `syncPoolItems`),
  `switch.go`, `node.go`'s start order, `batchlayers.go`, and
  `store.RewriteFunc`. Checked them against SB 7.2 to 7.4 and 8.1 to
  8.4, and C1 to C14. Checked `creditpool`'s `Missing`, `Deferred` and
  `Prune` contracts against what is logged and replayed.
- Read RED-173 (#551), ORANGE-071 (#552), and BLUE-066 with D275 (#553),
  including `compactPoolItems`, `poolItemsKept`, `prunePoolsDue`,
  `removeUnheldPoolItems` and `Holder.PrunePools`.
- On #552 and #553: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `store`, `batchver`, `seriesver`, `series`,
  `poolentry`, `creditpool`, `creditchain`, `poolhist`, `tally`,
  `credit`, `engine` and `p2p`. Black's step 2 id tests ran again on
  both. `git merge-tree` of the two branches is clean.
