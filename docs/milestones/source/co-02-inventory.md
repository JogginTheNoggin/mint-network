# CO-02: inventory of the wire and network removal

## Summary

This is CO-02's record (D599): what the PR removed, what it kept and moved, and each test removed or changed, as C49 (Black, R89 D) and the list's done tests ask. The pool-wide path's message types 11 to 13, 20 to 28 and 40 to 54 are no longer sent, taken or answered. They are unknown types now, and their numbers are never reused (D516). Types 14 and 19 stay, as the in-memory forms of a batch (84). The credit path's types, codecs and vectors are unchanged.

## Files removed

| File | What it was |
| --- | --- |
| `pkg/p2p/chase.go` | The pool-wide chase: asking 20 to 28, progress, revert budget, entry checks |
| `pkg/p2p/serve.go` | Answering 20 to 28 with 40 to 54, the parts cache |
| `pkg/p2p/sweep.go` | The connect sweep and the regular weight check (the D419 finders) |
| `pkg/p2p/nopoolwide.go` | The test-only switches, `poolWideAsk`, `notePoolWide`, `carried` |
| `pkg/p2p/hints.go` | Stated entry weights from pool-wide replies and pushes (D213) |

## Symbols a kept file called in a removed file (C49 term 3)

Found by deleting the files and building (`go build -gcflags=-e ./...`).

| Symbol | Was in | Verdict |
| --- | --- | --- |
| `partsDir`, `diskSpace`, `diskFn`, `partsRoom`, `errPartsSpace`, `WaitDisk` | `chase.go` | Kept, moved to `pkg/p2p/partsdisk.go` (RED-022, D123, D124; RED-197) |
| `peerByID` | `chase.go` | Kept, moved to `host.go` (extension, item chase, retake probe, weight ask) |
| `frameRoom`, `chunkRoom`, `maxWhole`, `capTo` | `serve.go` | Kept, moved to `pkg/p2p/frames.go` (frame checks, parts bound, discovery replies) |
| `maxNonces` | `serve.go` | Removed with its users: `Config.ArrivalMax` and `LayersWhole` capping (types 27, 28) |
| `partsCache` | `serve.go` | Removed: only the pool-wide serve used it (`Host.encoded`) |
| `progress`, `progressKey` | `chase.go` | Removed with `Host.prog` |
| `chaseLoop`, `sweepProgress`, `checkWeights`, `sweepWeights` | `chase.go`, `sweep.go` | Removed with their calls in `host.go`, `peer.go`, `discovery.go` |
| `offer`, `spendRevert`, `errRevertBudget`, `checkStats`, `falseErr`, `statsTo` | `chase.go`, `serve.go` | Removed with the pushed entry, layer and notice handling (`forward.go`) and `hints.go` |
| `serve` | `serve.go` | Removed with `handle`'s request case |
| `pushPoolWide`, `carried`, `carriedSet`, `dropPoolWideOut`, `dropPoolWideIn`, `notePoolWide`, `poolWideAsk`, `poolWideSend`, `errNoPoolWide`, `errPoolWideIdle` | `nopoolwide.go` | Removed with their calls and the counters `poolWideOut`, `poolWideIn`, `poolWideSent`, `poolWideIdle` |

Also removed once nothing used them: `Host.ask`, `askAs`, `replyFits`, `common`, `callBufferFor`, `callBufferOne`, `errTimeout`, `checkIdle`, `chaseIn`, `checkPools`, `checkPeers`, `sweepChasing`, `poolByName`, `Host.Stated`, and in `pkg/wire` the codecs and types of 11 to 13, 20 to 28 and 40 to 54 (`Notice`, every `*Req`, `Direction`, `Variant`, `RequestCommon`, the chunk and reply types, `DecodeRequest`, `IsRequest`, `IsReply`). Kept in `pkg/wire`: `EntryItem`, `EncodeItem`, `DecodeItem` (ledger export and import, milestone 2) and `Limits` (`Config.Limits`, node policy; CO-03).

## What changed in kept code

- `peer.go`: `dispatch` treats every removed type as unknown (no reply, no offence, link kept). `isPushed` is a transaction alone. `budgetKind` drops the removed types.
- `forward.go`: only a pending transaction is pushed (D404); `handlePushed` takes a transaction alone.
- `discovery.go`: a new peer is sent its pending transactions; there is no weight sweep. A ping's stated weight no longer starts a chase.
- `rpc/view.go`: the layers view has no peers' stated weights (they came from `hints.go`). The route itself goes in CO-05.
- **C49 term 6:** `creditpart.go` marks the node as waiting for disk (`noteDiskWait`) when an item in parts is let go for the reserve, and `recheckParts` ends the wait once there is room. `Host.DiskWaitSince` feeds `/v1/chases` (new optional field `disk_wait_since`), `poon doctor`'s warning and the `chases_waiting_disk` metric.

## Tests that stay unchanged (C49 term 4)

These ran before and after: `go test -run 'C17|Blue087|TakeAnswer|CreditAsk|C15|Unasked|BatchOf' ./pkg/p2p` passes. They cover the unasked 84 mark 0 flood charged over budget, the asked 84 mark 1 not charged and noted as an answer, the C17 tests, and RED-197's `TestBlue087*` disk tests.

## Tests added

- `pkg/p2p/co02_test.go` `TestCO02RemovedTypesAreUnknown`: all 27 removed types, with junk bodies and request ids, get no reply and keep the link. None has a name.
- `pkg/p2p/blue087_test.go` `TestCO02DiskWaitIsTheCreditPaths`: C49 term 6. With `diskFn` below the reserve, an item pushed in parts is refused, and the node waits from then; with room again, the wait ends.

## Tests changed

- The S8-19 tests (`s819_test.go`, `s904_test.go`, `s928_test.go`, `orange079_test.go`) keep their credit-path checks. The edit `noPoolWide` is the default now. The checks on the removed counters went, and `s819Sync` checks that no removed type is written (`removedType`). `O79_NOPW` is gone.
- `p2p_test.go`: the whole-step joins' pool-wide send count went (no node can send one now). `TestUnlistedConnections` keeps its forwarding and disconnect checks; its "served" check used a weight request (25).
- `serve_test.go` `TestMalformedMessageDisconnects`: a malformed transaction (10) in place of a malformed type 11; the bad-id weight request case went.
- `s802_test.go`: "no type 11" is checked by number.
- `pkg/wire`: `TestHeaderRoundTrip` and `FuzzDecode` use type 10; `FuzzBodies` drops the removed decoders; the type-family checks use the kept families.
- `scripts/checks.sh` and `ci.yml`: the long step drops its first line (`TestHeavierHistoryHuge`, `TestHeavierHistoryLongBareRun`, `TestTwoSlowFetchesBothFinish`, all removed as pool-wide). `C43_BARE` and `S924_ALL` stay.
- `discovery_test.go` `TestRegistryBootstrap`: d now checks that it verifies a from the registry, in place of syncing a's pool-wide history.
- `pkg/cli/node_test.go` `TestTwoNodes`: builds on the credit path. The pool-wide status sync check went; the peers, tracking and timeout checks stay.
- `docs/modules/wire.md` and `p2p.md` drop the removed types (`TestModulePagesNameTheirTypes`).

## Tests removed

Each tested the pool-wide path alone. Nothing was skipped or quarantined. CO-06 still owes Black's ask 4 (whole-step credit half at every floor and ceiling) and the rest of the inventory for CO-03 to CO-05.

| File | Test | Why it goes |
| --- | --- | --- |
| `pkg/p2p/b5_test.go` | `TestBlackSlowHonestCannotReclaimFromTrickler` | pool-wide chase reserve |
| `pkg/p2p/b6_test.go` | `TestBlackColludingTricklersHoldTheReserve` | pool-wide chase reserve |
| `pkg/p2p/blue009_test.go` | `TestLargeEntryWaitsForDiskSpace` | pool-wide large entry fetch |
| `pkg/p2p/blue009_test.go` | `TestManyLayersArePagedOnlyUntilEnough` | pool-wide large entry fetch |
| `pkg/p2p/blue010_test.go` | `TestDepartedSenderLeavesNothing` | pool-wide chase progress and disk wait |
| `pkg/p2p/blue010_test.go` | `TestDiskWaitTakesRoomFromDepartedSenders` | pool-wide chase progress and disk wait |
| `pkg/p2p/blue010_test.go` | `TestStalledFetchKeepsItsParts` | pool-wide chase progress and disk wait |
| `pkg/p2p/blue011_test.go` | `TestIdleConnectedSenderGivesUpItsParts` | pool-wide chase progress |
| `pkg/p2p/blue011_test.go` | `TestKeptProgressHoldsNothingPerLayer` | pool-wide chase progress |
| `pkg/p2p/blue012_test.go` | `TestTricklerJustUnderCannotHoldTheReserve` | pool-wide chase reserve |
| `pkg/p2p/blue013_test.go` | `TestMovingTricklerJustUnderCannotHoldTheReserve` | pool-wide chase reserve |
| `pkg/p2p/blue014_test.go` | `TestProbeNeverFlagsAMultiChunkSender` | pool-wide chase probe |
| `pkg/p2p/blue021_test.go` | `TestStatedWeightIndexesNoPool` | pool-wide chase index |
| `pkg/p2p/blue043_test.go` | `TestBlue043ArrivalPagingEnds` | pool-wide layers-by-arrival (28) |
| `pkg/p2p/blue044_test.go` | `TestBlue044PushedStatsKeptOnlyForHeld` | pool-wide stated hints |
| `pkg/p2p/blue045_test.go` | `TestBlue045PushedStatMustStateMore` | pool-wide stated hints |
| `pkg/p2p/blue045_test.go` | `TestBlue045ReplyStatsKeptOnlyForHeldGaps` | pool-wide stated hints |
| `pkg/p2p/blue050_test.go` | `TestBlue050TieShowingNothingLedNowhere` | pool-wide chase tie |
| `pkg/p2p/chase_test.go` | `TestEmptyBranchIsCheckedBeforeEntries` | pool-wide chase |
| `pkg/p2p/chase_test.go` | `TestFalseBranchIsFlagged` | pool-wide chase |
| `pkg/p2p/chase_test.go` | `TestLargeClaimIsPacedOnDisk` | pool-wide chase |
| `pkg/p2p/chase_test.go` | `TestLargeClaimWithWrongParentIsFalse` | pool-wide chase |
| `pkg/p2p/chase_test.go` | `TestWeightlessListingIsPaced` | pool-wide chase |
| `pkg/p2p/check_never_off_test.go` | `TestBlackNoCheckCaughtByNextEntry` | pool-wide entry check by chase |
| `pkg/p2p/claims_test.go` | `TestMadeUpHeavyHashIsCheckedAlone` | pool-wide claim check |
| `pkg/p2p/d419_test.go` | `TestD419DefaultAndOlderStyleSyncBothWays` | older-style node and D419 finders |
| `pkg/p2p/d419_test.go` | `TestS904DefaultPushesWhatOnlyThePoolWidePathCarries` | older-style node and D419 finders |
| `pkg/p2p/d419_test.go` | `TestS904DefaultTakesAllAnOlderStyleNodeHolds` | older-style node and D419 finders |
| `pkg/p2p/d419_test.go` | `TestS904IdlePoolWideFindersStop` | older-style node and D419 finders |
| `pkg/p2p/entryweights_test.go` | `TestCheckStats` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/p2p/entryweights_test.go` | `TestForwardedLayerCarriesStat` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/p2p/entryweights_test.go` | `TestServeEntryStats` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/p2p/entryweights_test.go` | `TestServeLayersByArrival` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/p2p/entryweights_test.go` | `TestServeStatsOnEveryReply` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/p2p/green068_test.go` | `TestStatedHintsReadable` | pool-wide stated hints read |
| `pkg/p2p/hints_internal_test.go` | `TestDropPendingKeepsPlaces` | pool-wide stated hints (D213) |
| `pkg/p2p/hints_internal_test.go` | `TestEntryHints` | pool-wide stated hints (D213) |
| `pkg/p2p/orange022_test.go` | `TestTwoSlowFetchesBothFinish` | pool-wide slow fetches (also dropped from the long step) |
| `pkg/p2p/orange023_test.go` | `TestProbeKeepsAnHonestSender` | pool-wide chase probe |
| `pkg/p2p/orange029_test.go` | `TestWeightSweepWithinBudget` | older-style weight sweep |
| `pkg/p2p/orange055_test.go` | `TestCheckAsksBusyPoolsEveryRound` | pool-wide weight check and connect sweep |
| `pkg/p2p/orange055_test.go` | `TestCheckNotHeldByAConnectSweep` | pool-wide weight check and connect sweep |
| `pkg/p2p/orange055_test.go` | `TestLighterBranchStillTopsUpSharedLayers` | pool-wide weight check and connect sweep |
| `pkg/p2p/p2p_test.go` | `TestForwardingSpreads` | older-style forwarding and notices |
| `pkg/p2p/p2p_test.go` | `TestRegularCheckWithoutNotices` | older-style forwarding and notices |
| `pkg/p2p/p2p_test.go` | `TestRequestedDataIsNotForwarded` | older-style forwarding and notices |
| `pkg/p2p/parts_internal_test.go` | `TestLayerOrderIsCachedByCount` | pool-wide parts cache |
| `pkg/p2p/parts_internal_test.go` | `TestPartsCacheEncodesOnce` | pool-wide parts cache |
| `pkg/p2p/partsrank_test.go` | `TestMeasureLastsLongerAfterMisses` | pool-wide parts fetch ranking |
| `pkg/p2p/partsrank_test.go` | `TestTakeFrom` | pool-wide parts fetch ranking |
| `pkg/p2p/progress_test.go` | `TestProgressForgetsLeastShown` | pool-wide chase progress |
| `pkg/p2p/progress_test.go` | `TestProgressOutlastsTheBackoff` | pool-wide chase progress |
| `pkg/p2p/round11_test.go` | `TestTricklerCannotHoldTheReserve` | pool-wide chase reserve |
| `pkg/p2p/round9_test.go` | `TestEarlyStopCountsTheRestLater` | pool-wide layers-from paging (27, 53) |
| `pkg/p2p/round9_test.go` | `TestManyLayersPagingYieldsAndGoesOn` | pool-wide layers-from paging (27, 53) |
| `pkg/p2p/round9_test.go` | `TestManyLayersRepeatedAreFalse` | pool-wide layers-from paging (27, 53) |
| `pkg/p2p/s819_twins_test.go` | `TestS819WeightAsksAreNotHeldByAConnectSweep` | pool-wide weight asks |
| `pkg/p2p/serve_test.go` | `TestDeepForkSpendsRevertBudget` | pool-wide serve (types 20 to 28 answered) |
| `pkg/p2p/serve_test.go` | `TestInvalidEntriesTimeOut` | pool-wide serve (types 20 to 28 answered) |
| `pkg/p2p/serve_test.go` | `TestServe` | pool-wide serve (types 20 to 28 answered) |
| `pkg/p2p/serve_test.go` | `TestServeManyLayers` | pool-wide serve (types 20 to 28 answered) |
| `pkg/p2p/serve_test.go` | `TestServedCostAndRepeats` | pool-wide serve (types 20 to 28 answered) |
| `pkg/wire/entryweights_test.go` | `TestEntryStatsEverywhere` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/wire/entryweights_test.go` | `TestEntryWeightMessages` | pool-wide entry stats (D213) on removed replies and pushes |
| `pkg/wire/wire_test.go` | `TestPartsMessages` | pool-wide request and reply codecs |
| `pkg/wire/wire_test.go` | `TestReplyChunks` | pool-wide request and reply codecs |
| `pkg/wire/wire_test.go` | `TestRequests` | pool-wide request and reply codecs |
| `pkg/p2p/blue029_test.go` | `TestDamagedLogDoesNotCrashServing` | pool-wide serving from a damaged pool log (RED-084) (failed once the path was gone) |
| `pkg/p2p/chase_test.go` | `TestLongBareRunIsTaken` | pool-wide chase, G2 (D116) (failed once the path was gone) |
| `pkg/p2p/chase_test.go` | `TestDeepSplitIsFound` | pool-wide chase, G3 (D116) (failed once the path was gone) |
| `pkg/p2p/chase_test.go` | `TestForkPastRevertBudget` | pool-wide chase, G1 (D116) (failed once the path was gone) |
| `pkg/p2p/chase_test.go` | `TestChaseYieldsAndGoesOn` | pool-wide chase, P2 to P4 (D116) (failed once the path was gone) |
| `pkg/p2p/chase_test.go` | `TestChaseInOrderCostsLittleRevert` | pool-wide chase revert budget (RED-012) (failed once the path was gone) |
| `pkg/p2p/claims_test.go` | `TestHeavierOnlyByClaimsIsReached` | pool-wide claim check, C3 (D237) (failed once the path was gone) |
| `pkg/p2p/claims_test.go` | `TestHeavierOnlyByLargeClaimsIsReached` | pool-wide claim check, C3 (D237) (failed once the path was gone) |
| `pkg/p2p/entryweights_test.go` | `TestEntryWeightsTopUp` | pool-wide gap asks (D211) (failed once the path was gone) |
| `pkg/p2p/entryweights_test.go` | `TestManySmallGapsAreBatched` | pool-wide gap asks (D213) (failed once the path was gone) |
| `pkg/p2p/heavier_test.go` | `TestHeldBranchWithoutLayers` | pool-wide chase (failed once the path was gone) |
| `pkg/p2p/heavier_test.go` | `TestDeepLayersAreToppedUp` | pool-wide layers chase (failed once the path was gone) |
| `pkg/p2p/d419_test.go` | `TestS904ARivalClaimReachesDefaultPeers` | D512's exception (C9 pool-wide form; the credit form is TestS928ARivalClaimReachesEveryNodeOnTheCreditPath) (failed once the path was gone) |
| `pkg/p2p/p2p_test.go` | `TestForkConverges` | pool-wide chase (failed once the path was gone) |
| `pkg/p2p/heavier_test.go` | `TestHeavierHistoryAlwaysReached` | pool-wide chase, consensus audit P0 (failed once the path was gone) |
| `pkg/p2p/heavier_test.go` | `TestManyLayersOnOneEntryAreCounted` | pool-wide layers paging, C-3 (D121) (failed once the path was gone) |
| `pkg/p2p/hello_features_test.go` | `TestHeavierWhateverTheHelloClaims` | pool-wide protocol-1 requests, D186 term 3 (failed once the path was gone) |
| `pkg/p2p/p2p_test.go` | `TestNewNodeCatchesUp` | pool-wide full history request (failed once the path was gone) |
| `pkg/p2p/check_never_off_test.go` | `TestBlackCheckFindsLaterHeavier` | pool-wide regular check, B7 (failed once the path was gone) |
| `pkg/p2p/heavier_test.go` | `TestHeavierHistoryHuge` | pool-wide large entry in parts (P0; was in the long step) (failed once the path was gone) |
| `pkg/p2p/round9_test.go` | `TestHeavierHistoryLongBareRun` | pool-wide bare run, B2 (D124; was in the long step) (failed once the path was gone) |
| `pkg/p2p/p2p_test.go` | `TestMoreLayersAreFetched` | pool-wide layers chase (failed once the path was gone) |
| `pkg/p2p/p2p_test.go` | `TestHeavierRivalBeyondKSiblings` | pool-wide chase (D79) (failed once the path was gone) |
| `pkg/p2p/round10_test.go` | `TestSlowSenderIsReachedOverManyChases` | pool-wide chase, C-6 (D129) (failed once the path was gone) |
| `pkg/p2p/round9_test.go` | `TestChaseBelowSenderBudgetIsReached` | pool-wide chase, B2 (D124) (failed once the path was gone) |
| `pkg/p2p/settings_extremes_test.go` | `TestBlackBundleSettingsCannotRefuseHeavier` | pool-wide chase under every bundle setting (RED-043) (failed once the path was gone) |
| `pkg/p2p/pace_ext_test.go` | `TestLongChaseIsPaced` | pool-wide chase pace (ORANGE-018, D115) (failed once the path was gone; file removed) |
| `pkg/p2p/pace_ext_test.go` | `TestUnpacedChaseHitsTheBudget` | pool-wide chase pace (ORANGE-018, D115) (failed once the path was gone; file removed) |

## For Black (R90 D)

The runtime removals above include the pool-wide forms of Black's conditions and audit items: G1 to G3 and P0 to P4 (D116), C3 (D237), C-3 (D121), C-6 (D129), B2 (D124), B7, RED-043's bundle extremes and D186's term 3. Each tested the pool-wide chase, which no longer exists. The credit path's forms are the C43, C44 and C46 tests, the S9-24 whole step, S9-28 and C18.2, which all stay. Black's review should say whether any of these conditions needs a new credit-path test that isn't already there. That would be a CO-06 item for R91.

## Left for R91 (split, owner 2026-12-02)

- The hello's features and `wire.Floors`: `layers-by-arrival` is a floor feature that names the removed type 28, and `entry-weights` is partly pool-wide. `OwnFeatures` also still lists `layers-from` (types 27, 53), `many-layers` (52), `parts` (26, 50, 51) and `release` (raw 14); R91's change covers all six (RED-225), and `layers-by-arrival` leaves `wire.Floors` in the same change. Changing them is a wire change, so it goes to R91 with White.
- The rest of CO-06 for CO-02: test helpers that only removed tests used, folding `noPoolWide` and the S8-19 "off" cases into the default, and the `TestUnlistedConnections` served check on the credit path.
- `pkg/chase` (the chase queue) and `poon chases` now have no producer. They go with CO-04 and CO-05, and the doctor and metric read `disk_wait_since` already.
- `Config.ArrivalMax`, `LayersWhole`, `WeightlessPages` and `Limits`, and their node-policy keys (CO-03): done in R90 C by BLUE-103 (RED-225, D601), with `NoConfirm`, `NoNotices`, `GapBySize`, `ServeEntries`, `ServeHashes`, `RequestTimeout`, `ChaseSlice`, `ProgressGrace`/`ProgressTTL` and `wire.Limits`; `chunk_size` stays as `Config.ChunkSize` (peer discovery reads it).
