# ORANGE-058: Step 2 measured; faster agreement, a slower weight tree (fixed here), and the claim check fetches entries twice

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `d3ea39c` (D235, Credit-series step 2 with Black's conditions), against `f290e5f` before it |
| Area | `pkg/history` (weight tree), `pkg/weight`, `pkg/p2p` (the chase's claim check), `pkg/history` benchmarks |
| Effort | one small fix prototyped on this branch; three small proposals not built |
| Decided by | Grey |

Credit-series Round 2, Part B. Step 2 brought in the series definition
and batches, made every entry hash weigh (G3.6, off in the default
series before), and added a chase rule: a listed entry hash counts at
the series' minimum until its entry, asked for alone and heaviest
first, hashes to it. This round measures both against the base, by the
checks in [orange-to-check.md](../credit-series/orange-to-check.md).

## Summary

**Step 2 made the network faster. One hot path got slower, and a fix is
on this branch.**

- **Harsh churn clusters agree sooner.** 6 runs on each side (6 nodes,
  a kill every 3 s for 120 s, floors 12/16). All runs agreed. Main
  agreed after a median 33 s, against 54 s on the base. No chase on main
  yielded on the request pace; the base had 14.
- **The 64-node simulation is 13% faster, and payments settle in a
  third of the time** (0.5 s against 1.5 s). Entry hashes now add
  weight, so a receiver reaches its weight target sooner.
- **A layer on an old entry costs 38% more** (1.32 to 1.83 µs). Every
  entry now has a non-zero weight, so each layer allocates a new big
  number at every node of the weight tree it passes (32 allocations
  per layer). The prototype here lets the tree's sums grow in place.
  That brings it back to 1.33 µs and 10 allocations. Tests pass.
- **The claim check fetches entries twice.** It asks for about half of
  a page's hashes (those above the minimum), up to 4,096 in one
  request. The reply holds at most 512 (the entry limit). The entries
  are only compared with their hashes and then dropped, so the fetch of
  the history that follows downloads them again.
- **`BenchmarkSwitch` depth 10 and 100 now fail their own setup.** The
  rival's one strong layer no longer beats an honest chain whose
  entries weigh. Benchmarks do not run in tests, so nothing caught it.
  O4.1 needs this benchmark in step 4.
- **The new step 2 benchmarks (P1 of ORANGE-057):** a series id takes
  2.3 µs, a batch release check 63 µs, and all 32 implied batches with
  their 1,024 pool ids 0.51 ms. That is well inside the bars of O11.1
  and O11.3.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `f290e5f`, and every run
alternated base and main.

### Harsh churn clusters (O8.2, O8.3)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m -seed N`, seeds 1 to 6.

| Build | Agreed after (s), sorted | Median | Paced chases | Timed-out chases | Requests answered (mean) |
| --- | --- | ---: | ---: | ---: | ---: |
| Base `f290e5f` | 0, 2, 54, 54, 61, 119 | 54 | 14 | 12 | 39,100 |
| Main `d3ea39c` | 2, 10, 23, 43, 57, 61 | 33 | 0 | 7 | 38,600 |

Chases started per run were 113 to 146 on the base and 96 to 128 on
main, and every chase
was confirmed. The new rule did not add requests that a churn run can
see. In these runs the layers on a page usually beat the node's work
before any claim is checked.

### Quick 64-node simulation (P3 of ORANGE-057)

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`, twice on each
side.

| Build | Wall time | Agree, conserve | Settled of sent (3 runs) | Mean wait |
| --- | ---: | --- | --- | ---: |
| Base | 22.2, 21.9 s | 3/3, 3/3 | 538 of 553 | 1.52 to 1.72 s |
| Main | 19.6, 18.9 s | 3/3, 3/3 | 586 of 592 | 0.49 to 0.55 s |

### The claim check (O8.3, O7.2)

The claim check is measured with a copy of `main` that counts what
`verifyClaims` asks and receives. The count is kept outside the
branch, in the harness folder. A node `b` chases a heavier rival run of
`a`'s, with each entry built without a layer and one layer at the end.

| Rival run | Height reached | Claim requests | Hashes asked | Entries received | Bytes received | Time |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 bare entries | 103 | 1 | 44 | 44 | 3.8 KB | 23 ms |
| 1,000 bare entries | 1,003 | 1 | 492 | 492 | 43 KB | 28 ms |
| 4,100 bare entries | 4,103 | 1 | 2,034 | 512 | 45 KB | 104 ms |
| 1,000 entries with a payment | 605 | 1 | 288 | 288 | 77 KB | 42 ms |
| 4,100 entries with a payment | 3,280 | 1 | 1,667 | 512 | 70 KB | 127 ms |

When each entry carries a layer, the layers beat the node's work first
and no claim is checked (0 requests in all three sizes).

- About half of the listed hashes are claims, as expected: a hash that
  meets the minimum strength is stronger than the minimum half the
  time.
- The request names up to 4,096 hashes (128 KiB), but the reply holds
  at most 512 entries (the asker's entry limit). The rest count at the
  minimum only.
- The entries are dropped after the check and fetched again with the
  history. With the example series' small entries this is under
  100 KB. With large entries (a 128 KiB witness, or many transactions
  each), 512 entries could reach tens of MiB, sent twice.

### Benchmarks (O14.1)

All benchmarks, 3 interleaved runs on each side. Medians are given.
Only those that moved by more than both 10% and their own spread are
listed.

| Benchmark | Base | Main | Change |
| --- | ---: | ---: | ---: |
| LayerOnOldEntry | 1,320 ns | 1,830 ns | +38.6% |
| OffChainBranch | 2,316 ns | 3,070 ns | +32.6% (spread 20%) |
| HandleTxParallel, 16 peers, sync | 50,310 ns | 60,255 ns | +19.8% (spread 8%) |
| HandleTxParallel, 1 peer | 30,120 ns | 36,788 ns | +22.1% (spread 11%) |
| Switch, depth 10 and 100 | 29.2 µs, 218 µs | fails setup | |
| SeriesID (new) | | 2.3 µs | |
| BatchCheck (new) | | 63 µs | |
| ImpliedBatches (new) | | 514 µs | |

A profile of LayerOnOldEntry shows `weight.Weight.Add` rising from 21%
to 35% of the time, and `fenwick.add` from 0.47 s to 1.68 s. On the
base, every entry's own weight was zero until a layer came, and adding
a zero big number is almost free. Now every node of the tree holds a
real number, and each `Add` allocates a new one.

The HandleTxParallel changes sit near the edge of the noise. They are
rechecked in Round 3.

## Proposals

### P1. Weight tree sums that grow in place (prototyped here)

`history.fenwick` keeps each node as a `weight.Sum` that it owns and
adds into in place. `weight.Sum` gains `AddSum`, which reads one sum
into another without emptying it. The tree's total stays an immutable
`weight.Weight`, so nothing outside the tree can see a node change.

| Benchmark | Main | Prototype | |
| --- | ---: | ---: | ---: |
| LayerOnOldEntry | 1,830 ns, 1,611 B, 32 allocs | 1,330 ns, 732 B, 10 allocs | −27% |
| CheckOnMany | 14.95 ms | 13.88 ms | −7% |
| Extend, ExtendLong, Switch depth 1, OffChainBranch | | | within ±8%, noise |

`go test -short` passes for `pkg/history`, `engine`, `node`, `weight`,
`p2p`, `state` and `sim`. Consensus is unchanged: the same weights are
added, in the same order. Step 4 rewrites the weight structures for
two levels (G10.7), and the same in-place sums should carry over.

### P2. Keep the entries the claim check fetched

When the claim check passes, keep the entries it received, up to the
entry limit, with the chase's progress. The history fetch should then
ask only for those it does not hold. This removes the second download
of up to 512 entries per page. The chase already holds at most a page
of claims, so the memory bound stays a page. Not built.

### P3. Ask for no more claims than can come back

Cap the claims asked in one request at the entry limit (512 by
default), not the hash limit (4,096), heaviest first, as now. Today the
request names up to 4,096 hashes, 128 KiB, and anything past 512 counts
at the minimum anyway. Better still, ask for the heaviest few first
(for example 16) and ask for more only if the work still does not beat.
Hash strengths have a heavy tail, so the heaviest few hold most of the
claimed weight. Not built. P2 and P3 change only what a node asks a
peer for, never what it accepts, so no heavier history becomes
unreachable.

### P4. Fix `BenchmarkSwitch` for weighing entries

Grind the rival's last layer (or add rival layers) until the rival
outweighs the honest chain, including its entry hashes, as
`rivalRuns` in `pkg/p2p` already does. Then depth 10 and 100 run again.
This is a test-only change, needed for O4.1 in step 4.

## Follow-up

- Recheck HandleTxParallel in Round 3.
- O1.5 (tags): step 2 brought in the `PO-` tags for the series, batch
  and pool ids. Their hashes take 2.3 µs per series and 0.5 µs per pool
  id (ImpliedBatches / 1,024), far from any hot path.

## Harness

`/mnt/project-files/node-testing/orange-cs-r2/` holds the run script,
the cluster summaries, the simulation outputs, the benchmark outputs,
the prototype comparison, the claim-cost test and the instrumentation
patch it needs.
