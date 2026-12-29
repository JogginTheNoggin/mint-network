# ORANGE-087: step 8 measured at its end; catch-up holds, the pool history pays for margin reads on every insert, and one C43 path stalls a minute in about a third of runs

| Field | Value |
| --- | --- |
| Status | Measured only; nothing prototyped. Grey decides |
| Based on | `main` @ `737b531` (#843, R74 A; #844 is docs only), against `09b14ce` (#760, the step 8 start) |
| Area | `pkg/poolhist`, `pkg/p2p` (C43 catch-up at the floor, test run time), `pkg/engine` (O12.3) |
| Effort | measurements only; one measurement switch added to `TestOrange079Catchup` (`O79_NOPW`) |
| Labels | P1 backlog, P2 backlog (Black may raise: it touches C43), P3 backlog, P4 note |
| Decided by | Grey |

Source Round 74, Part C: Orange's low-cadence run at the end of step 8
(wallet, grind, bounty, RPC and CLI, and S8-19's retirement of the
pool-wide path). It reruns `scripts/bench-ab.sh` against the step 8 start
on every package step 8 changed, checks C18.2 with S8-19's setting on and
off, rechecks the O12 bars Grey measured, and times the `pkg/p2p` tests.

## Summary

- **C18.2 holds, with or without the pool-wide path.** A late host takes
  a chain of 1,000 behind 25 ms each way in 2.10 s at an 8 KiB peer bound
  (2.11 s at the step 8 start) and 1.75 s at the 4 MiB default (1.75 s to
  1.79 s), with byte for byte the same traffic. With S8-19's test-only
  setting on at both hosts (no types 11 and 14): 2.11 s and 1.77 s to
  1.80 s, 2.26 MB and 0.57 MB. `TestOrange083Adoption` is unchanged (rival
  selected in 5 to 6 ms on both sides).
- **bench-ab, 209 benchmarks in 15 packages: median 1.01.** Over the 1.25
  limit: `HandleTxParallel` (1.28 engine, 1.46 node without fsync; this is
  ORANGE-086, still a backlog row), `CreditPoolRivalPage` (P1, confirmed at
  six rounds) and `Version/batches=10` (1.25 once; 1.04 at six rounds of
  1 s, noise).
- **P1: adopting a rival costs 25 to 55% more per pool entry.** The pool
  history now keeps, on every insert, the indexes the settlement and
  margin reads use (spends index, pool part, per-credit sums; RED-212,
  D393, BLUE-098). A rival of 1,000 pool entries: 58 µs to 80 µs a pool
  entry.
- **P2: one C43 catch-up path stalls about 60 s in roughly a third of
  runs.** `TestStep8WholeStepJoins/C43/pushed-tip-unheld-pool/floor/noPoolWide`
  takes 2.2 s, or 61 to 62 s (9 of 24 runs). It was 62 of the 538 s in the
  plain `pkg/p2p` run. A one-minute window is the likely cause (the
  request or ask pace window at the floor). It always ends and passes.
- **P3: the `pkg/p2p` run is 538 s because every test runs one at a time.**
  21 tests of 382 take 61% of it; 280 tests take 37 s.
- **O12 bars met.** O12.1 20 to 30 ms (bar 100 ms). O12.2 every tip read
  0.10 to 0.77 ms (bar 10 ms), 64 watchers about 1.9% of a core at 1,000
  items a second. O12.3: in one run a switching job gave 9.3M tries/s
  against 10.3M at one level (10%); Grey's D396 runs read the same rate.
  A note, not a proposal (P4).

## Measurements

Machine: 4 vCPU Xeon (SHA-NI, AVX-512), Go per `go.mod`. Jobs run one at
a time.

### bench-ab against the step 8 start

`ROUNDS=3 scripts/bench-ab.sh 09b14ce ./pkg/p2p ./pkg/rpc ./pkg/engine
./pkg/poolhist ./pkg/node ./pkg/watch ./pkg/wallet ./pkg/creditpool
./pkg/seriesver ./pkg/grind ./pkg/creditchain ./pkg/tally ./pkg/series
./pkg/poolentry ./pkg/batchver` (every changed package with a benchmark;
`pkg/cli`, `pkg/nodepolicy`, `pkg/mempool`, `pkg/filter` have none).
209 benchmarks, ratios 0.75 to 1.46, median 1.01. Rechecked at
`ROUNDS=6`:

| Benchmark | 3 rounds | 6 rounds |
| --- | --- | --- |
| `CreditPoolRivalPage/depth=10` | 1.28 | 1.55 |
| `CreditPoolRivalPage/depth=100` | 1.28 | 1.20 |
| `CreditPoolRivalPage/depth=1000` | 1.30 | 1.31 |
| `Version/batches=10` | 1.25 | 1.04 |
| `HandleTxParallel` (engine; node no fsync) | 1.28; 1.46 | ORANGE-086 |

### C18.2 (`TestOrange079Catchup`, chain of 1,000, 25 ms each way)

| Run | 8 KiB | 4 MiB |
| --- | --- | --- |
| step 8 start | 2.113 s, 2.110 s; 2,265,278 B | 1.746 s, 1.794 s; 565,887 B |
| `main` | 2.099 s, 2.103 s; 2,265,278 B | 1.748 s, 1.747 s; 565,887 B |
| `main`, `O79_NOPW=1` (no 11 and 14 at either host) | 2.111 s, 2.104 s; 2,263,966 B | 1.772 s, 1.799 s; 564,575 to 567,663 B |

At 8 KiB, 7,439 frames (1.69 MB) are still entries sent again, as at
the step 7 end (ORANGE-085). With the setting on, the frames lost are
the pool-wide weight ask and reply (types 25 and 47, 4 frames each).

### P1: `CreditPoolRivalPage` (per rival pool entry, `-benchmem`)

| depth | step 8 start | `main` |
| --- | --- | --- |
| 10 | 53.6 µs, 367 allocs | 67.6 µs, 433 allocs |
| 100 | 44.5 µs, 366 allocs | 67.3 µs, 415 allocs |
| 1000 (8,000 ops) | 57.8 µs, 364 allocs | 79.9 µs, 395 allocs |

`pprof -diff_base` on the timed part: the added time is in
`poolhist.(*Pool).AddPaying` (insert: `indexSpends`, `poolPart`, per-credit
`push`, more `Heads.Set` and `Revert` hashing on the rival's walk).

### P2: the C43 pushed-tip path at the floor without the pool-wide path

`-run 'TestStep8WholeStepJoins/C43/pushed-tip-unheld-pool/floor/noPoolWide' -count 12`:
62.27, 2.20, 61.20, 62.29, 3.34, 2.26, 2.27, 2.23, 62.24, 62.24, 2.27,
2.25, 62.22, 62.27, 2.25, 2.27, 2.21, 3.39, 2.20, 62.23, 2.27, 61.29,
3.29, 2.27 s (the 24 lines `-v` prints for 12 runs). The same path at the
ceiling, or with the pool-wide path on, read 1.4 to 2.3 s in the full
run.

### P3: `pkg/p2p` test times (`go test -json -count=1 ./pkg/p2p/`)

538 s, 382 top-level tests, none in parallel (no `t.Parallel` in the
package). The slowest:

| Test | s |
| --- | --- |
| `TestStep8WholeStepJoins` (62 s of it is P2's one subtest) | 87.9 |
| `TestBlackColludingTricklersHoldTheReserve` | 30.5 |
| `TestBlue085AStaterThatLeftItsLayersAskStaleIsHeldBack` | 30.1 |
| `TestC241ARefusalOnAnEarlierPageIsStillAskedAgainOnceThePaceHasRoom` | 20.1 |
| `TestTwoSlowFetchesBothFinish` | 16.9 |
| `TestBlue053ExplicitChainCatchesUp` | 16.7 |
| `TestHeavierHistoryHuge` | 13.9 |
| `TestS819ACreditEntryOverTheFrameIsReachedInParts` | 13.5 |
| `TestProbeNeverFlagsAMultiChunkSender` | 13.3 |
| `TestLayersAsksStayUnderTheAnswerersBudget` | 12.0 |

21 tests at 5 s or more: 329 s (61%). 280 tests under 1 s: 37 s. CPU use
during the run is low (most of these wait on timers and paces), so the
time is wall time.

### O12

- O12.1: `TestS804ChooseAt10kPortions` 20 to 30 ms (3 runs).
- O12.2: `BenchmarkO122TipReads` at 240 pool entries: 0.14 ms (pools) to
  0.77 ms (credit chain page); `BenchmarkO122WatchFanOut` 64 watchers
  19 µs an item, 1.9% of a core at 1,000 items a second.
- O12.3: `BenchmarkO123GrindLeveledSwitch` one level 10.3M tries/s,
  switching 9.3M tries/s (one run).

## Proposals

### P1: build the margin indexes only for pools a settlement read asks (backlog)

Each pool history insert now pays for the spends index, the pool part and
the per-credit sums whether or not anything reads a margin or settlement
for that pool. On a node that never serves those reads (most), a rival
adoption or catch-up costs 25 to 55% more per pool entry. Proposal: keep
them lazily, built on the first read for a pool and kept up from then on,
or bounded to the pools a wallet or RPC caller asked about. Every read
must give the same answer (the BLUE-098 and RED-216 tests are the check).
Not prototyped: the indexes are kept up through `Touch` and `drop` too,
and a lazy build must match them exactly, which is more than a Part C.

### P2: find what holds the C43 pushed-tip catch-up for a minute (backlog; Black may raise it)

In about a third of runs, a node at every step 8 floor with the pool-wide
path off takes a 4,200-entry run behind a pushed tip after about 62 s
instead of 2 s. It always completes and nothing is flagged, so C43's done
test passes. But a one-minute pause at the floor is what a real node at
its floor settings would see on a long catch-up. The likely cause is a
one-minute window (`RequestPaceWindow`, or the ask pace at its floor):
the walk yields its turn when the pace is used up, and resumes only when
the window slides. Proposal: log the walk's yields in that subtest and
confirm. If it is the pace, let the walk resume when the pace has room,
not a full window later. Labelled backlog as a delay that always ends.
Black may raise it, since it is on C43's path.

### P3: run the slow `pkg/p2p` tests in parallel, or shorten their timers (backlog)

The plain run is 538 s here (594 s on Grey's run) and the race run 706 s,
near the 10-minute step timeout. The 21 slowest tests take 61% of the
time, mostly waiting on timers and paces. Two options:

- `t.Parallel()` in the slow tests that use their own hosts and ports.
- Shorter test-only paces where the test does not measure the pace.

Fixing P2 alone saves 62 s of the 538. Never loosen what a test checks.

### P4: O12.3 rate on a switch (note)

One run read 10% fewer tries per second when the job switches level and
target every 32,768 tries. D396's runs read the same rate. Recheck at
the next grind change; no proposal.

## For Black

No code changes in this PR apart from a measurement switch in a test
(`O79_NOPW` in `TestOrange079Catchup`, off unless set). No rule or byte
form is touched. C18.2 holds with S8-19's setting on (S8-19's done test).
P2 is on C43's path: it always ends, so C43 holds, but Black may want it
looked at before calling the path done.

## Harness

`/mnt/project-files/node-testing/orange-cs-r74/`: `ab-step8.txt`
(bench-ab), `ab2-*.txt` (rechecks), `c18-*.txt` and `o83-*.txt` (C18.2 and
adoption, `c18.sh`), `o12*.txt`, `p2p-json.txt` (per-test times),
`job2.sh`.

Part log
round/part: R74 C
color: Orange
started / finished (UTC): 2026-11-28 23:39 / 2026-11-29 01:05
waited (min): 0
base: origin/main 737b531
items: closed 0, opened 3 (P1 to P3 backlog rows) and 1 note
labels: backlog 3 (P2 may be raised by Black)
rework: one recheck restarted (a 1 s benchtime on a benchmark with heavy untimed setup ran 30 min)
context: read ~45 KB, 0 compactions, fresh thread no
friction: the project folder is mounted noexec (scripts run with bash)
