# ORANGE-061: Step 4b and the bounded routing measured; transactions are fast again, a stopping node could hang (fixed here), and a pool history's weight must not be walked

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `838fd0f` (D244 bounded routing, D245 step 4b), against `01733ea` (step 4a, before both) |
| Area | `pkg/engine` (`route`), `pkg/tally`, `pkg/weight` (`OfStrength`), `pkg/p2p` (stopping a host) |
| Effort | four small fixes prototyped on this branch, with benchmarks and a test; notes for step 4c and the cluster harness |
| Decided by | Grey |

Credit-series Round 5, Part B. Grey's Part A merged ORANGE-060 with
BLUE-055 (#489, D244): the pool id cache and the pool-to-series index,
both emptied at 65,536 pools, with pool ids worked out outside the
engine lock. It also merged step 4b (#490, D245): `pkg/tally`, which
counts own(m), own(p) and a pool history's weight from running sums per
(level, target). The engine does not use the tally until step 4c. These
checks follow [orange-to-check.md](../credit-series/orange-to-check.md)
(O3.2, O3.4, O9.1, O14.1).

## Summary

- **Taking in transactions is fast again.** Against step 4a,
  HandleTxParallel is 20 to 34% faster, CheckOnMany 39% faster and
  Check again 57% faster. That undoes most of what step 4a cost
  (ORANGE-060).
- **Routing still grows with the number of series, but much more
  slowly.** `route` copies every followed series into a new slice under
  the engine lock on every call, even when the index already knows the
  answer. A route costs 117 ns with 1 series, 399 ns with 16 and 3.5 µs
  with 256 (it was 1.4 µs, 15 µs and 250 µs before D244). The prototype
  lists the series only on a miss: 77 to 86 ns at any number of series.
- **The tally is cheap to add to and to ask about one entry.** Adding a
  layer costs about 1 µs, and the tally keeps about 70 bytes per layer.
  own(m) costs 0.2 µs for 1 transaction and 10.5 µs for 256 (about 40 ns
  per tid). own(p) of 32 credit entries costs 7.5 µs and allocates 165
  times. The prototype adds into one sum under one lock: 3.3 µs and 3
  allocations.
- **A pool history's weight is a walk.** `Tally.History` adds up own(p)
  of every pool entry each time it is asked. That is 1.4 ms for 100 pool
  entries and 22 ms for 1,000 (11.6 ms with the prototype), with the
  tally's lock held throughout, so no layer can be added meanwhile.
  Today's history keeps its total in a tree and reads it at once. **Step
  4c must keep a running weight per pool history**, adding each own(p)
  once and each layer's weight when it arrives, and must not call
  `History` to select.
- **A node that is stopping could wait forever.** One churn cluster run
  never ended: a node told to stop at 17:10 was still running 90
  minutes later. A host closes every peer it holds once when it stops,
  but a handshake that ends just after that still added its peer, and
  nothing closed it. The node then waited for that peer forever. A new
  test holds a handshake until the host has begun to stop, and fails
  without the fix. The fix refuses a new peer once the host is
  stopping. The run used the base build, but `pkg/p2p` is the same on
  main, so main has the same flaw.
- **The network did not get slower.** All 12 churn cluster runs that
  finished agreed, and the 64-node simulation took 19 to 20 s on both
  sides with the same payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `01733ea`. The runs alternated base,
main and the prototype.

### Benchmarks (O14.1)

All benchmarks, 3 interleaved runs on each side. Medians are given.
This table lists those that moved by more than both 10% and their own
spread, plus the paths Part A touched. Nothing got slower.

| Benchmark | Base | Main | Change | Prototype |
| --- | ---: | ---: | ---: | ---: |
| HandleTxParallel | 47.9 µs | 38.2 µs | −20% (spread 22%) | 32.2 µs |
| HandleTxParallel, 1 peer, no sync | 64.8 µs | 42.7 µs | −34% (spread 8%) | 39.1 µs |
| HandleTxParallel, 16 peers, sync | 71.4 µs | 51.9 µs | −27% (spread 27%) | 60.2 µs |
| CheckOnMany | 23.9 ms | 14.6 ms | −39% (spread 29%) | 12.9 ms |
| Check, again | 2.5 µs | 1.1 µs | −57% | 1.1 µs |
| Extend | 78.4 µs | 66.8 µs | −15% (spread 18%) | 69.1 µs |
| Switch, depth 1 / 10 / 100 | 7.9 / 32.6 / 247 µs | 7.2 / 29.7 / 233 µs | −6 to −9% | 6.9 / 28.4 / 210 µs |

The 16-peer HandleTxParallel figure for the prototype sits inside that
benchmark's 27% spread.

### Routing with many series (O9.1)

`BenchmarkKeyOfManySeries` (from ORANGE-060) routes one claim when the
node follows n series. The index hits every time after the first.

| Series followed | Base (step 4a) | Main (D244) | Prototype |
| ---: | ---: | ---: | ---: |
| 1 | 1.4 µs, 12 allocs | 117 ns, 0 allocs | 77 ns, 0 allocs |
| 16 | 14.9 µs, 124 allocs | 399 ns, 1 alloc (128 B) | 84 ns, 0 allocs |
| 256 | 250 µs, 1,887 allocs | 3.5 µs, 1 alloc (2.3 KB) | 86 ns, 0 allocs |

On main, the 3.5 µs at 256 series is spent listing the series, with the
engine lock held. Every other engine call waits behind it, so a node
that follows many series can still take far fewer transactions a second
than it could.

### The tally (O3.2, O3.4)

Step 4b added no benchmarks, so this branch adds them in
`pkg/tally/bench_test.go`. Each credit entry and each tid carries two
layers. Medians of 3 runs.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| TallyAdd (a new layer) | 970 ns, 7 allocs, 70 B kept per layer | 874 ns, 5 allocs |
| TallyAdd from 4 cores | 1.6 µs | 1.5 µs |
| OwnCredit, 1 / 16 / 256 tids | 0.20 / 0.81 / 10.5 µs, 5 allocs | 0.15 / 0.76 / 10.0 µs, 3 allocs |
| OwnPool, 32 credit entries of 1 tid | 7.5 µs, 165 allocs | 3.3 µs, 3 allocs |
| OwnPool, 32 credit entries of 16 tids | 32.1 µs, 165 allocs | 23.9 µs, 3 allocs |
| History, 10 pool entries | 88 µs, 1,653 allocs | 35 µs, 3 allocs |
| History, 100 pool entries | 1.4 ms, 16,503 allocs | 0.44 ms, 3 allocs |
| History, 1,000 pool entries | 22.5 ms, 165,003 allocs | 11.6 ms, 3 allocs |

- **Adding a layer.** About half the time is the two map lookups (the
  set of layer hashes seen and the sum per target), and a quarter is the
  layer's own hash. Adding from 4 cores is slower per layer than from
  one, since every add takes the same lock. At a few thousand layers a
  second this is far from a limit.
- **Memory.** The tally keeps every layer hash it has counted, about
  70 bytes each, and never lets one go. A million layers is about
  70 MB. That is the same order as the layers themselves, so it is fine
  until pruning (step 6) needs a way to drop the layers of pruned
  entries.
- **History.** Each pool entry of 32 credit entries of one transaction
  needs 65 lookups, so the walk grows with every transaction in the
  history. At 1,000 pool entries that is 65,000 lookups for one answer.

### The bounded caches (D244)

The default series has 32,768 pools, so neither cache is ever emptied
there. A series of more than 65,536 pools whose transactions spread
over all of them empties each cache once per 65,536 new pools, and pays
2 µs per pool id after each emptying. That is still far below the cost
before ORANGE-060, so nothing is proposed. Both counts can run a little
high when two goroutines work out the same pool at once, which only
makes an emptying come slightly early.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `01733ea` | 8, 60, 60, 61, 63, 116 | 13 | 5 |
| Main `838fd0f` | 5, 60, 61, 68, 120, 122 | 14 | 14 |

Every run that finished agreed, and both sides show the usual steps
near 60 and 120 s, one or more weight checks apart. The spread between
seeds is as wide as in earlier rounds, so the two sides do not differ.

The first try of base seed 4 never ended (see P5). It was stopped after
90 minutes and run again with a 15-minute limit on each run.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 20.1 and 20.3 s on the base, and 19.4 and 19.3 s on main. Both
sides sent and settled the same payments (197/195, 196/195 and 199/196),
with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. List the series only on a routing miss (prototyped here)

`Engine.route` reads the index and checks that its series is still
followed under the lock, then runs `CheckCredit` without it. Only when
that misses does it take the lock again to list the series. The checks
are the same as on main, in the same order, so a credit of another
batch version or of a series no longer followed is refused or rerouted
as before. Not consensus.

### P2. One running sum for own(p) and a history (prototyped here)

`OwnCredit`, `OwnPool` and `History` add into one `weight.Sum` under
one hold of the lock, instead of making a weight per credit entry and
adding it in. The weights added and their order are the same; the
tally's tests and vectors pass. Not consensus.

### P3. Share the weights of strengths 0 to 256 (prototyped here)

`weight.OfStrength` makes 2^0 to 2^256 once and hands out the same
value each time, since a `Weight` is never changed. It is called for
entry hashes and layers in the history, the tally, the chase and the
engine, and
each call allocated two big numbers. Not consensus.

### P4. Refuse new peers once a host is stopping (prototyped here)

`Host.Run`, once its context is done, closes the listener and every
peer under `h.mu`, then waits for all its goroutines. `handshake` adds a
peer under the same lock, but did not check whether the host had begun
to stop. A handshake already in flight (from a dial loop or an accepted
connection) that finished after the closing step added a peer that
nothing closed, and its read loop kept `Run` waiting while the other
side stayed up.

In the cluster run, node 5 logged its two peers closing with "shutting
down" and then, after them, "connected peer=8ecba8dd outbound=true".
The harness's `stop` waits for the node, so the kill loop and the whole
run waited too.

The prototype checks `h.ctx.Err()` under `h.mu` before adding a peer,
and refuses it with "shutting down". Since the closing step runs under
the same lock after the context is done, every peer is either closed by
it or refused. `TestOrange061HandshakeDuringStop` holds a handshake
(through a hook for tests only) until the host has closed its listener,
then lets it finish. Without the fix the host does not stop within
10 s; with it, it stops at once. `go test -short` passes for `p2p`,
`cli`, `sim` and the other packages listed below. Not consensus.

### P5. A deadline for the cluster harness (not built)

`poon sim cluster` waits for a stopped node without a limit, so any
node that fails to stop holds the run forever, and `-for` and `-settle`
do not bound it. A limit on `stop` (for example 30 s, as `start`
already has), noted in the report as a node that did not stop, would
turn a hang like this into a finding instead of a stuck run. Test
harness only.

### P6. Keep a running weight per pool history in step 4c (not built)

Selection must not call `Tally.History`, which walks every transaction
in the history with the lock held. Step 4c should keep each pool
history's weight as a running sum: add own(p) when a pool entry joins
the history (or subtract it when one leaves, on a switch), and add each
new layer's weight to every history that holds its target, at the time
the layer is taken in. That is what today's weight tree does for
entries and layers (ORANGE-058 P1), and it keeps a layer's cost the
same however long the history is. The tally then answers "how much does
this target hold", and the engine answers "which histories hold it".
`BenchmarkHistory` and the new `BenchmarkSwitch` should show this:
asking a history's weight should not grow with the history. Orange will
time it in Round 6.

### P7. Let the tally drop layers (step 6, not built)

The set of counted layer hashes and the sums per target only grow.
When pruning arrives, the tally needs a way to drop the sums of pruned
targets and the hashes of their layers. Until then, about 70 bytes per
layer is a fair price.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `p2p`,
`tally`, `weight`, `engine`, `history`, `node`, `series`, `vectors`,
`cli`, `sim`, `state`, `rpc` and `wallet`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r5/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (base,
main and prototype) and the logs of the run that hung.
