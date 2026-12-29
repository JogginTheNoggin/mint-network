# Credit-series Round 36, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 36 as it stands for Part D:

- `main` at `07de1d6`, from #652 to #655:
  - Merged:
    - White's Round 35 compatibility review (#652);
    - Black's CREDIT-ROUND-35D (#653);
    - Rainbow's Rounds 31 to 35 report (#654).
  - D311 takes up White's Round 35 notes:
    - **W-40, built.** A batch ask of a kind this build doesn't know
      gets an empty last reply, with no offence. Before, it was
      refused as malformed.
    - **W-39, W-41 and W-42, written as rules.** A new header form goes
      only to peers at a higher `scope5` version. The 8-release reply
      limit changes only with a `credit-items` version bump. Trailing
      bytes on an ask are still malformed.
  - The S6-18 attempt was reverted, so it isn't in this `main`.
- Red found nothing, so it opened no PR. Part C didn't run.
- **White wasn't called in.** Black checked the diff first for wire,
  byte-form and stored-format changes.
  - No byte form changes.
  - The one change in what a node accepts is White's own W-40, built as
    White proposed it.

**Result: 4 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D311
  changes only how a batch ask of an unknown kind is answered: empty,
  and not charged as an offence.
- **The empty answer is bounded and can't loop.**
  - The ask is still charged to the request budget before it's
    queued.
  - The reply has no releases and no more marker, and an empty page
    never asks for another. So a peer that asks with an unknown kind
    gets a few bytes per ask, and nothing else.
- **It helps compatibility.** A later build can add kinds and fall back
  to kinds 1 to 3 when it gets an empty answer. An older peer no
  longer cuts it off for asking.
- **C21 still holds.** Black's Round 34 paging test still gets one ask
  in 5 s.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.22 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - `TestUnknownBatchAskKindGetsAnEmptyReply`, the batch-ask, C21 and
    `TestScope5*` tests pass 10 runs under `-race`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzSection5` and `FuzzBatchReply` ran 60 s each, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #652 to #654: White's Round 35 review, CREDIT-ROUND-35D and Rainbow's Rounds 31 to 35 report merged | clear | As reviewed in CREDIT-ROUND-35D. Rainbow's call-White-in-the-same-round rule is applied here |
| 2 | #655, D311: W-40, an unknown batch-ask kind gets an empty last reply, with no offence | clear | Peer policy only. Still charged as a request, with no releases and no paging |
| 3 | #655, D311: W-39, W-41 and W-42 written as growth rules for the new forms | clear | Docs. They match White's notes and today's code (trailing bytes and a reply over 8 are still malformed) |
| 4 | #655: the step 6 list notes White's review for S6-01 and S6-05; the S6-18 attempt reverted | clear | S6-01 and S6-05 no longer wait on White. S6-18 stays partly done, as before |

## Notes

- **Calling White.** At each Part D kickoff, Black now checks the diff
  for wire, byte-form or stored-format changes. If there are any,
  Black asks for White in the same round (Rainbow, #654). None this
  round.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-06, S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1,
    C12.3 and C13.2.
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

- Read #655 on `main` at `07de1d6`:
  - D311;
  - `pkg/wire/batchask.go` (`DecodeBatchAsk`, `Known`) and
    `pkg/p2p/batchask.go` (`handleBatchAsk`);
  - the `docs/protocol/wire.md` and step 6 list changes;
  - the new test.
- Checked the whole diff for wire, byte-form and stored-format changes
  before starting.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and batch-ask tests, 10 times under `-race`;
  - Black's Round 34 paging test and Round 31 release-queue test, run
    again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzSection5` and `FuzzBatchReply`, for 60 s each.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.98 s | 2.09 s, 2.09 MB | 1.98 s, 1.45 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.22 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
