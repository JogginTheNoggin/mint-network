# ORANGE-083: R27 measured; the chase takes deep histories in a second, but a pool entry waiting on many credit entries doubled its copies with each one that came, and a roll step's cost varied 88-fold (both fixed here)

| Field | Value |
| --- | --- |
| Status | P1 and P2 merged (R28, #625); P3 backlog |
| Based on | `main` @ `45afc66` (#622: ORANGE-082 P1 and P2, BLUE-077's node-wide step budget, D297, and Black's C19 next-second rule), against `c1cd792` (main before #622) |
| Area | `pkg/p2p`, `pkg/poolhist` |
| Effort | two fixes prototyped on this branch, with a test, two measurement tests and a benchmark |
| Labels | P1 in-round, P2 in-round, P3 backlog |
| Decided by | Grey |

Credit-series Round 27, Part B. Grey's Part A merged #622:

- ORANGE-082 P1: the chase takes an entry as it is kept, at
  `p2p.chase_items_per_second`. ORANGE-082 P2: queues for the
  entries kept.
- BLUE-077 (D297): the chase's free re-takes draw their roll steps
  from one node-wide budget, `p2p.chase_steps_per_second` (default
  200,000). A roll larger than what is left of a second is held for
  the next second, and no other re-take spends until it is tried
  (Black's C19).

## Summary

- **Deep histories now come in about a second.** A node with a revert
  budget of 1 takes a first history of 1,000 pool entries from a raw
  peer in 0.90 s, and a heavier rival of 1,258 after 1.23 s, using
  0.35 to 0.40 s of CPU. Before #622 it took 10 s for every 100 entries
  (a first history of 500 took 49.8 s), and 700 or more did not come in
  within 60 s.
- **A pool entry waiting on many credit entries doubled its copies
  with each one that came (P1, in-round, prototyped).** A pool entry
  missing n credit entries waits under the ask for each. When one
  comes, the pool entry is taken in again and waits again on all those
  still missing, including the asks it already waits under. So its
  copies double with every credit entry that comes, until the peer's
  bounds stop them. A pool entry of 32 credit entries, its credit
  entries arriving one at a time, was checked about 54,000 times
  instead of 32. On a real run 3,021 copies of one pool entry filled
  that peer's 4 MiB of waits, and its last credit entry was dropped.
  Any peer can do this with one pool entry and its credit entries. An
  honest peer that answers each credit entry ask in its own message
  does it too. The base has the same bug. With P1, RED-185's
  alternating sender at 32 credit entries a pool entry takes 4.2 s
  and about half a core, against 15.5 to 16.4 s and 1.47 cores on main.
- **A roll step's cost varied 88-fold with the pool (P2, in-round,
  prototyped).** `poolhist.RollCost` counted pool entries, but a roll
  reverts and sets one head for each credit entry in each pool entry.
  So a step cost 0.8 µs with one credit entry a pool entry and 75 µs
  with 32. At 32, the default 200,000 steps a second allows 15 s of
  work a second, so the step budget does not bound the chase: with P1
  alone, the alternating sender held the work loop at 99% of a core.
  With P2, a pool entry counts one step plus one for each of its credit
  entries, as `creditchain.RollCost` already counts each entry and each
  transaction. A step then costs 0.35 to 2.3 µs at every pool size, and
  the same sender gets 52% of a core.
- **Nothing else moved.** Catch-up, fan and line runs are unchanged.
  See the benchmarks, clusters and simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `c1cd792`. Each run was repeated
3 times, and every package's benchmarks twice; ranges are given.

### Deep histories from a low-budget peer (`TestOrange083Adoption`, `ORANGE083=1`)

A node with a revert budget of 1 and an inbox of 32,768 takes a first
history of the size shown from a raw peer, pushed once and as fast as
the peer can. The raw peer then pushes, once, a heavier rival forking
at the pool root, each pool entry with one credit entry. Pool entry
weight follows each hash's strength, so a rival 8 entries longer is
not always heavier: each rival is about a quarter longer than the
first history (an earlier rival of 708 over 700 was lighter and stayed
unselected on every build). Times are from the first push of each.
The CPU is for the whole test process.

| First history | Rival | Base: first, rival | Main: first, rival, CPU | Prototype: first, rival, CPU |
| ---: | ---: | --- | --- | --- |
| 3 | 11 | 80 ms, 1.00 s | 5-6 ms, 5-6 ms, 2-5 ms | 6 ms, 5-6 ms, 2 ms |
| 100 | 108 | 9.78 s, 10.70 s | 13-17 ms, 95 ms, 22-26 ms | 14-18 ms, 90-94 ms, 22-26 ms |
| 300 | 308 | 29.8 s, 30.6 s | 0.20 s, 0.30 s, 70-78 ms | 0.20 s, 0.30 s, 66-76 ms |
| 500 | 508 | 49.8 s, 50.6 s | 0.40 s, 0.50 s, 0.12 s | 0.40 s, 0.49-0.50 s, 0.11 s |
| 700 | 883 | not in 60 s | 0.60 s, 0.86 s, 0.20 s | 0.59-0.61 s, 0.86 s, 0.18-0.19 s |
| 1,000 | 1,258 | not in 60 s | 0.90 s, 1.23 s, 0.37-0.40 s | 0.90 s, 1.23 s, 0.35-0.38 s |

The base keeps entries over the budget but takes them in only on a
tick of 100 ms, 10 a second: 601 had been kept when the 60 s ran out.
Main and the prototype keep every entry and roll each through the
chase within the step budget.

### RED-185's alternating sender (`TestOrange083Alternating`, `ORANGE083ALT=1`)

A raw peer with a revert budget of 1 pushes two branches of the depth
shown, forking at the pool root. Each pool entry carries one credit
entry for every credit of a pool of the size shown. The peer then
pushes 32 more on each branch in turn, so each roll goes down one
branch and up the other. Every entry is over the budget, so the chase
takes it in free. Each is sent once the one before it is held. The
raw peer answers no asks, so a pool entry not held after a second is
sent again, as an honest peer would answer the ask for it. It happened
once a run, in every build, in the 32-credit case. The time and CPU
cover the 64 turns.

| Depth, credits | Base | Main | Prototype |
| --- | --- | --- | --- |
| 100, 32 | 19.1-19.2 s, 21-23 s CPU (110-118%) | 15.5-16.4 s, 23-24 s CPU (147-148%) | 4.16-4.18 s, 2.1-2.2 s CPU (51-53%) |
| 300, 4 | 12.8 s, 1.1 s CPU (8-9%) | 0.76-0.77 s, 0.44-0.49 s CPU (57-64%) | 0.90-0.92 s, 0.46-0.47 s CPU (51-52%) |
| 300, 1 | 12.8 s, 0.70-0.72 s CPU (5-6%) | 0.16 s, 81-96 ms CPU (52-61%) | 0.16 s, 85-91 ms CPU (54-58%) |

At 32 credit entries a pool entry, base and main spend most of the
time re-checking copies of the waiting pool entry (P1). A profile of
main shows 786,454 calls of `creditpool.addPoolEntry` for 68 pool
entries in a shorter run. With P1 alone, the same 100/32 run took
2.25 s at 99% of a core: the step budget did not bind (P2). With both,
it binds at 200,000 steps a second, about half a core. At 4 credit
entries the prototype is 18% slower than main, because each roll now
counts 5 steps per pool entry instead of 1.

### What a roll step costs (`BenchmarkOrange083RollStep`)

`poolhist` with two branches of the depth shown, forking at the pool
root, and new pool entries added on each in turn. Each pool entry has
one credit entry per credit of the pool shown. The time per step is
the time per `Add` divided by its `RollCost`.

| Credits a pool entry | Depth | Main: steps an add, per step | Prototype: steps an add, per step |
| ---: | ---: | --- | --- |
| 1 | 100 | 261, 0.85 µs | 523, 0.35 µs |
| 1 | 1,000 | 2,061, 0.79 µs | 4,123, 0.43 µs |
| 4 | 100 | 261, 6.4 µs | 1,306, 1.36 µs |
| 4 | 1,000 | 2,061, 5.8 µs | 10,306, 1.22 µs |
| 32 | 100 | 261, 75 µs | 8,622, 2.28 µs |
| 32 | 1,000 | 2,061, 71 µs | 68,022, 2.21 µs |

The time per add is the same on both. Only the count changes. A
profile puts most of a step in `poolentry.(*Heads).Set` and `Revert`,
which hash the head table's Merkle path again for every head moved
(P3).

### One late host catching up, three upstream peers, a line

Nothing here is over a budget, so the chase is not used.

| Run | Main | Prototype |
| --- | --- | --- |
| Catch-up, 1,000, 4 MiB | 1.72-1.73 s, 0.80 MB | 1.72 s, 0.80 MB |
| Catch-up, 1,000, 64 KiB | 1.97-1.98 s, 1.45 MB | 1.97-1.98 s, 1.45 MB |
| Fan, 3 peers, 4 MiB | 1.72-1.73 s, 0.80 MB | 1.72-1.73 s, 0.80 MB |
| Fan, 3 peers, 64 KiB | 1.97-1.98 s, 1.44 MB | 1.96-1.98 s, 1.44 MB |
| Line, 4 hosts, 120 behind | 0.96 s | 0.95-0.96 s |

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. #622 changes
only `pkg/p2p` and `pkg/nodepolicy`. Slower by more than 10% and more
than the spread: `From/batches=32/rivals=0` +17%,
`SetPoolsSelected/batches=32/rivals=16` +16%, `ChainStep/len=1000`
+14%, `Version/batches=100` +14%, `From/batches=32/rivals=16` +14%,
`BatchLayers/add/layers=1000` +12%, `CreditEntryTry/sha512-256/txs=16`
+11% and `From/batches=1024/rivals=16` +11%. Faster: 23, from 10% to
20%, among them `CheckAll/in_order` −20% and `Switch` −10 to −13%.
None is in code #622 changed; both directions are the machine's
spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it, and nothing
is kept for the chase.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `c1cd792` | 1, 1, 3, 126 | 4 |
| Main `45afc66` | 0, 3, 34, 240 | 8 |
| Prototype | 8, 23, 23, 32 | 3 |

Every run agreed and none hung. Main's seed 1 took 240 s, with 36
requests paced; the base's seed 2 took 126 s the same way. Neither #622
nor the prototype changes code the cluster runs, and the same seed
took 23 s on the prototype and 3 s on the base, so it is the bimodal
spread ORANGE-074 found on every build.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 21.8 and
22.9 s on the base, and 21.3 and 22.9 s on main. Every run agreed and conserved. Both sides sent and settled the same
payments (197/195, 196/195 and 199/196), with mean waits of 0.49 to
0.55 s.

## Proposals

### P1. Wait once under each ask (in-round, prototyped here)

In `pkg/p2p/creditask.go`, `keepWaiting` no longer keeps an item
under an ask it already waits under (`waitsOnLocked`: the same type
and bytes). It does the same for the batch-of ask. A pool entry
missing n credit entries waits once under each. As each comes it is
taken in again and waits under the rest, where it already is, so it is
checked n times in all. Node policy; not consensus.

In-round: one peer can trigger it with one pool entry and its credit
entries, at no cost beyond sending them. It fills that peer's wait
bytes (and the node's share of them) with copies, and the entries
pushed out are asked for again. An honest peer answering each ask in
its own message triggers it too.

Test: `TestAPoolEntryWaitingOnManyIsKeptOnceUnderEach`. A pool entry
waits on 32 credit entries, which then come one at a time. After each,
one copy waits under each still missing. In all it is taken in again
32 times. On main the first credit entry leaves 62 copies, and the
pool entry is taken in again 53,915 times.

### P2. Count a pool entry's roll steps by its credit entries (in-round, prototyped here)

In `pkg/poolhist/poolhist.go`, each held pool entry keeps its roll
steps from the root: its parent's, plus one, plus one for each of its
credit entries. `RollCost` returns the steps back to the fork and
forward, as `creditchain.RollCost` does with each entry and each
transaction. It still walks no pool entries. Node policy; not
consensus.

It changes the unit of two budgets. The chase's
`p2p.chase_steps_per_second` (D297) now bounds the chase at about
2.3 µs a step at most, about 0.46 s of CPU a second at the default.
The sender's revert budget (`tracking` `KindRevert`, 200,000 a minute)
now charges a rival's pool rolls about 1 + c times as much, where c is
the credit entries a pool entry carries. That is about 0.46 s of work
a minute at most. Before, at 32 credit entries a pool entry, it was up
to 15 s. A rival over it is kept for the chase, which takes it in
within the node-wide budget. The default may be raised if Grey wants
the old pool-entry allowance, but the step it counts now costs about
the same whatever the pool.

In-round: D297 is the fix for RED-185. At the default, the
alternating sender with full pool entries of 32 still filled the work
loop on main once P1 is fixed. The budget it set counted steps that cost
about 30 times what a step costs at one credit entry a pool entry.

Tests: `TestAddPayingDefersOverBudget` and `TestBlue057WeightsMatchTheSum`
are updated to the new count. Benchmark: `BenchmarkOrange083RollStep`.
Measurement: `TestOrange083Alternating`.

### P3. Hash the head table once per roll, not once per head (backlog)

Most of a roll step is `poolentry.(*Heads).Set` and `Revert`. Each
hashes the Merkle path from the head it moves up to the root. A roll
over k pool entries of c credit entries hashes k × c paths, where the
root is needed only once, when the pool entry is checked. Marking the
changed leaves and rebuilding the root once, at `Check`, would cut a
roll's cost several-fold at large pools. A speed improvement, not
prototyped; entered in `docs/backlog/source.md`.

## Tests

`go vet ./...` is clean and `go test -short ./...` passes. The new test,
the step 6k, BLUE-077 and ORANGE-082 tests, and the poolhist tests pass
under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r27/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
and the adoption, alternating, roll-step, catch-up, fan and line runs
(`e-adopt.txt`, `e-alt.txt`, `e-rollstep.txt`, `e-catchup.txt`,
`e-fan.txt`, `e-line.txt`).

- `ORANGE083=1 O83_LIGHT=l O83_N=n go test -run TestOrange083Adoption -v ./pkg/p2p/`
- `ORANGE083ALT=1 O83_DEPTH=d O83_CREDITS=c O83_EXTRA=e go test -run TestOrange083Alternating -v ./pkg/p2p/`
