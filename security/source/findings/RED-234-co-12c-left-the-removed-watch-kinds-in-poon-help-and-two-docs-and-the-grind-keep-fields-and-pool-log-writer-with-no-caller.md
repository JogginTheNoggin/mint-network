# RED-234: CO-12c left the removed watch kinds in `poon` help and two docs, and the grind keep fields and the pool-log writer with no caller

| Field | Value |
| --- | --- |
| Severity | Low. No fork, no wrong payment, no attack. These are leftovers of the removed pool-wide path, against D596 and the owner's "nothing left over". The help and one doc example offer `-kind` values that `poon watch` now refuses |
| Label (triage) | **In-round** (proposed) for items 1 and 2: this round's change (#1109, D619) left them. Item 3 is already covered by shared-list S8 (CO-12d, R102) and needs only a note there. Grey decides |
| Status | fixed |
| Fixed by | BLUE-112 (#1112, D620) |
| Found | Source Round 101 Part B, on `main` dfd0895 (#1109, D619) |
| Area | `pkg/cli/main.go` line 118 (usage); `docs/modules/filter.md` line 28; `docs/modules/poon.md` lines 151 and 156; `pkg/engine/engine.go` `Grind` (`Floor`, `Keep`, `KeepMax`, `KeptCount`, lines 1348 to 1359) and `GrindLayer` line 1457; `pkg/node/node.go` `record`, `storeFailed`; `pkg/node/snapshot.go` `noteAppend`, `snapshotLater` |
| For Black | Nothing: help text, docs and code no build reaches. No verdict, weight or byte form |
| Tested | By reading and running tools. `filter.TestCO12cPoolWideKindsAreUnknown` shows `entry`, `layer`, `switch`, `selected` and `reverted` are refused. `git grep` finds the five kinds still offered in the three places below. deadcode (v0.53.0) against a2e70bd: four new unreachable functions, listed in item 3, and nothing else. `git grep` finds no read of `KeepMax` or `KeptCount`, and no non-test code that sets `Floor` or `Keep` |

## What is wrong

1. **The removed kinds are still offered.**
   - `poon -h` (`pkg/cli/main.go:118`) lists `-kind: tx entry layer switch selected reverted dropped grind ...`. Five of those are now unknown kinds that `poon watch` refuses.
   - `docs/modules/filter.md:28` lists the kinds as `tx`, `entry`, `layer`, `switch`, `selected`, `reverted`, `dropped`, `grind`. That is the old pool-wide list. It names five removed kinds and none of the credit-path ones (`credit-entry`, `pool-entry`, `history-switch`, `batch-switch`, `batch`, `carried`, `void`).
   - `docs/modules/poon.md:151` gives the same old list. Line 156's example, `poon watch -serial 5 -kind tx,selected`, is now refused with "unknown kind". The guides and `watch.md` were updated, but these three were missed.
2. **The grind keep fields are left over.** `engine.Grind`'s `KeepMax` and `KeptCount` were read only by the node's `WorkWith`, which went. Nothing reads them now. Their comment still points at `node.Node.WorkWith`. `Floor` and `Keep` are read in `GrindLayer`, but no non-test code sets them since the node's kept layers went (RED-018, D120, removed by D619). S21 names only `node.WorkWith`'s `KeepMax` and the policy keys `layer_floor` and `layer_rate`, not these engine fields.
3. **The pool-log writer has only test callers.** With the node's intake gone, `Node.record`, `storeFailed`, `noteAppend` and `snapshotLater` are reached only by `export_test.go`'s `HandlePoolWideTx` and its peers. deadcode lists all four as new. They go with S8's node pool logs in CO-12d, but the list does not name them.

## Suggested fix (Red does not implement)

1. **Help and docs.** Make the `-kind` list in `main.go`, `filter.md` and `poon.md` the same as `filter.Kinds`. Change `poon.md`'s example to a credit-path kind, for example `-kind tx,credit-entry`. A test could compare the usage line with `filter.Kinds`, so the two cannot drift again.
2. **Grind fields.** Remove `KeepMax` and `KeptCount` now, since nothing reads them. Either remove `Floor` and `Keep` too, or add them to S21 with the sim's use named, if `pkg/sim` needs them until CO-10.
3. **Pool-log writer.** Name `record`, `storeFailed`, `noteAppend` and `snapshotLater` (and the test helpers that call them) in S8's row, so that CO-12d removes them.

## Test to keep

- `poon -h`'s `-kind` list equals `filter.Kinds`, in order.
- `poon watch -kind tx,credit-entry` is accepted, and every example in `docs/modules/poon.md` uses only kinds in `filter.Kinds`.
- After CO-12d, deadcode lists none of the four node functions.

## Resolution

Fixed in R101 Part C by BLUE-112 (D620). Item 1: `poon -h`, `filter.md` and `poon.md` list `filter.Kinds` only. Item 2: `engine.Grind` loses `Floor`, `Keep`, `KeepMax` and `KeptCount`, and `layer.Keep` with its parameter goes. Item 3: the pool-log writer was named in shared list S8's row and went with CO-12d (D621). Red checked the fix again on 33a435f in R106 B (RED-238).
