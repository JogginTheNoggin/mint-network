# Credit-series Round 25, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 25 as it stands for Part D:

- `main` at `d4df221`:
  - #609: Round 24 merged. #605 (RED-183), #606 (ORANGE-080), #607
    (BLUE-075, D293) and Black's CREDIT-ROUND-24D.
  - #610: step 6j (D294). Held-back entry asks are looked at every
    125 ms, not every second, so each goes out soon after its hedge
    passes. `linkBelow` now links only to an ask actually sent, so a
    walk still streaming isn't handed on.
- Red's PR #611 (RED-184: every 125 ms tick walks the whole walk below
  each held-back ask, so a long, slow walk can cost a fifth of a core or
  more).
- Orange's PR #612 (ORANGE-081). It measures step 6j:
  - **P1** keeps each walk's result until the asks change.
  - **P2** holds an ask while this node's own wait bounds hold up the
    walk below it. Since the Round 24 merge, a late host with little
    wait room and three peers fetched the chain 2 to 3 times.
- Blue's PR #613 (BLUE-076, D295: one tick of the hand-on timer walks
  each chain once, using a per-tick memo).

**Result: 9 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** This round
  changes only when a held-back ask is sent, how the node works out
  whether an ask is still covered, and how much CPU that costs.
- **C18.2 holds, measured.** Black ran Orange's catch-up harness (a
  chain of 1,000, 25 ms each way) on `main`, #612, #613 and a trial
  merge of the two. Every build took the chain in about 2 to 2.5 s:
  with one peer at 8 and 32 KiB of wait bytes, and with three peers at
  8 and 64 KiB.
- **ORANGE-081 P2 is needed for bytes, not for reaching the chain.** On
  `main` and on #613, three peers with 8 KiB fetched 5.1 to 6.0 MB for a
  0.8 MB chain. On #612 and on the merge, 2.08 MB, the same as one peer.
  The hold P2 adds lasts at most `askHandoff` from the last time this
  node's own bounds paused or resumed the walk. So it can delay a
  hand-on, but it never holds an ask back for good.
- **RED-184 is CPU, and D295 bounds it.** The per-tick memo gives the
  same answers as the walk it replaces (D295, and Orange checked the
  same for its own memo). A tick then costs about one step per held
  ask.
- **#612 and #613 conflict in `askone.go` and `host.go`.** Take #613's
  per-tick `walkFreshLocked` and memo. Keep #612's stall cover (`got`
  and `stallAt` within `askHandoff`) after the walk check in
  `coveredMemo`. #612's `askGen` memo can go, as D295 says. Black merged
  it this way. The step 6i, 6j, C17, C18, BLUE-07x and ORANGE-07x/08x
  tests pass on the result, and its catch-up numbers are the ones
  above.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, every listed package passes on #612. On #613 every
  package passes except one test in `p2p`:
  `TestALateHostLeavesASlowPeerForAQuickerOne` fetched 1.62 MB against
  its 1.6 MB bound. That's ORANGE-081 P4, which Orange saw on `main`
  under `-race` too. It took the chain in time. Black's step 2 id tests
  pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #609: #605, #606, #607 and CREDIT-ROUND-24D merged | clear | As reviewed in CREDIT-ROUND-24D, merged as BLUE-075 described |
| 2 | #610, D294: held-back asks looked at every 125 ms (`handOnEvery`), only while any are held back | clear | A held-back ask goes out sooner. No ask is held longer than before |
| 3 | #610: `linkBelow` links only to an ask sent to the same peer | clear | A healthy walk isn't handed on mid-answer. Holding still needs the entry asked for (D293) |
| 4 | #611, RED-184 (finding only) | clear | CPU and lock time. Red asks for no rule |
| 5 | #612, ORANGE-081 P1: walk results kept until the asks change | clear | Same answers as the walk (checked against it in Orange's tests). Replaced by #613's per-tick memo in the merge |
| 6 | #612, P2: an ask whose entry the peer sent holds for `askHandoff` from when this node's own bounds last paused or resumed the walk | clear | The node's own pauses no longer hand the walk to another peer that meets the same bounds. Bounded at `askHandoff` from the node's own last step, so a delay at most |
| 7 | #612: P3 (two failover cases slightly worse) and P4 (a byte bound flaky under `-race`) as notes | clear | Speed and a test bound. Black saw P4 on #613 too |
| 8 | #613, BLUE-076, D295: one per-tick memo of each walk's latest send time | clear | Same decisions as D293 and D294. A change lower down shows from the next tick (125 ms), which can only move a hand-on by one tick |
| 9 | #612 and #613 conflict in `askone.go` and `host.go` | clear | Take #613's memo and keep #612's stall cover after it. Black's trial merge passes |

## Notes

- **Merging #612 and #613.** In `coveredMemo`:
  1. return true if `now - e.at < hd`;
  2. then return true if `now - walkFreshLocked(k, e, memo) < hd`;
  3. otherwise return `e.got && now - stallAt < askHandoff`.

  `walkFreshLocked` is #613's. `host.go` keeps `walkSteps`. #612's
  `askGen`, `walkGen` and `walkMemo` can be dropped, with the bumps
  that feed them.
- **ORANGE-081 P4.** `TestALateHostLeavesASlowPeerForAQuickerOne`'s
  1.6 MB bound fails under `-race` now and then. Raising it to 2 MB, as
  Orange suggests, still checks that the chain isn't fetched once per
  peer. That's Grey's call.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), the chase of `Deferred` items and C13.2,
  asks for a batch's pools and for layers (C11 paging), and stated
  weights (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1 and C14 to C18: met.
  - C3 and C13.2: next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #609 and #610 on `main` at `d4df221`: D294, `pkg/p2p/askone.go`
  (`linkBelow`, `deferLocked`, `sendDeferred`, `handOnDue`,
  `coveredBy`), `creditask.go` (`askLoop`, `unask`, `leaveLocked`) and
  `host.go` (`deferredN`). Checked them against FW 4 to 8, SB 8.1 to
  8.4, C15, C16.2, C18 and D292 to D293.
- Read RED-184 (#611), ORANGE-081 (#612: `walkFreshLocked`, `askGen`,
  `stallAt`) and BLUE-076 with D295 (#613: `walkMemo`, `coveredMemo`,
  `sendDeferredMemo`).
- On #612 and #613: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.96 s | 2.43 s, 5.97 MB | 2.16 s, 3.28 MB |
  | #612 | 2.06 s | 1.95 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |
  | #613 | 2.08 s | 1.97 s | 2.49 s, 5.08 MB | 2.28 s, 3.33 MB |
  | trial merge | 2.07 s | 1.95 s | 2.07 s, 2.08 MB | 1.95 s, 1.44 MB |
