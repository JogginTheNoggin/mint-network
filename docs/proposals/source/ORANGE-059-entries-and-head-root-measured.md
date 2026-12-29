# ORANGE-059: Step 3 measured; the claim check now asks for 16, and the new entry builders needed a midstate (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `47add8c` (D237 claim check, D238 step 3), against `f9f26c0` (before step 3) and `5289b6f` (before D237) |
| Area | `pkg/credit`, `pkg/poolentry` (builders, head tree), `pkg/layer` (leveled layers), `pkg/p2p` (claim check) |
| Effort | one small fix prototyped on this branch, with benchmarks; three proposals not built |
| Decided by | Grey |

Credit-series Round 3, Part B. Grey's Part A merged the R2 work (#477)
with D237: the claim check asks for 16 claims, then twice as many each
time, until the work beats. It also merged step 3 (#478, D238): `PO-`
tags for addresses, tids and witnesses, the closed-claim rule, credit
entries, pool entries, the head tree and leveled layers. The node does
not use the new entries yet (step 4 does). So this round times the new
code on its own, and checks that the node did not get slower. The
checks follow [orange-to-check.md](../credit-series/orange-to-check.md).

## Summary

- **The doubling claim check works.** In the deep chases of ORANGE-058,
  the first request for 16 entries was enough in four of five cases.
  That is 10 to 30 times fewer bytes than before (1.4 to 5.6 KB, against
  43 to 77 KB). The hardest case, 4,100 entries each with a payment and
  no layers, took 5 requests (16 + 32 + 64 + 128 + 256) for the same
  71 KB as the single request before.
- **The new credit entry builder rehashed its whole prefix on every
  nonce.** With the default series' hash (SHA-512/256) and 256
  transactions, a try took 18.3 µs, against 0.34 µs for today's entry
  builder: 54 times slower. At the default minimum of 20 bits (about a
  million tries), that is about 19 s per credit entry instead of 0.35 s.
  The pool entry builder had the same problem (1.1 µs a try). The
  prototype here hashes the prefix once into a midstate, as
  `entry.BuildWith` does. A credit entry try is now 0.30 µs at 256
  transactions (61 times faster), and a pool entry try 0.14 µs (8 times
  faster). Vectors and tests pass.
- **The head tree is cheap (O2.1, O2.2, O2.5).** Changing one credit's
  head costs 1.9 µs in a pool of 32 and 5.1 µs in a pool of 65,536. The
  initial root of a pool of 32 takes 34 µs, so all 1,024 pools of the
  default series take about 35 ms. Making a proof takes 0.1 µs, and
  checking one 2 µs.
- **A leveled layer try costs 290 to 570 ns with 5 allocations,**
  against 176 to 433 ns and 2 allocations for today's layer grinder, and
  28.7 ns per try on the lanes. The node does not grind leveled layers
  yet. Step 4 must port the lane and GPU grinders to them (O1.1 to O1.3,
  G9.5), or layer grinding gets about 10 times slower.
- **The node did not get slower.** The quick 64-node simulation took
  22 s on both sides. In 10 churn cluster runs on each side, every run
  agreed. Both sides have a long tail of runs near 60, 120 and 240 s,
  one or more weight checks apart, as in earlier rounds. The medians
  are 43 s on the base and 57 s on main, which is within that spread.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree, and the runs alternated base and
main.

### The claim check, before and after D237 (O8.3)

The setup is the same as in ORANGE-058: a copy that counts what
`verifyClaims` asks for and receives (kept outside the branch), and a
node chasing a heavier rival run with no layers on its entries. "Bare"
entries hold no transactions; "payment" entries hold one each.

| Rival run | Before D237: requests, asked, received, bytes | After D237: requests, asked, received, bytes |
| --- | --- | --- |
| 100 payment entries | (layers beat first) | 1, 16, 16, 5.6 KB |
| 1,000 bare | 1, 492, 492, 43 KB | 1, 16, 16, 1.4 KB |
| 1,000 payment | 1, 288, 288, 77 KB | 1, 16, 16, 5.6 KB |
| 4,100 bare | 1, 2,034, 512, 45 KB | 2, 48, 48, 4.2 KB |
| 4,100 payment | 1, 1,667, 512, 70 KB | 5, 496, 496, 71 KB |

The entries are still fetched again with the history afterwards. That
is ORANGE-058 P2, which Grey has put off until step 6.

### New benchmarks (added on this branch)

Step 3 added no benchmarks, so this branch adds them:
`BenchmarkCreditEntryTry`, `BenchmarkPoolEntryTry`,
`BenchmarkPoolEntryBuild`, `BenchmarkHeadRootInitial`,
`BenchmarkHeadTreeSet`, `BenchmarkHeadProof` and
`BenchmarkGrindLeveled`. Figures are medians of 4 runs on main, then
3 runs with the prototype.

| Benchmark | Main | Prototype | Today's equivalent |
| --- | ---: | ---: | ---: |
| CreditEntryTry sha512-256, 1 tx | 816 ns | 490 ns | BuildTry 333 ns |
| CreditEntryTry sha512-256, 16 txs | 1,676 ns | 282 ns | BuildTry 344 ns |
| CreditEntryTry sha512-256, 256 txs | 18,346 ns | 299 ns | BuildTry 339 ns |
| CreditEntryTry sha256, 256 txs | 6,374 ns | 99 ns | BuildTry 110 ns |
| CreditEntryTry blake3, 256 txs | 4,212 ns | 828 ns | BuildTry 747 ns |
| PoolEntryTry, 32 credit entries | 1,098 ns | 141 ns | |
| PoolEntryBuild, 32 entries (head root, 1 try) | 145 µs | 120 µs | |
| HeadTreeSet, pool 32 / 1,024 / 65,536 | 1.9 / 3.5 / 5.1 µs (25 / 45 / 69 allocs) | | |
| HeadRootInitial, pool 32 / 1,024 / 65,536 | 34 µs / 1.0 ms / 65 ms | | |
| HeadProof make / check, pool 32 | 91 ns / 2.0 µs | | |
| HeadProof make / check, pool 65,536 | 168 ns / 4.9 µs | | |
| GrindLeveled sha256 / sha512-256 | 287 / 566 ns, 5 allocs | | Grind 176 / 433 ns, 2 allocs |

The initial tree of a pool of 65,536 allocates 41 MB to build about
4 MB of tree and heads. This only matters for very large pools.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Only these three moved
by more than both 10% and their own spread: Extend +24% (spread 21%),
HandleTxParallel with 1 peer +16% (spread 15%), and Switch at depth 100
−11%. Step 3 changed none of those paths except the tid and address
tags, which are two bytes shorter than before. Extend and HandleTxParallel
moved by about as much as their spread, as they did in Round 2, and are
rechecked in Round 4. The repaired `BenchmarkSwitch` (P4 of ORANGE-058)
runs again at every depth: 7.3 µs, 34 µs and 236 µs at depths 1, 10
and 100.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 10, alternating.

| Build | Agreed after (s), sorted | Median |
| --- | --- | ---: |
| Base `f9f26c0` | 6, 6, 7, 17, 26, 60, 61, 113, 116, 243 | 43 |
| Main `47add8c` | 0, 1, 3, 3, 54, 60, 70, 179, 236, 242 | 57 |

Every run agreed. Seed 8 took about 240 s on both sides.
`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 22.4 and
22.6 s on the base, and 22.4 and 22.0 s on main.

## Proposals

### P1. Midstate grinding in the credit and pool entry builders (prototyped here)

`credit.Build` and `poolentry.Build` make a grinder for the prefix once,
with `hash.GrinderFor(s.Params().HashID)(tag, prefix)`, then hash only
the nonce on each try, as `entry.BuildWith` does. The bytes hashed are
the same, so no hash changes: the vectors pass, and a check that every
hash function gives `e.Hash(s)` for a found nonce passes. The figures
are in the table above. Not consensus.

### P2. Many workers for the entry builders (O1.4)

G7.3 asked to port the parallel nonce search from `entry.BuildWith`.
Both new builders still search with one worker. Today's builder runs
twice as fast on 4 workers (57 against 110 ns a try). Port it when the
node starts building credit entries (step 5), with the same
`tried` counter for `poon work` rates. Not built.

### P3. Lane and GPU grinders for leveled layers before step 4 uses them (O1.1 to O1.3)

`GrindLeveled` hashes each try from scratch and allocates 5 times. The
input is 8 + 1 + 32 + 8 = 49 bytes, one block, so the lane kernels
still apply. The nonce is now at bytes 41 to 48 instead of 32 to 39.
The node must not switch layer grinding to `GrindLeveled` until the
lane kernels and the OpenCL kernel take the new layout, or layer tries
get about 10 times slower (28.7 ns on the lanes against 290 ns).
Orange will time it in step 4, and GPU tests go through the owner's
computer.

### P4. Fewer allocations in the head tree (small)

`Heads.Set` allocates 4 times per hash (25 times per change in a pool
of 32), because `hash.Func` takes its parts as slices. A fixed buffer
for the leaf and node inputs would halve the cost of a change. It is
small next to checking a credit entry, so it can wait until step 4
puts the tree on the hot path. Not built.

## Harness

`/mnt/project-files/node-testing/orange-cs-r3/` holds the run scripts,
cluster summaries, simulation outputs, all benchmark outputs (main,
base and prototype), and the claim-cost instrumentation for the new
`verifyClaims`.
