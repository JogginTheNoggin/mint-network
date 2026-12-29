# pkg/seriesver

## Summary

Every batch version of one explicit series, each with its own pools, and
the selection among them by from(batch k) (Credit-series step 4d-3a; SB
7, 8; D263). It joins `pkg/series` (`Series.Version`), `pkg/creditpool`
and `pkg/batchver`. Since step 4d-3b-1 the engine holds one per explicit series
and the release path takes rival versions into it (D266); items and
selection move to it in step 4d-3b-2.

## API

- `BatchFrom(id)`: from(batch) of a held version along its heaviest
  chain and whether it is on the selected chain (S8-06, D371).
- `New(base, cfg)`: holds the chain `base` holds as the selected one;
  `series.ErrOneVersion` for a series whose batch fields follow.
- `AddRelease(r) (Result, error)`: checks `r` against the chain it names,
  holds it with a `creditpool.Series` over its pools and weighs it. A
  rival is taken like any other. `Missing` with `WantBatch` when its
  previous batch is not held. On success, `Want` asks for the batch's
  layers (`WantBatchLayers`) and, in one ask, its pools' entries and
  layers (`WantPools`), which the caller pages with `PoolIDs` (RED-166,
  D264). The version's series extends its parent's (`Series.Extend`,
  ORANGE-067), so only `r` is checked.
- `PoolIDs(id, from, n)`: pool ids of a batch version, at most
  `Config.IndexPools` (default 1,024, 1 to 65,536) a call, indexed so
  their items are routed.
- `AddCreditEntry`, `AddPoolEntry`, `AddPoolPage`, `AddLayer(pid, l)`:
  routed by pool id to the version holding that pool, then reweighed. A
  credit entry of a pool not yet indexed is found by its serial. For a
  pool id no held version has indexed, the item's own strength is
  checked first (`ErrWeak`, invalid); then it is `Unknown`, with
  `WantBatchOf` only for the first item naming that pool id since the
  last `Prune`, and at most `Config.MaxAsked` (default 4,096) pool ids
  (RED-168). While `IndexStep` has more to do, such an item is
  `Unknown` with `Indexing` set and asks for nothing: its pool may be a
  held one not yet indexed (RED-172, D273).
- `IndexStep(run)`, `Indexing()` (RED-172, D273): works out the next
  `IndexPools` pool ids of a held version, those of the chain ending at
  `run` (the one the caller runs) and of the selected chain first and
  whole, then the rivals' while fewer than `Config.IndexRivals` (default
  2^20, 1 to 2^26) pool ids are indexed; the caller calls it until false,
  holding no lock of its own.
- `TipOnLayers()` (RED-171, D273): the tip the versions select on the
  versions held and their batch layers alone, with the selected chain
  added first so ties keep it: what a start running the selected chain
  would select. Worked out again only after a release, a batch layer or
  a Prune. Since D274 the node uses it only to log that pools decided a
  switch, never to refuse one (Black's C14).
- `Held()` (D274): the batch ids of every version held, parents first,
  then as taken; `Pruned.Dropped` names the versions a Prune dropped.
- `AddBatchLayer(l)`: counted only while its batch is held.
- `Selected()` (the series under the selected chain), `Tip`, `Has`,
  `PoolsOf(id)` (by the batch's pool count, so a batch ending at the last pool id returns, D422), `Pools(id)`, and `AllPools()`, the pools of every version held (the address read by credit, D390).
- `BatchLayers()`: the batch layers counted on the versions held, for a
  node to keep with them (D270).
- `Rivals()`: the releases held off the selected chain, by batch number
  and id, each after its previous (D266). `RivalsOf(tip)`: the same off
  the chain ending at `tip`, the one a node runs, which the versions may
  not select (D273).
- `Prune()`: `batchver.Prune` with `Config.KeepVersions` (default 4,
  below 0 none; a node sets it from `credit.keep_versions`, 2 to 256,
  D351; `KeepVersions()` and `PoolsConfig()` report what a holder uses), drops the versions' pools with them, prunes the rest,
  and forgets the unknown pool ids asked about. It remembers the batch
  ids it drops, the last `Config.RememberDropped` (default 4,096, 1 to
  2^20), for `Dropped(id)`, until one is held again.
- `PruneSome(ids)` (C23, D333): judges only the held versions `ids` by
  `Prune`'s keep rules (`batchver.PruneSome`) and drops those `Prune`
  would, with their pools and layers, remembering them as dropped. It
  starts no new Prune count, prunes no other version's pools and keeps
  the asked set, so versions taken just before keep their grace.
  `node.PruneRetaken` uses it for versions on probation (D332).
- `PruneAgedPools()` (RED-206, D352): the pending age drop alone
  (`creditpool.Series.PruneAged`) on every held version, for the node's
  timer; returns the versions that let something go, drops none.
- `PrunePools(id)` (RED-173, D275): prunes the pools of version `id`
  alone (`creditpool.Prune`), for a caller that prunes on a pool's
  `PruneDue` or after taking a version's kept items in again.
- `BatchOf(pid)`, `CreditEntry(m)`, `PoolEntry(ph)` (D278): the batch
  version holding an indexed pool id, and a held credit or pool entry by
  hash, for a node answering a credit ask.
- `PoolCount(id)`, `PoolIDsAt(id, from, n)` (C22, D325): a batch's pool
  count, and a page of its pool ids worked out without indexing them.
- `PoolNumber(pid)`, `IndexPoolAt(pid, k)`, `Stated(id)` (S6-11, D329):
  the number of an indexed pool; indexing one pool named by its number,
  one pool id worked out per version holding pool `k`, with nothing
  indexed when it does not match; a version's weight from its batch on,
  for a versions reply to state.
- `CountAt(k)` (S9-26): how many versions of batch `k` are held.
- `Forked()` (C47): the batch numbers with two or more versions held, lowest first, for the versions check.
- `Undrop(id)`, `HeaviestAt(k)` (C12.1, D330): forgetting a drop so a
  version stated heavier is taken again; the greatest weight from batch
  `k` on among the held versions of `k`.
- `PruneDue()`: true once `Config.PruneAfter` (default 64, 1 to 4,096)
  versions were taken off the selected chain since the last `Prune`, for
  a caller that prunes by count (RED-169, D268).

## Guarantees

- **C9.** Every pool of a version is weighed, followed or not, so nodes
  following different pools select the same version. A version taken in
  (again) asks for its batch layers and pools and is spared by the next
  `Prune`. A rival only waits for a missing previous batch, never
  refused. A switch names the batches out and in; `PoolsOf` gives the
  pools to replace and void (SB 7.4).
- **C10.** An item with an unknown pool id that passes its own strength
  check is `Unknown`, never invalid, nothing held; the caller asks for
  the batch holding it (once per pool id between Prunes) and counts it
  per sender as junk, not as an offence (D261).
- **Bounded work per call (RED-166, RED-167).** A release costs one
  witness check and at most `IndexPools` pool ids under the lock,
  whatever its pool count or depth; the rest of its pool ids are worked
  out as they are paged or named. A pool entry or layer of a pool not
  yet indexed waits as `Unknown` until its page is reached.
- No depth limit; pruning only delays (a version shown heavier is
  fetched again).
- Safe for use by many goroutines. It takes no engine lock.

## Tests

`TestC9RivalOfBatch0HeavierThroughLaterPoolsIsSelected`,
`TestC9PrunedVersionShownHeavierIsFetchedAgain`,
`TestC10EntryBeforeItsBatchIsTakenAfterTheBatch`,
`TestBlue062ReleaseOfManyPools`, `TestBlue062UnknownPoolIDs`,
`TestBlue062WitnessChecksPerRelease`, `TestBlue065TipOnLayers`,
`TestBlue065IndexStep`, `TestAPoolNamedByNumberIsIndexedAtOnce`; in p2p, `TestADroppedVersionStatedHeavierIsTakenAgain`.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Config` | Config is node policy. |
| `Holder` | Holder is the batch versions of one explicit series. |
| `Pruned` | Pruned is what Prune dropped. |
| `Result` | Result is what an Add method did. |
| `Version` | Version is one held batch version as the node's reads show it (S8-10, G21.2, D383): its release, whether it is on the selected chain, and its weights. |
| `Want` | Want is data to fetch by hash, from the sender and other peers. |
| `WantKind` | WantKind is what the caller is asked to fetch. |
