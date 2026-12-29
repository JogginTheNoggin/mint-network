# ORANGE-063: Step 4c-2a measured; moving a credit's state one entry walked back to the credit root (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `386e322` (D250 ORANGE-062 on BLUE-057, D251 step 4c-2a), against `e62d677` (before Round 7 Part A) |
| Area | `pkg/creditchain`, `pkg/poolhist` (port check) |
| Effort | one small fix prototyped on this branch, with benchmarks; two notes for step 4c-2b |
| Decided by | Grey |

Credit-series Round 7, Part B. Grey's Part A put ORANGE-062 P1 and P3
on top of BLUE-057 (#501, D250). It also merged step 4c-2a (#502, D251):
`pkg/creditchain`, the credit entries of one credit as a tree. Each
entry is checked in full against its credit's state after its previous
entry, and that state moves only when asked. The engine does not use
it until step 4c-2b. These checks follow
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **Each move of a credit's state walked back to the credit root.**
  `moveTo` finds the fork between where the state stands and where it
  is asked to go. `fork` worked out each node's depth by walking to the
  root, every time. Moving the state one entry back and forth (asking
  the view after a pending entry's previous, then at the head) cost
  1.0 µs on a credit of 100 entries, 18 µs at 1,000 and 186 µs at
  10,000. A busy credit pays once per transaction it holds, so the cost
  grows with the credit's whole past.
- **The prototype keeps each entry's height, as `poolhist` does.** A
  fork then walks only the entries between the two. The same back and
  forth costs 0.32 to 0.38 µs at any length. The tests pass.
- **ORANGE-062 on BLUE-057 holds up.** A rival pool entry costs 19 to
  21 µs at any fork depth, and a layer 1.3 µs at any height. `Weight`
  takes 106 to 157 ns, against 1 ns in ORANGE-062's prototype, because
  it reads BLUE-057's branch sums. That is small and flat.
- **Nothing else moved.** Across all benchmarks, no change between the
  base and main went beyond its spread. Part A changed only libraries
  the node does not call yet.
- **The network did not get slower.** All 12 churn cluster runs agreed,
  and the 64-node simulation took 21 s on both sides with the same
  payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `e62d677`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Credit chains (O3.4, O4.1)

Step 4c-2a added no benchmarks, so this branch adds them in
`pkg/creditchain/bench_test.go`. Each credit entry holds one payment of
the previous entry's portion.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| ChainStep, length 100 (one entry back and forth) | 1.0 µs | 0.37 µs |
| ChainStep, length 1,000 | 18.0 µs | 0.38 µs |
| ChainStep, length 10,000 | 186 µs | 0.32 µs |
| ChainAdd (extend the tip) | 9.4 µs | 5.3 µs |
| ChainRival, forking 10 / 100 / 1,000 back (per entry) | 15.7 / 13.7 / 9.9 µs | 5.8 / 4.5 / 5.5 µs |

- **ChainStep** is the fix. `depth` walked every entry from each end
  back to the root; with heights kept, a fork one entry away is found
  in one step.
- **ChainAdd and ChainRival** also read faster in the prototype's runs,
  but neither calls `fork` once the state stands where the next entry
  goes. The difference likely comes from the order of the runs and the
  signature cache, so it is not claimed. Both are flat in depth on
  main too: a rival sent in order is checked from its own last entry
  (D251).
- **What an Add costs.** In a profile of ChainAdd, `credit.Check` is
  44% and hashing about a quarter. The benchmark adds the same entries
  again for each new chain, so witnesses come from the policy cache
  (`CheckCached`). An entry seen for the first time also pays its
  signature checks.

### Pool histories after the port (D250)

| Benchmark | ORANGE-062 prototype | Main |
| --- | ---: | ---: |
| PoolRival, forking 10 / 100 / 1,000 back | 19.2 / 19.9 / 26.5 µs | 19.1 / 19.8 / 21.0 µs |
| PoolLayer, height 100 / 1,000 / 10,000 | 0.88 / 0.85 / 0.83 µs | 1.33 / 1.29 / 1.28 µs |
| PoolWeight, height 100 / 1,000 / 10,000 | 1 ns | 106 / 157 / 127 ns |
| PoolExtend | 12.5 µs | 13.4 µs |

All flat in depth and height. A layer and `Weight` cost a little more
through the branch sums, which also serve `Prune` and `Reselect`.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, none moved by more than both 10% and its own spread.
HandleTxParallel moved −8 to +6% (spread 6 to 14%), CheckOnMany 0%,
and Switch +2 to +6% (spread 10 to 13%). Between main and the
prototype, only the credit chain benchmarks moved beyond their spread,
apart from Open and SeriesID (12 to 13% faster), whose code is the same
on both sides.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `e62d677` | 0, 2, 24, 63, 122, 246 | 49 | 10 |
| Main `386e322` | 2, 13, 13, 57, 122, 123 | 15 | 9 |

Every run agreed and none hung. Both sides show the usual steps near
60 and 120 s. Base seed 4 took 246 s, which is within the spread of
earlier rounds. The node does not use the new packages yet.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 21.0 and 20.9 s on the base, and 21.3 and 21.5 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Keep each credit entry's height (prototyped here)

`creditchain` nodes keep `height`, the number of entries from the root
with this one included, set in `Add` from the parent's. `fork` reads the
heights instead of walking to the root to count them. The entries
applied and reverted are the same, so the state is the same. Not
consensus.

### P2. Hash a credit entry and its tids once in Add (small, not built)

`Chain.Add` hashes the entry (`e.Hash`) and each transaction's tid
itself, and `credit.Check` then hashes both again (`CheckForm`). If
`credit.Check` returned the items it builds, `Add` could keep them. In
the profile, hashing is about a quarter of an Add whose witnesses are
cached. Not consensus.

### P3. For step 4c-2b: ask a chain's view in runs (not built)

Like the head table (ORANGE-062 P4), a chain's state crosses the fork
both ways each time the engine moves between two branches. With P1 a
move costs only the entries between the two. Still, checking a page of
pending transactions against one branch should ask that branch's view
once for the page, not once per transaction between adds on another
branch. Orange will time the engine's use in the next round.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for
`creditchain`, `poolhist`, `tally`, `engine`, `node`, `p2p`, `sim` and
`cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r7/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
