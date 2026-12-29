# ORANGE-088: pool size sweep (S9-07); the CPU cost per payment does not depend on pool size, and small pools cost more in bytes, messages and memory

| Field | Value |
| --- | --- |
| Status | Measured only; nothing prototyped. Grey decides |
| Based on | `main` @ `2adf6ca` (R76 A, after S9-05 #855) |
| Area | `pkg/poolentry` (head table), `pkg/creditpool`, `pkg/sim` (credit load), `pkg/cli` (`series new`), `pkg/nodepolicy` (`pool_ceiling`), `pkg/policy` (witness list) |
| Effort | Measurements only: three gated measurement tests (`ORANGE088=1`) |
| Labels | P1 backlog (CLI default, not node policy), P2 backlog (node policy default), P3 note (simulator check), P4 note (fixed cache size) |
| Decided by | Grey (P2 moves a node-policy default) |

Source Round 76, Part C. This is Orange's step 9 item S9-07 (G24.3), run
once S9-05's simulator was on the credit path. The Grey lead agreed the
timing in the warm-up. It covers two things. First, pool size against
throughput, with one credit entry per credit per pool entry (the PP 8
cap). Second, the head table's memory and build time per followed pool
(D243).

## Summary

- **Pool size doesn't change the CPU cost per payment.** Taking in a
  full height costs the receiver 13 to 20 µs per payment at every pool
  size from 4 to 1,024, when the node already checked the payment's
  witness on arrival. It costs 64 to 85 µs per payment cold, as in a
  catch-up, where the signature check is most of it. A builder's pool
  entry costs 4 to 9 µs per credit entry it includes. That rises slowly
  with the head tree's depth.
- **Pool size doesn't change how many payments are included either.**
  In the simulator, with the same 256 credits, payments and builders,
  98 to 99% of payments were included at every pool size from 8 to 128.
  With the PP 8 cap, throughput comes from how many credits there are
  and how often pool entries are made, not from how they are grouped.
- **Pool size changes overhead and latency.** Network messages per
  included payment fall from 2,058 at pool size 8 to 747 at 32 and 388
  at 128. Pool entries per included payment fall from 20 to 14 to 6.
  Each pool entry carries 140 fixed bytes, which is 59 B per credit
  entry at size 4, 35 B at 32 and 32 B at 1,024. Against that, a single
  pool entry takes longer to build and check as the pool grows: 0.2 ms
  plus 0.5 ms at 32, and 9 ms plus 19 ms at 1,024. Head proofs grow
  32 B with each doubling.
- **Head table per followed pool (D243): 64 B per credit plus a fixed
  part.** A pool of 32 takes 73 B per credit (2.3 KiB) and builds in
  27 µs. A pool of 1,024 takes 64 KiB and builds in 0.8 ms. A pool of
  2^20, which `pool_ceiling` allows by default, takes 64 MiB and builds
  in 0.75 to 0.84 s. Setting one credit's head costs 1.2 µs at size 4,
  2 µs at 32 and 5 to 6 µs at 2^20. Payments held after inclusion take
  about 2 KB each, whatever the pool size.
- **P1: `poon series new` defaults `-pool-size` to 4**, the test example's
  value (`testutil.ExampleParams`), not the default series' 32. At 4,
  every cost that scales as one over the pool size is at its worst.
- **P2: the `pool_ceiling` default of 2^20** lets a pool's first item
  build a 64 MiB head table in 0.8 s, on the path that takes the item in.
- **P3 (note): the credit load's `Agree` check counts an equal-weight tie
  as a disagreement.** TE 5.3 keeps the held history on a tie, so this is
  not a bug in the node.
- **P4 (note): the per-series witness list holds a fixed 16,384
  entries.** Above that, a payment's signature is checked a second time
  when its credit entry arrives, at 4 to 5 times the cost.

## Measurements

The machine is a 4 vCPU Xeon (SHA-NI, AVX-512) running Go 1.27.4. Jobs
ran one at a time, twice each, and both runs are in the harness. The
tables give run 1, with run 2 in brackets where it differs by more than
10%.

### Pool size against the cost of one height at the PP 8 cap

Test: `TestOrange088PoolSizeSweep` in `pkg/creditpool`. Each test pool is
a series with one pool of that size. Every height includes one credit
entry for every credit, each holding one payment, so a pool of P takes P
payments per height. Each size covers 8,192 payments (and at least 4
heights), which stays under the witness list. The columns are:

- **Build:** `poolentry.Build` for the height's pool entry (minimum
  strength 0).
- **Receive:** `AddCreditEntry` for each credit entry, then `AddPoolEntry`,
  best of 3 on a fresh pool set. "Warm" means the series already holds
  each witness; "cold" means a fresh copy of the series.
- **PE bytes:** `Entry.Size()`.
- **Heap:** the heap held by one followed pool after all the heights,
  per payment.

| Pool size | Build per pool entry | Build per credit entry | Receive per height (warm) | Receive per payment, warm | Receive per payment, cold | PE bytes | PE bytes per credit entry | Heap per payment |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 4 | 15 µs | 3.8 µs | 76 µs | 19.0 µs [16.6] | 72 µs | 236 | 59.0 | 2,169 B |
| 8 | 44 µs | 5.5 µs | 147 µs [108] | 18.4 µs [13.4] | 81 µs [68] | 364 | 45.5 | 2,075 B |
| 16 | 97 µs | 6.1 µs | 249 µs | 15.6 µs | 85 µs | 620 | 38.8 | 2,027 B |
| 32 | 212 µs | 6.6 µs | 485 µs | 15.2 µs [17.5] | 72 µs | 1,132 | 35.4 | 1,994 B |
| 64 | 421 µs | 6.6 µs | 1.03 ms | 16.0 µs | 76 µs [64] | 2,156 | 33.7 | 1,993 B |
| 128 | 869 µs | 6.8 µs | 2.17 ms | 17.0 µs | 74 µs | 4,204 | 32.8 | 2,019 B |
| 256 | 1.86 ms | 7.3 µs | 4.65 ms | 18.2 µs | 70 µs | 8,300 | 32.4 | 2,058 B |
| 512 | 4.27 ms | 8.3 µs | 8.70 ms | 17.0 µs | 69 µs | 16,492 | 32.2 | 2,115 B |
| 1,024 | 9.27 ms | 9.1 µs | 18.7 ms | 18.3 µs | 77 µs | 32,876 | 32.1 | 2,200 B |

On the receiver, about half of each height is credit entries and half is
the pool entry. At 32, for example, that is 236 µs and 249 µs. Every
credit entry was 343 to 347 B with one payment.

Without the warm witness list, the receive cost was much higher. A first
run held every size at 32 heights, which put 32,768 payments through a
16,384-entry list at size 1,024. That run read 72 to 86 µs per payment
at 1,024, against 15 to 21 µs at 512 and below. The profile was 66%
`ed25519.Verify` under `policy.CheckCached`: the witness list had
cycled. That is P4. It is why the sweep stays under 8,192 payments and
gives the cold case as its own column.

### Head table per followed pool (D243)

Test: `TestOrange088HeadTable`. The columns are:

- **Build:** `poolentry.HeadsOf`, the initial table and tree.
- **Heap:** per table, from eight tables held at once.
- **Set:** one credit's head set, with its leaf and path.
- **Proof:** the head proof's sibling bytes.

| Pool size | Depth | Build | Heap | Heap per credit | Set | Proof |
| --- | --- | --- | --- | --- | --- | --- |
| 4 | 2 | 3.9 µs | 480 B | 120 B | 1.2 µs | 64 B |
| 8 | 3 | 6.6 µs | 752 B | 94 B | 1.4 to 1.6 µs | 96 B |
| 16 | 4 | 12.5 µs | 1,296 B | 81 B | 1.7 µs | 128 B |
| 32 | 5 | 27 µs | 2,336 B | 73 B | 1.9 to 2.2 µs | 160 B |
| 64 | 6 | 49 µs | 4,430 B | 69 B | 2.0 to 2.2 µs | 192 B |
| 128 | 7 | 106 µs | 8,528 B | 66.6 B | 2.4 to 2.6 µs | 224 B |
| 256 | 8 | 186 to 216 µs | 16.4 KiB | 65.4 B | 2.6 to 3.0 µs | 256 B |
| 1,024 | 10 | 0.77 to 0.87 ms | 64.4 KiB | 64.4 B | 3.2 µs | 320 B |
| 4,096 | 12 | 3.0 ms | 256 KiB | 64.1 B | 4.0 µs | 384 B |
| 65,536 | 16 | 50 to 52 ms | 4.0 MiB | 64.0 B | 4.8 to 5.1 µs | 512 B |
| 1,048,576 | 20 | 0.76 to 0.84 s | 64.0 MiB | 64.0 B | 5.0 to 6.5 µs | 640 B |

A followed pool's head table is built on the first item of that pool
the node takes in (`creditpool.(*Series).pool` calls `poolhist.New`).
Each held batch version (`credit.keep_versions`, 4 by default) has its
own pool ids, so it has its own tables for the pools it touches.

### Simulator: the same network at pool sizes 8 to 128

Test: `TestOrange088SimPoolSize` in `pkg/sim`. It runs
`sim.CreditLoad(seed, DefaultNet(), s, 100, 60 s)`: 16 nodes, 4
builders, a pool entry every 2 s and a layer every 0.5 s, 256 credits
in every series, and a payment every 100 ms. Each figure averages seeds
1 to 3. The counts are summed over all 16 nodes.

| Pool size | Pools | Sent | Included | Pool entries | Credit entries | Messages | Messages per included payment | Pool entries per included payment | Simulator run time |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8 | 32 | 581 | 573 | 11,547 | 16,944 | 1,179,934 | 2,058 | 20.1 | 6.0 s |
| 16 | 16 | 586 | 576 | 10,165 | 17,419 | 690,793 | 1,199 | 17.6 | 3.7 s |
| 32 | 8 | 583 | 575 | 7,856 | 16,229 | 429,322 | 747 | 13.7 | 2.3 s |
| 64 | 4 | 586 | 580 | 5,840 | 17,179 | 303,465 | 523 | 10.1 | 1.8 s |
| 128 | 2 | 586 | 579 | 3,387 | 16,101 | 224,341 | 388 | 5.9 | 1.4 s |

Credit entries stay flat, because there is one for each paid credit at
each height. What falls with pool size is the pool entries and the
layers on them. Each builder builds one pool entry for each pool it
builds in every period, so smaller pools mean more pool entries to
flood, weigh and layer for the same payments. Conservation held in all
15 runs. `Agree` held in 14: see P3.

## Reading the curves

- **Throughput.** Under PP 8, a credit moves by at most one credit entry
  per pool entry of its pool. So a series' rate is about its paid
  credits times the pool entry rate, and the pool size doesn't enter.
  The CPU cost per payment is flat too, at 13 to 20 µs warm and 64 to
  85 µs cold. A node's payment throughput therefore doesn't depend on
  the pool size between 4 and 1,024.
- **What small pools cost.** More pool entries, more messages and more
  layers per payment (5x from 8 to 128), more pool entry bytes per
  credit entry (1.8x from 4 to 1,024), and more head-table memory per
  credit (120 B against 64 B).
- **What large pools cost.** Each pool entry takes longer to build and
  check (28 ms for both at 1,024 against 0.7 ms at 32), and its bytes
  grow (33 KB at 1,024). Each followed pool holds 64 B per credit even
  when only one credit moves. Head proofs grow 32 B with each doubling.
- **The default series' 32** sits at the knee. Pool entry overhead per
  credit entry is within 10% of its floor, messages per payment are
  2.75x lower than at 8, a pool entry builds and checks in under 1 ms,
  and a head table is 2.3 KiB. This sweep gives no reason to change
  it. It couldn't anyway, because the default series' parameters are
  pinned (S9-08).

## Proposals

### P1: `poon series new` defaults `-pool-size` to the default series' value (backlog)

`seriesNew` in `pkg/cli/crypto.go` takes its flag defaults from
`testutil.ExampleParams()`: pool size 4, 2 pools a batch and 1 batch.
Those numbers were picked to keep tests small. A series made without
`-pool-size` therefore gets pool size 4, where the table above has every
1/P cost at its worst: 59 B per credit entry of pool entry overhead,
120 B per credit of head table, and in the simulator's trend about 3x
the messages per payment of 32.

The proposal is to take the pool size default from `series.Reserve`'s
parameters (32). The batch defaults could come from there too, if Grey
agrees. This is a CLI default for new series only. Existing series and
their ids don't change, and no consensus rule, wire form or node policy
is touched. Tests that rely on the example values pass
`-pool-size 4` explicitly. Not prototyped: the docs and help that print
the default need checking with `TestDocsNameRealCommands`.

### P2: lower `pool_ceiling`'s default from 2^20 to 2^16 (backlog; node policy)

`BoundPoolCeiling` is `{pool_ceiling, 1024, 1<<30, 1<<20}`. At the default,
one pool's head table is 64 MiB and takes 0.76 to 0.84 s to build. That
build happens when the pool's first item is taken in, under the
credit-pool lock that item takes. A series with pools of 2^20, followed
whole (one section in D427's budget), costs that per touched pool, and
again per held version (4 by default). Nothing bounds the total.

At 2^16 a table is 4 MiB and builds in 50 ms. The proposal keeps the
floor (1,024) and ceiling (2^30) and moves only the default, so an
operator who wants larger pools sets `pool_ceiling`. As D239 says for
this limit, a series over it is not followed: a lack of information,
never a verdict on a history, with no depth limit and no refusal of a
heavier history. A total head-table budget (a settable MiB, with a floor
and ceiling) would bound the sum too. It is listed as an option, not
proposed, because it would need a rule for which pools to drop first.

### P3: the credit load's `Agree` treats an equal-weight tie as a disagreement (note, simulator)

`TestOrange088SimPoolSize` at pool size 32, seed 3, ended with node 4 on
tip `e43b40f1…` of pool 7 and the other 15 nodes on `5f2474d2…`. Both
tips weighed 168,000. A further 600 s of settling changed nothing, with
an empty event queue. TE 5.3 (`poolhist` package doc) keeps the held
history on a tie, so this is the node behaving as designed. The problem
is that `PoolAgree` compares tips and `CreditLoad` reports `Agree` false.

`TestCreditLoadScenario` uses pool size 4 and seed 3, which don't hit a
tie, but another seed or size could. The proposal is to report ties
separately: all nodes on the same weight while their tips differ. The
other option is to keep the builders layering until the tie breaks.
`Agree` should stay strict for different weights. The diagnostic is in
the harness as `zz_o88diag_internal_test.go.txt`.

### P4: the per-series witness list is a fixed 16,384 (note)

`series.New` makes `policy.NewVerified(0)`, which is
`DefaultVerifiedSize = 1 << 14`, and nothing can set it. When more than
16,384 payments are taken between a payment's arrival and its credit
entry's arrival, the signature is checked a second time, at 64 to 85 µs
against 13 to 20 µs. One height of the default series' 1,024 pools, with
every credit paid, is 32,768 payments.

If that shows in a load run, make it a node-policy setting with a floor
and a ceiling. Each witness costs a 32 B key in the ring plus a map entry. No proposal yet, because the S9-24 whole-step test is the place
to see whether it matters.

## For Black

There are no code changes besides three measurement tests:

- `pkg/creditpool/orange088_test.go`
- `pkg/sim/orange088_test.go`

Each is skipped unless `ORANGE088=1`. No rule, byte form or default is
touched. P2 would move a node-policy default (`pool_ceiling`) and keep
its floor and ceiling. It only decides which series a node follows
(D239). P1 changes a CLI default for new series and touches no
consensus. P3 is about how the simulator reports a tie that TE 5.3
allows.

## Tests

- `ORANGE088=1 go test -v -run TestOrange088 ./pkg/creditpool/` (about
  2.5 min).
- `ORANGE088=1 O88_SEEDS=3 go test -v -run TestOrange088 ./pkg/sim/`
  (about 1 min).
- Settings:
  - `O88_SIZES`: comma list of pool sizes.
  - `O88_HEIGHTS`: heights per size; 0 means 8,192 payments.
  - `O88_PROF`: CPU profile prefix for the receive step.
  - `O88_CREDITS`: credits in the simulator run.

## Harness

`/mnt/project-files/node-testing/orange-cs-r76/`:

- `sweep.sh`, which runs the jobs in order with `bash`.
- `pool-1.txt` and `pool-2.txt`: the pool and head-table tables.
- `sim.txt`: the simulator table.
- `zz_o88diag_internal_test.go.txt`: P3's diagnostic.

Part log
round/part: R76 C
color: Orange
started / finished (UTC): 2026-11-29 05:30 / 05:41
waited (min): 0
base: origin/main 2adf6ca
items: S9-07 measured (its done test is this proposal); opened 2 backlog rows (P1, P2) and 2 notes (P3, P4)
labels: backlog 2, note 2; none in-round
rework: the first receive sweep read a cycled witness list at 1,024 (fixed by sizing each run under 8,192 payments and timing cold apart)
context: read ~70 KB, 0 compactions, fresh thread no
friction: the project folder is mounted noexec (scripts run with bash)
