# pkg/tally

## Summary

The weight of credit entries, pool entries and pool histories (TE 5,
Credit-series step 4b, D245):

```
own(m) = layers on m + weight(hash(m)) + layers on each tid in m
own(p) = layers on p + weight(hash(p)) + own(m) of each m that p includes
weight of a pool history = the sum of own(p) over its pool entries
```

`weight(h)` is 2^(leading zero bits of h). A `Tally` keeps one running sum
per (level, target), updated as each layer is taken in, so own(m) and
own(p) never walk every layer (O3.2, G10.7). It is a cache and changes no
rule. The engine moves selection to it in step 4c.

## API

- `New(h, min)`: an empty tally for a series' hash and minimum layer
  strength.
- `Add(l) (bool, error)`: counts a leveled layer once by its hash; false
  for a repeat, `ErrWeak` below the floor, `layer.ErrLevel` for an
  unknown level.
- `Layers(level, target)`: the layer weight on one target.
- `Forget(level, target) int`: drops a target the caller no longer holds:
  its layers stop counting, their hashes are freed, and a layer on it
  added again counts as new; returns how many layers were dropped
  (RED-159, D246). `Targets()` counts the targets held.
- `Hold(level, target)`, `Release(level, target) bool`, `Holders`: one
  count of holders per target; `Release` forgets the target only at its
  last holder (Black's C5, D248). A node that holds a target in several
  ways (pending, in several histories, copied into a rival) uses these,
  not `Forget`.
- `Credit{Hash, TIDs}`, `Pool{Hash, Credits}`; `OwnCredit(m)`,
  `OwnPool(p, credits)`, `History(pools)`.

## Guarantees

- A layer counts once, at its own level only: work on a hash at one level
  never counts at another.
- A transaction's layers are looked up by tid, so they follow it into
  whichever credit entry includes it (G9.3).
- What the caller decides: a layer is added only once its target is held
  at that level (G9.2), own(m) and own(p) are asked only of held entries,
  and a pending credit entry counts toward a pool history only once a pool
  entry includes it (G7.4). Provisional layers and stated weights are
  never added. The caller forgets a target when it stops holding it (a
  pending transaction or credit entry dropped, an inactive history
  pruned, a batch version that loses), so memory follows what is held,
  not every layer ever taken (D246).
- `OwnPool` reads p and its credit entries under one hold of the lock, so
  a layer added meanwhile is in all of it or none.
- Safe for use by many goroutines.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Credit` | Credit is what own(m) needs of a credit entry: its hash and its tids. |
| `Pool` | Pool is what History needs of a pool entry: its hash and the credit entries it includes. |
| `Tally` | Tally is the layer weight a node holds per (level, target). |
