# ORANGE-062: Step 4c-1 measured; taking in a deep rival was quadratic, and every layer walked the whole history (both fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `e62d677` (D247, D248 step 4c-1), against `838fd0f` (before Round 6 Part A) |
| Area | `pkg/poolhist` |
| Effort | one fix in three parts prototyped on this branch, with benchmarks and a random test; two notes for step 4c-2 |
| Decided by | Grey |

Credit-series Round 6, Part B. Grey's Part A merged ORANGE-061 P1, P3
and P4, and P2 in BLUE-056's form (#495, D247). It also merged step 4c-1
(#496, D248): `pkg/poolhist`, the pool histories of one pool. It keeps
the head table at the selected tip with undo records, a kept own(p) per
pool entry, selection by strictly more weight after the fork, switching,
and holder counts. The engine does not use it until step 4c-2. These
checks follow [orange-to-check.md](../credit-series/orange-to-check.md)
(O3.2, O3.4, O4.1, O14.1).

## Summary

- **Taking in a rival history is quadratic in how far back it forks.**
  `Add` checks a pool entry off the selected history by rolling the head
  table back from the selected tip to the fork, forward along the
  rival, checking, and then all the way back to the tip. A rival
  delivered one pool entry at a time pays that walk for every entry.
  - A rival forking 10 back costs 0.23 ms per pool entry, 100 back
    1.9 ms, and 1,000 back 13.4 ms.
  - So a rival of 1,000 pool entries takes about 13 s to take in, and
    one of 10,000 would take over 20 minutes, with the engine lock held.
  - There is no depth limit, so such a rival must be taken in at a fair
    cost.
- **Every layer walks the whole history.** After a layer, the caller
  runs `Touch` and then `Reselect`. `Reselect` visits every pool entry
  held and sums own(p) from each leaf back to its fork. A layer costs
  1.7 µs at a height of 100, 11.6 µs at 1,000 and 160 µs at 10,000, and
  it keeps growing with the history.
- **Asking a history's weight walks it too.** `Weight` sums own(p) from
  the root every time: 0.2 ms at a height of 10,000.
- **The prototype makes all three flat:**
  - Rival pool entries cost 19 to 27 µs each at any depth.
  - A layer costs 0.8 to 0.9 µs at any height.
  - `Weight` costs 1 ns.
  - A new random test checks, after every step of 8 random fork-and-
    switch runs (27 switches), that the running weight, the selected
    history and the head table all match what is worked out from
    scratch. It passes on main and on the prototype, and the existing
    tests still pass.
- **Part A's merges hold up.** Routing costs 81 to 93 ns at any number
  of series. own(p) is 61% faster and adding layers from 4 cores is 34%
  faster. Nothing else moved by more than its spread.
- **The network did not get slower.** All 12 churn cluster runs agreed
  and none hung. The 64-node simulation took 17 to 19 s on both sides,
  with the same payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `838fd0f`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Pool histories (O3.2, O3.4, O4.1)

Step 4c-1 added no benchmarks, so this branch adds them in
`pkg/poolhist/bench_test.go`. Each pool entry includes one credit entry
for each of the pool's 4 credits (the example series).

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| PoolExtend (a pool entry on the selected tip) | 12.6 µs, 105 allocs | 12.5 µs, 105 allocs |
| PoolRival, forking 10 back (per pool entry) | 227 µs, 2,598 allocs | 19.2 µs, 188 allocs |
| PoolRival, forking 100 back | 1.94 ms, 24,893 allocs | 19.9 µs, 189 allocs |
| PoolRival, forking 1,000 back | 13.4 ms, 173,872 allocs | 26.5 µs, 184 allocs |
| PoolLayer, height 100 (Add, Touch, Reselect) | 1.67 µs | 0.88 µs |
| PoolLayer, height 1,000 | 11.6 µs | 0.85 µs |
| PoolLayer, height 10,000 | 160 µs | 0.83 µs |
| PoolWeight, height 100 / 1,000 / 10,000 | 1.3 / 12.2 / 204 µs | 1 ns |

PoolRival builds a history of 1,000 and then adds a rival that forks
the given depth back, one pool entry at a time, as a chase delivers it.

- **Where the rival's time goes.** In each `Add`, `at` rolls the table
  back over every pool entry from the tip to the fork, applies the
  rival, checks, reverts the rival and applies every selected pool entry
  again. Each apply is a full `poolentry.Check`, which hashes every
  credit entry included and sets its head in the head tree. The tip's
  side of the walk is the same for every rival entry, and it is thrown
  away each time.
- **Where a layer's time goes.** `Reselect` loops over every held pool
  entry to find the leaves, and for each one sums the weight on both
  sides of its fork. With no rival held there is one leaf, the tip, and
  the loop still visits every pool entry.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Only those that moved
by more than both 10% and their own spread are listed. Every change is
from Part A's merges of ORANGE-061 and BLUE-056.

| Benchmark | Base | Main | Change |
| --- | ---: | ---: | ---: |
| KeyOfManySeries, 16 / 256 series | 363 ns / 3.8 µs | 85 / 81 ns | −77% / −98% |
| OwnPool, 32 credit entries of 1 tid | 7.8 µs | 3.1 µs | −61% |
| History, 10 / 100 / 1,000 pool entries | 0.09 / 1.4 / 20.4 ms | 0.04 / 0.47 / 11.2 ms | −45 to −65% |
| TallyAdd, 1 core / 4 cores | 973 ns / 1.6 µs | 824 ns / 1.0 µs | −15% / −34% |
| OwnCredit, 1 tid | 197 ns | 165 ns | −16% |

HandleTxParallel, CheckOnMany, Extend and Switch stayed within their
spread. The prototype changes only `pkg/poolhist`. Against main, the
benchmarks outside it moved only within the noise of a shared machine.
A few grinders read 10 to 30% slower in the prototype's runs, but their
code is the same on both sides.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `838fd0f` | 2, 14, 60, 118, 120, 174 | 25 | 7 |
| Main `e62d677` | 1, 24, 62, 62, 62, 225 | 24 | 13 |

Every run agreed, and none hung (ORANGE-061 P4). Both sides show the
usual steps near 60 and 120 s. Seed 3 took 225 s on main and seed 4
took 174 s on the base, which is within the spread of earlier rounds.
The node does not use `pkg/poolhist` yet, so these runs check only
Part A's merges.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 19.3 and 18.0 s on the base, and 18.3 and 17.0 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Move the head table only when asked (prototyped here)

The `Pool` keeps `cur`, the pool entry the head table stands after, in
place of always standing at the tip. `moveTo(target)` rolls back from
`cur` to the fork with `target` and applies forward. Undo records are
kept for the pool entries from the root to `cur`.

- `Add` moves the table to the new entry's parent, checks there, and
  leaves it after the new entry. So a rival delivered in order costs
  one check per entry, whatever its depth.
- `Heads()` moves the table back to the tip before returning it.
- A switch moves it to the new tip.
- `Prune` moves it to the tip first, so it never stands on a pool entry
  being dropped.

The checks are the same `poolentry.Check` on the same table, so
consensus is unchanged.

### P2. Keep the selected history's weight running (prototyped here)

`Weight` returns a total kept as the history grows. Extending the tip
adds own(p) of the new entry. A layer on a selected pool entry works out
its own(p) again at once and adds the difference. A switch marks the
total to be summed once more on the next ask. This is ORANGE-061 P6 for
the one total that is asked most often. Not consensus.

### P3. Reselect only after a layer off the selected history (prototyped here)

A layer on a selected pool entry adds the same weight to every history
that shares that entry. If the entry is after a rival's fork, it adds
weight to the selected history only. Either way, no rival can become
heavier after its fork. `Add` already weighs each new pool entry
against the selected history.

So `Touch` notes when a layer lands on a pool entry off the selected
history, and `Reselect` returns at once when none has. The rule is the
same: strictly heavier after the fork, ties keep the held history, no
depth limit.

`TestOrange062RunningWeightAndLazyTable` runs 8 seeds, each with 150
random steps of rivals and layers. After every step it checks four
things from scratch:

- The running weight equals the weight summed from the root.
- No held history is strictly heavier after its fork.
- The head table equals the one the selected history gives when built
  from the root.
- The test switches at least 10 times in all (27 in practice).

It passes against both main's `poolhist.go` and the prototype's. Not
consensus.

### P4. For step 4c-2: hand a rival's pool entries over together (not built)

With P1, the table moves only when the engine moves between histories.
If the engine asked `Heads()` between each pool entry of a deep rival
(for example, to check a pending credit entry), the table would cross
the fork both ways each time, and the walk would come back. The chase
already fetches a rival in pages, so 4c-2 should add a page's pool
entries one after another and look at `Heads()` after the page. Orange
will time it in Round 7.

### P5. Visit only leaves in Reselect (small, not built)

After a layer off the selected history, `Reselect` still visits every
held pool entry to find the leaves. A set of leaves, updated in
`insert` and `drop`, would make that loop as long as the number of held
histories. That is bounded by the `Prune` keep count, not by the height.
Not consensus.

## Tests

`go vet ./pkg/...` is clean. `go test -short` passes for `poolhist`,
`tally`, `weight`, `engine`, `history`, `node`, `p2p`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r6/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
