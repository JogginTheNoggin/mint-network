# ORANGE-092: Credit-series only, milestone 2 measured at its end; no regression, and grinding's GPU and SIMD paths measured for the leveled layer

| Field | Value |
| --- | --- |
| Status | Measured; nothing prototyped in the code. Grey decides |
| Based on | `main` @ `33a435f` (R106 A, the lead's CO-13 run, #1136), against `6525fc8` (milestone 2's start, after the R96 warm-up records) |
| Area | every changed package that still has benchmarks (`pkg/engine`, `pkg/node`, `pkg/rpc`, `pkg/p2p`, `pkg/watch`, `pkg/grind`, `pkg/wallet`, `pkg/layer`, `pkg/store`, `pkg/tx`, `pkg/poolentry`, `pkg/creditpool`, `pkg/creditchain`, `pkg/credit`); `pkg/p2p` (C18.2, adoption); test times; `pkg/grind` and `pkg/engine` leveled grinding (the GPU follow-up to RED-237, D626); `pkg/poolhist` `Touch` |
| Effort | P1 medium, P2 medium (and it needs the owner's GPU machine), P3 small to medium |
| Labels | None in-round. Backlog: P1, P2, P3. Note: P4 |
| Decided by | Grey |

Source Round 106, Part C: Orange's low-cadence run in milestone 2's last
round, before Black confirms it. It follows the run plan in the Orange
handover note, and it also takes the queued item on making grinding use
the GPU again (the RED-237 follow-up).

## Summary

- **No regression from milestone 2.** `scripts/bench-ab.sh` against the
  milestone start ran 197 benchmarks in 14 packages, 4 rounds each, with
  a median of 1.01. Six rows were flagged over 1.25. At 6 rounds of 1 s,
  `pkg/layer` `GrindLeveled/sha3-256` reads 0.98 (`level.go` did not
  change). The `pkg/rpc` `O122TipReads` rows wander from run to run
  (0.75 to 1.43, with a different row on top each time), and a direct
  run shows the same allocations and overlapping times (84 to 157 µs
  per read at both commits). The handler code they read did not change.
- **The removal made the credit path faster.** `pkg/engine`
  `BenchmarkHandleTxParallel` reads 0.71 (sync=false 0.75): the
  pool-wide pending pool and its double hold went with CO-12b. `pkg/node`
  `BenchmarkSwitch` reads 0.58 to 0.85.
- **Dropped benchmarks, not passes.** `pkg/history` and `pkg/entry` went
  in CO-12e with seven benchmarks: `BenchmarkExtend`, `BenchmarkSwitch`,
  `BenchmarkLayerOnOldEntry`, `BenchmarkExtendLong`,
  `BenchmarkOffChainBranch`, `BenchmarkCheckOnMany` (`pkg/history`) and
  `BenchmarkBuildTry` (`pkg/entry`). Their credit-path counterparts are
  `pkg/node` `BenchmarkSwitch`/`BenchmarkSwitchingWindow`,
  `pkg/creditpool` `BenchmarkCreditPoolRivalPage` and `pkg/poolentry`.
- **C18.2 and adoption are unchanged.** C18.2 sends the same bytes, frame
  for frame: 2.08 to 2.09 s at 8 KiB (2,223,472 bytes) and 1.73 to
  1.74 s at 4 MiB (554,561 bytes) at both commits. Adoption is 5.4 to
  5.8 ms on both. `TestS804ChooseAt10kPortions` takes 14.4 to 14.9 ms on
  both.
- **The GPU does nothing for jobs, and the CPU's SIMD lanes don't
  either.** `GrindLeveled` hashes the 49-byte leveled form
  (`PO-layer ∥ level ∥ target ∥ nonce`) one nonce at a time on each
  thread. The OpenCL kernels and the AVX-512 lanes only search the
  40-byte plain form (`entry ∥ nonce`), and since D626 nothing in a
  build calls them: `Plan.search` and `Plan.chunk` have no reader
  outside tests. On this machine one core does 12.6 M SHA-256
  tries a second either way (scalar 79 to 80 ns), and the AVX-512 lanes
  do the plain form at 26 ns a try (3.0x, BLAKE3 4.0x). Both forms fit
  one block for SHA-256, SHA-512/256 and BLAKE3, so the lanes and
  kernels can be ported to the leveled form without any extra hashing.
  P1 (lanes, can be tested here) and P2 (GPU, can only be tested on the
  owner's machine) bring them back through one engine hook.
- **The simulator's partition test is 3.2x slower.**
  `TestPartitionOnAFloorSeries` takes 105 s plain against 33 s at the
  start (`pkg/sim` 107 s against 41 s), because CO-10 moved `Partition`
  onto the credit path. 30% of its CPU is `poolhist.(*Pool).Touch`
  summing a pool entry's whole own weight again for each layer added
  (`tally.OwnPool`). P3 adds the layer's weight instead. Every check
  still passes, and the lead's full `test` step was all ok in 795 s.

TLDR: milestone 2 made the node no slower. Taking out the pool-wide
pending pool made the transaction intake 29% faster. Grinding uses
neither the GPU nor the CPU's SIMD lanes for credit-path work. P1 and P2
are the plan to bring both back (3 to 4x a core on AVX-512, and whatever
the GPU gives). All of it goes to the backlog.

## Measurements

Container: 4 vCPU Intel Xeon at 2.30 GHz with AVX-512, the same class as
the earlier runs. One timing job at a time. "Before" was built from a
worktree at `6525fc8`. Harness: `/mnt/project-files/node-testing/orange-cs-r106/`.

### bench-ab against the milestone start

`ROUNDS=4 scripts/bench-ab.sh 6525fc8` on the 14 packages above: 197
benchmarks, median 1.01. The other changed packages (`pkg/cli`,
`pkg/nodepolicy`, `pkg/sim`, `pkg/mempool`, `pkg/bounty`, `pkg/wire`,
`pkg/filter`, `pkg/daemon`, `pkg/weight`, `pkg/vectors`) have no
benchmarks.

| Benchmark | 4 x 200 ms | 6 x 1 s (recheck) |
| --- | --- | --- |
| `pkg/rpc` `O122TipReads/depth=32/credit-pending` | 1.49 | 1.26 |
| `pkg/rpc` `O122TipReads/depth=240/credit-pending` | 1.41 | 1.12 |
| `pkg/rpc` `O122TipReads/depth=240/credit-holdings` | 1.33 | 1.21 |
| `pkg/rpc` `O122TipReads/depth=32/credit-chain-tip` | 1.31 | 1.22 |
| `pkg/rpc` `O122TipReads/depth=240/credit-chain-tip` | 1.26 | 1.15 |
| `pkg/rpc` `O122TipReads/depth=32/batches` | 1.21 | 1.43 |
| `pkg/rpc` `O122TipReads/depth=32/status` | 1.20 | 0.75 |
| `pkg/layer` `GrindLeveled/sha3-256/level=0` | 1.28 | 0.98 |
| `pkg/engine` `HandleTxParallel` | 0.71 | |
| `pkg/node` `Switch/batches=1000/moved=1000` | 0.58 | |

Direct runs of the head and base `pkg/rpc` binaries, 3 x 1 s each
(ns/op, B/op): credit-pending 87,592 to 113,485 (head) against 83,800
to 141,180 (base), 15,278 B both. credit-chain-tip 141,130 to 236,308
against 159,545 to 245,282, 50,420 to 50,547 B. batches 101,253 to
137,636 against 100,692 to 157,135, 17,745 to 17,759 B. That is the
loopback HTTP round trip's noise. These rows also flipped in ORANGE-091.

### C18.2 and adoption

| Case | `6525fc8` | `33a435f` |
| --- | --- | --- |
| C18.2, 8 KiB | 2.085 s, 2.087 s; 2,223,472 B | 2.087 s, 2.094 s; 2,223,472 B |
| C18.2, 4 MiB | 1.742 s, 1.734 s; 554,561 B | 1.737 s, 1.743 s; 554,561 B |
| Adoption (first / rival selected) | 6.25 / 5.37 ms; 6.07 / 5.55 ms | 5.97 / 5.83 ms; 6.21 / 5.46 ms |

The frames by type are identical (type 90: 9,443 frames, 2,125,768 B at
8 KiB; entries sent again: 7,439 frames, 1,655,910 B, which is ORANGE-089
P2's 74%).

### Test times (plain `go test -count=1`, one at a time)

| Package | `6525fc8` | `33a435f` |
| --- | --- | --- |
| `pkg/engine` | 7 s | 5 s |
| `pkg/sim` | 41 s | 107 s |
| `pkg/cli` | 123 s | 141 s |
| `pkg/p2p` | 188 s | 176 s |

`pkg/sim` by test: `TestPartitionOnAFloorSeries` 32.7 s to 104.7 s and
`TestClaimsCountedApart` 12.6 s to 21.8 s. A CPU profile of the
partition test (112 s, 135 s of CPU) puts 40.1 s (30%) in
`poolhist.(*Pool).Touch`, called from `creditpool.(*Series).AddLayer`.
31.4 s of that is `tally.(*Tally).OwnPool`, which adds up the pool
entry's own strength, its layers and every credit entry's layers
(`ownPoolLocked`) on each layer that touches it. The top functions are
the map lookups (`matchH2` 8.8%) and `weight.(*Sum).AddSum` (14% cum).

### Grinding: leveled form against plain form, one thread

Scratch benchmark `zz_orange092_test.go` (harness folder, not
committed), 3 runs of 1 s, ns per try on one goroutine:

| Hash | Plain `entry ∥ nonce` (40 B) | Leveled `PO-layer ∥ level ∥ target ∥ nonce` (49 B) | AVX-512 lanes, plain form (`GOEXPERIMENT=simd`) |
| --- | --- | --- | --- |
| SHA-256 | 78 to 81 | 78 to 88 | 24 to 27 (16 lanes), 72 to 96 (8 lanes) |
| BLAKE3 | 91 to 95 | 89 to 95 | 19 to 25 |

What this machine shows:

- **The leveled form costs the same as the plain one.** 49 bytes is
  still one SHA-256 block (at most 55 bytes of message), one SHA-512/256
  block (at most 111) and one BLAKE3 block (at most 64). The first 41
  bytes are fixed for a job, so only the nonce's 8 bytes change.
- **Jobs leave 3x (SHA-256) to 4x (BLAKE3) per core on AVX-512 CPUs.**
  The 16-lane searches exist (`sha256LayerLanes`, `blake3LayerLanes`,
  ORANGE-011/012) but take the plain form, at a fixed word offset.
- **The GPU's contribution to jobs is zero.** Since D626, a GPU plan runs
  the CPU's hasher on the CPU's cores. Before D626 it ran one CPU thread
  (RED-237). The OpenCL kernels (`sha256_layers`, `sha512_256_layers`)
  hash a 40-byte message with the nonce at words 8 and 9. In the leveled
  form the nonce starts at byte 41, across words 10 to 12, and the
  length word is 392 bits instead of 320.
- **The search plumbing is dead in a build.** `Plan.search` and
  `Plan.chunk` are set by `Choose` but read only by tests
  (`TestOpenCLPlanGrinds`, the lane tests). `grind bench` measures
  `layer.GrindWith`, the jobs' path (D626). Nothing measures GPU rates
  any more.

No GPU test was run here: GPU testing is only on the owner's machine.

## Proposals

### P1 (backlog): one leveled range-search hook in the engine, filled first by the AVX-512 lanes

- **What:** give `engine.Grind` a field
  `Search func(ctx, prefix [41]byte, from, n uint64) (nonce uint64, strength int)`
  and a `Chunk`. When it is set, `GrindLeveled` hands each worker ranges
  of `Chunk` nonces in turn, the way `layer.GrindSearchContext` does,
  instead of hashing one nonce at a time. The answer stays the same:
  the strongest, and the lowest nonce among equals. Port the 16-lane
  SHA-256 and BLAKE3 searches to the 49-byte message: the 41 fixed
  bytes are broadcast, and the nonce sits at bytes 41 to 48. `Choose`
  sets the hook from the grinder, and `Plan.Engine` passes it. `grind
  bench` then measures it, since it already runs the jobs' path.
- **Gain:** 3.0x (SHA-256) and 4.0x (BLAKE3) per core on AVX-512 in a
  `GOEXPERIMENT=simd` build, for tip, pending, batch-layer and bounty
  jobs. A build without the experiment is unchanged.
- **Why first:** it puts the engine hook, its tests and the bench path
  in place on hardware this container has, so P2 only adds kernels.
- **Tests:** for random prefixes and ranges (including ranges that cross
  `2^32` and ranges that are not a multiple of 16), the leveled lane
  search gives the same nonce and strength as `GrindLeveled` with the
  scalar hasher. `GrindLeveled` with the hook finds the same layer as
  without it for the same `start` and `tries`. `grind.TestBlue115*` keep
  passing.
- **Not a consensus change:** it only changes which nonces a node's own
  job tries first and how fast. Every layer is still checked by
  `layer.Leveled.Check` and weighed the same way.

### P2 (backlog, needs the owner's GPU machine): port the OpenCL kernels to the leveled form, then let auto pick the GPU again

- **What:** after P1, give `sha256_layers` and `sha512_256_layers` a
  41-byte constant prefix in place of the 32-byte entry. The nonce goes
  at bytes 41 to 48, and the length is 392 bits. Fill P1's hook from the
  OpenCL grinder, keeping RED-124's CPU fallback on a driver error. Drop
  `HostNew` for the OpenCL grinder once its leveled search passes, so
  `autoIndex` ranks the GPU first again. D626's plan reason and threads
  rule then apply only to a device that has no leveled search.
- **Gain:** unknown until it's measured. It needs a run on the owner's
  RTX 2070 SUPER through the "Run a node on my own computer" thread:
  `poon grind bench -device gpu:0` against `-device cpu` on the default
  series' hash, before and after.
- **Tests:** `TestOpenCLSearchMatchesCPU` extended to the leveled form,
  compared with P1's scalar reference over the same ranges (it skips
  without OpenCL, so it must be run on that machine). A test that `auto`
  picks the GPU only when its grinder has a leveled search.
- **Until then:** keep D626's behaviour. `Plan.search` and `Plan.chunk`
  stay only for P1 and P2. If neither is taken, they and
  `Grinder.Search`, `SearchContext` and `Chunk` are code with no
  production reader, and Grey may remove them with the OpenCL grinder's
  search.

This replaces the backlog row "A device's range search no longer
reaches leveled grinding" (R104). That row's question is answered here:
the leveled form fits the same single block, so the kernel can be ported
and the GPU plan doesn't have to be kept "for rate only".

### P3 (backlog): `poolhist.Touch` adds a layer's weight instead of summing the pool entry again

- **What:** in `Touch`, a credit entry, transaction or pool entry layer
  only adds its own weight to own(p), because a held target's layers are
  never forgotten. Today each call reads `tally.OwnPool` again, which
  walks the pool entry's own strength, its layers and every credit
  entry's layers. Have `tally` return the added weight from the layer it
  counts, and add that in `Touch`. Keep the full sum for the
  `c < 0`/rebuild case and for any first insert.
- **Gain:** 30% of the CPU in `TestPartitionOnAFloorSeries` (an upper
  bound on its gain), and the same work for every node that takes many
  layers on one pool entry. It pairs with ORANGE-087 P1, which builds
  the same indexes on every insert.
- **Tests:** a randomized test that adds layers at every level, in any
  order, to a pool history, and checks after each one that `n.own`,
  `n.xw` and the branch sums equal a full `OwnPool` re-sum. The S9-12
  verdicts and the credit-series vectors stay unchanged. Black reads it
  as a weight path (same weights, computed incrementally).

### P4 (note): close ORANGE-086 P1 to P4 now that the double hold is gone

CO-12b removed the pool-wide pending pool. The engine has no
`mempool.New`, and the per-credit sets (`mempool.Credits`) are the only
hold. `BenchmarkHandleTxParallel` is 0.71 of the milestone start.
ORANGE-086's prototypes (PR #773) were built on BLUE-094's double hold,
so Grey may close those four rows. ORANGE-086 P1's idea (check outside
`ctMu`, hold under it) may still apply to the credit path's own hold. If
Grey wants it kept, that is one row: "re-measure the per-credit hold on
the credit path".

## Tests

Measurements only. No code changed on this branch. The scratch benchmark
is in the harness folder.

## Harness

`/mnt/project-files/node-testing/orange-cs-r106/`:

- `run.sh`: C18.2 and adoption, bench-ab, S804, then plain times.
- `o92.sh` with `zz_orange092_test.go`: the one-thread grind rates.
- Outputs: `ab.txt`, `ab-recheck.txt`, `c18-*`, `o83-*`, `s804-*`,
  `t-*`, `test-times.txt`, `o92.txt`.

The base worktree is made at `/tmp/claude-0/o106/base`. The mount is
noexec, so run the scripts as `bash x.sh`.
