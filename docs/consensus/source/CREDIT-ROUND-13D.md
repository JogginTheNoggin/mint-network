# Credit-series Round 13, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 13 as it stands for Part D:

- `main` at `bf69e43`:
  - #537: Round 12 merged. D268 (BLUE-063), D269 (ORANGE-068 P1, with
    Black's C12 recorded), and Black's CREDIT-ROUND-12D.
  - #538: step 4d-3b-2 (D270). The chain a node runs is the one its
    batch versions select by from(batch k). When they select another
    chain, the node writes `versions.json` (with the batches moved out
    marked void), then node.json, and reloads. The next start sets the
    void batches' pool stores aside. Batch layers are kept in
    `versions.json` and checked again on start. `POST
    /v1/series/batch-layer` gives the node a batch layer.
- Red's PR #539 (RED-170: `applyVoid` trusted the void entries in
  `versions.json` and cost one directory match per pool).
- Orange's PR #540 (ORANGE-069: the pool directory is read once, and
  `versions.json` is written under its own lock).
- Blue's PR #541 (BLUE-064, D271: void entries are checked against the
  held releases and cost only the stores on disk). Its first commit is
  #540's `pkg/node` change, byte for byte.

**Result: 11 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C1 is met.** The running chain is now the one SB 7.3 selects:
  strictly heavier from(batch k), with ties keeping the held chain. The
  `Holder` is built from node.json's chain first, so "held" means the
  chain the node runs, after a restart too. Batch layers are kept and
  re-checked, so a restart selects the same chain. Two nodes with the
  same releases and the same batch layers run the same chain. C1 was a
  release blocker. It no longer is.
- **A switch voids per SB 7.4 and deletes nothing.** The pool stores of
  the batches moved out are set aside under `pools/SERIES/void/BATCH/`.
  The new chain's pools start from what that chain holds and are fetched
  again (C7). Each crash point leaves either the old chain running with
  nothing set aside, or the new chain running with its voids applied.
- **The weight compared today is batch layers only.** Nothing feeds pool
  entries, credit entries or leveled layers into the `Holder`'s version
  pools yet. That waits for step 5, when the wire carries them. So every
  version's pool weight is 0 on every node. That is a lack of
  information, applied the same way everywhere, so it is not a hard fork.
  But two things must be right when step 5 feeds them. First, the
  running chain's pool weight must reach the `Holder`. The engine has a
  second `creditpool.Series` for each series (`Engine.CreditPools`, under
  the base series), which no caller uses yet. Second, a switch must never
  void a chain heavier by SB 7.2 because its pool weight sat somewhere
  selection doesn't look. See C13.
- **D270 defers the wire parts of C10, C11 and C12 to step 5.** That is
  right: they need items and stated weights that only the wire brings.
  What holds now is enough for now. A dropped or waiting rival is never
  invalid for it. `Holder.AddRelease` takes a dropped version again.
  `Prune` keeps any version heavier after its fork.
- **BLUE-064 and ORANGE-069 change only which local files move, and how
  fast.** A void entry is now taken only for a batch held off the running
  chain, with that release's own pool range. Stores are set aside, never
  deleted, and are fetched again from peers. No validity or selection
  reads them.
- **Tests.** `go vet` and the full suite pass on both PR branches. With
  `-race`, `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both, so the
  series, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #537: D268, D269 and CREDIT-ROUND-12D merged, C12 recorded | clear | As reviewed in CREDIT-ROUND-12D. D269 restates C12 and the C1 note |
| 2 | #538, D270: the running chain is the one the batch versions select | clear (C1 met) | `switchVersions` runs `Holder.Selected()` when its tip differs from node.json's. Selection is `batchver`'s, cleared in Round 9: strictly heavier from(batch k), ties keep the held chain, no depth limit. `seriesver.New` adds node.json's chain first, so the held chain is the running one. The result depends only on releases and batch layers |
| 3 | #538: what the selection weighs | clear, with C13 for step 5 | Batch layers count. No caller feeds the version pools (`AddPoolPage`, `AddCreditEntry`, `AddLayer`), so pool weight is 0 for every version on every node. That is equal on all nodes with the same information, so it is not a hard fork. Step 5 must feed each version's pools, the running chain's included, into the `Holder` before a switch depends on them. See C13 |
| 4 | #538: void pools (SB 7.4) | clear | The batches after the fork are written void with the new tip, and their stores are set aside on the start that runs that tip, before any pool opens. Nothing carries over, nothing is deleted, and the pools are fetched again (C7). An entry for a tip node.json doesn't run is dropped, and the start switches again if the versions still select it |
| 5 | #538: `ErrSwitching` until the reload; node.json not written back | clear | A release of that series is refused until the reload. It is a delay, logged and never an offence (`takeRelease` returns nil). A rival taken meanwhile goes into the `Holder`, and the reload selects again on everything held |
| 6 | #538: batch layers kept in `versions.json` and re-checked on start | clear | Each one goes through `AddBatchLayer` again (strength, target held). A damaged file can only lose layers, a lack of information |
| 7 | #538: `POST /v1/series/batch-layer` | clear | The node's own authenticated RPC. The layer is checked as any batch layer is. It counts only on a held batch (C9.3) |
| 8 | #538: `Prune` remembers dropped ids in the order taken | clear | Changes only which ids stay in the `RememberDropped` window. `Dropped` only delays (C12) |
| 9 | #538, D270: C10, C11 and C12's wire parts deferred to step 5 | clear, carried | They need pool and credit entries, layers and stated weights, which only step 5's wire brings. What applies now holds (summary) |
| 10 | #539, RED-170 (finding only) | clear | Local stores and start time. Red asks for no rule and checked the crash points |
| 11 | #540, ORANGE-069: the pool directory is read once; `versions.json` is written under `versionsFileMu` | clear | The same stores move. The file write no longer holds `versionsMu`. `writeVersionsEntry` keeps the void entries already in the file, so a timed write between a switch and the reload keeps them. A mark made during a write starts the next one |
| 12 | #541, BLUE-064, D271: a void entry is taken only for a held batch off the running chain, with that release's pool range | clear | A running-chain batch, or one not held, moves nothing. The range comes from the held release, which was checked in full when taken. The loop is over the stores on disk. Only local files move, never deleted, and they are fetched again |

## Condition C13: every version's pool weight is in the selection (step 5)

**What happens now.** `batchver` weighs a version as its batch layers
plus `SetPools(v, v.cp.Weight())`, where `v.cp` is that version's
`creditpool.Series` inside `seriesver.Holder`. No caller feeds those
pools yet. The engine also builds a separate `creditpool.Series` per
series under the base series (`Engine.CreditPools`, D254), which no
caller uses either. So today every version weighs only its batch layers.
That is the same on every node, and nothing is lost by it.

**Why it matters.** SB 7.2 says weight(batch k) is its batch layers plus
the selected pool histories of its pools. SB 8.1 says to count the full
weight, followed pools or not. When step 5 brings pool entries, credit
entries and layers, suppose the running chain's weight went into the
engine's `CreditPools` (or any store other than the `Holder`'s version
pools). Then selection would see the running chain as batch layers only.
A rival with a few more batch layers would win. The node would switch
and void the pools of a chain that SB 7.2 says is heavier. Nodes that
counted the pools would stay. Nodes with the same information would
disagree on the heavier ledger.

**Condition.** In step 5:

1. **One home per version's pools.** Every pool entry, credit entry and
   leveled layer of a version, the running chain's included, is taken
   in through the `Holder` (or a store whose weight the `Holder` reads).
   That is what `batchver` weighs. The engine's `CreditPools` either
   becomes the running version's pools in the `Holder` or is removed. It
   is never a second copy that selection doesn't see.
2. **Unfollowed pools count.** A version's weight takes in its pools'
   weight whether the node follows them or not (SB 8.1, C9), through
   the claim chase (C3) where the node doesn't hold the entries.
3. **Switch on full weight only.** No switch, and no void, is decided
   on batch layers alone while pool weight the node holds or has been
   stated is left out.
4. **Test.** A running chain with pool weight W and no batch layers, and
   a rival with batch layers less than W. The node doesn't switch. Add
   batch layers to the rival until it exceeds W after the fork, and the
   node switches.

Black checks this in the step 5 review.

## Notes

- **#540 and #541.** #541 carries #540's `pkg/node` change unchanged
  (`git diff` of the `pkg/` trees is empty). They can merge in either
  order, or #541 alone.
- **For Blue (not a rule).** If the write that clears the void entries
  after `applyVoid` fails, the entries stay. On a later start, once the
  new chain has its own stores under the same pool numbers, they would
  be set aside too. They are only moved and fetched again, so this costs
  nothing in consensus. Marking each entry done, or checking that a
  store predates the switch, would avoid the extra fetch.
- **Carried conditions:**
  - C1: met (row 2).
  - C3: the claim check at every level whose entry hashes weigh.
  - C4: met. Each version's pools are under its own series value.
  - C5 to C7: hold. Void stores are moved, never deleted, and fetched
    again.
  - C8: the wire, steps 5 and 6.
  - C9: every pool of a version counts. C13 restates it for the switch.
  - C10, C11 and C12's wire parts: step 5, as D270 says.
  - C12's library parts: met.

  All still hold.

## How Black checked

- Read #537 and #538 on `main` at `bf69e43`: D268 to D270, `pkg/node`
  (`switch.go`, `versions.go`, `release.go`, the start order in
  `node.go`), `seriesver.New`, `AddBatchLayer`, `BatchLayers`,
  `Selected`, `Tip`, `reweigh`, the engine's `AddSeries` and
  `CreditPools`, and the p2p and RPC release paths. Checked them against
  SB 7.2 to 7.4 and 8.1 to 8.4, and C1 to C12. Confirmed by search that
  no non-test caller feeds the `Holder`'s version pools or uses
  `Engine.CreditPools`.
- Read RED-170 (#539), ORANGE-069 (#540) and BLUE-064 with D271 (#541),
  including `applyVoid`, `Holder.Release` and the `versionsFileMu`
  split. Confirmed #541's first commit has the same `pkg/` tree as
  #540.
- On #540 and #541: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine` and
  `p2p`. Black's step 2 id tests ran again on both.
