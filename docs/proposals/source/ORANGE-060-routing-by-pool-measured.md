# ORANGE-060: Step 4a measured; routing by pool made transactions 28 to 43% slower, and a node that knows many series much slower (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `01733ea` (D241, step 4a), against `488a0ce` (#483, before step 4a) |
| Area | `pkg/series` (`PoolID`), `pkg/engine` (`seriesOf`, `KeyOf`) |
| Effort | two small fixes prototyped on this branch, with a benchmark; one note for step 4c |
| Decided by | Grey |

Credit-series Round 4, Part B. Step 4a (#484) makes a transaction name
its credit as credit_id = pool_id ∥ serial (G5.3, G6.1). A
transaction no longer names its series, so the engine finds it by
asking each known series whether its pool of that serial is the
transaction's pool (`seriesOf`). Entry checks now compare each
transaction's pool with `s.PoolID(pool)`. These checks follow
[orange-to-check.md](../credit-series/orange-to-check.md) (O4.4, O6.1,
O9.1).

## Summary

**Two costs came in with step 4a, and both are fixed on this branch.**

- **A pool id is worked out again on every use.** `Series.PoolID`
  hashes the batch id and then the pool id each time it is called:
  1.4 to 2.3 µs and 8 to 12 allocations in the default series. Step 4a
  calls it for every transaction routed (`KeyOf`, `WarmStored`) and for
  every transaction in an entry checked (`entry.CheckShape`). Taking in
  a transaction (HandleTxParallel) got 28 to 43% slower. Checking many
  entries (CheckOnMany) got 38% slower, and Extend 23% slower.
- **Routing grows with the number of series a node knows.**
  `seriesOf` asks every known series in turn. Each series that does not
  hold the credit also builds an error. With the engine lock held, a
  transaction's route cost 46 ns on the base. On main it costs 1.4 µs
  with 1 series, 16 µs with 16, and 260 µs with 256. A node that knows
  256 series could route fewer than 4,000 transactions a second, and
  every other engine call waits behind each one.
- **The prototype makes both cheap again.**
  - `PoolID` caches each pool's id once its batch exists here: 20 ns,
    no allocations.
  - The engine remembers which series a pool_id belongs to once it has
    routed one there: 76 ns at any number of series.
  - Together they bring HandleTxParallel back to base speed (35.7 µs
    against 33.7 µs on the base and 47.2 µs on main) and CheckOnMany to
    14.7 ms (base 16.6 ms, main 23.4 ms).
  - Tests pass in series, engine, node, p2p, wallet, rpc, sim, entry
    and tx.
- **The network did not get slower.** The quick 64-node simulation took
  20 to 21 s on both sides with the same payments and waits. All 6
  churn cluster runs on each side agreed.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `488a0ce`, and the runs alternated
base and main.

### Benchmarks (O14.1)

All benchmarks, 3 interleaved runs on each side. Medians are given.
This table lists those that moved by more than both 10% and their own
spread, plus the paths step 4a touched.

| Benchmark | Base | Main | Change |
| --- | ---: | ---: | ---: |
| HandleTxParallel | 33.7 µs | 48.0 µs | +43% (spread 8%) |
| HandleTxParallel, 1 peer, no sync | 42.9 µs | 61.2 µs | +43% |
| HandleTxParallel, 16 peers, sync | 59.6 µs | 76.4 µs | +28% (spread 6%) |
| CheckOnMany | 16.6 ms | 22.8 ms | +38% (spread 15%) |
| Check, again | 1.1 µs | 2.5 µs | +124% (spread 27%) |
| Extend | 68.7 µs | 84.5 µs | +23% (spread 12%) |
| ExtendLong, 10,000 | 65.7 µs | 79.9 µs | +22% (spread 10%) |
| CheckAll | 42.3 ms | 41.1 ms | −3% |

### Routing with many series (O9.1)

`BenchmarkKeyOfManySeries` (added on this branch) routes one claim when
the node knows and follows n copies of the example series that differ
only by alias.

| Series known | Base | Main | Prototype |
| ---: | ---: | ---: | ---: |
| 1 | 49 ns, 0 allocs | 1.4 µs, 12 allocs | 76 ns, 0 allocs |
| 16 | 47 ns | 15.8 µs, 124 allocs | 80 ns |
| 256 | 46 ns | 260 µs, 1,887 allocs | 78 ns |

On the base, the transaction named its series, so routing was one map
lookup.

### Pool id

| Call (default series) | Main | Prototype |
| --- | ---: | ---: |
| `PoolID`, the same pool | 2.3 µs, 12 allocs | 19 ns, 0 allocs |
| `PoolID`, pools spread across batches | 1.5 µs, 8 allocs | 24 ns |
| `CheckCredit` | 1.3 µs, 8 allocs | 23 ns |

### The prototype against main

3 interleaved runs each.

| Benchmark | Main | Prototype | |
| --- | ---: | ---: | ---: |
| HandleTxParallel | 47.2 µs, 111 allocs | 35.7 µs, 54 allocs | −24% |
| HandleTxParallel, 16 peers, sync | 77.6 µs | 59.6 µs | −23% |
| CheckOnMany | 23.4 ms, 94,751 allocs | 14.7 ms, 45,374 allocs | −37% |
| ExtendLong, 100 to 10,000 | 79 to 83 µs, 96 allocs | 70 to 74 µs, 72 allocs | −11% |

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `488a0ce` | 23, 81, 120, 180, 187, 217 | 43 | 16 |
| Main `01733ea` | 1, 2, 2, 63, 121, 122 | 24 | 7 |

Every run agreed. The spread between seeds is as wide as in earlier
rounds, so the shorter times on main are not evidence that step 4a
helped. One caveat: the first base run overlapped a 2-minute benchmark
of Orange's.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 20.5 and
20.3 s on the base, and 21.4 and 20.8 s on main. Both sides sent and
settled the same payments (197/195, 196/195 and 199/196), with mean
waits of 0.49 to 0.55 s.

## Proposals

### P1. Cache pool ids in the series (prototyped here)

`Series.PoolID` keeps each pool's id in a `sync.Map` on the batch state
once the batch that holds it exists here. A pool whose batch is not
here yet returns `hash.Zero` and is not cached, so it is worked out
again once the batch arrives. Batches only grow at a node today: the
first version seen is kept (D235, C1). **Step 4c, which lets a node
switch batch versions, must clear this cache for the pools of the
batch it switches.** Not consensus.

### P2. Remember each pool's series in the engine (prototyped here)

`Engine.seriesOf` looks the pool_id up in `byPool` first. On a hit it
still runs `CheckCredit` (now 23 ns), so a credit of another version
of the batch is refused as before. On a miss it asks every series, as
now, and remembers the one that holds the credit. Only pools of known
series with a batch present are ever added, so the map is bounded by
the pools the node takes transactions for. Pool ids of different series
never collide, since the series id is inside every batch id. Not
consensus.

### P3. Build errors only when they are returned (small, not built)

`seriesOf` builds an error from every series that does not hold the
credit, and then drops it. With P2 this happens only on a miss, but
`CheckCredit` could still return a plain sentinel when its caller only
needs to know which kind of failure it was. Not built.

## Harness

`/mnt/project-files/node-testing/orange-cs-r4/` holds the run script,
cluster summaries, simulation outputs, the benchmark outputs (base,
main and prototype) and the routing benchmark.
