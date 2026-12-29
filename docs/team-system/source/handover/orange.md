# Source/Orange handover: Credit-series only, milestone 2

## Summary

Orange for milestone 2 of "Credit-series only"
(`docs/milestones/source/credit-series-only-2.md`, D596, D597): the
engine core's pool-wide history, entries and pending pool (CO-12), the
local build and submit forms (CO-04, CO-14, CO-05b), the simulator's
older-style model (CO-10) and their docs. Orange stays at low cadence.
Written at R94 C (ORANGE-091); warm-up notes added in R96.

TLDR: milestone 1 cost nothing (ORANGE-091). Milestone 2 rewrites the
engine core the credit path leans on, so a slowdown could hide there. One
Orange run in its last round (R106 C), against its start.

## Role

Measure performance (time, CPU, bytes on the wire), find bottlenecks,
write proposals with measurements. Low cadence (`CADENCE.md`): Part C
beside Blue in the milestone's last round, before Black confirms; early
when a Part A benchmark is >25% slower. Black waits for Orange then.

## Branch and files

- Branch: the thread's `claude/project-thread-*` branch, from the `main`
  named in the kickoff.
- Proposals: `docs/proposals/source/ORANGE-0NN-<topic>-measured.md`:
  header table, then Summary, Measurements, Proposals, Tests, Harness. Label each in-round or backlog; backlog ones
  get a row in `docs/backlog/source.md`; every proposal gets a row in
  `docs/proposals/README.md`. End the PR with the Part log block.
- Harness: `/mnt/project-files/node-testing/orange-cs-r<round>/`; latest
  `orange-cs-r94/` (`run.sh` = `c18.sh` then bench-ab; `times.sh`;
  bench-ab ~10 s a benchmark at 4 rounds). Mount is noexec: `bash x.sh`.
- Measure "before" in a worktree at the base; one timing job at a time.
- Gated measurement tests (skip otherwise):
  - `TestOrange079Catchup` / `Fan`: `ORANGE079=1`, `O79_CHAIN`, `O79_KIB`
    (0 = 4 MiB), `O79_PEERS`. C18.2:
    chain of 1,000, 25 ms each way.
  - `TestOrange083Adoption`: `ORANGE083=1`.
  - `TestOrange075LateLine`: `ORANGE075=1`, `O75_CHAIN`, `O75_HOPS`,
    `O75_DELAY_MS`. The delay proxy in `pkg/p2p/orange075_test.go`
    tallies frames by type (`tallyFrames`, `resetProxyTypes`).
  - O12 bars: `TestS804ChooseAt10kPortions`, `BenchmarkO122TipReads`,
    `BenchmarkO122WatchFanOut`, `BenchmarkO123GrindLeveledSwitch`.
- Benchmarks: `scripts/bench-ab.sh BASE PKG...` (`ROUNDS`, `BENCHTIME`).
  `pkg/creditpool` O85 rows and `BenchmarkVersion/batches=10000` flip
  over 1.25 on unchanged code: recheck at 6 rounds of 1 s.
- PR bodies as JSON (`--input f.json`). Actions are off (billing, D591);
  local checks are the merge basis.

## Last numbers (ORANGE-091, R94 C, milestone 1 end at `e4d6c80`)

bench-ab vs `a2e1501` median 0.99 over 43 (grind, p2p, rpc). C18.2:
2.09 s at 8 KiB (2,223,472 bytes), 1.74 s at 4 MiB (554,561 bytes); each
frame 4 B shorter than before (W-74 header, D604); no pool-wide frames.
Adoption ~5.4 ms. Plain `pkg/p2p` 185 s (289 s at `a2e1501`); plain
`pkg/cli` 93-153 s (noise).

## Backlog rows it owns

Under the new rule, rows about pool-wide code close with it:

- Close with the removal: ORANGE-086 P1-P4 (built on the pool-wide double
  hold); keep one row "re-measure the hold on the credit path". Re-check
  each other row's code still exists after CO-12.
- Credit path, keep for a performance milestone: ORANGE-083 P3 (head
  table hashing per roll), the layers-asks note, Black R55 D
  `pageWaiting` (`credititems.go`, `extension.go`), ORANGE-085 P2-P4,
  ORANGE-087 P1, ORANGE-088 P4, ORANGE-089 P2 (74% of an 8 KiB
  catch-up's bytes are entries sent again: the biggest one left).
- Defaults to settle before a release: ORANGE-088 P1 (`poon series new`
  pool size 4 to 32), P2 (`pool_ceiling` 2^20 against 2^16), P3 (sim
  `Agree` counts an equal-weight tie).
- Watch: ORANGE-089 P1 (S9-24 cases settle in 10-63 s of 120 s; one
  run read exactly 63.35 s twice; log who lags before any longer wait).

## Milestone 2 run plan

- Base: see Warm-up notes. bench-ab on every changed
  package that still has benchmarks: expect `pkg/engine`, `pkg/node`,
  `pkg/creditpool`, `pkg/poolhist`, `pkg/history`, `pkg/entry`,
  `pkg/sim`, `pkg/cli`, `pkg/rpc`. Benchmarks deleted with
  `pkg/history`/`pkg/entry` drop out: list each so a missing row is not
  read as a pass, with the credit-path benchmark that covers it, if any.
- Watch the credit path once it takes every transaction alone (CO-12b):
  `BenchmarkHandleTxParallel` (1.23 at step 9), the per-credit hold,
  pending-pool evict and age sweeps (O85 rows: recheck at 6x1 s).
- C18.2 at 8 KiB and 4 MiB with bytes by frame type; adoption test;
  `TestS804ChooseAt10kPortions` and the O12 bars.
- Plain times for `pkg/engine`, `pkg/sim`, `pkg/cli` against the start
  (`pkg/sim` should shrink with CO-10). One job at a time.
- Orange tests that build pool-wide state go or move with an inventory
  row, never skipped (list in Warm-up notes).

## Next free numbers

ORANGE-092 (091: R94 C, milestone 1 end). Orange takes no decision,
finding or fix numbers.

## Warm-up notes (R96)

- **When Orange runs:** R106 C, beside Blue, after the lead's CO-13 full
  run in R106 A; Black's R106 D waits for it (low cadence). Earlier only
  on a >25% Part A slowdown. If the list slips past R106, Orange runs in
  the new last round.
- **Base for the A/B:** `6525fc8` (main at the R96 warm-up, after the
  milestone-end records; last code change `4010e19`), unless Grey names another start in R97 A.
  Make the base worktree early: `pkg/history`, `pkg/entry` and
  `pkg/chase` are gone by R104 (CO-12e).
- **Orange tests the removal touches** (checked at `6525fc8`):
  - Go with `pkg/history` (CO-12e): `pkg/history/orange033_test.go`
    (`TestCheckOnConflicts`, `BenchmarkCheckOnMany`) and
    `orange038_test.go` (`TestSwitchCarriesFromReleasedBodies`). No
    credit-path twin; list them as dropped rows, not passes.
  - Reads pool-wide holdings: `pkg/rpc/orange029_test.go`
    (`TestAddressHoldingsPage`, `AddressHoldings`) moves to the credit
    path or goes with CO-12a; check its inventory row in R97 A's PR.
  - The rest (`pkg/node` 070-072 benches, `creditpool`, `poolhist`,
    `credit`, `p2p` O75/O79/O83, `engine` 030) are credit path already.
- **Old thread's answers:** nothing open beyond this note. (1)
  `orange-cs-r94/run.sh` makes its base worktree at `/tmp/claude-0/o94/base`:
  recreate it in a fresh container. (2) `pkg/rpc`
  `BenchmarkO122TipReads/depth=240/batches` read 1.27, then 1.02 at 6x1 s
  (depth=32 1.13): recheck the same way if it flags. (3) No backlog row
  closed in R88-R94; close ORANGE-086 P1-P4 only once CO-12 removes the
  pool-wide double hold.

## Standing rules

AGENTS.md: "Milestone lists, triage and the part log" (speed goes to the
backlog), "Part D overlaps Part C", the privacy rule (no owner names or
personal details in repo files, commits, PRs). No consensus change
outside the design docs, no depth limit, no policy that makes a heavier
ledger unacceptable; never skip or loosen a test; GPU testing only on
the owner's machine through its own thread.

## Lessons

1. Count bytes by frame type, not only time (ORANGE-084).
2. A proposal that cuts asks keeps a path that asks when no answer comes
   (Black C33).
3. Always bench-ab against the milestone start on every changed package
   (step 7's 1,126x Prune; step 8's RivalPage).
4. Always run the 8 KiB case; repeat a slow subtest `-count 12`.
5. Profile, or check the diff, before believing a jump (ORANGE-088's
   undersized cache, ORANGE-090's comment-only flags, ORANGE-091's
   153 s `pkg/cli` run that was 93 s on rerun).

## Previous thread

Previous: CLOSED: [Source/Orange] R88-R94 (milestone 1: warm-up R88,
run R94 C). This thread: [Source/Orange] R96 (milestone 2). Before: CLOSED:
[Source/Orange] R83-R87 (clean-up); R75-R82; R62-R74; R57-R61; R1-R54.

## Links

- Milestone list: `docs/milestones/source/credit-series-only-2.md`
  (milestone 1: `credit-series-only.md`)
- Latest Rainbow review: `docs/team-system/source/ROUND-95.md`
- Latest run: `docs/proposals/source/ORANGE-091-credit-only-m1-end-measured.md`;
  harness `/mnt/project-files/node-testing/orange-cs-r94/`
- Cadence `docs/team-system/source/CADENCE.md`; backlog
  `docs/backlog/source.md`
