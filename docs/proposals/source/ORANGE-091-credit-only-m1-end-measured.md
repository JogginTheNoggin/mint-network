# ORANGE-091: Credit-series only, milestone 1 measured at its end; no regression, 1.8% fewer catch-up bytes

| Field | Value |
| --- | --- |
| Status | Measured only; nothing prototyped. Grey decides |
| Based on | `main` @ `e4d6c80` (R94 A, the lead's CO-09 run, #1063), against `a2e1501` (#1021, the milestone start) |
| Area | the packages milestone 1 changed that have benchmarks (`pkg/grind`, `pkg/p2p`, `pkg/rpc`); `pkg/p2p` (C18.2, adoption); test times |
| Effort | Measurements only. No code change |
| Labels | None in-round. No backlog row |
| Decided by | Grey |

Source Round 94, Part C: Orange's low-cadence run in milestone 1's last
round, before Black confirms it, following the run plan in the Orange
handover note (base `a2e1501`, Grey lead, R88).

## Summary

- **No regression from milestone 1.** `scripts/bench-ab.sh` against the
  milestone start ran 43 benchmarks in the three changed packages that
  have benchmarks, 4 rounds each: median 0.99. One row was flagged
  (`pkg/rpc` `BenchmarkO122TipReads/depth=240/batches`, 1.27); at 6 rounds
  of 1 s it reads 1.02, and the `pkg/rpc` changes only removed the old
  layers view and pool-wide fields (`view.go`, `client_view.go`). No
  benchmark was deleted with the old code (the benchmark lists at both
  commits are the same), so no row is missing from the comparison.
- **C18.2 holds and sends 1.8% fewer bytes.** A chain of 1,000 with 25 ms
  each way takes 2.09 s at 8 KiB (start 2.09 to 2.10 s) and 1.74 s at
  4 MiB (start 1.75 to 1.76 s). Bytes drop from 2,263,966 to 2,223,472
  at 8 KiB and from 564,575 to 554,561 at 4 MiB. The frame counts by type
  are identical; every frame is exactly 4 bytes shorter (W-74 took the
  stated weight out of the common header, D604), and the hello is 170
  bytes shorter (five retired features). No pool-wide frame appears on
  either side: the default credit-path catch-up sent none before the
  removal either.
- **Adoption unchanged.** `TestOrange083Adoption`: first history 5.5 to
  5.9 ms, the heavier rival selected after 5.3 to 5.8 ms, on both sides.
- **Tests run shorter.** Plain `pkg/p2p` takes 185 s against 289 s at
  the start; `pkg/cli` is no slower (93 to 153 s against 109 to 112 s,
  parallel noise).

TLDR: milestone 1 made the node no slower and its catch-up slightly
smaller. Nothing in-round, nothing for the backlog.

## Measurements

Container: 4 vCPU, the same class as the earlier runs. One timing job at a
time. "Before" built from a worktree at `a2e1501`.

### bench-ab against the milestone start

`ROUNDS=4 scripts/bench-ab.sh a2e1501 ./pkg/grind ./pkg/p2p ./pkg/rpc`:
43 benchmarks, median 0.99. The other changed packages (`pkg/cli`,
`pkg/nodepolicy`, `pkg/wire`) have no benchmarks.

| Benchmark | 4 rounds of 200 ms | 6 rounds of 1 s (recheck) |
| --- | --- | --- |
| `pkg/rpc` `BenchmarkO122TipReads/depth=240/batches` | 1.27 | 1.02 |
| `pkg/rpc` `BenchmarkO122TipReads/depth=32/batches` | 1.04 | 1.13 |

### C18.2 (TestOrange079Catchup, chain of 1,000, 25 ms each way)

| Case | Start `a2e1501` | End `e4d6c80` | Bytes, start | Bytes, end |
| --- | --- | --- | --- | --- |
| 8 KiB | 2.094 / 2.098 s | 2.089 / 2.091 s | 2,263,966 | 2,223,472 (-1.8%) |
| 4 MiB | 1.765 / 1.754 s | 1.742 / 1.736 s | 564,575 | 554,561 (-1.8%) |

Frames at 8 KiB, both sides: hello 2, credit-ask 150, follow-request 2,
yes 2, layers-ask 240, layers-reply 240, batch 4, stated-item 9,443. The
stated items alone go from 2,163,540 to 2,125,768 bytes (37,772 = 4 x
9,443). ORANGE-089 P2 (entries sent again: 7,439 frames, now 1,655,910
bytes at 8 KiB) is unchanged in count, as expected: milestone 1 did not
touch it.

### Adoption (TestOrange083Adoption)

| Side | First history | Heavier rival selected |
| --- | --- | --- |
| Start | 5.95 / 5.85 ms | 5.72 / 5.78 ms |
| End | 5.94 / 5.47 ms | 5.40 / 5.30 ms |

### Test times

Plain `go test -count=1` (no race), one package at a time, time as `go
test` prints it:

| Package | Start `a2e1501` | End `e4d6c80` |
| --- | --- | --- |
| `pkg/p2p` | 289 s | 185 s (-36%) |
| `pkg/cli` | 109 / 112 s | 153 / 93 s |

`pkg/p2p` is clearly shorter: the pool-wide tests and the on/off double
runs went with CO-02 and CO-06. `pkg/cli`'s first end run (153 s) did not
repeat (93 s on the rerun, start 112 s): its tests run in parallel and
vary from run to run, so it is no slower. `pkg/sim` is unchanged in
milestone 1 (its pool-wide part is CO-10, milestone 2). The lead's and
Black's full `scripts/checks.sh` runs give the race times.

## Proposals

None. Notes for milestone 2 (engine core and simulator):

- Run the same comparison against milestone 2's start on `pkg/engine`,
  `pkg/creditpool`, `pkg/poolhist`, `pkg/sim` and every other changed
  package: those hold most of the benchmarks, and the engine core's
  removal is where a credit-path slowdown could hide (ORANGE-086's hold;
  `HandleTxParallel`).
- ORANGE-089 P2 (74% of an 8 KiB catch-up's bytes are entries sent
  again) stays the largest byte cost left.

## Tests

No test added or changed.

## Harness

`/mnt/project-files/node-testing/orange-cs-r94/` (`run.sh`, `c18.sh`,
`times.sh`; the mount is noexec, so run with `bash`): `ab.txt`,
`ab-recheck.txt`, `c18-*`, `o83-*`, `t-*`, `tv-cli-*`, `test-times.txt`, `times`.
