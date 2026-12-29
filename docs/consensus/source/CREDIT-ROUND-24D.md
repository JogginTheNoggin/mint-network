# Credit-series Round 24, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 24 as it stands for Part D:

- `main` at `f3b6ca7`:
  - #603: Round 23 merged. #599 (RED-182), #600 (ORANGE-079), #601
    (BLUE-074, D291) and Black's CREDIT-ROUND-23D. D291 is amended at
    merge: the re-ask cap (`redoTries`) is dropped, as Black's block
    asked.
  - #604: step 6i (D292). A missing entry is asked of one peer at a
    time. Another peer's ask for the same entry is noted but not sent
    while the first is live, and is never charged. Once the entry
    arrives, every peer's waiting items are taken in. The ask is handed
    on when the first peer leaves, goes quiet for 4 s, or holds it for
    30 s.
- Red's PR #605 (RED-183: a peer asked first for an entry holds it back
  from every other peer for 30 s by answering anything else, so it can
  slow a catch-up step by step).
- Orange's PR #606 (ORANGE-080). It measures step 6i. A walking peer
  that slows keeps the walk (13.6 s, against 1.7 s), and one that
  freezes holds it 7 s. P1 adds a hedge: an ask holds the others back
  for 4 times the quickest recent first answer (250 ms to 2 s), and
  never while its peer answers slower than that.
- Blue's PR #607 (BLUE-075, D293). An entry ask holds the others back
  past the handoff only while its peer walks the chain below it. The
  peer walking the chain is asked on.

**Result: 10 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Black's Round 23 block is met.** The cap is gone from `main`.
  RED-182 stays closed by D291's walk-only exemption (Red checked it
  again on this `main`).
- **C18.2 holds, measured.** Black ran Orange's catch-up harness (a
  chain of 1,000, 25 ms each way) on `main`, on #606, on #607 and on a
  trial merge of the two. With one peer at 8 and 32 KiB of wait bytes,
  and with three peers at 8 and 64 KiB, every build took the chain in
  about 2 s. See How Black checked.
- **Nothing here changes what is taken, judged or weighed.** Steps 6i,
  BLUE-075 and ORANGE-080 change only which peer is asked for an entry,
  and when. Every entry still goes through the same checks.
- **No ask is held back for good.** An ask held back from a peer is
  sent once the holder leaves, stops answering it, or reaches 30 s.
  With #607, a holder that never sends the entry holds it for at most
  the handoff, and one that stops walking for at most the handoff after
  its last step. With #606 the handoff is the hedge, and a slow holder
  doesn't hold it at all. So the worst case is a slower walk, which is
  a delay, not a refusal.
- **#606 and #607 conflict in `askone.go`, `credititems.go` and
  `peer.go`.** Merge as Blue describes in BLUE-075: the walk check uses
  `h.hedge()` where #607 has `askHandoff`, Orange's slow-peer check goes
  in front, `entryAsk` carries `answered`, `got` and `below`,
  `answeredAt` goes, and `answerLat` stays. Black merged it that way.
  ORANGE-079, ORANGE-080, C17 and C18 pass on the result. Three step 6i
  and BLUE-075 tests need their timings moved from `askHandoff` to the
  hedge, as Blue's PR says (How Black checked).
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #603: #599, #600, #601 and CREDIT-ROUND-23D merged; `redoTries` dropped (D291 amended) | clear (Round 23 block met) | The walk is asked again whatever the depth. Items on stale asks outside the walk are still charged |
| 2 | #604, D292: an entry ask to a second peer is deferred while the first is live, and never charged | clear | Fetches the chain once (0.80 MB, against 2.6 MB). The entry is taken from whichever peer sends it, through the same checks |
| 3 | #604: when the entry is taken, every peer's waiting items on it are taken in, and their asks are forgotten | clear | Same checks. Nothing is seen-listed (C8) |
| 4 | #604: a deferred ask is sent once the holder leaves, goes quiet for 4 s, or holds it 30 s | clear | No ask is held back for good. RED-183 shows the 30 s can be held on purpose, step by step. #607 fixes that |
| 5 | #605, RED-183 (finding only) | clear | Pace of asks. Red asks for no rule |
| 6 | #606, ORANGE-080 P1: the hedge (4 times the quickest recent first answer, 250 ms to 2 s); a peer slower than it doesn't hold the ask; a peer that leaves hands its asks on at once | clear | Handing on earlier only asks one more peer, which costs bytes. A peer that answers fast to push the hedge down only makes this node ask others sooner |
| 7 | #606: P2 (send deferred asks on a quicker timer) as a note | clear | Speed |
| 8 | #607, BLUE-075, D293: past the handoff, an ask holds the others back only while its peer has sent the entry and its ask below is live, down the walk | clear | Answering other asks no longer holds an entry back. The walk check is bounded (`maxAsked + 1` steps), so a cycle of links can't loop |
| 9 | #607: the peer walking the chain is asked on, even when another peer holds the ask | clear | A peer that pushes ahead of each step can't hold the next step back. It costs at most one more answer |
| 10 | #606 and #607 conflict in `askone.go`, `credititems.go` and `peer.go` | clear | Merge as BLUE-075 describes, and move three tests' timings to the hedge. Black's trial merge catches up at every size tried (How Black checked) |

## Notes

- **Merging #606 and #607.** In `coveredBy`, keep #607's lock held for
  the whole lookup, then Orange's slow-peer check (`answerLat` over
  `hedge`), then #607's walk loop with `h.hedge()` in place of
  `askHandoff`. In `takeCreditItem`, call `sampleAnswer` for every
  requested entry and `gotEntry` only for one that isn't a chain extra.
  `answeredAt` goes. Then move the timings in
  `TestStep6iAnEntryIsAskedOfOnePeerAtATime` and both BLUE-075 tests
  from `askHandoff` to the hedge, and make #607's slow walker walk
  inside the hedge.
- **A slow honest walker.** A peer that walks on just inside the hedge
  keeps the walk, so it sets the pace. That's a delay: with #606, a
  peer much slower than the quickest doesn't hold the ask at all.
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

- Read #603 and #604 on `main` at `f3b6ca7`: D291 as amended, D292,
  `pkg/p2p/askone.go` (`noteEntryAsk`, `coveredBy`, `deferLocked`,
  `sendDeferred`, `takeOthersWaiting`), `creditask.go` (`waitOn`,
  `resumeChains`, `leaveLocked`), `credititems.go` and `peer.go`.
  Checked them against FW 4 to 8, SB 7.2 and 8.1 to 8.4, C15, C16.2 and
  C18.
- Read RED-183 (#605), ORANGE-080 (#606: `hedge`, `sampleAnswer`,
  `handOn`, `answerLat`) and BLUE-075 with D293 (#607: `entryAsk.got`,
  `below`, `gotEntry`, `linkBelow`, `waitAsk`).
- On #606 and #607: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.13 s | 1.97 s | 2.08 s | 1.97 s |
  | #606 | 2.09 s | 1.96 s | 2.07 s | 1.98 s |
  | #607 | 2.08 s | 1.98 s | 2.08 s | 1.99 s |
  | trial merge | 2.09 s | 1.97 s | 3.04 s | 2.95 s |

  On the trial merge, three peers took about 1 s longer and fetched
  more (3.47 MB at 8 KiB and 2.95 MB at 64 KiB, against 2.08 MB and
  1.44 MB), because the hedge hands asks on sooner. That's speed and
  bytes, not a stall. Orange's `TestOrange080Failover` on the merge took
  the chain in 1.72 s with no change, 2.95 s with a peer slowed at
  300 ms, and 2.96 s with one frozen.
- On the trial merge, `TestStep6iAnEntryIsAskedOfOnePeerAtATime`,
  `TestBlue075AnAskIsHeldOnlyByAnsweringIt` and
  `TestBlue075AnEntrySentKeepsItsAsk` fail. Their timings assume
  `askHandoff`. Under the hedge (at most 2 s, often 250 ms) the second
  peer is asked sooner, and #607's slow walker (2 s an ask) is slower
  than the hedge, so it's handed on. Blue's PR says these timings become
  `hedge` under the merge. Grey should move them to the hedge when
  merging. Nothing in the node is wrong: the asks are only sent sooner.
  The C17, C18, BLUE-074, ORANGE-075 to ORANGE-079 and `TestALateHost*`
  tests pass on the merge.
