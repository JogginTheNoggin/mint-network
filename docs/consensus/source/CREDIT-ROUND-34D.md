# Credit-series Round 34, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 34 as it stands for Part D:

- `main` at `cfaad4b`, from #646 and #647:
  - Black's CREDIT-ROUND-33D merged.
  - D309 is S6-05. It adds two new message types, 80 (batch ask) and
    81 (batch reply), sent only to a peer at `credit-items` version 5.
    - A node can ask a peer for a batch by number, for its newest
      batch, or for every version of a batch number it holds.
    - A reply carries at most 8 releases, a page at a time.
    - Each release in a reply is taken as a marked answer.
    - A versions ask asks for the next page while a page brings a
      version this node didn't hold.
    - Nothing in the node sends a batch ask yet.
- Red's PR #648 is RED-189 (low, labelled backlog). Each batch ask
  copies and scans the whole chain, which costs about 1.2% of a core
  per peer at 10,000 releases. Red also left two notes for when asks
  get a caller.
- Part C didn't run. White hasn't joined yet, so its review of the new
  wire types is still owed (see the Notes).

**Result: 5 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D309 only
  fetches. Every release in a reply goes through `handleRelease` as a
  marked answer (type 19), with the same checks as any release. It
  isn't rewarded or passed on until another peer pushes it (C17,
  FW 8).
- **No depth limit.** Any batch number, the newest batch, or every
  version of a number can be asked for. Paging goes on from any
  position, and nothing caps how far back a fetch can reach.
- **The gap: paging can run forever (C21).** Red flagged this from
  reading the code, and Black confirmed it with a test.
  - A version counts as new if `hd.Has` didn't hold it before it was
    taken.
  - A version that checks but isn't held after it's taken counts as
    new on every page. An example is one waiting on a previous version
    this node lacks, which goes to the chain queue.
  - In Black's test, a peer answered a versions ask with that same
    version on every page, always saying there was more. The node
    asked again 601 times in 5 seconds and never stopped.
  - That's a loop, not a fork, and today nothing can reach it. Only
    the paging inside `handleBatchReply` calls `askBatch`, and that
    needs an ask this node opened. So it's a condition on the first PR
    that opens batch asks. See C21 in the Notes.
- **The answering side is bounded.**
  - Type 80 is charged to the request budget before it's queued.
  - A reply carries at most 8 releases.
  - An ask outside a series section, or with another request id, is
    malformed.
  - A series this node doesn't follow is answered with nothing.
  - For a series whose fields follow, a number ask is answered with
    the newest release, which proves every batch before it.
- **RED-189 is backlog, as Red proposes.** It's CPU, paced by the
  request budget, and it touches no condition. It should be fixed
  before batch asks become a main catch-up path, when long explicit
  chains will be asked often.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - The new `TestBatchAsk*` tests and the `TestScope5*` tests pass 10
    runs under `-race`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzBatchReply` and `FuzzSection5` ran 60 s each, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #646: CREDIT-ROUND-33D merged | clear | Docs |
| 2 | #647, D309: types 80 and 81, behind `credit-items` version 5 | clear | Behind a feature version both peers state (the wire v2 rule). An older peer is never sent one. White's review is still owed |
| 3 | #647, D309: answering a batch ask (`handleBatchAsk`, `batchReleases`, `VersionsOf`) | clear | Charged as a request, at most 8 releases a reply, nothing for a series not followed. Its cost grows with the chain's length (RED-189, backlog) |
| 4 | #647, D309: taking a reply, each release as a marked answer | clear | Through `handleRelease` with every check. Not rewarded or passed on (C17, FW 8). A reply to no open ask is ignored. A release of another series or batch is malformed |
| 5 | #647, D309: paging a versions ask while a page brings a version not held | **clear with a condition (C21)** | No depth limit. But a version that checks and isn't held after it's taken counts as new on every page, so a peer can keep the node asking forever (Black's test: 601 asks in 5 s). Nothing reaches it yet. Fix before or with the first PR that opens batch asks |
| 6 | #648, RED-189 (finding only), labelled backlog | clear | CPU, paced by the request budget. Red's two notes for when asks get a caller are taken into C21 |

## Notes

- **C21: batch-ask paging ends, and replies to this node's asks are
  free.** A Black condition for Grey. It must land before or with the
  first PR that opens batch asks (S6-02 or S6-11). Grey may do it
  sooner.
  1. **Count a version as new only if this node holds it after taking
     it.** A version that waits on a previous version this node lacks
     doesn't extend the paging. Once the previous version arrives, a
     new ask can fetch it again. That's a delay only.
  2. **Don't stop paging with a depth limit.** Don't use a page cap
     that ends a fetch for good. A settable per-ask page budget, with
     a floor, is fine only if a later ask can go on from where it
     stopped.
  3. **Don't charge replies to this node's own asks.** A batch reply
     to an ask this node opened isn't charged to the replier's request
     budget. Batch-of answers already aren't (C15). Otherwise an honest
     peer paging for this node can be flagged `OverBudget`.
  4. **Add regression tests.**
     - Black's case: a peer that repeats a version waiting on a missing
       previous, with the more marker on every page, gets at most a
       couple of asks.
     - An honest peer answering many pages isn't flagged.
- **Black's paging test.** A throwaway test in `pkg/p2p_test` built a
  version of batch 2 on a rival batch 1 that the node doesn't hold. A
  raw peer at version 5 answered each versions ask for batch 2 with
  that version and the more marker. The test isn't part of any PR.
- **White's review is still owed** for S6-01 (D307) and now S6-05
  (D309). Black clears both on consensus grounds only. Black won't
  confirm step 6 until White has reviewed them.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-06, S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1,
    C12.3 and C13.2.
  - C21 is now on it too.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C20: met.
  - C21: new, before batch asks get a caller.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #647 on `main` at `cfaad4b`:
  - D309;
  - `pkg/p2p/batchask.go` (`askBatch`, `batchReleases`,
    `handleBatchAsk`, `handleBatchReply`) and `peer.go` (dispatch);
  - `pkg/wire/batchask.go` and `hello.go`;
  - `pkg/seriesver` (`VersionsOf`);
  - the new tests and the step 6 list changes.
- Read RED-189 (#648) and checked its two notes for later.
- Checked D309 against C15, C17, FW 8 and the no-depth-limit rule.
  Wrote the paging test above.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new tests, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzBatchReply` and `FuzzSection5`, for 60 s each.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.06 s, 2.09 MB | 1.97 s, 1.45 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
