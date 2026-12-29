# pkg/engine

## Summary

The transport-independent full node, on the credit path alone. It holds
the known series, what the node follows, each series' credit pools or
batch versions, and its pending transactions per credit. A transaction
goes in through `TakeTx`, and a credit entry, pool entry or leveled layer
through `AddCreditEntry`, `AddPoolPage` or `AddLayer`. Networking and storage in
later milestones are built around this API; the engine never reads a clock
or opens a socket. Calls are safe from multiple goroutines.

## API

- `CreditPools(id)`: the credit pools of a known series with one version
  of each batch (implied; `pkg/creditpool`, step 4c-2b, D254), made by
  `AddSeries` with `Config.Credit` and following the pools the engine
  follows. A series with batch versions has none: its pools live in its
  `Versions`, each version's own (Black's C13, D272).
- `AddCreditEntry(id, e, from)`, `AddPoolPage(id, page, from)`,
  `AddLayer(id, pid, l)` (step 5a, D272): the one way pool items of a
  series go in, routed by pool id to its batch versions (the running
  chain's included, so selection weighs them) or, for an implied series,
  to its `CreditPools`. Results are `seriesver.Result`.
- `Versions(id)`: the batch versions of a known explicit series
  (`pkg/seriesver`, step 4d-3b-1, D266), built once by `AddSeries` with
  `Config.Versions` (ORANGE-067 P3). They hold rival releases beside the
  series the engine runs, and the node runs the chain they select (D270).
- `ErrFailed`, `Failed()`, `Err()` (D174): a panic under the engine's
  lock, taken through `under` (which always releases it), fails the
  engine, which then does nothing more under it; the daemon stops the
  node on `Failed()` (RED-085, D177). Since CO-10 (D623) only the seen
  list is used under it (`TestUnderFailsTheEngine`).
- `New(Config{MaxPending, PendingPerCredit, PendingTxAge, SeenSize, Credit, Versions})`,
  `DefaultConfig`. The node builds it from its node policy
  (`nodepolicy.Policy.EngineConfig`), as `pkg/sim` does.
- Series and following: `AddSeries`, `Series`, `FollowSeries`,
  `FollowSeriesExcept` (a whole series but some pools; a pool any rule
  follows stays followed, D154), `FollowPool`, `FollowCredit` (follows the
  credit's pool, decision D20), `FollowBatch(id, b, most)` (a batch by
  number: its pools in the selected batch version, read each time, so a
  switch to a version with other pools follows those without a restart;
  a version whose batch holds more than `most` pools is not followed by
  it; batches followed by number share one budget in
  the order named, D427; the walk's answers are kept in a batch cache,
  checked on every read against the follow rules and each named series'
  selected version and batch count, so a follow check is a lookup,
  D435), `BatchesNotFollowed`,
  `Follows`, `KeyOf(tx)` (finds the series by the transaction's pool id: the
  followed series that holds that pool, `ErrWaiting` while one may still
  hold it, D241). It holds the engine's lock only to list the series and
  works pool ids out without it, since a far implied batch can take a
  stride of hashes (RED-158, D242). `PoolKey{Series, Index}` names a pool.
- Reading: `FollowedPools()` (every followed pool, for the p2p index);
  `EachFollowedPoolOf(id, fn)` (one series' pools, without the list);
  `FollowsWhole(id)`; `ListedPools()`
  (what status, metrics, queries and grind targets go through: every pool
  followed by index, every pool of a whole series under `ListAll`, 65,536
  pools, and of a larger one only the pools followed by index or batch
  and the pools in use, RED-046, D152); `PoolsInUse(id)` (the pools whose
  credit pools hold a pool entry, a credit entry or a pending credit entry,
  under any held batch version of the selected chain, or that hold a
  pending transaction per credit: so a grind job on a large series
  followed whole finds its work, RED-236, D624); `FollowedCount()`,
  `FollowedSeries()`. A pool's
  selected tip is `SelectedPoolTip`, a transaction's place `Settlement`
  and `CreditTx`, a credit's holdings `CreditHoldings` (below).
- Before the lock: `PreverifyTx(t)` verifies witness signatures with the
  engine's lock held only to find the owners, so a node checks
  transactions from several peers on several cores, and the checks in
  `TakeTx` find them remembered (ORANGE-004,
  D105). `PreverifyTx` finds the owners at the transaction's credit head
  (`creditHome`, then the batch version's `AtHead` under `ctMu`:
  `tx.CheckForm`, then `tx.Owners` on the head's state), skipping one the
  set per credit holds already; one whose owners it cannot find (a
  pending input, a credit not held, a bad form) is left to the full check
  under the lock and is never refused there (CO-12b, D617, C52.4).
  A claim's owners are its outputs' addresses (`tx.ClaimOwners`), so its
  witnesses are verified ahead even on a credit already claimed, which
  the full check refuses only after them (RED-233, D618).
  It verifies each witness only against the address it must satisfy,
  stopping at the first that fails (`tx.Preverify`; RED-009, D107), and
  changes no result. A bad witness wraps `tx.ErrWitness`, which `pkg/p2p`
  charges as an offence.
- `Seen`: a fixed-size ring of valid item hashes (decision D15: requested
  items bypass it).

## Behavior

After a switch the engine returns carried transactions to the pending pool
and revalidates it. Only valid items enter the seen list. A transaction's tid
leaves out its witnesses, so a copy with a bad witness is refused without
blocking the valid copy that arrives later.

## Tests

`engine_test.go` runs several engines on an in-process flood network:
payments spreading, a double spend resolved by weight and then reversed,
following rules, origins and the seen list.

## Pool state

A pool's state (its history and pending pool) is kept once an item leaves
something in it: an entry, a pending or waiting transaction. An item that
is refused leaves none, and a query or a check reads a fresh state that is
not kept. Every pool's state starts the same, so a state made later is the
state made at once, and nothing a node accepts changes (RED-049, D154).

## Pending transactions per credit (S8-01, D357)

`credittx.go`. `TakeTx(t, origin)` (CO-12b, D617) takes a transaction
on the credit path alone: it is held in the series' `mempool.Credits`
(`holdCreditTx`, own for `Local`) at the head of the batch version whose
pool the credit_id names (`creditHome`; one not routed is
`ErrNotFollowed`), with the stateless checks under the credit's batch
version and then the state at the head (`set.Add`, C52.3). Nothing
else is asked first, so a transaction is refused only by the set's
own rules and bounds (C52.1, C9). Its tid goes on the seen list only
once the set holds it, so one refused for a credit or input not held yet
is taken when it comes again after them (C52.2, C7); a repeat is
`ErrSeen`. `Forward` is the origin's. `SubmitTx` is `TakeTx(t, Pushed)`;
the node's `HandleTxFrom` calls `TakeTx` too, so a peer's copy is taken
the same way (D404). `HoldCreditTx(id, t, own)` is the same hold without
the seen list. `CreditPendingAll()`
lists every transaction the sets hold, which the node keeps in
`creditpending.log` (D405, D617);
`CreditPendingTotal()` counts every series' set. `DropBatchPending(id,
batches)` lets go of the pending transactions per credit of the given
batch versions' pools and returns them, credit by credit, oldest first;
the node calls it when it switches to another chain of batch versions,
with the batches moved out (S8-11, D414). `CreditAddress(id, a, serials, from,
n)` (`creditaddress.go`, D390) reads an address by credit: holdings at
each credit's head and the pending transactions that pay it or spend
what it holds, a page of credits at a time
(`DefaultAddressCredits` 256, `MaxAddressCredits` 4,096). `AddPoolPage` and `AddLayer`
call `afterPoolResults`, which rechecks (`RecheckCredits`) the credits of
a pool whose selected history moved, every held credit on a batch
switch, and offers back the transactions of displaced credit entries.
It sorts them (`poolhist.Sort`, D381): one the new history holds too
(`Switch.Included`) is unchanged, one that still applies at its credit's
head is carried (whether or not the set keeps it; also one spending a
portion a carried one made), and the rest, or any on a credit the series
no longer routes, are void; the tids go in the switch's `Carried` and
`Void`, which the node's pool events carry to the watch stream.
`CreditPending`, `CreditPendingLen` read it. `Config.PendingPerCredit`
(node policy `credit.pending_tx_per_credit`); the total is `MaxPending`.
Lock order: `ctMu`, then a credit pools' lock, then `mu`; `ctMu` is never
taken under `mu`.

A pending transaction per credit
leaves by a selected credit entry, a recheck at its credit's head
(`afterPoolResults`, `recheckCredits`, unchanged), or its age.
`Config.PendingTxAge` (0: `creditpool.DefaultPendingAge`;
below 0: none; the node sets it from `credit.pending_age_seconds`) and
`PruneAgedCreditTx`, which the node's aging timer calls, let go pending
transactions per credit past it, on the credit pools' clock.

Since CO-12d (D621, shared list S18) each transaction a recheck or the
age bound lets go is kept as a `Dropped` (series, credit, tid, and
whether a recheck dropped it), at most `MaxDropped` (4,096, the oldest
going first), until the node takes them with `TakeCreditDropped` and
tells its watchers. A switch to another chain of batch versions
(`DropBatchPending`) is told as void, not here.

## The credit-path builder (S8-02, D360)

`builder.go`. `BuildCreditEntry(ctx, id, m, start, maxTries)` builds
credit m's next credit entry on its head (`creditpool.Series.Head`) from
`CreditPending`, chosen with `credit.Choose` (the claim alone on the
credit_root). `BuildPoolEntry(ctx, id, pid, start, maxTries)` plans the
pool's next pool entry on its selected tip under the pools' lock
(`creditpool.Series.PlanPoolEntryHeld`: on each head the pending credit
entry that includes the most of the pool's pending transactions per
credit, read by `heldTIDs` under `ctMu` before the pools' lock, then the
most transactions, then first seen; RED-211, D366, and RED-210, D363)
and grinds it with
`poolentry.Grind` with no lock held. Neither takes the item in: the
caller adds it with `AddCreditEntry` or `AddPoolPage`, the checks a
peer's item has. Nothing pending is `ErrNothingToBuild`; a credit or
pool the series does not route or follow is `ErrNotFollowed`.
`BuildPoolEntryBy(ctx, id, pid, rule, start, maxTries)` is
`BuildPoolEntry` with the node's rival rule (`creditpool.Rule`, S8-03,
D367: held first under every rule). `SelectedSeries(id)` returns the
series under its selected batch version, whose `Credit` and `PoolID`
name what the node builds on now, and `PoolIndexOf(id, pid)` a pool id's
index (S8-15, D368).

`rival.go` (S9-28, D522), the builder hook for a rival on the credit
path: `BuildCreditEntryOn(ctx, id, m, parent, txs, start, maxTries)`
builds a credit entry holding `txs` on credit m's head after held pool
entry `parent` (or the pool root), and `BuildPoolEntryOn(ctx, id, pid,
parent, entries, start, maxTries)` a pool entry on `parent` naming
`entries`. `CreditHeadAt(id, m, parent)` is that head: the head table at
`parent` is replayed from the pool's initial table along the pool
entries from the root, read through the credit pools' own reads, so
nothing held changes and no lock is held across the walk.
`BeforeClaim(id, m)` is the parent of the selected pool entry that names
credit m's claim. A parent not held is `ErrParentNotHeld`, a credit whose
claim the selected history does not hold `ErrNoClaimHeld`. Neither build
takes its item in, and nothing here is a rule: `AddCreditEntry` and
`AddPoolPage` check them as any peer's.

`settle.go` (S8-06, D371): `Settlement(id, m, tid)` reads what the node
holds of one transaction at each level: the tid's layers and the pending
set, a pending credit entry holding it, the selected pool entry with
own(m), from(p) and bar_X(p) (`creditpool.Series.Settlement`,
`poolhist.Pool.Settle`), and the batch version with from(batch)
(`seriesver.Holder.BatchFrom`). `Level()` names the highest level it
rests on; `Settled(level, threshold)` holds only for a selected pool
entry in a batch on the selected chain, never for a pending item (RK5.6,
BC3.26), and the threshold changes nothing (B3.28). The margin against a
known rival is left for S8-10.

`holdings.go` (S8-04, D364): `CreditHoldings(id, m)` reads credit m's
unspent portions from its credit chain at its head
(`creditpool.Series.Holdings`), by credit_id; `CreditBalance(id, ms,
owners)` sums them per credit_id.

`leveled.go` (S8-08, D365): `GrindLeveled(ctx, id, level, target, start,
tries, g)` searches nonces for a leveled layer over `g.Workers` with a
midstate of `"PO-layer" ∥ level ∥ target`, counting into `g.Tried`, and
returns the strongest found at or above the series' minimum layer
strength (`ErrNoStrongerLayer` otherwise). It takes nothing in.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `BatchNotFollowed` | BatchNotFollowed is a batch named by number and released that the node does not follow, as the selected version has it: it holds Pools pools, and Room is what the follow list still held for it, the less of its rule's most and what the budget had left (RED-217, D427). |
| `Config` | Config holds the engine's node policy settings. |
| `CreditAddress` | CreditAddress is the address read by credit. |
| `CreditPendingOf` | CreditPendingOf is one credit's pending transactions, oldest first (`CreditPoolPending`, S9-03, D500). |
| `CreditPoolRow` | CreditPoolRow is one pool of a series on the credit path: followed, its selected pool history's tip, height and weight, and its pending count (`CreditPoolRows`, S9-03, D500). |
| `CreditAddressHolding` | CreditAddressHolding is one portion an address holds, with its credit. |
| `CreditAddressPending` | CreditAddressPending is one pending transaction of a credit that pays the address (Received units) or spends a portion it holds (Spends). |
| `Dropped` | Dropped is a pending transaction a set per credit let go of: one a recheck at its credit's head found no longer valid there, one whose credit the series no longer routes, or one held past PendingTxAge (CO-12d, shared list S18). |
| `Engine` | Engine is the core of a full node. |
| `Grind` | Grind says how a build or a layer searches: with which hasher, on how many goroutines, counting tries where. |
| `LevelLayers` | LevelLayers is what series id counts on one target at one level (D385). |
| `Origin` | Origin says how an item reached the node. |
| `PoolAt` | PoolAt is where a series keeps one pool: the credit pools holding it, for an implied series or a held batch version (D445). |
| `PoolGroup` | PoolGroup is one set of credit pools of a series: a held batch version's, or an implied series' own (D445). |
| `PoolHome` | PoolHome is the one home of a series' pools as the credit-path pulls read it, over implied series and batch versions alike (C46, D445). |
| `PoolKey` | PoolKey names one pool of one series. |
| `PoolRange` | PoolRange is a run of pools a series keeps a home for, by index (D445). |
| `Seen` | Seen is the seen list: the tids and hashes of valid items received recently, held as a ring of at most size items that overwrites its oldest item. |
| `Settlement` | Settlement is what the node holds of one transaction of a credit at each level (G19.4, PP 7.2 and 7.4, S8-06, D371). |
| `TxResult` | TxResult reports what TakeTx did. |
