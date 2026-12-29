# Credit-series Round 31, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 31 as it stands for Part D:

- `main` at `8f90fbd`, from #641:
  - Round 30 merged: Black's CREDIT-ROUND-30D and Rainbow's Round 30
    report.
  - D304, for S6-30 and S6-23:
    - On a growing series whose batches' fields follow (one version of
      each batch), an item naming a pool of a batch this node doesn't
      hold is now Unknown, not refused. It asks the sender for the
      batch.
    - This node answers such an ask with its newest release, marked.
    - A marked answer is kept and its pools indexed, but it isn't
      rewarded or passed on.
    - Items waiting on the batch are taken in again once it's kept.
- Red found nothing, so it opened no PR. It checked a marked answer
  racing an honest push and found the release still spreads. Part C
  didn't run.

**Result: 3 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - The engine change (`pkg/engine/pools.go`) turns `ErrNotFollowed`
    into `Unknown` for an item whose pool id is in none of the batches
    held here.
    - Neither result takes the item.
    - Neither is an offence (`creditpool.Invalid` skips both).
    - So no item that was refused before is now accepted, and none that
      was accepted is refused.
  - `PoolIndex` covers every pool of every held batch, followed or not.
    So an item of a held batch's pool that this node doesn't follow is
    still "not followed", and doesn't ask for the batch again.
  - The rest is asks, answers, rewards and forwarding.
- **The implied answer is sound.**
  - An implied series has one version of each batch, and a release
    proves every batch before it. So the newest release answers every
    pool asked of a held batch.
  - Each ask gets one release, inside the existing ask bounds.
  - An ask naming no held pool gets nothing.
- **C17 and FW 8 hold, with one gap (C20).**
  - A marked answer is requested data. It's kept but not passed on, and
    noted in `withheld`. If another peer pushes it after it's kept,
    `handleRelease` passes it on (RED-180, D287).
  - **The gap: an honest push that arrives at the same time as the
    marked answer is lost.** It happens in two cases, both checked in
    Black's internal test on the release queue:
    1. **Held in the window.** The marked answer is held in the
       series' release window, and the push of the same batch arrives.
       `releaseQueue.offer` keeps only a higher batch, so the push is
       dropped.
    2. **Checked in the worker.** The marked answer is being checked
       when the push arrives. The push is held and handed on after.
       But `workRelease` returns at once for a batch already held. It
       never checks `withheld`, so the push isn't passed on.
  - In both cases the node keeps the release as an answer and never
    passes it on from that push. The honest peer pushes each release
    once, so this node doesn't relay it until some peer sends it again.
    That's a delay, not a fork: the release is taken either way, and
    the pusher still sends it to its other peers.
  - It's what C17 exists to stop: a push during an ask is still passed
    on. See C20 in the Notes.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.27 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - The D304 tests (`TestImplied*`) and the C17 tests pass 10 runs
    under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #641: CREDIT-ROUND-30D and Rainbow's Round 30 report merged | clear | As reviewed in CREDIT-ROUND-30D |
| 2 | #641, D304: on an implied series, an item of a batch not held is Unknown, not refused, and asks for the batch | clear | Neither result takes the item, and neither is an offence. A held batch's unfollowed pool is still not followed. Unknown items are bounded by the wait bounds, as on the versions path |
| 3 | #641, D304: a batch-of ask on an implied series answered with the newest release, marked | clear | One release proves every batch before it. One message per ask, inside the ask bounds |
| 4 | #641, D304: a marked implied answer kept, indexed and noted in `withheld`, not rewarded or passed on; waiting items re-taken | **clear with a condition (C20)** | FW 8 holds, and a push after it's kept is passed on. But an honest push of the same batch that arrives while the answer is held in the release window, or being checked, is lost (Black's queue test). Fix in the next Part A |

## Notes

- **C20: a push racing an implied answer is still passed on.** For
  Grey's next Part A, labelled in-round, as a Black condition:
  1. In `releaseQueue.offer`, a push of the same batch as a held marked
     answer takes its place, so the push is the one taken (and
     rewarded, and passed on). The mark only ever loses to a push.
  2. In `workRelease`, a release that's already held when its turn
     comes, and wasn't marked, goes through `withheld.pushed`. If it
     was withheld from another peer, it's passed on, as `handleRelease`
     does.
  3. Add a regression test for each case: a marked answer from one
     peer and a push of the same batch from another, (a) held in the
     window and (b) during the worker's check. Each time the release is
     passed on.

  This is a delay only: the release is taken either way. But it's the
  delay C17 was written to stop.
- **Black's queue test.** An internal test drove `releaseQueue.offer`
  with a short window:
  - In the window case, the worker was handed only the answerer's
    marked copy; the push was dropped.
  - In the busy case, the push was handed on after the answer was kept,
    and `workRelease` returns for a batch already held.

  The test isn't part of any PR.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-06, S6-10, S6-11 and S6-21 carry C3, C11 paging, C12.1, C12.3
    and C13.2.
  - C20 is now on it too.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C19: met.
  - C20: new, for the next Part A.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #641 on `main` at `8f90fbd`:
  - D304;
  - `pkg/engine/pools.go`, against `creditpool.PoolIndex`, `ownPool`
    and `Invalid`;
  - `creditask.go` (`answerImpliedBatchOf`);
  - `release.go` (`handleRelease`, `takeRelease`, `workRelease`,
    `indexReleased`, `Released`);
  - `releasequeue.go` (`offer`, `startLocked`, `armLocked`);
  - the new tests.
- Checked D304 against C15, C17 (CREDIT-ROUND-19D), FW 8, RED-180 and
  D287. Wrote the release-queue test above for the race.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. The D304 and C17 tests ran 10
  times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.09 s, 2.08 MB | 1.98 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.27 s at 1,000 steps a second.
