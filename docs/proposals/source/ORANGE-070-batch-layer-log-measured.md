# ORANGE-070: Step 5a measured; batchlayers.log fixes the batch-layer growth, and items routed through the batch versions cost about 1 µs more each

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `69ea367` (#543 batch versions file work, ORANGE-069, BLUE-064, RED-170, D271; #544 step 5a, D272), against `bf69e43` (before Round 14 Part A) |
| Area | `pkg/node`, `pkg/engine` |
| Effort | measurements and benchmarks; one benchmark fix; two small notes; no prototype needed |
| Decided by | Grey |

Credit-series Round 14, Part B. Grey's Part A merged #543, which carries
ORANGE-069 P1 and P2, BLUE-064 and RED-170 (D271). It also merged #544,
step 5a (D272):

- A series with batch versions keeps its pool items only in its
  `seriesver.Holder`.
- `AddCreditEntry`, `AddPoolPage` and `AddLayer` route by pool id and
  switch on the full weight.
- Batch layers are appended to `batchlayers.log`, which is written again
  once more than half of it is dead (ORANGE-069 P3).

The UNREVIEWED rows ask Orange for the append and compaction cost at 10^5
to 10^6 layers (#544) and the start cost with many void batches (#543).
Both are below, with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **The batch-layer growth is fixed.** A batch layer is now one record
  appended to batchlayers.log, 82 bytes against about 146 in
  versions.json. Writing versions.json no longer depends on the layers:
  6.5 µs with 1,000 to 100,000 kept, where Round 13 measured 3.5 ms to
  0.26 s. Counting a layer through the node, append included, takes
  3.1 µs, flat from 1,000 to 100,000. Layers taken while versions.json is
  written wait 1 to 6 ms at worst, with one wait of 38 ms in six runs.
- **What remains grows with the layers kept: the start.** Each record is
  counted again on start, as D270 asks: 0.20 s at 100,000 layers and
  2.0 s at 1,000,000, about 2 µs a layer. Most of it is the tally's
  seen-set and `batchver`'s weight updates. Layers on the selected chain
  stay live forever, so this grows with the network's batch layer rate
  and is never compacted away. See P1.
- **Compaction is cheap per dead record.** A start whose log holds
  1,000,000 live and 1,000,001 dead records takes 2.3 s, against 2.0 s
  with only the live ones. The rewrite itself is a few tenths of a
  second. Each rewrite needs more dead records than live ones before the
  next, so a flood of dead records costs O(1) each. The rewrite holds the
  log's lock, so a batch layer waits for it, and it runs inside
  `TakeRival` when a Prune drops versions (about 0.3 to 0.5 s at
  1,000,000 live). It builds every record in memory first: 1.3 GB of
  allocations in that run. See P2.
- **Routing pool items through the batch versions costs about 1.2 µs an
  item.** A pool entry layer through `node.AddLayer` takes 3.1 µs, against
  1.9 µs straight into the version's creditpool, as a second copy of the
  pools took them before D272. The difference is the version weighed
  again (`reweigh`) on each counted layer, and holding a rival changes
  nothing. That is small beside a real layer's check. An implied series,
  like the default, has no `Holder` and goes to its creditpool as before.
- **A switch and a start with void batches cost as in Round 13.** A
  switch of 1,000 batches with every batch moved out takes 0.61 to
  0.74 s, against 0.58 s in Round 13. D271's check that each void batch
  is held off the running chain adds a walk of the running chain, and
  setting stores aside now loops over the stores the directory holds.
  With one batch moved out it takes 0.20 to 0.23 s.
- **One of main's benchmarks crashed.** `BenchmarkBatchLayers` read the
  size of versions.json, which a node with no rivals no longer writes.
  The panic stopped the rest of `pkg/node`'s benchmarks. Fixed on this
  branch.
- **Nothing else moved because of Part A, and the network did not get
  slower.** All cluster runs agreed. The 64-node simulation took 22.1 to
  22.8 s on both sides, with the same payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `bf69e43`. The runs alternated base
and main, 3 runs each, and medians are given. No prototype this round.

### Batch layers (O3.4, O4.1)

`BenchmarkBatchLayerLog`, new in `pkg/node/orange070_bench_test.go`,
keeps m batch layers on the newest batch of a 100-batch explicit chain.
The example series has no minimum strength, so every nonce is a layer.
It times `Open` and `Close` (the log counted again), and the same start
with m + 1 dead records appended, which rewrites the log.
`BenchmarkBatchLayers` and `BenchmarkLayerWhileWriting` are ORANGE-069's.
The base has neither file, so the Round 13 column is that round's main.

| Benchmark | Round 13 main | Main |
| --- | ---: | ---: |
| Write versions.json, 1,000 / 10,000 / 100,000 layers | 3.5 / 26 / 256 ms | 6.0 / 6.3 / 6.3 µs |
| Count a batch layer (node), 1,000 to 100,000 kept | 3.0 to 3.3 µs | 3.1 to 3.3 µs |
| Start, 1,000 / 10,000 / 100,000 layers | 13 / 32 / 254 ms | 13 / 28 / 205 ms |
| Start, 1,000,000 layers | 1.5 to 2.0 s (JSON) | 2.0 s |
| Start, 100,000 / 1,000,000 live with as many dead (rewrite) | – | 0.26 / 2.3 s |
| File per layer | about 146 bytes | 82 bytes |
| Worst wait of a layer while versions.json is written, 100,000 kept | 0.15 to 0.37 ms (ORANGE-069 prototype) | 3.6 to 38 ms |

- **Where the start goes.** In a profile at 1,000,000 layers:
  - `Holder.AddBatchLayer` is most of it.
  - Within that, `tally.Add` is about half, most of it the seen-set map
    and its growth.
  - `batchver`'s weight updates allocate a big integer or two per layer.
  - Reading and decoding the log is small.
- **The append.** `keepBatchLayer` writes each record with one `write`
  call (the log flushes after each record) and no fsync, about 0.7 µs.
- **The worst waits.** On main, `LayerWhileWriting` still writes
  versions.json all the time, but each write now has no layers in it, so
  waits come from the scheduler and the collector. One run had a 38 ms
  wait.

### Pool items through the batch versions

`BenchmarkPoolLayerRouted` counts pool entry layers on one pool entry of
the running chain's batch 1. Each goes through `node.AddLayer`
(`Engine.AddLayer`, then the `Holder`, routed by pool id and weighed
again) or straight into that version's creditpool.

| Benchmark | node.AddLayer | creditpool directly |
| --- | ---: | ---: |
| No rival held | 3.07 µs | 1.88 µs |
| A rival of the newest batch held | 3.20 µs | 1.83 µs |

### Switch and start with void batches (#543)

| Benchmark | Round 13 prototype | Main |
| --- | ---: | ---: |
| Switch, 100 batches, 1 / 100 moved out | 24 / 44 ms | 27 / 50 ms |
| Switch, 1,000 batches, 1 / 1,000 moved out | 189 / 579 ms | 212 / 703 ms |

Main reads 10 to 20% slower than Round 13's prototype. Part of that is
D271's walk of the running chain (`s.Releases()`, a copy, and a batch id
for each release), and part is this round's machine, which read the
other node benchmarks about as much slower. The cost is linear in the
batches moved out.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Beyond their spread,
these read 10 to 14% apart either way: BLAKE3 grinder, ChainStep,
CheckOnMany, Decode, From, SetPoolsSelected and TallyAddParallel. Part A
changes none of their code.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.
Seeds 5 and 6 were run after seeds 1 to 4 read slower on main.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `bf69e43` | 1, 2, 2, 2, 32, 52 | 0 | 8 |
| Main `69ea367` | 2, 6, 11, 13, 57, 64 | 7 | 7 |

Every run agreed and none hung. The slow runs fell on different seeds on
each side (main's on seeds 3 and 4, the base's on 5 and 6). The default
series is implied, so its pools go to its creditpool as before D272.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 22.1 and 22.3 s on the base, and 22.1 and 22.8 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Keep the start's layer count in view (note)

batchlayers.log makes a layer cost what it adds, except at start, where
every layer on the selected chain is counted again: 2 µs a layer. A node
holding 10^7 batch layers would take about 20 s to start. If the network
produces that many, two cheaper starts are possible:

- Count each target's layers into the tally in one step. The seen-set
  still takes each layer's hash, but `batchver`'s weight is set once per
  batch rather than once per layer.
- Size the seen-set from the log's record count before reading it.

Neither changes what is counted. Not consensus.

### P2. Stream the rewrite (small, not built)

`compactBatchLayersLocked` builds every live record before calling
`Rewrite`. `store.Log.RewriteFunc` takes them one at a time, which would
keep the rewrite from holding a second copy of every layer (about 1.3 GB
allocated in the 1,000,000 run). Not consensus.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `seriesver`, `engine`, `store`, `creditpool`, `rpc`, `sim` and
`cli`. This branch changes only benchmarks.

## Harness

`/mnt/project-files/node-testing/orange-cs-r14/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base and
main, with two more runs of main's `pkg/node` benchmarks, `n-head-*`).
