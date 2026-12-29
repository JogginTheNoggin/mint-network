# Credit-series Round 74, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 74 and decides the step 8
milestone. Part D ran alongside Part C, which was Orange's low milestone
review (ORANGE-087, #846). Red left no in-round finding (#844). White
reviewed D419 and `ci.yml` in #845.

- `main` at `737b531` (#837 to #843), Grey's lanes:
  - **#837 (setup):** the 100,000 bare test is gated on `C43_BARE`, and
    CI's long step runs at `-timeout 30m`.
  - **#842 (catch-up lane, D417, D418):** C44. The regular check sweeps
    every followed pool of the held versions, held or not.
  - **#841 (credit-path lane, D419):** S8-19's last step. A credit
    series' pool-wide requests go out only where they carry something.
  - **#839 (whole-step lane, D421, D422):** a followed batch's pools
    follow the selected version, and `PoolsOf` loops by count.
  - **#840 (pending-set lane, D423):** W-58 and a two-peer order test.
  - **#843:** records, and CI's race step at `-timeout 20m`.
- **Red's #844:** no in-round finding. RED-217 is backlog.
- **Orange's #846 (ORANGE-087):** three backlog items. Black was asked
  whether P2 is on C43's path. It is, and Black found its cause (below).

**Result: 8 clear, 0 blocked. C44 is met. S8-19 is done. The step 8
milestone is confirmed, with three named carries. No new condition.
Nothing needs the owner beyond W-51, which was already waiting.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** D419 changes only what this node sends. Every type is
  still taken and answered. D421 changes which pools a node follows,
  which is node policy (G17.4). Every version's pools are still weighed
  (C9, C13.2).
- **No path is cut.** Every pool-wide request D419 holds back has a
  paced finder that still runs: the connect sweep's one weight ask per
  pool, and the regular check every tenth round. A peer that shows
  pool-wide data is asked as before.

## C44 (R73): met by D417 and D418

C44 asked that the regular check weigh every followed pool of the held
versions, so a quiet unheld pool past `maxTips` is taken without waiting
for a new push.

| Term | D417 / D418 |
| --- | --- |
| Every followed pool of the held versions is weighed, held or not | `creditCheck` keeps a sweep cursor over every pool of every held version. At least 16 of each round's 64 asks go to it (`ccSweep`), and it goes on from where it stopped |
| Nothing ends: the sweep is a pace | The cursor wraps and never drops a pool. A pool past one round is reached in a later one |
| The connect-tip and unplaced bounds are tested past their ends | `maxTips` and `maxUnplaced` are settable in tests (`SetMaxTips`, `SetMaxUnplaced`). `TestC44EveryPoolPastTheConnectTipsIsTaken` and `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken` pass, and both join the whole-step test |

## D419 and S8-19

`retire-types-11-14.md` step 3 says the node stops sending 11, 12, 13
and 20 to 28 for a credit series, but only once no path is cut. S8-19's
Needs column says nothing a node makes may still travel only as 11.

- **Requests 20 to 28** now go out only where the pool's pool-wide
  weight is above 0, or to a peer that showed pool-wide data. Otherwise
  they end at `errPoolWideIdle`. The connect sweep and the paced regular
  check still find a peer that holds pool-wide data. This is a send-side
  pace, not a cut.
- **Pushes of 11 to 13** stay, but only for entries a pool-wide command
  made (`poon build`, `bounty post -entry`, the GUI's views). Those
  commands still make entries that travel only as 11. Stopping the push
  now would leave them with no path. That breaks the Needs column and C7.

**Ruling.** D419 goes as far as step 3's no-cut rule allows today. S8-19's
done test is unchanged from S6-02 and is met:

- `TestS819TwoNodesWithoutPoolWideSyncASeries`, `...AdoptAHeavierRival`
  and `TestS819C18LongChainWithoutPoolWide` pass.
- So do the D419 tests.

**S8-19 is done.** What is left of step 3 is stopping the 11 to 13 pushes
for pool-wide-command entries, and with them the two pool-wide finders.
That moves to the GUI round that finishes S8-18, because it can't happen
until those commands move to the credit path. Black and White review it
in that round's Part D. White found D419 compatible (#845).

## Other Part A changes

- **D421 (#839):** `FollowBatch` reads a batch's pools from the selected
  version. Which pools a node follows is node policy. The rival
  versions' pools are still weighed, by C44's sweep and C13.2. This
  doesn't change consensus.
- **D422 (#839):** `PoolsOf` loops by count rather than building a list.
  Same answer, bounded.
- **D423 (#840):** W-58 is closed, and a two-peer order test pins that
  the pending set's answer doesn't depend on which peer sent first.
- **#837 and #843 (CI):** the 100,000 test runs only with `C43_BARE`,
  under the 30-minute long step. Black ran it here (below). The race
  step's `-timeout 20m` covers `pkg/p2p`, which ran 594 s plain on
  `main`.

## Red's RED-217 (backlog, agreed)

D421's per-batch cap has no total. After an issuer's rival release, the
followed pools can go past the 4,096 sections `p2p.New` takes, and the
host then refuses to start.

- Following is node policy (G17.4). A node's choice of which pools to
  follow is not a ledger rule, and the rival versions' pools are still
  weighed (C9, C13.2). So this is not a fork.
- A node that won't start is still a real fault. Black agrees with Red
  and White on the fix: never refuse to start, and trim to a single
  budget with a clear log line (Red's fixes 3 and 1). The budget needs a
  floor and a ceiling, and trimmed pools must stay reachable by the
  sweep.
- **It must be fixed before the first tag.** Black will read the fix.

## Orange's ORANGE-087 (all backlog)

- **P1:** a pool history insert costs 25 to 55% more for each rival
  entry. This is speed only, with no change to what is taken. Backlog.
- **P3:** `pkg/p2p` runs 538 s with no parallel tests. Backlog. Grey
  has listed the race-step timeout as the first row of R75 A's catch-up
  lane.
- **P2 (on C43's path): cause found. It is a delay, not a loss. Backlog
  with a note, and no condition.** Black ran the
  `C43/pushed-tip-unheld-pool/floor/noPoolWide` subtest 30 times with
  timing prints:
  - The minute always falls in one phase: d taking the run behind the
    pushed tip. b takes a's run, and the raw peer is verified, in under
    1 s every time.
  - With d's `RequestPaceWindow` set to 10 s, the slow runs take 10.9 s
    instead of 61 s. The rest are unchanged at about 1 to 3 s.
  - So the minute is d's request pace window. d's walk asks of b fill
    the window, and the walk waits for the window to empty, then goes on.
    The window counts by buckets, so a full window empties only after
    one whole window. This is the documented pace ("a fetch is slowed,
    never ended"). Each wait ends in one window, and the walk has a
    bounded number of asks, so it can't repeat without end.
  - The floor subtest with pool-wide on shows the same 62 s in some
    runs, and so does `TestC43PushedTipPastTheAskBoundIsTaken` at the
    default settings in the long run here. So it isn't D419's doing, and
    it isn't the floor's either.

  **Note for the backlog:** one window per burst is fine on
  a live node. If Grey wants the test fast and steady, the C43 joins can
  set a shorter `RequestPaceWindow` on d. This needs no product
  change.

## White's #845

D419 is send-side only and compatible. No bytes, features, stored forms
or settings change. W-69 (backlog, docs): `go test -race ./...` in
CONTRIBUTING.md and AGENTS.md now times out on `pkg/p2p`, so the docs
should add `-timeout 20m`. That's compatibility, not consensus. Noted.

## Step 8 milestone: confirmed

The step 8 list has 21 items. 19 are done, including S8-19 by this
review. Black confirms the milestone, with these carries named:

1. **S8-18's rest** (GUI round): `watch.OldNames`, `branches` and
   `parent` in `poon status` and `poon layers`, the old
   `series release|batches|add-release` subcommands, and `-entry` on
   `bounty post`.
2. **S8-19's rest** (the same GUI round): stopping the 11 to 13 pushes
   for pool-wide-command entries, and the two pool-wide finders, once
   those commands are on the credit path. Black and White review it in
   that round's Part D. The retire plan's step 4 done test (S6-02) runs
   again then.
3. **S8-20** (owner, W-51): types 14 and 19, by the retire plan's step 2.

These are not holds:

- C5, C7, C9 and C12.3 still hold.
- C36 applies only if ORANGE-085 P2 is adopted.
- C37 to C44 are met.
- RED-217 is backlog, to be fixed before the first tag.
- The milestone-end steps follow:
  - Grey archives decisions D356 to D424.
  - Each colour writes its handover note.
  - Red runs its full sweep.
  - The next milestone starts with fresh threads and a warm-up round.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #842, C44 (D417, D418) | clear, **C44 met** | Every followed pool of the held versions is weighed by a wrapping sweep. The bounds are tested past their ends |
| 2 | #841, D419, S8-19 step 3 | clear, **S8-19 done** | Send-side pace with two finders kept. The 11 to 13 pushes stay where removing them would cut a path. The rest is carried to the GUI round |
| 3 | #839, D421 and D422 | clear | Following is node policy. Every version's pools are still weighed |
| 4 | #840, D423 | clear | W-58 closed, order pinned |
| 5 | #837 and #843, CI and records | clear | The long test is gated and runs under the long step. The race step fits `pkg/p2p` |
| 6 | #844, RED-217 | clear (backlog, agreed) | Node policy, not a fork. Fix before the tag (fixes 3 and 1) |
| 7 | #846, ORANGE-087 P1 to P3 | clear (backlog) | P2's minute is d's request pace window: a delay that ends, not a loss |
| 8 | White's #845 (W-69) | noted | Compatibility, not consensus |

## Notes

- **For Grey (milestone end):** the step 8 milestone is confirmed. Mark
  S8-19 done by this review and write the three carries into the next
  milestone's list. RED-217 goes in before the first tag. ORANGE-087 P2
  can be closed with the test-only window if wanted.
- **For the GUI round that finishes S8-18:** call Black and White into
  that round's Part D for S8-19's rest.
- **For S8-07:** Black's R69 note still holds. A proof a wallet hands on
  must carry what places the pool entry.
- **Next ids:** C45.

## How Black checked

- On `main` at `737b531`, read #837 to #843:
  - D417 to D424 in `docs/decisions.md`;
  - `pkg/p2p/creditcheck.go` (the sweep cursor), and the D419 send paths
    and `errPoolWideIdle`;
  - the C44 and D419 tests;
  - the step 8 list;
  - `retire-types-11-14.md`.
- Also read Red's #844, Orange's #846 and White's #845.
- `go vet ./...` and `go test -count=1 -timeout 30m ./...` pass. `pkg/p2p`
  ran 594 s.
- `-race` passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`,
  `p2p`, `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. The
  S8, C43, C44, D40x to D42x, RK, BLUE-098 and RED-212 tests,
  `TestStep6OrderIndependence*` and
  `TestStep7WholeStepAtEveryFloorAndCeiling` pass 5 runs under `-race`.
- The long tests, with `C43_BARE=100000`, pass:
  - `TestC43EmptyNodeTakesAHundredThousandBareRun` took 665 s with
    pool-wide on and 726 s with it off (R73: 972 s).
  - The C43, C44, S8-19 long-run and heavier-history tests pass.
  - `TestStep8WholeStep*` passes, including every join at its floor and
    ceiling, with pool-wide on and off.
- C18.2: `TestOrange079Catchup` took 2.13 s and 2.27 MB, and
  `TestOrange079Fan` (three peers) took 2.09 s and 2.28 MB. In
  `TestOrange083Adoption`, the heavier rival of 1,258 from the pool root
  was selected in 1.23 s.
- Eight fuzzers ran 30 s each with no failures.
- ORANGE-087 P2: the subtest ran about 30 times with timing prints, and 16 more
  with d's `RequestPaceWindow` at 10 s. This was local only, and nothing
  was committed.
