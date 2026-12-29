# ORANGE-085: step 7 measured at its end; catch-up holds, but the age bound made a quiet Prune up to 1,000 times slower, walks every pending entry each minute under the series lock, and writes a version's whole log again for one aged entry

| Field | Value |
| --- | --- |
| Status | P1 prototyped on this branch; P2 to P4 written only; Grey decides |
| Based on | `main` @ `e089704` (#752, R61 A, D355), against `89e446e` (#716, main when step 6 was confirmed, R54 D) |
| Area | `pkg/creditpool`, `pkg/node`, `pkg/registry` |
| Effort | one change prototyped (about 20 lines), one test, four benchmarks |
| Labels | P1 backlog, P2 backlog, P3 backlog, P4 backlog; no in-round finding |
| Decided by | Grey |

Source Round 61, Part C: Orange's low-cadence run for the end of step 7
(node policy and registries). It measures each new step 7 setting at its
floor and ceiling (S7-03 `credit.keep_versions`, S7-04 `credit.max_pending`,
`credit.pending_per_credit`, `credit.pending_age_seconds`), the age timer
and the restart read that RED-206 and BLUE-093 added (D352), the outside
batch sources (S7-09, S7-10), and the C18.2 catch-up against the start of
the step.

## Summary

- **C18.2 holds.** A late host catches up on a chain of 1,000 behind
  25 ms each way in 2.11 s at an 8 KiB peer bound (2.10 s at the step 7
  start), and in 1.77 s at the 4 MiB default (1.74 s). Bytes at 4 MiB fall
  38% (566 KB against 920 KB), from ORANGE-084 P1 as adopted in R55. A
  first history of 1,000 and a heavier rival of 1,258 come in as before
  (0.91 s and 1.23 s). The step 7 whole-step test passes at every floor and
  every ceiling in 0.7 s.
- **`BenchmarkCreditPoolPrune` is up to 1,126 times slower than at the
  step 7 start (P1).** The only benchmark over the 25% limit across five
  packages. A Prune of a pool holding 4,096 pending entries and unchanged
  since the last one took 53 ns at the step 7 start and takes 57.9 µs on
  `main`; `BenchmarkCreditPoolPruneMany` (1,024 quiet pools) went from
  11.5 µs to 92.9 µs. The cause is S7-04's age bound (D351, R57 A): Prune
  now walks every pool's pending set for its ages before ORANGE-064's
  skip of unchanged pools. P1 brings all three back to 0.12 µs and
  14.5 µs.
- **The age timer walks every pending entry each minute (P1, backlog,
  prototyped).** Once a minute the node runs `PruneAged` on every held
  batch version, under that holder's lock. Each pool walks its whole
  `pendAt` map to look for an entry past its age, even when nothing is
  near it. A version with 1,024 pools holding 2,048 pending entries each
  (the default `pending_per_credit` of 64 over 32 credits) holds the lock
  for 73 ms per tick, per version. `Prune` makes the same walk first, so a
  Prune with no pool changed (ORANGE-064's quiet pools) also costs 71 ms
  instead of almost nothing. P1 keeps a lower bound on each pool's oldest
  arrival time and walks only when it is past the age: 22 µs for the same
  version (3,300 times less), with the same entries let go.
- **One aged entry writes a version's whole log again (P2, backlog).**
  When the timer lets anything go, `compactPoolItems` reads every record of
  that version's pool items log, decodes and hashes each credit entry and
  writes the kept ones again, under the items lock that every item taken
  waits on. That is about 1.9 µs a record: 28 ms for 16,384 records
  (1.65 MB) and 251 ms for 131,072 (13.2 MB). A steady trickle of entries
  reaching their age repeats it every minute.
- **Choosing an eviction walks every candidate (P3, backlog).** When a
  credit's pending share or the pool is full, `makeRoom` looks at every
  leaf of that set for the least worth, newest entry. That is 3 to 5 µs at
  the default share of 64, but 0.2 to 0.33 ms per arrival at the
  `pending_per_credit` ceiling of 4,096, and 0.2 to 0.6 ms when the pool
  is full at `max_pending` 4,096 to 131,072.
- **A batch file costs 50 to 60 times a peer's releases to read (P4,
  backlog).** 4,096 releases are 3.66 MB of JSON and take 39 to 43 ms to
  parse, against 0.7 to 0.9 ms to decode the same releases in wire form
  (1.28 MB). Each outside source is read again every
  `p2p.registry_seconds` (floor 60 s), whether or not it changed.
- **`credit.keep_versions` costs little at its ceiling.** With 256 rival
  versions held, a Prune that drops nothing takes 0.16 to 0.25 ms and an
  age tick 30 µs with empty pools (3 to 5 µs and 1 to 2 µs at the floor
  and default). A version with empty pools takes about 10 KB of heap. A
  held rival listed again by an outside source is known in 1.3 to 2.2 µs.
- **The restart read adds 8 bytes per logged credit entry** (the arrival
  time ahead of the entry, `KindCreditEntryAt`), and one integer read when
  it is taken in again. Not timed: no change a benchmark could see.

## Measurements

Machine: the same 4 vCPU cloud container as earlier runs (Xeon with
SHA-NI and AVX-512), Go 1.27.4. Base is a worktree at `89e446e`; head is
`main` at `e089704`. Timing jobs ran one at a time. Harness and raw
results: `/mnt/project-files/node-testing/orange-cs-r61/`.

### Catch-up and adoption (C18.2)

`TestOrange079Catchup`, `TestOrange079Fan` and `TestOrange083Adoption`
(gated by `ORANGE079=1` and `ORANGE083=1`), three runs each, medians.

| Run | Step 7 start (`89e446e`) | `main` (`e089704`) |
| --- | --- | --- |
| Catch-up, 4 MiB (default) | 1.735 s, 920,213 B | 1.765 s, 565,887 B |
| Catch-up, 8 KiB (C18.2) | 2.100 s, 2,265,278 B | 2.113 s, 2,265,278 B |
| Catch-up, 64 KiB | 1.976 s, 1,593,789 B | 1.987 s, 1,583,707 B |
| Fan, 3 peers, 8 KiB | 2.102 s | 2.103 s |
| First history of 1,000 | 0.906 s | 0.908 s |
| Heavier rival of 1,258 selected | 1.230 s, 0.37 s CPU | 1.228 s, 0.36 s CPU |

At 8 KiB, 7,439 frames (1.69 MB) are still entries sent again, as in
R54: the host drops entries over its bound and asks again (ORANGE-084).
`TestStep7WholeStepAtEveryFloorAndCeiling` passes in 0.69 to 0.73 s.

### Existing benchmarks

`scripts/bench-ab.sh 89e446e` over `pkg/creditpool`, `pkg/seriesver`,
`pkg/batchver`, `pkg/creditchain` and `pkg/poolhist` (3 rounds, 200 ms;
`ab.txt`). Six benchmarks were flagged over 1.25. Two were noise: run
again with 6 rounds at 300 ms, `BenchmarkPoolWeight/height=1000` is 0.98
and `BenchmarkChainRival/depth=1000` 0.96 (`ab-recheck.txt`). The other
four are the quiet Prune:

| Benchmark | Step 7 start | `main` | P1 |
| --- | --- | --- | --- |
| `BenchmarkCreditPoolPrune/pending=0` | 62 ns | 108 ns | 128 ns |
| `BenchmarkCreditPoolPrune/pending=1024` | 54 ns | 14,428 ns | 134 ns |
| `BenchmarkCreditPoolPrune/pending=4096` | 53 ns | 57,900 ns | 118 ns |
| `BenchmarkCreditPoolPruneMany` (1,024 pools) | 11.5 µs | 92.9 µs | 14.5 µs |

(Single runs at 300 ms; the A/B medians were 2.25, 319, 1,126 and 10.5
times the base, and P1 against `main` 0.93, 0.01, 0.00 and 0.19,
`ab-proto.txt`.) The few tens of nanoseconds left are the clock read and
the oldest check per pool.

### Age sweep (`BenchmarkO85AgeSweep`, `pkg/creditpool`)

One `PruneAged` (the timer's tick for one version) over pools of pending
entries, none past its age; and a `Prune` with no pool changed. Medians of
three runs, head against P1, ns per call.

| Pools x pending each | Tick, head | Tick, P1 | Quiet Prune, head | Quiet Prune, P1 |
| --- | --- | --- | --- | --- |
| 32 x 256 | 169,724 | 712 | 184,096 | 821 |
| 1,024 x 64 | 2,024,376 | 22,891 | 1,908,275 | 24,147 |
| 1,024 x 2,048 | 73,298,275 | 22,313 | 71,323,502 | 27,306 |

The tick runs for each held batch version in turn under that holder's
lock (`seriesver.Holder.PruneAgedPools`), so the head's cost is paid once
per version a minute, up to `credit.keep_versions` versions besides the
selected chain.

### Log written again (`BenchmarkO85AgedLogRewrite`, `pkg/node`)

Read every record of a pool items log, decode and hash each credit entry
(`poolItemsKept`), and write the kept ones again (`RewriteFunc`), with
`NoSync` so the figure is the work and not the disk's flush.

| Records | Log size | Time |
| --- | --- | --- |
| 1,024 | 103 KB | 2.9 ms |
| 16,384 | 1.65 MB | 28 ms |
| 131,072 | 13.2 MB | 251 ms |

### Eviction choice (`BenchmarkO85Evict`, `pkg/creditpool`)

`makeRoom` for one empty credit entry arriving at a full set of empty
entries that are all leaves (the most it can walk). Range over six runs.

| Set | Time per arrival |
| --- | --- |
| `pending_per_credit` 4 (floor) | 0.3 to 0.9 µs |
| `pending_per_credit` 64 (default) | 3.1 to 4.7 µs |
| `pending_per_credit` 4,096 (ceiling) | 203 to 328 µs |
| `max_pending` 64 (floor), over 32 credits | 3.3 to 5.1 µs |
| `max_pending` 4,096 (default), over 32 credits | 212 to 296 µs |
| `max_pending` 131,072, over 32 credits | 493 to 642 µs |

At the default share of 64 over a pool of 32 credits, the pool holds at
most 2,048 pending entries, so the default `max_pending` of 4,096 is not
reached. The pool-wide walk is reached only when `pending_per_credit` x
credits per pool exceeds `max_pending`.

### Versions held (`BenchmarkO85KeepVersions`, `pkg/seriesver`)

A chain of 10 batches and `keep` rival versions of the newest, pools
empty.

| `credit.keep_versions` | Prune, nothing dropped | Age tick | Held rival again | Heap per version |
| --- | --- | --- | --- | --- |
| 2 (floor) | 2.6 to 3.6 µs | 1.1 to 1.4 µs | 2.1 µs | 9.1 KB |
| 4 (default) | 2.7 to 5.1 µs | 1.4 to 2.3 µs | 1.3 µs | 10.0 KB |
| 256 (ceiling) | 156 to 254 µs | 30 to 31 µs | 2.2 µs | 11.4 KB |

### Batch files (`BenchmarkO85BatchFile`, `pkg/registry`)

| Releases | Batch file (JSON) | Parse | Same releases, wire form | Decode |
| --- | --- | --- | --- | --- |
| 64 | 57 KB | 0.65 to 0.96 ms | 20 KB | 14 to 17 µs |
| 1,024 | 911 KB | 12.2 to 12.5 ms | 319 KB | 0.13 to 0.18 ms |
| 4,096 (`MaxReleases`) | 3.66 MB | 39 to 43 ms | 1.28 MB | 0.67 to 0.86 ms |

With every outside source on at the ceiling (256 issuer sites and the
registries' batch files), each serving a full file, a node at the 60 s
floor of `p2p.registry_seconds` would parse for about 11 s and download
about 940 MB each minute. That is the operator's own setting, and every
source is bounded by `MaxBatchSize`.

## Proposals

### P1 (backlog, prototyped): look at a pool's pending entries only once its oldest is past the age

Labelled backlog, as a speed change. It restores ORANGE-064's quiet-pool
Prune, which was adopted (#513) and which S7-04 undid, so Orange suggests
Grey takes it in the next Part A.

Each pool keeps `oldest`, a time no later than any in `pendAt`.
`holdPending` lowers it when an older entry is kept, including one taken
in again at start with its logged time (C35.3). `dropAged` returns at
once while `now - oldest` is under the age. When it walks, it sets
`oldest` from the entries it keeps, including an aged entry kept under a
younger child, so that one is looked at again on the next tick, as now.
Entries let go another way (eviction, `prunePending`) leave `oldest`
lower than it needs to be, which costs one extra walk and never hides an
aged entry.

Paths, each with what it keeps:
- An entry past its age is let go on the first tick or Prune after it
  ages, as now (`oldest` is never later than its time).
- An entry taken in again at start with a time long past lowers `oldest`
  and is let go on the first tick (`TestO85AgeSweepStillLetsGo`).
- An aged entry under a younger child stays until the child goes, as now
  (`TestS704PendingEntriesPastTheirAgeGoAndComeBack`).
- A pool whose pending set empties keeps a stale `oldest`; the next
  entry kept sets it no later than its own time, so it walks at most once
  more than needed.

No consensus rule, wire form or stored format changes. It only skips
looking at pools in which nothing can be old enough. It makes the timer's
tick and a quiet Prune cost one comparison per pool, as ORANGE-064 meant
quiet pools to cost. It does not help a pool in which some entry ages
every minute: that pool is still walked, then written again (P2).

### P2 (backlog): write a version's log again for the age drop only when enough of it went

The timer writes a version's whole pool items log again for any number
of entries let go. A record of an entry let go by age is harmless if
left: taken in again at start with its logged time, it is past its age
and the first tick lets it go again. Write the log again from the timer
only when the records let go since the last rewrite pass a share of the
log (for example one eighth), and always at Prune as now. A log then
grows by at most that share before it is written again.

Before adopting it, Black should check one path: at start, a record left
in the log is taken in again and kept pending until the first tick. If
the pending set is full, it could evict a younger entry in that minute.
Taking in records already past their age without keeping them pending
would close that path, but it is a change to the restart read (C35.3).

### P3 (backlog): find the eviction victim without walking every leaf

`makeRoom` looks at every leaf of the full set for the least worth,
newest entry. Keeping, per set (each credit, each previous, the pool),
one heap per worth ordered by `pendSeq`, with stale items skipped when
they reach the top and the heap rebuilt when it holds twice its set,
would make the choice O(log n). It matters only above the defaults: at
the `pending_per_credit` ceiling an arrival at a full credit costs 0.2 to
0.33 ms. Red may want to judge whether that is a resource case.

### P4 (backlog): skip a batch file that has not changed

Keep the length and SHA-256 of the bytes last read from each outside
source. When both match, skip the parse and every release check (hashing
3.66 MB is about 2 ms, against 43 ms to parse). For an http source, a
conditional GET (`If-None-Match` or `If-Modified-Since`) would also save
the download. Neither changes what is taken: a changed file is read in
full as now.

## Tests

- `TestO85AgeSweepStillLetsGo` (`pkg/creditpool`, internal): entries kept
  at different times, and some logged long ago, are let go by the timer
  on the first tick past their age and not before; passes on `main` and
  on P1.
- `go vet ./...`, `go test -short ./...`, the full `go test ./pkg/p2p/`
  and `-race` on the new test pass on this branch (see the PR comment).

The benchmarks are `BenchmarkO85AgeSweep` and `BenchmarkO85Evict`
(`pkg/creditpool`), `BenchmarkO85AgedLogRewrite` (`pkg/node`),
`BenchmarkO85KeepVersions` (`pkg/seriesver`) and `BenchmarkO85BatchFile`
(`pkg/registry`).

## Harness

`/mnt/project-files/node-testing/orange-cs-r61/`: `jobC.sh` (catch-up,
fan, adoption and whole-step runs on both worktrees), `ab.sh` (the A/B of
the existing benchmarks), and the raw results.
