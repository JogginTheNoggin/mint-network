# Credit-series Round 30, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 30 as it stands for Part D:

- `main` at `87a2196`, from #638 and #637:
  - Round 29 merged: Black's CREDIT-ROUND-29D, RED-188 (backlog) and
    Rainbow's Round 29 report.
  - D303, S6-18:
    - A release a peer at `credit-items` version 3 or later sends
      unmarked is a push, not an answer.
    - Items waiting on a batch are taken in again once the running chain
      keeps it.
  - D303, S6-26: a pool follower reads the series' releases. This is
    shown by a test.
  - The step 6 list gains a "Needs" column and S6-30.
- Red found nothing, so it opened no PR. Part C didn't run.

**Result: 4 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D303
  changes only whether a release counts as an answer or a push, which
  sets rewards and forwarding. It also changes when waiting items are
  taken in again. Every release and item goes through the same checks.
- **C17 still holds, and is now stricter for peers that mark.**
  - C17 says a release is an answer only if it was asked for, so pushes
    keep spreading.
  - For a peer at version 3 or later, a release is an answer only if
    one of these holds:
    - the peer marks it (type 19);
    - a walk asked for it by id;
    - a walk kept it.
  - A release that merely holds a pool this node asked about is no
    longer taken as an answer. That was the case that stopped a batch
    pushed just before its items from spreading.
  - For an older peer, which can't mark, the pool check stays as
    before.
- **Grey's flag: C17 relies on the mark for version 3 or later.** This
  is safe for honest peers, and a dishonest one gains nothing:
  - `answerMsg` marks every release sent in answer to a peer that
    states version 3 or later. This node always states version 4. So
    an honest peer at version 3 or later marks every answer it sends
    here.
  - A peer that leaves an answer unmarked has its release treated as a
    push. It's then rewarded as a first delivery and passed on. That
    gives the peer nothing it couldn't get by pushing the release
    unasked, and costs only traffic.
  - The release is taken exactly as before either way.
  - Releases sent on connect (`sendReleases`) were unmarked pushes
    before, and still are.
- **Re-taking items after the chain keeps a batch.** These are the same
  re-takes, through `retake` and the same checks, that a rival release
  already does (ORANGE-074 P2). An invalid item is still an offence.
  Items no longer wait for their sender to send them again.
- **C18.2 holds, and there is still no depth limit, measured.** A chain
  of 1,000 took about 2 to 2.1 s, at every wait size and peer count
  tried. A heavier rival of 1,258 from the pool root was selected in
  1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
  second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - `TestItemsArePassedOnPreviousBeforeNext`,
    `TestAPoolFollowerTakesTheSeriesReleases` and the C17 and step
    6e/6f tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #637, #638: CREDIT-ROUND-29D, RED-188 (backlog) and Rainbow's Round 29 report merged | clear | As reviewed in CREDIT-ROUND-29D |
| 2 | #638, D303: an unmarked release from a peer at version 3 or later is a push, not an answer by the pools asked | clear (C17 kept) | Honest peers at version 3 or later mark every answer to this node. A missing mark only makes a release a push, which costs traffic. Taking is unchanged. Older peers keep the pool check |
| 3 | #638, D303: items waiting on a batch-of ask taken in again after the chain worker keeps a run | clear | Same `retake` and checks as after a rival release. It ends a wait until the sender sends again (C8). An invalid item is still an offence |
| 4 | #638: S6-26 by test; the step 6 list gains the "Needs" column and S6-30 | clear | S6-30 (an implied series' item asks for the batch it lacks) came in through triage. Today such an item is refused as not followed, not as invalid, so this is reach, not acceptance |

## Notes

- **Left on S6-18 (D303).**
  - A release goes out paced while items go at once, so a peer may get
    an item before its batch and ask for the batch.
  - An item that arrives while its batch's pools are being indexed is
    dropped until it's sent again (C8).

  Both are delays. They stay on the list.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:** S6-06, S6-10, S6-11, S6-21 and S6-30 carry
  C3, C11 paging, C12.1, C12.3 and C13.2. The whole-step
  order-independence test is still required before Black confirms step
  6. `TestItemsArePassedOnPreviousBeforeNext` checks the order on the
  wire, not order independence.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C19: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #638 on `main` at `87a2196`:
  - D303;
  - `creditask.go` (`answersAsk`, `takeBatchWaits`);
  - `releasechain.go` (`workChain`'s flush, `announceRun`);
  - `release.go` (`answerMsg`, `releaseMsg`, `sendReleases`,
    `handleRelease`), and every place a release is sent, to check which
    are marked;
  - the step 6 list changes and the new tests.
- Checked D303 against C17 as written in CREDIT-ROUND-19D, FW 8 and
  C8.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. The new tests and the C17 tests
  ran 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.97 s | 2.07 s, 2.08 MB | 1.97 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.26 s at 1,000 steps a second.
