# Credit-series Round 76, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 76, the first working round of
step 9. Part D ran alongside Part C. In Part C, Blue fixed RED-218 as
BLUE-099, and Orange ran S9-07. Black also agrees the step 9 list and
its done tests in this review.

- `main` at `2adf6ca`, from the lead's four lanes:
  - **#857 (follows lane, D427, D428):** S9-22 (RED-217). Batch follows
    share one budget, and `p2p.New` trims its coverage rather than
    refusing to start.
  - **#855 (sim lane, D429 to D431):** S9-05. The simulator carries the
    credit path, and has a credit-load, a switch and a rival-batch
    scenario.
  - **#856 (pins lane, D432 to D434):** S9-08, S9-09 and S9-11. The pins
    come from a build, there is a multi-batch example, and the vectors
    name every G26.1 hash.
  - **#858 (suite lane, D425, D426):** `pkg/p2p` tests run in parallel,
    and C43's test node uses a 10 s pace window (W-69).
  - **#859:** records.
- **Red's #860:** RED-218, in-round.
- **Blue's BLUE-099** (#861): RED-218's fix, to C45's terms.
- **Orange's S9-07** (ORANGE-088, #862).

**Result: 7 clear, 0 blocked, and the step 9 list agreed with six
amendments. C45 was set for BLUE-099 before its push, and it is met.
S9-05, S9-07, S9-08, S9-09, S9-11 and S9-22 are done. C44 path 2's slow
runs are one request pace window, a delay. Nothing needs the owner
beyond W-51, which was already waiting.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** D427 and D428 change only which pools a node follows and
  announces, which is node policy (G17.4). The engine's credit path
  (`AddPoolPage`, `AddCreditEntry`) is not gated by follows, and the
  regular check's rival cursor weighs every pool of the contested
  versions, followed or not (C9, C13.2). The simulator, the pins, the vectors and the suite lane are test, tool
  and docs changes.
- **No byte form changes.** D434 adds vector fields, and
  `TestByteFormDigest` keeps `4379674d…a035`. D432 found that the pins
  match a build, so nothing changed.

## S9-22 (RED-217): D427 and D428

CREDIT-ROUND-74D set what the fix must do: never refuse to start, trim to
one budget with a floor and a ceiling and a clear log line, and keep the
trimmed pools reachable by the sweep.

| Term | D427 / D428 |
| --- | --- |
| Never refuse to start | `p2p.New` no longer fails past 4,096 sections. It announces the first 4,096 in coverage order and logs one warning naming what was cut (`TestRED217HostStartsAfterABatchGrewOnASwitch`) |
| One budget | Batches followed by number share `MaxSections` less the follow list's other sections, in the order first named, each read from the selected version (D421). A batch past it is not followed; a later one that fits is (`TestRED217BatchFollowsShareOneBudget`, `TestRED217BudgetInOrderNamedLessListedSections`) |
| Floor and ceiling | The budget is not a setting. Its ceiling is the wire's fixed section limit, which a node can't announce past, and a lower one would only make a node follow less. **Black accepts a fixed budget here.** There is nothing to bound: the rule "settable with a floor and a ceiling" is for limits a node may choose, and this one comes from the wire |
| Clear log line | Each skipped batch is named once in the log and in `skipped`. At start only on `main`; BLUE-099 adds runtime (RED-218 (b), C45.5) |
| Trimmed pools reachable | D428's cut pools are still indexed and followed, so the C44 sweep weighs them (`TestRED217HostTrimsCoverageAndSweepsTheCut`). A batch D427 does not follow is node policy, not a cut: if it has a rival version, the rival cursor weighs both versions' pools, followed or not (C13.2), so a heavier version stays reachable and a switch back can still happen |
| Never limits by depth, never refuses a heavier history | Nothing in either decision reads depth or weight. The credit path's `AddPoolPage` and `AddCreditEntry` aren't gated by follows |

**Verdict: clear. S9-22's done test is met.** A node whose batch follows
grow past the host's sections after a rival release starts, logs the
trim, and still weighs the trimmed pools.

Two notes, neither a condition:

- **D428's cut sections get no peer search.** Discovery asks for peers
  only for the announced coverage (`discovery.go`). So a whole series cut
  past 4,096 is reached only through peers that connect for other
  sections and happen to cover it. That needs a follow list past the
  wire's limit, and the log names it. It is the node's own follow
  choice, so it is not a fork. **Backlog row suggested:** let discovery
  also seek peers for cut sections, at a pace.
- **The batch order is greedy.** A batch named early that grows on a
  switch can push a later batch out of the budget. That is node policy,
  and after BLUE-099 it is logged at runtime.

## RED-218 and BLUE-099 (C45)

RED-218 (Red, #860): D427 made every follow check walk every batch
followed by number. A status read over 4,096 unstated pools held the
engine lock for about 0.9 s. And a batch dropped after a runtime switch
was not logged until the next start.

This is node policy and speed only. But a cache of what is followed sits
on C44's path. A stale answer would make the sweep skip a pool of a
newly selected version for good, which would be a loss, not a pace. So
Black sent Blue the terms before the push, as **C45**:

| Term | BLUE-099 |
| --- | --- |
| C45.1 Same answers on every path as D427's walk at that moment | `batchCacheLocked` is the only way the walk's answers are read: `batchHasLocked` (so `followsLocked`, `Follows`, `poolFor`, `unstated`), `eachBatchPoolLocked` (so `FollowedPools`, `ListedPools`, `EachFollowedPoolOf`, `FollowedCount`) and `BatchesNotFollowed` |
| C45.2 Valid only while every input is unchanged, checked on read | `followGen` moves in `followRule`, which every follow-rule write goes through (`FollowSeries`, `FollowSeriesExcept`, `FollowPool`, `FollowCredit` through it, and `FollowBatch`), and in `AddSeries`. The listed sections and the number of named batches are checked again. Each named series' selected value is compared by identity, and its `Batches()` by count. The cache holds those values, so an address can't be reused. A switch, prune or undrop changes `Selected()`'s value, and a release appended in place moves `Batches()`. The rebuild walks the values it read |
| C45.3 Equivalence test at each step | `TestBlue099BatchCacheAnswersAsTheWalkAfterEachChange` compares every answer with an uncached walk at start, after a switch to a larger rival, after the switch back, after a release (before and after layers), after a `FollowPool` that shrinks the budget, after a prune, and after a rule's `most` changes. `TestBlue099ReleaseIntoTheSameSeriesValue`; `TestBlue099ManyBatchFollowsAreALookup` (4,096 batches: `Follows` 264 ns, `Status` ×4,096 8.2 ms) |
| C45.4 Lock order; the node never called under `e.mu` | The holder's lock is taken only under `e.mu`. The engine never calls the node, and the node polls `BatchesNotFollowed` |
| C45.5 Runtime `skipped` shows the current state, each logged once, bounded | `noteBatchesNotFollowed` sets `skipped` to the current list at start, in `switchVersions`, on the aging timer and on each `SkippedBatches` read (`TestBlue099ASwitchAtRuntimeShowsInSkipped`) |
| C45.6 Nothing taken, checked, weighed or selected changes | The walk, budget and order are unchanged, and no limit is added. The sweep and the rival cursor are untouched |

**Verdict: clear, C45 met.** Black read the code commit (`d9ce154`) once
before the records, as agreed. The records commit adds no code.

## The other lanes

- **D429 to D431 (#855, S9-05):** `pkg/sim` only. Early items are parked
  and asked for, never refused (C7, C10 in the model). `RivalBatch`
  names the heavier version by from(batch 1) with every item known, and
  the test asks that every node select it, with and without `Abandon`.
  That is S9-05's done test, and it passes (`go test ./pkg/sim`, 56 s).
  D430's re-send models the wallet D357 assumes, with no node change.
  **Clear. S9-05 is done.**
- **D432 to D434 (#856):** the pins match a build, and nothing changed.
  `MultiBatchParams` is SB 9.1 with SB 9.2's releases, replacing
  `vectors.ExampleBatchParams` with the same series, so the vectors are
  unchanged. The new vector fields come from `-update`, and
  `TestG26HashesNamed` names every G26.1 hash. **Clear. S9-08, S9-09 and
  S9-11 are done.** S9-10 (a test comparing every printed id with a
  build) is still open.
- **D425 and D426 (#858):** test and docs only. D425 is what
  CREDIT-ROUND-74D suggested. D426's guard
  (`TestParallelTestsSetNoPackageVars`) keeps a test that lowers a
  package setting out of the parallel set, so no parallel test runs at a
  setting it didn't choose. **Clear.**
- **C44 path 2's slow runs (backlog row, R76):** Grey's suite lane logged that
  `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken` sometimes waits one or two
  minutes under race. That test is on C44's path, so Black checked
  whether the wait is a delay or a loss.
  - Black reproduced it: 2 of 6 subtests (62 s and 122 s) in the real
    test, and 1 of 10 runs (61.1 s) of a local copy with counters printed
    every 5 s, at the default settings under race.
  - In the slow run, the first pool was taken at 2.6 s. The turned-away
    pool waited with no unplaced note kept, no extension ask retried and
    no chase made, and was then taken at 61.1 s.
  - The waits are whole multiples of d's one-minute
    `RequestPaceWindow`. That is ORANGE-087 P2's cause (CREDIT-ROUND-74D):
    a full window empties only after one whole window, and then the
    paced asks go on. Black found this by timing, not with a trace. **It is a
    delay that ends, not a loss, and needs no condition.**
  - The suite lane's one 5-minute timeout with a 10 s window on C44's d
    (30 s extension retries) did not recur in 6 runs here. The backlog
    row stays open. If it comes back, keep `ExtRetried`, `CCCounts` and
    `UnplacedCounts` for that run.

## Orange's ORANGE-088 (S9-07)

Measured only. Two gated measurement tests (`ORANGE088=1`) run nothing
in the plain suite. No rule, byte form or default changes.

- **P1 (backlog):** `poon series new` takes its `-pool-size` default
  from the default series (32) rather than the test example (4). This
  is a tool default for new series' params only. Existing series and
  their ids don't change. **Clear.**
- **P2 (backlog, node policy):** `pool_ceiling`'s default goes from
  2^20 to 2^16, with its floor (1,024) and ceiling (2^30) unchanged. A
  series over the ceiling is listed as refused by `Policy.Accepted`, not
  failed (D239). It is "not followed here", a lack of information, never
  a verdict on a history. **Clear.** If Grey adopts it: a node that
  already follows a series with pools between 2^16 and 2^20 stops
  following it after the upgrade. The refusal is visible, but the
  CHANGELOG should say so, and the node must still start (RED-217's
  lesson).
- **P3 (note):** in one simulator run, two tips of equal weight stayed
  apart. TE 5.3 keeps the held history on a tie. A tie isn't heavier,
  so it isn't a fork under the owner's definition, and the next layer
  breaks it. Reporting ties apart from disagreement in `sim` is fine.
  `Agree` must stay strict for different weights.
- **P4 (note):** the witness list's fixed size costs a second signature
  check, which is speed only. If it becomes a setting, it gets a floor
  and a ceiling.
- **S9-07's done test** ("Orange's proposal with the measured curves;
  any default it moves is a node-policy setting with a floor and a
  ceiling") **is met** by this proposal.

## Step 9 list: agreed, with amendments

Black agrees `docs/milestones/source/credit-series-step-9.md` and its
done tests, with these amendments for Grey to fold in at R77 A:

1. **S9-22:** done, as above. The fixed budget stands in for the floor
   and ceiling. Its case joins S9-24: a rival release that takes the
   batch follows past the budget, with the node still selecting the
   heavier version, at the step 8 floors and ceilings.
2. **S9-04:** the done test also shows that C5 and C7 still hold once
   the 11 to 13 pushes and the two pool-wide finders stop. Something
   pruned is fetched again, with its layers, from a peer on the credit
   path only. Black and White sit in that Part D, as listed.
3. **S9-12:** a verdict that flips in the re-baseline comes to Black
   before it is committed. It is a hard fork unless a design document or
   the owner made the change. Old verdicts are never hand-edited.
4. **S9-24:** joins `step8Joins`'s pattern at every floor and ceiling,
   with the pool-wide path on and off, and takes C44's and S9-22's
   cases.
5. **S9-07:** any default it moves is a node-policy setting with a floor
   and a ceiling. A simulated value never becomes a consensus number.
6. **S9-16:** Black reads the rewritten audit in that Part D. It keeps
   the owner's rulings and states the hard-fork definition (same
   information, disagree on the valid or heavier ledger; slowness isn't
   one).

Everything else stands as written: S9-01 and S9-02 are GUI rounds, S9-03
waits on S9-01, and S9-23 waits on the owner (W-51).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #857, S9-22 (D427, D428) | clear, **S9-22 done** | Node policy. Never refuses to start. Cut pools are still followed and swept. Batches not followed keep their rivals weighed (C13.2) |
| 2 | #860, RED-218 | clear (in-round) | Speed and visibility only. Its fix sits on C44's path, so its terms are C45 |
| 3 | #861, BLUE-099 | clear, **C45 met** | The cache answers as the walk at every input change, tested step by step. No lock inversion. Runtime `skipped` |
| 4 | #855, S9-05 (D429 to D431) | clear, **S9-05 done** | Simulator only. Every node selects the heavier batch version |
| 5 | #856, S9-08, S9-09, S9-11 (D432 to D434) | clear, **done** | Pins from a build. Vectors from `-update`. Byte-form digest unchanged |
| 6 | #858, D425 and D426 | clear | Tests and docs. Parallel tests set no package variable |
| 7 | #862, ORANGE-088 (S9-07) | clear (2 backlog, 2 notes) | Measured only. P1 is a CLI default for new series. P2 is a node-policy default, with its floor and ceiling kept. P3 is a tie TE 5.3 allows. P4 is speed |
| 8 | Step 9 list | **agreed**, six amendments | Above |

## Notes

- **For Grey (R77 A):** fold in the six amendments. Add the backlog row
  for D428's cut sections. Keep the C44 path 2 backlog row open with the note above. S9-07 can be marked done (ORANGE-088). If P2 is adopted, the CHANGELOG names the series a node stops following.
- **Next ids:** C46.

## How Black checked

- On `main` at `2adf6ca`, read #855 to #859:
  - D425 to D434 in `docs/decisions.md`, and the step 9 list;
  - `pkg/engine/engine.go` (`batchWalkLocked`, `batchHasLocked`,
    `eachBatchPoolLocked`, `BatchesNotFollowed`, `poolFor`), `pkg/node`
    (`configure`, `noteBatchesNotFollowed`), `pkg/p2p/host.go`
    (`trimCoverage`), and `creditcheck.go` (the sweep's `Follows` check
    and the rival cursor's "followed or not");
  - the RED-217 tests, `pkg/sim` credit scenarios and their tests, and
    the pins lane's CLI, testutil and vectors changes;
  - `nodepolicy.declinesPools` and `Accepted` for ORANGE-088 P2.
- Read Red's #860 (RED-218), Blue's #861 (BLUE-099: the code commit
  `d9ce154` before the records, then the head `b367a40`) and Orange's
  #862 (ORANGE-088).
- `main`: `go vet ./...` passes. `go test -count=1 -timeout 30m ./...`
  passes in under 6 minutes, with `pkg/p2p` at 318 s and `pkg/sim` at
  56 s.
- `-race -timeout 25m` on `node`, `nodepolicy`, `store`, `tracking`,
  `wire`, `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`,
  `p2p`, `mempool`, `cli`, `registry`, `grind`, `wallet`, `rpc` and
  `sim`:
  - On #861's head (main plus BLUE-099), all 24 pass on a quiet machine
    (`pkg/p2p` 371 s, `pkg/sim` 373 s), and `go vet ./...` passes.
  - A first run on `main` had one failure:
    `TestDiskWaitTakesRoomFromDepartedSenders` timed out at 20 s. It ran
    while Black's C44 runs loaded the machine. It is a sequential test,
    untouched since R69. It passed 10 runs alone under race, and in the
    quiet run on #861. So it's load, not this round.
- Under `-race`, 5 runs each pass for the RED-217 tests (engine, node,
  p2p), `TestParallelTestsSetNoPackageVars`, the BLUE-099 tests, the
  `pkg/vectors` G26 and byte-form digest tests, and
  `TestS909MultiBatchExampleEndToEnd`.
- `go vet` passes on #862's tree, and `pkg/creditpool` passes there. Its
  measurement tests are gated.
- C18.2:
  - `TestOrange079Catchup` and `Fan` (`O79_CHAIN=1000`, `O79_KIB=0`)
    took 1.74 s and 1.75 s, with 566 KB and 575 KB through the proxy. A
    build of `17d746d` (before the round) gives the same: 1.73 s and
    1.74 s.
  - In `TestOrange083Adoption` (`O83_N=1258`), the heavier rival of
    1,258 from the pool root was selected in 1.16 s.
- Eight wire fuzzers ran 30 s each with no failures: `FuzzDecode`,
  `FuzzBodies`, `FuzzExtension`, `FuzzWeightAsk`, `FuzzLayersReply`,
  `FuzzBatch`, `FuzzCreditPart` and `FuzzSection5`.
- C44 path 2: `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken` ran 3 times
  under race. A local copy with counters ran 12 times at a 10 s window
  and the default, and 10 more at the default, under race. Nothing was
  committed.
