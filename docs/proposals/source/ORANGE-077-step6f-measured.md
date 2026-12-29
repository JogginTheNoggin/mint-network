# ORANGE-077: Step 6f measured; the lookup by pools makes telling an answer 60 times cheaper, but costs more than the old one when a batch has as many pools as there are asks (tuned here)

| Field | Value |
| --- | --- |
| Status | P1 merged with it; P2 noted (D288) |
| Based on | `main` @ `d0d25f8` (#585 round 20 fixes, with ORANGE-076 P1; #586 step 6f, D286), against `d249d42` (the main of Round 20 Part B) |
| Area | `pkg/p2p` |
| Effort | one small change prototyped on this branch, with a benchmark; one note for Grey |
| Decided by | Grey |

Credit-series Round 21, Part B. Grey's Part A merged #585 (the round 20
fixes: ORANGE-076 P1) and #586, step 6f (D286):

- `answersAsk` looks a rival batch up by its pools (`PoolIDs`) when it has
  no more pools than the batch-of asks open to its sender (ORANGE-076 P2).
- A release the chain buffer held as a marked answer, or that answers a
  batch-of ask, is taken as requested: on the running chain it is no
  longer rewarded or passed on (ORANGE-076 P3).
- A rival taken as an answer is remembered for 4 × askTTL, and passed on
  when another peer pushes it (RED-179).

## Summary

- **The lookup by pools does what it was built for.** On a real series'
  batch versions, telling whether a rival release of 2 pools answers one
  of 256 batch-of asks takes 0.29 µs, against 17 to 19 µs by a `BatchOf`
  for each ask, 60 times less; for 16 pools, 1.5 µs against 17.6 µs.
- **It costs more than the old way when the pools match the asks.**
  `PoolIDs` works each pool id out again under the batch versions' lock,
  about 90 ns a pool against about 68 ns a `BatchOf`. At 256 pools and 256
  asks main took 24.0 µs, against 17.6 µs by the asks; at 16 and 16, 1.5
  µs against 1.3 µs. **P1, prototyped:** look up by the pools only while
  they are at most three quarters of the asks. At 256 and 256 the
  prototype then takes 18.2 µs, and at 16 and 16, 1.3 µs; the cases main
  sped up keep their speed.
- **The walk is no slower.** A rival 640 batches deep was taken in 68 to
  88 ms on all three builds, and one 4,000 deep in 0.56 to 0.65 s.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `d249d42`. Base, main and the
prototype alternated, 3 runs each for the walk and the lookup, 2 for
every package. Medians or ranges are given.

### Telling an answer from a push (`BenchmarkOrange077AnswersAsk`)

`answersAsk` with the batch versions of a real explicit series
(`seriesver.Holder`), for a rival batch of p pools that answers none of
the a batch-of asks open to its sender. "By asks" forces the scan of
every ask, as before step 6f.

| Pools | Asks | By asks | Main | Prototype |
| ---: | ---: | ---: | ---: | ---: |
| 2 | 1 | 0.14 µs | 0.17-0.20 µs | 0.17-0.19 µs |
| 2 | 256 | 17.2-18.8 µs | 0.29-0.31 µs | 0.28-0.30 µs |
| 16 | 16 | 1.16-1.32 µs | 1.47-1.52 µs | 1.26-1.32 µs |
| 16 | 256 | 17.2-18.3 µs | 1.53-1.59 µs | 1.45-1.47 µs |
| 256 | 256 | 17.3-19.2 µs | 24.0-24.1 µs | 18.1-18.3 µs |

### Walking a rival back (`TestOrange074DeepRival`, `ORANGE074=1`)

| Rival depth | Base | Main | Prototype |
| ---: | --- | --- | --- |
| 640 | 68-72 ms | 68-70 ms | 68-88 ms |
| 4,000 | 0.64-0.65 s | 0.63-0.64 s | 0.56-0.63 s |

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Slower: `BatchLayers/write/layers=10000` +25%, `CheckAll` +23% (with a
  15% spread), `HandleTxParallel/sync=false` +17%, `PoolExtend` +14%,
  `GrindLeveled/sha3-256` +12%, `ItemRepeat/new-layer` +11%,
  `HeadProof/pool=32/make` +11%, `SeriesID` +11%.
- Faster: `CreditPoolExtend` −14%, `From/batches=32` −12%,
  `CreditPoolRivalPage/depth=100` −11%, `BuildTry/sha3-256/txs=1` −11%.

Part A changes only `pkg/p2p`'s release and ask paths, which none of
these run: the machine's spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `d249d42` | 0, 2, 2, 34 | 3 |
| Main `d0d25f8` | 3, 26, 30, 31 | 5 |
| Prototype | 2, 2, 3, 7 | 0 |

Every run agreed and none hung. Neither main nor the prototype changes
code the cluster runs; the slow runs are the bimodal spread ORANGE-074
found on every build.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 21.93 and
21.19 s on the base, and 21.66 and 21.17 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Look a release up by its pools only while that is cheaper (prototyped here)

In `answersAsk`, the lookup by pools is used when 4 × pools ≤ 3 × the
batch-of asks open, not pools ≤ asks. Node code; not consensus.

Benchmark: `BenchmarkOrange077AnswersAsk`. `TestAnswersAskByPools` and
the C17 tests pass unchanged.

### P2. Check the withheld rivals before telling an answer, on a release held already (note)

A rival release this node holds already, pushed by a peer, now calls
`answersAsk` and then `withheld.pushed`. The first costs up to 18 µs and
the second a map lookup, and the first matters only when the second
would announce. Checking `withheld` first would make the common case,
a held rival sent again on connect, a map lookup. Small; for when
`answersAsk` next changes.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes.

## Harness

`/mnt/project-files/node-testing/orange-cs-r21/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`,
`n-answers.txt`) and the walk runs (`e-walk.txt`).
