# Credit-series Round 35, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 35 as it stands for Part D:

- `main` at `5976040`, from #648 to #651:
  - Red's RED-189 finding (#648) and Black's CREDIT-ROUND-34D (#649)
    merged.
  - #650 sets White to on call. Any team may call White in, by the
    owner's choice.
  - D310 meets C21:
    - Batch-ask paging now goes on only while a page brings a version
      this node holds after taking it and didn't hold before.
    - There's no page cap.
    - A batch reply to an ask this node has open isn't charged to the
      replier's request budget.
  - D310 also fixes RED-189:
    - `Series.ReleaseOf(k)` looks a release up by number.
    - The versions holder indexes versions by batch number
      (`bySerial`).
- Red found nothing, so it opened no PR. Its note: `dispatch` doesn't
  close the ask, so several replies to one open ask can go uncharged.
- White reviewed D307, D309 and D310 for compatibility in its own
  Part D (#652). That closes the White review the Round 33 and 34 notes
  listed as owed.
- Part C didn't run.

**Result: 5 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - D310 changes when paging asks again and which replies are charged.
  - `ReleaseOf` returns the same release that the scan of `Releases()`
    found. `VersionsOf` returns the same versions in the same order.
- **C21 is met.** Black re-ran the Round 34 paging test on this `main`.
  A peer repeating a version that waits on a missing previous version,
  with the more marker on every page, is now asked once. Before, it
  was asked 601 times in 5 s.
  1. **New means kept.** `fresh` is set only when `hd.Has` is false
     before `handleRelease` and true after it.
  2. **No depth limit.** Nothing ends a fetch because of its length.
     - An honest peer's pages each bring kept versions, so paging goes
       on to the last page.
     - The edge in D310 is a version that waits in the release window
       and so doesn't count yet. A page holding only that version ends
       the paging, and a new ask starts it again. That's a delay, not
       a limit.
  3. **Not charged.** A batch reply with the request id of an open ask
     skips the request budget, as answers to batch-of asks already do
     (C15).
     - Red's note holds: replies are queued before
       `handleBatchReply` closes the ask, so more than one reply with
       the same id can pass uncharged.
     - Each extra one is dropped at once when it's handled, before
       anything is decoded. They're bounded by the open asks (16 per
       peer) and the peer's share of the inbox.
     - So it's harmless today. When asks get a caller, closing or
       counting the ask in `dispatch` would tighten it.
  4. **Tests.** `TestC21RepeatedVersionNotHeldEndsPaging` and
     `TestC21ManyPagesAreNotCharged` pass 10 runs under `-race`.
- **RED-189 is fixed without a new verdict.**
  - `ReleaseOf` reads `st.releases`, the same list `Releases` copied.
    It uses a direct index, with a search when the list doesn't start
    at batch 0.
  - `bySerial` is kept in step with `vers`. A version is added in
    `addRelease` and dropped in `Prune`, the only two places `vers`
    changes.
  - Both lookups answer the asker only. Neither one feeds what's taken
    or weighed.
- **White's findings (W-39 to W-42) don't touch consensus.**
  - They cover how a new form value is added and the cost of an
    unknown ask kind.
  - They also cover growing the reply cap without a version bump, and
    trailing bytes on an ask.
  - Each one is about the wire or peer policy. Grey chooses before the
    first tag.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for the C21 tests, the RED-189
    tests and the batch-ask tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzSection5` and `FuzzBatchReply` ran 60 s each, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #648, #649: RED-189 (finding) and CREDIT-ROUND-34D merged | clear | As reviewed in CREDIT-ROUND-34D |
| 2 | #650: White to on call | clear | How the teams work |
| 3 | #651, D310: paging asks again only while a page brings a version kept now and not before; no page cap | clear (C21 met, points 1, 2 and 4) | Black's paging test now gets one ask, not 601 in 5 s. An honest peer pages to the end. A version waiting in the window only delays a fetch |
| 4 | #651, D310: a batch reply to an open ask isn't charged | clear (C21 met, point 3) | As C15. Extra replies to one ask are dropped before decoding and bounded by the open asks and the inbox share (Red's note) |
| 5 | #651, D310: RED-189, `ReleaseOf` and `bySerial` | clear | Same answers, found without copying or walking the chain. `bySerial` changes wherever `vers` does |

## Notes

- **White's review is done** (#652, docs/white/source/CREDIT-ROUND-35D.md).
  - D307 and D310 are compatible. D309 is compatible, with suggestions.
  - W-40 (an unknown ask kind is an offence) and W-41 (the reply cap
    can't grow without a version bump) need Grey's choice before the
    first tag. Neither is a consensus matter.
  - S6-01 and S6-05 no longer wait on White.
- **For when batch asks get a caller** (Red's note): close or count
  the open ask in `dispatch`, so only one reply per ask goes uncharged.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-06, S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1,
    C12.3 and C13.2.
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

- Read #651 on `main` at `5976040`:
  - D310;
  - `pkg/p2p/batchask.go` (`hasBatchAsk`, `batchReleases`,
    `handleBatchReply`) and `peer.go` (`dispatch`, the inbox);
  - `pkg/series/batch.go` (`ReleaseOf`);
  - `pkg/seriesver/seriesver.go` (`bySerial`, `addRelease`, `Prune`,
    `VersionsOf`), and every place `vers` changes;
  - the new tests.
- Read White's #652 and the AGENTS.md and CADENCE.md change in #650.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - Black's Round 34 paging test: 1 ask in 5 s;
  - the C21 and RED-189 tests and the batch-ask tests, 10 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzSection5` and `FuzzBatchReply`, for 60 s each.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.97 s | 2.09 s, 2.09 MB | 1.97 s, 1.45 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
