# S8-19 step 1: test inventory of the pool-wide path

Written in Round 71 Part A (Grey, grind lane), D397. Step 1 of S8-19, by
`docs/proposals/credit-series/retire-types-11-14.md` step 3 (BC4.6, RC8.6).

## Summary

- 96 tests of the pool-wide wire path (types 11 to 13 and 20 to 28, with their replies 40 to 54) are listed below, each marked **port** or **retire**.
- 69 port: the credit path must keep what the test guards. Each names its credit-path twin, or says "twin to write in step 3" (10 rows) with what that twin checks.
- 27 retire: what the test guards exists only on the pool-wide path, and the reason is given.
- No test is skipped, deleted or changed in step 1. Every test listed keeps running unchanged while a node still takes the type it tests, which retire-types-11-14.md keeps until a floor allows otherwise. A test is removed only in the round a floor ends that taking, citing its row here.
- Tests of holding the pool-wide history (`pkg/history`, `pkg/entry`, parts of `pkg/engine` and `pkg/node`) are outside this list: step 3 stops sending, not holding or taking. See "Outside the wire path".

## How the list was made

Every `Test`, `Benchmark` and `Fuzz` function in the repo (1,400 at base `cd43cc9`) was scanned, with its test-file helpers followed, for the pool-wide types and their byte forms (`wire.TypeEntry` to `wire.TypeLayersByArrivalReq`, the request and reply structs, entry and layer pushes) and for pool-wide building in setup (`Build`, `Work`, `HandleEntry`, `HandleLayer`, `grow`, `copyHistory`, `converged`). Each hit in `pkg/p2p` and `pkg/wire` was then read:

- the rows below are the tests whose subject is the pool-wide path, or that reach it through pool-wide setup;
- 101 more hits are credit-path tests that only share a helper or a struct name (for example `eventuallyFor`, which logs the pool-wide tip on a timeout); they are not pool-wide tests and are not listed;
- 12 hits were read and left out as below.

| Test | Why it is not listed |
| --- | --- |
| `TestBlue032DialBackNeedsOwnListener`, `TestBlue032StopDoesNotWaitOnSilentDialBack` | port mapping; the hit was a fake listener helper |
| `TestBlue053ExplicitChainCatchesUp`, `TestBlue053ReleasesPacedWithinBudget` | releases (types 14, 84); the hit was `eventuallyFor` |
| `TestScope5PeersGetBatchSections`, `TestScope5ReleaseInAnotherBatchIsRefused`, `TestAPoolFollowerTakesTheSeriesReleases`, `TestAnUnlistedPeerMaySendABatch` | releases and sections; the hit was `eventuallyFor` |
| `TestBlue077TheChasePaysItsRollsFromOneBudget`, `TestBlue078ASenderFullOfCostlyRollsDoesNotStarveAnother` | the step 6k credit-entry chase's step budget (D297, D298) |
| `TestBlue088StatsGoOldestFirstWithNoScan` | credit-path stats (type 90, D341), which reuse `wire.EntryStat` |
| `TestHeaderRoundTrip` | the frame header; type 40 is only its sample |

Tests that use only generic machinery both paths share (request pacing in `pace_test.go`, the inbox, discovery, ranking) are not pool-wide tests and stay as they are.

## The inventory

Verdict: **port** keeps what the test guards on the credit path (twin named, or to write in step 3); **retire** means the credit path has no such mechanism, by design, with the reason.

### Large entries in parts and the disk reserve (types 26, 50, 51)

The credit path pushes an item too large for a frame as type 85 parts (S6-13, D337 to D339) instead of fetching it with a parts request. The attacks on the disk reserve still exist there; fetch-only mechanics (resuming from an offset, probing a sender) do not.

| Test | File | Verdict | Credit-path twin, or reason |
| --- | --- | --- | --- |
| `TestBlackSlowHonestCannotReclaimFromTrickler` | `pkg/p2p/b5_test.go` | port | `TestBlue087ATricklingLiarCannotHoldOutAnHonestItem` |
| `TestBlackColludingTricklersHoldTheReserve` | `pkg/p2p/b6_test.go` | port | `TestC272AtTheReserveTheSlowestJoinGoesFirst` (four ranges of liars) |
| `TestLargeEntryWaitsForDiskSpace` | `pkg/p2p/blue009_test.go` | port | `TestS613PartsPastMemoryGoToDiskAndAFullDiskLetsTheItemGo` (at the reserve the item is let go and sent again, not held waiting) |
| `TestStalledFetchKeepsItsParts` | `pkg/p2p/blue010_test.go` | retire | resuming a fetch from its offset is the parts request's; a cut credit item is sent whole again on the next connect (`TestBlue087AHalfRateSenderFinishesOnItsNextTry`) |
| `TestDepartedSenderLeavesNothing` | `pkg/p2p/blue010_test.go` | port | `TestBlue087AStalledItemEndsItsConnection` (what a join held is given back) |
| `TestDiskWaitTakesRoomFromDepartedSenders` | `pkg/p2p/blue010_test.go` | retire | no fetch waits for disk on the credit path; at the reserve a join is let go (`TestC272AtTheReserveTheSlowestJoinGoesFirst`) |
| `TestIdleConnectedSenderGivesUpItsParts` | `pkg/p2p/blue011_test.go` | port | `TestBlue087AStalledItemEndsItsConnection` (below `PartsMinRate`) |
| `TestTricklerJustUnderCannotHoldTheReserve` | `pkg/p2p/blue012_test.go` | port | `TestBlue087ATricklingLiarCannotHoldOutAnHonestItem` |
| `TestMovingTricklerJustUnderCannotHoldTheReserve` | `pkg/p2p/blue013_test.go` | port | `TestC272AtTheReserveTheSlowestJoinGoesFirst` (recent rates, `TestTheReserveComparesRecentRates`) |
| `TestProbeNeverFlagsAMultiChunkSender` | `pkg/p2p/blue014_test.go` | retire | probing a sender for room is the fetch's (D140); credit parts are pushed and never probed |
| `TestTwoSlowFetchesBothFinish` | `pkg/p2p/orange022_test.go` | port | `TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst` with `TestBlue087AHalfRateSenderFinishesOnItsNextTry` |
| `TestProbeKeepsAnHonestSender` | `pkg/p2p/orange023_test.go` | retire | as `TestProbeNeverFlagsAMultiChunkSender`: no probe on the credit path |
| `TestTricklerCannotHoldTheReserve` | `pkg/p2p/round11_test.go` | port | `TestBlue087ATricklingLiarCannotHoldOutAnHonestItem` |
| `TestRequestTimeoutBelowChaseSlice` | `pkg/p2p/round11_test.go` | retire | ties the parts request timeout to the pool-wide chase slice (D143); credit asks time out on `askTTL` (`TestBlue069WaitingItemsGoWithTheirAsk`) |
| `TestLargeClaimIsPacedOnDisk` | `pkg/p2p/chase_test.go` | port | `TestS613PartsPastMemoryGoToDiskAndAFullDiskLetsTheItemGo` |
| `TestLargeClaimWithWrongParentIsFalse` | `pkg/p2p/chase_test.go` | port | `TestS613APartThatDoesNotFollowItsItemIsRefused` |
| `TestPartsCacheEncodesOnce` | `pkg/p2p/parts_internal_test.go` | retire | the cache serves repeated parts requests; a credit item is split once as it is pushed |
| `TestLayerOrderIsCachedByCount` | `pkg/p2p/parts_internal_test.go` | retire | the layers-from order (type 27) is the pool-wide reply's; credit layers go in arrival order (`TestLayersAskIsAnsweredInArrivalOrder`) |
| `TestTakeFrom` | `pkg/p2p/partsrank_test.go` | port | `TestC272AtTheReserveTheSlowestJoinGoesFirst` (who gives way at the reserve) |
| `TestMeasureLastsLongerAfterMisses` | `pkg/p2p/partsrank_test.go` | retire | measured probes are the fetch's (D142) |
| `TestHeavierOnlyByLargeClaimsIsReached` | `pkg/p2p/claims_test.go` | port | twin to write in step 3: a heavier pool history whose weight is in credit entries sent as parts is reached (`TestS613ItemsTooLargeForAFrameCrossInParts` carries the items, not the selection) |
| `TestHeavierHistoryHuge` | `pkg/p2p/heavier_test.go` | port | twin to write in step 3 (skipped with -short, as this one): a credit entry over the frame in a heavier pool history is reached in parts |

### Chasing a heavier pool-wide history (types 20 to 25, 27, 28)

The credit path chases per level with extension asks (86/87), weight asks (88/89), layers asks (82/83) and the step 6k chase (S6-08, S6-09, S6-10, S6-21, D339 to D348). The rule each test guards, that a node reaches any heavier valid history whatever its settings and whatever a liar says, holds there too.

| Test | File | Verdict | Credit-path twin, or reason |
| --- | --- | --- | --- |
| `TestEmptyBranchIsCheckedBeforeEntries` | `pkg/p2p/chase_test.go` | port | `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent` (a stated weight is a hint; tips contradicting it fetch nothing) |
| `TestFalseBranchIsFlagged` | `pkg/p2p/chase_test.go` | port | `TestBlue089AHeldTipResentFromBeforeEndsThePaging` and `TestC29ALiarAlternatingLastsDoesNotBlockAnHonestPeer` |
| `TestLongBareRunIsTaken` | `pkg/p2p/chase_test.go` | port | twin to write in step 3: a long run of pool entries with no layers is taken from the pool root (`TestS608AnExtensionIsServedAPageAtATime` pages a whole history but with layers) |
| `TestDeepSplitIsFound` | `pkg/p2p/chase_test.go` | port | `TestS609AStepBackGoesTwiceAsFarEachTime` |
| `TestForkPastRevertBudget` | `pkg/p2p/chase_test.go` | port | `TestStep6kAHeavierRivalFromThePoolRootIsSelectedThroughTheChase` |
| `TestChaseYieldsAndGoesOn` | `pkg/p2p/chase_test.go` | port | `TestAHeavierRivalIsTakenAtTheChasePace` |
| `TestChaseInOrderCostsLittleRevert` | `pkg/p2p/chase_test.go` | port | `TestStep6kAnEntryOverItsRollBudgetIsTakenByTheChase` |
| `TestWeightlessListingIsPaced` | `pkg/p2p/chase_test.go` | port | `TestBlue089AHeldTipResentFromBeforeEndsThePaging` (paging that brings nothing new ends) |
| `TestMadeUpHeavyHashIsCheckedAlone` | `pkg/p2p/claims_test.go` | retire | counting a listed hash at the floor before its entry comes is the hash chain reply's (D235); the credit path states weights only as hints (B1.7) and counts only items taken |
| `TestHeavierOnlyByClaimsIsReached` | `pkg/p2p/claims_test.go` | port | `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected` with `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent` |
| `TestHeavierHistoryAlwaysReached` | `pkg/p2p/heavier_test.go` | port | `TestStep7WholeStepAtEveryFloorAndCeiling` and `TestStep6kAHeavierRivalFromThePoolRootIsSelectedThroughTheChase` |
| `TestHeldBranchWithoutLayers` | `pkg/p2p/heavier_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` |
| `TestDeepLayersAreToppedUp` | `pkg/p2p/heavier_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` with `TestLayersAskIsAnsweredInArrivalOrder` |
| `TestManyLayersOnOneEntryAreCounted` | `pkg/p2p/heavier_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` (a target with more layers than one page) |
| `TestManyLayersPagingYieldsAndGoesOn` | `pkg/p2p/round9_test.go` | port | `TestLayersAsksStayUnderTheAnswerersBudget` (pages within the time and budget, no restart) |
| `TestManyLayersRepeatedAreFalse` | `pkg/p2p/round9_test.go` | port | `TestRepeatedLayersPageEndsPaging` |
| `TestEarlyStopCountsTheRestLater` | `pkg/p2p/round9_test.go` | retire | step 4's early stop is the pool-wide chase's counting; the credit path weighs a pool by its weight ask and pages until caught up (`TestC29ARegularCheckOutlastsDroppedReplies`) |
| `TestChaseBelowSenderBudgetIsReached` | `pkg/p2p/round9_test.go` | port | `TestC29ARegularCheckOutlastsDroppedReplies` |
| `TestHeavierHistoryLongBareRun` | `pkg/p2p/round9_test.go` | port | twin to write in step 3 with `TestLongBareRunIsTaken`'s (skipped with -short, as this one) |
| `TestSlowSenderIsReachedOverManyChases` | `pkg/p2p/round10_test.go` | port | `TestS609AnUnansweredExtensionAskIsAskedAgain` and `TestALateHostLeavesASlowPeerForAQuickerOne` |
| `TestLongChaseIsPaced` | `pkg/p2p/pace_ext_test.go` | port | `TestLayersAsksStayUnderTheAnswerersBudget` and `TestC21ManyPagesAreNotCharged` |
| `TestUnpacedChaseHitsTheBudget` | `pkg/p2p/pace_ext_test.go` | retire | the counter-test of `TestLongChaseIsPaced`; the credit path paces every ask (`p2p.asks_per_minute`, D313) |
| `TestManyLayersArePagedOnlyUntilEnough` | `pkg/p2p/blue009_test.go` | port | `TestRepeatedLayersPageEndsPaging` |
| `TestKeptProgressHoldsNothingPerLayer` | `pkg/p2p/blue011_test.go` | retire | kept chase progress (D121, D129) is the pool-wide chase's; credit chases keep only their entries, bounded (`TestStep6kTheChaseKeepsEntriesWithinItsBounds`) |
| `TestBlue043ArrivalPagingEnds` | `pkg/p2p/blue043_test.go` | port | `TestRepeatedLayersPageEndsPaging` |
| `TestBlue045ReplyStatsKeptOnlyForHeldGaps` | `pkg/p2p/blue045_test.go` | port | `TestBlue088AStatIsKeptOnlyPastItsItemsGate` |
| `TestBlue050TieShowingNothingLedNowhere` | `pkg/p2p/blue050_test.go` | port | `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent` |
| `TestStatedWeightIndexesNoPool` | `pkg/p2p/blue021_test.go` | port | `TestBlue088AStatIsKeptOnlyPastItsItemsGate` (only for a pool held) |
| `TestBlackCheckFindsLaterHeavier` | `pkg/p2p/check_never_off_test.go` | port | `TestC29ARegularCheckOutlastsDroppedReplies` |
| `TestBlackNoCheckCaughtByNextEntry` | `pkg/p2p/check_never_off_test.go` | port | twin to write in step 3: with the check at -1, one new pool entry pushed is enough to chase |
| `TestCheckSecondsNeverOff` | `pkg/p2p/check_never_off_test.go` | port | already both paths: `check_seconds` drives the credit-path weight check too (D342); keep as is |
| `TestCheckAsksBusyPoolsEveryRound` | `pkg/p2p/orange055_test.go` | port | `TestBlue090AFollowedPoolIsWeighedEachRoundWhileRivalsExist` and `TestBlue090RivalCursorsReachEveryPool` |
| `TestCheckNotHeldByAConnectSweep` | `pkg/p2p/orange055_test.go` | port | twin to write in step 3: the weight asks of a peer are not held back by its connect catch-up (S6-20) |
| `TestLighterBranchStillTopsUpSharedLayers` | `pkg/p2p/orange055_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` |
| `TestWeightSweepWithinBudget` | `pkg/p2p/orange029_test.go` | port | `TestBlue090FollowedAndRivalPoolsShareTheRound` with `TestLayersAsksStayUnderTheAnswerersBudget` |
| `TestBlackBundleSettingsCannotRefuseHeavier` | `pkg/p2p/settings_extremes_test.go` | port | `TestStep7WholeStepAtEveryFloorAndCeiling` and `TestStep6OrderIndependenceAtStep7Floors` |
| `TestHeavierWhateverTheHelloClaims` | `pkg/p2p/hello_features_test.go` | retire | the protocol-1 requests serve whatever a hello claims; credit asks go only to peers at their `credit-items` version (`TestS610ItemsAndAsksOnlyAtTheirVersions`), by design |
| `TestForkConverges` | `pkg/p2p/p2p_test.go` | port | `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory` |
| `TestHeavierRivalBeyondKSiblings` | `pkg/p2p/p2p_test.go` | port | `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected` |
| `TestMoreLayersAreFetched` | `pkg/p2p/p2p_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` |
| `TestRegularCheckWithoutNotices` | `pkg/p2p/p2p_test.go` | port | `TestC29ARegularCheckOutlastsDroppedReplies` |
| `TestDeepForkSpendsRevertBudget` | `pkg/p2p/serve_test.go` | port | `TestStep6kAnEntryOverItsRollBudgetIsTakenByTheChase` |
| `TestProgressForgetsLeastShown` | `pkg/p2p/progress_test.go` | retire | kept chase progress is the pool-wide chase's (D121) |
| `TestProgressOutlastsTheBackoff` | `pkg/p2p/progress_test.go` | retire | as above (D129) |
| `TestEvidenceRoundTrip` | `pkg/p2p/orange054_test.go` | retire | the pool-wide chase queue's evidence record (D225) |

### Serving pool-wide requests and stated entry weights (types 20 to 28, 40 to 54, `entry-weights` 1)

A node keeps answering these while it takes the types, so each keeps running; the credit path has its own serving tests.

| Test | File | Verdict | Credit-path twin, or reason |
| --- | --- | --- | --- |
| `TestServe` | `pkg/p2p/serve_test.go` | port | `TestS608AnExtensionIsServedAPageAtATime`, `TestS609AWeightAskIsAnsweredWithTheWeightAndTopKOnlyWhenOn`, `TestLayersAskIsAnsweredInArrivalOrder`, `TestCreditAskIsAnswered` |
| `TestServedCostAndRepeats` | `pkg/p2p/serve_test.go` | port | `TestC21ManyPagesAreNotCharged` and `TestOnlyTheFirstReplyClaimsAnAsk` cover the asker's side; twin to write in step 3 for the answerer's: a repeated extension ask is a repeat and refused |
| `TestServeManyLayers` | `pkg/p2p/serve_test.go` | port | `TestLayersAskIsAnsweredInArrivalOrder` (pages with the more marker) |
| `TestServeEntryStats` | `pkg/p2p/entryweights_test.go` | port | `TestS610CreditItemsComeWithTheirStatedEntryWeights` |
| `TestServeLayersByArrival` | `pkg/p2p/entryweights_test.go` | port | `TestLayersAskIsAnsweredInArrivalOrder` |
| `TestServeStatsOnEveryReply` | `pkg/p2p/entryweights_test.go` | port | `TestS610CreditItemsComeWithTheirStatedEntryWeights` and `TestS610ItemsAndAsksOnlyAtTheirVersions` |
| `TestForwardedLayerCarriesStat` | `pkg/p2p/entryweights_test.go` | retire | stats on a pushed pool-wide layer (D213); credit-path stats go before each credit and pool entry (type 90), not on layers |
| `TestEntryWeightsTopUp` | `pkg/p2p/entryweights_test.go` | port | `TestTargetHeldAgainAsksAllItsLayers` |
| `TestCheckStats` | `pkg/p2p/entryweights_test.go` | port | `TestWeightAskForms` (`CheckTips`) and `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent` |
| `TestManySmallGapsAreBatched` | `pkg/p2p/entryweights_test.go` | retire | batching gap asks by entry is the hash chain chase's (ORANGE-052); layers asks are paced per peer (`TestLayersAsksStayUnderTheAnswerersBudget`) |
| `TestDamagedLogDoesNotCrashServing` | `pkg/p2p/blue029_test.go` | port | twin to write in step 3: a damaged pool items log does not crash serving an extension ask |
| `TestStatedHintsReadable` | `pkg/p2p/green068_test.go` | retire | reads pool-wide stated hints for `poon layers`; credit-path stats are hints never shown as weight (B1.7) |
| `TestEntryHints` | `pkg/p2p/hints_internal_test.go` | port | `TestBlue088StatsGoOldestFirstWithNoScan` |
| `TestDropPendingKeepsPlaces` | `pkg/p2p/hints_internal_test.go` | retire | orders the hash chain chase's pending hashes |

### Forwarding, notices, catch-up and connections (types 11, 12, 13, 23)

These test behaviour the credit path also has, through pool-wide entries built in setup (`grow`, `copyHistory`). Most port by building credit and pool entries in setup instead.

| Test | File | Verdict | Credit-path twin, or reason |
| --- | --- | --- | --- |
| `TestForwardingSpreads` | `pkg/p2p/p2p_test.go` | port | `TestS802PaymentBuiltOnOneNodeSelectedOnAnother` (type 10 forwarding is not retired; only the setup builds pool-wide) |
| `TestNewNodeCatchesUp` | `pkg/p2p/p2p_test.go` | port | `TestAnEmptyNodeCatchesUpFourBatches` and `TestS608AnExtensionIsServedAPageAtATime` |
| `TestRequestedDataIsNotForwarded` | `pkg/p2p/p2p_test.go` | port | `TestRequestedEntryIsNotPassedOn` and `TestC18UnrelatedExtrasPassOnOncePushed`; the notice (type 13) itself retires: the credit path passes items on by push (FW 8) |
| `TestUnlistedConnections` | `pkg/p2p/p2p_test.go` | port | twin to write in step 3 with credit items in setup; `TestAnUnlistedPeerMaySendABatch` covers the batch half |
| `TestRegistryBootstrap` | `pkg/p2p/discovery_test.go` | port | setup only: build credit and pool entries instead of `grow`, and compare selected pool tips |
| `TestBadWitnessTxIsOffence` | `pkg/p2p/serve_test.go` | port | setup only (`grow`); a transaction (type 10) stays |
| `TestInvalidEntriesTimeOut` | `pkg/p2p/serve_test.go` | port | `TestTrackerCountsAndFlagsByKind` (the flag names the kind); twin to write in step 3 for the second offence timing out the address |
| `TestMalformedMessageDisconnects` | `pkg/p2p/serve_test.go` | port | setup only: use a malformed credit entry and extension ask in place of types 11 and 25 |

### Byte forms (`pkg/wire`)

Decoders stay while a node takes the types (retire-types-11-14.md, step 2's rule). Each credit-path form has its own round-trip test and fuzzer.

| Test | File | Verdict | Credit-path twin, or reason |
| --- | --- | --- | --- |
| `TestRequests` | `pkg/wire/wire_test.go` | retire | pool-wide request forms; credit forms in `TestExtensionForms`, `TestLayersAskForms`, `TestWeightAskForms`, `TestCreditAskEncoding`, `TestBatchAskRoundTrips` |
| `TestReplyChunks` | `pkg/wire/wire_test.go` | retire | pool-wide reply forms; credit replies as above |
| `TestPartsMessages` | `pkg/wire/wire_test.go` | retire | types 26, 50, 51; credit parts in `TestCreditPartsJoinToTheItem`, `TestCreditPartRefused` |
| `FuzzDecode` | `pkg/wire/wire_test.go` | retire | its pool-wide seeds only; the credit decoders have `FuzzExtension`, `FuzzLayersReply`, `FuzzWeightAsk`, `FuzzCreditPart`, `FuzzBatchReply`, `FuzzScopeList` |
| `FuzzBodies` | `pkg/wire/wire_test.go` | retire | as `FuzzDecode` |
| `TestEntryWeightMessages` | `pkg/wire/entryweights_test.go` | retire | types 28 and 54 and stats after hash chain hashes (D211); credit stats in `TestWeightAskForms` |
| `TestEntryStatsEverywhere` | `pkg/wire/entryweights_test.go` | retire | stats after pool-wide replies and pushes (D213) |

## Twins to write in step 3

Step 3 (the round that stops sending the types for a credit series) writes these before it stops anything, each shown failing without the behaviour it guards where that can be shown:

- for `TestHeavierOnlyByLargeClaimsIsReached`: twin to write in step 3: a heavier pool history whose weight is in credit entries sent as parts is reached (`TestS613ItemsTooLargeForAFrameCrossInParts` carries the items, not the selection)
- for `TestHeavierHistoryHuge`: twin to write in step 3 (skipped with -short, as this one): a credit entry over the frame in a heavier pool history is reached in parts
- for `TestLongBareRunIsTaken`: twin to write in step 3: a long run of pool entries with no layers is taken from the pool root (`TestS608AnExtensionIsServedAPageAtATime` pages a whole history but with layers)
- for `TestHeavierHistoryLongBareRun`: twin to write in step 3 with `TestLongBareRunIsTaken`'s (skipped with -short, as this one)
- for `TestBlackNoCheckCaughtByNextEntry`: twin to write in step 3: with the check at -1, one new pool entry pushed is enough to chase
- for `TestCheckNotHeldByAConnectSweep`: twin to write in step 3: the weight asks of a peer are not held back by its connect catch-up (S6-20)
- for `TestServedCostAndRepeats`: twin to write in step 3 for the answerer's: a repeated extension ask is a repeat and refused
- for `TestDamagedLogDoesNotCrashServing`: twin to write in step 3: a damaged pool items log does not crash serving an extension ask
- for `TestUnlistedConnections`: twin to write in step 3 with credit items in setup; `TestAnUnlistedPeerMaySendABatch` covers the batch half
- for `TestInvalidEntriesTimeOut`: twin to write in step 3 for the second offence timing out the address

Three more port by changing only their setup to credit and pool entries: `TestRegistryBootstrap`, `TestBadWitnessTxIsOffence` and `TestMalformedMessageDisconnects`. Step 3 writes those as new tests beside the old ones, which keep running while the types are taken.

## Outside the wire path

These tests exercise holding and taking the pool-wide history, which step 3 does not change (a node keeps taking 11 to 13 and their replies). They are inventoried in the round a floor ends taking, not here:

- `pkg/history` (the pool-wide history): 32 tests in `arrival_test.go`, `bench_test.go`, `blue024_test.go`, `blue030_test.go`, `bodies_test.go`, `cold_test.go`, `deep_test.go`, `orange033_test.go`, `orange038_test.go`, `pageowners_test.go`, `pool_test.go`, `property_test.go`, `snapshot_test.go`;
- `pkg/entry` (the pool-wide entry): `entry_test.go`, `fuzz_test.go`;
- `pkg/engine` and `pkg/node`: the scan finds 35 and 33 tests that touch pool-wide pools, most only in setup (for example `HandleTx` then `Build` to get a claim included); `pkg/mempool`'s pool-wide pending pool goes with S8-04 and S8-19's taking change, not with sending.

## Twins written (Round 72, D402)

All in `pkg/p2p/s819_twins_test.go`:

| Pool-wide test | Twin |
| --- | --- |
| `TestHeavierOnlyByLargeClaimsIsReached` | `TestS819HeavierPoolHistoryInPartsIsReached` |
| `TestHeavierHistoryHuge` | `TestS819ACreditEntryOverTheFrameIsReachedInParts` (-short and -race skip it) |
| `TestLongBareRunIsTaken` | `TestS819ALongBareRunIsTakenFromThePoolRoot` |
| `TestHeavierHistoryLongBareRun` | `TestS819ALongRunOfBarePoolEntriesIsTaken` (-short and -race skip it; 4,000 entries, as an empty node stops at about 4,150 on the credit path today, D402) |
| `TestBlackNoCheckCaughtByNextEntry` | `TestS819WithTheCheckOffOneNewPoolEntryIsEnough` (b is never left behind: a passes on the tip c pushes on connect) |
| `TestCheckNotHeldByAConnectSweep` | `TestS819WeightAsksAreNotHeldByAConnectSweep` |
| `TestServedCostAndRepeats` (answerer) | `TestS819ARepeatedExtensionAskIsChargedAndCut` (no repeat status on the credit path, which would be a wire change: the request budget charges each repeat and cuts it) |
| `TestDamagedLogDoesNotCrashServing` | `TestS819ADamagedPoolItemsLogDoesNotCrashServing` |
| `TestUnlistedConnections` | `TestS819UnlistedConnectionsWithCreditItems` |
| `TestInvalidEntriesTimeOut` | `TestS819InvalidCreditEntriesTimeOut` |
| `TestRegistryBootstrap` (setup) | `TestS819RegistryBootstrapWithCreditItems` |
| `TestMalformedMessageDisconnects` (setup) | `TestS819MalformedCreditMessagesDisconnect` |
| `TestBadWitnessTxIsOffence` (setup) | `TestS819BadWitnessCreditTxIsOffence` (R73 A, D413) |

S6-02's done test, with the test-only setting, is `pkg/p2p/s819_test.go` (D401).

## Formal summary

This document is the test inventory that `retire-types-11-14.md` step 3 and S8-19 require before a node stops sending types 11, 12, 13 and 20 to 28 for a credit series (BC4.6, RC8.6). It lists every test in `pkg/p2p` and `pkg/wire` whose subject is that path, found by a scan of all tests and read one by one, and marks each as ported to the credit path (naming its twin or the twin step 3 must write) or retired (naming why the credit path has no such mechanism). It changes no test and no code; every listed test keeps running while the node takes the type. Black and White read it, with step 3, in that round's Part D.

Round 72 wrote the twins and setup ports (D402, table above) and S6-02's done test with the test-only setting (D401); stopping sending by default waits on S8-18 and the pending lane (D403).
