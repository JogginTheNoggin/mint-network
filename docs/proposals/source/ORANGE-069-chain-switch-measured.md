# ORANGE-069: Step 4d-3b-2 measured; the versions.json write held the lock every release takes, and the batch layers it keeps grow without end (lock and void fix here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `bf69e43` (#537 review merge with ORANGE-068; #538 step 4d-3b-2, D270), against `3b09c3a` (before Round 13 Part A) |
| Area | `pkg/node` |
| Effort | two small fixes prototyped on this branch, with benchmarks and a test; one proposal for Grey |
| Decided by | Grey |

Credit-series Round 13, Part B. Grey's Part A merged the review round
(#537), which includes ORANGE-068's timed write of versions.json. It
also merged step 4d-3b-2 (#538, D270): the node runs the chain its batch
versions select. A switch writes versions.json (the old chain's batches
marked void), then node.json, then reloads. The next start sets the void
pools' stores aside under `void/`. Batch layers are kept in versions.json,
and `POST /v1/series/batch-layer` counts one.

The UNREVIEWED row for #538 asks Orange for the switch and reopen cost.
That is below, with what the kept batch layers cost and the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **A switch costs one reload.** A node running 1,000 batches switches,
  writes both files, and reloads (Close and Open) in 0.19 s when one
  batch moves out. At 100 batches it is 25 ms. Most of it is the start:
  each release in node.json and each rival in versions.json is checked
  in full again (D266), signatures included.
- **Setting void pools aside read the directory once per pool.**
  `applyVoid` matched a file pattern for each pool of each batch moved
  out, and each match lists the whole series directory. When every one of
  1,000 batches moves out, the switch took 0.83 s. The prototype lists
  the directory once, and the same switch takes 0.58 s (−30%). A new test
  checks that the same files are set aside as before (`k.log`,
  `k.log.snap`, `k.log.snap.tmp`) and nothing that only begins like them.
  It passes on main's `applyVoid` too, and fails if the name check is
  loosened.
- **The versions.json write held the lock every release takes.** The
  timed write ran under `versionsMu`. `TakeReleaseContext` (through
  `switching`), `SaveReleases`, `TakeRival` and `AddBatchLayer` all take
  that lock, so each write stalled them for its whole length. With
  100,000 batch layers kept, each write takes 0.26 s; while writes ran,
  a batch layer waited up to 0.92 s, and 200 of them took 99 s.
  - The prototype writes under a lock of its own (`versionsFileMu`), and
    `versionsMu` only guards the marks, the timer and the series
    switching. The same 200 layers take 0.23 s, and the longest wait is
    0.15 to 3.7 ms. It passes with `-race`.
- **Batch layers are kept forever, and every write and start pays for all
  of them.** `Holder.layers` and versions.json keep each batch layer
  counted, until its version is pruned, which a version on the selected
  chain never is. A write encodes all of them, once a second while
  layers arrive, and a start checks each again.

  | Batch layers kept | File | Write | Start |
  | ---: | ---: | ---: | ---: |
  | 1,000 | 0.14 MB | 3.5 ms | 13 ms |
  | 10,000 | 1.4 MB | 26 ms | 32 ms |
  | 100,000 | 14.6 MB | 0.26 s | 0.25 s |
  | about 900,000 | 100 to 145 MB | 1.9 to 2.7 s | 1.5 to 2.0 s |

  At about a million, the write takes longer than its one-second delay,
  so a node getting layers writes all the time. See P3.
- **Counting a batch layer is cheap and flat:** 3 µs at 1,000 to 100,000
  kept.
- **Nothing else moved because of Part A.** The few benchmarks that read
  apart beyond their spread are in code Part A does not touch.
- **The network did not get slower.** All cluster runs agreed, and the
  64-node simulation took 21.0 to 21.9 s on both sides, with the same
  payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `3b09c3a`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Switch and reload (O3.4, O4.1)

Step 4d-3b-2 added no benchmarks, so this branch adds them in
`pkg/node/switch_bench_test.go`. In `BenchmarkSwitch`:

- A node runs an explicit chain of n batches of the open-chain example
  series, with an empty pool store per pool, and holds a rival chain.
- The rival forks at the newest batch (one batch moved out) or at batch 0
  (every batch moved out).
- One batch layer on the rival's tip makes the versions select it.
- The timer covers that layer's `AddBatchLayer` (both writes), `Close`
  and `Open`.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| Switch, 100 batches, 1 moved out | 25 ms | 24 ms |
| Switch, 100 batches, 100 moved out | 49 ms | 44 ms |
| Switch, 1,000 batches, 1 moved out | 194 ms | 189 ms |
| Switch, 1,000 batches, 1,000 moved out | 832 ms | 579 ms |

- **Where the time goes.** In a profile at 1,000 batches:
  - About half is `Open`. That covers `nodepolicy` building the series
    from node.json (every release checked), `loadVersions` checking every
    rival again (the old chain, now 1,000 rivals, each with its signature
    and `Extend`), and opening each pool store.
  - `applyVoid` was 17% of the run, 10 points of it in `filepath.Glob`.
    The rest is one `rename` per store, which the prototype keeps.
- **A switch on start opens twice.** When the versions select another
  chain on start, `configure` switches and `Open` opens again, so that
  start costs two of the above. That is once per switch.

### Batch layers and the write lock

`BenchmarkBatchLayers` keeps m batch layers on the newest batch of a
100-batch chain, then times `SaveVersions`, `Open` and `Close`, and
`AddBatchLayer`. The example series has no minimum layer strength, so
every nonce is a layer. `BenchmarkLayerWhileWriting` counts 200 layers,
1 ms apart, while another goroutine writes versions.json over and over,
and reports the longest wait (`-benchtime 1x`, two runs each).

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| 200 layers while writing, 10,000 kept | 11.4 to 11.7 s, worst 98 to 113 ms | 0.23 s, worst 0.31 to 3.7 ms |
| 200 layers while writing, 100,000 kept | 93 to 99 s, worst 921 to 929 ms | 0.23 s, worst 0.15 to 0.37 ms |

The probe writes all the time. With the one-second timer, main stalls
every release and layer for the length of one write each second: 26 ms
at 10,000 layers and 0.26 s at 100,000.

The last row of the layer table in the Summary comes from the first
interleaved runs. There, the add benchmark ran first and left about
800,000 to 1,000,000 layers behind for the write and the start; the file
size gives the count. The benchmark now adds last.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, beyond their spread: CheckAll, the head proof and head tree
benchmarks, and SetPoolsRival read 10 to 13% faster on main. Part A
changes none of their code. Between main and the prototype, Switch moved
because of the change (−30% when every batch moves out). PoolLayer and
PoolWeight read 14 to 22% apart, and the batchver Switch benchmarks 10 to
22%, in code that is the same on both sides.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 5, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `3b09c3a` | 1, 2, 2, 32, 63 | 2 | 5 |
| Main `bf69e43` | 1, 3, 3, 29, 31 | 0 | 5 |

Every run agreed and none hung. The default series is not an explicit
chain, so no cluster switched.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 21.1 and 21.9 s on the base, and 21.7 and 21.0 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Write versions.json under its own lock (prototyped here)

- `versionsFileMu` serialises the writes of versions.json:
  `SaveVersions`, the timed write, the switch's void entry, and the
  clearing of void entries on start.
- `versionsMu` keeps the marks, the timer, `versionsDone` and `switched`,
  and is never held across a write.
- The timed write takes the marked series under `versionsMu`, lets it go,
  and writes under `versionsFileMu`. A mark made during a write starts
  the next write, which writes what the versions hold then, so nothing is
  lost.
- Between the switch's two writes, a timed write keeps the void entries
  already in the file, as before.

`go test -race` passes for the switch, rival and ORANGE-068 tests, and
for the probe. Not consensus.

### P2. Read the series' pool directory once in applyVoid (prototyped here)

`applyVoid` lists `pools/SERIES/` once into a map from pool to its files,
`k.log` and `k.log.*`. Names that are not a pool number in canonical
form are left out, as the node's own scan of pool stores does. It then
looks each void pool up there instead of matching a pattern.
`TestOrange069VoidSetsAsideOnlyItsPools` covers it. Not consensus.

### P3. Keep batch layers in a file that grows by appending (for Grey, not built)

Each write of versions.json encodes every batch layer kept, and nothing
bounds them. Layers on batches of the selected chain must be kept, since
a rival that forks before them is weighed against them on a later start.
Two options:

- **An append-only layer file.** New layers are added to their own file
  (`batchlayers.log`), with the fsync on the same timer. versions.json
  keeps only rivals and void entries. The file is rewritten without the
  layers of pruned versions when more than half of it is dead, on start
  or after a Prune. A write then costs what arrived since the last one.
  A start still checks each layer (2.5 µs a layer).
- **Smaller entries.** Write layers grouped by target, so the batch id is
  written once. This cuts the file by about 3x but is still a full write.

The first changes the node's files, which White reviews. Either is not
consensus. Worth deciding before the batch layer rate on the network is
known.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `series`, `seriesver`, `batchver`, `creditpool`, `engine`, `rpc`,
`sim` and `cli`. `go test -race -count 3 -run
'Heavier|Void|Rival|Orange06' ./pkg/node/` passes.

## Harness

`/mnt/project-files/node-testing/orange-cs-r13/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
