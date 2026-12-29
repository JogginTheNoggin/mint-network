# ORANGE-066: Step 4d-2 measured; a version's series checked every batch's signature again (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `8cc5efd` (#519 review merge, D258 and D259; #520 step 4d-2, D260), against `586bde5` (before Round 10 Part A) |
| Area | `pkg/series` |
| Effort | one small fix prototyped on this branch, with a benchmark and a test; one note for step 4d-3 |
| Decided by | Grey |

Credit-series Round 10, Part B. Grey's Part A merged the review round
(#519): ORANGE-065 P1 in BLUE-060's form and P2 (D258, D259). It also
merged step 4d-2 (#520, D260): `Series.Version`, the series of one batch
chain with its own pool ids, credit checks and pool id cache, and
`creditpool.OtherHistory`.

The UNREVIEWED rows ask Orange for `Version`'s cost on a long explicit
chain (#520), and for `SetPools` and `makeRoom` against ORANGE-065
(#519). Both are below, along with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **`Version` checks every batch of the chain again.** It replays
  `AddRelease` from batch 0, so each batch's fields and the issuer's
  signature are checked once more, about 70 µs a batch. A rival of the
  newest batch of a chain of 10,000 batches took 0.73 s to build, and a
  chain of 1,000 took 71 ms. The cost grows with the chain's whole
  length, not with how far back the rival forks.
- **The prototype takes what the held chain already holds.** While the
  given releases are the ones the held series holds (the same batch and
  the same witness), `Version` takes them as the held series took them,
  without checking them again, and checks only the rest. The held
  chain's slices are shared, capped so that an append copies them.
  - The same rival now takes 2.0 ms at 10,000 batches and 0.34 ms at
    1,000. What remains is one signature check for the rival batch and
    a walk over the shared part, comparing and copying.
  - A new test builds every version both from a node holding the chain
    and from one holding nothing, which checks every release: rivals
    forking at each batch, a chain longer than the held one, a broken
    witness in the shared part and a reordered chain. They agree on
    every result and error. It fails if the witness is not compared.
- **ORANGE-065 holds in main (#519).** `SetPools` costs 0.36 to 0.40 µs
  on the selected tip and 0.10 to 0.12 µs on a rival at any number of
  batches and rivals, and `From` 0.14 to 0.16 µs: all flat, and faster
  than ORANGE-065's prototype off the tip. A credit pool height costs 26
  to 28% less than before Part A (rival page, 64 to 72 µs against 90 to
  98 µs), as ORANGE-065 P2 measured.
- **Nothing else moved.** Between the base and main, the benchmarks that
  moved beyond their spread are the credit pool ones (P2) and a few
  grinders and builders, in code Part A does not touch.
- **The network did not get slower.** All cluster runs agreed, and the
  64-node simulation took 26 to 28 s on both sides, with the same
  payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `586bde5`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Series versions (O3.4, O4.1)

Step 4d-2 added no benchmarks, so this branch adds
`pkg/series/version_bench_test.go`. A node holds an explicit chain of n
batches of the open-chain example series. `Version` is asked for the
chain with a rival of the newest batch, which holds two pools where the
held one holds one.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| Version, 10 batches | 0.75 ms | 95 µs |
| Version, 100 batches | 8.1 ms | 127 µs |
| Version, 1,000 batches | 71 ms | 0.34 ms |
| Version, 10,000 batches | 731 ms | 2.0 ms |

- **Where main's time goes.** Each `AddRelease` of an explicit chain
  runs `checkFields` and `checkWitness`. `checkWitness` calls
  `CheckMessage`, which verifies the issuer's signature with no cache,
  as it should for a release seen for the first time. The held series
  checked each of these releases when it took them, against the same
  batches before them.
- **What remains.** The prototype still compares each shared release
  with the held one and copies the shared slices on the first append,
  about 200 ns a batch, so a version is linear in the chain's length
  with a small constant. Sharing the chain as a tree of versions would
  make it constant, but costs more code than it saves at these sizes.

### Batch versions and credit pools after #519

| Benchmark | Main |
| --- | ---: |
| SetPoolsSelected, 32 or 1,024 batches, 0 to 256 rivals | 0.36 to 0.40 µs |
| SetPoolsRival, 32 or 1,024 batches, 16 or 256 rivals | 0.10 to 0.12 µs |
| From (batch 0), any shape | 0.14 to 0.16 µs |
| Selected (batch 0), any shape | 2 ns |

| Benchmark | Base | Main |
| --- | ---: | ---: |
| CreditPoolExtend | 120 µs | 92 µs |
| CreditPoolRivalPage, forking 10 / 100 / 1,000 back | 89 / 91 / 98 µs | 64 / 66 / 72 µs |
| CreditPoolPrune, 1,000 heights, 0 to 4,096 pending | 67 ns (0 pending) | 63 to 76 ns |
| CreditPoolPruneMany (1,024 idle pools) | – | 15.6 µs |

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, the credit pool benchmarks moved as above. Beyond their spread
otherwise: BuildTry with SHA3-256 at 16 transactions (+38%), a SHA-256
grinder and leveled grinder (+11%, +19%) and Open (−11%), whose code
Part A does not touch. HandleTxParallel, CheckOnMany, the poolhist and
the creditchain benchmarks stayed within their spread.

Between main and the prototype, only the Version benchmarks moved
because of the change. A few others read 11 to 22% apart either way in
code that is the same on both sides (tally, own(p), grinders, Append).

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `586bde5` | 2, 5, 62, 63, 245, 300 | 36 | 9 |
| Main `8cc5efd` | 61, 63, 118, 122, 182, 221 | 66 | 21 |

Every run agreed and none hung. Both sides show the usual steps near
60, 120 and 240 s, and main's slowest run (221 s) was faster than the
base's (300 s). Main had more timed-out chases (21 against 9), spread
over all six seeds; earlier rounds read 7 to 13 on either side, so this
is worth watching in Round 11, but nothing in the node calls the code
Part A added yet: nothing calls `Version`, and the engine's credit
pools take nothing in until 4d-3.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 28.4 and 26.2 s on the base, and 27.1 and 25.6 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Take the releases a version shares with the held chain (prototyped here)

`Series.Version` first takes, from the series it is asked of, the
releases the given chain begins with that are the same as the held ones
(batch and witness), with their ids and issuers, and checks only the
releases after them, as before. The held series took each shared
release after checking it against the same batches before it, so the
result is the same. The shared slices are capped at their length, so
neither series' appends touch the other's (`batchState.share`).

`TestOrange066VersionSharesTheHeldChain` compares every version with
the one a node holding nothing builds: batches, credits, newest id,
releases, every pool id and every error. Extending a version leaves the
held chain unchanged. Not consensus.

### P2. For step 4d-3: build a rival's series once per version (not built)

With P1 a version costs one signature per new batch and a short walk of
the shared part. If 4d-3 builds a version's series again for each item
that names it (each credit or pool entry of a rival being chased), the
walk returns per item. It should keep one series per held version
(`batchver` already keeps one node per version) and extend it with
`AddRelease` as the version's chain grows. Orange will time it when
4d-3 lands.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `series`,
`batchver`, `creditpool`, `creditchain`, `poolhist`, `tally`, `engine`,
`node`, `p2p`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r10/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
