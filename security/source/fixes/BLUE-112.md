# BLUE-112: the removed watch kinds leave the help and docs; the grind keep fields and layer.Keep go; S8 names the pool-log writer

| Field | Value |
| --- | --- |
| Fixes | RED-234 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `9ad183f` (`dfd0895`, Source round 101 Part A, CO-12c, D619, plus GUI #1110) |
| Decisions | D620 |
| Review | Grey lead: item 3 goes in S8's row for CO-12d (R102 A); removing `layer.Keep` with the engine fields is fine; check that `pkg/sim` and the bench files don't use the keep parameter, and that layer validation is untouched. Black R101: no credit-path grind or leveled-layer setting changes; the node policy keys still load (W-1, D184); the credit path's stores, replay and fsync stop untouched; mutation-check what has a test. |

## Summary

1. **Watch kinds.** `poon -h` (`pkg/cli/main.go`), `docs/modules/filter.md` and `docs/modules/poon.md` list `filter.Kinds` in its order: `tx`, `dropped`, `grind`, `credit-entry`, `pool-entry`, `history-switch`, `batch-switch`, `batch`, `carried`, `void`. `entry`, `layer`, `switch`, `selected` and `reverted` are gone from all three. poon.md's example is now `poon watch -serial 5 -kind tx,credit-entry`. `filter.md` says the five went in CO-12c. `FuzzFromValues`'s seed `kind=tx,selected` is now `kind=tx,credit-entry`.
2. **Grind keep fields.** `engine.Grind` loses `Floor`, `Keep`, `KeepMax` and `KeptCount`. Nothing read `KeepMax` or `KeptCount`, and no non-test code set `Floor` or `Keep`, so `GrindLayerWith` always passed no keep. With them gone, `layer.Keep` and the keep parameter had no caller. So `layer.Keep` and `GrindWithKeep` go (`GrindWith` does the search itself), and `GrindSearchChunk`, `GrindSearchContext` and the internal `grind`, `grindChunk` and `grindChunkCtx` lose the parameter. Callers updated: `engine.GrindLayerWith`, `grind/bench.go`, and `grind`'s `opencl_test.go` and `sha256_lanes_test.go`, which passed `nil`. `pkg/sim` called none of these. The search's result is unchanged: the keep callback never fed the strongest layer. `layer.Strength`, layer checking and every consensus path are untouched. The node policy keys `grind.layer_floor` and `layer_rate` still load: they are S21's, for CO-12d.
3. **Pool-log writer.** Not removed: it is reached by `export_test.go`'s `HandlePoolWideTx`, `HandlePoolWideEntry`, `HandlePoolWideLayer`, `BuildPoolWide` and `WorkPoolWide`, which node, rpc and p2p tests use until CO-12d. Grey lead agreed to name them in shared-list S8's row instead: `Node.record`, `storeFailed`, `noteAppend`, `snapshotLater` and those helpers, which CO-12d (R102 A) removes. Nothing in the node changes.

## Tests

- `cli.TestBlue112WatchKindsInHelpAndDocsAreFilterKinds` (new): `poon -h`'s `-kind` list, filter.md's and poon.md's lists equal `filter.Kinds` in order, and every `-kind` example in poon.md names only kinds in `filter.Kinds`. Mutation-checked four ways: `selected` back in the help, `-kind tx,selected` back in the example, `entry` back in filter.md's list, and `switch` back in poon.md's list each fail it.
- `cli.TestModulePagesNameTheirTypes` passes without layer.md's `Keep` row (with the row left, it fails, since the type is gone).
- `layer.TestGrindKeepFloor` is removed with the feature it tested. The other layer and grind tests, which compare the search's result for every chunk and worker count, pass unchanged.
