# ORANGE-071: Step 5b measured; pool item logs grow linearly and cost about 2.8 s per million items on start, and the window between a switch and its reload redid the switch work on every item (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `69daa27` (#549 round 14 fixes, D273; #550 step 5b, D274), against `69ea367` (before Round 15 Part A) |
| Area | `pkg/node`, `pkg/seriesver` |
| Effort | one small fix prototyped on this branch, with benchmarks; two notes for Grey |
| Decided by | Grey |

Credit-series Round 15, Part B. Grey's Part A merged #549 (BLUE-065,
RED-171, RED-172, D273): rivals are the versions off the running chain,
and a background worker indexes every held version's pool ids. It also
merged #550, step 5b (D274):

- Each batch version's pool items are kept in `versions/SERIES/BATCH.log`
  and taken in again on start, before the versions select.
- The logs sync before a switch writes node.json.
- A switch acts on `Holder.Tip` alone (C14).
- The batch layer compaction is streamed (ORANGE-070 P2).

The UNREVIEWED rows ask Orange for each version log's growth and its
replay cost on start (#550), and for the indexing cost of a wide running
batch (#549). Grey wants the growth measured before compacting the logs.
All of it is below, with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **The pool item logs grow linearly, and the start replays all of
  them.**
  - A pool entry layer takes 82 bytes in its version's log, and an empty
    credit entry 93 bytes. A credit entry with transactions is larger by
    its transactions.
  - Taking an item in costs 4.4 to 4.6 µs through the node, against 3.1 µs
    in Round 14. The difference is the log's append, one `write` call per
    item with no fsync.
  - On start each item is taken in again through the same checks: 2.7 to
    3.0 µs a pool entry layer (2.8 s at 1,000,000) and 2.6 to 3.0 µs an
    empty credit entry.
  - Nothing compacts the logs. The selected chain's versions are never
    pruned, so their logs, and the start, grow with every item the node
    ever takes. See P2.
- **Between a switch and its reload, every item redid the switch work.**
  Each batch layer, rival and pool item calls `switchVersions` again until
  the node reloads. Before finding the series already switching, each
  call did two things:
  - It rebuilt `TipOnLayers`, a batch version selection over every version
    and batch layer held, which `gen` makes stale on each new layer.
  - It synced the pool item logs.

  With 1,000 batch layers kept, a batch layer in that window took 5.7 ms;
  with 100,000, it took 0.25 s. The prototype returns first when the
  series is already switching: 3.6 to 3.9 µs at either size. After D274
  `TipOnLayers` only feeds a log line, so the window now does nothing
  more than before the switch.
- **Indexing a wide running batch is linear and bounded per step.** The
  worker works out a 65,536-pool batch in 0.15 s, 2.3 µs a pool, in 62
  steps of IndexPools pools. Each step holds the versions' lock for about
  2.5 ms. A 4,096-pool batch takes 5.4 ms.
- **The streamed compaction allocates less.** A start that rewrites
  1,000,000 live batch layers (with as many dead) allocates 1.11 GB,
  against 1.28 GB in Round 14. Its time is the same (2.4 to 2.7 s).
- **Each version that takes an item keeps a log open.** A node whose
  running chain has n batches with items holds n open files for them,
  beside the pool stores. `nodepolicy.CheckFileLimit` counts only the
  pool stores. See P3.
- **Nothing else moved because of Part A.** The benchmarks that read
  apart beyond their spread are in code Part A does not touch.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `69ea367`. Base and main alternated
over every package, 2 runs each. Main and the prototype alternated over
`pkg/node` and `pkg/seriesver`, 3 runs each. Medians are given.

### Pool item logs (O3.4, O4.1)

These benchmarks are new in `pkg/node/orange071_bench_test.go`.

- `BenchmarkPoolItemLog` holds m pool entry layers on one pool entry of
  the running chain's batch 1, each kept in that version's log. The
  example series has no minimum strength, so every nonce is a layer. It
  times `Open` and `Close` (the log taken in again), then one more layer.
- `BenchmarkPoolItemLogCredits` does the same for a chain of m empty
  credit entries on one credit.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| Take in a pool entry layer, 10,000 / 100,000 / 1,000,000 kept | 4.9 / 4.7 / 4.6 µs | 5.3 / 4.9 / 4.5 µs |
| Start, 10,000 pool entry layers | 43 ms | 44 ms |
| Start, 100,000 pool entry layers | 0.28 s | 0.30 s |
| Start, 1,000,000 pool entry layers | 2.8 s | 2.7 s |
| Start, 1,000 / 5,000 credit entries | 16 / 26 ms | 16 / 24 ms |
| Log per pool entry layer / per empty credit entry | 82 / 93 bytes | same |

- A start with no items takes about 13 ms here, so the replay is 2.7 to
  3.0 µs a layer and 2.6 to 3.0 µs an empty credit entry.
- In a check run, every item kept was taken in again on start, with none
  left out.
- **Where the start goes.** Each record is decoded and taken in through
  `Holder.AddLayer` or `AddCreditEntry`: routing by pool id, the
  creditpool's checks, and a reweigh of the version for each counted item.

### The switching window

`BenchmarkSwitchingWindow` keeps m batch layers on the running chain's
newest batch. It adds batch layers to a rival of that batch until the
node switches, then times one more batch layer on the rival before any
reload.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| Batch layer while switching, 1,000 kept | 5.7 ms | 3.9 µs |
| Batch layer while switching, 100,000 kept | 253 ms | 3.6 µs |

How long the window lasts depends on the caller. The p2p host reloads
on a switched rival, and the RPC returns `switched` to its client. Every
item that arrives meanwhile, from any peer, paid the cost on main.

### Wide batch indexing (#549)

`BenchmarkIndexWide`, in `pkg/seriesver/bench_test.go`, takes a chain
whose batch 1 holds w pools, then calls `IndexStep` with the running tip
until it reports nothing left.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| 4,096 pools | 5.5 ms | 5.4 ms |
| 65,536 pools (62 steps) | 152 ms | 145 ms |

`nextToIndex` loops over the versions with pools left to index, so each
step and each `Unknown` item costs that many versions. That count is
small unless many wide rivals are held.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- `Append/sync=false` read +26%, BuildTry with SHA3-256 +12 to 37%, and
  `Grind/sha512-256` +20%.
- ExtendLong, HandleTxParallel with 16 peers and Version at 10 batches
  read 11 to 13% faster.

Part A changes none of their code. Between main and the prototype, only
SwitchingWindow moved because of the change. BatchLayers/add and the
1,000,000-layer compaction read 15 to 16% apart in code that is the same
on both sides.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `69ea367` | 2, 6, 14, 30 | 0 | 3 |
| Main `69daa27` | 2, 2, 5, 26 | 0 | 4 |

Every run agreed and none hung. The one slow run on each side fell on a
different seed (the base's on seed 3, main's on seed 4), as in earlier
rounds. The default series is implied, so its pools go to its creditpool
and the version logs are not written in these runs.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 23.6 and 22.8 s on the base, and 22.0 and 23.4 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Return early from switchVersions while switching (prototyped here)

`switchVersions` asks `switching(id)` right after finding that the
versions select another chain. A series already switching returns at
once, before `TipOnLayers` and `syncPoolItems`.

- The series is still claimed under `versionsMu` as before, so two
  callers cannot both switch.
- What a call returns is unchanged: false, as it was at the later check.

The switch, rival and C13 tests pass, with `-race`. Not consensus.

### P2. Compact a version's pool item log (for Grey, not built)

A version's log keeps every item it took, including those its creditpool
later drops:

- pending entries evicted,
- rival histories in a pool that lost,
- credit entries a Prune let go.

The start takes them all in again, so it rebuilds the same pool state but
pays for every item ever kept. A log could be rewritten from what the
version's creditpool holds when more than half of its records are no
longer held, as batchlayers.log is. That bounds the start by the pool
state, not the history.

- **Cost:** with records at about 2.7 µs each, a node keeping 10^6 items
  across its versions starts about 2.8 s slower than with none.
- **Counting what is dead** needs the creditpool to report what it drops,
  which `Prune` already counts.

Not consensus.

### P3. Count the version logs in the file limit (small, not built)

Each version that took an item keeps its log open. `CheckFileLimit`
should count them with the pool stores. Otherwise a node running a long
chain of batches can reach its descriptor limit with no warning.

Alternatively, close a version's log when its version stops taking items
and open it again on the next append. Not consensus.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `seriesver`, `engine`, `store`, `creditpool`, `rpc`, `sim` and
`cli`. `go test -race -count 2 -run 'Heavier|Void|C13|C14|Blue065|Switch'
./pkg/node/` passes.

## Harness

`/mnt/project-files/node-testing/orange-cs-r15/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs: base
and main over all packages (`b-*`), main and the prototype over
`pkg/node` and `pkg/seriesver` (`n-*`).
