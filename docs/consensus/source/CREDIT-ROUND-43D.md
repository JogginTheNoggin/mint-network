# Credit-series Round 43, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 43 as it stands for Part D:

- `main` at `7b899ea`, from #677 to #680:
  - Merged: Blue's BLUE-083 (#677) and Black's CREDIT-ROUND-42D (#678).
  - **D327 (S6-29): slots for batch followers.**
    - A node that follows a batch, or some pools, keeps no series-level
      slots. It relies on its pool peers for the series' batches.
    - Only a pool entry now holds back a pool's tip (Black's R42 note).
  - **D328 (S6-02, part): a batch travels as type 84.**
    - `U8` mark ∥ the release's byte form, behind `credit-items` 7.
    - A version 7 peer is sent no type 14 or 19. A peer below version 7
      gets 14 and 19 as before.
- Red found nothing, so there's no Blue fix this round.
- White is reviewing type 84's compatibility alongside this review.

**Result: 4 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
- **Type 84 is taken exactly as the release type it stands for.**
  - `dispatch` turns 84 back into 14 (mark 0) or 19 (mark 1) before
    anything else reads it. That includes the request budget
    (`budgetKind`), the answer credit and the mark (C17), so every
    release rule applies unchanged: scope5 sections, the wrong-batch
    check (D307), holding back behind a run, and walking back.
  - On the send side, the writer turns 14 and 19 into 84 as each
    message is written. Every send path goes through `writeLoop`, so
    none is missed.
  - A version 7 node still takes 14 and 19 from a peer below version
    7, and sends it those.
  - The mark adds one byte, against a 16 MiB frame limit, so no release
    that fitted before is shut out.
  - A malformed 84 (a bad mark, or no release bytes) closes the
    connection, like any malformed message, so only the peer that sent
    it is affected.
  - So two nodes with the same releases reach the same versions,
    whether they meet over 84 or over 14 and 19.
- **Batch followers without series slots still reach every release,
  including rivals.**
  - Every pool follower reads the series' releases (D303).
  - A peer sends its releases on connect and pushes each new one to
    every follower.
  - A batch this node lacks is asked of the peer that named it (D304,
    D325).
  - So dropping series slots narrows whom the node keeps, not which
    histories it can reach. `TestANodeWithOnlyBatchPeersFillsItsSlots`
    shows a new batch taken with no series-level coverage.
- **The tips rule is narrowed as Black suggested.** A credit entry or a
  layer no longer holds back a pool's tip. Only a pool entry, which
  starts the same walk, does.
- **C18.2 holds, unchanged from Round 42.**
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.97 s at 32 KiB.
  - The fan test moved 2.18 MB at 8 KiB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for:
    - the type 84, batch-slot and catch-up tests;
    - the C22, W-49, batch-scope and BLUE-080 to BLUE-083 tests;
    - the discovery, scope-list and order tests;
    - the layers-ask and batch-ask tests.
  - `TestALateHostWithLittleRoomWalksWithOnePeer` passes 5 runs under
    `-race`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzBatch`, `FuzzDiscovery5Reply` and `FuzzSection5` ran 60 s
    each, and `FuzzBatchReply` 30 s, with no failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #677, #678: BLUE-083 and CREDIT-ROUND-42D merged | clear | As reviewed in CREDIT-ROUND-42D |
| 2 | #680, D327 (S6-29): a node following batches or pools keeps no series-level slots | clear | Node policy. Every pool follower reads the series' releases, peers push each new one, and a missing batch is asked of the peer that named it. Narrows whom the node keeps, not what it can reach |
| 3 | #680, D327: only a pool entry passed to a peer holds back that pool's tip | clear | Black's R42 note. A credit entry or layer leaves the tip due |
| 4 | #680, D328: type 84 (mark ∥ release) behind `credit-items` 7, in place of 14 and 19 to version 7 peers | clear | Turned back into 14 or 19 at dispatch, before the budget, mark and every release rule. Converted at the single writer. Peers below version 7 unchanged. One more byte against a 16 MiB frame. White reviewing bytes |

## Notes

- **Retiring types 11 and 14** from the credit-series path is left for
  S6-02's own plan (D328). When it comes:
  - a node must still be able to take every release and entry it could
    take before, from some path, until a public tag sets a floor;
  - Black should see the plan before Part A builds it.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-10, S6-11 and S6-21. These carry C3, C11
    paging, C12.1, C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C22: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #680 on `main` at `7b899ea`:
  - D327 and D328;
  - `pkg/wire/batch.go`, `credititems.go` and `hello.go`
    (`OwnFeatures`);
  - `pkg/p2p/peer.go` (`batch84`, `writeLoop`, `readLoop`,
    `dispatch`, the budget and answer-credit checks);
  - `catchup.go` (`noteTold`) and `credititems.go`
    (`passCreditItem`);
  - every caller that writes a frame, and every check on the release
    types;
  - the new tests (`TestABatchTravelsAsItsOwnType`,
    `TestBatchPushStandsForARelease`,
    `TestANodeWithOnlyBatchPeersFillsItsSlots`).
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzDiscovery5Reply` and `FuzzSection5`, for 60 s
    each, and `FuzzBatchReply`, for 30 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.18 MB | 1.97 s, 1.54 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
