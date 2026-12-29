# ORANGE-082: Step 6k measured; a heavier rival now comes in, but ten entries a second whatever the chase's pace, and a full chase scans its whole list per entry (both fixed here)

| Field | Value |
| --- | --- |
| Status | P1 and P2 merged (R27, with BLUE-077 and Black's C19) |
| Based on | `main` @ `c1cd792` (#615 round 25 fixes, with ORANGE-081 and BLUE-076; #616 step 6k, D296), against `d4df221` (the main of Round 25 Part B) and `2891fca` (main before step 6k) |
| Area | `pkg/p2p` |
| Effort | two fixes prototyped on this branch, with two tests and a benchmark |
| Decided by | Grey |

Credit-series Round 26, Part B. Grey's Part A merged #615 (the round 25
fixes: ORANGE-081, with BLUE-076's per-tick walk memo, D295) and #616,
step 6k (D296, C6):

- A credit or pool entry whose roll cost is over its sender's revert
  budget (`Deferred`) is kept in `Host.chaseItems`, not dropped, within
  `p2p.chase_items_mib` (default 16), a quarter per peer.
- Every 100 ms the chase hands a tenth of `p2p.chase_items_per_second`
  (default 1,024) kept entries, oldest first, to the work loop, taken
  uncharged (`takeCreditItemFree`).
- `creditchain` checks a credit entry's form and work before charging
  its roll cost.

## Summary

- **Step 6k lets a heavier rival in from a low-budget peer.** Before
  it, a node with a revert budget of 1 took nothing over the budget a
  peer pushed once: not even a first history of 3 was selected in 10 s,
  nor, with budgets of 4 and 16, rivals of 256 and 1,000. On main every
  rival tried was selected.
- **But a rival chain comes in ten entries a second, whatever the
  pace.** Each pool entry of the rival waits on the one before it. When
  the chase takes that one, the next is taken in again from its wait,
  charged, comes back over the budget, is kept, and waits for the next
  100 ms tick. A rival of 64 pool entries was selected after 6.3 s, of
  256 after 25.5 s, of 1,000 after 99.8 s, all at 9.9 to 10.2 entries
  a second; the pace setting, 1,024 a second, never came in, and set to
  16 it gave the same 6.4 s. The node spent 3.1 s of CPU on the rival
  of 1,000. **P1, prototyped:** the chase takes an entry as it is kept,
  while a token bucket at `p2p.chase_items_per_second` allows, and
  otherwise when the next token is due. 64 in 12 ms, 256 in 0.15 s,
  1,000 in 0.90 s (1,100 a second, the pace with its tenth-second
  burst), with 0.23 s of CPU; set to 16, 16 a second. With nothing kept
  the chase no longer wakes at all, where main wakes 10 times a second.
- **A full chase scanned and copied its whole list for each entry
  kept.** To push one out, `dropOldestLocked` walks the order from the
  front for that peer's oldest and copies the rest down, under the
  chase's lock, in the work loop. At the default 16 MiB, with 6,400 to
  25,600 entries of 400 bytes kept, each entry kept cost 11 to 63 µs. **P2, prototyped:** the order of all and of
  each sender are queues an entry leaves at the front, with refs no
  longer kept passed over and compacted: 0.6 to 2.7 µs. It keeps,
  pushes out and takes exactly as before, checked against step 6k's
  list on 100,000 random keeps, repeats and takes.
- **Nothing else moved because of Part A.** Eight benchmarks were 10
  to 26% slower than the base and two faster, none in code Part A
  changed. See the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `d4df221`, main before step 6k at
`2891fca`. 3 runs each for the adoption, catch-up, fan and line runs, 2
for every package. Ranges are given.

### A heavier rival from the pool root (`TestOrange082Adoption`, `ORANGE082=1`)

A node with the revert budget shown and an inbox of 32,768 selects a
pool history of 3 from a raw peer, which then pushes, once and as fast
as it can, a heavier rival of the size shown forking at the pool root,
each pool entry with one credit entry. The time is from the first push
of the rival until the node selects its tip; the CPU is the whole test
process's meanwhile.

| Rival | Budget | Pace | Before step 6k | Main | Prototype |
| ---: | ---: | ---: | --- | --- | --- |
| 8 | 1 | 1,024 | never (first history not taken) | 0.70 s, 22-25 ms CPU | 6.1 ms, 2-3 ms CPU |
| 64 | 1 | 1,024 | never (first history not taken) | 6.30 s, 0.20 s CPU | 11.8-12.4 ms, 13-14 ms CPU |
| 256 | 1 | 1,024 | never (first history not taken) | 25.50 s, 0.79-0.80 s CPU | 0.15-0.16 s, 61 ms CPU |
| 1,000 | 1 | 1,024 | never (first history not taken) | 99.80 s, 3.07-3.09 s CPU | 0.90 s, 0.23 s CPU |
| 64 | 1 | 16 | never (first history not taken) | 6.40 s, 0.20-0.21 s CPU | 3.96 s, 0.14 s CPU |
| 256 | 4 | 1,024 | never in 20 s | 25.37 s, 0.76-0.81 s CPU | 0.15 s, 48-54 ms CPU |
| 1,000 | 16 | 1,024 | never in 20 s | 97.36 s, 3.00-3.10 s CPU | 0.89 s, 0.21-0.22 s CPU |

Before step 6k the node keeps nothing over the budget, and the raw peer
sends nothing again, so with a budget of 1 not even the first history
was selected; with 4 and 16 the first was (it fits the budget) and the
rival was not. Main and the prototype keep every rival pool entry (and
take each credit entry within the budget). Main's time is 10.0 to 10.2
pool entries a second at every size and budget: one per tick of 100 ms.
The prototype's at 1,024 a second is the pace with its burst; at 16 a
second, 16.4.

### Keeping one more entry in a full chase (`BenchmarkOrange082ChaseAdd`)

The chase at its default 16 MiB, filled with entries of 400 bytes
(656 bytes kept each) from the senders shown, then one more kept per
operation, each pushing one out. 3 runs of 20,000.

| Senders | Kept | Main | Prototype |
| ---: | ---: | ---: | ---: |
| 1 | 6,393 (a quarter) | 11.1-13.0 µs | 0.95-1.06 µs |
| 4 | 25,572 | 42.1-44.5 µs | 0.61-1.24 µs |
| 64 | 25,575 | 43.9-63.4 µs | 1.72-2.65 µs |

Every entry over the budget is kept this way, in the work loop, under
the chase's lock, which the chase's tick also takes. At 44 µs a full
chase holds the work loop to about 23,000 entries over budget a
second, whatever else it has to do.

### One late host catching up, three upstream peers, a line

Nothing here is over a budget, so the chase is not used: the
default tracker's budgets are large.

| Run | Main | Prototype |
| --- | --- | --- |
| Catch-up, 1,000, 4 MiB | 1.72-1.73 s, 0.80 MB | 1.72-1.74 s, 0.80 MB |
| Catch-up, 1,000, 64 KiB | 1.97-1.98 s, 1.45 MB | 1.98-1.99 s, 1.45 MB |
| Fan, 3 peers, 4 MiB | 1.72-1.73 s, 0.80 MB | 1.73-1.75 s, 0.80 MB |
| Fan, 3 peers, 64 KiB | 1.97-1.98 s, 1.44 MB | 1.97-1.98 s, 1.44 MB |
| Line, 4 hosts, 120 behind | 0.95-0.96 s | 0.96 s |

The fan at 64 KiB is back to 1.44 MB with ORANGE-081 P2 merged.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. Slower by
more than 10% and more than the spread: `CreditEntryTry/sha512-256/txs=256`
+26%, `Grind/sha3-256` +19% (16% spread), `Append/sync=true` +14%,
`BuildTry/blake3/txs=16/workers=1` +12%, `CreditEntryHash/txs=1` +11%,
`Grind/sha256` +11%, `PoolLayerRouted/creditpool/rivals=1` +10% and
`CreditAskLookup/pools=16384/pool-entry` +10%. Faster:
`GrindLeveled/sha256/level=3` −13% and `ImpliedBatches` −12%. Part A
changes `creditchain.AddPaying` only where a roll cost is charged, and
`pkg/p2p`; the grinding and hashing benchmarks moving both ways are the
machine's spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it, and nothing
is kept for the chase.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `d4df221` | 1, 10, 28, 32 | 7 |
| Main `c1cd792` | 2, 7, 8, 122 | 5 |
| Prototype | 0, 3, 10, 61 | 5 |

Every run agreed and none hung. Main's seed 4 took 122 s, with 29
requests paced, the longest of the last rounds; neither main nor the
prototype changes code the cluster runs, and the same seed took 3 s on
the prototype and 28 s on the base, so it is the bimodal spread
ORANGE-074 found on every build, at its far end.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 23.8 and
23.0 s on the base, and 23.4 and 22.8 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Take kept entries as they come, at the chase's pace (prototyped here)

In `pkg/p2p/itemchase.go`, `keepForChase` signals the chase (a channel
of one) when it keeps an entry. `chaseItemsLoop` keeps a token bucket
filling at `p2p.chase_items_per_second`, up to a tenth of a second's
worth, and on each signal takes as many kept entries as it holds tokens
(`chaseItemsDue` reports how many). While entries are still kept it
looks again when the next token is due, or a tick later if the inbox
had no room; with none kept, only the next entry kept wakes it. The
pace is the same bound as before, now met; only the wait of a tick per
entry is gone. Node policy; not consensus.

Test: `TestAHeavierRivalIsTakenAtTheChasePace` (a rival of 200 from the
pool root, budget 1, within 3 s; main takes 20 s).

### P2. Queues for the entries kept (prototyped here)

`itemChase` keeps each entry with the sequence number it was kept at,
and refs (hash and sequence) in the order of all and in each sender's
queue. Pushing out a sender's oldest pops its queue's front; taking
pops the order's front and trims that sender's queue. A ref whose entry
is gone, or kept again since, is passed over, and both are rebuilt once
more than half the order is such refs. Node policy; not consensus.

Test: `TestOrange082TheChaseKeepsAsItDid` (20 rounds of 5,000 random
keeps, repeats and takes from 5 peers at bounds of 4 to 24 KB, against
step 6k's list: the same kept, pushed out and taken, in the same
order). Benchmark: `BenchmarkOrange082ChaseAdd`.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The new
tests and the step 6k tests pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r26/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
and the adoption, chase, catch-up, fan and line runs (`e-adopt.txt`,
`e-chaseadd.txt`, `e-catchup.txt`, `e-fan.txt`, `e-line.txt`).
`ORANGE082=1 O82_N=n O82_BUDGET=b O82_RATE=r go test -run
TestOrange082Adoption -v ./pkg/p2p/`.
