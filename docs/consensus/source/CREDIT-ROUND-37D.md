# Credit-series Round 37, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 37 as it stands for Part D:

- `main` at `bf05546`, from #656 and #657:
  - Black's CREDIT-ROUND-36D merged.
  - D312 is S6-06 and S6-07: layers asks, types 82 and 83, behind
    `credit-items` version 6.
    - A node asks a peer for the layers it counted on one target at
      one level. The peer answers in the order it counted them, up to
      256 nonces a page.
    - A node asks for these when an entry it asked for, or the chase
      gave it again, makes targets newly held. It asks the peer that
      sent the entry.
    - Each layer in a reply is counted once by its hash, kept, and not
      passed on or rewarded.
    - Paging goes on while a page brings a layer that counts here and
      wasn't in an earlier page of the same fetch. There's no page cap.
    - Black's Round 35 note is built. Only the first reply to an open
      batch or layers ask is free of the request budget.
    - `tally.Target` keeps its counted layers' nonces in arrival order
      (`Page`).
- Red found nothing, so it opened no PR. Its note: a reply is about 24
  times the ask in bytes, capped by the request budget at about 20 KB/s
  per peer. Only distinct valid layers keep paging going.
- White reviewed D312 alongside this review (#658). It found it
  compatible, with one condition, W-43, which is peer policy.
- Part C didn't run.

**Result: 5 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - A fetched layer goes through `node.AddLayer`, the same check and
    count a pushed layer gets. It's counted once by its hash, so a
    peer's order changes nothing, and a layer that doesn't check is an
    offence.
  - The tally's sum is unchanged. The new `order` list is written
    next to `seen` in `Add`. It's read only by `Page`, and it's
    dropped with its target in `Forget` and `Release`.
  - So two nodes with the same layers weigh every history the same, as
    before. A node that fetches more layers only has more information.
- **This is what C7.3 asked for.** A target the tally forgot, or whose
  layers were pushed while it wasn't held, can now have its layers
  fetched again from the peer that sent the entry.
- **No depth limit, and paging ends.**
  - Nothing caps how many pages a fetch takes.
  - Every page that goes on must bring a valid layer, with real work,
    that wasn't in an earlier page of the fetch. So an honest peer
    runs out of pages.
  - A peer that repeats a page is asked once more, then not again.
  - A peer that keeps paging by sending new valid layers is doing the
    same work it would need to push them. That's weight, which is
    exactly what layers are for.
- **A layer this node already counted doesn't cut a page short.**
  Black's throwaway test pushed the first layer of a page from another
  peer before the reply came. All 10 layers in the reply were still
  counted.
- **Charging.**
  - A layers ask is charged to the asker as a request, and an unknown
    level gets an empty reply (W-40's rule).
  - The first reply to an open ask is free, and a second reply with
    the same id is charged. That closes Black's Round 35 note for both
    kinds of ask.
- **White's W-43 is peer policy, not consensus.** The asker doesn't
  pace its layers asks, but each one is charged to its request budget
  at the answering peer. So a big fetch can get an honest node flagged
  by the peer it asks.
  - That costs reach (the node may be dropped mid-fetch), not
    agreement. The layers can be fetched again.
  - Black agrees it should be fixed, as White asks. Once fixed, fetching
    stays a delay and never cuts a node off from the layers of a
    heavier history.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - With 3 peers, traffic went from 2.09 MB to 2.21 MB at 8 KiB, and
    from 1.45 MB to 1.56 MB at 64 KiB. That's about 6%, from the new
    layers asks during catch-up, well under the 25% that calls Orange.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.25 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for the new layers-ask tests, the
    batch-ask and C21 tests, and `TestPageKeepsArrivalOrder`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzLayersReply` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #656: CREDIT-ROUND-36D merged | clear | Docs |
| 2 | #657, D312: types 82 and 83 behind `credit-items` version 6; the answer in the answerer's counted order (`tally.Page`, `Holder.LayersPage`, `Engine.LayersPage`) | clear | The tally's sum and `seen` are unchanged; `order` is read only by `Page`. An empty reply for anything not held. Charged as a request. White: compatible |
| 3 | #657, D312: newly held targets' layers asked of the entry's sender; each layer counted once, kept, not passed on or rewarded | clear | Same `AddLayer` check and count as a push, so no history weighs differently given the same layers. Meets C7.3's aim |
| 4 | #657, D312: paging while a page brings a new, counted layer, with no page cap | clear | No depth limit. Each page that goes on needs new valid work. A repeating peer is asked once more. A layer already counted doesn't end a page (Black's test) |
| 5 | #657, D312: only the first reply to an open batch or layers ask is uncharged | clear | Closes Black's Round 35 note |

## Notes

- **White's W-43** (pace layers asks at the asker so an honest fetch
  doesn't run over the answerer's request budget) is White's
  condition. It's peer policy. Black agrees, and asks that the fix
  keep the rule that nothing ends a fetch for good.
- **A want past the queue limit is dropped.** A target past
  `maxLayerWants` (4,096 per peer) isn't asked, and its layers come
  only as pushes. That's a delay, as Grey notes, but a large chase
  could hit it. The whole-step order-independence test should cover a
  node that takes many entries at once and still ends with the same
  layers counted.
- **Black's duplicate-first test** (`pkg/p2p_test`, throwaway): a
  layer pushed from another peer was counted before the reply that
  starts with it, and all 10 layers in the reply were counted. It
  isn't part of any PR.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1, C12.3
    and C13.2.
  - The rest of S6-18.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C21: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #657 on `main` at `bf05546`:
  - D312;
  - `pkg/p2p/layersask.go`, `credititems.go` (`wantLayers`),
    `batchask.go` (`claimBatchAsk`) and `peer.go` (`dispatch`);
  - `pkg/tally/tally.go` (`Add`, `Page`, `Forget`, `Release`);
  - `pkg/seriesver` and `pkg/engine` (`LayersPage`);
  - `pkg/node` (`AddLayer`'s result);
  - `pkg/wire/layersask.go` and `hello.go`;
  - the new tests.
- Checked D312 against C7.3, C8, C21, FW 8 and the no-depth-limit rule.
  Wrote the duplicate-first test above. Read White's #658.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new tests, the batch-ask and C21 tests and
    `TestPageKeepsArrivalOrder`, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzLayersReply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.10 s | 1.98 s | 2.08 s, 2.21 MB | 1.98 s, 1.56 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.25 s at 1,000 steps a second.
