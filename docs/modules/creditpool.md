# pkg/creditpool

## Summary

The pools of one credit series as the engine holds them (Credit-series
step 4c-2b, D251, D252, D254): per followed pool, the pool histories
(`pkg/poolhist`), a credit chain per credit in use (`pkg/creditchain`) and
the pending credit entries, all counted in the series' tally
(`pkg/tally`). It takes credit entries, pool entries and leveled layers in
and says what each did, including what to fetch. The engine makes one per
known series (`Engine.CreditPools`), and selection, building and
carrying all run on these objects: the credit path is the node's only
path (CO-12, D625).

## API

- `New(s, cfg, follows)`; `Config{KeepInactive, MaxPending,
  PendingPerCredit, PendingRivals}` (node policy; 0 takes the defaults,
  8, 4,096, 64 and 4).
- `Sender{Spend}`: who sent an item, for its roll cost; `Spend` draws from
  the sender's revert budget (`tracking.KindRevert`, as D116). A nil
  `Spend` is not charged: local, stored, or fetched after the chase
  checked the item's work.
- `AddCreditEntry(e, from)`: checked against its credit's state after its
  previous (TE 4.1), charged `Chain.RollCost`, held, and kept pending
  within the pending set's shares, perhaps in place of a pending entry
  worth less (`Evicted`); `PruneDue` asks for a `Prune` once more held
  entries are not pending than `MaxPending` (RED-163, D255).
- `AddPoolEntry(k, e, from)`: its credit entries must be held; charged
  `Pool.RollCost`, checked against the head table (TE 4.2), held, and its
  history selected if strictly heavier after the fork.
- `AddPoolPage(k, page, from)`: a run of pool entries taken in as one
  before the head table is asked for anything else (ORANGE-062 P4).
- `AddLayer(k, l)`: counted only while its target is held in pool `k`
  (G9.2); a new layer may switch the selected history.
- `Result{Hash, Known, Deferred, Missing, Pending, Evicted, PruneDue,
  Outcome, Switch, Want}`; `Want{Kind, Level, Hash}` with kinds `WantPoolEntry`,
  `WantCreditEntry`, `WantLayers`. `Invalid(err)` tells the item's own
  invalidity from the rest; `OtherHistory(err)` marks an item naming a
  pool id that is none of this version's pools, which belongs to another
  history and is never invalid here (C4, D260). A credit entry naming
  another of this version's pool ids is `ErrOwnPoolID` (invalid), a pool
  entry naming one is taken in by that pool, and a weak item is invalid
  whatever pool id it names (RED-165, D261).
- `DropCreditEntry(m)`: drops a held credit entry though a held pool
  entry names it, as if pruned. Prune never does this; it is a test aid
  for the C7 path (C33.1, D349) and changes nothing taken or weighed.
- Pending age (D351): `Config.PendingAge` (default a day, below 0
  none; a node sets it from `credit.pending_age_seconds`) on
  `Config.Now`'s clock. `Prune` first lets go, in every pool, the pending
  entries past their age that no pending entry builds on, newest first
  (`dropAged`); the credit chains then drop only what no held pool entry
  or pending entry names (C7). `PruneAged()` (RED-206, D352) is that age
  drop alone, for a node's timer: `dropAged` then `dropChains`, no pool
  history pruned, the fresh set and Prune's other work left to `Prune`.
  `Sender.At` is an entry's arrival time (a node passes the logged one at
  start); zero or later than now reads as now.
- `Prune()`: bounds each pool's histories (`PruneSparing`), pending set
  and credit chains (D252); returns `Pruned`.
- `AtHead(serial, fn)`: one view of a credit at its head in the selected
  history, for a page of pending transactions (ORANGE-063 P3).
- `Selected`, `HoldsCredit`, `HoldsPool`, `Tally`.
- `CreditEntry(m)` and `PoolEntry(ph)` (D278): a held credit entry
  (pending or in its chain) or pool entry by hash, for answering asks.
  Each looks in the one pool an index from hash to pool names, so its
  cost does not grow with the pools touched (D279).
- A pool's struct is made on the first item that names it and forgotten
  again when that call took nothing and the pool holds nothing, so an
  item not taken, a layer on a target not held, or a read leaves no
  pool behind (D279). `Touched()` counts the pools kept, and `TouchedPools()` lists them (RED-236, D624).
- `Weight()`: the sum of every pool's selected history weight, for
  `batchver.SetPools` (`pkg/seriesver`, D263).

## Guarantees

- **Roll costs only delay (Black's C6).** A cost is charged before the
  check, whether the item is then taken or refused. Over the budget the
  item is `Deferred`: nothing held, nothing invalid, for the caller to
  offer to the chase. A spend larger than the whole budget passes in an
  empty window, so a rival forking at the pool root gets in at any
  height. Tests: `TestC6HeavierRootRivalFromAnEmptyBudget`,
  `TestC6OverBudgetWaitsForTheChase`.
- **Missing data is fetched, never refused (C7).** A pool entry naming a
  credit entry not held, and either kind of orphan, is `Missing` with the
  hashes in `Want`, never an error. A target the item makes newly held
  (as one held again after the tally forgot it is) comes back as a
  `WantLayers` ask, and `Prune` spares every pool entry taken in since
  the last `Prune`, so the answers arrive before its history can be
  judged lighter. Tests: `TestC7MissingDataIsFetchedNotRefused`,
  `TestC7PrunedRivalIsFetchedAgainWithItsLayers`.
- **Only an item whose own form and work check is fetched for (RED-162,
  D255).** A credit entry's strength and form (`credit.CheckFormHashed`)
  and a pool entry's pool id, credit count, strength and repeated credit
  entries (`poolentry.CheckForm`) are checked before anything is asked
  for, so a weak or malformed item is invalid on its own, and a pool
  entry asks for at most one credit entry per credit of its pool. The
  caller asks the sender first, and other peers once the item's work is
  checked, within its chase budget. Test: `TestBlue059FormBeforeMissing`.
- **The pending set has shares (RED-163, D255).** At most
  `PendingRivals` pending entries name the same previous entry and
  `PendingPerCredit` are of one credit; past a share, an entry that pays
  takes the place of an empty one. In a full pool, a credit with fewer
  pending entries than the most crowded one takes a place there from one
  worth no more. Only an entry no pending entry builds on is let go, and
  it stays held until `Prune`. Test: `TestBlue059PendingShares`.
- **A selected pool entry's credit entries leave the pending set (D415).**
  When a pool entry extends the selected history, or a switch selects
  it, the credit entries it names leave the pending set at once rather
  than at the next `Prune`, so a node building more than
  `PendingPerCredit` entries of one credit between Prunes never turns
  its own next entry away; they stay held, named by the pool entry (C7),
  and the pool history holds their targets in the tally. On a switch
  the credit entries of the pool entries no longer selected that the new
  history leaves out (`Switch.Displaced`) are kept pending again where
  the shares have room, as they were before D415 until a `Prune`. A
  credit entry turned away is only delayed (D416): held until a `Prune`,
  and asked for (`Want`) by a pool entry naming it after one. Tests:
  `TestD415BuilderKeepsGoingPastPendingPerCredit`,
  `TestD415SwitchKeepsDisplacedEntriesPending`,
  `TestD416TurnedAwayCreditEntryIsOnlyADelay`.
- **Pruning only delays.** A history heavier after its fork than the
  selected one is never dropped; a credit entry is dropped only when no
  held pool entry and no pending entry names it; a pending entry stays
  while it builds, through pending entries only, on its credit's head in
  the selected history. What is dropped is fetched again when a heavier
  history names it (no depth limit).
- One `Series` is one batch version: pool ids depend on `batch_id`, so
  another version's pool entries never meet these histories (Black's
  C4); step 4d brings versions.
- Safe for use by many goroutines; it takes the engine's lock only
  through `follows`, so callers must not hold it.
- `SeriesOf()` returns the series (batch version) the pools are of, so the engine checks a pending transaction per credit under it (S8-01, D357).
- `Head(serial)` returns a credit's head in its pool's selected history (the credit_root while the pool holds nothing, with no pool made), and `PlanPoolEntry(k)` plans pool k's next pool entry on its selected tip from the pending credit entries that extend their heads there, one per credit: among rivals on one head the one with the most transactions, then the one kept first (RED-210, D363; `PlanPoolEntryHeld(k, held)` ranks first by how many of `held`, the node's pending transaction tids, each includes, RED-211, D366; whose it is plays no part, and the order never follows the map); `ErrNothingToBuild` when none does (S8-02, D360).
- `PlanPoolEntryBy(k, held, rule)` ranks rivals by `rule` (`Rule`: `RuleTransactions`, the default, `RuleWeight`, own(m) from counted layers then transactions, `RuleFirstSeen`; `ParseRule`, `Rules`), held first under each and kept first last (S8-03, D367).
- `Settlement(serial, tid)` (S8-06, D371): the tid's counted layers, the selected pool entry including it (`poolhist.Settle`), or else the heaviest pending credit entry holding it; nothing is taken in or made. C40 (D369): every rival rule ranks a paying entry over an empty one right after held.
- `Holdings(serial)` returns a credit's unspent portions at its head in the selected history, read from its credit chain (S8-04, D364).
- `HeldCredits(from)` returns the serials, from `from` on, of the credits with a credit entry held in a followed pool, for the address read by credit (S8-14, D390).

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Config` | Config is node policy for the credit series' pools. |
| `CreditProof` | CreditProof is what a wallet hands on to show a credit's state (S8-07, PoO 17.6, D377): the head proof as of the pool's selected tip, the credit chain to that head, and the pool entries below the tip back to an anchor, which place the pool entry and carry its weight (Black's R69 D note). |
| `Extension` | Extension is a page of a pool's selected history after an anchor (S6-08, D339). |
| `Head` | Head is one credit's head at the selected tip: a credit entry, or its credit_root while the selected history holds none of it. |
| `History` | History is a page of a pool's selected history and what stands at its tip (S8-10, D384). |
| `HistoryEntry` | HistoryEntry is one pool entry of a pool's selected history as the pool history read shows it (S8-10, G21.2, D384): the entry, the credit entries it lists in its order, own(p) with the count of layers it counts, and Weight, the history's weight up to and with it. |
| `Pruned` | Pruned is what Prune dropped. |
| `Result` | Result is what an Add method did. |
| `Rule` | Rule is how a builder ranks rival pending credit entries on one credit head once each has been counted for the held transactions it includes (S8-03, NP 10, D367). |
| `Sender` | Sender is who an item came from, for its roll cost (Black's C6). |
| `Series` | Series is the pools of one credit series. |
| `Settlement` | Settlement is what this series holds of one transaction of a credit, at each level below the batch (G19.4, PP 7.2, S8-06, D371): the weight of the layers on its tid, a pending credit entry holding it, and the selected pool entry including it with from(p) and bar_X(p). |
| `Want` | Want is data to fetch by hash, from the sender and other peers (C7). |
| `WantKind` | WantKind is what the caller is asked to fetch. |
