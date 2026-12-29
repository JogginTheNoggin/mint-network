# pkg/layer

## Summary

Layers: unsigned work on one hash. The credit series' layer is
`Leveled`: work on one target at one level, the only layer a node takes
or weighs. `Layer` is the plain form `H(entry hash ∥ nonce)` (decision
D6) that the grind searches and rate measures run, and that the vectors'
layer values check; its byte codec went with the pool-wide path (CO-12e,
D625).

## API

- Leveled layers (level.go, step 3, D238): `Leveled{Level, Target, Nonce}`
  with `Hash` = `H("PO-layer" ∥ level ∥ target ∥ nonce)`, `Strength`,
  `Weight`, `Check` (`ErrLevel` past 3), `Encode`, `EncodeTo`,
  `DecodeLeveledFrom` (41 bytes); levels `LevelBatch`, `LevelPoolEntry`,
  `LevelCreditEntry`, `LevelTx`; `GrindLeveled`. Since step 4 the
  engine counts leveled layers, and the grinders and GPU kernels grind
  them with the level in the midstate (G9.5).

`Layer{Entry, Nonce}`, `Hash`, `Strength`, `Weight`; `Grind(h, entry, start, tries)` returns
the strongest layer in a nonce range; `GrindTo` stops at a target strength.
`GrindHash` does the same with the hash's `hash.Grinder` (ORANGE-006), and
`GrindWith(ctx, newHasher, entry, start, tries, workers, tried)` with any
hasher on several workers (ORANGE-007): it finds what `Grind` finds, looks
at ctx every 4096 tries, and returns the best layer so far with ctx's
error. Tries 0 means until ctx ends. `GrindSearchContext` runs a device's
search (`SearchContext`) a chunk at a time.

## Notes

Grinding here is for tests, the demo and small builders. A real worker would
run outside the node and submit layers through the engine.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Layer` | Layer is work on one entry hash. |
| `Level` | Level is what a layer's target names (TE 2.8). |
| `Leveled` | Leveled is a layer of the credit series (TE 2.8, step 3): unsigned work on one target at one level. |
| `Search` | Search tries the layers on entry of nonces [from, from+n) and returns the strongest, the lowest nonce among equals, with its strength (-1 when n is 0). |
| `SearchContext` | SearchContext is a Search that also sees the grind's context, for a search whose range takes long enough that a stop should not wait for it (a GPU's chunk searched on the CPU after a driver error, RED-124). |
