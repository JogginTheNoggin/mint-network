# Credit-series Round 14, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 14 as it stands for Part D:

- `main` at `69ea367`:
  - #543: Round 13 merged. #540 (ORANGE-069), #541 (BLUE-064, D271) and
    Black's CREDIT-ROUND-13D.
  - #544: step 5a (D272). It does two things:
    - **One home per series' pools (C13.1).** A series with batch versions
      keeps every pool entry, credit entry and leveled layer in its
      `seriesver.Holder`, the running chain's included. The engine's
      second `creditpool.Series` now exists only for implied series.
    - **Batch layers move to their own log.** They move out of
      `versions.json` into `batchlayers.log`.
- Red's PR #545 (RED-171, RED-172). There are two findings:
  - a switch decided on pool weight is undone by the reload it needs;
  - the running chain's pools past `IndexPools` are unknown to the
    `Holder`.
- Orange's PR #546 (ORANGE-070: benchmarks and measurements of step 5a).
- Blue's PR #547 (BLUE-065, D273). There are three parts:
  - a switch needs the batch-layer-only selection to agree;
  - the rivals written and sent are those off the running chain;
  - every running pool is indexed by a background worker.

**Result: 10 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C13.1 is met.** Pool items of a series with versions go to the
  `Holder` and nowhere else, so the weight `batchver` selects on is every
  pool item the node holds. `Engine.CreditPools` is only for implied
  series, which have nothing to select between. After #547 the running
  chain's pools are all indexed, so none of its items is left out
  (RED-172).
- **Nothing outside tests feeds pool items yet.** `node.AddCreditEntry`,
  `AddPoolPage` and `AddLayer` have no wire or RPC caller. Today's chain
  selection on a live node is still batch layers only, as in Round 13,
  and the same on every node.
- **D273's switch gate is a delay, and it must go before the wire feeds
  pool items.** Pool items live only in memory until G12.1 keeps them in
  the stores. So the reload a switch needs would weigh without them and
  could switch straight back (RED-171). Blue's fix switches only when the
  full-weight tip and the batch-layer-only tip agree. That stops the
  flapping. But it also means a rival heavier only by its pools is never
  run, however much heavier it is. SB 7.2 and 7.3 say it must be run,
  and the owner's rule is that no node policy may make a heavier ledger
  unacceptable. Today it changes nothing, because no pool item reaches a
  live node. But it can't ship. See C14.
- **The restart gap in D272 is the same issue.** A start weighs batch
  layers alone until G12.1, so a restart could switch away from a chain
  heavier by its pools and void them. D272 itself says G12.1 must come
  first. C14 makes this a condition.
- **`batchlayers.log` only changes how layers are kept.** Each record is
  checked again on start as any batch layer is. A damaged file or a
  power cut costs only layers, which are fetched again (C7). Compaction
  drops only the layers of versions no longer held. A version held again
  has its layers asked for again (C9).
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both, so the
  series, batch and pool ids are unchanged. #546 and #547 merge with no
  conflict.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #543: #540, #541 and CREDIT-ROUND-13D merged | clear | As reviewed in CREDIT-ROUND-13D |
| 2 | #544, D272: `batchlayers.log` | clear | 73-byte records (series id, level, target, nonce), appended. On start each goes through `AddBatchLayer` again (strength, batch held). Compaction rewrites only the layers the versions still hold. A lost or damaged record is a lack of information |
| 3 | #544, D272: one home per series' pools (C13.1) | clear (C13.1 met) | `Engine.AddCreditEntry`, `AddPoolPage` and `AddLayer` route a series with versions to its `Holder`, by pool id, running chain included. The engine builds no second `creditpool.Series` for it. Selection reads `v.cp.Weight()` of the same pools |
| 4 | #544: implied series route by `PoolIndex` | clear | One version of each batch, nothing to select. A pool id it doesn't have is `ErrNotFollowed`, never `Invalid` |
| 5 | #544: C13.3 and C13.4 in the library | clear, with C14 | Every switch goes through `switchVersions` on the `Holder`'s selection, and `TestC13PoolWeightIsWeighedBeforeASwitch` checks that pool weight keeps a lighter rival from being run. The restart, though, weighs batch layers alone until G12.1. See C14 |
| 6 | #545, RED-171 and RED-172 (findings only) | clear | Both are latent until the wire calls the new entry points. Red asks for no rule |
| 7 | #546, ORANGE-070 | clear | Benchmarks and a measurement doc only, plus a bench helper that no longer needs `versions.json` to exist. No change to node code |
| 8 | #547, D273: switch only when `Tip` and `TipOnLayers` agree | clear for now, with C14 | It stops the switch-and-switch-back loop, and it never runs a lighter chain: when full weight keeps the running chain, nothing switches. `TipOnLayers` adds the selected chain first, which is what a start running that chain would do, so a switch it allows is not undone by the reload. But a rival heavier by pool weight alone is never run. That's fine only while no pool item reaches a live node. See C14 |
| 9 | #547: `versions.json` and `sendReleases` use `RivalsOf(running tip)` | clear | The selection can now differ from the running chain, so the rivals are those off the chain node.json runs. The selected rival is kept and passed on, not dropped |
| 10 | #547: `IndexStep` indexes the running chain's and the selected chain's pools first and whole, then rivals' up to `IndexRivals`. Items that arrive while indexing are `Unknown` with `Indexing` and ask nothing | clear | Fixes RED-172 (C13.1): every running pool is weighed. An item dropped while indexing is uncounted, not seen-listed, and taken when sent again or fetched (C8, C11). Past `IndexRivals`, a rival's pools stay lazy and ask as before (C10) |
| 11 | #547: the worker holds no node lock and stops at Close | clear | Speed and liveness only |

## Condition C14: pool weight survives a restart, and then moves the node (rest of step 5)

**What happens now.** Pool items are held in the `Holder`'s memory only.
A start weighs the versions on batch layers alone (D272). A switch is
made only when the batch-layer-only selection agrees with the full one
(D273). No pool item reaches a live node yet, so neither has any effect.

**Why it matters.** Once the wire feeds pool items, two things go wrong
unless pool weight survives a restart:

- **The gate never lifts.** A rival heavier only by its pools is never
  run. SB 7.3 says the node runs the strictly heavier version, and SB
  8.4 says it never refuses one. Nodes running this code would stay on a
  lighter chain whatever its weight, so the gate would make a heavier
  ledger unacceptable. That breaks the owner's rule.
- **A restart forgets pool weight.** A node running a chain heavier by
  its pools could restart, select a rival on batch layers alone, and
  void the heavier chain's pools.

Both make a node's chain depend on whether it restarted, not on the
ledger. Nodes with the same information would then disagree on the
heavier history.

**Condition.** Before the wire calls `node.AddCreditEntry`, `AddPoolPage`
or `AddLayer` (the rest of step 5):

1. **Pool items are kept (G12.1).** Every pool item a node takes in is
   kept in its stores and taken in again on start, before `reselect`
   decides. A lost item is only missing data, fetched again (C7).
2. **The gate is removed.** Once (1) holds, `switchVersions` switches on
   `Holder.Tip` alone. The `TipOnLayers` check may stay only as a check
   that the reload agrees, never as a refusal of a chain the full weight
   selects.
3. **No depth or count limit replaces it.** Nothing may stop the node from
   switching to a strictly heavier version: no limit on switches, on
   switch-backs, or on how far back the fork is.
4. **Test.** A running chain A and a rival B with equal batch layers.
   Pool items make B strictly heavier, and the node switches to B. It
   restarts, still runs B, and the B pools it was given are still there.
   Then more pool items make A heavier, and it switches back.

Black checks this in the review of the step that wires pool items to the
network.

## Notes

- **#546 and #547** don't conflict (`git merge-tree` is clean). They can
  merge in either order.
- **The batch-layer log and C12.** Compaction drops the layers of pruned
  versions. When a dropped version is taken again (C12), its layers must
  be asked for again (C9). That is already a carried condition.
- **Carried conditions:**
  - C1: met.
  - C3: the claim check at every level whose entry hashes weigh. C13.2
    (unfollowed pools counted) goes through it.
  - C4: met.
  - C5 to C7: hold.
  - C8: the wire, steps 5 and 6.
  - C9: a version held again has its layers and pools asked for again.
  - C10 and C11: hold. Items that are `Indexing` ask nothing and are
    never junk.
  - C12's wire parts: still open for step 5.
  - C13: C13.1 met; C13.2 is with C3; C13.3 and C13.4 are met in the
    library, with C14 for the restart.

  All still hold.

## How Black checked

- Read #543 and #544 on `main` at `69ea367`: D272, `pkg/engine/pools.go`,
  `AddSeries`, `pkg/node/pools.go`, `batchlayers.go`, `versions.go`,
  `switch.go`, and `creditpool.PoolIndex`. Checked them against SB 7.2
  to 7.4 and 8.1 to 8.4, and C1 to C13. Confirmed by search that no
  non-test caller uses `node.AddCreditEntry`, `AddPoolPage` or
  `AddLayer`.
- Read RED-171 and RED-172 (#545), ORANGE-070 (#546), and BLUE-065 with
  D273 (#547): `switchVersions`' gate, `runningTip`, `TipOnLayers`,
  `RivalsOf`, `IndexStep`, `index.go`, and `sendReleases`.
- On #546 and #547: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine` and
  `p2p`. Black's step 2 id tests ran again on both. `git merge-tree` of
  the two branches is clean.
