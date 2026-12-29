# Credit-series Round 21, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 21 as it stands for Part D:

- `main` at `d0d25f8`:
  - #585: Round 20 merged. #581 (RED-179), #582 (ORANGE-076), #583
    (BLUE-071, D285) and Black's CREDIT-ROUND-20D. `takeRivalOne` uses
    #582's `marked` in both of #583's checks, as Black advised.
  - #586: step 6f (D286). It does two things:
    - **Running-chain answers are requested data (Black's Round 20
      note, ORANGE-076 P3).** A marked release keeps its mark through
      the chain buffer (`heldCand.asked`). An unmarked one taken on the
      running chain is checked against the batch-of asks. An asked
      release is taken with no first delivery, and `announceRun` leaves
      it out.
    - **Batch-of asks are looked up by the batch's pools (ORANGE-076
      P2).** This is done when the batch has no more pools than there
      are asks open, using `Holder.PoolIDs`.
- Red's PR #587 (RED-180: a peer can mark the next running-chain batch
  as an answer, so the node never passes it on, and honest pushes of it
  are dropped as held).
- Orange's PR #588 (ORANGE-077). It measures step 6f, and looks up by
  pools only while that's cheaper (4 × pools ≤ 3 × asks).
- Blue's PR #589 (BLUE-072, D287: a running-chain release taken as an
  answer is passed on when another peer pushes it).

**Result: 10 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Black's Round 20 note is built.** Requested releases of the running
  chain are now kept back like requested rivals (FW 8, G15.2). D286
  leaves out implied series that grow, and says so. Their answers are
  still rewarded and passed on, which is only traffic.
- **RED-180 is RED-179 on the running chain, and #589 closes it the same
  way.**
  - A release taken as an answer is noted in `withheld`, with its
    sender.
  - If another peer pushes it after it's taken, `handleRelease`
    announces it once.
  - If another peer pushes it while it waits in the chain buffer, the
    held copy becomes that peer's push, so it's rewarded and passed on.
  - A false mark now holds a batch back only until an honest peer pushes
    it. That's no worse than a peer that never forwards.
- **Nothing here changes what is taken, judged or weighed.** Every
  release, marked or not, goes through `TakeReleaseContext` or
  `TakeRival` as before. Only rewards and forwarding depend on the mark.
  So nodes with the same releases hold the same chain and the same
  versions.
- **ORANGE-077 is speed.** Both lookups give the same answer: a pool id
  of the batch is asked, or `BatchOf` of an asked id is the batch. Only
  the threshold for choosing between them changes.
- **#588 and #589 merge with no conflict** (`git merge-tree`).
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #585: #581, #582, #583 and CREDIT-ROUND-20D merged | clear | As reviewed in CREDIT-ROUND-20D, with `takeRivalOne` resolved as Black advised |
| 2 | #586, D286: running-chain answers (marked, or the batch of an asked pool id) taken with no first delivery and not announced | clear (Round 20 note met) | FW 8 and G15.2: requested data is not forwarded. Taking is unchanged. Unmarked releases between the tip and the asked batch are still relayed, which is only traffic |
| 3 | #586: the mark carried through the chain buffer; a parked marked release that turns out to be a rival goes to `takeRival` as requested | clear | Closes the `ErrBatchWaiting` gap ORANGE-076 left. The mark is spent once (`takeMark`), so it can't be used twice |
| 4 | #586: batch-of asks looked up by the batch's pools when that's no larger than the asks | clear | Same answer as a `BatchOf` for each ask. When the pools aren't all indexed, it falls back to the asks. Speed only |
| 5 | #586: implied series that grow still reward and pass on their answers | clear | Stated in D286. Traffic only |
| 6 | #587, RED-180 (finding only) | clear | Forwarding. Red asks for no rule, and agrees it's a delay, not a fork |
| 7 | #588, ORANGE-077 P1: lookup by pools only while 4 × pools ≤ 3 × asks | clear | Same result either way. Speed only |
| 8 | #588, P2 (check `withheld` before `answersAsk` on a held rival) as a note | clear | Speed. See Notes for one care point |
| 9 | #589, BLUE-072, D287: running-chain answers noted in `withheld`; another peer's unmarked push announces it once, after it's taken or while it waits | clear | The push isn't requested data, so FW 8 holds. A false mark withholds a batch only until an honest peer pushes it. Bounded by D285's 4,096 ids and 2 minutes |
| 10 | #589: the held id is worked out only while `withheld` is not empty | clear | Keeps D165's no-hash drop for held releases in the common case. Speed only |

## Notes

- **ORANGE-077 P2, if built.** `withheld.pushed` forgets the note when
  it reports true. So if it's checked before `answersAsk`, a push that
  turns out to be an answer would spend the note without announcing.
  Check `withheld` with a read that doesn't forget it first, or keep
  `answersAsk` before `pushed`, as now. This only affects traffic.
- **Merging #588 and #589.** They merge cleanly, in either order.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), the chase of `Deferred` items and C13.2,
  asks for a batch's pools and for layers, and stated weights (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1 and C14 to C17: met.
  - C3 and C13.2: next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #585 and #586 on `main` at `d0d25f8`: D286, `pkg/p2p`
  `releasechain.go` (`heldCand.asked`, `offer`, `workChain`,
  `announceRun`), `release.go` (`handleRelease`, `takeRival`,
  `takeRivalOne`) and `creditask.go` (`answersAsk`, `poolIndex`,
  `askedOf`). Checked them against FW 4 to 8, G15.2, SB 8.2 to 8.4,
  D266, D285, and C1 to C17.
- Read RED-180 (#587), ORANGE-077 (#588: the `answersAsk` threshold)
  and BLUE-072 with D287 (#589: `withheld.any`, the `Holds` case in
  `handleRelease`, `chainQueue.offer`, `workChain`).
- On #588 and #589: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both. `git merge-tree`
  of the two branches is clean.
