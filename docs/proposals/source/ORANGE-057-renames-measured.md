# ORANGE-057: The Credit-series renames measured; no change in speed, and benches to add with each later step

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `a015f44` (D233, Credit-series step 1, renames), against `22c458d` before it |
| Area | every package with a benchmark; `poon sim load`; `docs/simulation.md` |
| Effort | doc only; three small proposals, none built |
| Decided by | Grey |

Credit-series Round 1, Part B. Part A (#465) did step 1 of Grey's order
of work (G28): the renames of G1 only. This round checks that the
renames cost nothing, and sets the baseline that the checks in
[orange-to-check.md](../credit-series/orange-to-check.md) will compare
the later steps against.

## Summary

**The renames changed no speed.**

- The non-test Go diff is 1,296 lines added and 1,296 removed across
  104 files. No hash input, tag or wire or store byte changed (G2 is a
  later step).
- All 83 Go benchmarks ran 4 times on each side, interleaved. No
  benchmark moved outside its own run-to-run spread, and the medians
  of the steady ones agree within 6% either way.
- The 64-node load simulation of the default series gave exactly the
  same result on both sides (see Measurements). One run takes about
  29 minutes of one core at the default series' real floors.

Of the checks in orange-to-check.md, none needed step 1. O1.5 (tags)
waits for G2. This round gives O14.1 its first baseline.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
Method: the base built in a worktree at `22c458d`, then
`go test -run '^$' -bench . -benchtime 1s -count 1 ./pkg/...` alternated
base, main, base, main, four times each. The medians are below. Spread
is (max − min) / median over the base's four runs.

### Steady benchmarks (spread under 15%)

| Benchmark | Base ns/op | Main ns/op | Change | Spread |
| --- | ---: | ---: | ---: | ---: |
| Grinder sha256, prefix 32 | 104 | 104 | +0.2% | 7.9% |
| Grinder sha256, prefix 544 | 104 | 102 | −1.5% | 2.0% |
| Grinder blake2b-256, prefix 544 | 217 | 216 | −0.3% | 3.6% |
| GrindHash sha256, 4 workers | 31 | 31 | −0.5% | 10.9% |
| GrindHash blake3, 4 workers | 34 | 34 | +0.4% | 8.6% |
| BuildTry sha256, 256 txs, 1 worker | 112 | 116 | +3.0% | 3.9% |
| BuildTry blake2b-256, 16 txs | 230 | 230 | −0.3% | 5.5% |
| TID | 410 | 397 | −3.1% | 4.4% |
| Decode | 359 | 346 | −3.6% | 7.6% |
| Check, again | 1,218 | 1,223 | +0.5% | 14.2% |
| LayerOnOldEntry | 1,320 | 1,320 | 0.0% | 12.6% |
| OffChainBranch | 2,188 | 2,092 | −4.4% | 12.0% |
| Switch, depth 1 | 6,644 | 6,858 | +3.2% | 8.7% |
| Switch, depth 10 | 30,252 | 29,211 | −3.4% | 6.9% |
| Switch, depth 100 | 222,633 | 217,740 | −2.2% | 8.4% |
| Blue033AddVariableIDs | 366,700 | 363,186 | −1.0% | 6.4% |
| CheckOnMany | 16.4 ms | 14.9 ms | −9.5% | 9.4% |
| CheckAll, CheckAll | 47.7 ms | 43.5 ms | −8.8% | 12.3% |
| Open (store) | 4.57 ms | 4.61 ms | +0.9% | 12.6% |
| HandleTxParallel, sync, 16 peers | 54,862 | 55,792 | +1.7% | 8.8% |

The few figures that moved by 8 to 10%, all faster on main, sit inside
the noise of a shared 4 vCPU machine. Nothing in the diff could make
them faster.

### Noisy benchmarks (spread 15% or more)

SHA3-256 and SHA-512/256 grinding (spread up to 53%), CheckAll in
order, ExtendLong, store Append and Check first all swing by more
between two runs on the same side than between the sides. None moved
outside its spread. The full table is in the harness folder.

### 64-node load simulation

`poon sim load -nodes 64 -builders 16 -runs 1`, seed 1, default series
(floors 20/24, 1,048,576 tries per builder per period):

| Side | Wall time | Agree | Conserve | Sent | Settled | Mean wait | Messages |
| --- | ---: | --- | --- | ---: | ---: | ---: | ---: |
| Base | 1,761 s | yes | yes | 186 | 184 | 1,478 ms | 219,456 |
| Main | 1,691 s | yes | yes | 186 | 184 | 1,478 ms | 219,456 |

The simulation is seeded, and main gave exactly the same counts, wait
and message total as the base, so the renames changed no behaviour.
Wall times differ by 4%, within the noise of one run on a shared
machine. Peak memory was 69 MB on the base and 73 MB on main (one run
each).

A first attempt with `-runs 10 -duration 300000`, the line in
`docs/simulation.md`, ran 12 minutes without finishing its first run
and was stopped. At the default series' real floors one run takes
about half an hour of one core. ORANGE-054 used floors 12/16
(`-min-entry-strength 12 -min-layer-strength 16`), which is what the
figure of 9.0 s for the 64-node simulation was measured with.

## Proposals

### P1. Add a benchmark with each later step (O14.1)

Steps 2 to 4 replace the hot paths, so the old benchmarks will vanish
with the code they time. Each step's Part A should add a benchmark next
to the new code, so that Orange can compare the step after it. Proposed
names:

| Step (G28) | Benchmark | Checks |
| --- | --- | --- |
| 2 | `BenchmarkSeriesID`, `BenchmarkBatchCheck`, `BenchmarkImpliedBatches/max=1,1e6` | O11.1, O11.3 |
| 3 | `BenchmarkLayerTry/level=0..3` per hash, `BenchmarkCreditEntryGrind/tids=1,64,512`, `BenchmarkPoolEntryGrind/entries=1,32` | O1.1, O1.4 |
| 3 | `BenchmarkHeadTreeUpdate/changed=1,8,32`, `BenchmarkHeadRootInitial/pool=32,1024`, `BenchmarkHeadProof/back=1,1000` | O2.1, O2.2, O2.4 |
| 4 | `BenchmarkWeightUpdate`, `BenchmarkSwitch/depth=1,10,100` kept with the same name | O3.4, O4.1 |
| 6 | `BenchmarkChunkDecode` | O7.3 |

Keeping a benchmark's name when its code is reshaped, as step 1 did
for all 83, lets the old and new figures sit side by side.

### P2. Quick floors in the simulation docs

`docs/simulation.md` lists `load -nodes 64 -builders 16 -runs 10
-duration 300000` without floors. At the default series' floors that
takes hours. Add `-min-entry-strength 12 -min-layer-strength 16` to the
quick lines (as ORANGE-054 used), and say that the real floors take
about 30 minutes a run at 64 nodes. Doc only. It can go with G27.2,
which rewrites `simulation.md`.

### P3. A 64-node quick simulation as the step baseline

For steps 3 to 6, Orange will time
`poon sim load -nodes 64 -builders 16 -runs 3 -min-entry-strength 12
-min-layer-strength 16` on the base and on main. Grey need only keep
`poon sim load` and its floor flags working through the steps (G24.1).

## Follow-up

- O1.5 (tags) after G2.

## Harness

`/mnt/project-files/node-testing/orange-cs-r1/` holds the benchmark
outputs (four per side), the comparison script and the simulation
outputs.
