# Credit-series Round 44, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 44 as it stands for Part D:

- `main` at `ed1c81d`, from #681 to #683:
  - Merged: White's Round 43 review (#681) and Black's CREDIT-ROUND-43D
    (#682).
  - **D329 (S6-11): pools named by number.** A batch-of answer to a
    peer at `credit-items` 8 goes as type 84 mark 2 and names each pool
    asked by its number. The asker indexes that one pool id
    (`IndexPoolAt`) once the batch is held.
  - **D329 (S6-11): stated weights on versions replies.** Between two
    nodes at 8, a versions reply states the replier's weight of each
    version. The asker takes the page heaviest stated first.
  - **D329: the plan to retire types 11 and 14**
    (`docs/proposals/credit-series/retire-types-11-14.md`), which Black
    asked to see. Nothing of it is built.
- Red found nothing, so there's no Blue fix this round.
- White is reviewing compatibility alongside this review.

**Result: 4 clear, 1 of them with a condition (C12.1, now due), 0
blocked. Black agrees the plan, with two notes. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
- **A pool named by number can't index a wrong pool.**
  - `IndexPoolAt` works out the pool id at that number itself, in each
    held version that has the number, and indexes only when it matches
    the id named.
  - A pair that doesn't match indexes nothing, with no offence.
  - Pool ids are unique per batch version (D314), so at most one
    version matches.
  - The pairs kept from one peer are bounded (256, the newest kept).
  - So a peer can only speed up routing to a pool that's really there.
- **Stated weights only reorder a page.** `byStated` sorts the page's
  releases, and every release on the page is still taken, in that
  order, through `handleRelease` and the same checks. Nothing reads a
  stated weight when selecting. Each version is weighed from what the
  node holds (B1.7). A lying peer can only change the order within one
  page of its own reply.
- **The gap: C12.1 is now due.**
  - C12.1 (CREDIT-ROUND-12D) says a version a Prune dropped, stated
    heavier by a peer, is taken again through `AddRelease`, whether or
    not `Dropped` is true. Since Round 17 it has waited for stated
    weights, and D329 is the first stated weight on a release.
  - Today, by reading: `handleBatchReply` uses the stated weight only to
    sort, and `node.TakeRival` answers `Dropped` before `AddRelease`. So
    a dropped version that later becomes heavier is still refused as
    `Dropped`, even when a peer states it heavier, until it leaves the
    `RememberDropped` window.
  - That's the case C12 was written for. A node stuck on a lighter
    version while its peers select the heavier one is the disagreement
    SB 8.3 and 8.4 rule out. It isn't new in this round: it has been
    open since Round 12, waiting for this wire. But now the wire is
    here, it should land in the next Part A. See C12.1 in the Notes.
- **The plan to retire types 11 and 14 keeps Black's rule.** No path is
  removed before another carries the same data, and nothing about what
  is valid changes. Black agrees it, with the two notes below.
- **C18.2 holds, unchanged from Round 43.**
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.98 s at 32 KiB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.27 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - The new S6-11 tests pass 10 runs under `-race`.
  - The broad run of new and related tests reported one failure the
    first time, across `p2p`, `wire` and `seriesver`, 10 runs each under
    `-race`. The script cut the output, so the failing test wasn't
    named. The same run passed twice more in full (`p2p` 10 runs alone,
    then all three packages again). Black's script now keeps failure
    lines. Grey may want to watch for it.
  - `TestALateHostWithLittleRoomWalksWithOnePeer` passes 5 runs under
    `-race`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5` ran 60 s each, and `FuzzBatchReply` 30 s, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #681, #682: White's Round 43 review and CREDIT-ROUND-43D merged | clear | As reviewed in CREDIT-ROUND-43D |
| 2 | #683, D329: batch-of answers name pools by number (type 84 mark 2, `credit-items` 8); the asker indexes each with one pool id worked out | clear | The asker works out the id itself and indexes only a match; a wrong pair indexes nothing. Kept pairs bounded. Routing only |
| 3 | #683, D329: versions replies state each version's weight; the asker takes the page heaviest stated first | **clear with a condition (C12.1, now due)** | Only reorders a page; every release is still taken and checked, and selection reads no stated weight (B1.7). But with stated weights on the wire, C12.1 is due: a dropped version stated heavier is still refused as `Dropped` |
| 4 | #683, D329: the plan to retire types 11 and 14 | clear, agreed with notes | Keeps Black's rule: no path removed before another carries the same data, no change to what is valid. See Notes |

## Notes

- **C12.1: a dropped version stated heavier is taken again.** A Black
  condition for Grey, labelled in-round, for the next Part A. It must
  land before Black confirms step 6.
  1. **When a versions reply states a release heavier than this node's
     weight of its held version at that batch, and the release is
     `Dropped`, take it through `AddRelease` anyway.** For example, add
     a flag to `TakeRival`, or a `Holder` call that forgets the id from
     `dropped` first. Then ask its pools and layers (C9), so the node's
     own weight can reach what the peer stated.
  2. **Selection still reads no stated weight.** Once held, the version
     is weighed from what the node has. If it isn't heavier, a later
     Prune drops it again. That's the only cost of a lying peer, and the
     asks are already paced (W-43).
  3. **No depth limit and no cap that ends it for good.** A pace on how
     often one peer's stated weights make the node retake dropped
     versions is fine, as long as a later reply can retake it.
  4. **C12.3 holds with it:** taking a dropped version again in answer
     to this node's own versions ask isn't a repeat (`answering`, C15.3).
  5. **Test:** a node holds version A of a batch and drops version B in
     a Prune. B then gains layers at a peer, which states B heavier in a
     versions reply. The node ends on B. Without the change, it stays on
     A.
- **The plan to retire types 11 and 14: two notes.**
  1. **Step 2, once the owner sets a floor (W-51):** a peer below the
     floor should be refused at the hello with a clear reason, not kept
     and half served. Its 14 and 19 would otherwise be ignored without
     notice.
  2. **Step 4's done test should also cover a heavier rival, not only a
     sync.** Two nodes using only the credit path (with the test-only
     setting) should adopt a heavier rival history from the pool root,
     as in `TestOrange083Adoption`, and C18.2 should still be met with
     the setting on. That checks that weighing and chasing don't depend
     on the pool-wide path either.
- **`IndexPoolAt` works out pool ids under the `Holder` lock**, one per
  held version that has the number. RED-166 keeps that work outside the
  lock elsewhere. With many rivals of one batch, this holds the lock a
  little longer. That's not a consensus matter. Red may want to look
  (backlog).
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging, C12.1, C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C22: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: due now, next Part A.
  - C12.3: with C12.1.

  All still hold.

## How Black checked

- Read #683 on `main` at `ed1c81d`:
  - D329 and the plan;
  - `pkg/wire/batch.go` and `batchask.go`;
  - `pkg/seriesver` (`Stated`, `PoolNumber`, `IndexPoolAt`, `Dropped`,
    `Prune`);
  - `pkg/p2p/batchask.go` (`handleBatchAsk`, `handleBatchReply`,
    `byStated`, `poolRefsOf`, `notePoolRefs`, `usePoolRefs`);
  - `creditask.go` (`handleCreditAsk`), `release.go` (`handleRelease`,
    `takeRelease`, `takeRival`, `takeRivalOne`) and `peer.go`
    (`dispatch`);
  - `pkg/node/versions.go` (`TakeRival`);
  - C12 in CREDIT-ROUND-12D, and its carry through Rounds 15 to 19.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race` (run three times,
    as above);
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5`, for 60 s each, and `FuzzBatchReply`, for 30 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.98 s | 2.08 s, 2.18 MB | 1.97 s, 1.54 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.27 s |
