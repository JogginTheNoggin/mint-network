# ORANGE-089: step 9 measured at its end; no regression, C18.2 holds on the default credit path, and the whole-step test settles in 10 to 63 s of its 120 s

| Field | Value |
| --- | --- |
| Status | Measured only; nothing prototyped. Grey decides |
| Based on | `main` @ `a749c90` (R82 A, #960), against `17d746d` (#848, the step 9 start) |
| Area | every package step 9 changed that has a benchmark; `pkg/p2p` (C18.2, adoption, S9-22); `pkg/cli` (S9-24) |
| Effort | Measurements only. No code change |
| Labels | P1 note (test margin), P2 note (unchanged since step 7). None in-round |
| Decided by | Grey |

Source Round 82, Part C: Orange's low-cadence run in step 9's last round,
following the step 9 run plan in the Orange handover note. It covers:

- `scripts/bench-ab.sh` against the step 9 start on every changed
  package, with a recheck of the benchmarks over the limit.
- C18.2 now that S9-04 (D512) stops the pool-wide pushes and finders by
  default.
- `TestOrange083Adoption`.
- The S9-22 (RED-217) trim tests.
- The S9-24 whole-step test across its whole matrix.

## Summary

- **No regression from step 9.** `bench-ab` ran 214 benchmarks in 13
  packages. The median ratio was 1.03 (range 0.83 to 1.41). Ten were over
  1.25: `O122TipReads` and `O122WatchFanOut` (rpc, watch),
  `Orange083RollStep` and `GrindLeveled`. Rechecked at 6 rounds, none is
  over 1.13, so that was noise. `HandleTxParallel` (engine) read 1.23,
  and its node forms 0.99 to 1.09. That is ORANGE-086, still a backlog
  row, and no worse than at the step 8 end.
- **C18.2 holds on the default, which is now credit path only.** A late
  host takes a chain of 1,000 behind 25 ms each way in 2.08 to 2.11 s at
  an 8 KiB peer bound (step 9 start: 2.08 to 2.09 s), and in 1.72 s at
  the 4 MiB default (1.71 to 1.73 s).
- **The default now sends no pool-wide frames in this test.** The traffic
  differs from the step 9 start only by the pool-wide weight ask and
  reply (types 25 and 47, 4 frames each). The default's bytes now equal
  what S8-19's test-only setting gave: 2,263,966 B and 564,575 B. With
  that setting on, the times are the same. That is S9-04's done test for
  C18.2.
- **Adoption is unchanged.** `TestOrange083Adoption` selects the rival in
  5.3 to 6.3 ms on both trees.
- **The S9-22 trim costs nothing measurable at start.** The RED-217
  tests start a host past the 4,096-section budget and sweep the trimmed
  pools in 0.04 to 0.19 s.
- **P1 (note): the whole-step test's settle wait varies a lot.**
  `TestS924WholeStep` with `S924_ALL=1` passes all 8 cases in 250 s.
  Each case settles in 10 to 63 s against its 120 s limit, and the same
  case ranges from 14 to 63 s between runs.
- **P2 (note): resent entries are unchanged since step 7.** At 8 KiB,
  7,439 frames (1.69 MB) of a catch-up are still credit and pool entries
  sent a second time, as at the step 7 and step 8 ends.

## Measurements

Machine: 4 vCPU Xeon (SHA-NI, AVX-512), Go 1.27.4. Jobs ran one at a
time.

### bench-ab against the step 9 start

`ROUNDS=3 scripts/bench-ab.sh 17d746d ./pkg/p2p ./pkg/rpc ./pkg/engine
./pkg/node ./pkg/watch ./pkg/policy ./pkg/grind ./pkg/creditpool
./pkg/series ./pkg/poolentry ./pkg/seriesver ./pkg/poolhist ./pkg/layer`

These are the step 9 packages that have a benchmark. `pkg/cli`,
`pkg/sim`, `pkg/vectors`, `pkg/nodepolicy`, `pkg/wire`, `pkg/testutil`,
`pkg/daemon` and `pkg/mempool` have none. The run gave 214 ratios,
median 1.03. The ten over 1.25, rechecked with `ROUNDS=6` on
`./pkg/rpc ./pkg/watch ./pkg/poolhist ./pkg/grind`:

| Benchmark | 3 rounds | 6 rounds |
| --- | --- | --- |
| `O122TipReads/depth=32/credit-chain-tip` | 1.41 | 1.10 |
| `O122TipReads/depth=32/credit-address` | 1.38 | 1.02 |
| `O122TipReads/depth=32/head-proof` | 1.31 | 0.89 |
| `O122TipReads/depth=32/settlement`, `batches`, `pool-history` | 1.25 to 1.26 | 0.85 to 1.03 |
| `O122TipReads/depth=240/credit-chain-page` | 1.26 | 0.97 |
| `O122WatchFanOut/watchers=16` | 1.26 | 1.01 |
| `Orange083RollStep/credits=4/depth=1000` | 1.33 | 0.94 |

The highest ratio at 6 rounds was 1.13
(`O122TipReads/depth=240/credit-pending`). `GrindLeveled/sha3-256/level=3`
read 1.25 once; `GrindHash` and `Grind` read 0.84 to 1.24 in the same
run, which is spread, not a trend.

### C18.2 (`TestOrange079Catchup`, chain of 1,000, 25 ms each way)

| Run | 8 KiB | 4 MiB |
| --- | --- | --- |
| step 9 start `17d746d` | 2.087 s, 2.082 s; 2,265,278 B | 1.728 s, 1.714 s; 565,887 B |
| `main` (default) | 2.096 s, 2.075 s; 2,263,966 B | 1.720 s, 1.722 s; 564,575 B |
| `main`, `O79_NOPW=1` | 2.081 s, 2.109 s; 2,263,966 B | 1.713 s, 1.721 s; 564,575 B |

The frame types differ from the start only in types 25 and 47 (4 frames
each, 1,312 B), which are gone on the default. At 8 KiB, 7,439 frames
(1,685,666 B) are credit and pool entries sent again, the same on both
trees (P2).

### S9-24 (`TestS924WholeStep`, `S924_ALL=1`)

One run of the whole matrix took 249.9 s, broken down:

| Case | s |
| --- | --- |
| implied/floor | 63.35 |
| implied/floor/noPoolWide | 10.11 |
| implied/ceiling | 15.20 |
| implied/ceiling/noPoolWide | 10.10 |
| explicit/floor | 22.18 |
| explicit/floor/noPoolWide | 51.33 |
| explicit/ceiling | 63.35 |
| explicit/ceiling/noPoolWide | 14.27 |

The four pool-wide-on cases, three more times (`-count=3`):

| Case | Runs (s) |
| --- | --- |
| implied/floor | 15.21, 17.23, 15.17 |
| implied/ceiling | 15.21, 25.21, 18.22 |
| explicit/floor | 14.17, 18.25, 40.18 |
| explicit/ceiling | 22.24, 12.17, 20.23 |

The default single case (explicit/floor/noPoolWide) took 11.1 s. Each
case runs with kills for 8 s and then waits up to 120 s for every node
to agree, polling once a second (`clusterRun.settle`).

## Proposals

### P1: the whole-step test's settle time (note)

Every case passed. The highest settle time seen was 63 s of the 120 s
limit, so the margin is about 2x. Two cases each read exactly 63.35 s in
one run, which may be a fixed wait of about a minute, as in ORANGE-087
P2. This run did not confirm that: the reruns of the same cases read 12
to 40 s.

On a loaded CI machine the margin could shrink. If `TestS924WholeStep`
ever fails on its settle, first log which node and pool are behind at
each second of the wait. The test already polls once a second, so this
costs nothing. Only after that, consider a longer wait. Never loosen
what it checks. No change is proposed now.

### P2: catch-up still resends entries at small peer bounds (note)

At the 8 KiB peer bound, 7,439 of a catch-up's frames, about 74% of its
bytes, are entries sent a second time. That has been unchanged since
ORANGE-085. It costs bytes, not time: C18.2 is met with room. This is
not new work, and it is listed so the next milestone's Orange starts
from it.

## For Black

This PR makes no code change. No rule, byte form or default is touched.
C18.2 holds with S9-04's default (D512), which S9-04's done test asks
for.

## Tests

No new tests. These were rerun:

- `TestOrange079Catchup` (`ORANGE079=1`, `O79_CHAIN=1000`, `O79_KIB=8`
  and `0`, `O79_NOPW`)
- `TestOrange083Adoption` (`ORANGE083=1`)
- `TestRED217*` in `pkg/p2p`, `pkg/engine` and `pkg/node`
- `TestS924WholeStep` with `S924_ALL=1`

## Harness

`/mnt/project-files/node-testing/orange-cs-r82/`:

- `ab-step9.txt`: the bench-ab run.
- `ab2-recheck.txt`: the 6-round recheck.
- `c18.sh`, `c18-*.txt` and `o83-*.txt`: C18.2 and adoption.
- `red217.txt`: the S9-22 trim tests.
- `s924.txt`, `s924-all.txt` and `s924-rep.log`: the whole-step runs.

Part log
round/part: R82 C
color: Orange
started / finished (UTC): 2026-11-30 00:04 / 00:40
waited (min): 0
base: origin/main a749c90
items: closed 0, opened 0 rows; 2 notes (P1, P2)
labels: none in-round, none backlog; notes 2
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: the project folder is mounted noexec (scripts run with bash)
