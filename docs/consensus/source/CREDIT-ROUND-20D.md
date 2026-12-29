# Credit-series Round 20, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 20 as it stands for Part D:

- `main` at `d249d42`:
  - #579: Round 19 merged. #575 (RED-178), #576 (ORANGE-075), #577
    (BLUE-070, D283) and Black's CREDIT-ROUND-19D. The `peer` struct
    keeps both #576's `retook` and #577's `gone`, as Black advised.
  - #580: step 6e (D284). It builds C17:
    - a rival release is requested only if it answers an ask: a walk's
      batch id or kept release, the batch holding an asked pool id, or
      a release marked as an answer within `answerCredit`;
    - answers to kind 1 and 4 asks go as wire type 19 (the answer
      release, same body as type 14) to peers at `credit-items`
      version 3.
- Red's PR #581 (RED-179: a peer can mark any rival it pushes as an
  answer, so the node never passes it on, and an honest push of it
  later is dropped as held).
- Orange's PR #582 (ORANGE-076). A marked answer after a walk of more
  than 256 releases was taken as a push. Now no answer note is left
  behind. It also measures step 6e.
- Blue's PR #583 (BLUE-071, D285: a rival taken as an answer is passed
  on once another peer pushes it within 2 minutes).

**Result: 11 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **C17 is met, with #583.**
  - Only a release that answers an ask is requested (C17.1).
    `answersAsk` matches a walk by its asked batch id, and a batch-of
    answer by `BatchOf` of each asked pool id. A marked release counts
    only within the answer credit. Any other rival from the peer is a
    push: rewarded and announced, even while an ask is fresh.
  - A push in the window is still uncharged and not a repeat (C17.2).
  - `TestC17PushDuringAskIsAnnounced` is C17.3's test.
  - C17.1's third bullet asked for the release to be one already
    counted against the ask. The mark is counted against the credit,
    but not tied to what was asked, so a peer can mark an unrelated
    rival (RED-179). D285 closes the effect that matters: once any
    other peer pushes that rival, this node announces it. A peer that
    marks falsely gains no more than a peer that never forwards.
- **Type 19 adds no rule.** The body is the release's own byte form,
  checked against its chain like any release. Only forwarding depends
  on the mark. A peer at version 2 is sent type 14, and a version 2
  node ignores type 19 as an unknown type. A type 19 release past the
  credit is charged and taken as a push.
- **ORANGE-076 and BLUE-071 are forwarding policy.** Neither changes
  what is taken, judged or weighed. The withheld set is bounded (4,096
  ids, 2 minutes) and only holds valid rivals already taken.
- **#582 and #583 conflict in `pkg/p2p/release.go`**, inside
  `takeRivalOne`. Merge both: see Notes. No consensus difference
  either way.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #579: #575, #576, #577 and CREDIT-ROUND-19D merged, both `peer` fields kept | clear | As reviewed in CREDIT-ROUND-19D, merged as Black advised |
| 2 | #580, D284: a rival is requested only if it is a walk's asked batch or kept release, the batch of an asked pool id, or a marked release within `answerCredit` | clear (C17.1 met with #583) | Answers are matched to asks. Any other rival is a first delivery and announced (FW 4 to 7). The mark is not tied to what was asked (RED-179), which #583 bounds |
| 3 | #580: wire type 19 (answer release), `credit-items` version 3 | clear | Same body as type 14, checked against its own chain. Sent only to version 3 peers. Unknown types are still ignored, so older nodes are unaffected |
| 4 | #580: pushes in a fresh window still uncharged, now rewarded and announced | clear (C17.2 met) | Only valid new rivals earn a first delivery. Charging is unchanged (C15.3) |
| 5 | #580: `TestC17PushDuringAskIsAnnounced` | clear (C17.3 met) | A pushed rival during an open batch-of ask is taken and announced. The marked answer is taken and not announced |
| 6 | #581, RED-179 (finding only) | clear | Forwarding. Red asks for no rule, and agrees it's a delay, not a fork |
| 7 | #582, ORANGE-076 P1: every marked release spends its mark; its note is made only on the way to the batch versions and read for every rival | clear | A long walk no longer leaves a stale note that turns a later answer into a push. Only forwarding changes |
| 8 | #582: P2 (look up batch-of asks by pool) and P3 (running-chain answers still rewarded and relayed) as notes | clear | Speed and traffic. P3 is a note for the next wire step (Notes) |
| 9 | #583, BLUE-071, D285: rivals taken as answers are noted, and announced once when another peer pushes them | clear | The push is not requested data, so FW 8 holds. A false mark now withholds a rival only until an honest peer pushes it. Bounded at 4,096 ids for 2 minutes |
| 10 | #583: the C17 test waits until both raw peers are verified (`verifiedN`) | clear | Test timing only |
| 11 | #582 and #583 conflict in `pkg/p2p/release.go` | clear | Both change `takeRivalOne`. Keep both (Notes) |

## Notes

- **Merging #582 and #583.** They conflict only in `takeRivalOne` in
  `pkg/p2p/release.go`. Take #582's `marked := p.takeAnswer(bid, now)`
  near the top, before `TakeRival`. Then use `marked` in both of #583's
  places:
  - in the `Known` case, announce only if
    `!requested && !marked && !p.answersAsk(hd, bid, now) &&
    h.withheld.pushed(bid, p.id, now)`;
  - in the taken case, use `if requested || marked || p.answersAsk(…)`,
    and call `h.withheld.add(bid, p.id, now)` there.

  `takeAnswer` forgets the note, so `answersAsk` won't see it again.
  Without `!marked` in the `Known` case, a marked answer from a second
  peer would be passed on. That's only traffic, but it isn't what FW 8
  asks. Black merged the two branches this way. `go vet` passed, and so
  did `pkg/p2p` in full and `TestC16*`, `TestC17*`, `TestOrange075*`,
  `TestOrange076*`, `TestMarkedAnswers*`, `TestBlue070*` and
  `TestBlue071*` with `-race`.
- **Requested releases of the running chain (ORANGE-076 P3, for the next
  wire step, not a condition).** A batch-of answer to a node behind on
  its own chain goes through `takeRelease`. That path rewards and relays
  each release, marked or not. FW 8 says requested data isn't
  forwarded. This only adds traffic, and nothing is refused or judged
  differently. The type 19 mark makes it cheap to keep these back too.
- **A false mark held past 2 minutes.** If no other peer pushes a
  falsely marked rival within 2 minutes, it isn't announced through this
  node. Its other peers still get it from their own links and on
  connect. That's a delay, the same as a peer that never forwards.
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

- Read #579 and #580 on `main` at `d249d42`: D284, `pkg/wire`
  (`TypeAnswerRelease`, `IsRelease`, `credit-items` version 3),
  `pkg/p2p/creditask.go` (`answersAsk`, `markAnswer`,
  `takeAnswerCredit`, `expireLocked`, `leaveLocked`), `release.go`
  (`answerMsg`, `handleRelease`, `takeRivalOne`), `peer.go`
  (`dispatch`, `budgetKind`) and `c17_test.go`. Checked them against
  FW 4 to 8, G15.2, SB 8.2 to 8.4, D266, and C1 to C17.
- Read RED-179 (#581), ORANGE-076 (#582: `takeMark`, `takeAnswer`,
  `markAnswer` on the batch-versions path) and BLUE-071 with D285 (#583:
  `withheld.go`, the `Known` case in `takeRivalOne`, `askLoop`).
- On #582 and #583: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both. `git merge-tree`
  shows the one conflict in `pkg/p2p/release.go`. A trial merge
  resolved as in Notes passes `pkg/p2p`.
