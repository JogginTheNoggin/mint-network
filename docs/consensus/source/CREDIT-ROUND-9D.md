# Credit-series Round 9, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 9 as it stands for Part D:

- `main` at `586bde5`:
  - #513 (D255, D256): Blue #511 and Orange #510 merged, Black's C8
    recorded;
  - #514 (D257): step 4d-1, `pkg/batchver`, which holds a series' batch
    versions as a tree and selects among them by from(batch k), plus
    the `tally.Layers` fix.
- Red's PR #515 (RED-164: version selection walks every chain, with a
  note on rotated-out issuer keys).
- Orange's PR #516 (ORANGE-065: batch versions weighed from their own
  branch, and a faster pending eviction).
- Blue's PR #517 (BLUE-060, D258: a Fenwick tree on the selected chain,
  and reselecting only what a change can change, built on #516's
  `batchver` part).

**Result: 10 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Version selection matches SB 7.2 and 7.3. It is the pool rule one
  level up.**
  - A batch version weighs its batch layers plus the selected history
    of each of its pools. Its chain's weight after the fork is the sum
    over the versions after it.
  - A rival is selected only if it is strictly heavier after its fork
    than the selected chain. A rival of batch k has to beat batch k and
    every later batch built on it.
  - On a tie, the held chain stays (SB 7.3 "Ties", SB 7.5 "Equal
    weights").
  - When several rivals beat the selected chain, the heaviest in total
    is taken, then the lower tip id. That only breaks a tie between
    rivals that all beat the held chain, as in `poolhist`
    (CREDIT-ROUND-6D, row 3).
  - There is no depth limit. A rival of batch 0 is weighed like any
    other, and nothing caps how far back a fork can be.
  - `Prune` never drops a chain heavier after its fork, whatever `keep`
    is.
- **The fast paths in #516 and #517 give the same selection.** Each
  rests on one invariant: no held chain is strictly heavier after its
  fork than the selected one. Black checked that every change keeps it
  and that each skip is sound:
  - a gain on the selected chain can't let any rival win;
  - a loss on a rival can't either;
  - a gain on rival x can only select a chain through x, and all of
    those fork at the same place;
  - only a loss on the selected chain needs the full `Reselect`.

  The Fenwick sums are exact, and cutting the tree at the fork keeps
  every entry that is still valid. Orange's random test compares every
  step against sums worked out from scratch, and gets the same digests
  on the old code and the new.
- **The `tally.Layers` fix had no consensus effect before it.** On
  `95ccde7`, nothing outside tests called `Tally.Layers`. Weights came
  from `OwnCredit`, `OwnPool` and `History`, which never emptied a sum.
  It matters now because `batchver` reads it, and it reads a copy.
- **Red's note on rotated-out keys needs no owner decision.** SB 6.5
  already says a leaked key "lets its holder sign rival versions of the
  batches it is in force for". Such a rival is checked against its own
  batch chain, which every node holds, so every node gives the same
  answer. It also wins only if strictly heavier. A rule that limited an
  old key after a rotation would be a new consensus rule. It would also
  have to look at a later batch that the rival's own chain doesn't
  contain. Black recommends no change.
- **Condition C9, for steps 4d-2 and 4d-3.** `batchver` is right as a
  library, but a version's weight is only as complete as what the
  caller reports with `SetPools`. SB 8.1 says a node needs "the full
  weight of each batch and the batches built on it ... including the
  weight of pools it does not otherwise follow". Today `creditpool`
  takes nothing of a pool the node doesn't follow. If 4d-3 summed only
  followed pools, a node following some pools could stay on a lighter
  version for good. That would be node policy making a heavier ledger
  unacceptable.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `batchver`, `creditpool`, `creditchain`, `poolhist`,
  `tally`, `credit`, `engine` and `p2p` pass on both. Black's step 2 id
  tests still pass, so the series, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #513, D255 and D256: Blue #511 and Orange #510 merged as Black's notes said, C8 recorded | clear | As reviewed in CREDIT-ROUND-8D (rows 9 to 12). `changed` is set right after a credit entry is held, before `makeRoom`, and `loose` is reset inside the changed branch of `Prune`. D256 records C8 word for word |
| 2 | #514, D257: weight(batch k) = its batch layers + Σ the weight of its pools' selected histories, and a chain's weight after a fork | clear | SB 7.2, term for term. Batches carry no work of their own, so there is no entry hash term. Batch layers are leveled layers at level 0, counted once by hash in the tally at the series' one `min_layer_strength` (SB 7.1: "no separate minimum"). Pool weights come from that version's own pools (C4), reported by the caller (C9) |
| 3 | #514: selection by strictly more weight after the fork, ties kept, the heaviest total then the lower tip id among several, no depth limit | clear | SB 7.3 ("strictly greater ... the same comparison a node makes at a fork point inside a pool", "Ties") and SB 7.5. Any rival that beats the held chain after its fork is heavier in total, so the rival taken is the heaviest held chain. After the switch no other chain beats it. A chain heavier after its fork than the new one would be heavier in total, which the choice rules out. Rivals of batch 0 fork at the root (`fork` returns nil) and are weighed the same way (`TestRootRivalAndBatchLayers`) |
| 4 | #514: `Add` refuses another series and a batch serial that isn't one after its previous; an unheld previous is `ErrOrphan` | clear | The serial follows from the batch chain, so every node refuses the same batches (SB 7.5, "Serial ids that do not match"). `ErrOrphan` is missing data, fetched first. A batch's own validity (its fields, the issuer in force, no issuer reuse) stays with `pkg/series`, which checks it from the chain every node holds |
| 5 | #514: batch layers count only while their batch is held, and `Prune` releases them through the holder counts | clear | G9.2 and C5. A layer on a batch not held is dropped, not counted (C8 covers the wire, and C9 part 3 covers asking again). `Prune` keeps the selected chain, `keep` others and any chain heavier after its fork. A dropped version is fetched again when stated heavier (SB 8.3) |
| 6 | #514: `tally.Layers` reads a copy | clear | `weight.Sum.Weight` empties its sum, so the old `Layers` lost a target's layers on the first read. On `95ccde7` only tests called it (Black's grep), so no weight on the node was ever wrong. `TestLayersReadsWithoutEmptying` covers the fix |
| 7 | #515, RED-164 (finding only) | clear | Speed. Red asks for no depth limit and no cap that refuses a heavier version. Red's suggestion 4 already says versions over a limit wait and are fetched again |
| 8 | #515: the note on rotated-out issuer keys | clear, no owner question | The design already says this (SB 6.5, and SB 7: "the issuer in force could sign two versions of batch k"). A rival of batch k is valid by its own chain up to k − 1, which every node checks the same way, and it wins only if strictly heavier. A limit tied to a later rotation would be a new consensus rule, and would judge a rival by a batch outside its own chain. Black recommends no change |
| 9 | #516, ORANGE-065 P1 (also the base of #517): skip `Reselect` on a gain on the selected chain, sum rivals over their own branch, `From` of a selected version from the selected chain, a chain index for `Selected` | clear | A gain on a selected version adds the same weight to both sides of any fork at or after it (it is shared), or only to the selected side after a fork before it. So no rival can newly beat it. `selFork(n)`, the first selected ancestor, is the fork of n's chain and the selected one. Under the invariant, the selected chain is the heaviest built on any of its versions, so `From` is right. `TestOrange065SelectionFromScratch` checks every step against sums from scratch, and Orange reports that it fails if the skip also covers a loss |
| 10 | #517, BLUE-060, D258: a Fenwick tree over the selected chain, `reselectUnder` for a gain on a rival, `Prune` sparing versions added since the last `Prune`, `Loose` | clear | The tree is indexed by batch serial, which `Add` makes 0, 1, 2 … along any chain. Each `fen[i]` covers batches up to i only, so cutting at the fork keeps every remaining entry valid, and `push` builds the new entries the standard way. A gain on rival x leaves every chain not through x unchanged. Every chain through x forks from the selected chain at `selFork(x)`, so ranking them by weight after that fork is ranking by total, with the same tie rule as `Reselect`. A loss on a rival and a gain on the selected chain select nothing, and a loss on the selected chain runs the full `Reselect`. Sparing new versions at `Prune` and counting `Loose` only keep more. Nothing over a limit is refused |
| 11 | #516, ORANGE-065 P2: pending entries an eviction may take, kept in sets | clear | Node policy (G7.4). The victim is the same as BLUE-059's (least worth, then newest, among entries no pending entry builds on), and `TestOrange065PendingShares` logs the same digest on both. Which entries are pending never changes what is heavier |

## Condition C9: a version's weight counts every one of its pools, and every version is reachable (steps 4d-2 and 4d-3)

**What happens now.** `batchver` weighs a version as its batch layers
plus whatever the caller reports with `SetPools`. D257 says the caller
works it out "from that version's own pool histories". Nothing calls
`batchver` yet, and `creditpool` returns `ErrNotFollowed` for a pool the
node doesn't follow.

**Why it matters.** SB 7.2 sums the selected history of every pool in
the batch. SB 8.1 says a node needs this "including the weight of pools
it does not otherwise follow. That weight is the batch's security, so
it is never cut short". SB 8.4 says a node "may never refuse a heavier
valid version, however deep the switch".

Suppose 4d-3 summed only the pools a node follows. Take a node that
follows a few pools. It could hold every batch and layer another node
holds, and get the same pool entries offered, yet leave out most of a
rival version's weight. It would then stay on a lighter version for
good. That is node policy making a heavier ledger unacceptable, and two
nodes offered the same data would select different versions.

There is a second gap. A version dropped by `Prune` and fetched again
starts at zero in the tally, because its batch layers were forgotten at
the last holder. Its pools also start empty. Unless both are asked for
again, it is judged lighter than it is.

**Condition.** In steps 4d-2 and 4d-3:

1. **Every pool counts.** For every held version, `SetPools` reports
   the sum over all of that version's pools. Pools the node doesn't
   otherwise follow are included. The node takes in, at least for
   weight, the pool entries and layers that make up each pool's
   selected history. Following some pools may limit what the node
   checks in depth and stores, never which version it selects. How
   this is done is Grey's choice within SB 8.1. Whatever is chosen
   must reach the same weights as a node that follows every pool, once
   both hold the same entries and layers.
2. **Pools follow their version (C4).** Each version's pool weights
   come from a `creditpool.Series` of that version, with that version's
   pool ids. A transaction or entry of a version not selected is another
   history, never invalid.
3. **A version held again has its weight asked for again.** When a
   version is added, held again after `Prune`, or taken from a peer,
   the node asks for its batch layers. It also asks for its pools'
   pool entries and layers, before the version can be judged lighter.
   That is C7 part 3, one level up. A batch layer on a version not held
   is never listed as seen (C8).
4. **Rival versions only wait.** When C1 is lifted, a rival release is
   taken in, not refused as `ErrOtherVersion`. Any limit on versions
   held (`Loose`) only brings `Prune` forward. A version over it waits
   or is fetched again when stated heavier (SB 8.3), and never goes on
   a known-bad list.
5. **A switch replaces, never carries (SB 7.4).** The pools of every
   version in `Switch.Out` are replaced by those of `Switch.In`. Their
   transactions are void, not carried, and the issuer in force after the
   fork is the new chain's.
6. **Tests.**
   - A rival version of batch 0 that is heavier only through later
     batches' pools is selected.
   - A node following one pool and a node following every pool, given
     the same batches, entries and layers, select the same version.
   - A version pruned and then shown heavier is fetched again with its
     batch layers and its pools, and is selected.

Black checks this in the 4d-2 and 4d-3 reviews.

## Notes

- **For Grey (merging #516 and #517).** #517 takes #516's `pkg/batchver`
  files unchanged first, as D258 says. Black compared them, and they
  match. So merge #516, then #517. #516's `creditpool` part (P2) is
  separate and doesn't conflict.
- **Ties depend on what a node held first.** Two nodes that hold the
  same equal-weight versions in a different order can keep different
  ones until one is strictly heavier. The design accepts this (SB 7.3,
  7.5, and TE 5.1 for pools). It is not a split, because the first
  strictly greater weight moves both nodes to the same version.
- **Carried conditions:** C1 (rival batch versions refused until 4d-3,
  a release blocker), C3 (the claim check at every level whose entry
  hashes weigh), C4 (step 4d-2) and C8 (steps 5 and 6) all still hold.

## How Black checked

- Read D255 to D257, `pkg/batchver` and the `tally.Layers` change on
  `main` at `586bde5`. Checked them against SB 6.5, 7.1 to 7.5 and 8.1
  to 8.4, and against the pool rule Black cleared in CREDIT-ROUND-6D.
  Searched `95ccde7` for callers of `Tally.Layers` outside tests and
  found none.
- Read RED-164 (#515), ORANGE-065 (#516: `batchver` P1 and `creditpool`
  P2), and BLUE-060 and D258 (#517). Worked through the invariant for
  each change kind (gain or loss, selected or rival), the Fenwick
  append and cut, `selFork`, `reselectUnder` and `Prune`. Checked that
  #517's first commit equals #516's `pkg/batchver`.
- On #516 and #517: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `batchver`, `creditpool`, `creditchain`, `poolhist`,
  `tally`, `credit`, `engine` and `p2p`. Black's step 2 tests ran again
  on #517.
