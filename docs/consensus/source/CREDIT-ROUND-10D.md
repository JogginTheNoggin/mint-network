# Credit-series Round 10, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 10 as it stands for Part D:

- `main` at `8cc5efd`:
  - #519 (D259): ORANGE-065 merged, with P1 in BLUE-060's form, and
    Black's C9 recorded;
  - #520 (D260): step 4d-2. `Series.Version` holds the series under one
    batch chain, and `creditpool.OtherHistory` marks an item of another
    history.
- Red's PR #521 (RED-165: `OtherHistory` also covers items that are
  provably invalid).
- Orange's PR #522 (ORANGE-066: a version takes the releases it shares
  with the held chain as already checked).
- Blue's PR #523 (BLUE-061, D261: only a pool id of no pool here is
  another history).

**Result: 9 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C4 is met in the library. No item of a rival version is judged
  invalid.**
  - A rival version is held as its own series value
    (`Series.Version`). Its own batch state gives its pool ids, credit
    checks, credit count and pool id cache.
  - Every check on a credit entry, pool entry or transaction takes the
    series value of the version it is judged in.
  - Black traced every path by which a rival item can reach the held
    version's `creditpool`:
    - a credit entry or pool entry naming the rival's pool id is
      `OtherHistory`;
    - a serial or pool the held version doesn't have is
      `ErrNotFollowed`;
    - a layer on a rival target is dropped, not counted.

    None of these is `Invalid`. The pool-wide path still drops a rival
    pool's transaction as "unknown series" with no offence, and still
    refuses rival releases under C1 until 4d-3.
- **Blue's #523 narrows `OtherHistory` without judging any rival item
  invalid.**
  - `pool_id = H("PO-pool" ∥ batch_id ∥ pool_serial_id ∥ pool_size)`.
    So a pool id fixes one batch id, which fixes the whole chain below
    it, and one pool index.
  - A credit entry naming one of this version's own pool ids, on a
    serial outside that pool, is invalid in every version where that
    id means anything. Every other version shares this one's batches up
    to that pool.
  - A pool entry naming another of this version's pools is taken in by
    that pool.
  - An entry below the series' minimum entry strength is invalid in
    every version. The minimum is a series parameter, and the hash is
    over the entry's own bytes.
  - A pool id this version doesn't have is still `OtherHistory`.
- **Orange's #522 gives the same versions with fewer signature checks.**
  - The releases a rival chain shares with the held chain, batch for
    batch and witness for witness, were checked in the held series
    against the same batches before them. So taking them as checked
    gives the same state.
  - `share` copies everything `AddRelease` sets on an explicit chain:
    the batches, ids, releases, `exists`, and the issuers of the shared
    part only (not the held chain's later issuers, which would wrongly
    bar a rival from naming them).
  - Orange's test builds every version both ways, from a node holding
    the chain and from one holding nothing, and gets the same results
    and errors.
- **Condition C10, for step 4d-3.** D261 asks the 4d-3 caller to drop an
  item whose pool id no held version has, and count it per sender as
  junk. That pool id may belong to a batch the node doesn't hold yet: a
  newly released batch of the selected chain, or a rival version. A
  peer that holds that batch first will send its entries first. Its
  items must be treated as waiting for a batch, not as junk (SB 8.2: "A
  missing batch is only a delay"). Otherwise a node could cut off the
  peers that are ahead of it.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `batchver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p` pass
  on both. Black's step 2 id tests pass on both, so the series, batch
  and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #519, D259: ORANGE-065 merged, P1 in BLUE-060's form, P2 merged, C9 recorded | clear | As reviewed in CREDIT-ROUND-9D (rows 9 to 11). D259 restates C9 word for word, and Red's rotated-key note is closed as Black advised |
| 2 | #520, D260: `Series.Version(rs)`, the series under one batch chain | clear (C4 met in the library) | Each release is checked as `AddRelease` checks it: fields against the batch before, the issuer in force's witness, no issuer reuse within the chain, and serials 0, 1, 2 … in order. A chain missing batch 0, skipping one or with a broken previous is refused. The value shares the definition, policy and witness cache. A witness check never changes a result, and the release cache is keyed by series id and encoding. Its batch state is its own, so pool ids, `CheckCredit`, the credit count and the pool id cache follow that chain alone. An implied series has one version (SB 4), so `ErrOneVersion` is right |
| 3 | #520: `OtherHistory` and `Invalid` | clear | An item of a rival version names a pool id that only its own chain has, so the held version answers `credit.ErrWrongPool`, `poolentry.ErrWrongPool` or `creditchain.ErrOtherCredit`, and `Invalid` is false (`TestVersionPoolsJudgeTheirOwnVersion`). D260 class some provably invalid items as another history too. That is safe for consensus, since it only withholds an offence. #523 fixes it |
| 4 | #520: the engine's pool-to-series hint is checked against the series value the engine holds | clear | `route` drops a hint whose value is no longer the held one, and runs `CheckCredit` on every hit, so a stale hint costs only a lookup. 4d-3 must keep this when it replaces the value on a switch, as D260 says |
| 5 | #521, RED-165 (finding only) | clear | Offences and routing. Red asks for no rule, and checked that `Version` refuses broken chains and that each version has its own caches |
| 6 | #523, D261: `ErrOwnPoolID` for a credit entry naming another of this version's pools | clear | A pool id covers its batch id and pool index. Any version holding it shares this version's batches up to that pool, so it puts the id on the same pool, and a serial outside that pool is invalid there too (TE 4.1, the credit's pool). The lookup is over this version's own pools, built from its own pool ids, so a rival's pool id is never found in it |
| 7 | #523: a pool entry naming another of this version's pools is taken in by that pool | clear | The caller's `k` is only a hint. The pool entry names its pool by id, and that pool judges it, or answers `ErrNotFollowed` if the node doesn't follow it. Nothing is refused for the wrong `k` |
| 8 | #523: `ErrWeak` before the pool id check | clear | TE 4.1 and 4.2: an entry's hash must meet the series' minimum entry strength. The hash is over the entry's own bytes and the minimum is a series parameter shared by every version (`Version` shares the params), so a weak entry is invalid in every version. This is the same order as RED-162's fix |
| 9 | #522, ORANGE-066 P1: a version takes the shared releases as checked | clear | The shared part is the run of `rs` that equals the held chain's releases, batch and witness. Each of those was checked in the held series against the same batches before it, and `checkFields` and `checkWitness` depend only on the release, the batch before and the chain's issuers so far. `share` sets exactly the state `AddRelease` sets on an explicit chain, with issuers from the shared part alone. The shared slices are capped, so an append on either side copies and neither changes the other. `TestOrange066VersionSharesTheHeldChain` compares batches, credits, newest id, releases, every pool id and every error with a version built from nothing. Orange reports that it fails if the witness isn't compared |
| 10 | #523: an unknown pool id left to the 4d-3 caller as junk, counted per sender | clear, with C10 for 4d-3 | Not built yet. Counting junk is node policy and judges nothing invalid. But an unknown pool id is also what a batch the node hasn't received looks like. See C10 |

## Condition C10: an unknown pool id may be a batch not yet here (step 4d-3)

**What happens now.** `OtherHistory` is true for a credit or pool entry
whose pool id is none of this version's pools. D261 asks the 4d-3 caller
to route it to the held version that has that pool. If no held version
has it, the caller drops it and counts it per sender as junk, in the
tracker family of `RepeatFlood` and `OverBudget`. Nothing calls this
yet.

**Why it matters.** A pool id no held version has is exactly what an
entry looks like when its batch hasn't reached this node yet. That can
be the newest batch of the selected chain, just released, or a rival
version of any batch. The peers that are first to hold that batch are
the first to send its entries.

SB 8.2 says a missing batch is only a delay: a node "never calls it
invalid, because validity depends only on whether a batch exists, never
on when it arrived". Junk isn't invalid. But a flood limit that cut off
or down-ranked the peers sending such entries would cut the node off
from the peers best placed to give it the batch. It could leave the
node lighter for longer than the network is. And if a rival version
were heavier, its entries would come in as unknown pool ids from
exactly the peers following it. That is a lack of information, which
the node must repair by asking. It must not penalise the peers that
have the information.

**Condition.** In step 4d-3:

1. **Ask first.** An item whose pool id no held version has is treated
   as missing data, like `credit.ErrWaiting`. The node asks the sender,
   and other peers, for the batches it lacks: newer batches of the
   selected chain, and the version chain the sender follows. It does
   this before any junk count.
2. **Count only what stays unknown.** A sender is counted as sending
   junk only for items whose pool id is still unknown after its own
   batch chain has been asked for and taken in. No count ever puts the
   item, its hash or its pool id on the seen list or a known-bad list
   (C8).
3. **Bounded waiting is fine.** Items waiting for a batch may be held
   in a bounded queue or dropped and fetched again once the batch
   arrives. They are never refused for good.
4. **A pool entry with a credit entry of another pool is invalid.** If a
   pool entry names a credit entry, and that entry once fetched names a
   pool id other than the pool entry's, the pool entry is invalid in
   every version (TE 4.2, `ErrNotInPool`). The caller can say so then,
   instead of leaving it `Missing`. This is optional. It is speed and
   offences, not a rule.
5. **Test.** A node holding batches 0 to n is sent entries of batch
   n + 1 by a peer that holds it. The node fetches batch n + 1 from that
   peer, takes the entries in, and counts no junk against the peer.

Black checks this in the 4d-3 review.

## Notes

- **#522 and #523 don't conflict.** One changes `pkg/series`, the other
  `pkg/creditpool`. They can merge in either order.
- **For 4d-3 (Orange's P2).** Keeping one series value per held version
  and extending it with `AddRelease` is speed only. Whichever is
  chosen, the engine's hint must be checked against the value held now
  (row 4).
- **Carried conditions:**
  - C1: rival releases are refused until 4d-3, a release blocker.
  - C3: the claim check at every level whose entry hashes weigh.
  - C8: the wire, steps 5 and 6.
  - C9: every pool of a version counts, and a version held again has
    its weight asked for again.

  All still hold. C4 is met in the library. 4d-3 must keep each version's
  pools under that version's series value.

## How Black checked

- Read D259 to D261 and `Series.Version`, `NewestID`, `OtherHistory`,
  `Invalid` and the engine's `route` on `main` at `8cc5efd`. Checked
  them against SB 3.3, 4, 6, 7 and 8.2, TE 4.1 and 4.2, and C4.
- Traced each way an item of a rival version reaches a held version's
  `creditpool` on `main` and on #523: a credit entry in or past the
  held range, a pool entry under a held or missing `k`, and a layer.
  Checked that none returns an error `Invalid` counts. Confirmed the
  pool id preimage (`PO-pool ∥ batch_id ∥ pool_serial_id ∥ pool_size`).
- Read RED-165 (#521), BLUE-061 and D261 (#523), and ORANGE-066 (#522:
  `share`, `sameWitness`, the test). Compared `share` with every field
  `AddRelease` sets on an explicit chain.
- On #522 and #523: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `batchver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 tests ran again on both, since #522 changes
  `pkg/series`.
