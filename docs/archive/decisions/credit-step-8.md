# Decisions archive: D356 to D424 (Credit-series step 8)

## Summary

This file holds decisions D356 to D424, moved unchanged from
[`docs/decisions.md`](../../decisions.md) at the step 8 milestone end,
after Black confirmed Credit-series step 8, wallet, grind, bounty, RPC
and CLI (CREDIT-ROUND-74D). It covers step 8's rounds, R62 to R74: the
pending transactions per credit (D357, D359), the credit-path builder and
its building choices (D360, D363, D366, D367, D369), holdings, claims and
settlement by credit (D364, D370 to D373), grind and bounty at a level
(D365, D386, D387), the RPC, watch and CLI on the credit path (D358,
D361, D368, D374, D377 to D385, D389, D390, D399, D400, D406), head and
credit proofs (D375, D376, D391, D392), the margin (D393, D394, D398),
the S8-19 work that retired what the pool-wide path carried (D388, D395
to D397, D401 to D405, D413, D419), the catch-up conditions C43 and C44
(D408 to D410, D417, D418), the whole-step test (D411, D412) and the
step's last node policy (D414 to D416, D421 to D423). D420 and D424 were
reserved and not used. Entries are moved whole: no entry is cut,
reworded or renumbered, and their order is the order they had in
`docs/decisions.md`. No entry here had a relative link, so nothing in
them changed. `docs/decisions.md` keeps one index line per entry here,
and new entries still go at its end. The rule is AGENTS.md "Milestone
end: archive and fresh threads" (P5).

## Entries

### D356. Credit series round 63 (step 8's first round): ORANGE-085 P1, the pending age sweep's lower bound, is adopted as merged

- **Decision:** ORANGE-085 P1, prototyped by Orange in R61 C and merged
  with its proposal (#754), stays as it is on `main`: each pool in
  `pkg/creditpool` keeps `oldest`, a time no later than any pending
  entry's arrival, and the age timer and every Prune walk a pool's
  pending set only once `oldest` is past the age bound (73 ms a tick per
  version at 1,024 pools x 2,048 pending before, 22 µs after). Black
  cleared it in R61 D (CREDIT-ROUND-61D): it changes when the walk runs,
  never which entry goes. Its backlog row is closed. P2 (the log rewrite
  per aged tick, with Black's C36 if adopted), P3 and P4 stay backlog
  rows.
- **Also in this Part A:** the backlog gains RED-208 (no_import hold-back
  is quadratic) and White's W-58 (a pool items log test with a
  pre-D352 kind 5 entry and a short kind 8 record), and two pairs of
  rows naming the same item are merged (Black R56 D's follow against the
  selected version; `seriesver.PoolsOf`'s loop, triaged backlog: no
  caller outside tests).
- **Why:** Orange measured it, Black cleared it, and it was already on
  `main`; recording it closes the row.

### D357. Credit series round 63: pending transactions per credit (S8-01)

- **Decision:** a credit series' pending transactions are also held per
  credit, each checked at its credit's head in the credit pools
  (G13.1, G13.3).
  - `mempool.Credits` holds them by credit_id. First seen wins: a spend
    of a portion a pending transaction of its credit spends, or a second
    claim, is `ErrConflict`; a spend of a pending output is
    `ErrDependsOnPending`; each credit holds at most `PerCredit` and the
    series at most `Limit` (`ErrFull`). Only `ErrInvalid` says a
    transaction breaks a rule (B3.21); the rest are the node's choice of
    what to hold, and the transaction may be sent again.
  - RK10.1: a full set never refuses this node's own payment while it
    holds a peer's. The newest peer transaction of that credit, or, when
    the whole series is full, of the credit holding the most peer
    transactions, is let go. A peer's transaction never lets one go.
  - `Recheck(s, credit, view)` checks a credit's set again at its new
    head, oldest first; a transaction a credit entry now holds is spent
    at the head and goes, as does one a switch made invalid.
  - The engine (`credittx.go`): `HandleTx` keeps each transaction it
    takes in the series' set too (`HoldCreditTx`, own for a local
    origin), at the head of the batch version whose pool its credit_id
    names (`creditpool.Series.AtHead`). For a series with one version
    the credit_id is checked against the series' own pool id cache
    (`tx.CheckCredit`), never by indexing its pools: the first run of
    this Part A indexed a huge series' pools from `HandleTx` and ran out
    of memory in `TestHugeWholeSeriesForwardsATransaction`. A pool that
    holds nothing gives a credit's root state without making a pool
    history (`creditpool.Series.AtHead`): making and dropping one for a
    pool of 2^20 credits cost each transaction milliseconds
    (`BenchmarkHandleTxParallel/sync=true` in `pkg/node`, 3,799x before
    this). The stateless checks (a claim's witnesses) are not run twice
    when the pool-wide pool ran them under the same series
    (`Credits.AddChecked`).
- **Benchmarks:** `scripts/bench-ab.sh` on `p2p`, `wire`, `poolhist`,
  `tally` and the changed `engine`, `mempool`, `creditpool`, `node`
  (Rainbow ROUND-61 proposal 1). `BenchmarkHandleTxParallel` is 1.32x in
  `pkg/engine` and 1.60x in `pkg/node` without fsync (re-run at 5
  rounds); 0.96x and 1.12x with fsync, the default. Every transaction is
  now also held per credit (one more lock, a view and the checks at the
  head) until S8-19 retires the pool-wide pool. Over 1.25, so Orange is
  called early by the cadence rule. `BenchmarkO85Evict` read 1.71x in
  the first pass and 0.91x to 1.00x at 5 rounds (noise). `AddPoolPage` and `AddLayer`
    recheck the credits of a pool whose selected history a pool entry
    extended or switched, and every held credit on a batch switch; the
    transactions of displaced credit entries are offered back first
    (`RecheckCredits`). `CreditPending` and `CreditPendingLen` read the
    set. The set has its own lock, `ctMu`, taken before a credit pools'
    lock and never under `e.mu` (a credit pools' lock can take `e.mu`).
  - Until the builder (S8-02) builds credit entries from them and S8-19
    retires the pool-wide path, the pool-wide pending pool still decides
    what `HandleTx` answers: a transaction the per-credit set refuses is
    not refused (`TxResult.Credit` carries the set's answer).
  - New node policy setting `credit.pending_tx_per_credit` (floor 4,
    ceiling 4,096, default 64; `nodepolicy.BoundCreditPendingTxPerCredit`)
    into `engine.Config.PendingPerCredit`; the series' total is
    `max_pending`. The `credit.pending_per_credit` comment no longer says
    it bounds transactions.
  - RK10.2 (a stranded payment resent with a bound, RED-145, RED-148):
    a transaction still travels as it did, so the stranded set in
    `pkg/p2p` resends it (`TestBlue050OnlyStrandedResent`,
    `TestBlue051StrandedSurvivesAFirstStranger`); nothing in S8-01
    changes that path.
- **Tests:** `pkg/mempool/credits_test.go` (held at the head, first seen,
  pending output, invalid; recheck after inclusion and a switch; own
  payment over the per-credit and the total bound),
  `pkg/engine/s801_test.go` (held by `HandleTx`, gone once a pool entry
  including it is selected; shown failing with the recheck call removed),
  `pkg/nodepolicy/limits_test.go` (the setting's setter).
- **Why:** the builder (S8-02) needs each credit's pending transactions
  checked at the head it builds on. Holding them beside the pool-wide
  pool keeps every payment working while the credit path takes over.
- **Consensus:** none. What a node holds pending is node policy; no
  bound refuses a history or limits by depth (G17.4, C12.3: the set
  never cuts off a peer's history, only what the node keeps to build).

### D358. Credit series round 63: `poon batch` (S8-13)

- **Decision:** `poon batch new|sign|info|check|list|add` replaces
  `poon series release|batches|add-release` (G22.2).
  - `batch new FILE -batch K | -next -pools N [-new-issuer] [-claim]
    [-releases F]` prints the unsigned batch, in a release's form with
    no witness; `batch sign FILE BATCH|-` signs it as the issuer in force
    (the issuer the batch before it names, else the series'), checks it
    and prints the release; `batch info` shows a batch's or release's
    fields, id and units with no check; `batch check` runs the full
    check; `batch list` is the chain (`series batches`); `batch add`
    gives the node a release (`series add-release`: the same code,
    `addRelease`, with its lock, full check and the `no_import` rule).
  - New + sign gives the same release `series release -batch K` signs
    (the test compares them).
  - The old subcommands stay, since the GUI's Crypto view runs them, and
    their usage and help name the new ones. They go in S8-18 once a GUI
    round moves those forms; `gui/e2e/parity.mjs` lists the six `batch`
    subcommands in `LEFT_OUT_SUBS` until then.
  - The RED-136 and RED-144 guards are on `poon init` and node folder
    paths that `poon batch` does not touch; `batch add` shares
    `series add-release`'s path to node.json.
  - Left for S8-10: listing a batch's rival versions needs the node's
    versions read (S8-10's new reads); `batch list` shows the chain.
- **Tests:** `pkg/cli/s813_test.go` (implied: new, info, check refuses
  the unsigned batch, another key cannot sign, sign equals `series
  release`, list, add under `no_import` and after; explicit: `-next`,
  a rotation, only the issuer in force signs), and the docs test
  (`TestDocsNameRealCommands`), which named `poon batch` from Grey's
  handover note before this.
- **Why:** step 8's CLI list; it needs nothing else.

### D359. Credit series round 63 fixes: the pending set per credit lets go of what the pool-wide path is done with, and has an age bound (BLUE-094)

- **Decision:** until S8-19 retires the pool-wide path, the series'
  pending transactions per credit (`mempool.Credits`, D357) follow the
  pool-wide pending pool, and they age out (RED-209, Black C37).
  - **Removals mirrored.** `afterSwitch` runs `AddCarried` and
    `Revalidate` between `Pool.Track` and `Pool.Untrack`, which return
    every tid the pool-wide pool let go and does not hold again: one a
    selected type 11 entry now includes (the node's own `Build` and a
    peer's `HandleEntry` alike), one `Revalidate` finds invalid, one a
    carried transaction's conflict evicts. `syncCredits` removes them
    from the set. The pool-wide pool's limit only refuses a new
    transaction (`ErrFull`) and never lets a held one go, so it has
    nothing to mirror.
  - **Carried offered back.** Each carried transaction the pool-wide
    pool still holds after the switch is offered to the set
    (`holdCreditTx`, as a peer's, checked at the credit's head only: it
    was in a selected entry, so its stateless checks passed under that
    series).
  - **Age bound.** Each held transaction is stamped when the set takes
    it; `Engine.PruneAgedCreditTx` lets go those older than
    `Config.PendingTxAge`, which the node sets from
    `credit.pending_age_seconds` (floor 600 s, ceiling 30 days, default
    a day; no new `node.json` key). The node's one-minute aging timer
    calls it (RED-206's lesson). It removes pending transactions only:
    never a credit or pool entry, nothing a held entry includes, and no
    Prune runs (C35). The set is in memory only, so no log changes.
  - **Full before the check.** A full set refuses a peer's transaction
    (`ErrFull`) before `tx.Check`, so it costs no witness check. This
    node's own is still checked before it lets a peer's go, so a bad own
    transaction pushes nothing out.
  - **Lock order** (D357) kept: `syncCredits` takes `ctMu` only after
    `HandleEntry` and `HandleLayer` release `mu` (they now wrap
    `handleEntry` and `handleLayer`).
  - **Not changed:** the set checks a spend at the credit's head on the
    credit path, which a type 11 entry does not move. A spend of an
    output a type 11 entry included is no longer refused as depending
    on a pending transaction, but it gets that head's own answer until
    S8-02 builds credit entries and S8-19 retires the pool-wide path
    (D357's two views). `RecheckCredits` still re-adds a displaced
    credit entry's transactions with the full check (Red's optional
    note; the version it was checked under may differ).
- **Tests:** `pkg/engine/blue094_test.go`: an included claim (own
  `Build` and a peer's `HandleEntry`) leaves the set and its spend is no
  longer `ErrDependsOnPending`; `MaxPending` 3 with four claims each
  included gives no `ErrFull`; a switch to a rival entry carries claim 1
  back into the set and drops the newly included claim 2;
  `PruneAgedCreditTx` lets an 11-minute-old transaction go at a 10-minute
  age, keeps a 5-minute one and leaves the pool-wide pool alone, and does
  nothing with no age; a full set refuses a bad peer transaction as
  `ErrFull` and a bad own one as `ErrInvalid` without letting a peer's
  go. `pkg/node/blue094_test.go`: the aging timer alone lets an aged
  transaction go on an open node. Each fix reverted makes one fail.
- **Why:** every payment is still included as a type 11 entry until
  S8-19, so without this the set kept included transactions for ever,
  filled at `max_pending` and then refused every peer transaction, and
  S8-02 would have built from stale ones.
- **Consensus:** none. Only what a node keeps pending changes; no
  setting refuses a history, and none limits by depth (G17.4, C12.3).

### D360. Credit series round 64: the credit-path builder (S8-02)

- **Decision:** a node builds credit entries and pool entries itself
  and sends them on the credit path (G13.4).
  - **Credit entry.** `Engine.BuildCreditEntry(ctx, id, m, start,
    maxTries)` reads credit m's head in its pool's selected history
    (`creditpool.Series.Head`, which makes no pool history for a read,
    as `AtHead` since D357), takes the credit's pending transactions
    (`CreditPending`, D357) and picks those one entry may hold with
    `credit.Choose` (first seen of two that conflict; a spend of an
    output another chosen one creates waits). On the credit_root it
    takes the claim alone (TE 4.4: a first entry holds its claim and
    nothing else). It grinds the nonce with `credit.Build`.
  - **Pool entry.** `creditpool.Series.PlanPoolEntry(k)` takes, under
    the pools' lock, the pending credit entries that extend their
    credit's head at the pool's selected tip, one per credit (the one
    kept first where rivals extend the same head: first seen, as for
    transactions; S8-03 sets any other rule), and plans the pool entry
    on that tip with `poolentry.Plan`, which works out the head root
    and leaves the head table unchanged. `Engine.BuildPoolEntry` grinds
    the nonce with `poolentry.Grind` with no lock held. `poolentry.Build`
    is now `Plan` then `Grind`, unchanged in what it makes.
  - **Taken in as a peer's would be.** Neither build is taken in by the
    engine: `Node.BuildCreditEntry` and `Node.BuildPoolEntry` add the
    item through `Node.AddCreditEntry` and `AddPoolPage`, the full
    checks a peer's item has (RK10.3, G7.3, G8.5), with a zero
    `Sender` (not charged, as the node's own). An item not taken in
    (Missing, Deferred, Unknown) returns `ErrNotTaken` and is never
    sent.
  - **Sent on the credit path.** A new item is given to each
    `Node.ObserveCreditItems` observer; p2p's `onBuilt` passes it with
    `PassCreditItem` as type 15 or 16 to every peer of the series that
    lists `FeatureCreditItems`, as an item taken from a peer is. Nothing
    built here goes out as type 11. A known item (built before, or a
    peer's alike) is not passed on again.
  - **No advantage for own items** (Black R63 D amendment 3). The
    builder builds only on the selected tip; what it builds gets no
    weight, slot or choice of its own, and a peer's heavier history
    replaces it as any other (C9).
- **Choices made here:** the nonce search starts at 0, so two nodes
  building the same entry on the same head make the same item; the
  builder has no size bound of its own (the per-credit bound, D357,
  bounds the transactions, and a large item travels in parts, D337);
  the triggers (an RPC write and the split build command) are S8-10 and
  S8-15.
- **Tests:** `pkg/engine/s802_test.go`: nothing pending builds
  nothing; an unfollowed credit is `ErrNotFollowed`; the first build is
  the claim alone on the credit_root and the pool entry's previous and
  head root are right; a second node takes both under a peer's checks
  and selects them, and the payment built on the next head too
  (`TestS802BuildsCreditAndPoolEntriesAPeerTakes`); a node whose set
  refused the second seen of two payments takes a peer's credit entry
  holding it and selects its pool history once heavier than its own
  build, whose payment does not come back
  (`TestS802PeerEntryWithSecondSeenTakenAndHeavierWins`).
  `pkg/p2p/s802_test.go`: a claim built on one node reaches a raw peer
  as types 15 and 16, never 11, and a second node selects it; then the
  same with B3.21 on the push path
  (`TestS802PaymentBuiltOnOneNodeSelectedOnAnother`).
- **Left (S8-02 partly):** B3.21 tests on the ask and chase paths. They
  take a peer's credit entry through the same `node.AddCreditEntry`,
  which never asks the pending set.
- **Consensus:** none. A built item is checked as any peer's; what a
  node builds and when is node policy (NP 10).

### D361. Credit series round 64: `poon series new` and `series info` (S8-12)

- **Decision:** `poon series new` refuses the flags from before the
  credit series with a pointer to what replaced each, rather than as an
  unknown flag: `-mints` and `-credits` (credits come in batches of
  pools: `-pool-size`, `-min-pools`, `-max-pools`, `-max-batches`),
  `-supply` (`-supply-per-credit`), `-variable` (every credit series can
  grow by batches: `-issuer` with `-max-batches` above 1, then `poon
  batch new` and `sign`), `-part-size` (`-min-pools`, `-max-pools`) and
  `-max-parts` (`-max-batches`). `poon series info` adds
  `supply_ceiling`, the most units the series can ever hold (`ceiling`
  × `supply_per_credit`, or `none`), and `implied_batches`: `all`
  (every batch exists with the series), `batch 0` (the fields follow,
  so batch 0 exists; later batches need the issuer's release) or
  `none`.
- **Tests:** `pkg/cli/s812_test.go`: each old flag, in either dash form
  and with `=`, is refused with its pointer; an implied series, one with
  an issuer whose fields follow, and a closed one show the right supply,
  ceiling and implied batches.
- **Compatibility:** two JSON fields added to `series info`; nothing
  reads it but people and the GUI's raw view. No byte form changes.
- **Consensus:** none.

### D362. Credit series round 64: ORANGE-086 (a cheaper per-credit hold) stays backlog

- **Decision:** ORANGE-086's proposals, measured by Orange after R63 A's
  `HandleTxParallel` reading, are not adopted this round. They change
  `pkg/mempool/credits.go` and `pkg/engine/credittx.go`, which BLUE-094
  (D359) changed in the same round, and S8-02 builds on that code now.
  The four rows stay open in `docs/backlog/source.md`; Orange's proposal
  file and handover note are carried to `main` with this round. Grey
  benchmarks the standing packages each Part A, and calls Orange again
  if the slowdown holds over 1.25.
- **Consensus:** none.

### D363. Credit series round 64 fixes: the builder names the credit entry carrying the most transactions on a head (BLUE-095)

- **Decision:** `creditpool.Series.PlanPoolEntry` (S8-02, D360) chooses,
  among the pending credit entries that extend one credit's head, the
  one with the most transactions, and of those the one kept first
  (lowest `pendSeq`, unique per kept entry) (RED-210, Black C38).
  - An empty credit entry needs no key, so with first seen alone a
    stranger's empty entry, sent before the node's own, was named in
    every pool entry and kept a payment out for good.
  - The transaction count, not only `worth` (paying or empty), decides
    first: of two paying entries the one that includes more payments is
    named. Every pending entry on the head was checked at that head
    when it was taken, so the count is of transactions valid there.
  - Whose entry it is plays no part (Black R63 D amendment 3): no
    sender is read. Nothing a peer states but has not proven (stated
    weights) is read either (RK6.3).
  - The tie-break is explicit, so the same pending set always gives
    the same plan, whatever the map order.
  - It is only what this node names in its own pool entry: the pending
    set's take and eviction (`makeRoom`), Prune and selection are
    unchanged. An empty entry is still kept pending, and a heavier
    history that names it is still taken and selected (C9).
  - S8-03's choosing rule must keep this property.
- **Tests:** `pkg/engine/blue095_test.go`: three cycles in which a
  stranger's empty entry arrives first and the node builds its paying
  one; each pool entry names the paying entry and the payment leaves
  pending (Red measured the empty one named five times in five); a
  peer's paying entry is named over the node's own earlier empty one,
  and of two one-transaction entries the first seen, a peer's, over the
  node's own, the same in 20 plans; a node whose own plan names the
  paying entry still selects a heavier peer history naming the empty
  one. Each fix reverted (first seen only, last seen as tie-break,
  fewer transactions first) makes one fail.
- **Why:** S8-02's purpose is that a payment made on one node is
  included; RK6.3 says a peer cannot steer the building choice.
- **Consensus:** none. What a node builds is node policy (NP 10); no
  rule, weight or selection changes, and no depth limit.

### D364. Credit series round 65: holdings by credit_id on the credit path (S8-04, partly), and S8-02's last tests

- **Decision:** a node reads a credit's holdings from its credit chain.
  - `creditpool.Series.Holdings(serial)` returns the unspent portions at
    the credit's head in its pool's selected history (through `AtHead`,
    so it makes no pool history for a read).
  - `Engine.CreditHoldings(id, m)` routes by credit_id to the batch
    version whose pool m names (`creditHome`), and
    `Engine.CreditBalance(id, ms, owners)` sums them per credit_id.
    `Engine.Holdings` keeps answering from the pool-wide path until S8-19.
  - The wallet needed no change to pay on the credit path. It already
    makes one transaction per credit (D65), prefers the fewest credits,
    and sends change to a fresh address. A `wallet.Node` whose
    `Holdings` reads `CreditHoldings` and whose `Submit` holds the
    transaction per credit runs it end to end.
- **Choices made here:** until S8-19, the pool-wide pending pool still
  holds what only a credit entry included (D357's two views). So a
  credit-path wallet submits to the per-credit set (`HoldCreditTx`) rather
  than `HandleTx`. The RPC wallet node moves with S8-10's reads.
- **S8-02 done.** `TestS802SecondSeenTakenOnAskAndChasePaths`
  (`pkg/p2p/s802_paths_test.go`) shows B3.21 on the remaining two paths:
  - **Ask path:** a pool entry is pushed before its credit entry, the node
    asks for the credit entry, and takes and selects the answer. That
    credit entry holds a payment its own set refused.
  - **Chase path:** a node connects to a peer whose history was built
    while they were apart, catches it up from the peer's tips, and selects
    it. That history again holds a payment its own set refused.
- **Tests:**
  - `pkg/wallet/s804_test.go`: a payment of 250 over three credits makes
    three legs, each held at its credit's head; change goes to an address
    not used before; once built in, the receiver's balance on the credit
    path is 250.
  - `pkg/engine/s804_test.go` (RK5.1): holdings follow the node's own spend,
    then a switch to a peer's heavier rival spend of the same portion. The
    first receiver's portion goes, the second's comes, and nothing else
    changes.
  - `pkg/wallet/s804_internal_test.go` (O12.1): planning over 10,000
    portions picks two credits in about 30 ms, under the 100 ms bound,
    with `BenchmarkS804Choose10k`.
- **Left (S8-04 partly):** the CLI and RPC wallet reads on the credit path
  (S8-10), and submitting through `HandleTx` once S8-19 retires the
  pool-wide pending pool.
- **Consensus:** none.

### D365. Credit series round 65: grind jobs at a level and target (S8-08, partly)

- **Decision:** a grind job can add weight to one credit entry, pool entry
  or transaction (G20.1, G20.3).
  - **Grinding.** `Engine.GrindLeveled` searches with a midstate of
    `"PO-layer" ∥ level ∥ target`, over the plan's workers, and keeps the
    strongest layer at or above the series' minimum layer strength.
  - **Taking the layer in.** `Node.WorkLeveled` refuses a target the node
    does not hold before it searches (`ErrNotTaken`), since such a layer
    would not count (G9.2). It takes the layer in through `AddLayer` and
    hands it to the credit item observers, so p2p passes it on as type 17.
  - **Jobs.** `grind.Spec` and `nodepolicy.GrindJob` gain `level`
    (`pool-entry`, `credit-entry` or `transaction`) and `pool_id`. A job
    with a level works a `Slice` at a time, counts tries and layers like
    any job, and waits, saying why, while the target is not held.
  - **CLI.** `poon grind start|run` and `poon grind schedule add` take
    `-level` and `-pool-id`.
  - A job without a level is the pool-wide target, so every schedule from
    before reads as it did.
- **Choices made here:** a batch's layers are not a job's level (they go
  through the batch layer path), and a job with a level names its pool by
  id rather than by number, since pool numbers differ between batch
  versions.
- **Compatibility (White):** two optional keys in a node.json grind job.
  An older node reading node.json ignores them. Its strict bundle reader
  refuses a bundle that has them. No byte form changes.
- **Tests:**
  - `pkg/engine/s808_test.go`: the midstate search finds exactly the
    strongest layer `Leveled.Hash` gives over the nonces tried, with one
    worker and with three, and counts every try.
  - `pkg/p2p/s802_test.go` (`TestS808LeveledLayersAPeerTakes`): a layer on
    a pool entry, a credit entry and a transaction reaches a peer, which
    counts each. A target not held is refused before any search.
  - `pkg/grind/s808_test.go`: a job on a credit entry finds and counts
    layers. A job on a target not held waits and says so. Bad specs are
    refused. A schedule entry with a level round-trips, and one from
    before reads as the pool-wide target.
  - `pkg/cli/s808_test.go`: `grind schedule add` writes the level and
    pool id.
- **Left (S8-08 partly):** the GUI's job and schedule forms; `-work auto`
  sizing against `min_layer_strength` for the levels; O12.3's
  tries-per-second check across a level switch; the RPC takes the new
  fields already, as part of the job spec.
- **Consensus:** none. Layers at each level were already taken and
  counted (D276); only what this node grinds changes.

### D366. Credit series round 65 fixes: the builder ranks rivals on a head by the held pending transactions each includes (BLUE-096)

- **Decision:** `creditpool.Series.PlanPoolEntryHeld(k, held)` chooses,
  among the pending credit entries that extend one credit's head, the
  one that includes the most of `held`, then the one with the most
  transactions (D363), then the one kept first (lowest `pendSeq`)
  (RED-211, Black C39, which replaces C38's ranking and keeps its
  properties). `PlanPoolEntry(k)` is the same with nothing held.
  - `held` is the set of tids of the pending transactions per credit
    the node holds for that pool's credits (`mempool.Credits`, D357),
    each valid at its credit's head. `Engine.BuildPoolEntry` reads it
    (`heldTIDs`) under `ctMu` and releases `ctMu` before the credit
    pools' lock is taken (D357's order: `ctMu`, then that lock, then
    `mu`). A snapshot made stale meanwhile only changes what this node
    names.
  - A credit is shared, so with transaction count first a holder of two
    portions could name a self-transfer of both (never sent as
    transactions) over the entry with another holder's pending payment,
    whatever the arrival order. Now an entry that leaves out a payment
    the node holds loses to one that includes it. A holder who sends
    the self-transfers as transactions gets them into the set, and the
    node's own entry then includes them with the other payment.
  - Whose entry it is plays no part: the node's own wins only by
    including more of what is held, and with as many held a peer's
    first-seen entry is named. Nothing a peer states but has not proven
    is read (RK6.3). An empty entry has nothing held and no
    transactions, so it never beats a paying one (C38, D363).
  - Only what this node names in its own pool entry: the pending sets'
    take and eviction, Prune and selection are unchanged, and a heavier
    history that names the self-transfer is still taken and selected
    (C9). S8-03's choosing rule must keep this property.
- **Tests:** `pkg/engine/blue096_test.go`: three cycles in which the
  node's entry with Alice's held payment (1 transaction) and Mallory's
  self-transfer of two portions (2 transactions, sent after it) are
  pending on one head; each pool entry names Alice's entry and her
  payment leaves pending (Red measured Mallory's named five times in
  five); a peer's entry with both held payments beats the node's own
  with one, and with the same held payments a peer's first-seen entry
  beats the node's own, the same pool entry in 20 builds; a node whose
  own plan names Alice's entry still selects a heavier peer history
  naming Mallory's. The BLUE-095 tests pass unchanged. Each of these
  reverts makes one fail: the engine passing nothing held, count ranked
  before held, the last seen as tie-break, held read from other pools.
- **Why:** RK6.3 says a peer cannot steer the building choice; S8-02's
  purpose is that a payment made on one node is included.
- **Consensus:** none. What a node builds is node policy (NP 10); no
  rule, weight or selection changes, and no depth limit.

### D367. Credit series round 66: the building choices (S8-03, NP 10)

- **Decision:** node.json gains a `build` section (`nodepolicy.Build`),
  the node's building choices from NP 10, all node policy:
  - `off` (follow only), `no_credit_entries` and `no_pool_entries`:
    whether to build, and which kind.
  - `for`: the series built for, each whole or limited to `pools`
    (indexes: their credit entries and pool entries) and `credits`
    (serials: their credit entries, not their pools' pool entries).
    Empty: everything the node follows. At most 256 series
    (`MaxBuildScopes`) and 4096 pools or credits each (`MaxBuildList`).
  - `rivals`: the rule among rival pending credit entries on one head
    that the node's pool entry names (`creditpool.Rule`):
    `transactions` (the default, D363's order), `weight` (the weight the
    node counts on the entry from layers it holds and checked, own(m),
    then transactions) or `first-seen`. Every rule ranks first by how
    many of the node's held pending transactions each includes, as D366
    requires of S8-03, and every rule ends on the entry kept first, so
    the choice never follows map order. No rule reads a weight a peer
    states but has not proven (RK6.3).
  - `Node.BuildCreditEntry` and `BuildPoolEntry` read the running
    policy's `build` and return `nodepolicy.ErrNotBuilding` for a build
    it leaves out; `Engine.BuildPoolEntryBy` and
    `creditpool.Series.PlanPoolEntryBy` take the rule
    (`PlanPoolEntryHeld` and `BuildPoolEntry` keep the default).
  - When to build: when the owner asks (`poon build credit|pool`,
    S8-15, D368). NP 10 sets no timer and none is added.
- **Tests:** `TestS803RivalRulesRankHeldFirst` (engine: each rule's
  pick with nothing held, a counted layer moving only the weight rule,
  and every rule naming the entry with the held payment over a rival
  with more transactions and more weight; moving weight above held
  makes it fail), `TestS803ARuleNeverOutweighsAHeavierPeerHistory`
  (C9), `TestS803ANodeSetToBuildForPoolPBuildsOnlyForP` (p2p: pools,
  credits, another series, `off`, and with building off a peer's pool
  entry for an unbuilt pool taken and selected), `TestS803BuildSettings`
  (nodepolicy: validation, node.json round trip, the scope answers).
- **Why:** S8-03's done test (S7-06's, unchanged): a node set to build
  for pool P builds only for P; given two rival credit entries for one
  head it builds on the one the rule picks; a peer's heavier history
  still wins; a peer cannot steer the choice with stated weights.
- **Consensus:** none. The settings choose only what this node builds
  and names (G17.4): taking, keeping, passing on and selection are
  unchanged, no setting refuses a heavier history and none limits by
  depth. node.json gains a key, so White checks the file (an older
  release keeps it as an unknown setting, W-1).

### D368. Credit series round 66: `poon build credit|pool` and `poon work -level -target` (S8-15)

- **Decision:** the CLI over the credit-path builder, with the RPC
  writes it needs (part of S8-10's "build a credit or pool entry; add
  layers at a level"):
  - `POST /v1/build/credit {series, serial, max_tries}` and
    `POST /v1/build/pool {series, pool, max_tries}` call
    `Node.BuildCredit` / `BuildPool` (the credit or pool under the
    series' selected batch version, `Engine.SelectedSeries`), which go
    through the build settings (D367), the builder (S8-02) and the full
    checks a peer's item has. The reply (`rpc.BuiltReply`) has `kind`,
    `hash`, `pool`, `pool_id`, `serial` and `txs` or `credits`,
    `strength`, `known`, `selected` (a pool entry the pool's selected
    history now ends in), `switched` and `entry` (hex).
  - `POST /v1/work/leveled {series, pool, level, target, start, tries,
    device, threads, for}` calls `Node.WorkLeveled` (S8-08) and replies
    with `rpc.LeveledReply`. Its tries are bounded as `/v1/work`'s
    (`WorkTriesFor`, and the time bound over `MaxWorkTries`).
  - Every input is bounded (RK13.2): `max_tries` at most
    `MaxBuildTries`, a serial or pool out of range and a bad level are
    `bad_request`, unknown fields are refused, nothing to build is
    `nothing_pending`, a target not held and a build the settings leave
    out are `conflict`.
  - `poon build credit -serial N [-max-tries N] [-bytes]` and
    `poon build pool -pool K | -serial N [-max-tries N] [-bytes]` print
    the reply (the bytes only with `-bytes`); `poon build` with no
    subcommand still builds a pool-wide entry until S8-19.
    `poon work ... -level L -target HASH` grinds at that level on the
    credit path; `-target` needs `-level`, `-level` needs `-target`, and
    `-entry` does not go with them.
  - The GUI parity list leaves out `build credit`, `build pool` and
    `work`'s `-level` and `-target` for a GUI round.
- **Tests:** `TestS815BuildCreditAndPoolAndWorkAtALevel` (cli, a
  running node: a claim built into a credit entry and a pool entry the
  pool selects, layers at the pool-entry and credit-entry levels, bad
  flag sets and a target not held refused),
  `TestS815BuildWritesAreBounded` (rpc).
- **Why:** S8-15's done test: each build makes the item S8-02 makes and
  prints its hash; `work` grinds a layer at the named level and target.
- **Consensus:** none. New RPC JSON is a local format; no wire change.

### D369. Credit series round 67: an empty entry never beats a paying one under any rival rule (C40)

- **Decision:** `creditpool.Series.PlanPoolEntryBy` ranks rivals on one
  head by held pending transactions, then a paying entry over an empty
  one, then the rule's own key (`weight`: own(m); `transactions`: the
  count; `first-seen`: none), then the entry kept first. So C38's
  property holds under every rule (Black R66 D, C40): a stranger's
  empty entry seen first, or carrying more counted weight, never keeps a
  paying entry out, even when no rival includes a payment the node
  holds.
- **Tests:** `TestC40AnEmptyEntryNeverBeatsAPayingOneUnderAnyRule`, for
  each rule an empty entry seen first and then with two counted layers
  against a paying one; without the paying key three cases fail.
  `TestS803RivalRulesRankHeldFirst` and the BLUE-095 and BLUE-096 tests
  pass unchanged.
- **Consensus:** none (node policy, NP 10).

### D370. Credit series round 67: claims, open and closed, on the credit path (S8-05)

- **Decision:** `wallet.Claim` claims a credit of a closed batch to the
  batch's claim address, in one output signed by its key, when that
  address is one of the wallet's single-key addresses, and marks the key
  used; otherwise it returns `wallet.ErrClosedBatch` before anything is
  sent, naming `poon wallet claim -to-policy NAME -out FILE` for a
  shared claim policy. `ClaimUnsigned` refuses a policy whose address is
  not a closed batch's claim address. An open batch's claim still goes to
  a fresh address. The rules themselves are TE 3's, unchanged
  (`tx.ErrClosedClaim`), and hold on the credit path's pending set.
- **Tests:** `TestS805OpenAndClosedClaimsOnTheCreditPath` (wallet, on an
  engine's credit path): Bob, holding no key for the claim address, is
  refused; Alice's closed claim pays the claim address and is built in;
  the claim key is not given out again; a closed claim with two outputs
  (`ErrClosedClaim`) or paid elsewhere is refused; an open claim split
  two ways is held, built in and read as two portions; an open claim of
  a credit someone holds is refused, by the engine and by Bob's wallet.
- **Consensus:** none.

### D371. Credit series round 67: settlement reads per level (S8-06, partly)

- **Decision:** `Engine.Settlement(id, m, tid)` reads what the node holds
  of one transaction at each level (G19.4, PP 7.2):
  - the layers counted on the tid (`TxLayers`) and whether it is in the
    pending set (`TxPending`);
  - a pending credit entry holding it (`Pending`, `PendingOwn`, the
    heaviest, lowest hash on a tie);
  - the selected pool entry including it (`Selected`, `Pool`, `Credit`,
    `Own` = own(m), `From` = from(p), `Bar` = bar_X(p)), from
    `poolhist.Pool.Settle`, which finds the pool entry through the tid's
    target index and walks the selected history from the tip down to it;
  - the batch version holding the pool (`Batch`, `BatchFrom` =
    from(batch) from `seriesver.Holder.BatchFrom`, `BatchSelected`; a
    series with one version of each batch has no rival, so it is
    selected with from zero).
  - `Level()` is the highest level it rests on; `Settled(level,
    threshold)` is true only for a selected pool entry in a batch on the
    selected chain whose number at that level reaches the receiver's
    threshold. A pending item never settles (RK5.6, BC3.26); the
    threshold is the receiver's own and changes nothing (B3.28).
- **Left:** the margin against a known rival with a conflicting spend
  (PP 7.3), and the wallet, RPC and CLI reads (with S8-10's "bar and
  margin per payment").
- **Tests:** `TestS806SettlementReadsPerLevel` (pending, pending credit
  entry with a tx layer, selected with own, bar and from, both rising as
  another credit's pool entry is built on top and the bar leaving that
  credit out, thresholds and unknown levels, nothing changed by reading,
  and a heavier rival without the payment unsettling it),
  `TestS806TheBatchLevelNamesTheBatchVersion`.
- **Consensus:** none: a local read.

### D372. Credit series round 68: settlement from branch sums (RED-212)

- **Decision:** `poolhist.Pool.Settle` no longer walks the selected
  history. Each branch of pool entries keeps, beside its Fenwick tree
  over own(p), two more:
  - `pbit` over each pool entry's pool part, the weight of its hash and
    the layers on it (`node.pw`);
  - `xs`, one per credit a pool entry of the branch names, over own(m) of
    that credit's credit entries on the branch, with their branch
    positions (`node.xw`, `node.xi`).
  - from(p) is `cum(tip) − cum(parent(p))`, and bar_X(p) is the same
    difference over the pool parts plus the same difference over credit
    X's sums (`xcum`). `Touch` keeps all three current as layers come in
    (an add for a rise, a rebuild of that branch's tree for a fall, which
    a held target's layers never make).
  - A read costs the forks on the selected history times log n. It walks
    no pool entries and no credit entries, and stops at no depth.
- **Tests:** `TestRed212SettleEqualsTheWalkWithoutWalking`: the sums give
  exactly the old walk's Pool, Credit, Own, From and Bar (the walk is kept
  as `settleWalk`, the test's reference) for three transactions, after 50
  pool entries above, layers on pool entries, credit entries and a tid
  below and above p, a switch to a heavier rival that keeps p, and 20,000
  pool entries above; one read at depth 20,000 stays under 1 ms.
- **Consensus:** none: a local read, with the same numbers (Black R67 D).

### D373. Credit series round 68: credit-path RPC reads and wallet (S8-10, S8-14, partly)

- **Decision (S8-10):** three GET reads answer from the node's checked
  state under the selected batch versions, by credit_id:
  - `/v1/settlement?series&serial&tid[&at&threshold]`: D371's read with
    its level, the item each level rests on, own(m), from(p), bar_X(p),
    the batch version and from(batch); with `at` (one of
    `engine.SettleLevels`) and `threshold` it adds `settled`, the
    receiver's local read (B3.28);
  - `/v1/credit/holdings?series&serial`: `Engine.CreditHoldings`;
  - `/v1/credit/pending?series&serial`: the pending set per credit.
  - RK13.2: every input is a hash, a serial the series has, or a listed
    level, refused with a 400 otherwise; `at` and `threshold` go
    together. They are GETs, so the view-only token reads them (G21.5).
    `rpc.Client.Settlement`, `CreditHoldings`, `CreditPending`.
- **Decision (S8-14):** `rpc.NewCreditWalletNode` is a wallet node that
  reads holdings from `/v1/credit/holdings` and a payment's standing from
  `/v1/settlement` (selected only in a batch version on the selected
  chain; pending while the pending set or a pending credit entry holds
  it, or a pool entry off the selected batch chain does). The wallet
  commands that read the node (`balance`, `claim`, `pay`, `receive`,
  `status`, `resend`, `submit`) and `poon pay` take `-credit-path` to use
  it. `poon claim` refuses, before sending, a claim of a credit in a
  closed batch to anything but the batch's claim address (D370's rule for
  the key-file command). `-credit-path` is terminal-only in the GUI
  (parity LEFT_OUT) and goes when S8-19 makes the credit path the only
  one.
- **Left:** S8-10's other reads (batch versions, pool history, credit
  chain, head proof, layers by level), the margin against a known rival
  (PP 7.3) and the renames; S8-14's `poon address` by credit. Until
  S8-19, a transaction is sent through `HandleTx`, which still asks the
  pool-wide pending pool, so a payment is taken only once the pool-wide
  path also holds its inputs.
- **Tests:** `TestS810SettlementReadFollowsTheLevels` (none, transaction,
  credit entry, pool entry; thresholds; holdings and pending; the view
  token reads all three), `TestS810CreditReadsAreBounded`,
  `TestS814ClaimAndPayByCreditOnTwoNodes` (p2p: Bob refused a closed
  claim before anything is sent, Alice's claim pays the claim address,
  Alice pays Bob on node a, Bob's wallet on node b reads it selected and
  his balance from the credit chain), `TestS814WalletAndPayReadTheCreditPath`
  (CLI), `TestS814ClosedClaimPaysOnlyTheClaimAddress`.
- **Consensus:** none: reads, and a refusal before sending that TE 3's
  claim rule would make anyway.

### D374. Credit series round 69: credit-path watch kinds and the route-table walk (S8-11, partly)

- **Decision:** the node tells each credit-path thing it does to pool
  observers (`Node.ObservePools`, `node.PoolEvent`), once, after taking it
  in, from its own builder or any peer: a credit entry, a pool entry, a
  pool's selected history switching (a pool entry or a layer), and the
  batch versions selecting another chain. The watch hub turns them into
  four new kinds:
  - `credit-entry` (hash, serial, previous, tids, pending);
  - `pool-entry` (hash, previous, credit entries, head_root, outcome);
  - `history-switch` (fork, pool entries out and in, credit entries
    displaced);
  - `batch-switch`.
  - Each event carries the pool index, pool_id and batch version, so
    `-kind`, `-pool`, `-serial` and `-tid` filter them as the other
    kinds (a batch switch names no pool).
  - RK13.1 and BC3.25: the RPC handler records every route it registers
    (`Handler.Routes`), and a test walks that table: with no token every
    route is refused, the view-only token is refused on every route that
    is not a GET, and it opens every GET.
- **Left:** the `batch` kind (a release taken in) and carried and void
  transactions on the credit path; O12.2's watch load measurement; the
  GUI's Watch view offering the new kinds (a GUI round).
- **Tests:** `TestS811CreditPathWatchKinds` (own builds told once each, a
  peer's rival made heavier told as `pool-entry` then `history-switch`
  once, naming in and out; `-kind pool-entry` and `-pool 0` filter),
  `TestS811ViewTokenWalksTheRouteTable`.
- **Consensus:** none: what a node tells its own watchers.

### D375. Credit series round 69: head proofs (S8-17)

- **Decision:** `poolhist.Pool.Proof(serial, at)` moves the head table to
  held pool entry `at` (the selected tip when zero) and reads the
  credit's head and siblings; `creditpool.Series.HeadProof`,
  `Engine.HeadProof` (by credit_id) and `GET /v1/proof/head?series&serial
  [&at]` serve it with the pool entry's byte form. A pool with no pool
  entry, or `at` not held, is not found.
  - `poon proof head -serial N [-at POOL_ENTRY]` prints the proof as JSON
    (`series`, `proof`, `pool_entry_bytes`).
  - `poon proof check FILE|-` checks it with no node, against the series
    in the node policy (`rpc.CheckHeadProof`): the series is the
    proof's, the serial is the named pool's, the pool entry decodes, is
    the one named and is of that pool, and the siblings lead to its
    head_root (`poolentry.CheckProof`). A file is read up to 64 MiB, with
    unknown fields refused (RK13.2).
  - Both are terminal-only in the GUI until a credit view shows proofs.
- **Tests:** `TestS817HeadProofsCheckAndForgeriesFail` (at the tip and as
  of an earlier pool entry, not found before any pool entry or for an
  entry not held; forgeries: a wrong sibling, a sibling too few or too
  many, an inner node as the head, another head, serial, pool, series
  or pool entry, bad bytes, and the padding leaf of a pool of 3),
  `TestS817ProofHeadAndCheckOffline` (CLI: made on one root's node,
  checked on another root with no node; an edited proof fails).
- **Consensus:** none: the head root rule (HR) is unchanged; these read
  and check it.

### D376. Credit series round 69 fixes: head proofs check what they can offline and the view token's are bounded (BLUE-097)

- **Decision:** two fixes to what a node serves and what a proof check
  says (RED-213, RED-214, Black C41). Nothing taken, checked or selected
  changes.
  - `rpc.CheckHeadProof` also runs `poolentry.CheckForm` on the pool
    entry, the same check a peer's pool entry gets on its own: a pool
    entry under the series' minimum entry strength fails (`ErrWeak`).
    It binds the head to that pool entry only: the pool entry's place in
    a history, its weight and whether it is selected are not checked,
    and a verifier learns those separately (from a node it trusts, or
    from the pool entries and weight above it). It is never proof of
    ownership on its own; S8-07 ships what places the pool entry.
  - `poon proof check` keeps `ok` but never prints it on its own: beside
    it, `head_matches_pool_entry`, a `not_checked` list (the pool
    entry's place in a history, its weight, whether it is selected) and
    a `note`.
  - `poolhist.Pool.Proof(serial, at, window)` moves the head table back
    to the selected tip before it returns, so the next reader rolls
    nothing. With `window` 0 or more it serves only the tip or one of
    the `window` pool entries below it on the selected history, found
    by a walk of at most `window` parents before anything moves
    (`ErrProofTooOld`); below 0, any held pool entry, as D375.
  - `creditpool.Config.ProofWindow` (0: `DefaultProofWindow`, 64) is the
    node policy setting `credit.proof_window` (floor 1, ceiling 1024).
    `Engine.HeadProof` and `creditpool.Series.HeadProof` take
    `anyHeld`. `GET /v1/proof/head` passes it for the full token only
    (`ServeHTTP` marks the full token in the request's context): the
    view token past the window is refused with 403 `forbidden` naming
    the setting, and the full token is served as of any held pool entry
    with no depth stop. A served proof is built exactly as before.
  - No per-token rate bound on `/v1/proof/head` (optional in C41).
- **Tests:** `TestBlue097AForgedPoolEntryUnderTheMinimumStrengthFails`
  (rpc: Red's forgery fails with `ErrWeak`; one ground to the minimum
  checks), `TestBlue097ProofCheckNamesWhatItDidNotCheck` (cli),
  `TestBlue097ProofWindowAndTheTableBackAtTheTip` (poolhist, depth
  20,000: the oldest refused within 64 in under 1 ms with no move, the
  unbounded proof byte for byte the table's there, a rival outside any
  window, the 64th below the tip served and the 65th not, the table at
  the tip after every read), `TestBlue097TheViewTokenIsServedWithinTheProofWindow`
  (rpc, window 1: the view token refused two below the tip, the full
  token served, the same proof for both within reach). The S8-17 tests
  pass unchanged.
- **Consensus:** none. A local check and a read bound: what the node
  serves, never what it takes or selects (no depth limit on acceptance).
  New node.json field `credit.proof_window` (omitempty).

### D377. Credit series round 70: credit proofs a wallet keeps and hands on, the credit chain read, and proof file formats (S8-07, S8-10's credit chain read, W-67)

- **Decision:** a credit proof shows a credit's state to someone with no
  node, and carries what places its pool entry (Black's R69 D note: a
  head proof alone binds the head to one pool entry only).
  - **The credit chain read.** `creditchain.Chain.Path(at)` (root to
    `at`, no gap, no state moved), `creditpool.Series.CreditChain`,
    `Engine.CreditChain` and `GET /v1/credit/chain?series&serial`: the
    credit's head in its pool's selected history and every credit entry
    from its credit root to it, in hex (`credit_id`, `credit_root`,
    `head`, `entries`). An empty credit reads as its root.
  - **The credit proof.** `poolhist.Pool.Below(back)` (the selected
    history's pool entries below the tip, oldest first, and the anchor
    the oldest names; at most `back` parents walked, nothing moved),
    `creditpool.Series.CreditProof(serial, back, anyHeld)` under one lock
    (the head proof at the selected tip, the credit chain to that head,
    the pool entries below), `Engine.CreditProof` and `GET
    /v1/proof/credit?series&serial[&back=N|all]`. `back` defaults to the
    node's `credit.proof_window`; the view token reaches back at most that
    far and never to the pool root (403 naming the setting, as D376); the
    full token to the pool root. The file is `kind` `poon-credit-proof`,
    `format` 1: `series`, `head_proof`, `pool_entries_below`, `anchor`,
    `credit_chain`.
  - **Its check, offline.** `rpc.CheckCreditProof(s, cp, trusted)`: the
    head proof as `CheckHeadProof`; each pool entry below decoded, of the
    pool, through `poolentry.CheckForm`, each naming the one before, the
    oldest the anchor and the proved one the newest; `trusted`, when
    given, must be the anchor or one of them, and the own work
    (`weight.OfStrength` of each hash, no layers) is summed above it; the
    credit chain replayed in full from the credit root through
    `creditchain.Chain.Add` (every witness checked), ending at the
    proved head, giving the credit's holdings there. `reaches_pool_root`
    says the anchor needs no trust.
  - **Commands.** `poon proof credit -serial N [-back N|all] [-tid TID]
    [-wallet FILE] [-out FILE]` fetches it, checks it as a receiver
    would, refuses it with `-tid` unless the chain holds that
    transaction (a payment's proof), and with `-wallet` keeps it as the
    credit's latest in `<wallet>.proofs/<series>/<serial>.json`
    (`wallet.KeepProof`, `KeptProof`), beside the wallet file, never in
    it. `poon proof check FILE [-anchor POOL_ENTRY] [-tid TID]` reads
    either kind; for a credit proof it prints `chain_replayed`,
    `pool_chain_linked`, the holdings, the anchor and the work above it,
    and a `not_checked` list (a heavier rival history, layers, other
    credits' entries in the pool entries, and an anchor neither trusted
    nor the pool root) with a note. Terminal-only in the GUI
    (`LEFT_OUT_SUBS`, G23.2).
  - **W-67.** A head proof file carries `"format": 1`. `rpc.DecodeProof`
    reads `kind` and `format` first and refuses a missing format ("made
    before proof files had one, make it again"), another format ("check
    it with the release that made it, or a later one") or another kind,
    before the strict decode, so a field a later format adds never fails
    as a bare unknown field. `CheckHeadProof` is unchanged.
- **Tests:** `TestS807CreditProofsCarryTheChainAndWhatPlacesThePoolEntry`
  (rpc: the empty credit and no proof yet; a claim and a payment built
  into two credit entries, the chain read, the proof one below the tip
  hanging from the first pool entry with the right work, the payment's
  tid in it and the receiver's 30 units in the holdings; `back all` to
  the pool root; a trusted pool entry counted above; forgeries: a credit
  entry dropped, the last dropped, two swapped, one edited, a pool entry
  below dropped or edited, another anchor, bad hex, another series,
  kind or head), `TestS807TheViewTokenReachesBackWithinTheProofWindow`
  (window 1: refused at 2 and all, the full token to the root),
  `TestW67ProofFilesCarryAFormatNumber` (none and 2 for both kinds,
  another kind, an unknown field in format 1 still refused),
  `TestS807ProofCreditKeptAndCheckedOffline` (cli: made and kept on one
  root, checked on another with no node, `-anchor`, `-tid` found and not
  found, an anchor not on the chain, the untrusted anchor named as not
  checked, no format and format 2 refused). `TestBlue097ProofCheckNamesWhatItDidNotCheck`
  writes its hand-made proof with `format` 1.
- **Consensus:** none. Reads and an offline check of the existing rules
  (credit entries, pool entries, head root); nothing taken, checked or
  selected changes, and the view token's reach is a serving bound only.

### D378. Credit series round 70: the wallet's tags become "PO-", and older wallet files are refused (S8-07, RK5.5, Q4, G2.4 in part)

- **Decision:** the wallet's own tags follow the owner's Q4 answer
  (rename every non-consensus tag to `PO-`, including key derivation, so
  every key made from a seed changes).
  - Wallet files are **format 2**: the seed is sealed with associated data
    `PO-wallet-seed-v1` and key *i* derives from HMAC-SHA256(seed,
    `PO-wallet-<algorithm>-v1` ∥ U32 i) (`wallet.DeriveTag`).
  - A **format 1 file with a sealed seed or derived keys** is refused with
    `wallet.ErrOldWallet`: pay its holdings, with the release that made
    it, to a wallet made with this release (`poon wallet create`), then
    retire it. It is not converted: its seed gives other keys here, so a
    conversion would leave its holdings at addresses the new wallet does
    not watch, and keeping the old derivation beside the new would reuse
    keys across the tags. Restoring its seed makes a new wallet with new
    keys, none of them the old tag's. The error names only the file.
  - A **watch-only format 1 file** (no seed, no derived key) holds nothing
    a tag made, so it is read as format 2 and written so at its next
    save, keeping fields it does not know (W-24).
  - **Left for G2.4's own change:** `policy.NewSigner`'s `PoON-key-v1`
    HKDF info (it turns every key file's seed into its key, so changing
    it changes the issuer and node keys already in node policies), the
    verified cache, logs and known preimages, and G2.6's label version in
    address strings.
- **Tests:** `TestRK55WalletsFromBeforeTheTagChange` (a new wallet is
  format 2; none of its 40 keys is one of the old tag's 40 from the same
  seed; format 1 with a seal, and with keys and no seal, refused, the
  error holding neither the sealed seed nor the seed; watch-only format 1
  opened and saved as format 2 with an unknown field kept; format 3
  refused).
- **Consensus:** none. A wallet habit: the protocol sees only policies,
  addresses and witnesses.

### D379. Credit series round 70: payment legs name their credit_id, and a signature for one credit is refused on another (S8-07, RK5.4, G19.6)

- **Decision:** every signature already signs `"PO-witness-v1" ∥ tid`, and
  the tid covers `credit_id = pool_id ∥ serial` (D241), so the network
  never takes a witness made for one credit on another. The payment file
  `poon sign`, `cosign` and `submit` pass around now says so and checks
  it before anything is signed:
  - each leg carries `credit_id` (pool_id/serial in full,
    `wallet.CreditIDText`); `DecodeLeg` refuses a leg whose credit_id is
    not its transaction's (`wallet.ErrOtherCredit`). A leg from before
    has none and is read as before (its pool_id and serial are checked).
    No format change: an older signer that ignores the field still
    checks pool_id and serial (W-25);
  - `SignWith` (`poon sign`), `Cosign` and `Submit` verify every
    signature gathered so far on the leg's tid and refuse one that does
    not verify, naming the credit, so a signature moved from another
    credit's leg is caught before more are added beside it;
  - `poon sign`'s report names each leg's `credit_id`.
- **Tests:** `TestRK54APayloadSignedForOneCreditIsRefusedOnAnother`
  (a 2-of-2: a signature for credit 1 moved to the same payment on
  credit 2 refused by `SignWith` and `Cosign`; a leg naming credit 1 over
  credit 2's transaction refused; credit 1's finished witness verifies
  there and not on credit 2's transaction; a leg with no credit_id still
  signs).
- **Consensus:** none: the witness message and tid are unchanged; this
  is what the wallet's files say and check.

### D380. Credit series round 70: the `batch` watch kind (S8-11, leftover)

- **Decision:** the node tells its pool observers each batch release it
  takes in, once: `TakeReleaseContext` for a release on the chain it runs
  and `TakeRival` for one of another version, only when the call took it
  (of several peers sending the same release, only one is told, as
  ORANGE-036 passes it on once). Releases read from node.json or
  versions.json at start are not told. The watch hub turns it into the
  kind `batch`:
  - `release`: the batch's fields under a batch file's names
    (`batch_serial_id`, `previous`, `pool_count`, the start and end pool
    and credit serials, `issuer`, `claim_address`) and `rival`; `batch`
    is its batch id; no pool is named.
  - `filter.Filter.MatchBatch`: `-series` as for any event; a `-pool` or
    `-serial` value matches when it falls in the batch's pools or
    credits; a filter on addresses, policies or tids selects no batch.
  - `poon watch -kind batch` takes it (filter.Kinds, so `-kind` lists it).
  - GUI: `batch` is in `LEFT_OUT_CHOICES` for `watch -kind` until a GUI
    round adds it to the Watch view.
- **Tests:** `TestS811BatchKind` (watch: a release on the running chain
  and a rival told once each, a repeat not told; `-kind batch`, `-pool`
  and `-serial` by the batch's ranges, `-address` and `-kind pool-entry`
  nothing; the JSON names).
- **Consensus:** none: what a node tells its own watchers, after it took
  the release by the same checks as before.

### D381. Credit series round 70: carried and void on the credit path (S8-11, leftover)

- **Decision:** after a pool's selected history switches on the credit
  path, every displaced transaction is unchanged, carried or void (TE
  5.4), and the watch stream tells the carried and void ones.
  - `poolhist.Switch.Included`: the tids the credit entries of `In` hold
    for the credits `Displaced` names (from the tids each held pool entry
    keeps; set only when something is displaced). A displaced
    transaction among them is unchanged: the rival holds it too, in
    another credit entry.
  - The engine (`recheckCredits`, from `afterPoolResults` after a pool
    page or a layer) sorts the rest with `poolhist.Sort`, in the old
    order, as it offers each back to the pending transactions per credit
    at its credit's new head: carried when it still applies there
    (whether or not the set keeps it: full, known, or a rival pending;
    also when it spends a portion a carried one made, or the set holds
    it back for depending on a pending one), void when the head check
    refuses it or its credit is no longer routed (another batch version,
    SB 7.4). The tids go in the switch's `Carried` and `Void` before the
    node tells anyone of the switch.
  - Watch: `history-switch` lists `carried` and `void`; then one event
    per transaction, kind `carried` or `void`, with `tx`, `tid` and
    `displaced_from` (the credit entry that held it), filtered by tid,
    address, serial and pool as a transaction. An unchanged one has no
    event.
  - GUI: `carried` and `void` are in `LEFT_OUT_CHOICES` for `watch -kind`.
- **Left:** pending transactions a batch switch drops are not told as
  void (the pool-wide path tells them as `dropped`); O12.2's watch load
  measurement.
- **Tests:** `TestS811CarriedAndVoid` (watch, two nodes: a's claims of
  credits 5 and 7 displaced by b's rival with claims of 6 and 7; 5
  carried and pending again at its credit, a's 7 void and not pending,
  each told once, listed on the history-switch, `-kind void` selects
  one), `TestSwitchNamesTheIncludedTIDs` (poolhist: the same claim in
  another credit entry of the rival is named, the others not).
- **Consensus:** none. Which pending transactions a node keeps after a
  switch is node policy and was already this check (D357); the sorting
  only names the outcome. Selection is untouched.

### D382. Credit series round 70: `poon history` fields in credit-series names (S8-16)

- **Decision:** the views (`poon pools`, `history`, `pending`, `unspent`,
  `tx`, `address`) and `poon watch` print these fields under their
  credit-series names:

  | Old | New | Where |
  | --- | --- | --- |
  | `first_serial` | `start_credit_serial_id` | pools |
  | `last_serial` | `end_credit_serial_id` | pools |
  | `branches` | `inactive_histories` | pools |
  | `parent` | `previous` | history entries, watch `entry` |
  | `serial` | `credit_serial_id` | every transaction (pending, tx, history, address, watch), holdings |
  | `input` | `portion` | holdings (unspent, address) |
  | `reverted` | `out` | watch `switch` |
  | `applied` | `in` | watch `switch` |

  - Each old name is printed beside the new one, with the same value,
    until the GUI reads the new names, as D358 kept the old batch
    subcommands; S8-18 drops the old names (Q2). The map is
    `watch.OldNames`; the old values sit in `Old*` fields filled where
    the views and events are made. The GUI's History and Watch views
    read the old names today (first_serial, last_serial, branches,
    entries' parent, serial), so the GUI round moves to this map.
  - `-o table` shows each such field once, under the new name
    (`dropOldNames`).
  - `-kind` (on `poon watch`) takes every watch kind, now with `batch`,
    `carried` and `void` (D380, D381); the views take no `-kind`
    (GREEN-041).
  - Not renamed: `entries`, `height`, `tip`, `pending`, `waiting`,
    `tx_count`, `txs` and the event kinds, which are already credit-series
    words or name the pool-wide path that S8-19 retires.
- **Tests:** `TestS816NewAndOldNames` (watch: pools, a history page,
  pending, holdings and the events of a claim, a spend and a switch carry
  every renamed field under both names with the same value; it fails if
  an old name is dropped before S8-18), `TestS816TableShowsTheNewNameOnly`
  (cli: JSON has both names, a table the new one only). The GUI's parity, History,
  Watch, views and QoL checks pass unchanged.
- **Consensus:** none: local JSON names.

### D383. Credit series round 70: batch versions and chain reads, and rival versions in `poon batch list` (S8-10, S8-13, partly)

- **Decision (S8-10):** two GET reads show a series' batches from the
  node's checked batch versions (`pkg/rpc/batchread.go`):
  - `/v1/batches?series[&from&limit]`: the selected chain from batch
    `from`, oldest first, a page of `limit` (default 32, 1 to 256) with
    `more`;
  - `/v1/batch/versions?series&batch[&count]`: every held version of
    batches `batch` to `batch+count-1` (`count` 1 to 100), by batch and
    then by id: the selected one and its rivals.
  - Each version carries its batch id, `previous` (the chain link),
    `selected`, `weight` (weight(batch k)), its two parts `layers` and
    `pools`, `from` (from(batch k), what the versions are selected on,
    SB 7.2), `layer_count` and its release. On a series with one
    version of each batch (`weighed: false`) nothing selects between
    versions: the one version is listed selected, with no weights, and
    a batch the series implies shows its `batch_body` instead of a
    release.
  - New library reads: `seriesver.Holder.Versions(k)`, `Chain(from, n)`
    and `BatchLayerStat(id)` with `seriesver.Version`;
    `batchver.Versions.Parts(id)`; `Engine.BatchVersions` and
    `BatchChain`. A versions read costs the versions of the batch plus,
    for each rival, the versions built on it (batchver `From`).
- **Decision (S8-13):** `poon batch list FILE -versions` adds a
  `versions` list from the running node (`-root`, `-policy`, `-dir`):
  one short row per held version of each listed batch (batch, batch id,
  previous, selected, weight, from, batch layers), at most 100 batches.
  `poon series batches` does not take it. `-versions` is terminal-only
  in the GUI (parity LEFT_OUT) until a GUI round moves the batch forms
  to `poon batch`.
- **Left:** S8-13 keeps the old `series release|batches|add-release`
  subcommands for S8-18.
- **Tests:** `TestS810BatchVersionsAndChainReads` (the chain with its
  links and pages; a rival chain listed unselected at both batches; a
  batch layer in `layers`, `layer_count` and `from`, weight = layers +
  pools ≤ from), `TestS810ReadsOfASeriesWithOneVersionPerBatch`,
  `TestS813BatchListShowsRivalVersions` (CLI: rivals given with `poon
  batch add` listed not selected; the plain list asks no node; table
  output).
- **Consensus:** none: reads of what the node already holds and selects.

### D384. Credit series round 70: the pool history read (S8-10, partly)

- **Decision:** `GET /v1/pool/history?series&pool[&after&limit&rivals&heads&heads_from]`
  pages a pool's selected history from the node's checked state:
  - the pool id, pool root, selected tip, height and the history's
    weight;
  - up to `limit` (default 32, 1 to 256) pool entries after `after` (a
    pool entry on the selected history; default the pool root), oldest
    first, with `more` and `on_path` (false, and nothing listed, when
    the anchor is not on the selected history). Each has its hash,
    previous, head_root, the credit entries it lists (hash, serial,
    transaction count), own(p), the layers it counts and the history's
    weight up to it;
  - `rivals` (0 to 32): the inactive histories' tips, heaviest first,
    with their weights (`poolhist.TopK`);
  - `heads` (0 to 1024) from `heads_from` (below the pool size): each
    credit's head at the selected tip, with `root` when it is still its
    credit_root.
  - It walks `poolhist.Pool.After`, so a page costs the history's
    branches plus what it returns, never its length before the anchor.
    A pool the node holds nothing of answers an empty history and makes
    no pool history for the read (D357). The pool is looked up in the
    selected version of the batch that holds it (`Engine.PoolHistory`,
    `creditpool.Series.History`).
- **Tests:** `TestS810PoolHistoryAndLevelLayers` (empty pool with
  every head a credit root; after a claim, credit entry and pool entry:
  the entry, its credit entry and the moved head; pages after the tip,
  after a hash not held, heads from 1; own(p) grows with layers; the
  view token reads all four reads), `TestS810BatchAndHistoryReadsAreBounded`.
- **Consensus:** none.

### D385. Credit series round 70: the layers-by-level read (S8-10, partly)

- **Decision:** `GET /v1/layers/level?series&level&target[&pool&from&limit]`
  shows what the node counts on one target at one level: `held`, the
  layers' `weight`, their `count`, and a page of up to `limit` (default
  256, 1 to 4096) of their nonces in the order counted from position
  `from`, with `more` (with the level and target each nonce makes the
  layer, as a layers ask answers, D312). `level` is `batch`,
  `pool-entry`, `credit-entry` or `transaction` (`tx` reads as
  `transaction`); below the batch level `pool` names the pool the
  target is of, looked up in the selected batch version, and a batch
  layer's target is a batch id. A series with one version of each batch
  counts no batch layers. New `tally.Tally.Count`, `Engine.LayersAt`.
- **Tests:** in `TestS810BatchVersionsAndChainReads` (a batch layer, and
  a batch not held) and `TestS810PoolHistoryAndLevelLayers` (two layers
  on a pool entry paged one at a time), `TestS810BatchAndHistoryReadsAreBounded`
  (RK13.2: every bad level, target, pool, page and offset is a 400).
- **Left for S8-10:** the margin against a known rival (PP 7.3) and the
  renames; the credit chain read is the wallet lane's (S8-07).

### D386. Credit series round 70: bounty offers name a level and target (S8-09)

- **Decision:** `poon bounty post -target HASH -level LEVEL` posts an
  offer of kind 2 (`bounty.KindLeveled`, D315) for a layer at LEVEL on
  HASH. LEVEL is `batch`, `pool-entry`, `credit-entry` or `transaction`
  (`tx`), read by `rpc.BountyLevel` (a grind job's `grind.ParseLevel`
  plus `batch`, which a bounty may offer). HASH is a batch id, pool
  entry hash, credit entry hash or tid.
  - Below the batch the pool is named with `-pool K` or `-serial N`,
    as `poon work -level` does; with neither the CLI refuses and the
    RPC answers 400. A version's tally is not split by pool, so the
    node cannot find the pool from the target alone the way GREEN-061
    finds a pool-wide entry's. A batch layer names no pool: `-pool`
    and `-serial` are refused with `-level batch`, and its pool id is
    zero.
  - `POST /v1/bounty/post` takes `level` and `target`; `entry` becomes
    optional (omitted when zero). With `level` or `target` the request
    is a leveled offer: both are needed, `entry` is refused, and the
    offer's `pool` is the named pool's index and `pool_id` its id.
    `PostBounty`'s checks are unchanged: the target must be held, and
    the strength at least the series' layer floor.
  - `poon bounty work` (`/v1/bounty/work`) grinds a kind 2 offer's layer
    with `Engine.GrindLeveled` at the offer's level on its target, in the
    same chunks and from the same random start as before; a kind 1 offer
    is ground pool-wide as before. Workers still state their maximum
    strength (D202); nothing about leases or claims changes.
  - `poon bounty pay` needed no change: it pays the claim's address
    from the wallet whatever the offer's kind, and the grinder is told
    with the tids. This is the S6-14 bounty test's "paid" half.
  - `-entry` stays and posts the pool-wide offer (kind 1), as `poon
    build` keeps building the pool-wide entry, until S8-19 makes the
    credit path the only one. The GUI's Post form still sends `-entry`;
    `-target` and `-level` are LEFT_OUT in `gui/e2e/parity.mjs` until a
    GUI round adds them. **For the lead:** the step list's "`-entry`
    becomes `-target`" is read as "`-target` with `-level` is added, and
    `-entry` goes with the pool-wide path at S8-19"; dropping `-entry`
    now would break the GUI form, which Source does not edit.
- **Tests:** `TestS809OfferAtEachLevelIsPostedTakenAndPaid` (p2p: at
  each of the four levels the offer is posted, leased to a grinder
  stating its maximum strength, claimed with a layer at that level,
  counted there, and paid, the grinder told with the tid),
  `TestS809BountyAtALevelIsPostedWorkedAndPaid` (cli, two nodes: posted
  by `-pool` and by `-serial`, refused for bad flag sets and a target
  not held, no lease over the grinder's maximum strength, worked at the
  level, paid from the wallet with `poon bounty pay`, the grinder told
  with the tid). `TestBountyMarket` and `TestBountyOnALeveledTargetIsPostedAndTaken`
  pass unchanged.
- **Consensus:** none. Nothing in the market is part of the history
  (D196); the offer form is D315's, unchanged. No new wire message,
  feature version or setting.

### D387. Credit series round 70: an offer cannot be replayed at another level or target (RK13.5)

- **Decision:** nothing new is built; the test pins what D315's form
  gives. A kind 2 offer's level, target and pool id are in its bytes and
  so in its id (`sha256` of the bytes), so:
  - an offer changed to name another level, target or pool id, or
    turned into a kind 1 offer on the same hash, is another offer, which
    the payer never posted: a take on it gets a grant of 0 seconds, and
    a claim on it is answered `closed`;
  - a lease on one offer is no lease on the payer's offer at another
    level: a claim there is answered `no lease`;
  - a claim's nonce is checked as a layer at the offer's level on its
    target only (`layer.Leveled` hashes the level and target in), so a
    layer ground at another level, or on another target, is answered
    `too weak` and recorded as no claim, however strong it is where it
    was ground. One under the series' floor at the offer's level stays
    an offence, as before (Black, Round 36).
- **Tests:** `TestS809OfferCannotBeReplayedAtAnotherLevelOrTarget`
  (p2p).
- **Consensus:** none.

### D388. Credit series round 71: the node takes a submitted payment on the credit path when the pool-wide ledger lacks its inputs (S8-04)

- **Decision:** `POST /v1/tx` goes through `Node.SubmitTx` and
  `Engine.SubmitTx`. That is `HandleTx(t, Pushed)` as before, with one more
  case: when the pool-wide pending pool refuses the transaction only
  because the pool-wide history does not hold what it spends (an input not
  unspent there, `tx.ErrMissingInput`; its credit not claimed there,
  `tx.ErrNotClaimed`; or an input that is the output of a transaction only
  pending there, `mempool.ErrDependsOnPending`, as a claim the credit path
  built in but the pool-wide path never did), it is checked in full
  (`tx.Check`, witnesses included) at its credit's head and, if the
  pending set per credit takes it, held there alone. The reply says
  `credit_only` and `forward` is false. The credit-path builder builds
  from the set as from any held transaction.
  - Every other refusal is answered as before. When the set refuses too,
    its own error is returned (a repeat, a rival, a bad witness, unknown
    inputs), unless the set does not hold the credit, when the pool-wide
    error is.
  - Only this node's interface takes this way. A peer's transaction
    (`HandleTxFrom`) still goes through `HandleTx`, unchanged: the
    pool-wide path is otherwise as it was.
  - Not forwarded: a peer would ask its own pool-wide pool and refuse it.
    Passing it on needs no new message type or wire change (type 10 carries
    it), but it needs peers to take it the same way, which is S8-19's peer
    side, read by Black in that Part D. Peers get the payment once the
    credit-path builder includes it in a credit entry (types 15 and 16).
  - Not written to the pool's log: a credit-only transaction held per
    credit does not come back after a restart, as the set per credit is
    otherwise rebuilt from the pool-wide replay. The wallet resends a
    leg still pending (RK10.2, `poon wallet resend`). Keeping them across
    a restart goes with S8-19.
  - `rpc.WalletNode.Submit` asks, on a refused repeat, the path the
    wallet reads (`Payment`), so a leg held only per credit counts as sent.
- **Tests:** `TestS804SubmitTakesACreditOnlyPayment`,
  `TestS804SubmitTakesAPoolWideTransactionAsBefore` (engine: a peer's copy
  is still refused, a repeat, a rival, a forged witness and unknown inputs
  are refused, nothing else is held, the payment is built in and leaves
  the set; a spend of a claim only pending pool-wide is taken),
  `TestS814SubmitCreditOnlyAndReadTheAddressByCredit` (rpc).
- **Consensus:** none. No validity rule changes: a transaction is held only
  if valid at its credit's head under TE 3, as S8-01's set already checks,
  and nothing about entries or selection changes. No wire change, no new
  setting.

### D389. Credit series round 71: the wallet commands and `poon pay` read the credit path by default (S8-04, S8-14)

- **Decision:** `-credit-path` on `poon pay` and on the wallet commands
  that read the node (balance, claim, pay, receive, status, resend,
  submit) is on by default: holdings and payment standing come from each
  credit's chain by credit_id (`rpc.NewCreditWalletNode`, D373).
  `-credit-path=false` reads the pool-wide ledger, kept as an opt-out
  until S8-19 retires that path; `-credit-path` alone is accepted and
  changes nothing. The GUI runs the same commands, so it reads the credit
  path too; turning it off stays terminal-only (parity note).
  - `poon pay`'s hint for a key that holds too little (GREEN-069) reads
    the address by credit (D390) when paying by credit, so it names the
    credits the key holds there.
  - Tests that build on the pool-wide path (`poon build`, type 11) pass
    `-credit-path=false` (helper `poolWide` in the cli tests); they test
    that path and stay until S8-19's inventory ports or retires them.
- **Tests:** `TestS814WalletAndPayReadTheCreditPath` (cli: balance and
  status by default on the credit path and pool-wide with the flag off; a
  wallet payment and a `poon pay` of portions only the credit path holds
  are taken, `credit_only`, and selected once built, with no pool-wide
  entry; the no-serial hint names credit 6), the GUI end-to-end runs.
- **Consensus:** none. A local read and the default of a client flag.

### D390. Credit series round 71: `poon address` by credit (S8-14)

- **Decision:** `GET /v1/credit/address` and `poon address ADDRESS
  -credit-path` read one address by credit on the credit path
  (`Engine.CreditAddress`): for each credit read, the address's portions
  at the credit's head (`CreditHoldings`) and the pending transactions of
  that credit that pay it (`received`) or spend a portion it holds
  (`spends`), with each row's credit_id and serial, `balance` and
  `credits` (units per serial).
  - Which credits: the `-serial` ones (at most 4,096), or else the
    credits the node holds a credit entry of (`creditpool.HeldCredits`, in
    every batch version held, `seriesver.AllPools`) or a pending
    transaction of, from serial `-from` on, in serial order, `-limit` at
    a time (`credits`: default 256, floor 1, ceiling 4,096), with `next`
    the `-from` of the rest. A credit the series does not route or the
    node does not follow is skipped. So a request never walks a whole
    series, and a credit with no entry anywhere holds nothing to show.
  - `-holdings N` keeps the first rows; `balance` and `holdings_count`
    cover every one read, as the pool-wide read does (D230).
  - Opt-in, not the default: the pool-wide `poon address` keeps its
    output (history and `next` per pool), which the GUI's address view
    reads. `-below` and the pool, address, policy and tid filters are
    refused with `-credit-path`; `-from` is refused without it.
- **Tests:** `TestS814AddressReadByCredit` (engine: holdings and pending
  before and after the build, pages of one credit, unknown series),
  `TestS814SubmitCreditOnlyAndReadTheAddressByCredit` (rpc, with bad
  input refused), `TestS814WalletAndPayReadTheCreditPath` (cli: by
  serial, across credits, pages, refused flag sets).
- **Consensus:** none. A local read; GET, so the view-only token reads it.

### D391. Credit series round 71: a credit proof can start after a kept credit entry (`since`, RED-215)

- **Decision:** `since` joins credit proof format 1 before the tag
  (White's preferred choice, R70 D), on Black's R70 D terms:
  - The proof file gains an optional `since` (a credit entry hash). With
    it, `credit_chain` holds only the entries after `since`. Without it,
    the chain starts at the credit root, which stays the default. Format
    1 stays strict, and the format number is unchanged.
  - The node makes it: `GET /v1/proof/credit?since=H`,
    `creditpool.Series.CreditProof(…, since)`, through
    `creditchain.Chain.After`. A `since` that is not on the chain from the
    credit root to the head is refused (404). `since` equal to the credit
    root gives the full proof, and `since` equal to the head gives an empty
    chain.
  - A proof with `since` never checks alone. `rpc.CheckCreditProof`
    refuses it with `ErrProofSince`. `rpc.CheckCreditProofKept(s, cp,
    kept, trusted)` first checks `kept`, a full proof of the same credit,
    in full with nothing trusted. It then replays `cp`'s chain on the
    chain built from `kept`, right after `since`, which must be on
    `kept`'s chain. So the holdings come from the same entries passing the
    same checks from the same credit root as a full replay. Nothing the
    sender states alone is trusted. A kept proof that is trimmed itself,
    or of another credit, is refused. The pool chain, anchor and head proof
    are checked as before, from `cp` alone.
  - `rpc.JoinCreditProof(cp, kept)` turns a checked trimmed proof into the
    full one, which checks alone with the same holdings.
  - `poon proof credit -since CREDIT_ENTRY` writes the trimmed proof. It
    is checked before it is written, against the wallet's kept proof when
    that holds `since`, and otherwise against the node's full proof, read
    again once if the tip moved. `-wallet` keeps the full (joined) proof,
    so the wallet's kept proof always works as a base.
  - `poon proof check FILE -kept FILE` or `-wallet FILE` checks a trimmed
    proof against the kept one. `-wallet` also keeps the checked proof
    beside the wallet, joined into a full one, so a receiver that kept
    one proof can check every later trimmed proof.
  - The check output gains `since` and `since_entries`. `credit_entries`
    still counts the whole path.
- **Why:** a credit's chain grows by one entry for each credit entry ever
  selected on it, and anyone can add empty ones (RED-215). With `since`, a
  holder hands on only what the receiver lacks. Putting it in format 1
  before the tag means every tagged checker reads both forms (W-67's
  format number would otherwise make a trimmed proof format 2, which
  older checkers refuse).
- **Left:** a receiver's kept full proof still grows locally with the
  credit. Each check reads it up to `-max-mib` (D392). Keeping a trimmed
  proof on top of an earlier kept one, instead of the joined full one, is
  a later wallet habit if it is ever needed. It needs no format change.
- **Tests:** `TestRED215ProofSinceAKeptEntryGivesTheFullReplaysHoldings`
  (rpc), `TestRED215AfterAndPathPage` (creditchain),
  `TestRED215ProofSinceKeptAndChecked` (cli).
- **Consensus:** none. This is a proof file and read change only.
  `creditchain` gains reads only (`Depth`, `After`, `PathPage`), and
  nothing taken, checked or selected changes. **Format:** credit proof
  format 1 gains the optional `since` (for White's freeze list).

### D392. Credit series round 71: no credit proof the node makes is refused unannounced, and the credit chain read has pages (RED-215)

- **Decision:**
  - `poon proof credit` warns when the proof it writes, or the proof it
    keeps, is over half of the 64 MiB that `poon proof check` reads by
    default. The warning goes in the report's `warning`, or to stderr
    when the proof goes to stdout. It names `-since` and `-max-mib`.
  - `poon proof check -max-mib N` raises what a check reads, for the
    proof and the kept proof: floor 64 (the old limit, the default),
    ceiling 4096. Over the limit, the error names both ways out. So a
    full proof is never uncheckable for good: a receiver can raise the
    limit, and with a kept proof a holder can hand on a small trimmed one
    (D391).
  - `GET /v1/credit/chain` takes `from` (the first entry, 0 the oldest,
    default 0) and `limit` (default 256, ceiling 4096, 0 or over refused),
    like the other S8-10 reads. The reply gains `from`, `length` (the
    whole path) and `more`. `creditchain.Chain.PathPage` walks parent
    links from the head and copies only the page. `rpc.Client.CreditChain`
    reads the first page, and `CreditChainPage` reads any page.
- **Why:** Black's R70 D terms: "No check limit may make a credit's proof
  unprovable for good", and pages follow the other S8-10 reads. A page of
  4096 entries with no transactions is under a megabyte (about 180 bytes
  each, RED-215).
- **Tests:** `TestRED215CreditChainReadIsPaged` (rpc),
  `TestRED215ProofSinceKeptAndChecked` (cli: warning bound, `-max-mib`
  floor and ceiling), `TestRED215AfterAndPathPage` (creditchain).
- **Consensus:** none. This is a local read and CLI change.

### D393. Credit series round 71: the margin against a known rival (S8-06)

- **Decision:** the settlement read gives the margin against a known
  rival (PP 7.3, G10.8). When a selected pool entry includes the
  transaction, `poolhist.Pool.Settle` also returns `Rival` and `Rivals`:
  - a rival is a held inactive history (PP 5.4) holding a spend that
    conflicts with the transaction: another transaction spending one of
    its portions, or, for a claim, another claim of the same credit (a
    credit's first credit entry holds exactly one claim). A rival with no
    conflicting spend only delays the payment (PP 6.4) and is left out;
  - `Rival` names the heaviest such history, which is the one with the
    least margin (lower tip hash on a tie): its tip, the fork (the last
    pool entry it shares with the selected history, or the pool root),
    the conflicting tid (the lowest it holds), the selected history's
    weight after the fork (`Payment`) and the rival's (`Weight`).
    `Rival.Margin()` is `Payment − Weight`, with `behind` when the rival
    is heavier (a weight is never negative), which is seen only between
    a layer and the reselect it calls for. `Rivals` counts them.
  - The pool keeps an index of what each held transaction spends,
    filled as a pool entry is held and emptied as it is dropped, so the
    read finds conflicting spends without walking any history, and tells
    whether one is on a held history's tip by branches (as `fork` does).
    It walks no pool entry and stops at no depth (Black's R68 note); its
    cost is the conflicting spends times the held tips times the forks
    on a history, all bounded by `Prune`. With no conflicting spend held,
    it is one map lookup per input.
  - `creditpool.Series.Settlement` and `Engine.Settlement` carry it
    unchanged (embedded). Only the pool-entry level has a known rival:
    a transaction held only pending or in a pending credit entry is not
    in a history, so it has no margin; and a rival batch version has its
    own pool ids (pool_id depends on batch_id), so none of its
    transactions spends the same portion (from(batch) stays the batch
    level's number).
  - `From`, `Bar`, `Own`, `Level()` and `Settled` are unchanged:
    `Settled` never reads the margin (RK5.6, BC3.26, B3.28).
- **Left:** a rival that conflicts only with an ancestor of the
  transaction (a double spend further up the portion graph, which voids
  the payment too) is not found: the index is by the transaction's own
  inputs. PP 7.5 makes the payment's bar the safe bound for that case;
  backlog if a receiver needs it.
- **Tests:** `TestS806MarginAgainstAKnownRival` (pool level: claim
  against claim and spend against spend, a rival without a conflicting
  spend left out, two rival tips counted and the heavier named, reading
  changes nothing, behind before the reselect, turned round after the
  switch, gone after a prune), `TestS806MarginAtDepth` (a rival at the
  root under 2,000 pool entries, From, Bar and Own still the walk's),
  `TestS806MarginThroughTheEngine` (a peer's lighter history claiming
  the same credit, another credit's rival left out, the old numbers and
  every level's verdict unchanged, turned round after the switch).
- **Consensus:** none: a local read. Selection, the head table and
  every check are unchanged.

### D394. Credit series round 71: the margin on `GET /v1/settlement` (S8-10)

- **Decision:** `GET /v1/settlement` adds `margin` (`rpc.MarginReply`)
  when the transaction is selected and the node holds a rival (D393):
  `rival_tip`, `fork`, `spend`, `payment`, `rival_weight`, `margin`,
  `behind`, `rivals`. It is absent otherwise (`omitempty`), so a reply
  with no rival is byte for byte the old one. Every old field, and
  `settled`, read the same: `settled` never reads the margin (B3.28).
  No new input, so RK13.2's bounds are unchanged; it is a GET, so the
  view-only token reads it (G21.5). `rpc.Client.Settlement` returns it.
  docs/modules/rpc.md lists the field. No command, flag or GUI form
  changes.
- **Tests:** `TestS810SettlementGivesTheMarginAgainstAKnownRival` (no
  field with no rival, the rival's tip, fork, spend and weights after a
  peer's lighter conflicting history arrives, margin = payment −
  rival_weight, the old fields and `settled` unchanged, another credit's
  payment in the same pool with no field).
- **Consensus:** none: a local read.

### D395. Credit series round 71: `-work N|auto` on `poon build credit` and `poon build pool` (S8-08)

- **Decision:** `poon build credit` and `poon build pool` take `-work N`
  or `-work auto`, as `poon build` does. After the build the node grinds
  a layer on the built item at its own level (credit-entry or
  pool-entry) through `/v1/work/leveled`, and the reply gains `layer`
  (the `LeveledReply`; without `-bytes` its layer bytes are left out).
  - `auto` sizes against `min_layer_strength`, which is the same at
    every level (G20.3): `rpc.DefaultWorkTries`, 2^(floor+2) or 65,536,
    within `WorkTriesFor`, about a 98% chance of a layer at the floor.
  - A count below 2^floor is refused before anything is built
    (GREEN-069, D221), so no item is left built with its hash shown
    nowhere. A work that fails after the build names the built hash and
    the `poon work -level -target` command that tries again.
  - The first nonce is random, as `poon work` picks one (GREEN-067), so
    a second run on an item already held finds a new layer.
- **Already per level:** `poon work -level L -target H` with no `-tries`
  uses the same `DefaultWorkTries` (D368), and a grind job with a level
  runs a `Slice` at a time with no try count, keeping the strongest layer
  at or above the floor (D365). Neither needed a change.
- **Choices made here:** two calls from the CLI (build, then work) rather
  than a new field on `/v1/build/credit` and `/v1/build/pool`, so no RPC
  form changes; no `-device`/`-threads` on these two (the node's grind
  section chooses, as for `poon work` without them).
- **GUI:** `build credit` and `build pool` are already in the parity
  list's `LEFT_OUT_SUBS` (D368), so the new flag needs no entry.
- **Tests:** `pkg/cli/s808auto_test.go`:
  `TestS808BuildAtALevelWithWorkAuto` (auto on a credit entry, a count
  on a pool entry with `-bytes`, no layer without `-work`, bad values
  refused) and `TestS808BuildWorkTooFewRefusedBeforeBuilding` (on the
  quick testnet's floor of 16 a `-work 1000` is refused for both, and
  the credit entry is still there to build). Both fail on the base
  (`flag provided but not defined: -work`).
- **Consensus:** none. Only what this node grinds and when.

### D396. Credit series round 71: a grind job's switch across levels keeps tries per second (O12.3)

- **Decision:** measured, nothing to change. A search at a level sets
  up one midstate of `"PO-layer" ∥ level ∥ target` per call (D365), and
  a job's device plan is kept per hash id (`runner.plans`), so a job or
  schedule moving between levels pays one midstate per `Slice`, not a
  new plan.
- **Measure:** `BenchmarkO123GrindLeveledSwitch` (`pkg/engine`), one
  worker, 32,768 nonces an op, 3 runs on the lane's 4-core container:
  one level 11.6M, 11.8M, 12.2M tries/s; switching level and target
  every op 12.3M, 12.4M, 12.2M tries/s. The same rate, within noise:
  O12.3's bar (as O1.1) is met.
- **Consensus:** none.

### D397. Credit series round 71: the S8-19 test inventory (step 1)

- **Decision:** `docs/milestones/source/s8-19-test-inventory.md` lists
  the 96 tests of the pool-wide wire path (types 11 to 13 and 20 to 28,
  with replies 40 to 54) in `pkg/p2p` and `pkg/wire`, each marked port
  (69, with its credit-path twin, or one of 10 twins step 3 writes) or
  retire (27, with the reason the credit path has no such mechanism),
  as `retire-types-11-14.md` step 3 asks first (BC4.6, RC8.6).
- **How:** all 1,400 test functions were scanned, following test
  helpers, for the pool-wide types, their byte forms and pool-wide
  building in setup; each hit in `pkg/p2p` and `pkg/wire` was read. The
  doc names the 12 hits left out and why, and says 101 more are
  credit-path tests sharing a helper.
- **Rules kept:** no test is skipped, deleted or changed. Every listed
  test keeps running while a node still takes its type; one is removed
  only in the round a floor ends that taking, citing its row. Tests of
  holding the pool-wide history (`pkg/history`, `pkg/entry`, parts of
  `pkg/engine` and `pkg/node`) are outside: step 3 stops sending, not
  taking.
- **Next (S8-19 step 3):** write the 10 twins and the 3 setup ports the
  doc lists, then stop sending the types for a credit series, with
  Black and White in that Part D.
- **Consensus:** none. A document only.

### D398. Credit series round 71 fixes: the margin read in linear time (BLUE-098)

- **Decision:** `poolhist.Pool.rival` (D393) no longer pairs every
  conflicting spend with every held tip (RED-216, Black C42). A payer
  could put one conflicting spend in N sibling pool entries at the
  minimum strength and make every settlement read, and with D389 every
  wallet status on the credit path, cost about N² under the credit pools'
  lock (1.53 s at N = 16,000).
  - The conflicting spends are grouped by branch once
    (`branchConflicts`): their positions sorted, with the lowest tid at
    or before each. Each held tip walks the branches on its history, as
    `descends` does, and looks each one up (`lowestUpTo`). The cost is
    the conflicting spends (log) plus the held tips times the forks (log).
  - The answer is the pairwise one's: the same tip, fork, spend (the
    lowest conflicting tid on that history), `Payment`, `Weight` and
    count, and a tip under conflicts on several branches counted once.
  - The spends index holds each key's spenders as a set, so a dropped
    pool entry removes exactly its own in O(1); Prune with N siblings
    costs what it did before D393.
  - No cap on the count, no depth stop. `From`, `Bar`, `Own`, `Level()`,
    `Settled` and selection are unchanged.
  - C42.2: `rpc.MarginReply` and `docs/modules/rpc.md` say that the
    margin covers conflicts with the transaction's own inputs (or a
    claim's credit) only, so its absence means no such rival is held, not
    that the payment is safe; the bar is the safe bound (PP 7.5). The
    reply's bytes are unchanged.
- **Tests:** `TestBlue098ManySiblingRivalsReadInLinearTime` (16,000
  siblings: `Settle` under 50 ms, 24 ms here against Red's 1.53 s, the
  pairwise read's rival; two Prunes about 250 ms, as on `cd43cc9` before
  D393; the index left with one spender per kept pool entry),
  `TestBlue098ALeafUnderTwoConflictsOnTwoBranchesCountsOnce` (both
  conflicts on two branches or one, the lower tid on either, counted
  once, named with the lower tid), `TestBlue098BranchConflictsLowestUpTo`
  (internal, against a scan). Timing bounds scale 15x under `-race`.
  The S8-06 margin tests and `TestRed212*` pass unchanged.
- **Consensus:** none: a local read, which `settled` never uses.

### D399. Credit series round 72: `poon demo` runs on the credit path (S8-18)

- **Decision:** `poon demo` plays its four steps on the credit path
  only. Four in-process engines follow pool 1 of the worked example and
  pass every item to each other directly, as peers do over the credit
  path's types: a payment (`SubmitTx` at the node it is handed to,
  `HoldCreditTx` at the others), a credit entry (`BuildCreditEntry`,
  `AddCreditEntry`), a pool entry (`BuildPoolEntry`, `AddPoolPage`) and a
  pool entry layer (`GrindLeveled` at level `pool-entry`, `AddLayer`).
  - 1. Alice and Bob claim credits 4 and 5; one node builds both first
    credit entries and the pool entry listing them; another adds a layer.
  - 2. Node 3 goes offline. Alice pays the store, Bob pays Dave; the
    payments go in credit entries and a pool entry with two layers. The
    store reads its payment's settlement (`Engine.Settlement`, S8-06):
    level `pool-entry`, selected, with its bar.
  - 3. Offline, node 3 takes Alice's second spend of credit 4 and grinds
    its own pool entry on the claims until it is heavier. When it comes
    back, each side passes the other what it built meanwhile, and every
    node selects the rival: the store's payment reads `credit-entry`, not
    selected.
  - 4. The store's side adds layers to its pool entry until its history
    is heavier again; the payment reads `pool-entry`, selected. The demo
    fails (and CI's `poon demo -quiet` with it) if the rival never wins
    or the honest history never returns.
  - Nothing of the pool-wide path is left in `demo.go` (no `entry.Entry`,
    `HandleTx`, `HandleEntry`, `Work`). The old demo's engine `Work` call
    was what made `TestEveryClientCallHasACommand` count `rpc.Client.Work`
    as used; `poon work` sends that request with `WorkWith`, so `Work` is
    now listed in `noCommandYet` with that reason.
  - The usage line says "on the credit path"; the GUI's Run the demo
    button runs `demo -quiet` as before (its flags are unchanged).
- **Tests:** `TestS818DemoRunsOnTheCreditPath` (each step's line,
  both settlement reads, no pool-wide entry built); `TestDemoRuns` (CI's
  `demo -quiet`) unchanged.
- **Consensus:** none: the demo calls the engine's existing checks.

### D400. Credit series round 72: help, completion and doctor follow the step 8 names (S8-18)

- **Decision:** what a person reads and completes names every step 8
  command, flag and kind.
  - Help (`usage`): `poon pay` shows `[-credit-path=false]` and that
    holdings come from the credit's chain (the default since D389); a new
    `poon address -credit-path [-serial N]... [-from N] [-limit N]` line
    (D390); `poon watch` lists every `-kind` (all 15 of
    `filter.Kinds`, the new watch kinds of D380 and D381 among them);
    `poon proof` names `-since` (D377); `poon demo` says it runs on the
    credit path. `batch`, `proof`, `build credit|pool`, `-work N|auto` and
    `-level L -target HASH` were already named.
  - Completion: a flag's value is completed from the list the command
    checks against (`flagValues`): `-kind` from `filter.Kinds`, `-level`
    from `rpc.LayerLevels` (with `batch` only for `bounty post`, the
    other commands grind the three job levels, `grind.ParseLevel`), and
    `-work` with `auto`. Subcommands (`batch`, `proof`, `build`) and
    flags (`-credit-path`, `-since`, ...) already came from the usage and
    the flag sets.
  - The hints for a credit whose batch is not released yet
    (`waitingHint`, `batchNote`) and doctor's `releases` fix name `poon
    batch add FILE`, the command that replaced `poon series add-release`
    (D358). The old command still works.
  - Left for S8-18 once the GUI moves (a GUI round): `watch.OldNames`
    (D382's old field names beside the new), the old `series release`,
    `batches` and `add-release` subcommands (the Crypto and Node views
    still run them), and `-entry` on `bounty post` (beside `-level
    -target`).
- **Tests:** `TestS818HelpAndCompletionNameStep8`,
  `TestS818HintsNameTheBatchCommand`; `TestSeriesBatchesOnANode` and
  `TestSeriesWithNoBatchNotes` now look for `poon batch add`;
  `TestDocsNameRealCommands`, `TestComplete`, `TestProbeOnlyReads` and
  `node gui/e2e/parity.mjs` pass.
- **Consensus:** none: text and completion only.

### D401. Credit series round 72: S8-19's done test and the test-only setting (step 3)

- **Decision:** `p2p.Config` gains an unexported `noPoolWide` field that
  only tests set (`p2p.SetNoPoolWide`, beside `SetHelloEdit` in
  `export_test.go`); no node.json setting or flag reaches it. With it
  on, a host neither sends nor takes types 11 to 13 (pool-wide entry,
  layer, notice), 14 and 19 (release pushed and in answer), 20 to 28
  (pool-wide requests) and 40 to 54 (their replies): `writeLoop` leaves
  such a message out after the batch conversion (so a release still
  goes as 84 to a peer at `credit-items` 7 or higher), `dispatch`
  ignores one read like an unknown type (no offence, no charge, checked
  on the type as read, before an 84 is turned into 14 or 19), and `ask`
  returns before a pool-wide request is sent, so nothing times out and
  no peer is charged for leaving it unanswered. Two counters
  (`PoolWideDropped`) show what was left out and ignored.
- **The done test** (`pkg/p2p/s819_test.go`, the step list's row and
  `retire-types-11-14.md` step 4, unchanged):
  `TestS819TwoNodesWithoutPoolWideSyncASeries` (a holds four batches,
  each pool with a chain and layers; b, empty, with the setting, takes
  every batch, chain and layer and selects a's version; c, without it,
  does too; a raw peer at `credit-items` 6, due releases as 14, is sent
  no pool-wide type; a type 14 pushed to b is ignored while c takes it,
  and b still gets that release as a batch through c and a),
  `TestS819TwoNodesWithoutPoolWideAdoptAHeavierRival` (as
  `TestOrange083Adoption`: a, revert budget 1, and b, both with the
  setting, select a heavier rival from the pool root through the chase;
  neither reads a pool-wide message), `TestS819C18LongChainWithoutPoolWide`
  (C18.2 as `TestC18LongChainPastTheWaitBoundsIsTaken` at 8 KiB, both
  hosts with the setting; skipped with -short as that test is).
- **What it shows:** nothing the credit path needs comes only by type 11
  or 14: releases, pools, layers, a heavier rival and C18.2 all hold
  with both off.
- **Wire:** none. The setting only leaves out or ignores existing types;
  no byte form, feature or stored format changes. **Consensus:** none.

### D402. Credit series round 72: the S8-19 credit-path twins and setup ports (step 2)

- **Decision:** `pkg/p2p/s819_twins_test.go` writes the twins the S8-19
  test inventory lists, beside the pool-wide tests, which keep running
  unchanged:
  - `TestHeavierOnlyByLargeClaimsIsReached`:
    `TestS819HeavierPoolHistoryInPartsIsReached` (a sends every credit
    item over 64 bytes in parts; b selects a's heavier history, joining
    them);
  - `TestHeavierHistoryHuge`: `TestS819ACreditEntryOverTheFrameIsReachedInParts`
    (a claim of 150,000 outputs, over 16 MiB; skipped with -short and
    -race as that test is);
  - `TestLongBareRunIsTaken`: `TestS819ALongBareRunIsTakenFromThePoolRoot`
    (200 pool entries with no credit entry and no layer);
  - `TestHeavierHistoryLongBareRun`:
    `TestS819ALongRunOfBarePoolEntriesIsTaken` (4,000, not the pool-wide
    test's 100,000: see the gap below; skipped with -short and -race);
  - `TestBlackNoCheckCaughtByNextEntry`:
    `TestS819WithTheCheckOffOneNewPoolEntryIsEnough`. The pool-wide
    test's first half (b left behind until a new entry) does not carry
    over: the pool tip c pushes to a on connect (S6-20) is a pushed item
    that a passes on, so b is never left behind. The twin checks that b
    reaches the history with no weight ask, and that one new pool entry
    pushed to a is enough for b to follow;
  - `TestCheckNotHeldByAConnectSweep`:
    `TestS819WeightAsksAreNotHeldByAConnectSweep`;
  - `TestServedCostAndRepeats` (the answerer's side):
    `TestS819ARepeatedExtensionAskIsChargedAndCut`. The credit path has
    no repeat status in its replies, and adding one would change the
    wire, so the twin checks what does guard the answerer: each repeated
    ask is charged to the request budget, past it dropped unanswered,
    and the asker flagged over budget;
  - `TestDamagedLogDoesNotCrashServing`:
    `TestS819ADamagedPoolItemsLogDoesNotCrashServing` (the pool items
    log damaged while the node is down; it starts, takes in what it can
    read and serves b from that);
  - `TestUnlistedConnections`: `TestS819UnlistedConnectionsWithCreditItems`;
  - `TestInvalidEntriesTimeOut`: `TestS819InvalidCreditEntriesTimeOut`;
  - setup ports: `TestS819RegistryBootstrapWithCreditItems`,
    `TestS819MalformedCreditMessagesDisconnect`.
- **Gap found (for the lead and Black):** an empty node (holding
  nothing in a pool) pushed one tip of a run of more than about 4,150
  pool entries stops catching up for good: the walk back notes an ask
  per entry, held to `maxAsked` (4,096, ORANGE-078), and a pool with no
  held tip gets no regular check (`creditCheck` weighs only pools whose
  tips are held), so nothing goes on from where the walk stopped. At
  4,150 it is taken in about a second; at 4,200, not in 5 minutes, with
  no ask sent after the first answer. The pool-wide path reaches
  100,000 (`TestHeavierHistoryLongBareRun`). This is the "no depth
  limit" rule (C9, C18.2) on the credit path. Not fixed here (it is the
  chase's walk, a Black review); repro: `S819_BARE=4200 S819_WAIT_S=20
  go test ./pkg/p2p -run TestS819ALongRunOfBarePoolEntriesIsTaken`.
- **Left:** the setup port of `TestBadWitnessTxIsOffence` waits on the
  pending lane (D404): a type 10 whose inputs only the credit path holds
  is not yet taken from a peer (the pool-wide pending set refuses it
  first, honestly, so no witness check runs and nothing is flagged). It
  is written once that lands.
- **Test helpers:** `tnode.restart` (stop, close, change the directory,
  open again; `runNode` split out of `startNodePolicy`),
  `lateLineEach` (host a's Config edited too), `Host.PartsJoined`.
- **Consensus:** none. Tests only, and one counter.

### D403. Credit series round 72: the node keeps sending the pool-wide types by default (step 3's last part not done)

- **Decision:** not this round. The done test passes with the setting
  on, but a node by default still sends types 11 to 13 and 20 to 28 for
  a credit series. Turning that off now would cut paths, which
  `retire-types-11-14.md`'s rule forbids:
  - the node still makes pool-wide entries: `poon pay -credit-path=false`,
    `poon bounty post -entry` and the GUI's views still build or read the
    pool-wide history (S8-18 keeps the old names until the GUI moves),
    and those entries travel only as 11;
  - a credit-only payment is not yet passed on by type 10 (the pending
    lane, D404), so the pool-wide pending set is still how a peer hears
    of many payments;
  - 69 inventory rows and the pool-wide tests across `pkg/p2p` still
    build their setup on real nodes that send the types to each other.
- **When:** once S8-18 moves the GUI and drops the old names and the
  pending lane's forwarding is merged, a round turns sending off by
  default for a credit series (keeping taking, by step 2's rule), with
  Black and White in that Part D. The test-only setting (D401) is the
  check that the credit path is ready for it.
- **Consensus:** none.

### D404. Credit series round 72: a payment taken on the credit path alone is passed on, and peers take it the same way (S8-19)

- **Decision:** `Engine.TakeTx(t, origin)` is D388's `SubmitTx` for any
  origin: `HandleTx(t, origin)`, except that a transaction the pool-wide
  pending pool refuses only for lacking its inputs (`lacksInputs`) is
  checked in full at its credit's head and held there alone when the set
  per credit takes it. `TxResult.Forward` is now the origin's for such a
  transaction too, so a credit-only payment is forwarded on type 10 like
  any pending transaction. `SubmitTx` is `TakeTx(t, Pushed)`; the node's
  `HandleTxFrom` (what p2p calls for a pushed type 10) calls `TakeTx`, so
  a peer takes it on the credit path the same way and passes it on in
  turn. `POST /v1/tx` replies `forward: true` with `credit_only`.
  - A repeat is the set's `mempool.ErrKnown`, so it is not passed on
    again. A bad witness is `tx.ErrWitness` as before, the only refusal
    p2p counts against the sender (RED-009); every other refusal costs
    the peer nothing.
  - A credit-only payment taken while no peer was connected is noted as
    stranded as any transaction is, but the resend on the next peer
    (`resendPending`, RED-145) reads the pool-wide pending pool, so it is
    not resent; it reaches peers in a credit entry (types 15 and 16) as
    before. No p2p code changed.
  - `Engine.HandleTx` itself is unchanged: start-up replay, the
    simulator and `poon demo` still take the pool-wide path only.
- **Tests:** `TestD404CreditOnlyPaymentSpreadsAndIsKept` (p2p, two nodes:
  a credit-only payment submitted to a reaches b, which holds it per
  credit and not pool-wide; b keeps it across a restart and builds it in),
  `TestS804SubmitTakesACreditOnlyPayment` and
  `TestS804SubmitTakesAPoolWideTransactionAsBefore` (now `Forward`),
  `TestS814SubmitCreditOnlyAndReadTheAddressByCredit` (rpc),
  `TestS814WalletAndPayReadTheCreditPath` (cli).
- **Consensus:** none. A transaction is held only if valid at its
  credit's head under TE 3, which S8-01's set already checks; no validity,
  entry or selection rule changes. No wire change: type 10 carries the
  transaction unchanged. No new setting: the set's bounds
  (`credit.pending_tx_per_credit`, `max_pending`) apply. It is S8-19's
  peer side that D388 left to Black's Part D read.

### D405. Credit series round 72: credit-only pending payments are kept across a restart in `creditpending.log` (S8-19)

- **Decision:** a transaction `TakeTx` holds on the credit path alone is
  appended to `creditpending.log` in the node's directory
  (`node.CreditPendingFileName`), a `pkg/store` log of `KindTx` records,
  each record's data the transaction's `tx.Encode` and nothing else (the
  transaction names its credit, so its series and pool). The pool-wide
  log brings back every other pending transaction, as before.
  - On start, after the pool logs and the batch versions' pool items are
    read back, each record is taken in again by `TakeTx(t, Stored)`
    (never forwarded): it is checked in full at its credit's head and
    held under the set's usual bounds. One the pool-wide pool takes now
    is held there and written to the pool's log. One that no longer
    applies, and a record that does not decode, is dropped: a damaged or
    edited file costs only pending transactions, which the wallet resends
    (RK10.2). A transaction held again counts as arriving at the start, as
    the pool logs' pending transactions do.
  - The log is written again with `Engine.CreditOnlyPending()` (what the
    sets per credit hold that the pool-wide pools do not) on every start,
    on a clean close (not after an engine failure, as the pool logs), and
    while running once it holds more than twice as many records as the
    sets hold transactions and at least `CompactCreditPendingMin` (1,024).
    It is synced as the pool logs are (`no_sync`); a failed write is
    logged and the payment is held and sent on all the same.
- **Tests:** `TestD405CreditOnlyPendingIsKeptAcrossARestart` (node: the
  payment is in the log after a close and held again after a start; a
  record that does not decode is dropped; once a pool entry selects the
  payment a clean close leaves the log empty and the next start holds
  nothing), and the restart half of `TestD404CreditOnlyPaymentSpreadsAndIsKept`.
- **Consensus:** none. A local store of pending transactions, each
  checked again as on arrival. **Stored format: new file**
  `creditpending.log` (store framing, kind 3 = transaction, data =
  `tx.Encode`); for White to read in Part D. An older release ignores
  the file; a node without it starts as before.

### D406. Credit series round 72: the RPC's routes and fields in credit-series names (S8-10, G21.1)

- **Decision:** the last RPC routes and JSON fields with names from
  before the credit series are renamed. Old names are not kept (Q2):
  nothing outside this repository calls the RPC, and every `poon`
  command uses `rpc.Client`, which moves with it.
  - `POST /v1/series/release` is `POST /v1/batch/release` (a batch
    release, G1.4); `POST /v1/series/batch-layer` is
    `POST /v1/batch/layer`. The old paths answer 404.
  - A credit serial is `credit_serial_id` (G1.2): `serial` in the
    request and reply of `POST /v1/build/credit`, in each holding and
    pending row of `GET /v1/credit/address`, in `rpc.CreditProofCheck`
    (`poon proof check` of a credit proof) and in the watch stream's
    `credit_entry`.
  - An entry's parent is `previous`: `parent` in the request and reply
    of `POST /v1/build` and `poon claim -parent`'s request (the
    `-parent` flag keeps its name, as `-serial` does).
  - A pool's `branches` is `inactive_histories` (G1.3) in
    `GET /v1/status`, `poon status -counts` and the metric
    `poon_pool_branches`, now `poon_pool_inactive_histories`.
  - `GET /v1/layers` (`watch.EntryLayers`, `poon layers`) gives
    `previous` for the entry's parent.
  - Kept beside the new names, as D382 does for the views, because
    `poon` prints them and the GUI may read them: `branches` in
    `poon status` and `poon status -counts` (the GUI's Node view reads
    it) and `parent` in `poon layers`. `-o table` shows the new name
    only (`watch.OldNames` already maps both). S8-18 drops them with
    the other old names.
  - Not renamed: query parameters (`serial` stays the credit serial,
    as the CLI flag does, G1.2), `release` (a node's version, or a
    batch release inside a batch route), `/v1/entry` and `/v1/build`
    (the pool-wide path S8-19 retires), and stored and wire forms.
- **Tests:** `TestS810RenamedRoutesAndFields` (the route table has the
  new routes and no old word, the old paths are gone, each renamed
  field is in its reply under the new name only, the two kept fields
  carry the same value as the new ones, the metric); `TestStatusBySeries`
  updated. gui e2e `history.mjs`, `watch.mjs`, `views.mjs` and
  `parity.mjs` pass against a built `poon-gui`, unchanged.
- **Consensus:** none: names in the node's local interface. No wire,
  stored or byte form changes.

### D407. Credit series round 72: the watch load measured (S8-10, S8-11, O12.2)

- **Decision:** O12.2 is met; nothing changes in the code. Two
  benchmarks measure it (Xeon 2.1 GHz, 4 threads, 3 runs each).
  - `BenchmarkO122TipReads` (`pkg/rpc`): each read a watcher makes at
    the tip of a credit-path pool history, through the RPC with JSON,
    at depths of 32 and 240 pool entries (credits 4 to 7 in turn, one
    payment pending). Every read is under 1 ms, against 10 ms: status
    0.25 to 0.35, pools 0.13 to 0.22, pool history 0.67 to 0.76, the
    credit chain's last 16 entries 0.23 to 0.44, head proof 0.12 to
    0.18, settlement 0.16 to 0.25, credit holdings 0.14 to 0.19, credit
    pending 0.15 to 0.21, credit address 0.22 to 0.29, batches 0.18 to
    0.22. Only the credit chain's default page grows with the depth
    (0.22 ms at 8 entries, 0.85 ms at 60), as its page does, up to
    `DefaultCreditChainPage`.
  - `BenchmarkO122WatchFanOut` (`pkg/watch`): what telling the credit
    path's kinds costs the node, which tells its watchers synchronously
    as it takes an item. Recorded credit-entry, pool-entry and
    history-switch events are handed to a hub with 0 to 64 watchers
    draining their streams (a quarter each: everything, `-kind
    pool-entry`, `-serial 5`, `-pool 0`). Per item: 0.14 µs with none,
    3.6 to 3.9 µs with 1, 6.5 to 6.7 µs with 16, 20 to 23 µs with 64.
    At 1,000 items a second that is 0.4% of one core with one watcher
    and 2.0 to 2.3% with 64, so watching does not slow the engine.
  - Found while building the benchmark's history, for the lead: a node
    that builds 65 credit entries of one credit before a Prune turns the
    65th away from its pending set (`DefaultPendingPerCredit`), because
    the 64 already named by selected pool entries stay pending until a
    Prune, which (as this lane read `creditpool.makeRoom` and
    `node/poolitems.go`) runs only at `PruneDue` (more than `MaxPending` turned
    away) or by age (a day), so its own builder has nothing to build
    from. The benchmark turns over four credits to stay under it. Not
    changed here (`pkg/creditpool` is outside this lane).
- **Tests:** benchmarks only; `newFixture` in `pkg/rpc` and `pkg/watch`
  takes a `testing.TB` so a benchmark can use it.
- **Consensus:** none: measurements.

### D408. Credit series round 73: a catch-up walk stopped at the ask bound goes on from the regular check (C43)

- **Decision:** a pushed credit or pool entry that waits on entries
  before it (`Missing`) notes its pool, with the newest pool entry that
  waited, in the host's unplaced pools (`pkg/p2p/unplaced.go`). Each
  round the regular check (`creditCheck`) weighs every unplaced pool with
  its peers, as it weighs the pools it holds a tip of, whether or not the
  node holds anything of it. A peer that states the pool heavier than the
  node's own computed weight (zero for a pool it holds nothing of) starts
  the regular check's chase, which asks for an extension from the node's
  leading pool entry, or from the pool root when it holds none
  (`chaseAnchor`). Each page builds on the one before, so nothing waits on
  asks and the ask bound does not stop it.
  - So `maxAsked` (4,096) stays a memory bound and only paces: the walk
    back from a pushed tip that meets it no longer ends catch-up for good.
    It goes on from the pool root until the history is placed (C43).
  - This covers C43's path 1 (a pushed tip of a pool the node holds
    nothing of) and path 3 (the connect catch-up's tips, S6-20, which are
    pushed pool entries), on one hook in `waiting`. Path 2 is D409.
  - Nothing is taken, checked, weighed or selected differently: the chase
    and the extension paging are S6-08/S6-21's, and every entry is checked
    and counted as before. The node selects only on the weight it computes.
- **Tests:** `TestS819ALongRunOfBarePoolEntriesIsTaken` now runs 4,200
  (was 4,000; Black's repro at 4,200 timed out on `main` at 120 s, and
  passes here in about 3 s each way); `TestC43EmptyNodeTakesAHundredThousandBareRun`
  (long: 8 to 9 minutes each way at the default pace, with D409's
  paging changes); `TestC43PushedTipOfAnUnheldPoolIsTaken` (300, short) and
  `TestC43PushedTipPastTheAskBoundIsTaken` (4,200, long). Each runs with
  the pool-wide path on and off (`poolWideOnOff`, D401's `noPoolWide`).
- **Consensus:** none. Node policy for what a node asks, and when.

### D409. Credit series round 73: a deep rival of a held pool, and when an unplaced pool is let go (C43)

- **Decision:** a held pool already comes up in the regular check's
  rotation, and its chase steps back from the node's tip, twice as far
  each time and never capped, to the pool root at most (HD 5.2, D340), so
  a pushed rival that forks more than `maxAsked` entries below the held
  tip is reached through it (C43 path 2). D408's note adds nothing to the
  rotation for such a pool (each pool is weighed once, C30), but keeps it
  noted while the rival's tip is not held.
  - An unplaced pool leaves the set when the pool entry noted for it is
    held (placed), or when every peer the check weighs with has answered
    since the last note that the pool is no heavier than the node's own,
    or not held (shown lighter). A new note of the pool asks all of them
    again; a peer stating it heavier clears the answers. So one peer
    cannot drop a pool another states heavier, and a pool no peer states
    heavier costs nothing past one weight ask a peer.
  - The set is bounded at 65,536 pools (`maxUnplaced`), a memory bound of
    about 15 MB, far above the default series' 1,024 pools. A pool not
    noted at the bound is noted again by the next entry of it pushed, or
    by the tips a peer sends on connect, so the bound paces and loses
    nothing. No setting is added.
  - Layers asks leave half the asks window to an extension paging open
    with the same peer (`layersRoom`, `pkg/p2p/askpace.go`). Each entry an
    extension brings makes its target held, which queues a layers ask for
    it (S6-06, D312); those asks took nearly all of the window (W-43,
    D313), so the paging went at about one page a second: a 10,000-entry
    rival took about five minutes and the 100,000 run did not finish in
    30 minutes. With the share, the 10,000 rival is selected in about 2 s.
    The layers asks still go, at half the window while a paging is open
    and the whole of it otherwise, and no ask goes over the window, so the
    peer's request budget is kept as before. Nothing is asked less, only
    in another order.
  - The regular check starts no second paging of a pool with a peer while
    one is open (`peer.paging`: an ask out, one waiting for room in the
    window, or a next page waiting). Each chase due used to start a fresh
    paging beside the one running, and the copies shared the window: a
    20,000-entry run took 6 minutes, now 2. A paging that stops is asked
    again when the chase is next due, as before. At the default pace
    (`p2p.asks_per_minute` 300, held to half the 480 requests a minute)
    the paging takes about 120 pages, 7,680 pool entries, a minute.
- **Tests:** `TestC43HeavierRivalFromThePoolRootIsSelected` (long: b
  holds three pool entries with credit entries, a a heavier rival of
  10,000 bare pool entries from the pool root; b selects it), and
  `TestC43PoolShownLighterIsDropped` (a peer answers "not held" and the
  pool is dropped). Both run with the pool-wide path on and off.
- **Consensus:** none.

### D410. Credit series round 73: C43 recorded; what still waits

- **Decision:** C43 is met for the credit path's catch-up: no walk on any
  of its paths stops at the ask bound for good, with the pool-wide path
  on or off, and no depth stop, cap or setting is added. D403 (keep
  sending the pool-wide types) may now be revisited, as C43 was one of
  the things it waited on; that and S8-19's done mark stay the lead's.
  - The three paths join the whole-step test (S8-21) through
    `step8Joins`: each runs 4,200 pool entries (`C43_JOIN`) with every
    bounded step 8 setting at its floor and at its ceiling, with the
    pool-wide types on and off (12 runs, about 35 s; skipped with
    -short). The 100,000 run stays long-only. `creditSeries.at` starts the
    test nodes on the whole-step test's node policy.
  - `p2p.UnplacedCounts` (tests only) reads the set's size and counters.
- **Consensus:** none.

### D411. Credit series round 73: the whole-step test of step 8 (S8-21)

- **Decision:** S8-21's done test is written, as step 7's was, in one
  new file, `pkg/p2p/step8whole_test.go`.
  `TestStep8WholeStepAtEveryFloorAndCeiling` runs every step 8 setting
  at its floor, then at its ceiling: the bounded ones (every `credit.*`
  bound of `nodepolicy.Bounds()`: `credit.pending_tx_per_credit` and
  `credit.proof_window`, which step 8 added, and `credit.max_pending`,
  `credit.pending_per_credit`, `credit.pending_age_seconds` and
  `credit.keep_versions`, which step 7 added and step 8 builds on), the
  building choices (`build.rivals` at each rule; `build.for` at its
  narrowest, the two pools the test builds in, and its widest,
  `MaxBuildScopes` series with `MaxBuildList` pools and credits), the
  wallet's thresholds, and the test-only `noPoolWide` setting off and
  on (with the transactions rule; eight runs, about 2 s each). In each
  run node n builds credit and pool entries for two claims and a
  payment by credit (alice's wallet on n), and node m, connected to n,
  takes them; bob's wallet on m reads the payment selected and his
  balance; m's settlement read is settled at every level with a
  threshold of zero and at none with one above any weight held, and
  neither read moves it (B3.28); m's head and credit proofs check, the
  view token reaches back `credit.proof_window` pool entries (refused
  two below the tip at the floor, served at the ceiling) and the full
  token reaches the pool root. Then n connects to a peer holding a
  heavier batch version and a heavier history in a pool where n has its
  own item: nothing is pushed to n, the chase fetches the version and
  the histories, and n, m and the peer, which took the items in
  different orders, end selecting the same tips in every pool of every
  version (order independence), the heavier ones, whatever n's rule
  (C9, Black R63 D amendment 3). The payment stays selected and settled
  on m after the switch. At the floor `build.for` leaves out the rival
  version's second pool and n refuses to build there
  (`ErrNotBuilding`). No end limits by depth.
- **Choices.** The wallet's thresholds are a receiver's own, given per
  read (`poon wallet status -threshold`, `GET /v1/settlement`), with no
  node.json bound, so their ends are zero and a weight above any held.
  `build.for` is a list, not a bound: its ends are the narrowest list
  that still builds what the test builds and the longest list
  `Validate` takes. The peer holding the heavier items keeps the
  pool-wide types on in every run (the "third node without it" of
  S8-19's done test): a node with `noPoolWide` ignores a release pushed
  as type 14, which is how the test gives the peer its rival version.
  n is required to fetch the rival version and its history. The peer's
  own histories are fixed, and with its heavier history in A's pool the
  rival version is the heavier; n's own item there has the luck of its
  hash, and in about 1 run in 12 it outweighs the peer's five pool
  entries (n then rightly asks for nothing there), and more rarely makes
  A the heavier version. The test then requires only that n, m and the
  peer agree; when n selects the peer's history in A's pool it requires
  the rival version and its pool's tip selected too.
- **Tests:** `TestStep8WholeStepAtEveryFloorAndCeiling` (eight runs):
  160 of 160 pass under `-race` (20 times each) and 80 of 80 without,
  after main's R73 lanes (#830, #831) were merged in. With
  the policy's `credit.proof_window` ignored in `CreditConfig` (in a
  worktree), the floor runs fail at the view token's head proof.
- **Consensus:** none: tests only. No wire, stored or byte form
  changes.

### D412. Credit series round 73: the whole step's switches, its bound list and its place for joined checks (S8-21)

- **Decision:** three more tests in the same file.
  - `TestStep8WholeStepBuildSwitches`: at the floor of every bounded
    step 8 setting, a node set `build.off` refuses both builds, one set
    `build.no_credit_entries` or `build.no_pool_entries` refuses that
    kind, and each still takes a peer's credit and pool entries and
    selects what the peer selects (G17.4: they choose only what the node
    builds).
  - `TestStep8BoundsListEveryCreditBound`: every `credit.*` bound in
    `nodepolicy.Bounds()` is in the whole-step test's list
    (`step8Bounds`), so a bound a later item adds fails here until it
    runs at its floor and ceiling.
  - `TestStep8WholeStepJoins` runs each entry of `step8Joins` at both
    ends with `noPoolWide` off and on, handing it the node policy at
    that end (`step8At`). It is empty now; the catch-up lane's C43 tests
    (the 100,000 bare run, the heavier rival about 10,000 back, the
    4,200 case) join it, by the lead or next round, so the whole-step
    test closes the milestone with them.
- **Tests:** the three above.
- **Consensus:** none: tests only.

### D413. Credit series round 73: a stranded credit-only payment is resent to the next peers verified; the bad-witness test on a credit (S8-19)

- **Decision:** `resendPending` (RED-145, D226) reads, for each pool the
  new peer covers, the pool-wide pending pool and then the payments held
  on the credit path alone (`Engine.CreditOnlyPending`, D404, D405,
  grouped by pool with `KeyOf`, read once per peer and only while
  something is stranded). A credit-only payment taken while no peer was
  connected, which `onKept` already notes as stranded, is sent on type 10
  to the next `strandedFanout` peers verified, under the same
  `resendMax` and one-per-address rule as a pool-wide one (RED-148), and
  no longer reaches peers only inside a credit entry.
  - A peer it was not sent to that pushes it back shows it spread, and it
    is forgotten: `handlePushed` now treats the set per credit's
    `mempool.ErrKnown` (what `TakeTx` answers for a credit-only repeat)
    as it treats `engine.ErrSeen`. Neither costs the peer anything, as
    before.
- **Tests:** `TestD413StrandedCreditOnlyPaymentIsResent` (p2p: a
  credit-only payment taken with no peer is sent to the first three raw
  peers verified and not to a fourth; a second one pushed back by a peer
  before it was verified is forgotten). Both halves fail without the
  change. `TestS819BadWitnessCreditTxIsOffence` is the setup port of
  `TestBadWitnessTxIsOffence` (S8-19 inventory): on a claim only the
  credit path built in, a spend of a portion that does not exist costs
  the peer nothing, a spend whose witness signs another transaction is
  flagged (RED-009), and a valid spend is held per credit alone.
- **Consensus:** none. Which pending transactions a node sends a new
  peer is node policy; the transaction and type 10 are unchanged (no wire
  change), and no setting is added (the bounds are `resendMax`,
  `maxStranded`, `strandedFanout`).

### D414. Credit series round 73: pending transactions a batch switch lets go of are told as void (S8-11)

- **Decision:** when the node switches to another chain of batch
  versions (`doSwitch`, after node.json names it), it lets go, in the
  pending transactions per credit, of every one whose credit is of a pool
  of a batch the switch moves out (`Engine.DropBatchPending`, by
  `Holder.BatchOf` of the credit's pool id), and tells the pool observers
  of them (`PoolEvent.Void`). The watch hub sends one `void` event per
  transaction, before the `batch-switch` event: `tx`, `tid`, the credit's
  `pool` and `pool_id`, and no `displaced_from` (nothing displaced it from
  a credit entry), filtered as a transaction. `-kind void` already takes
  the kind (D381).
  - Why at the switch: the reload that follows closes every watch stream,
    and on the chain switched to those pools are void (SB 7.4): their
    pool-wide stores are set aside on start (`applyVoid`), and letting go
    of them in the set means the credit-only pending log written at close
    (D405) does not bring a credit-only one back.
  - Pending transactions of credits in the batches both chains share are
    untouched, across the reload too.
  - A transaction only the pool-wide pool holds (the set per credit full
    when it came) is not told; it goes with its pool's store as before.
- **Tests:** `TestD414BatchSwitchToldAsVoid` (watch: a node running
  batches 0 and 1 switches to a rival sharing batch 0; the claim in batch
  1's pool is told once as void to every subscriber whose filter selects
  it (all, `-kind void`, its address) and not to another address, is no
  longer pending, and is pending nowhere after the reload; the claim in
  batch 0's pool stays pending, across the reload too). It fails without
  the change (no void event).
- **Consensus:** none. What a node keeps pending is node policy (D357);
  the pools moved out were already void on the chain run after the
  reload. Selection, validity and the switch itself are untouched; the
  watch stream is the node's own interface.

### D415. Credit series round 73: a selected pool entry's credit entries leave the pending set

- **Decision:** the D407 backlog row and Black's R72 D ask. When a pool
  entry extends a pool's selected history (`poolhist.Extended`), the
  credit entries it names leave the pending set at once
  (`releaseIncluded`), instead of staying until the next `Prune`. When
  the selected history switches (a pool entry, or a layer through
  `AddLayer`), the credit entries of the pool entries newly selected
  (`Switch.In`) leave it the same way, and the credit entries of the
  pool entries no longer selected that the new history leaves out
  (`Switch.Displaced`) are kept pending again, oldest first, where the
  shares have room (`makeRoom`), with their age starting at the switch
  (`afterSwitch`). So a node that builds more than `PendingPerCredit`
  (64) credit entries of one credit before a Prune no longer turns its
  own next entry away and stalls with `ErrNothingToBuild`.
- **Why this way:** an included entry no longer builds on its credit's
  head, so no builder can name it again and `prunePending` lets it go at
  the next Prune anyway; letting it go when it is selected is that same
  step done earlier. The displaced entries are put back because before
  this they were still pending at a switch (until a Prune), so a builder
  and a settlement read (`Settlement.Pending`) see what they saw before;
  the next Prune lets go any that no longer build on their head, as
  before. Pruning after every build was the other way the backlog row
  named; it was not taken, since a Prune also judges pool histories and
  must wait for asked layers (C7, C9.3).
- **What does not change:** a released entry stays in its credit's
  chain, named by a held pool entry (C7); the pool history holds its
  targets in the tally itself, so no layer is forgotten and no weight
  changes. Nothing taken, checked, counted or selected changes, and no
  setting is added: the pending set is node policy (G7.4).
- **Tests:** `TestD415BuilderKeepsGoingPastPendingPerCredit` (136
  entries of one credit, each built into a pool entry by the node's own
  builder, no Prune: none turned away, nothing left pending; fails
  before this change at entry 65) and
  `TestD415SwitchKeepsDisplacedEntriesPending` (a layer switches to a
  rival that leaves D1 out: D1 is pending again and the builder names
  it on the rival). `TestBlue093AgedPendingEntriesGoOnTheTimerAlone`
  and `TestC7PrunedRivalIsFetchedAgainWithItsLayers` now count C1 and D1
  as let go when P1 was selected, not at the later tick or Prune.
- **Consensus:** none: the pending set is node policy.

### D416. Credit series round 73: a turned-away credit entry is only delayed

- **Decision:** Black's R72 D ask, as a test,
  `TestD416TurnedAwayCreditEntryIsOnlyADelay`: the 65th pending credit
  entry of one credit (at `DefaultPendingPerCredit`) is turned away from
  the pending set but held in its chain, so a pool entry naming it is
  taken at once; after a Prune lets it go, the pool entry naming it is
  `Missing` with the entry in `Want`, and is taken once the entry comes
  again, which is then kept pending (D415) so the node's own builder can
  name it too. The held half passes on the base as well: the turn-away
  was a delay already; D415 removes the stall for the node's own
  builder.
- **Consensus:** none: a test.

### D417. Credit series round 74: the regular check sweeps every followed pool of the held versions (C44)

- **Decision:** each round the regular check (`creditCheck`) also weighs the followed pools (`Engine.Follows`) of every held version, held or not, that the round does not weigh already as a held tip, an unplaced pool (D408) or a rival pool. A cursor (`creditChecks.sweep`, the rival cursors' walk, RED-202) goes over all their pools. It asks each pool of every peer in turn, and the versions take turns. Each round it gets at least `ccSweep` (16) weight asks, plus whatever the held and rival pools leave of `ccPerRound` (64), so a node holding few pools sweeps fast. A peer that states a pool heavier starts the usual chase, from the pool root for a pool held nothing of (`chaseAnchor`).
  - So a pool past the tips sent on connect (`maxTips`, 4,096, fixed order: C44 path 1), or one turned away at `maxUnplaced` (path 2), is fetched with no reconnect and no new push. `maxTips` and `maxUnplaced` stay as a per-connect pace and a memory bound.
  - The sweep's cost is at most `ccPerRound` weight asks a round (16 when the held pools fill the round), each a 35-byte ask under the ask pace (W-43). An unfollowed or already-weighed pool costs one `Follows` lookup and is skipped.
  - Nothing is taken, checked, weighed or selected differently. The node selects only on the weight it computes.
- **Tests:** `TestC44EveryPoolPastTheConnectTipsIsTaken`: four pools, `maxTips` lowered to 2. A fresh node connected once, with no push after, takes all four. `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken`: two pools of 4,200 bare entries each, `maxUnplaced` lowered to 1. One pool is turned away (the counter shows it) and both are still taken. Skipped with -short. Each runs with the pool-wide path on and off. Without the sweep, both time out (checked by turning the sweep off).
- **Consensus:** none. Node policy for what a node asks, and when.

### D418. Credit series round 74: C44 recorded and joined to the whole-step test

- **Decision:** C44 is met. Both paths join the whole-step test through `step8Joins`, with every bounded step 8 setting at its floor and at its ceiling, and the pool-wide types on and off (8 runs, about 8 s; the `maxUnplaced` case is skipped with -short). `maxTips` and `maxUnplaced` are now variables only so that tests can lower them (`p2p.SetMaxTips`, `p2p.SetMaxUnplaced`, set before hosts start). No node.json key or flag reaches them. `newCreditSeriesN` and `creditSeries.inBatch` build a test series of several one-pool batches. S8-19's done mark and D403's switch no longer wait on C44.
- **Consensus:** none.

### D419. Credit series round 74: a credit series' pool-wide requests go out only where the pool-wide path carries something (S8-19, last step)

- **Decision:** S8-19's last step (`retire-types-11-14.md` step 3, after D403). For a series with a credit path (credit pools, or batch versions holding them), the node by default sends a pool-wide request (types 20 to 28) only for a pool whose pool-wide history holds an entry (its pool-wide weight is above zero), or to a peer that has shown pool-wide data (`peer.showedPoolWide`): it sent a pool-wide entry, layer or notice; a pool-wide request or reply from it stated a weight above zero; or it stated a heavier weight that was offered to the chase. The rest end at `errPoolWideIdle` before they are sent (not timed out, not charged), counted in `PoolWideIdle`.
  - Kept, as paces: the connect sweep's weight ask, one per pool on a new connection; and the regular check's weighing of pools and peers with no pool-wide data, every `poolWideIdleRounds`-th (10th) round to a peer. In the rounds between, it weighs only the pools and peers that carry pool-wide data.
  - Unchanged: pushes of 11 to 13 (they arise only where a pool-wide entry exists, which until S8-18 is something a node made by a pool-wide command and which travels only as 11), taking every type, answering every pool-wide request, and releases (14 and 19 follow step 2 and W-51).
  - Why this shape: D403's blockers were (a) pool-wide entries a node still makes, (b) credit-only payments not forwarded (done, D404, D413) and (c) the tests' setup. Stopping 11 outright would cut (a). Stopping the requests outright would cut a peer that fetched pool-wide data and sent no notice (shown by `TestRegularCheckWithoutNotices` failing on a first cut). With this shape a pool and peer with no pool-wide data, which is every pool of a credit series where no pool-wide command was used, cost no pool-wide traffic but the connect sweep and the paced check. Anything with pool-wide data runs as before.
  - **Why this is step 3's "stops sending 11, 12, 13 and 20 to 28 for a credit series":** step 3 makes the stop conditional on nothing being cut ("no step removes a path before another path carries the same data"). The credit path now carries all of a credit series' history: D401's done test syncs releases, pools, layers, a heavier rival and C18.2 with every pool-wide type off. So what the node still sends pool-wide is only data no other path carries:
    - Types 11 to 13: never sent for anything the credit path carries. A credit or pool entry is never sent as 11, and a node that holds no pool-wide entry sends no 11, 12 or 13 at all. They go out only for a pool-wide entry that a pool-wide command made (S8-18 keeps those commands until the GUI moves). That entry travels only as 11, so stopping it would cut it (D403's blocker a).
    - Types 20 to 28: by default not sent for a pool and peer without pool-wide data, which is every pool of a credit series where no pool-wide command was used. What is left is the connect sweep's one weight ask per pool and the regular check's weighing every 10th round. Both are there only to find pool-wide entries such a command made, including those fetched by a peer that sends no notices. Without them those entries would be cut.
    - So in a credit series where no pool-wide command is used, the node by default sends no 11 to 13, and of 20 to 28 only those two paced finders. Everything else it sent before (every regular weight check, the chase's asks, and its own catch-up requests) stops. The remainder is exactly the part step 3's rule forbids cutting while pool-wide entries can still be made. It goes with S8-18 (backlog row below). Taking and answering stay, as step 3 says ("keeps taking them until the floor allows otherwise").
  - S8-18 can drop the rest: once nothing makes pool-wide entries, the connect sweep's and the paced check's asks of a credit series can stop too.
- **Tests:** `TestD419IdlePoolWideChecksArePaced`, `TestD419DefaultAndOlderStyleSyncBothWays` (`pkg/p2p/d419_test.go`). The S8-19 done test (`TestS819TwoNodesWithoutPoolWideSyncASeries`, its siblings and C18.2 twin) passes with node c at the new default. Every pool-wide test passes unchanged at the default. `p2p.SetPoolWideAlways` (tests only) gives the older-style node.
- **Wire:** none (existing types left unsent; no byte form, feature or stored format). **Consensus:** none. Which requests a node sends is node policy. No selection, validity or depth rule changes, and no history a node could take before is out of reach: a pool or peer with pool-wide data is asked as before, and one without is still found by the paced check and the connect sweep. **Setting:** none (`poolWideIdleRounds` is a constant pace).

### D420. Unused (Round 74 Part A)

The credit-path lane needed one entry; this number was reserved and not used.

### D421. Credit series round 74: a followed batch's pools read from the selected version (backlog, Black R56 D)

- **Decision:** a batch followed by number (`follow` with `batches`) is followed through a new engine rule, `FollowBatch(id, b, most)`, instead of being turned into pool indexes at start. Every read of what the node follows (`Follows`, `FollowedPools`, `ListedPools`, `EachFollowedPoolOf`, `FollowedCount`, `FollowedSeries`) works out the batch's pools from the series' selected batch version at that moment. So after a switch to a version of the batch with other pools, those pools are followed without a restart. A batch not released at start is still skipped with its warning, as before (node.configure is unchanged there). The read functions keep their signatures.
- **Bounds:** `node.configure` still counts each released batch across all rules at start and skips one past `nodepolicy.MaxSections` (RED-205, C34). Each rule it keeps is given the room left as `most`, and a version whose batch holds more pools than that is not followed through the rule. Loops run by count, never `k <= end`.
- **Pool-wide path:** pool-wide state (`poolFor`, `unstated`) is made only for the pools of the series the engine was opened with. A pool a batch rule reaches only in another version is held by the batch versions, as before. Nothing the pool-wide path takes changes.
- **Left as is:** the p2p host's index and the sections it announces are still built at start (`Host` and `AddPools`). After a switch the host still announces the old version's pool id for the batch, so the new pools aren't announced until the next start. The engine's reads, which the regular check and C44's rotation use, name them now. Backlog row below.
- **Tests:** `followed-batch-after-a-switch` (`step8Joins`, both ends, `noPoolWide` off and on; fails without the change), `TestFollowBatchReadsTheBatchsPools`.
- **Consensus:** none. A follow only changes what a node holds and asks about. Every pool of every version is still weighed (C9.1, C13.2, C31).

### D422. Credit series round 74: `PoolsOf` loops by count (backlog, Blue R56 C)

- **Decision:** `seriesver.Holder.PoolsOf` loops `i < count` from the batch's `StartPool`, not `k <= EndPool`, so a batch ending at the last pool id returns (RED-205's rule).
- **Tests:** `TestPoolsOfABatchEndingAtTheLastPoolID` (hangs without the change).
- **Consensus:** none.

### D423. Credit series round 74: W-58 and a two-peer order test with layers

- **Decision:** tests only. `TestW58OldCreditEntryRecordAndShortTimedRecordOnLoad` (`pkg/node`): a kind 5 credit entry record from before D352 comes back pending with its age from the start (C35.3); a kind 8 record shorter than 8 bytes is left out, the load goes on, and the log is written again without it. `TestTwoPeersAtOnceWithLayersOrderIndependence` (`pkg/p2p`): three nodes, each fed by two peers at once in its own order, with pool entry layers that decide a pool's history, end on the same versions, tips and weights (Black R53 D backlog).
- **Consensus:** none: tests.

### D424. Unused (Round 74 Part A)

The pending-set lane took tests only; this number was reserved and not used.
