# pkg/batchver

## Summary

The versions of a series' batches, selected by from(batch k)
(Credit-series step 4d-1; SB 7, Q7, Q8; D257). Batch k + 1 names
batch_id(k) as its previous, so held versions form a tree from the series
root and a chain from the root to a tip is one batch history.

    weight(batch k) = layers on batch k + Σ weight(selected pool history)
    from(batch k)   = weight(batch k) + Σ weight(batch j), j > k built on it

A rival version is selected only when strictly heavier after the fork
than the selected chain (SB 7.3), the same comparison as inside a pool.

## API

- `New(s, root, t)`: `root` is batch 0's previous; batch layers counted
  in tally `t`.
- `Add(b) (Outcome, *Switch, error)`: holds a batch the caller found valid
  (`pkg/series`); `ErrOrphan` when its previous is not held (missing
  data), `ErrSerial`, `ErrOtherSeries`. Outcomes `Known`, `Extended`,
  `Inactive`, `Switched`.
- `AddLayer(l)`: a batch layer, counted only while its batch is held.
- `SetPools(id, w)`: the sum of the weights of version `id`'s selected
  pool histories, from that version's own pool histories (Black's C4).
- `Reselect()`; `Switch{Fork, Out, In}`: on a switch the pools of `Out`
  are replaced and their transactions are void (SB 7.4, step 4d-3).
- `Selected(k)`, `IsSelected(id)`, `Tip`, `Has`, `Get`, `Len`,
  `Weight(id)`, `From(id)`.
- `PruneSome(ids, keep)` (C23, D333): ranks the same tips as `Prune`,
  but drops only versions in `ids` (a version with a child not in `ids`
  stays), and starts no new Prune count.
- `Prune(keep)`: keeps the selected chain, `keep` heaviest inactive ones,
  any heavier after its fork and any held since the last `Prune`;
  releases dropped versions' layers.
- `Loose()`: versions held off the selected chain since the last
  `Prune`, for the caller's settable prune trigger (RED-164, D258).

## Guarantees

- Ties keep the held chain; among several rivals that beat it, the
  heaviest in total, then the lower tip id, so nodes with the same
  batches, layers and entries select the same chain.
- No depth limit: a rival of batch 0 is weighed like any other.
- Pruning only delays: a dropped version is fetched again when stated
  heavier (SB 8.3), a heavier chain is never dropped, and a version held
  since the last `Prune` is spared, so its pools can be reported before
  it is judged lighter (as `creditpool`, C7). `Loose` only brings the
  next `Prune` forward; nothing is refused.
- **A change costs what it can change (RED-164, D258; ORANGE-065).** The
  selected chain is indexed by serial with a Fenwick tree over its
  weights, so `Selected` is one lookup and its weight after any fork is
  O(log n). A rival is summed over its own branch only. No held chain is
  ever strictly heavier after its fork than the selected one, so a gain
  on the selected chain or a loss on a rival selects nothing, a gain on
  a rival looks only at the versions built on it, and only a loss on the
  selected chain looks at every held chain. `From` of a selected version
  is O(log n); of a rival, the versions built on it. Test:
  `TestBlue060RivalsCostOnlyTheirSubtree`.
- Not safe for use by many goroutines; the engine holds its lock.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Outcome` | Outcome is what Add did. |
| `Switch` | Switch is what a change of the selected chain did (SB 7.4): the pools of every batch in Out are replaced by those of In, and their transactions are void, not carried, since every tid is locked to its version. |
| `Versions` | Versions is the batch versions of one series. |
