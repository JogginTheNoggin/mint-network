# Credit-series only Round 90, Part D: CO-02, the pool-wide wire and network removal (Black)

## Summary

This review covers Source Round 90 of "Credit-series only 1": CO-02
(#1044, D599), which removes the pool-wide message types and the code
behind them, the owner's D600, Red's RED-225 (#1045) and Blue's fix
(BLUE-103, D601). White is called in parallel for the wire change and the
new `/v1/chases` field (W-75, #1046).

- `main` at `5de2e78`: #1044 removes types 11 to 13, 20 to 28 and 40 to
  54, the files `chase.go`, `serve.go`, `sweep.go`, `nopoolwide.go` and
  `hints.go`, the D419 finders, D512's exception and the pool-wide
  counters, about 10,000 lines. Record: `co-02-inventory.md`.
- Blue: `claude/project-thread-cvebc8`, code `2b92986`, records `4a40df6`,
  then `d70e05e` (doctor warns on unknown settings, hint wording, removed-key
  tests, after the lead's ruling).

**Result: 5 clear, 0 blocked. C49 is met in full. No Credit-series type,
codec, vector or rule changes; two new-build nodes with the same data
still agree. The removed tests' guarantees have credit-path forms, with
two gaps set as C50 for CO-06 (R91). Black's `checks.sh -skip-long` on
`5de2e78` is all ok (D600: working rounds use the shorter run).**

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | CO-02 wire (#1044) | Clear. `dispatch` takes every removed type through the unknown-type case (no reply, no offence, link kept), pinned by `TestCO02RemovedTypesAreUnknown` for all 27. A raw 14 or 19 is still ignored (`peer.go:985`) and an 84 still becomes one (`FromBatch`). `budgetKind` keeps releases on the entry budget and leveled items on the layer budget; every credit-path predicate in the unknown check is unchanged. Floors unchanged (White reads the hello and floor change deferred to R91) |
| 2 | CO-02 node: what the credit path still has | Clear. Each removed finder and request had a credit-path ask already (map, "what still carries each item"): the C44 sweep, the versions check (D496, `TestC47ALostPushIsFoundByTheVersionsCheck`), batch layers (D488), leveled items, 84. A ping's stated weight no longer starts a pool-wide chase; the credit path's weight ask and item chase are untouched. Nothing pool-wide can enter the engine's stores now (milestone 2 removes them) |
| 3 | C49 | **Met.** Term 1: 14 and 19 kept, distinct, `IsRelease`, `takeAnswerCredit`, `takeMark` and `budgetKind` unchanged. Term 2: `partsdisk.go` (`partsDir`, `diskSpace`, `diskFn`, `partsRoom`, `errPartsSpace`, `WaitDisk`), `frames.go`, `peerByID` in `host.go`. Term 3: the inventory's compile-driven table. Term 4: the C15, C17 and `TestBlue087*` tests ran before and after, and in Black's run. Term 5: no kept type stops. Term 6: `noteDiskWait` sets `DiskWaitSince` when a part is let go at the reserve; `/v1/chases` `disk_wait_since`, `poon doctor`'s warning and `chases_waiting_disk` read it; `TestCO02DiskWaitIsTheCreditPaths` drives `diskFn` below the reserve. Doctor's own reading has no test yet (C50.3) |
| 4 | D600 | Clear. Process only. Black's working-round runs use `-skip-long`; CO-09's two full runs keep the long step |
| 5 | RED-225 and BLUE-103 (D601) | Clear (on `d70e05e`). Seven dead node.json keys and the dead `Config` fields and `wire.Limits` go; `chunk_size` stays (discovery requests send it), default 1 MiB unchanged. No kept setting changes default or bound. No confirm step is added: Black's answer to Red's question is that the credit path needs none, since nothing is accepted on a stated weight and every item is checked and weighed locally; a second-peer confirm would only delay a heavier history. A node.json holding a removed key loads as unknown settings (W-1, D184). Whether it also gets a removed-key note (White's W-75) is the lead's and White's call; either is fine for consensus while the rest loads and the node follows. On `4a40df6` `TestSettingsImportNamesDefences` failed (it still expected `no_confirm` as a defence); on `d70e05e` `./pkg/nodepolicy` and `./pkg/cli` pass in full, nothing skipped |

## The removed tests and their credit-path forms

The inventory asks whether any removed test's condition needs a new
credit-path test. Black's read:

| Removed (pool-wide form) | Credit-path form that stays |
| --- | --- |
| P0 `TestHeavierHistoryAlwaysReached`, `TestForkConverges`, `TestNewNodeCatchesUp` | `TestS819TwoNodesWithoutPoolWideAdoptAHeavierRival`, `TestAnEmptyNodeCatchesUpFourBatches`, `TestALateHostCatchesUpALongChain`, the step 7 and step 8 whole steps |
| G1, G3 deep fork and split | `TestC16DeepRivalIsWalkedBack`, `TestOrange074DeepRival`, `TestC19ASmallReTakeStreamDoesNotStarveADeepRoll` |
| G2, B2 bare runs, `TestHeavierHistoryLongBareRun` | `TestC43EmptyNodeTakesAHundredThousandBareRun` (long step), `TestS819ALongBareRunIsTakenFromThePoolRoot`, `TestC18LongChainPastTheWaitBoundsIsTaken` |
| P0 huge, large entry in parts | `TestS819HeavierPoolHistoryInPartsIsReached`, `TestBlue087*` |
| P2 to P4 yield and go on, C-6 slow sender | `TestAHeavierRivalIsTakenAtTheChasePace`, `TestBlue087AHalfRateSenderFinishesOnItsNextTry`, `TestC29ARegularCheckOutlastsDroppedReplies` |
| C3 heavier only by claims, D512's exception | `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`, `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers`, `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected` (C9 on the credit path alone) |
| B7 regular check finds later heavier | `TestC47ALostPushIsFoundByTheVersionsCheck`, `TestC44*` |
| C-3 many layers on one entry | `TestBlue100ALayerDeeperThanTheFirstSegmentIsTaken`, `TestC46LayersOnAHeldTipAreTaken` |
| RED-043 `TestBlackBundleSettingsCannotRefuseHeavier` | **Gap (C50.1).** The step 8 whole step covers the pool rules at floor and ceiling, not the node settings a bundle carries |
| D186 term 3 `TestHeavierWhateverTheHelloClaims` | **Gap (C50.2).** `TestS923APeerBelowTheFloorIsRefusedAtTheHello` covers the floor; nothing shows a peer whose hello lists only the floors, or lies above them, still has its heavier history taken |

## Condition C50 (on CO-06, R91)

1. **RED-043 on the credit path.** Every node setting a `-settings`
   bundle can still carry (after CO-03 and BLUE-103), at its floor and its
   ceiling, still lets a node reach a peer's heavier credit-path history.
   At least `k`, `ties`, `max_pending`, `seen_size`, `chunk_size` and the
   credit wait bounds.
2. **D186 term 3 on the credit path.** A peer whose hello lists only
   `wire.Floors`, and one that lies (an odd release, unknown features
   around the floors), still has its heavier credit-path history taken.
3. **Doctor reads the disk wait.** A `poon doctor` test with
   `disk_wait_since` set warns (C49 term 6's last step).
4. The R88 ask 4 stays on CO-06: the whole-step credit half at every
   floor and ceiling with S9-28, C18.2 and `TestOrange083Adoption`. Now
   that `noPoolWide` is the only behaviour, fold the step 8 "pool-wide
   on" runs into the credit runs, so the matrix does not run each case
   twice under two names.

## Checks

`scripts/checks.sh -skip-long` on a fresh worktree of `5de2e78`, started
with `setsid`: every step ok (gofmt, vet, build, cross-build, test 555 s,
gui, demo, fuzz 258 s, release build 173 s, browser, end to end 244 s).
The long step is for CO-09 (D600). Blue's branch: `go test -run
'Blue103|Settings|Policy|Limits'` on `./pkg/p2p` and `./pkg/cli` ok,
`./pkg/nodepolicy` failed on `4a40df6`. On `d70e05e`: `go vet`, `go test
./pkg/nodepolicy ./pkg/cli` (full) and `go test -run
'Blue103|Settings|Policy|C17|Blue087|CO02|S928|C47' ./pkg/p2p` ok.

## Holds and watch list

- Holds C5, C7, C9, C12.3 carry; CO-09 rewrites them for the credit path.
  C9's credit form is shown (row "C3" above).
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.
- R91 (with White): the hello's features and `wire.Floors` drop
  `layers-by-arrival`, `entry-weights`, `layers-from`, `many-layers`,
  `parts` and `release` in one change, feature and floor together, so no
  new-build node refuses another.

## Next

Next condition C51. Review: CREDIT-ROUND-91D.
