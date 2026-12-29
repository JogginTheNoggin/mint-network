# ORANGE-067: Step 4d-3a measured; building a node's versions was quadratic in its chain (fixed here), and last round's timeouts were noise

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `81b9935` (#525 review merge, D261 and D262; #526 step 4d-3a, D263), against `8cc5efd` (before Round 11 Part A) |
| Area | `pkg/series`, `pkg/seriesver` |
| Effort | one small fix prototyped on this branch, with benchmarks and tests; two notes for step 4d-3b |
| Decided by | Grey |

Credit-series Round 11, Part B. Grey's Part A merged the review round
(#525): BLUE-061 and ORANGE-066 P1 (D261, D262). It also merged step
4d-3a (#526, D263): `pkg/seriesver`, which holds the batch versions of
one explicit series with their pools, routes each item by its pool id
to the version that holds that pool, and weighs every pool of every
version for `batchver`.

The UNREVIEWED row for #526 asks Orange whether `AddPoolPage` reweighs
once per page and what `Weight` costs, since it sums every pool on each
call. The coordinator also asked for a recheck of the timed-out chases
that ORANGE-066 flagged. All are below, along with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **Building the versions of a held chain was quadratic.** `New` takes
  in each release the node holds, and each `addRelease` built the
  version's series with `series.Version` over the whole chain from
  batch 0 (`ver.chain()`). With ORANGE-066 each of those skips the
  signatures, but still walks, compares and copies the chain.
  - A node holding 1,000 batches took 202 ms and 336 MB of allocations
    to build its `Holder`; 100 batches took 2.6 ms. At 10,000 batches
    this would be about 20 s and 33 GB.
  - Each rival release also paid its chain's length: 0.72 ms at 1,000
    batches.
- **The prototype extends the parent's series.** `Series.Extend(r)`
  returns the series of a chain plus one release. When r is the release
  that follows in the chain the parent's series was shared from (the
  node's own chain, as in `New`), the result shares it too and nothing is
  checked or copied. Otherwise it checks r as `AddRelease` does, against
  the parent's chain. A chain keeps the indexes where its issuer is new,
  so a shared view finds its issuers without walking.
  - `New` takes 7.7 ms at 1,000 batches and 0.56 ms at 100: linear, 5 to
    8 µs a batch, most of it the version's own `creditpool` and
    `batchver` entry.
  - A rival takes 0.31 ms at 1,000 batches (one signature check and one
    copy of the chain).
  - Two new tests compare `Extend` with `Version` on a node that holds
    nothing, across rivals, rotations to new and to former issuers,
    broken witnesses and releases of the wrong batch, and the versions'
    pool ids with `Version`'s. They agree on every result and error, and
    fail if the shared issuers or the witness compare are left out.
- **Reweighing is once per page, and cheap at a batch's size.**
  `AddPoolPage` calls `SetPools` once for the page. `Weight` sums the
  selected history of each pool the version holds, about 0.1 to 0.16 µs
  a pool (PoolWeight). A version holds one batch's pools, so a page pays
  about 5 µs for 32 pools against 60 to 70 µs for each height taken in
  (CreditPoolRivalPage). See P2 for batches of many pools.
- **Last round's timeouts were noise.** Round 10's two builds were run
  again on the same seeds: 11 timed-out chases on Round 10's base and
  10 on its main, against 9 and 21 in Round 10's own runs. Every timed-out chase in both
  rounds is a stalled chase of pool 0, and Round 10 changed no code the
  node runs (`batchver`, `Version` and the engine's empty credit pools
  are not fed yet). This round's builds had 6 each.
- **Nothing else moved because of Part A.** Between the base and main,
  the benchmarks that read apart beyond their spread (13 to 36%) are in
  code Part A does not touch (grinders, SeriesID, CheckAll), and main's
  runs read slower across the board in this round.
- **The network did not get slower.** All cluster runs agreed, and the
  64-node simulation took 25 to 26 s on both sides, with the same
  payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `8cc5efd`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Version holder (O3.4, O4.1)

Step 4d-3a added no benchmarks, so this branch adds them in
`pkg/seriesver/bench_test.go`. The series is explicit, with batches of
one pool and closed batches allowed, so rivals of one batch can differ
in their claim address.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| New, holding 10 batches | 77 µs | 54 µs |
| New, 100 batches | 2.63 ms | 0.56 ms |
| New, 1,000 batches | 202 ms (336 MB) | 7.7 ms (4.8 MB) |
| AddRival (a rival of the newest batch), 10 batches | 112 µs | 106 µs |
| AddRival, 100 batches | 178 µs | 132 µs |
| AddRival, 1,000 batches | 720 µs (1.4 MB) | 314 µs (0.6 MB) |
| Version (ORANGE-066), 1,000 / 10,000 batches | 0.37 / 1.86 ms | 0.30 / 1.82 ms |

- **Where main's time goes.** `addRelease` builds `ver.chain()`, the
  releases from batch 0 (a new slice of k releases), and asks
  `base.Version` for it. Version compares the k shared releases with
  the base's and shares its slices, then copies them on the append of
  the new batch, if any. In `New` that is 1 + 2 + … + n releases walked
  and copied.
- **What remains.** A rival still copies its parent's chain once, on
  its own append: about 300 bytes a batch. Sharing the backing arrays
  between versions that append in turn would remove it, at the cost of
  more care in `pkg/series` than it saves here.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, a few benchmarks read 13 to 36% slower beyond their spread:
grinders with SHA3-256, SeriesID (+18%), CheckAll (+21 to 22%),
PoolEntryBuild (+13%), Switch at depth 10 (+13%) and HandleTxParallel
with 16 peers (+22%). Part A changes only `pkg/series/version.go`,
`pkg/creditpool` and the new `pkg/seriesver`, none of which these call
(CheckAll and SeriesID do not build versions), and the prototype, which
has the same code for them, reads 10 to 35% faster than main on several
of them. So this is the machine, not the change.

Between main and the prototype, only the seriesver and Version
benchmarks moved because of the change.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.
Round 10's base and main builds were then run again on the same seeds.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `8cc5efd` | 1, 9, 61, 63, 70, 120 | 15 | 6 |
| Main `81b9935` | 0, 2, 2, 56, 63, 63 | 0 | 6 |
| Round 10 base `586bde5`, again | 3, 7, 25, 35, 67, 121 | 0 | 11 |
| Round 10 main `8cc5efd`, again | 7, 23, 61, 113, 119, 300 | 0 | 10 |

Every run agreed and none hung. Both sides show the usual steps near
60 and 120 s, and Round 10's main had one run at 300 s, as both sides
have had in earlier rounds.

**The timeouts flagged in ORANGE-066.** Round 10 read 21 timed-out
chases on main against 9 on the base. Run again on the same seeds, the
same two builds read 10 and 11. Every timed-out chase in both rounds is
a stalled chase of pool 0 (`result=stalled why="request timed out"`),
spread over the seeds. Round 10 changed no code the node runs: it
changed `batchver`, `Version` and the engine's credit pools, which
nothing feeds until 4d-3b. So the count swings by about 2x between runs
of the same build, and Round 10's 21 was one such swing. Orange will
keep counting them once 4d-3b wires the new code in.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 26.2 and 24.9 s on the base, and 24.9 and 25.2 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Build a version's series from its parent's (prototyped here)

- `Series.Extend(r)` returns a new series value: s's chain followed by
  r. If s shares its batches with a longer chain (`batchState.origin`)
  and r is that chain's next release, the result is a view of that
  chain one batch longer; nothing is checked, since that chain took r
  after checking it against the same batches. Otherwise r is checked
  against s's chain as `AddRelease` checks it, after the serial check
  `Version` makes. s is never changed.
- A chain keeps `firsts`, the indexes of the batches whose issuer is new
  to it, so a view of its first n batches takes its issuers from them
  (SB 6.2) instead of walking every batch. `Version`'s shared part uses
  the same view.
- `seriesver` builds each version's series as its parent's
  `Extend(r)`, or `Version` of the one release for batch 0, and no
  longer builds the chain.

`TestOrange067ExtendIsVersion` runs 8 seeds of 14 random extensions
from views of the held chain (the held chain's next release, rivals,
rotations to new and former issuers, broken witnesses and releases of
the wrong batch; 14 rotations taken) and compares each result, and
every earlier version, with `Version` of the whole chain on a node that
holds nothing. `TestOrange067VersionsExtendTheirParents` compares the
pool ids of 30 versions (rivals at every batch and rivals of rivals)
with `Version`'s; it passes on main's `seriesver.go` too. Not
consensus.

### P2. Keep a version's pool weight as a running sum (small, not built)

`creditpool.Series.Weight` sums every pool it holds on each call. At a
batch's size this is a few µs a page. A series whose batches hold many
pools (for example 1,024) would pay about 150 µs a page, a large share
of a small page. Keeping each pool's last weight and the total, and
updating only the pools changed since the last call (as `Prune` already
tracks), would make it constant. Not consensus.

### P3. For step 4d-3b: one Holder per series, built once (not built)

With P1, `New` is linear but still about 5 to 8 µs a batch. 4d-3b should
build a series' `Holder` once at start, or as the series is first
loaded, and keep it, not rebuild it per item or per chase. Orange will
time the wired path when 4d-3b lands.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `series`,
`seriesver`, `batchver`, `creditpool`, `creditchain`, `poolhist`,
`tally`, `engine`, `node`, `p2p`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r11/` holds the run scripts,
cluster summaries (with Round 10's builds run again), simulation
outputs and the benchmark outputs (base, main and prototype).
