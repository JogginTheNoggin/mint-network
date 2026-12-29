# ORANGE-065: Step 4d-1 measured; batch version selection cost rivals × batches, and a credit pool's pending shares made each height slower (both fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `586bde5` (#513 review merge, D255 and D256; #514 step 4d-1, D257), against `95ccde7` (before Round 9 Part A) |
| Area | `pkg/batchver`, `pkg/creditpool` |
| Effort | two small fixes prototyped on this branch, with benchmarks and random tests; one bench fix; one note for step 4d-2 |
| Decided by | Grey |

Credit-series Round 9, Part B. Grey's Part A merged the review round
(#513): BLUE-059's form checks, RED-162 and RED-163's pending shares
with eviction, and ORANGE-064 P1 (D255, D256). It also merged step 4d-1
(#514, D257): `pkg/batchver`, the versions of a series' batches as a
tree, weighed as batch layers plus their pools' selected histories and
selected by from(batch k) strictly after the fork.

The UNREVIEWED rows ask Orange for `Reselect` and `From` over many
versions and batches (#514) and for `Prune` across many pools against
ORANGE-064 (#513). Both are below, along with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **Each batch version change cost rivals × batches.** `SetPools` and
  `AddLayer` call `Reselect`, which summed every held chain from the
  series root, once per leaf. `From` did the same, and `Selected(k)`
  walked from the tip down to batch k.
  - With 1,024 batches and 256 rival versions, one `SetPools` on the
    selected tip took 2.2 ms, `From` of batch 0 2.1 ms, and
    `Selected(0)` 4.9 µs.
  - The engine calls `SetPools` whenever a pool's selected history
    gains weight (4d-3), so this is per pool entry taken in.
- **The prototype makes these flat or linear in one of the two.**
  - A weight gain on the selected chain cannot let a rival win, so
    `SetPools` and `AddLayer` skip `Reselect` then: 0.17 µs at any
    size.
  - Each rival is summed over its own branch only, and the selected
    chain's weight after every fork comes from one walk down from the
    tip. A `SetPools` on a rival takes 115 µs at 1,024 batches and 256
    rivals (was 2.1 ms).
  - `From` of a selected batch walks the selected chain only (no held
    chain is heavier after its fork): 11 µs at 1,024 batches, whatever
    the rivals (was 2.1 ms).
  - `Selected(k)` is one lookup: 2 to 3 ns (was 4.9 µs at 1,024).
  - A random test checks every step against a from-scratch reading of
    the held versions, and logs a digest of every outcome, switch and
    prune. The digests are the same on main's code and the prototype's.
- **Taking in a height got 30 to 47% slower since Round 8.** RED-163's
  shares made each new pending credit entry, once its credit's share
  (64) is full, scan the pool's whole pending set for one to let go.
  Included entries stay pending until the next Prune, so a busy credit
  fills its share between two Prunes.
  - The prototype keeps the pending entries that may be let go (those
    no pending entry builds on) in sets per credit, per previous entry
    and for the pool, and scans only the set it takes from.
  - A height of a rival page costs 57 to 64 µs, against 82 to 88 µs on
    main and 57 to 66 µs in Round 8. The evictions are the
    same as main's in a random test that fills every share.
- **Prune across many pools (#513) holds.** Prune over 1,024 followed
  pools, each holding a pending entry and unchanged since the last
  Prune, takes 13 to 16 µs on main, against 0.96 ms before Part A.
- **Nothing else moved.** Between the base and main, only one benchmark
  outside the new packages moved beyond its spread (OffChainBranch,
  −12%), in code Part A did not touch.
- **The network did not get slower.** All cluster runs agreed. Main's
  seed 6 took 351 s while benchmarks shared the machine; run again on
  a quiet machine, it took 107 and 140 s, and the base 180 and 242 s.
  The 64-node simulation took 24 s on both sides with the same payments
  and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `95ccde7`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Batch versions (O3.4, O4.1)

Step 4d-1 added no benchmarks, so this branch adds them in
`pkg/batchver/bench_test.go`. A selected chain of 32 or 1,024 batches
has pools of weight 2^20 each, and 0, 16 or 256 one-batch rival versions
of weight 2^10 are spread evenly along it, so none is selected.

| Benchmark (batches / rivals) | Main | Prototype |
| --- | ---: | ---: |
| SetPoolsSelected (the tip gains weight), 32 / 0 | 227 ns | 184 ns |
| SetPoolsSelected, 32 / 256 | 99.7 µs | 170 ns |
| SetPoolsSelected, 1,024 / 16 | 143 µs | 174 ns |
| SetPoolsSelected, 1,024 / 256 | 2.21 ms | 174 ns |
| SetPoolsRival (a rival's weight again), 32 / 256 | 105 µs | 40.2 µs |
| SetPoolsRival, 1,024 / 16 | 140 µs | 27.6 µs |
| SetPoolsRival, 1,024 / 256 | 2.11 ms | 115 µs |
| From (batch 0), 32 / 0 | 668 ns | 490 ns |
| From, 32 / 256 | 93.3 µs | 501 ns |
| From, 1,024 / 0 | 15.9 µs | 13.2 µs |
| From, 1,024 / 256 | 2.06 ms | 10.9 µs |
| Selected (batch 0), 32 | 26 to 28 ns | 2 to 3 ns |
| Selected (batch 0), 1,024 | 4.7 to 4.9 µs | 2 to 3 ns |

- **Where main's time goes.** `Reselect` loops over the leaves and, for
  each, sums the weights from the root to the leaf, to its fork and to
  the tip (`cum`, `fork`, `after`), each a big-integer add per batch.
  With r rivals and b batches that is about r × b adds per call, and it
  runs at every `SetPools` and `AddLayer`. `From` does the same over the
  leaves built on the asked batch.
- **What remains.** A `SetPools` or layer on a rival, or a loss on the
  selected chain, still walks the selected chain down to the oldest
  fork and each rival's branch: r + b, not r × b. `From` of a selected
  batch is linear in the batches after it.

### Credit pools (O3.4, O4.1)

`BenchmarkCreditPoolPrune` failed on main for 1,024 and 4,096 pending
entries: RED-163 keeps at most 64 pending entries of one credit, so the
benchmark's pending chain was cut. This branch sets `PendingPerCredit`
to 1,024 in that benchmark.

Taking in heights was timed against ORANGE-064's prototype at
`f94d648` (Round 8, as merged in P1), interleaved, 3 runs each.

| Benchmark | Round 8 | Main | Prototype |
| --- | ---: | ---: | ---: |
| CreditPoolExtend (one height on the tip) | 79.5 µs | 116 µs | 90.7 µs |
| CreditPoolRivalPage, forking 10 back (per height) | 65.6 µs | 82.0 µs | 57.3 µs |
| CreditPoolRivalPage, forking 100 back | 56.8 µs | 88.2 µs | 60.5 µs |
| CreditPoolRivalPage, forking 1,000 back | 57.1 µs | 87.8 µs | 63.9 µs |
| CreditPoolPrune, 1,000 heights, 0 / 1,024 / 4,096 pending | 59 to 69 ns | 61 to 72 ns | 61 to 71 ns |
| CreditPoolPruneMany (1,024 idle pools) | 0.96 ms (base) | 16.0 µs | 13.2 µs |

- **Where main's time goes.** In a profile of CreditPoolExtend on main,
  `makeRoom` is 21% of the time, nearly all in its loop over the pending
  set. The benchmark never prunes, so each credit's share fills with
  included entries after 64 heights, and every credit entry after that
  scans the pool's pending set (256 entries and more) and, for each, a
  map lookup of whether a pending entry builds on it. With P2 it looks
  only at the entries that may be let go, here the credit's newest.
- **The Extend figures are noisy** (71 to 99 µs in the prototype's runs,
  74 to 103 µs in Round 8's). Runs of 3 s each on a quiet machine read
  69 µs for Round 8 and 70 to 71 µs for the prototype.
- **PruneMany** follows all 1,024 pools of a series of 4,096 credits,
  each pool holding one pending entry, and prunes again with nothing
  changed. On the base every pool is walked; on main each is skipped
  (ORANGE-064 P1), about 13 ns a pool.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, OffChainBranch read 12% faster, outside both spreads; Part A does
not touch it. HandleTxParallel moved −8 to +18% (spreads 4 to 48%),
CheckOnMany +20% (spreads 26 to 29%), and the poolhist and creditchain
benchmarks −7 to +6%, all within their spread.

Between main and the prototype, only the batchver benchmarks moved
because of the change. BuildTry at 1 worker (−19%) and a SHA3 grinder
(+27%) read apart in code that is the same on both sides. The credit
pool fix came after these runs and is timed above.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `95ccde7` | 10, 61, 64, 120, 125, 243 | 2 | 8 |
| Main `586bde5` | 1, 2, 38, 122, 146, 351 | 66 | 9 |

Every run agreed and none hung. Main's seeds 4 to 6 ran while the
credit pool benchmarks shared the machine, and seed 6 took 351 s, so
seed 6 was run twice more on each side with nothing else running: main
agreed after 107 and 140 s, and the base after 180 and 242 s. Part A
only adds libraries that nothing feeds yet, so these runs check only
that the node did not change.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 23.9 and 24.0 s on the base, and 24.2 and 23.7 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Weigh batch versions without summing from the root (prototyped here)

In `pkg/batchver`:

- `SetPools` and `AddLayer` skip `Reselect` when the version is on the
  selected chain and its weight did not fall. Such a change adds weight
  after every fork the selected chain has, or before it, where both
  sides share it, so no rival can become strictly heavier.
- `Reselect` and `Prune` sum each rival from its leaf to its fork with
  the selected chain only (`selFork`, the first selected ancestor), and
  get the selected chain's weight after every fork in one walk down
  from the tip (`afterTip`). A candidate's total, for the ranking among
  several, is worked out only when it is heavier after its fork.
- `From` of a selected version walks the selected chain only. Every
  held chain is no heavier after its fork than the selected one, so
  the selected chain is the heaviest built on any of its versions. For
  a version off the selected chain, each leaf is walked only up to the
  selected chain or past the asked batch.
- `Versions` keeps the selected chain by batch serial, set on an extend
  and a switch, so `Selected(k)` is one lookup.

The rule is the same: strictly heavier after the fork, ties keep the
held chain, the lower tip id among several, no depth limit.
`TestOrange065SelectionFromScratch` runs 8 seeds of 300 random steps
(new versions on any held one, pool weights 0 to 5 so that ties are
common, batch layers and prunes; 48 switches in all) and after every
step checks Selected, IsSelected, that no held chain is heavier after
its fork, and From of every held version against sums of `Weight`. It
passes on main's `batchver.go` and the prototype's, with the same
digest of outcomes, switches and prune counts. It fails if the skip
also covers a selected version that lost weight. Not consensus.

### P2. Keep the pending entries an eviction may take (prototyped here)

In `pkg/creditpool`, each pool keeps the pending entries that no
pending entry builds on, the only ones `makeRoom` may let go: all of
them, those of each credit and those naming each previous entry. They
are updated where the pending counts are (`holdPending`,
`releasePending`). `makeRoom` scans only the set of the share it takes
from, in place of the whole pending set.

The victim is the same: the least worth, then the newest, among the same
entries. `TestOrange065PendingShares` adds paying and empty rivals on
all 4 credits under small limits (10 pending, 4 per credit, 2 per
previous entry), 4,800 steps with prunes and 190 evictions, and logs a
digest of every result. The digests are the same on main's
`creditpool.go` and the prototype's, and differ if a set misses an
entry. Not consensus.

### P3. For step 4d-2: keep SetPools on the selected chain cheap (not built)

With P1, the common case (a pool on the selected chain gains weight) is
nearly free, and a change off it costs the rivals plus the batches down
to the oldest fork. If 4d-2 reports pool weights for rival versions
often (for example, one per pool entry of a version being chased), it
should report a version's pools together, once per page, as ORANGE-062
P4 does for pool entries. Orange will time it when 4d-2 lands.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for
`batchver`, `creditpool`, `creditchain`, `poolhist`, `tally`, `engine`,
`node`, `p2p`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r9/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
