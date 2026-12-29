# Credit-series Round 32, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 32 as it stands for Part D:

- `main` at `b6885aa`, from #642 and #643:
  - Black's CREDIT-ROUND-31D merged.
  - D305 meets C20. A push takes the place of a marked answer of the
    same batch held in the release window. A push that reaches the
    worker after an answer was kept is passed on.
  - D306 is S6-01's first part. It adds the five-field scope section's
    wire form (`wire.Section5`) and the `scope5` feature. The feature
    isn't stated, and nothing calls the new code.
- Red found nothing, so it opened no PR. It fuzzed `DecodeSection5`
  with no panics. Its note: compare `Section5` values by `Encode`, or
  with unset fields zeroed, once it's wired. Part C didn't run.

**Result: 4 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D305
  changes which copy of a release is rewarded and passed on. D306 adds
  code that nothing calls.
- **C20 is met.** Black re-ran the release-queue test from Round 31 on
  this `main`:
  - **Window case:** the worker is now handed the push, not the marked
    answer.
  - **Busy case:** the push still reaches the worker after the answer
    is kept. `workRelease` now checks `withheld.pushed` for a batch
    already held and passes it on, as `handleRelease` does.
  - Grey's two C20 tests pass 20 runs under `-race`. Each fails without
    its half of the change.
- **The five-field wire form is safe because it's unused.**
  - No consensus package uses a section. Sections are message headers
    only: no consensus package imports `pkg/wire`, except `node` for
    the entry-item import form.
  - `scope5` isn't in `OwnFeatures`, and every header keeps the
    four-field form. So no peer, old or new, sees a different byte on
    the wire.
  - The form itself is sound:
    - a depth byte (0 to 5), then each set field from the left, with
      nothing after;
    - a depth over 5 is refused as malformed;
    - text and bytes round-trip;
    - `Covers` works over five levels as the four-field `Covers` does
      over four.
  - Black fuzzed `FuzzSection5` for 60 s, with no failures.
- **For the PR that wires it (S6-01's rest), with White in Part D:**
  1. **Only convert with a known batch.** `To5` needs the batch holding
     a pool. A pool-level section must never be widened to a batch with
     a zero or guessed batch id. Look it up (`BatchOf`), or keep the
     four-field form.
  2. **Handle `To4`'s `ok`.** `To4` reports false when a batch section
     widens to its series. The sender must either accept that an old
     peer gets the wider scope (traffic only), or not send. It must not
     drop the message without saying so.
  3. **Compare by bytes.** As Red notes, compare sections by `Encode`,
     or keep unset fields zero, so two equal scopes never look
     different.
  4. **Done test.** A peer that states `scope5` gets five-field
     sections. One that doesn't is served the four-field form as now.
     Matching at the batch level never hides a message from a peer that
     follows the whole series.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - The C20, D304 and C17 tests pass under `-race` (C20 20 runs, the
    others 10).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #642: CREDIT-ROUND-31D merged | clear | Docs |
| 2 | #643, D305: a push replaces a held marked answer of the same batch in the release window | clear (C20 met, first half) | A mark only ever loses to a push. Black's queue test now hands the worker the push |
| 3 | #643, D305: a push reaching the worker for a batch already held is passed on if the batch was withheld | clear (C20 met, second half) | Same rule as `handleRelease` (RED-180, D287). Only a push, never a marked copy |
| 4 | #643, D306: `wire.Section5`, its byte and text forms, `Covers`, `To5`, `To4`, and `FeatureScope5`, none stated or used | clear | Not on the wire yet and not in any consensus path. The form is unambiguous and round-trips. Fuzzed. See the four points above for the wiring PR |

## Notes

- **S6-01's rest** needs White in its Part D, as the step 6 list says,
  along with the four points above.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-01 (its rest), S6-06, S6-10, S6-11 and S6-21. These carry C3,
    C11 paging, C12.1, C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C20: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #643 on `main` at `b6885aa`:
  - D305, `releasequeue.go` (`offer`) and `release.go` (`workRelease`);
  - D306, `pkg/wire/scope5.go` and its tests;
  - which packages import `pkg/wire`, and who calls `Section5`.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304 and C17 tests,
    10 times;
  - `FuzzSection5`, for 60 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
