# pkg/node

## Summary

A full node with a data directory. `Open` reads the node policy, makes the
accepted series known, applies the follow rules, and reads the credit
path's logs back through the engine: the batch versions and their batch
layers, each version's pool items, and the pending transactions. Since
CO-12d (D621) there are no pool logs, pool snapshots or entry bodies on
disk: a `pools` directory an older build left is not read, and nothing
in it is converted (D596).
`SkippedBatches` names the batches followed by number that the node does
not follow now, because they do not fit the follow list's budget (D427); it
is set from the engine at start, on each batch version switch the node
acts on, on the aging timer and on every read, and each batch is logged
once, so a batch dropped or followed again at runtime shows without a
restart (RED-218, D435). After that, every item the engine keeps is
appended to its log before the call returns. This is the layer the p2p
host and the RPC build on. Observers hear of every item the node keeps,
which is how the host forwards.

## Data directory

```
node.json                    node policy
LOCK                         held while the node runs
versions.json                the batch versions kept (D266)
batchlayers.log              the batch layers (D272)
poolitems/                   each batch version's pool items (D274)
creditpending.log            the pending transactions (D405)
rpc.token, rpc.addr          written by package rpc
```

## API

- `Open(dir, Options{Log, LogLevel, LogFormat, Logger, SwitchSettle})`,
  `Close`. `Options.CompactMin` and `Options.Reverify` (the pool logs'
  compaction and the snapshot check, D178) went with the pool logs in
  CO-12d (D621).
- `HandleTx`: the engine's call, plus keeping what it takes. Calls are
  serialized so the pending log is in the order the engine accepted
  them. Builds and grinding are `BuildCredit`, `BuildPool` and the
  leveled layers below.
- `HandleTxFrom`: the same, naming the peer that sent the transaction. `HandleTxFrom` takes a transaction through
  `engine.TakeTx`, so a peer's payment is held on the credit path alone,
  as `SubmitTx` holds one (S8-19, D404, CO-12b, D617).
- `SubmitTx(t)` (D388): the RPC's `POST /v1/tx`, through
  `engine.SubmitTx`. Every transaction is taken on the credit path alone
  (CO-12b, D617); it is reported to observers and forwarded (type 10,
  D404), and appended to `creditpending.log` (`CreditPendingFileName`,
  D405): a `pkg/store` log of `KindTx` records, each a `tx.Encode`. On
  start, after the pool items, each record is taken in
  again (`engine.TakeTx`, origin `Stored`, never forwarded) under the
  set's usual bounds; one that no longer applies or does not decode is
  dropped. The log is written again with `engine.CreditPendingAll()` on
  every start, on
  a clean close, and once it holds more than twice the transactions the
  sets per credit hold (`CompactCreditPendingMin`).
- `ObserveBatchLayers(f)` (S9-26, D487): `f` gets each batch layer
  `AddBatchLayer` counts, from the RPC or from a peer (not those read
  back on start), so p2p pushes that version's release again and its
  peers ask for the layer.
- `BuildCreditEntry(ctx, id, m, maxTries)` and `BuildPoolEntry(ctx, id,
  pid, maxTries)` (S8-02, D360): the engine's credit-path builds, taken
  in through `AddCreditEntry` and `AddPoolPage` with the full checks;
  one not taken in is `ErrNotTaken` and never sent. Each new one goes to
  the `ObserveCreditItems` observers, so p2p passes it on as type 15 or
  16. Both read the running policy's `build` (S8-03, D367): a build it
  leaves out is `nodepolicy.ErrNotBuilding`, and the pool entry names
  rivals by its `rivals` rule. `BuildCredit(ctx, id, serial, maxTries)`
  and `BuildPool(ctx, id, k, maxTries)` are the same by serial and pool
  index under the selected batch version (S8-15, D368).
- `BuildPending(ctx, id, k, maxTries)` (S9-27, D503): the default build
  of pool `k` from its pending transactions: a credit entry for each credit of the pool
  with pending transactions (at most `MaxPendingCredits`, lowest serial
  first), then the pool entry naming them, as `PendingBuilt`. `WorkTip`
  (D504) grinds a pool-entry layer on the pool's selected credit-path tip
  (`engine.SelectedPoolTip`).
- `BuildCreditOn(ctx, id, serial, parent, txs, maxTries)` (S9-28,
  D522): a rival on the credit path. It builds a credit entry holding
  `txs` on credit `serial`'s head after held pool entry `parent` (or the
  pool root), takes it in, then a pool entry on `parent` naming it, as
  `OnBuilt`, each through `AddCreditEntry` and `AddPoolPage` and given to
  the observers, so p2p pushes both (types 15 and 16) and peers pass them
  on. With a claim and `parent` before the selected claim
  (`engine.BeforeClaim`) or the pool root, it is a rival claim (`poon
  claim -parent`). It is kept as any rival and selected only once heavier.
- `WorkLeveled(ctx, id, pid, level, target, start, tries, g)` (S8-08,
  D365): grinds a leveled layer on a held target below the batch level
  (`ErrNotTaken` when the target is not held, before any search), takes
  it in through `AddLayer` and gives it to the observers, so p2p passes it
  on as type 17.
- `AddRelease` and `AddReleaseContext` take a batch release in place
  (D168): `TakeReleaseContext` checks it against the series the node runs
  and adds it there, and `SaveReleases(id)` writes the running series'
  releases into node.json under `PolicyMu` and into the running policy,
  with no check of the earlier releases again. The p2p host takes a run
  of an explicit chain's releases one by one and saves once (RED-154,
  D236).
- `TakeRival(ctx, r)` (step 4d-3b-1, D266): a release of another version
  of an explicit chain (`series.ErrOtherVersion`, `series.ErrOtherChain`)
  is taken into the series' batch versions (`engine.Versions`,
  `pkg/seriesver`), checked in full against the chain it names, and kept
  in `versions.json` (`VersionsFileName`, `SaveVersions`), not node.json;
  `ErrRivalWaiting` when its previous batch is held in no version yet.
  `AddReleaseContext` sends rivals there and answers `Rival: true`. On
  start the rivals in `versions.json` are taken in again, each checked;
  one that no longer checks is left out. The versions are pruned by count
  (`seriesver` `PruneDue`), not on each arrival, and a release of a
  version a Prune dropped is `RivalAdded.Dropped`: not added, rewarded,
  announced or written, and a peer counts it as a repeat (RED-169,
  D268). `versions.json` is written once per `VersionsWriteDelay` and at
  Close (ORANGE-068).
- `AddBatchLayer(id, l)` and the switch (step 4d-3b-2, D270): a batch
  layer is counted in the series' batch versions and appended to
  `batchlayers.log` (`BatchLayersFileName`, ORANGE-069 P3, D272), a
  `pkg/store` log checked again on start and written again once more
  than half of it is dead (`CompactBatchLayersMin`); a `versions.json`
  that still keeps `layers` has them moved to the log; when the versions select another chain than node.json
  runs, `switchVersions` writes the new chain into node.json (after
  writing the chain it leaves as rivals in `versions.json`), lets go of the
  pending transactions per credit of those batches and tells the pool
  observers of them (`PoolEvent.Void`, `Engine.DropBatchPending`, S8-11,
  D414), the node takes
  no release of the series until reloaded (`ErrSwitching`). A start whose
  versions select another chain switches and opens again, once. Nothing
  is moved on disk: `versions.json` keeps no `void` list (an older file's
  is not read, and goes on the next write), and an older build's
  `pools/` is neither read nor changed (RED-235, D622).
- `AddCreditEntry(id, e, from)`, `AddPoolPage(id, page, from)`,
  `AddLayer(id, pid, l)` (step 5a, D272): pool items of a series go to the
  engine's one home of its pools (Black's C13) after the batch versions
  are brought up to the running chain; an item that makes the versions
  select another chain switches the node as a batch layer does
  (`PoolsAdded.Switched`). The wire does not call them yet. Since step 5b
  (D274, G12.1, Black's C14) each item a version takes is appended to
  that version's log, `versions/SERIES/BATCH.log` (`PoolItemsDirName`,
  store kinds `KindCreditEntry`, `KindPoolEntry`, `KindLeveled`, and since
  D352 `KindCreditEntryAt`, the credit entry with its arrival time, read
  back as `Sender.At` so a restart keeps pending ages), and
  taken in again on start, every held version's in order, before the
  versions select; the logs sync before a switch writes node.json, and a
  version a Prune drops loses its log. A switch acts on `Holder.Tip`
  alone. Every `agingEvery` (a minute) `pruneAged` runs the pending age
  drop alone on each held version (`Holder.PruneAgedPools`) and writes
  the changed versions' logs again (RED-206, D352), and lets the
  engine's pending transactions per credit past `credit.pending_age_seconds`
  go (`PruneAgedCreditTx`, RED-209, D359; memory only, no log). A tick
  takes the node's lock to tell the pool observers, so `Close` stops the
  timer before it takes that lock (D627). A log holds no more than its pools (RED-173, D275): after
  `Holder.Prune`, when a credit entry reports `PruneDue` (that version's
  pools are pruned, `Holder.PrunePools`) and after a start takes a log in
  again (then pruned too), the logs are written again with only the
  records the pools still hold, streamed from the old file; a log of a
  version not held on start is removed. Credit entries the pending set
  turns away are still written, since a pool entry may name one.
  Since S9-25 (C46.4, D448) an implied series (no batch versions, its
  credit pools in the engine, D254) keeps its pool items the same way in
  one log, `versions/SERIES/credit-pools.log` (`ImpliedPoolItemsName`,
  same record kinds and format), taken in again on start after the
  follow rules through `Engine.AddCreditEntry`, `AddPoolPage` and
  `AddLayer` (every record fully checked, a record not taken left out
  and the log written again); the engine's credit pools of such a series
  are pruned on `PruneDue` and by `pruneAged`, and the log written again
  with what they still hold.
- Round 14 fixes (D273): a switch needed the full-weight selection and
  the selection on what survives a restart (`Holder.TipOnLayers`) to
  agree (RED-171); since D274 the pool items survive a restart and that
  gate is gone (Black's C14): `TipOnLayers` only notes in the log that
  the pools decided a switch. The rivals written to
  `versions.json` and sent to peers are the versions off the chain
  node.json runs (`Holder.RivalsOf`), which the versions may not select.
  A background worker (`index.go`) works out the pool ids of every held
  batch version a bounded `Holder.IndexStep` at a time, the running and
  selected chains' first and whole, the rivals up to `IndexRivals`, so pool items
  of a wide running batch are weighed (RED-172); it stops at Close.
- Round 16 fixes (D277): with `Options.SwitchSettle` (the daemon
  passes `DefaultSwitchSettle`, 10 s, which node.json's
  `switch_settle_seconds` replaces when set, `settleTime`, D280; held at most `MaxSwitchSettle`, 10
  min; 0 switches at once), a selection that leaves the running chain
  starts a settle time, and when it ends the node switches to the chain
  selected then and calls the hook named by `SetSwitchHook` (the daemon
  reloads); flips inside the window cost nothing, and changes seen in it
  are logged (RED-174). A
  switch whose write fails is `PoolsAdded.SwitchErr` /
  `RivalAdded.SwitchErr`, never the item's error, clears the switching
  mark and is tried again on the next item (RED-175).
- `Observe(f)`: f receives an `Event{Key, Tx, Origin, From, Forward}`
  for every pending transaction taken from then on, after it is written
  to `creditpending.log`, in order. The fsync may still be running; the
  `Handle` call returns only after it (D105). It runs under the node's
  lock: it must not block or call the node.
- `ObservePools(f)` (S8-11, D374): f receives a `PoolEvent` for each
  credit entry or pool entry taken in, each pool history switch (with
  the engine's `Carried` and `Void` on it, D381) and each batch switch,
  with no node lock held. Since D380 also each batch release taken in
  (`Release`, `Rival`), from `TakeReleaseContext` or `TakeRival`, once
  however many peers send it. Since CO-12d (D621, shared list S18) also
  `Dropped`: the tids of pending transactions the sets per credit let go
  of, as no longer valid at their credit's head or past their age, a
  series at a time. `emitDropped` takes them from
  `engine.TakeCreditDropped` after each credit entry, pool page or layer
  and on the aging timer; one a recheck dropped that a selected or
  pending credit entry now holds was included, not dropped, and is not
  told.
- `Engine()` for reads (changes made directly on the engine are not
  stored), `Policy`, `Dir`, `FileLimit()` (the open file check at `Open`,
  ORANGE-037). `Replayed`, `Stores`, `Compact`, `BodyCache`, `Bodies`,
  `Snapshots` and `SnapshotSummary` went with the pool logs (CO-12d,
  D621).
- `SetRelease` and `RunningRelease` (`Release`): the release this binary
  is, for `GET /v1/status` (W-10, D184).
- `ErrClosed`.

`Open` logs one warning when the soft open file limit is below the
batch versions' pool item logs plus 256 (`nodepolicy.CheckFileLimit`).
`PoolItemLogs(dir)` counts those logs in a data directory without
starting a node, for `poon doctor` (RED-235, D622). When the data
directory still holds an older build's `pools/` (`OldPoolsDirName`),
`Open` logs one warning naming it and its size in bytes (`OldPools(dir)`),
and `poon doctor` adds an `old-pools` warning whose fix is to remove it.
Nothing in it is read, moved or deleted (W-79, D622).

## Tests

`node_test.go`: a second node on the same directory is refused; a closed
node refuses calls and releases its lock; a refused item is not kept, and
the one kept comes back after a restart, with no pools directory made;
follow rules and unaccepted series; and
`TestCO12dAnOldPoolLogIsNotRead` (D621): a directory with a pool log an
older build left starts with the same credit state and leaves the file
alone. `blue094_test.go`: the aging timer lets an aged pending
transaction go and the pool observers are told it was dropped. Events
are exercised by the p2p and watch tests.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `BatchLayerAdded` | BatchLayerAdded is what AddBatchLayer did. |
| `CreditItem` | CreditItem is a credit-path item the node built and took in. |
| `Event` | Event reports a pending transaction the node took, after it is written to creditpending.log. |
| `Node` | Node is a running full node. |
| `OnBuilt` | OnBuilt is what BuildCreditOn built and took in: the credit entry on the credit's head at the parent, and the pool entry on the parent naming it. |
| `Options` | Options are settings that are not node policy. |
| `PendingBuilt` | PendingBuilt is what BuildPending built and took in: a credit entry for each credit it built, and the pool entry naming them. |
| `PoolEvent` | PoolEvent is one thing the credit path did that a watcher sees (S8-11, G21.4, D374): a credit entry or pool entry taken in, from the node's own builder or any peer, a pool's selected history switching, or the batch versions selecting another chain. |
| `PoolsAdded` | PoolsAdded is what AddCreditEntry, AddPoolPage or AddLayer did. |
| `Release` | Release is the release this binary is, as SetRelease named it, for GET /v1/status (W-10, D184). |
| `RivalAdded` | RivalAdded is what TakeRival did with a release of another version. |
