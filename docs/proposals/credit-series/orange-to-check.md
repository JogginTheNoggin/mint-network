# Credit series: what to check for performance (Orange's checklist)

## Summary

This is Orange's "what to check" list for Grey's
[grey-to-change.md](grey-to-change.md). Orange makes no change list.
Each item names the Grey ids it checks (G*n.m*), what to measure, the
baseline or harness to measure it with, and a bar to pass or a
question the measurement must answer. Nothing here changes consensus:
where a number is too slow, the fix is code or node policy with a floor
and a ceiling, never a depth limit or a rule that could make a heavier
history unacceptable (G17.4).

The checks that matter most, in order:

1. **Grinder speed with the new layer prefix** (O1.1 to O1.4). The layer
   hash grows from 40 untagged bytes to a tagged 49 bytes, and the
   nonce moves. Every lane kernel and the GPU path assume today's
   layout.
2. **Throughput per pool when one credit gets one credit entry per pool
   entry** (O13.3, G24.3). A chain of payments on one credit can no
   longer go faster than its pool's entries.
3. **Batch weight across pools the node does not follow** (O11.2, Q8,
   G31.4). It could make one rival batch version cost a node every pool
   history of the batch.
4. **Switch cost with the head table and two entry levels** (O4.1 to
   O4.3).
5. **The weight check and connect sweeps once scopes have five fields**
   (O8.6). The R49 lag after churn came from a sweep of all 1,024 pools.

Commands named here may not exist yet; each check runs once the step
of Grey's order of work (G28) that it names has landed.

## How to read an item

- **Id** O*n.m*, grouped by area.
- **Checks** the Grey ids.
- **Measure** what to time, count or size, and with which tool.
- **Bar** a pass mark, a number to beat, or the question the result
  must answer. "Baseline" means the same figure on `main` before the
  change, measured in a worktree at the round base, as in every
  ORANGE round.
- **When** the G28 step after which the check can run.

Estimates in this file are marked "est." and come from the design's
own formulas and today's per-hash costs. They are there to show what
to expect, not as results.

## Baselines to carry forward

All on the usual 4 vCPU Xeon (SHA-NI, AVX-512), Go 1.27.3. The new
numbers must be taken on the same kind of machine, or the baseline
retaken.

| Figure | Today | From |
| --- | --- | --- |
| SHA-256 layer try, one lane | 161 ns (100 ns floor) | earlier ORANGE rounds |
| SHA-256 layer try, 4 cores, lanes | 28.7 ns | earlier ORANGE rounds |
| 64-node simulation | 9.0 s | ORANGE-054 |
| Default-sync node | 20.7k tx/s | earlier ORANGE rounds |
| Harsh churn cluster, slowest catch-up | main 6/14 runs ≥ 266 s; prototype 0/8, slowest 210 s | ORANGE-055 |
| Batched gaps | 512 gaps in 22 ms | ORANGE-053 |
| Hints (arrival) table, full | 19 to 24 MiB | ORANGE-053 |
| LayersOf at 200k layers | 45 ms | ORANGE-053 |
| Stats | 9 B per entry | ORANGE-053 |
| Sandbox, 6 nodes, default -rate | 0.9 core | ORANGE-056 |
| Weight request reply buffer 4 | −34% RSS | ORANGE-056 |

Harnesses: `/mnt/project-files/node-testing/orange-r43/`, `orange-r49/`,
`orange-r51/` (simulation, cluster, sandbox and churn scripts). Long
runs go in tracked background tasks of at most two hours, since idle
containers restart after about seven minutes.

---

## 1. Hashing and grinders

- [ ] **O1.1 Layer try speed at every level.** Checks G2.2, G9.1, G9.5.
  - Measure: `poon work` bench and `go test -bench` on every
    `layer.Grind*` path, at levels 0 to 3, for SHA-256 and BLAKE3, CPU
    generic, CPU midstate, lanes 4 and 8.
  - Today a try hashes `entry ∥ nonce`, 40 bytes. The new input is
    `"PO-layer" ∥ level ∥ target ∥ nonce` = 8 + 1 + 32 + 8 = 49 bytes
    (est.). It still fits one SHA-256 block (≤ 55 bytes) and one BLAKE3
    block (≤ 64), so the cost per try should not change.
  - Bar: within 5% of baseline per try for each grinder; any loss over
    5% is a finding before step 3 merges.
  - When: step 3.
- [ ] **O1.2 Lane layout with the moved nonce.** Checks G9.5.
  - The nonce moves from bytes 32 to 39 to bytes 41 to 48, so it no
    longer starts on a 32-bit word. Check `sha256_lanes.go`,
    `sha256_lanes8.go` and `blake3_lanes.go` still precompute every
    word before the nonce once per job, and the per-try work stays the
    words that hold the nonce.
  - Measure: per-try time and the share of time in the message
    schedule (pprof), before and after.
  - Bar: as O1.1. Question: does putting the level before the target
    (as G2.2 has it) leave more words fixed than after? Report it; the
    byte order is the design's, not Orange's to change.
  - When: step 3.
- [ ] **O1.3 GPU path.** Checks G9.5.
  - The OpenCL kernel and its midstate assume today's 40-byte input.
    Recheck that the kernel and its tail packing give the same hashes
    as the CPU path (vectors from G26.1) and the same tries per second.
  - GPU tests run only on the owner's computer (the RTX 2070 SUPER),
    through the local-testing thread. In the cloud, check only that the
    kernel source builds and matches the CPU vectors on a CPU OpenCL
    device if one is present.
  - Bar: GPU tries per second within 5% of the last GPU result.
  - When: step 3, then a request to the local-testing thread.
- [ ] **O1.4 Credit entry and pool entry grinding.** Checks G7.1, G7.3,
  G8.1, G8.5.
  - The nonce is now always present and comes last in both hashes, so
    a midstate over every block before the nonce's block works. Check
    the builders use it and that the parallel search ported from
    `entry.BuildWith` scales with workers.
  - Measure: tries per second against the number of tids (credit entry:
    1, 8, 64, 512) and credit entry hashes (pool entry: 1, 8, 32, the
    default pool size). Note where the nonce crosses a block boundary.
  - Bar: tries per second flat in the entry size once the midstate is
    built (one block per try, or two where the nonce straddles); the
    midstate build is under 1 ms for a 512-tid entry.
  - When: step 3.
- [ ] **O1.5 New tags cost nothing elsewhere.** Checks G2.1, G2.4.
  - Measure: tid, address, witness message and series id hash timings
    with the `PO-` tags. They are shorter than `PoON-`, so this is a
    quick confirmation, not a risk.
  - When: step 1 (renames) and step 2.

## 2. Head tree and head proofs

The default series (Q3) has pools of 32, so d = 5. The tree holds
2^(d+1) − 1 = 63 hashes, 2 KiB per pool (est.). All 1,024 pools of the
default series hold about 2 MiB of trees. A series with pools of 2^20
credits would hold 64 MiB per followed pool.

- [ ] **O2.1 Update cost per pool entry.** Checks G8.3, G8.5.
  - Measure: time to apply a pool entry that changes c credits, for c =
    1, 8, 32, at pool sizes 32, 1,024 and 2^16. Expected about d
    two-block hashes per changed credit (est. under 2 µs per credit at
    d = 5), and shared upper nodes hashed once.
  - Bar: under 5% of the time to check the same pool entry's credit
    entries and transactions. Question: are shared parent nodes hashed
    once per pool entry, not once per changed credit?
  - When: step 3.
- [ ] **O2.2 Initial head root.** Checks G8.3.
  - Measure: time and peak memory to compute the initial root of one
    pool and of every pool of a batch (1,024 pools of 32 in the default
    series is about 64k hashes, est. 10 to 20 ms).
  - Bar: computed once per pool and cached. Question: is it computed
    lazily when a pool is first followed, or for every pool at start?
    A node that follows the whole series must not pay it at each start
    (check with a restart timing).
  - When: step 3, again at step 5 (start-up from the store).
- [ ] **O2.3 Memory per followed pool.** Checks G8.3, G8.4, G10.5.
  - Measure: heap per followed pool with the head tree, head table and
    K inactive histories, at K = 1, 4, 16. Inactive histories that
    share a tree prefix must not each hold a full copy.
  - Bar: report bytes per credit per history. Question for Grey: does
    each inactive history keep its own tree, or only the changed nodes?
  - When: step 4.
- [ ] **O2.4 Head proof at an old pool entry.** Checks G8.6, G21.2,
  G22.7.
  - G8.6 rebuilds an older tree from the head table at that point.
    Measure proof time at depth 1, 1,000 and 100,000 pool entries back.
  - Bar: under 10 ms at the tip. If a deep proof replays the whole
    history, report its cost per 1,000 entries and whether the RPC
    needs a pace (as other heavy reads have). No depth limit may be
    added to the proof read.
  - When: step 3, again at step 8 (RPC).
- [ ] **O2.5 Proof check.** Checks G8.6, G19.5.
  - Measure: verify time (d + 1 hashes) and proof size (d × 32 bytes
    plus the leaf). Expected well under 50 µs.
  - When: step 3.

## 3. Layers and weight

- [ ] **O3.1 Counting a layer once by hash at four levels.** Checks
  G9.2, G15.7.
  - Measure: time to accept a layer (check, dedupe, add weight) at each
    level, and the memory of the dedupe set per 1M layers.
  - Bar: within 10% of today's layer accept; dedupe memory per layer
    no more than today's seen list per layer.
  - When: step 3.
- [ ] **O3.2 Transaction layers that follow the tid.** Checks G9.3,
  G10.1.
  - Measure: cost of moving a tid's layers into the credit entry that
    includes it, and again after a switch, for a tid with 1, 100 and
    10,000 layers.
  - Bar: the move is by reference (index or sum), not a copy of every
    layer. Question: is a tid's layer sum kept, so own(m) does not walk
    every layer of every tid?
  - When: step 4.
- [ ] **O3.3 Arrival order per level and target.** Checks G9.6, G12.1.
  - Today's hints table is 19 to 24 MiB full for one level. Measure it
    with four levels and with targets that are transactions and credit
    entries, which are far more numerous than pool entries.
  - Bar: report MiB at the same layer count as ORANGE-053; under twice
    today's figure, or a policy setting for its size with a floor and
    a ceiling (G17.2).
  - When: step 4, again at step 6.
- [ ] **O3.4 Fenwick and branch sums with two levels.** Checks G10.1,
  G10.2, G10.7.
  - Measure: update and query time of the weight structures for a pool
    history of 10k, 100k and 1M pool entries, each with up to 32 credit
    entries; and the time of a full recompute from the store.
  - Bar: per-update cost stays logarithmic in the history length;
    LayersOf-style reads at 200k stay near 45 ms. A pool entry's weight
    must not be found by summing its credit entries each time.
  - When: step 4.
- [ ] **O3.5 Receiver numbers.** Checks G10.8, G19.4.
  - Measure: time to compute from(p), bar_X(p) and the margin for one
    credit, and for every credit a wallet holds (1, 100, 10,000).
  - Bar: under 1 ms per credit at the tip from the cached sums.
  - When: step 4, again at step 8.

## 4. Switching and state

- [ ] **O4.1 Switch cost against depth.** Checks G10.6, G8.4, G11.2.
  - Measure: time and memory to switch to a heavier rival that forks
    1, 100, 10,000 and 100,000 pool entries back, with 1, 8 and 32
    credits changed per pool entry, using the undo path and the
    snapshot-replay path.
  - Bar: report time per pool entry undone and applied. Rolling back
    the head table must touch only the changed credits (AH). No depth
    limit may be added to make a deep switch cheaper (G17.4).
  - When: step 4.
- [ ] **O4.2 Credit entries known by hash on a switch.** Checks G10.6,
  G15.4.
  - Measure: on a rival that copies most credit entries unchanged, how
    many are re-checked and re-fetched.
  - Bar: zero re-fetches and zero re-checks for credit entries already
    checked.
  - When: step 4, again at step 6.
- [ ] **O4.3 Sorting displaced transactions.** Checks G10.6, G13.3.
  - Measure: time to sort displaced transactions into unchanged,
    carried and void, and to recheck the pending pool, for 1k and 100k
    displaced transactions.
  - Bar: linear in displaced transactions; the pending recheck touches
    only the changed credits.
  - When: step 4, step 5.
- [ ] **O4.4 Overlay and preverify per credit.** Checks G11.1, G11.3.
  - Measure: preverify throughput (transactions per second) against
    today's, with transactions spread over 1, 32 and 1,024 credits.
  - Bar: within 10% of baseline; many credits should help parallel
    checking, since credits never affect each other.
  - When: step 4.

## 5. Store, snapshots and export

- [ ] **O5.1 Bytes on disk per transaction.** Checks G12.1, G7.5.
  - Measure: log bytes per transaction for one credit entry per pool
    entry, with layers at every level, against today's bytes per
    transaction at the same traffic.
  - Bar: report the increase; question for Grey if over 25%, whether
    credit entries can be stored once when copied unchanged into
    rival pool entries.
  - When: step 5.
- [ ] **O5.2 Replay time from the log.** Checks G12.1.
  - Measure: start-up replay time for 1M transactions through the
    engine (D21), new against baseline.
  - Bar: within 20% of baseline, or a snapshot that restores the head
    table and sums (O5.3) to keep starts short.
  - When: step 5.
- [ ] **O5.3 Snapshots.** Checks G12.2.
  - Measure: snapshot size and write and load time with head tables,
    credit states and weights, for 1,024 pools of 32.
  - Bar: load under 2 s for the default series full history used in
    ORANGE-054; size reported per pool.
  - When: step 5.
- [ ] **O5.4 Cold and bodies caches with two entry kinds.** Checks
  G12.3.
  - Measure: hit rate and re-reads during a sync and during a deep
    switch, with the same cache size as today.
  - Bar: hit rate no worse than baseline. Question: should the cache
    budgets for pool entries and credit entries be separate policy
    settings (floor and ceiling)?
  - When: step 5.
- [ ] **O5.5 History export and import.** Checks G12.4.
  - Measure: export and full-check import time and file size for the
    ORANGE-054 history, batches included.
  - Bar: import within 20% of baseline per transaction; every import
    fully checked (owner rule), so no shortcut is allowed.
  - When: step 5.

## 6. Pending pool and building

- [ ] **O6.1 Pending transactions per credit.** Checks G13.1, G17.2.
  - Measure: accept rate and memory with 100k pending transactions
    over 1, 32 and 32,768 credits; and the cost of the per-credit
    limit check.
  - Bar: accept rate within 10% of baseline; memory per pending
    transaction reported.
  - When: step 5.
- [ ] **O6.2 Pending credit entries.** Checks G7.4, G13.2.
  - Measure: memory and drop cost for pending credit entries kept with
    their layers, at the policy count and age limits, and the work of
    rechecking them after a switch.
  - Bar: drop and recheck touch only changed credits; memory bounded by
    the policy setting.
  - When: step 5.
- [ ] **O6.3 Build time.** Checks G7.3, G8.5, G13.4, G22.4.
  - Measure: time to build (excluding grinding) a credit entry from 1k
    pending transactions on one credit, and a pool entry from 32
    pending credit entries, including the head root.
  - Bar: under 10 ms each at those sizes.
  - When: step 5.

## 7. Wire

- [ ] **O7.1 Header and item sizes.** Checks G14.1, G5.3, G14.4.
  - Measure: bytes per message for every pushed type and reply, with
    the five-field scope, the 40-byte credit_id in each transaction,
    and the stated entry weight and Total on each entry.
  - Bar: a table of old and new sizes per type; question for Grey if
    a common message grows by over 20%.
  - When: step 6.
- [ ] **O7.2 Bytes per transaction on the network.** Checks G14.2,
  G15.1, G15.4.
  - A transaction now travels in a pushed transaction, a credit entry
    (as a tid) and a pool entry (as a credit entry hash), plus credit
    entries fetched by hash. Measure network bytes per transaction in
    the 64-node simulation and the sandbox.
  - Bar: report against baseline. Question: is a credit entry ever
    sent twice to one peer (pushed and then fetched by hash)?
  - When: step 6.
- [ ] **O7.3 Chunking and MaxFrame.** Checks G14.7.
  - Measure: the largest pool entry with its credit entries (pool
    size 32, entries of 512 tids), the chunk count for a full history
    reply, and decode memory per chunk. Recheck RED-100's cost bound
    (a frame that declares 16 MiB and sends four bytes).
  - Bar: one chunk never needs more than MaxFrame (16 MiB) of buffer;
    MaxHelloFrame still holds the larger feature list (G14.6).
  - When: step 6.
- [ ] **O7.4 Cheap checks on stated weights.** Checks G14.4.
  - Measure: cost per item of the CH 4.2 checks (a pool entry's figure
    at least the sum of its credit entries' figures; no figure below
    Total × the minimum layer weight).
  - Bar: under 1 µs per item; these run before any work is fetched.
  - When: step 6.

## 8. P2P behaviour

- [ ] **O8.1 Pool entry arrival.** Checks G15.4.
  - Measure: time from receiving a pool entry to having it selected,
    when 0, 8 and 32 of its credit entries are missing and fetched by
    hash from the sender.
  - Bar: one request per pool entry for the missing credit entries,
    not one per credit entry.
  - When: step 6.
- [ ] **O8.2 Catch-up with two levels.** Checks G15.5, G14.3.
  - Measure: catch-up time and request count for a node that joins
    1k, 10k and 100k pool entries behind, in the cluster harness.
  - Bar: within 20% of today's catch-up for the same transaction count;
    the slowest harsh churn run (ORANGE-055: 210 s with the prototype,
    266 s or more on main) must not get worse.
  - When: step 6.
- [ ] **O8.3 Chasing per level against the request pace.** Checks G15.6,
  G9.6, G17.2.
  - Today request_pace is 480 per minute and the peer budget 600 per
    minute, and batched gaps (at most 64 per request) cleared 512 gaps
    in 22 ms. Measure requests per chase when gaps sit on credit
    entries and transactions as well as pool entries.
  - Bar: gaps at every level batch into the same requests (layers by
    arrival with many targets), so the request count per chase stays
    within 2× of today's. Question for Grey: can one layers-by-arrival
    request name targets at several levels?
  - When: step 6.
- [ ] **O8.4 Provisional layers on unheld targets.** Checks G15.6.
  - Measure: memory held for provisional layers at every level under a
    flood of false stated weights (the CH word-only flood), with the
    chase share and caps from policy.
  - Bar: memory bounded by the policy caps; ordinary sync throughput
    within 10% of baseline during the flood.
  - When: step 6.
- [ ] **O8.5 Seen list with batch_id and two entry kinds.** Checks
  G15.7.
  - Measure: seen list size and lookup time per 1M items.
  - Bar: bytes per item no more than today; lookup time flat.
  - When: step 6.
- [ ] **O8.6 Weight check and connect sweeps over five-field scopes.**
  Checks G14.3 (weight check), G16.1, G16.2.
  - ORANGE-055 found that the weight check swept all 1,024 pools of the
    default series on connect (about 4.5 minutes at half pace), the
    cause of lag after churn. With batches in the scope, a sweep could
    now cover batches and their pools, and also credit entry heads.
  - Measure: requests and time per connect for a node that follows the
    whole default series, one batch, one pool and one credit.
  - Bar: no sweep longer than today's with D227 rotation; the R49
    tie-only shared top-up and learned pace (D231) still apply.
  - When: step 6, again at step 7.
- [ ] **O8.7 Reply buffers per request kind.** Checks G14.3.
  - ORANGE-056 found each request allocates a 200 KiB reply channel,
    and a buffer of 4 for weight requests cut RSS by 34%. Check each
    new request kind (credit entries by hash, layers by arrival per
    level, top K, batch forms) gets a buffer sized for its reply.
  - Bar: RSS per peer within 10% of the ORANGE-056 prototype.
  - When: step 6.

## 9. Peers and tracking

- [ ] **O9.1 Scope matching cost.** Checks G16.1, G16.2.
  - Measure: time to match an item against every peer's scope list,
    with 64 peers and scope lists of 1, 100 and 10,000 entries at mixed
    levels.
  - Bar: under 1 µs per peer per item, or an index by series and batch.
  - When: step 6.
- [ ] **O9.2 Tracking counters per item kind.** Checks G16.3.
  - Measure: memory per peer and per update with five item kinds.
  - Bar: within 2× today's per peer; updates stay off the hot path's
    locks.
  - When: step 6.

## 10. Node policy

- [ ] **O10.1 Every new setting has a measured floor and ceiling.**
  Checks G17.2.
  - For each new setting (batch versions to hold, pending credit
    entries, pending transactions per credit, K per pool, the
    layers-by-arrival cap), measure the memory and CPU at the floor, at
    the default and at the ceiling, and write the numbers next to the
    setting.
  - Bar: the default runs a full default-series node in the sandbox
    under the ORANGE-056 resource figures; the ceiling is safe on a
    4 vCPU machine.
  - When: step 7.
- [ ] **O10.2 Following one credit.** Checks G17.1.
  - Following a credit holds the whole pool history and the batch
    chain. Measure memory, disk and bandwidth for a node that follows
    one credit, one pool and the whole series.
  - Bar: one credit costs about one pool (est. under 1% of the whole
    series at 1,024 pools); report it for the guides.
  - When: step 7.

## 11. Batches

- [ ] **O11.1 Batch chain storage and checks.** Checks G4.1, G4.3, G4.9.
  - Measure: time to check and store a batch, and the memory of the
    batch chain per followed series, for 1, 1,000 and 1M batches (a
    series with no batch limit).
  - Bar: per-batch check under 1 ms; memory per batch reported.
  - When: step 2.
- [ ] **O11.2 Batch weight across unfollowed pools.** Checks G10.3,
  G4.6, Q8, G31.4.
  - Under Q8, a node that holds a rival batch version fetches the
    batch's other pools' pool entries and layers to weigh it. Measure
    bandwidth, disk and CPU for one rival version of a default-series
    batch (1,024 pools) seen by a node that follows one pool, and
    from(batch k) for k near the start of a long batch chain.
  - Bar: report the cost. Question for Grey and Black: can the fetched
    pools be held without their credit entries (pool entries and layers
    only), and dropped once the version is decided? A cost that grows
    with every later batch needs a cached from() sum, not a walk.
  - When: step 4, again at step 6.
- [ ] **O11.3 Implied batches.** Checks G4.4, G15.8.
  - Measure: time to compute implied batches on start for the default
    series (max_batches 1, 1,024 pools under Q3) and for a series with
    a large max_batches.
  - Bar: computed on demand, not all at start, when max_batches is
    large; start-up time within 10% of baseline for the default series.
  - When: step 2.
- [ ] **O11.4 Batch versions held.** Checks G4.6, G17.2.
  - Measure: memory per held version with its layers and pool
    histories, at the policy floor and ceiling.
  - When: step 4.

## 12. Wallet, RPC and CLI

- [ ] **O12.1 Wallet holdings across many credits.** Checks G19.1, G19.2.
  - Measure: balance and payment-build time for a wallet with 10, 1k
    and 10k portions across 1, 32 and 1,024 credits, including
    cross-pool payments.
  - Bar: under 100 ms to build a payment at 10k portions.
  - When: step 8.
- [ ] **O12.2 RPC reads.** Checks G21.2, G21.4.
  - Measure: latency of each new read (credit state, head proof, batch,
    receiver numbers) and of watch events under 1k events per second.
  - Bar: reads under 10 ms at the tip; watch does not slow the engine.
  - When: step 8.
- [ ] **O12.3 Bounty and grind jobs with a level.** Checks G20.1, G20.2,
  G14.8.
  - Measure: job switch cost when the target level changes, and lanes
    kept full across levels.
  - Bar: same tries per second as O1.1.
  - When: step 8.

## 13. Simulator, cluster and sandbox

- [ ] **O13.1 Rerun the 64-node simulation.** Checks G24.1.
  - Measure: wall time and memory with two entry levels, credit layers
    and transaction layers, against 9.0 s today.
  - Bar: report; under 2× baseline. Add the rival-batch scenario and
    time it separately.
  - When: step 9 (simulator), using step 4 code.
- [ ] **O13.2 Rerun the harsh churn clusters and the sandbox.** Checks
  G24.2.
  - Measure: the ORANGE-055 churn runs and the ORANGE-056 sandbox
    figures (CPU at -rate and -nice, 64 nodes, a joined node over
    hours) with credit entries and pool entries both built.
  - Bar: no run slower than the ORANGE-055 prototype's slowest (210 s);
    sandbox CPU per node within 20% of ORANGE-056.
  - When: step 9.
- [ ] **O13.3 Throughput per pool and the sizing sweep.** Checks G24.3,
  G7.2, G8.2, G13.1.
  - A credit gets at most one credit entry per pool entry, and no
    transaction in an entry may depend on another in it, and a pending
    transaction may not spend another pending one. So a chain of
    payments on one credit moves at most one step per pool entry of
    its pool. Measure, for pool sizes 1, 8, 32, 256 and 1,024:
    transactions per second per pool and per node; the rate of chained
    spends on one credit; time to first pool entry; and contention
    when many credits in one pool are busy.
  - Bar: the default series (pools of 32) reaches the default-sync
    figure of 20.7k tx/s on one node with load spread over credits, or
    the sweep shows what pool size and entry rate it needs. Report the
    chained-spend rate on one credit plainly for the guides.
  - When: step 5 for a node-only sweep, step 9 for the cluster.

## 14. Benches to keep

- [ ] **O14.1 Benchmarks in the tree.** Checks G26.1, G26.3.
  - Each new hot path gets a `go test -bench` next to its tests: layer
    tries per level, credit entry and pool entry grinding, head tree
    update and proof, weight update, switch per pool entry, chunk
    decode. Orange reruns them each round as the baseline for the
    next.
  - When: with each step.
- [ ] **O14.2 No check changes consensus.** Checks G17.4, G27.1.
  - Every fix that comes from these checks is code, a cache or a policy
    setting with a floor and a ceiling. None limits depth, refuses a
    heavier checked history, or adds a rule outside the design
    documents.

## Questions for Grey

These come from the checks above; none blocks Grey's list.

1. O2.3: does each inactive history keep its own head tree, or only
   the changed nodes?
2. O3.2: is a tid's layer sum kept, so own(m) does not walk every
   layer?
3. O8.3: can one layers-by-arrival request name targets at several
   levels?
4. O11.2: can pools fetched only to weigh a rival batch version be held
   without credit entries and dropped once it is decided?
5. O5.1: can a credit entry copied unchanged into rival pool entries be
   stored once?
