# Credit-series Round 38, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 38 as it stands for Part D:

- `main` at `42b39dc`, from #659 to #661:
  - Merged: Black's CREDIT-ROUND-37D (#659), White's Round 37 review,
    and Rainbow's Round 37 report with a cadence change and
    `scripts/bench-ab.sh` (#660).
  - D313 meets White's W-43. Batch and layers asks to one peer are now
    paced:
    - **The setting.** `p2p.asks_per_minute` has a default of 300, a
      floor of 1 and a ceiling of 6,000.
    - **Shared window.** Each ask also counts in the chase's request
      window, and goes out only while that window has room.
    - **Nothing is dropped.** An ask with no room waits and tries again
      after a second. The next page of a layers fetch goes first in
      its queue.
- Red found nothing, so there's no Blue fix and no Orange proposal.
  Part C didn't run.
- **White wasn't needed.** Black checked the diff:
  - no wire, byte or stored-format change;
  - one new optional field in the node policy (`asks_per_minute`),
    which is a settings file, not a ledger or wire format.

**Result: 4 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D313 only
  changes when an ask goes out. Every release and layer a reply brings
  is checked and counted as before.
- **Pacing slows a fetch but never ends it.**
  - `askBatchPage` retries each second until the peer is gone, and a
    waiting layers page stays at the front of its peer's queue.
  - The ceiling (6,000) and floor (1) are settable, as the owner's
    rule on limits asks. Even at the floor, a fetch goes on, only
    slower.
  - Black's Round 34 paging test still gets one ask (C21).
- **The chase still has room at the default.**
  - At the default, asks take at most half of the peer's request
    budget (300 of 600), so the chase keeps the other half.
  - Asks also yield whenever the chase's window is full (`paced`).
  - Catch-up and the deep rival took the same time as before (below).
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - With 3 peers, traffic was 2.19 MB at 8 KiB and 1.54 MB at 64 KiB,
    a little under Round 37's figures.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - `TestLayersAsksStayUnderTheAnswerersBudget` passes 10 runs under
    `-race`. So do the layers-ask, batch-ask and C21 tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzLayersReply` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #659, #660: CREDIT-ROUND-37D, White's Round 37 review, Rainbow's Round 37 report, the cadence change and `scripts/bench-ab.sh` merged | clear | Docs, team rules and a benchmark script |
| 2 | #661, D313: batch and layers asks paced per peer (`p2p.asks_per_minute`, 1 to 6,000, default 300) and counted in the chase's window | clear | Settable, with a floor and a ceiling. Only when an ask goes out. An ask without room waits and retries, never dropped (no depth limit). W-43 met |
| 3 | #661, D313: the next page of a layers fetch goes first in the queue, carrying what earlier pages counted | clear | The same paging rule as D312 (a new counted layer each page). It now waits for room instead of going out at once |
| 4 | #661: `asks_per_minute` in the node policy | clear | An optional settings field (`omitempty`). Not a wire, byte or stored ledger format, so White isn't needed |

## Notes

- **Asks set at or above the chase's pace.**
  - An operator who sets `asks_per_minute` at or above the chase's
    request pace lets asks fill the whole window, leaving the chase
    only the gaps.
  - That's a delay, by the operator's choice, and both still finish:
    the ask backlog is bounded (4,096 targets and 16 open asks per
    peer).
  - It would be safer for the chase to keep a share, for example by
    holding asks to half of the learned pace. Grey's call.
- **A policy file with the new field** won't load in an older build,
  since policies are read strictly. That's the same as every earlier
  new policy field, and it's not a consensus matter.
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

- Read #661 on `main` at `42b39dc`:
  - D313;
  - `pkg/p2p/askpace.go`, `batchask.go` (`askBatch`, `askBatchPage`),
    `layersask.go` (`pumpLayers`, `handleLayersReply`), `peer.go`,
    `host.go` and `policy.go`;
  - `pkg/nodepolicy` (`BoundAsksPerMinute`, `P2P.AsksPerMinute`,
    strict decoding);
  - the new test.
- Checked the diff for wire, byte and stored-format changes. Checked
  D313 against the no-depth-limit rule, C21 and the chase's pace.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new test and the layers-ask, batch-ask and C21 tests, 10 times
    under `-race`;
  - Black's Round 34 paging test and Round 31 release-queue test, run
    again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzLayersReply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.10 s | 1.97 s | 2.09 s, 2.19 MB | 1.97 s, 1.54 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
