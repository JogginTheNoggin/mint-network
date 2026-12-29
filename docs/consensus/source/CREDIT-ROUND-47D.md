# Credit-series Round 47, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 47 as it stands for Part D:

- `main` at `f10d5a0`, from #690 to #691:
  - Merged: Black's CREDIT-ROUND-46D (#690) and Blue's BLUE-084 (#689,
    D332).
  - **D333 (C12.1c).** A release answered `Dropped` now starts the
    paced versions ask (`askDropped`) on every path except an answer to
    a versions ask itself (`p.inVersions`). So a walk's answer or a
    batch-of answer of a dropped version asks its sender for that batch
    number's versions.
  - **D333 (C23).**
    - When a probation ends without growth, `node.PruneRetaken` ages
      only the probation versions and calls `PruneSome`
      (`Holder.PruneSome`, `batchver.PruneSome`). That uses the same
      keep rules as `Prune` but drops only the versions on probation,
      and starts no new Prune count.
    - While the version's layers ask to its stater is queued or open
      (`layersPending`), the wait doubles, up to 64 times `retakeWait`.
    - If the ask went stale unanswered, the version is judged, and the
      stater's versions for that batch are asked again after a doubling
      wait.
- **Blue's PR #692 (BLUE-085, D334)** fixes RED-195:
  - a stater whose layers ask went stale is held back from retaking that
    version, on every path, for a growing wait (`holdBack`, checked in
    `retakeProbe.room`);
  - one stater holds at most 512 of the 4,096 probation slots
    (`retakeProbePeer`).
- There's no wire change, so White wasn't called.

**Result: 4 clear, 1 of them with a condition (C24), 0 blocked. C12.1c
and C23 are met, so C12.1 is met on all paths. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** Selection
  still reads no stated weight, and every version is weighed from what
  the node holds.
- **C12.1c is met.** Black's walk case (the node prunes B, the peer
  then takes and pushes B′ on B) now ends on B′ without a reconnect.
  The only answers that start no ask are those to a versions ask, which
  is the loop D331 avoids.
- **C23 is met.**
  - A probation now judges only its own versions, with the `Prune`
    keep rules (heavier after its fork, or among the `KeepVersions`
    heaviest), and starts no new count. So a version taken just before
    keeps its grace (C9.3).
  - A slow fetch on this node's own pace extends the wait. A stale ask
    re-asks the stater after a growing wait. Both are paces, and
    neither ends anything for good.
- **#692 can't keep a heavier version out for good, but it adds bounds
  whose skipped retakes are lost (C24).**
  - **The hold-back is fine.** It applies only to the stater whose own
    ask went stale, only for that version, and for a bounded growing
    wait (at most 64 times `retakeWait`, about 2 hours). Any other peer
    that states the version heavier still retakes it at once. Blue's
    test shows that. So an honest peer that has the version is never
    kept out by another peer's hold-back. It's a delay.
  - **The gap.** In `handleBatchReply`, a retake is skipped when this
    node's own bounds are full:
    1. `retakeProbe.room`: the node-wide 4,096, or the stater's 512;
    2. `p.retakeRoom`: 64 retakes per peer per `askTTL` window (from
       D330).

    The release is then handled as an answer to a versions ask, so it's
    answered `Dropped` and starts no ask (`inVersions`, as D333 means
    it to). Then `doneVersions` clears the want. Nothing asks again
    until that peer pushes the version again or reconnects. A peer
    already pushed it, so that can be a long wait.
  - **Why it matters now.** Bound 2 was there since D330, where Black
    took it as a pace ("a later window takes the next"). But nothing
    started the later window's ask. #692 adds bound 1, which other
    peers can fill: 8 identities stating 512 versions each fill all
    4,096 slots. While they're full, an honest peer's heavier version
    is skipped and forgotten, not delayed.
  - **The fix.** Any retake skipped for this node's own bounds schedules
    the same paced versions ask to that stater for that batch number,
    after the window or slot frees. Then each bound only delays. See C24
    in the Notes. #692 may merge first, since RED-195's fix is worth
    having and the gap is partly older.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.07 s at 8 KiB and 1.96 s at 32 KiB, and
    2.08 s on #692.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s (also on #692), and in 2.27 s with the chase's step budget
    cut to 1,000 a second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - The new and related tests, 10 runs under `-race`, pass except for
    one failure of `TestANodeWithOnlyBatchPeersFillsItsSlots` (S6-29's
    test, "timed out waiting for d to fill its slots for both pools").
    It fails about once in 20 runs under `-race` alone, and the same on
    Round 46's `main` (`cd85491`), so it isn't new. It passes 20 runs
    without `-race`. It's likely the unnamed race-run failure from
    Round 44. Backlog for Grey: find why, and fix it, don't skip it.
    It touches slot filling, not what is valid or heavier.
  - The C20 tests pass 20 runs under `-race`. The order, follower,
    D304, C17 and step 6e/6f tests pass 10.
  - Five fuzzers ran with no failures: `FuzzBatch`,
    `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and `FuzzSection5`
    for 60 s each, and `FuzzBatchReply` for 30 s.
  - On #692 merged with `main`: `go vet` and the full suite pass, and
    `-race` passes on `p2p`, `node`, `seriesver` and `batchver`. The
    BLUE-085, BLUE-084, C12.1c, C23, C12, BLUE-063, C16 and C9 tests
    pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #690: CREDIT-ROUND-46D merged | clear | As reviewed in CREDIT-ROUND-46D |
| 2 | #691, D333: `askDropped` also for walk and batch-of answers; only an answer to a versions ask is excluded | clear, **C12.1c met** | A connected peer's extension of a version pruned here is reached without a reconnect. No loop: versions answers start nothing |
| 3 | #691, D333: probation judges only its own versions (`PruneSome`, no new count); a queued or open layers ask extends the wait; a stale ask re-asks the stater after a doubling wait | clear, **C23 met** | Other versions keep their grace (C9.3). A slow fetch is a pace, not a drop. Bounded waits, nothing ended for good |
| 4 | #692, BLUE-085, D334: a stater whose layers ask went stale held back for a growing wait; one stater holds at most 512 of 4,096 probation slots | **clear with a condition (C24)** | The hold-back is per stater and bounded, and other peers still retake. But a retake skipped for this node's own bounds (the slots, or D330's 64 a window) is answered `Dropped` with no ask, and lost until the peer pushes again. 8 identities can fill the slots |

## Notes

- **C24: a retake skipped for this node's own bounds is asked again,
  not lost.** A Black condition for Grey or Blue, labelled in-round,
  for the next Part A. #692 may merge first.
  1. When a dropped version stated heavier is not retaken because
     `retakeProbe.room` (node-wide or per stater) or `p.retakeRoom` said
     no, schedule a versions ask to that stater for that batch number
     after the window ends or a slot frees, under the same pace as
     `askDropped`. Don't let `doneVersions` end that want. The
     hold-back for the stater's own stale ask may stay as it is.
  2. **Tests:**
     - an honest stater's 65th dropped version stated heavier in one
       `askTTL` window is still taken later, with no new push;
     - with all probation slots held by other staters, an honest
       peer's heavier version is taken once a slot frees, with no new
       push, and the node ends on it;
     - RED-195's case still holds a stale stater back.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C23: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths (retake D330, push trigger D331, walk
    trigger D333).
  - C12.3: holds.
  - C24: new, next Part A.
- **Backlog:** `TestANodeWithOnlyBatchPeersFillsItsSlots` fails about
  once in 20 runs under `-race`, also on Round 46's `main`. Fix, don't
  skip.

  All still hold.

## How Black checked

- Read #691 on `main` at `f10d5a0`:
  - D333;
  - `pkg/p2p/batchask.go` (`handleBatchReply`, `askDropped`,
    `doneVersions`, `versionsAnswer`, `retakeRoom`), `release.go`
    (`takeRivalOne`) and `retakeprobe.go` (`layersPending`);
  - `pkg/node/versions.go` (`PruneRetaken`), `pkg/seriesver`
    (`PruneSome`) and `pkg/batchver` (`PruneSome`, `pruneTips`);
  - the C12.1c and C23 tests.
- Read #692 (D334): `retakeprobe.go` (`room`, `holdBack`, `per`,
  `until`), the `batchask.go` changes, the BLUE-085 tests and RED-195.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times under `-race`
    on `main` and on `cd85491`, and 20 times without;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5`, for 60 s each, and `FuzzBatchReply`, for 30 s.
- On #692 merged with `main`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p`, `node`, `seriesver` and `batchver`, and the related
  tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.96 s | 2.08 s, 2.18 MB | 1.96 s, 1.54 MB |
  | #692 | 2.08 s | — | — | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.27 s |
  | #692 | 1.23 s | — |
