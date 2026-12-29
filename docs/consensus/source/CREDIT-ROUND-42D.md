# Credit-series Round 42, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 42 as it stands for Part D:

- `main` at `8e4cd55`, from #673 to #676:
  - Merged: Blue's BLUE-082 (#673), White's Round 41 review (#674) and
    Black's CREDIT-ROUND-41D (#675).
  - **D325, C22: batch scopes cost only the scopes kept.**
    - `joinBatches` tells a whole batch by counts alone
      (`Holder.PoolCount`).
    - `splitBatches` pages each batch with `Holder.PoolIDsAt`, at most
      4,096 ids at a time and never more than the budget left.
  - **D325, W-49: a lagging node keeps a peer of a batch it lacks.**
    - A batch scope in the replier's own list whose batch isn't known
      here is kept as a stand-in part, never put in the book or listed.
    - The node asks that peer for the batch by id (kind 4,
      `AskReleases`).
  - **D325, W-50:** the hello's scope list joins batches before its
    limit is checked, and is worked out once per host.
  - **D325, tips:** tips skip pools that an item was already passed in
    between verification and the tips going out (Black's R40 note).
- **Blue's PR #677 (BLUE-083, D326)** fixes RED-193. `pendingOf` uses a
  set lookup, and `peerFollows` works it out before taking the peer
  lock.
- There's no wire change: the kind 4 ask exists since step 6c, and scope
  lists and discovery replies carry what they did. So White wasn't
  needed.

**Result: 6 clear, 0 with a condition, 0 blocked. C22 is met. Nothing
needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Batch
  scopes, stand-ins, scope lists and tips choose whom to ask and what to
  send. Every item still goes through the same checks.
- **C22 is met on all four points.**
  1. The split pages by the budget left (`PoolIDsAt`, at most 4,096 at
     a time) and never calls `PoolsOf`.
  2. The join compares counts and works out no pool id.
  3. Grey's `TestABatchScopeOfMillionsOfPoolsSplitsCheaply` uses a
     batch of 2^21 pools for eight splits and a join.
  4. There's no cap on batch size.

  Black's Round 41 throwaway test, run again on `main`, took 5 ms and
  1 MiB, against 23 s and 15 GiB in Round 41.
- **The stand-ins widen reach to a heavier history.** Before, a node
  behind on releases read an honest peer's only batch scope as nothing,
  and dropped the peer, though that peer held the release it needed
  next.
  - Now the peer is kept as partial for the series, and asked for the
    batch's release by id.
  - The release that comes back is taken through the same checks as
    any release.
  - The stand-in's pool id is a batch id, which no pool has, so it
    covers no pool. It never reaches the book or other nodes.
  - The ask is uncharged as an answer to this node's own ask, within
    the existing `maxAsked` and `answerCap` bounds.
- **The scope list (W-50) narrows only what this node itself follows.**
  A node following a few large batches used to send no list, so it was
  served as unscoped. Now it sends its batches. Its peers then send it
  only those batches' pool items, which is what it follows. Releases
  are still not narrowed (W-45).
- **Tips skipping pools already pushed is a delay at most, not a depth
  limit.**
  - The peer is already walking a chain in that pool.
  - The pool's selected tip is still reached by the chase, from the
    next push in that pool, or from other peers.
  - See the Notes for a narrower rule Grey may want.
- **C18.2 is back to its Round 39 level.** The 14% Black measured in
  Round 40 is gone.
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.97 s at 32 KiB, against
    2.35 s and 2.31 s in Round 41.
  - The fan test moved 2.18 MB at 8 KiB, against 3.32 MB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second. That's unchanged.
- **The race-only failure is fixed.**
  `TestALateHostWithLittleRoomWalksWithOnePeer` passed 5 runs under
  `-race`.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for:
    - the C22, W-49, batch-scope and follow-a-batch tests;
    - the BLUE-080 to BLUE-082 tests;
    - the discovery, scope-list and order tests;
    - the layers-ask and batch-ask tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzDiscovery5Reply` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.
  - On #677 merged with `main`: `go vet` and the full suite pass.
    `-race` passes on `p2p`, `peers`, `nodepolicy` and `wire`. The
    BLUE-083, BLUE-082, C22, W-49, discovery and catch-up tests pass
    10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #673 to #675: BLUE-082, White's Round 41 review and CREDIT-ROUND-41D merged | clear | As reviewed in CREDIT-ROUND-41D |
| 2 | #676, D325: batch scope split paged within the budget, join by counts (C22) | clear, **C22 met** | Work in proportion to scopes kept. 2^21-pool batch in Grey's test. Black's Round 41 test: 23 s down to 5 ms. No cap on batch size |
| 3 | #676, D325: an unknown batch in a replier's own list kept as a stand-in part, and its release asked for by id (W-49) | clear | Keeps a peer that holds the release this node needs next. The release goes through the same checks. Stand-in covers no pool and stays out of the book. Ask bounded by `maxAsked` and `answerCap` |
| 4 | #676, D325: the hello's scope list joins batches before `wire.MaxScopeList`, worked out once per host (W-50) | clear | Narrows only pool items of what this node follows. Releases not narrowed. Coverage fixed per host |
| 5 | #676, D325: tips skip pools an item was passed in before the tips go out | clear | A delay at most: the selected tip is still reached by the chase, the next push or other peers. Catch-up 14% faster. See Notes |
| 6 | #677, BLUE-083, D326: `pendingOf` by set lookup, before the peer lock | clear | Same result, linear cost. Discovery only. RED-193 fixed |

## Notes

- **The tips rule could be narrower** (backlog, Grey's choice). Any
  item passed to the peer in a pool marks that pool as walked. That
  includes a credit entry or a layer (`itemPool` covers both), and a
  pool entry on a lighter rival chain of the pool. In those cases the
  peer isn't necessarily walking the selected chain, so the selected
  tip waits for the next push or the chase. That's a delay only. Two
  narrower rules would do:
  - mark a pool only for a pool entry;
  - or mark the passed entry's hash, and skip a tip only when it's
    that hash.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1, C12.3
    and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C22: met. C22 was met in this round.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #676 on `main` at `8e4cd55`:
  - D325;
  - `pkg/p2p/batchscope.go` (`joinBatches`, `splitBatches`,
    `pendingBatch`, `pendingOf`, `withoutPending`, `askPending`);
  - `discovery.go` (`split5`, `splitListed`, `peerFollows`, `ping`);
  - `rank.go` (`setCategory`) and `peer.go` (`scopeList`);
  - `catchup.go` (`noteTold`, `sendTips`), `credititems.go`
    (`passCreditItem`) and `order.go` (`itemPool`);
  - `pkg/seriesver` (`PoolCount`, `PoolIDsAt`);
  - the new tests.
- Read #677 (D326, `pendingOf`, `peerFollows`) and RED-193.
- Black's Round 41 throwaway test, `TestBlack41BigBatchSplit`, run
  again on `main`: eight listed peers each naming the batch scope of a
  release of 2,097,152 pools, each split with a budget of 0. It took
  5.2 ms and allocated 1 MiB. It was not committed.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - the new and related tests, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzDiscovery5Reply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- On #677 merged with `main`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p`, `peers`, `nodepolicy` and `wire`, and the new
  tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.18 MB | 1.96 s, 1.54 MB |
  | #677 | 2.12 s | — | 2.09 s, 2.18 MB | 1.98 s, 1.54 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #677 | 1.23 s | — |
