# Credit-series only Round 102, Part D (Black)

## Summary

This review covers Source Round 102 of "Credit-series only 2": the
lead's #1116 (D621, CO-12d: the node's pool logs, snapshots and bodies
go; map row C52.6), Red's #1117 (RED-235) and Blue's fix for it
(#1119, BLUE-113, D622). White reads the stored-format and JSON changes beside Black.

- `main` at `5f6562f`. No file in `tx`, `poolhist`, `poolentry`,
  `creditpool`, `seriesver`, `batchver`, `tally`, `wire`, `vectors`,
  `series`, `layer` or `hash` changes, so no credit-path verdict, weight,
  selection or byte form can change. Outside tests the change is in
  `node`, `engine` (the dropped queue, `snapshot.go` gone), `nodepolicy`,
  `store`, `rpc`, `watch`, `grind/jobs.go`, `daemon` and `cli`.

**Result: 6 clear, 0 blocked. C52.6 is met.** C51 stays open on CO-10 (R103);
C52.7 and C52.8 wait on CO-12e. Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D621, the pool logs, snapshots and bodies (CO-12d) | Clear. `pkg/node`'s pool logs and their replay, `snapshot.go`, `bodies.go`, `Compact`, `Stores`, `Replayed`, `record`, `storeFailed`, `noteAppend` and `snapshotLater` go, with `engine/snapshot.go` and `store.OpenFuncAt`, `From` and `Tag`. `store.OpenFunc` now always reads from the start, which is what every credit-path log did (`From{}`). `-reverify` only compared pool snapshots. The credit logs (`versions.json`, `batchlayers.log`, `poolitems/`, `creditpending.log`) open, replay and close as before; `creditpending.log` still replays through `TakeTx`, fully checked. An old `pools/` directory is left unread and unchanged (`TestCO12dAnOldPoolLogIsNotRead`), which is a lack of data on a path no peer feeds since CO-02, not a verdict |
| 2 | C52.6, the policy keys | **Met.** Every credit-path bound stays: `seen_size`, `max_pending`, `credit.*` (keep versions, max pending, pending per credit, pending age, pending tx per credit, proof window), `series_ceiling`, `pool_ceiling`. The removed `k`, `ties`, `recent_window`, `entry_cache_mib` and `snapshot_every` fed only `history.Config` and the body cache (pool-wide), `no_snapshots` and the layer floor and rate only the pool-wide store and grind keep, and `fast_catch_up` and `depth_limit` nothing since D116. The engine's pool-wide history (for `pkg/sim`) runs on its defaults and the node takes nothing into it. The edited tests drop only pool-wide rows: blue105 the `EntryCacheBytes` and `HistoryConfig` rows and `snapshot_every`, C50 only `pol.K = &zero`; both pass. Mutation by Black: making `CreditConfig` ignore `credit.proof_window` fails `TestBlue105EveryBoundReachesTheNode`. Removed keys load as kept unknowns (`TestCO12dRemovedKeysAreUnknown`) |
| 3 | D621, the dropped queue (S18) | Clear. `recheckCredits` and `PruneAgedCreditTx` now also note what `set.Recheck`, a lost route or age dropped (`noteDropped`, at most 4096, under `ctMu`); what each drops is unchanged, so C52.5 still holds. The node sends them as `dropped` events and leaves out a recheck drop the settlement shows included: display only. (Corrected in R104 D: `emitDropped` on the aging path takes `n.mu`, which `Close` holds while it waits for aging, so shutdown can hang. Liveness, not consensus.) |
| 4 | D621, the status, metrics, follow, build and watch replies | Clear. Display and flags only; White reads the JSON |
| 5 | RED-235 (#1117) | Clear: findings only (doctor's open-file count, the version switch's `pools/` move, guides) |
| 6 | BLUE-113 (#1119, D622, head `4248e6c`) | Clear. Black's terms are met. (a) A batch-version switch lists the same void batches from `oldRs[fork:]`, then writes `versions.json` first and `node.json` second, with the same retry, `DropBatchPending` and `emitVoid`. The Blue067 switch tests pass unchanged, and `TestHeavierVersionIsRun` changes only its last check, from "moved to void/" to "left in place". (b) `applyVoid` goes, along with `versions.json`'s `void` entries, which only drove the move of pool-wide stores under `pools/`. A `versions.json` that still has `void` loads and runs the same chain (`TestBlue113AnOlderVoidListIsNotRead`). Mutation by Black: putting back `5f6562f`'s `switch.go` and `versions.go` fails it, because the old pool store is moved. (c) Doctor's open-file count now counts the pool item logs, and the start log names an old `pools/` directory (W-79). Both are display only, and no node.json key or bound changes. The fix also carries Black's `gofmt` fix to `nodepolicy/bundle.go`. The `node`, `nodepolicy` and `cli` tests pass on the head. White reads the `versions.json` change |

## Checks

`scripts/checks.sh -skip-long` on `5f6562f`:

- vet, build, cross-build, test (498 s), demo, fuzz (248 s), release
  build, browser and end to end pass.
- gofmt flags one wrong indent in `nodepolicy/bundle.go`
  (`ExportPolicy`). It is whitespace only, and BLUE-113 fixes it.
- The gui step failed on `TestHangupStopsCleanly`. The cause is how
  Black started the run, not the code. Black started `checks.sh` under
  `nohup`, which leaves SIGHUP ignored, and poon-gui by design keeps an
  ignored SIGHUP ignored (GUI-011). So the hangup could not stop it.
  Started without `nohup`, the gui step (vet, `test -race`, the two
  cross builds) passes, and with `nohup` the test fails alone.
  **Correction to R101 D:** the same failure there was this, not a
  timing flake.

GitHub Actions do not start on this account (spending limit), so local
checks are the basis.

## Holds and watch list

- C5, C7 hold (their tests pass unchanged). C9, C12.3 and P0 not touched.
  C52.1 to C52.6 met. C51 open on CO-10. C52.7 and C52.8 wait on CO-12e.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R103 A: CO-10 (the old simulator and P0 sims go),
under C51: the credit-path partition sim must land first.
