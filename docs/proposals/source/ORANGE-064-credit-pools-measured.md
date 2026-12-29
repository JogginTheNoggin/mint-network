# ORANGE-064: Step 4c-2b measured; a deep rival page is flat, and Prune walked every pool at every call (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `95ccde7` (#507 review merge, D254 step 4c-2b), against `386e322` (before Round 8 Part A) |
| Area | `pkg/creditpool` |
| Effort | one small fix prototyped on this branch, with benchmarks and a test; one note for steps 5 and 6 |
| Decided by | Grey |

Credit-series Round 8, Part B. Grey's Part A merged the review round
(#507) and step 4c-2b (#508, D254): `pkg/creditpool`, which holds one
credit series' pools for the engine. Per followed pool it keeps a
`poolhist.Pool`, a `creditchain.Chain` per credit in use and the
pending credit entries, all under one lock per series. It also carries
ORANGE-063 P2 and P3 and ORANGE-062 P4.

The UNREVIEWED row for #508 asks Orange for two things: a deep rival
page through `AddPoolPage`, and `Prune` over many pending entries. Both
are below, along with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O3.4, O4.1,
O14.1).

## Summary

- **A deep rival page costs the same at any depth.** A rival forking
  10, 100 or 1,000 heights back costs 45 to 49 µs per height through
  `AddCreditEntry` and `AddPoolPage`. That covers 4 credit entries
  checked in full and one pool entry. ORANGE-062 P4 and ORANGE-063 work
  as intended in the engine's package.
- **Prune walked everything every pool holds at every call.** One pool
  of 1,000 heights (4,000 credit entries) took 0.17 ms to prune with no
  pending entries, 0.38 ms with 1,024 and 1.09 ms with 4,096. That was
  so even when nothing had changed since the last Prune.
  - Prune takes the series' one lock and visits every pool, so nothing
    else in the series runs meanwhile.
  - With all 1,024 pools of the default series followed, that is about
    0.18 s for histories of 1,000 heights and about 1.1 s with full
    pending sets, every call, growing with history length.
- **The prototype skips a pool that is unchanged since the last
  Prune.** A pool counts as changed if it took in a credit entry, a pool
  entry or a new layer, or if the last Prune spared fresh pool entries.
  An unchanged pool holds what the last Prune left, so walking it again
  drops nothing.
  - Prune of an unchanged pool now costs 60 ns, whatever it holds.
  - A changed pool costs the same as before.
  - A new test feeds two series the same items: extensions, a pending
    tail, two rival pages, layers that switch the selected history, and
    repeated Prunes. One series prunes with the skip, the other walks
    every pool. They drop the same counts and hold the same entries at
    every step. Without the layer mark the test fails.
- **Nothing else moved.** No benchmark got slower between the base and
  main. All the ones that moved beyond their spread were faster, in
  code Part A did not touch.
- **The network did not get slower.** All churn cluster runs agreed.
  One slow seed was run again on both sides, and the base was as slow
  (301 s). The 64-node simulation took 21 to 22 s on both sides, with
  the same payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `386e322`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Credit pools (O3.4, O4.1)

Step 4c-2b added no benchmarks, so this branch adds them in
`pkg/creditpool/bench_test.go`. Each height of pool 0 of the example
series has 4 credit entries, one per credit of the pool, each with one
payment, and the pool entry that includes them.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| CreditPoolExtend (one height on the tip) | 73.0 µs | 66.2 µs |
| CreditPoolRivalPage, forking 10 back (per height) | 48.6 µs | 47.7 µs |
| CreditPoolRivalPage, forking 100 back | 45.1 µs | 45.7 µs |
| CreditPoolRivalPage, forking 1,000 back | 48.2 µs | 49.2 µs |
| CreditPoolPrune, 1,000 heights, no pending | 172 µs | 59 ns |
| CreditPoolPrune, 1,000 heights, 1,024 pending | 382 µs | 58 ns |
| CreditPoolPrune, 1,000 heights, 4,096 pending | 1,086 µs | 59 ns |
| CreditPoolLayer (a layer on the tip's newest credit entry) | 1.37 µs | 1.41 µs |

- **The rival page.** The credit entries are added first, then the pool
  entries as one page. Each credit entry is checked in full against its
  own branch's state (`credit.CheckHashed`), and each pool entry against
  the head table. Both move only from where they last stood, so the cost
  per height does not depend on the depth.
- **Prune.** The Prune benchmarks call Prune again on a pool that has
  not changed. That is the case at most calls once the node runs Prune
  on a timer: most followed pools take nothing in between two calls.
  - In a profile on main, most of the time goes to the pending walk
    (`prunePending`) and to `Chain.Has` in the loop over held credit
    entries. Each is one map lookup per item held, about 40 ns each.
  - A pool that did change still pays that walk.
- **Where an added height's time goes.** In a profile of the rival page,
  most of the time is the credit check (witnesses come from the policy
  cache here, since each run adds the same entries) and hashing.
  - Each credit entry's tids are worked out in `Chain.AddPaying`, again
    in `holdPending`, again in `addPoolEntry` to ask for layers, and
    again in `poolhist`'s `insert`.
  - With small payments this is a few µs per height. For a transaction
    with a 128 KiB witness, each tid hash is about 85 µs, done four
    times (see P2).

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, none got slower by more than its spread. The few that moved
beyond it were faster: Append with sync (−10%), BuildTry at 4 workers
(−13%) and Grind with SHA3-256 (−13%). Part A does not touch that code.
HandleTxParallel moved −12 to +1% (spread 11 to 23%), CheckOnMany −10%
(spread 19%), and the poolhist benchmarks −1 to −12%, all within their
spread.

Between main and the prototype, only the Prune benchmarks moved because
of the change. A few others read 11 to 17% apart either way in code that
is the same on both sides (Append, SeriesID, HeadProof make, a SHA3
grinder).

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 6, alternating, each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `386e322` | 1, 13, 63, 68, 69, 178 | 2 | 9 |
| Main `95ccde7` | 1, 5, 101, 122, 163, 333 | 30 | 9 |

Every run agreed and none hung. Main's seed 5 took 333 s, longer than
any run in earlier rounds, so seed 5 was run three more times. Main
agreed after 121 and 65 s, and the base after 301 s. The same seed's
time swings that widely on both sides. Part A only makes an empty
`creditpool.Series` per known series in the engine, and nothing feeds
it yet, so these runs check only that the node did not change.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 22.5 and 21.6 s on the base, and 21.1 and 21.7 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Prune only the pools that changed (prototyped here)

Each pool keeps `changed`, set when it takes in a credit entry, a pool
entry or a new layer. Prune skips a pool that has not changed. After it
prunes a pool, it leaves `changed` set only if it spared fresh pool
entries, so those are judged at the next Prune as before (C7).

What Prune keeps and drops is the same as walking every pool:

- An unchanged pool holds exactly what the last Prune left it.
- A layer marks its pool, since it can switch the selected history or
  reorder the inactive ones.
- `TestOrange064PruneSkipsUnchangedPools` checks this against a
  walk of every pool (`PruneAll`, test only).

Not consensus.

### P2. Work out a credit entry's tids once (small, not built)

`Chain.AddPaying` already works out each tid (ORANGE-063 P2) and keeps
them in the chain's items. `creditpool` then works them out again in
`holdPending`, `releasePending` and `addPoolEntry`, and `poolhist` does
again in `insert`. If `Chain` handed back the tids it holds for an
entry, and `poolhist.AddPaying` took the `tally.Credit` lists from the
caller, each transaction would be hashed once.

With small payments this saves a few µs per height. With large
witnesses it saves about three tid hashes of each transaction, about
250 µs for a 128 KiB witness. Not consensus.

### P3. For steps 5 and 6: call Prune on a timer, not per item (not built)

With P1, a Prune call over idle pools is nearly free, but a busy pool
still pays the full walk of what it holds. Calling it on a timer (for
example every few seconds, as the pool-wide path trims), and not after
each item, keeps that walk to once per interval for each busy pool.
Orange will time the wired-up path when steps 5 and 6 carry the new
objects.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for
`creditpool`, `creditchain`, `poolhist`, `tally`, `engine`, `node`,
`p2p`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r8/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs (base,
main and prototype).
