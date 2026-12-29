# Credit-series Round 11, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 11 as it stands for Part D:

- `main` at `81b9935`:
  - #525 (D262): Blue #523 and Orange #522 merged, Black's C10
    recorded;
  - #526 (D263): step 4d-3a, `pkg/seriesver`. It holds every batch
    version of an explicit series with that batch's pools, routes items
    by pool id, and selects with `batchver`.
- Red's PR #527 (RED-166 to RED-168: a release of many pools, quadratic
  witness checks, and asks before any check).
- Orange's PR #528 (ORANGE-067: `Series.Extend`, a version built from
  its parent's series).
- Blue's PR #529 (BLUE-062, D264: pool ids worked out lazily, one
  witness check per release, and strength before asking; built on
  #528's files).

**Result: 10 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Step 4d-3a meets C1, C4, C9 and C10 in the library.**
  - A rival release is checked against its own chain and taken in,
    never refused for being another version (C1, in the library).
  - Each version's pools are under the series of its own chain (C4).
  - A version's weight is its batch layers plus the selected history of
    every one of its batch's pools. The holder has no follow setting,
    so a node following one pool weighs a version the same as one
    following all (C9.1).
  - A release taken in, or taken in again after a prune, asks for its
    batch layers and its pools, and `batchver.Prune` spares it until the
    next prune (C9.3).
  - An item whose pool id no held version has is `Unknown`: nothing
    held, nothing invalid, and its batch is asked for (C10).
  - The three tests C9 and C10 asked for are there and pass.
- **What is valid and which version wins don't change.**
  - A version holds only its own batch's pools. Pools of
    earlier batches stay with the version of that batch, which every
    chain built on it shares.
  - `creditpool.Weight` sums `poolhist.Weight`, the selected history's
    weight from the root, for each pool, as SB 7.2 says.
- **Orange's `Series.Extend` (#528, and the base of #529) checks each
  release exactly once, against its own previous batch.**
  - Without a shortcut, it checks the new release as `AddRelease` does,
    against the parent's chain and the issuers in that chain so far.
  - The shortcut takes the release unchecked only when it is the next
    release of the chain the parent shares, which checked it against
    the same batches.
  - Issuers come from `firsts`, the batches where an issuer is new to
    the chain, so a view of n batches has exactly the issuers of those
    n.
  - Orange's tests compare `Extend` with `Version` on a node holding
    nothing, across rivals, rotations, broken witnesses and wrong
    batches, and they agree.
- **Blue's #529 keeps every rule.**
  - Strength before routing judges invalid only what is invalid in
    every version. Both minimums are series parameters, and both hashes
    are over the item's own bytes.
  - Lazy pool ids and the ask limit only delay.
  - Credit entries of a pool not yet indexed are still found by their
    serial.
- **Condition C11, for step 4d-3b.** With lazy pool ids, `Unknown` now
  covers two cases. One is a pool of a batch the node doesn't hold (C10).
  The other is a pool of a batch the node does hold, whose id hasn't
  been worked out yet. A pool entry or layer of the second kind comes
  back `Unknown` and asks for a batch the node already has. D264 tells
  the 4d-3b caller to count `Unknown` items per sender as junk. Applied
  to the second kind, that would penalise honest peers for sending the
  entries of a large batch the node holds. It would also hold back those
  pools' weight until paging reaches them.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. On #529 the first `-race` run of `p2p` failed
  once in a peer test and passed when run again. #529 doesn't touch
  `pkg/p2p`, and the full suite without `-race` passed. Black's step 2
  id tests pass on both, so the series, batch and pool ids are
  unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #525, D262: ORANGE-066 P1 merged, C10 recorded | clear | As reviewed in CREDIT-ROUND-10D (rows 6 to 9). D262 restates C10 word for word, including the route hint note |
| 2 | #526, D263: `seriesver.Holder`, one series value and one `creditpool.Series` per batch version, over that batch's pools alone | clear (C4 and C9.2 met) | Each version's series is its own chain's (`Version`, `Extend`). Its pools are judged against it. A pool id covers its batch id, so routing by pool id sends an item to the one version whose chain has that pool. Pools of earlier batches stay with the version of their batch, which every later version built on it shares, so they count once along any chain |
| 3 | #526: a version's weight is `creditpool.Weight` reported to `SetPools`, with every pool of the batch weighed | clear (C9.1 met in the library) | SB 7.2: batch layers plus the selected history of every pool in the batch. `Weight` sums `poolhist.Weight` (the selected history from the root) over every pool held. The `follows` given to each version's pools covers every pool of the batch, so nothing is cut short (SB 8.1). The holder is reweighed after each pool page and each new counted layer. A credit entry alone adds no weight (G7.4), so it needs no reweigh |
| 4 | #526: a rival release is taken and weighed. One with a missing previous is `Missing`, and the rest of the release's errors are `Version`'s | clear (C1 lifted in the library) | `Version` and `Extend` check the release against the chain it names, as `AddRelease` does: fields, issuer in force, no issuer reuse, serials. An error there is the release's own invalidity, the same on every node that holds its chain. A release of another version is never refused for that. The release path itself still refuses rivals until 4d-3b wires this in |
| 5 | #526: asks for batch layers and pools on every version taken in, and pruning | clear (C9.3 met) | A version taken in again after `Prune` starts with no layers (the tally forgot them at the last holder) and empty pools, so both are asked for. `batchver.Prune` spares versions taken in since the last prune. `Prune` drops a version's pools with it, and never drops a chain heavier after its fork (CREDIT-ROUND-9D). `TestC9PrunedVersionShownHeavierIsFetchedAgain` is C9's third test |
| 6 | #526: an item of a pool id no held version has is `Unknown`, with `WantBatchOf` | clear (C10 met in the library) | Nothing is held, nothing is invalid, and nothing is counted. Junk counting and the bound on waiting are left to the caller (C10.2, C10.3). `TestC10EntryBeforeItsBatchIsTakenAfterTheBatch` is C10's test |
| 7 | #527, RED-166 to RED-168 (findings only) | clear | Lock time, witness checks and asks. Red asks for no limit on pool count, depth or versions, and nothing that refuses a heavier version |
| 8 | #528, ORANGE-067 P1 (also the base of #529): `Series.Extend` and a chain's `firsts` | clear | `checkFields` and `checkWitness` need only the release, the batch before and the issuers so far. `Extend` gives them exactly that from the parent's chain. The shortcut needs `origin` still set, and any append clears it. So the parent's batches are then the first n of the origin's, and the origin took release n after checking it against them. `firsts` lists every batch whose issuer is new to the chain, so the issuers of the first n batches are those with an index below n, plus the series issuer `newBatchState` adds. `TestOrange067ExtendIsVersion` and `TestOrange067VersionsExtendTheirParents` agree with `Version` on every result, error and pool id. Orange reports that they fail without the shared issuers or the witness compare. #529's first commit equals #528's files (Black compared them) |
| 9 | #529, D264: strength before routing, for credit entries, pool entries and layers | clear | An entry's minimum strength and a layer's are series parameters, shared by every version (`Version` and `Extend` share the params), and each hash is over the item's own bytes. So a weak item is invalid in every version, whatever pool it names. This is the order of RED-162 and RED-165's fixes |
| 10 | #529: pool ids indexed lazily (`IndexPools`, `PoolIDs`, `routeSerial`), one `WantPools` per version, and at most `MaxAsked` pool ids asked about between prunes | clear, with C11 for 4d-3b | Indexing changes only when an item can be routed, never what a pool holds or weighs once routed. A credit entry of an unindexed pool is still found by its serial, among the versions whose batch holds that serial's pool. `MaxAsked` only skips the ask. The item is still `Unknown`, never invalid, and `Prune` forgets the asks, so a later item asks again. Release gossip (SB 8.2) also brings the batch. See C11 for pool entries and layers of a pool that is held but not yet indexed |
| 11 | #529: `TestBlue062WitnessChecksPerRelease` (one witness check per release at any depth) and `TestBlue062ReleaseOfManyPools` | clear | Speed. The check made for each release is the same one, just made once |

## Condition C11: "Unknown" is not junk when the batch is already held (step 4d-3b)

**What happens now.** With #529, a release indexes at most `IndexPools`
of its batch's pool ids, and the caller pages the rest with `PoolIDs`.
A credit entry of an unindexed pool is found by its serial. But a pool
entry, or a layer, of a pool the node holds and hasn't indexed comes
back `Unknown`, with a `WantBatchOf` for a batch the node already has.
D264 tells the caller to "count `Unknown` items per sender as junk".

**Why it matters.**

- **Honest peers would be counted as junk.** In a series whose batches
  have more than `IndexPools` pools, honest peers send the pool entries
  and layers of a held batch's pools all the time. If those count as
  junk, a node would down-rank or cut off the peers that are building
  and weighing its own pools.
- **A version's weight would lag.** Those pools' pool entries are
  dropped until paging reaches them. So the version's weight lags behind
  what the node has been sent. The pools behind could be exactly those
  that make a rival version heavier.

That is a delay, not a split, as long as the data is fetched again when
paging gets there. But it must stay a delay: never junk that silences
the peers that hold the weight, and never a seen or known-bad entry
(C8).

**Condition.** In step 4d-3b:

1. **Tell the two cases apart.** An item that is `Unknown` only because
   a held version's pools aren't all indexed yet is never counted as
   junk. A pool entry with credit entries can be routed by its first
   credit entry's serial, as credit entries are. Where nothing in the
   item gives its pool, the library can say that some held version is
   still being indexed. Either way the caller must know which case it
   has. How is Grey's choice.
2. **Index what peers name.** When peers keep naming a pool id that
   isn't indexed, while a held version has unindexed pools, the node
   brings that version's paging forward. It does not drop those items
   until paging gets there by chance.
3. **Every pool is reached.** `WantPools` paging covers every pool of
   every held version, under the chase budget, so C9.1 holds in time.
   An item dropped as `Unknown` is fetched again when its pool's page
   is reached, and is never on the seen or known-bad list (C8).
4. **Junk only after both asks.** Counting junk for an `Unknown` item
   happens only once its pool id is still unknown after the sender's
   batch chain was asked for and taken in (C10.2), and after every held
   version is fully indexed.
5. **Test.** A batch with more pools than `IndexPools`, held by the
   node. A peer sends a pool entry and a layer of a pool past the first
   page. The node takes them in (now or once that page is indexed),
   weighs them in the version, and counts no junk against the peer.

Black checks this in the 4d-3b review.

## Notes

- **For Grey (merging #528 and #529).** #529 takes #528's
  `pkg/series` and `pkg/seriesver` files unchanged first, as D264 says,
  and Black found them identical. So merge #528, then #529.
- **The `MaxAsked` bound** is node policy with a floor (1) and a ceiling
  (2^20), as the owner's rules prefer. Filling it with at-strength junk
  only skips asks until the next `Prune`. Batches still arrive through
  release gossip.
- **Carried conditions:**
  - C1: rival releases are refused on the release path until 4d-3b
    wires `seriesver` in.
  - C3: the claim check at every level whose entry hashes weigh.
  - C8: the wire, steps 5 and 6.
  - C9: on the wire, 4d-3b.
  - C10: the caller's junk counting and wait bound.

  All still hold. C4 is met.

## How Black checked

- Read D262 to D264, `pkg/seriesver` and `creditpool.Weight` on `main`
  at `81b9935`. Checked them against SB 6, 7.2 to 7.4, 8.1 to 8.4 and
  conditions C1, C4, C9 and C10, and read the C9 and C10 tests against
  what the conditions asked for.
- Read RED-166 to RED-168 (#527), ORANGE-067 (#528: `Extend`, `view`,
  `firsts`, `origin`), and BLUE-062 and D264 (#529: `routeSerial`,
  `unknown`, `PoolIDs`, the strength checks). Checked that #529's first
  commit equals #528's `pkg/` files.
- On #528 and #529: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. The `p2p` race run on #529 failed once in a peer test and
  passed on a second run. Black's step 2 tests ran again on both, since
  both change `pkg/series`.
