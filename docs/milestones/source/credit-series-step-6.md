# Credit-series step 6: wire and P2P (remaining list)

Step 6 of the Credit-series update is "Wire and P2P, including chasing
(G14 to G16)" in [grey-to-change.md](../../proposals/credit-series/grey-to-change.md),
section 28. This is its remaining list, written at the start of Round 27
under AGENTS.md "Milestone lists, triage and the part log". Black agrees
to the "done" tests in Part D. Items join only through triage. The step
ends when every item's tests pass and Black's open conditions are met.

Steps 6a to 6k (D276 to D296) built the credit-series items on the wire
(types 15 to 19, `credit-items` versions 1 to 4), the asks for what an
item waits on, catch-up by chain answers, and the chase of Deferred
entries. The table says what is done and what is left. "Partly" names
the part that is left.

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **decided**: settled another way in an earlier decision; nothing to
  build unless Black disagrees.

## Wire (G14)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S6-01 | G14.1 Five-field scope section (issuer, series, batch_id, pool_id, serial), wildcards from the right | done (D306 R32, D307 R33; White R35 D: compatible): `scope5` stated; a release carries its batch's five-field section to a peer that lists it, and its series section to one that doesn't; batch-level narrowing waits for batch scopes a peer can follow (S6-25) | — | `TestScope5PeersGetBatchSections`, `TestScope5ReleaseInAnotherBatchIsRefused`, `TestScope5HeaderForms`, `FuzzScope5Header`, `FuzzSection5` |
| S6-02 | G14.2 Pushed types: batch (with releases) as its own type; retire `TypeEntry` and `TypeRelease` from the credit-series path | decided (R54): types 15 to 19 done (D276, D284); the batch type, 84, done (D328, R43; White R43 D owed): between nodes at `credit-items` 7 no release goes as 14 or 19 (`TestABatchTravelsAsItsOwnType`); left: retiring 11, which goes with the pool-wide path, and 14 for peers below version 7; plan in `docs/proposals/credit-series/retire-types-11-14.md` (R44, for Black). **R53 (D344): retiring 11 waits on the credit-path builder (step 8):** nothing in the node builds credit or pool entries yet, so every entry a node makes travels only as 11, and stopping it would cut that path (Black's rule); 14 and 19 wait on W-51. **Decided (Black, R53 D, #713): its last part moves to step 8** as the credit-path builder's item, keeping this row's done test unchanged; type 11 is sent and taken as now until then; Black and White are in that Part D; 14 and 19 wait on W-51 | S6-05, S6-20 | A node built without types 11 and 14 syncs a series end to end from another (releases, pools, layers); no code path sends 11 or 14 for a credit series |
| S6-03 | G14.3 Requests: credit and pool entries by hash | done (D278, D288) | — | `TestStep6i*`, `TestALateHostCatchesUpALongChain` |
| S6-04 | G14.3 Requests: batch by batch_id, walking back | done (D280, C16) | — | `rivalwalk_test.go` |
| S6-05 | G14.3 Requests: batch by number or newest, and the versions of a number | done (D309, R34): types 80 and 81 behind `credit-items` 5, 8 releases a reply, paged while each page brings a version kept (C21, D310); White R35 D: compatible; unknown kinds answered empty (D311) | — | `TestBatchAskIsAnsweredInPages`, `TestBatchAskFetchesEveryVersion`, `TestBatchAskOnlyToPeersThatAnswer`, `FuzzBatchReply` |
| S6-06 | G14.3 Requests: layers on targets with a level | done (D312, R37): types 82 and 83 behind `credit-items` 6; an entry asked for or given again by the chase asks its sender for the layers on each target it makes held, paged with no cap while pages bring new layers; `TestTargetHeldAgainAsksAllItsLayers` (517 layers, 3 pages), `TestRepeatedLayersPageEndsPaging`. White's review owed (R37 D) | — | A target held again after the tally forgot it asks its layers (`WantLayers`) and weighs them before it is judged lighter (C7.3); the answer is bounded and paged: a target with more layers than one page has all of them weighed before it is judged lighter |
| S6-07 | G14.3 Requests: layers by arrival (level + target) | done (D312, R37): the answer is the tally's arrival order (`tally.Page`); `TestLayersAskIsAnsweredInArrivalOrder` (two nodes, opposite orders), each layer counted once by its hash. White's review owed (R37 D) | — | Two nodes with the same layers in different arrival orders answer in their own order; the asker counts each once |
| S6-08 | G14.3 Requests: extension (pool entries only / with credit entries / with layers), step back, full history | done (D339, R50): types 86 and 87 behind `credit-items` 10; three variants, step back after "heavier, not from this entry", the full history from the pool root, a page at a time while the reply says more (`TestS608AnExtensionIsServedAPageAtATime`, `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory`, at pages of 8 and 1). When a node asks on its own (the regular check, catch-up by extension) goes with the hash chain and S6-09 as node policy. White R50 D owed | none | A node behind by N pool entries takes the history in about N / page round trips with each variant; step back finds the fork with a peer on another branch; a history longer than every setting's bound, at the smallest settings, is still taken (no depth limits) |
| S6-09 | G14.3 Requests: top K and weight check | done (D340, R51): types 88 and 89 behind `credit-items` 11; k 0 is the weight check; top K lists at most `p2p.top_k` inactive tips, off by default; the asker extends when the stated weight is above its own, fetches the listed tips heavier than its own by hash, ignores tips that contradict themselves, and weighs each listed tip at the next reply (`TestS609AWeightAskIsAnsweredWithTheWeightAndTopKOnlyWhenOn`, `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected`, `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent`). Black's S6-09 paths: an unanswered extension ask is asked again (`TestS609AnUnansweredExtensionAskIsAskedAgain`); the step back doubles, never capped (`TestS609AStepBackGoesTwiceAsFarEachTime`); the "near" fallback goes with S6-21. White R51 D owed | S6-08 | A node asks a peer for its top K pool histories of a pool and checks a stated weight against the entries sent; a pool history outside the peer's top K is still reached by extension or step back and selected if heavier (K orders what is fetched, never what is selected) |
| S6-10 | G14.4 Stated entry weight and Total on pool and credit entries, in replies and pushes | done (D340, R51): each whole credit and pool entry, pushed or answered, goes as type 90 with its stat between nodes at `entry-weights` 2; the cheap checks drop a stat that fails, with no offence (`TestS610CreditItemsComeWithTheirStatedEntryWeights`, `TestS610AStatedFigureNeverChangesAVerdictOrAWeight`). Hash-only answers carry none. White R51 D owed | a feature both peers state (wire bytes) | The cheap checks hold (pool figure ≥ sum of its credit figures; no figure below Total × minimum layer weight); a test shows a stated figure never changes a verdict or a weight (B1.7) |
| S6-11 | G14.5 Batch replies carry the batch's pool ids; the versions form carries a stated weight per version | done (D329, R44): a batch-of answer to a peer at `credit-items` 8 names each pool asked by number, indexed with one pool id worked out (`TestAPoolNamedByNumberIsIndexedAtOnce`, `TestABatchOfAnswerNamesThePoolByNumber`); a versions reply states each version's weight, which orders the page taken, never the selection (`TestAVersionsReplyStatesWeights`). White R44 D owed | S6-05 | A node indexes a batch's pools from the reply without paging `PoolIDs`; the stated weights order which version it fetches first, never which it selects |
| S6-12 | G14.6 HELLO: features and scope lists | done (D314, R39): features listed (`credit-items`, `scope5`, `scope-lists`); the hello carries the five-field scope list (extension tag 1, behind `scope-lists` v1) and a peer is sent a pool's entries and layers only when its list covers that pool or its batch (releases still go to every follower); `TestScopeListsMatchPeersByBatch`, `TestScopeListForms`. White's review owed (R39 D) | — | Behind a feature both peers state, White in Part D: HELLO carries the five-field scope list and a peer is matched on it; a peer without the feature is served as now |
| S6-13 | G14.7 Size bounds and chunking: chunks cut only between whole items, a pool entry followed by its credit entries; recheck `MaxFrame`, `MaxHelloFrame`, RED-100 | done (D337, R49): an item over `PartsOver` goes as type 85 parts written back to back between nodes at `credit-items` 9, joined and taken as if whole; a part out of place is refused; parts past one frame's worth go to a file under the disk reserve (`TestS613ItemsTooLargeForAFrameCrossInParts`, `TestS613APartThatDoesNotFollowItsItemIsRefused`, `TestS613PartsPastMemoryGoToDiskAndAFullDiskLetsTheItemGo`, `FuzzCreditPart`). White R49 D owed | a feature both peers state | The largest legal pool entry with its credit entries crosses in chunks and is taken, and fits at the floors of `MaxFrame` and the chunk settings (no legal item unsendable); a chunk boundary inside an item is refused; a peer without the feature is served as now |
| S6-14 | G14.8 Bounty messages (70 to 76) name a target with a level | done (D315, R39): offer kind 2 names a level and a pool id; a bounty on a credit entry is posted, taken, claimed and counted; `TestBountyOnALeveledTargetIsPostedAndTaken`. Split by the owner (R39): "paid" moved to the payments step's list | — | A bounty on a credit-entry target is posted and taken in a test cluster (paying for it: the payments step) |
| S6-15 | G14.9 Discovery messages use the five-field scope | done (D319, R40): behind `discovery5` 1, direct yes, partial yes, pong, partial pong and peer list carry scope lists with a form byte, five-field when every batch is known; the follow request's scope is the header section, five-field under `scope5`; `TestDiscovery5Forms`, `FuzzDiscovery5Reply`, `TestDiscoveryRepliesGoFiveField`. White's review owed (R40 D) | S6-01 | Peer lists and follow messages carry batch-level scopes and round-trip; a peer without the feature is served as now |

## P2P behaviour (G15)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S6-16 | G15.1 Forwarding rules per kind (FW 4 to 8) | done (D276) | — | `TestCreditItemsAreTakenAndPassedOn` |
| S6-17 | G15.2 Requested data is never forwarded | done (D282, D284, D286, C17) | — | `step6d_test.go`, `c17_test.go` |
| S6-18 | G15.3 Previous before next (a batch before its pools, a credit entry before its pool entry, a target before its layers) | done (D316, R39): the plan below built. The worker notes the batches it took and has not announced; an item of one of their pools is held and passed on right after the run is announced; an item sent while a peer's background queue holds releases joins it behind them. `TestItemsArePassedOnPreviousBeforeNext` is strict now (release, credit entry, pool entry, layer; 10 runs), `TestRunOrderHoldsItemsUntilAnnounced`. Each half alone puts the test in order; without both it fails. Still by C8: an item that reaches the work loop while its batch's pools are being indexed is dropped and its sender sends it again (D303) | — | A test pushes a new batch with a pool entry and a layer and checks the order on the wire |
| S6-19 | G15.4 Pool entry arrival: fetch missing credit entries, check heads, recompute and switch | done (D278, D288) | — | `creditask_test.go` |
| S6-20 | G15.5 History catch-up: pool entries first, provisional layers, then credit entries, chain order, rebuild heads after a switch | done (D318, R40): a peer verified on connect is sent each pool's selected tip, and fetches the chain, credit entries and layers behind it with the asks it has (D288, D312); `TestAnEmptyNodeCatchesUpFourBatches` | none (S6-30 done) | An empty node catches up a series of 4 batches from one peer and ends on the same selected versions and pool tips |
| S6-21 | G15.6 Chasing per level: stated weights on credit entries, gaps inside pool entries, layers by arrival per level, provisional layers, an unknown previous starts a chase | done: Deferred entries chased (D296, C6); the regular check (D342, R52): each check weighs held pools of peers at `credit-items` 11 in rotation and chases, per peer and pool, a weight stated above this node's own until it catches up or the peer goes, the wait doubling to 64 checks, so no failed ask is final (C29) and a liar costs only paced asks; RED-199; the near fallback (`TestC29ARegularCheckOutlastsDroppedReplies`, `TestC29ALiarAlternatingLastsDoesNotBlockAnHonestPeer`); C30 (D343). R53 (D344): while versions of a batch number are rivals, the check weighs every pool of each version from that number on, held or followed or not, and chases a heavier one from its root, fetching it whole (C13.2, C3: `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected`, `TestContestedVersions`); C12.1 met in R46-R47 (`TestC121cAWalkAnswerOfADroppedVersionStartsAVersionsAsk`, the C12 tests). Done: Black found C13.2 and C3 met in R53 D (#713) | S6-10 | A rival heavier only through an unfollowed pool is selected (C13.2); a dropped version stated heavier is taken again (C12.1); a lie about weight is shown false and costs the liar; an unfollowed pool's weight is counted through the claim chase (C3) |
| S6-22 | G15.7 Seen list keyed by tid, entry hashes, layer hash and batch_id | decided (D276: the versions answer Known; no seen list of its own); Black confirmed (R27 D) | — | Black confirms |
| S6-23 | G15.8 Implied batches over the network | done (D304, R31): an implied answer, marked, is taken and not passed on; `TestImpliedBatchIsAskedForAndItsAnswerNotPassedOn` | — | An implied batch computed by one node is pushed and taken by another; its answers are not rewarded or passed on |
| S6-24 | G15.9 Waiting transactions for unseen batches are not forwarded | done (D308, R33): an item waiting on a batch another peer delivers is taken in again then, not only when resent | — | `TestWaitingItemOfAnUnseenBatchIsNotForwarded`; resent after a push-out: `TestC15ItemsOfNextBatchAskAndChargeNothing` |
| S6-30 | G15.5, G15.8 An implied series' item naming a pool of a batch the node lacks asks the sender for that batch | done (D304, R31): Unknown on the implied path, asked by batch-of and answered with the newest release; `TestImpliedBatchIsAskedForAndItsAnswerNotPassedOn`, `TestImpliedBatchOfAskIsAnswered` | — | A node behind on an implied series is pushed an item of the next batch's pool, asks for the batch, takes the answer, and takes the item sent again |

## Peers, discovery, categories and tracking (G16)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S6-25 | G16.1 Scopes in five fields in peer lists, archives, categories, slots and points; "follows a batch" askable | done (D323, R41): `follow` takes `batches` (each pool of a batch released); inside a node a batch stays its pools, so peer book, categories, slots, points and archives hold it as those pools; on the wire (hello scope list, direct discovery replies) a whole batch goes as one five-field scope, read back as the batch's pools known here; `TestANodeFollowsOneBatch`. Narrowing releases by batch scopes, or reading a scope list differently, needs `scope-lists` 2 (W-45, D320). White's review owed (R41 D) | S6-01 | A peer following one batch is ranked, slotted and listed for that batch only |
| S6-26 | G16.2 Matching full or partial coverage at the batch level; a pool follower still reads batch messages | done (D303 R31, D314 R39, D323 R41): a pool follower reads the series' releases (`TestAPoolFollowerTakesTheSeriesReleases`); a peer whose scope list names a batch gets that batch's pool items in full, one naming a pool of it in part (`TestScopeListsMatchPeersByBatch`); a batch scope in a discovery reply covers that batch's pools (`TestANodeFollowsOneBatch`) | S6-01 (the batch-level part) | A node following one pool takes its series' releases from a peer following the whole series |
| S6-27 | G16.3 Tracking item kinds (transaction, credit entry, pool entry, layer, batch) in flags, counters and first-delivery points | done (D302, R29): `poon tracking ADDR` shows items by kind and each invalid-item flag's kind; `TestTrackerCountsAndFlagsByKind` | — | Each kind shows in `poon peers` counters and flags |
| S6-28 | G16.4 Unlisted nodes may send batches | done (D299, R28): already true, shown by `TestAnUnlistedPeerMaySendABatch` | — | A release from an unlisted peer is taken and passed on |
| S6-29 | G16.5 Slots for batches; slot code assumes no pool-only scope | done (D327, R43): no series-level slots; a batch is its pools, each with its slots, filled from peers of the batch alone, which also send its series' batches; `TestANodeWithOnlyBatchPeersFillsItsSlots` | S6-25 | A node with only batch-level peers fills its slots |

## Whole step (Black, R27 D)

- **Order independence (with S6-20).** Two nodes given the same items
  through different peers and in different orders end on the same
  selected versions, pool tips and weights. This is the hard-fork check
  for step 6, and the step does not end without it. **Written in R53
  (D344):** `TestStep6OrderIndependence`, three nodes, three orders (as
  built, reversed, shuffled) of a rival batch version, two rival
  histories of one pool and a history of the rival's pool that makes it
  heavier.
- **Wire compatibility.** S6-01, S6-12, S6-13 and S6-15 change bytes on
  the wire. They are built behind a feature both peers state, so old
  peers are served as now. White is called into the Part D that reviews
  them. (The earlier "wire v2: build nothing unless asked" rule was
  removed by the owner in R39.)

## Open conditions carried

C3, C13.2 and C31 are met (Black, R53 D, #713); C12.1 met in R46 to R47.
C6, C19, C20 and C21 (D310, R35) are met. C12.3, C5, C7 and C9 are
holds, for Black to confirm as met or carry into step 7 at the
milestone check. See the latest Black reviews (CREDIT-ROUND-34D.md and
the R53 D review in #713).

## Final list (R54)

The list is **final** as of R54 Part A (D346): no item is open or
partly done. 28 items are done with their tests named in their rows, and
2 are decided (S6-02, whose last part moves to step 8 on Black's terms
above, and S6-22, settled by D276). The whole-step checks are met:
order independence (`TestStep6OrderIndependence`, D344) and wire
compatibility (every wire change behind a feature both peers state,
White in each Part D that reviewed one). What is left for the
milestone is Black's confirmation in R54 Part D, after Red's full sweep
in Part B leaves nothing in-round (Black's R53 D terms).

Carried to the backlog (`docs/backlog/source.md`), not step 6 items:
Black's R53 D notes on finding a heavier rival pool faster than a full
walk (striding peers, or a version-level "which pools are heavier"
ask) and a stronger order test (one node fed by two peers at once, with
layers). Black's two timing tests were made to hold under load in R54
(D346): `TestABatchScopeOfMillionsOfPoolsSplitsCheaply` and
`TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory`.

## Needs

The Needs column names what an item waits on: another item, or a feature
both peers state. An item whose needs are met
can be taken next; "none" means it can be taken now. S6-30 was the
blocking item for S6-20 and S6-23 (Rainbow R29); done in R31. S6-01,
which blocked the most (S6-12, S6-15, S6-25, S6-26), is done in R33.

## Next pair

Named at the end of each Part A (Rainbow R36-R37). After R38: **S6-18**
(with the plan on its row) and **S6-20** (ordered catch-up), both on one
ordered send path. R39 built S6-18; S6-20 carries over. After R39:
**S6-20** (an empty node catches up 4 batches from one peer) and
**S6-15** (discovery messages in the five-field scope, now that scope
lists exist). R40 built both. After R40: **S6-25** (following a batch,
and batch scopes in the peer book, categories and slots) and **S6-26**
(matching at the batch level), on the five-field forms that are now on
the wire. R41 built both. After R41: **S6-29** (slots for batches, now
that a batch can be followed) and **S6-02** (a batch as its own pushed
type, with types 11 and 14 retired from the credit-series path). R42 fixed C22, W-49 and W-50 (D325) and carries both: after
R42, still **S6-29** and **S6-02**. R43 built S6-29 and the batch type of S6-02 (D327,
D328). After R43: **S6-11** (batch replies carry pool ids) and **S6-13**
(chunking whole items, behind a feature both peers state). R44 built S6-11 (D329) and wrote the plan for the rest of
S6-02; S6-13 carries. After R44: **S6-13** and **S6-08** (extension in
three forms and step back, which step 3 of that plan waits on). R45 fixed Black's
C12.1 (D330) and folded Black's and White's notes into the plan; S6-13
and S6-08 carry, each needing a design pass of its own. After R45:
**S6-08** (extension forms and step back, over pool and credit entries)
and **S6-13** (chunks cut only between whole items). R46 built Black's
C12.1b trigger (D331); S6-08 and S6-13 carry again. After R46: **S6-08**
and **S6-13**. R47 met Black's C12.1c and C23 (D333) on Blue's D332;
S6-08 and S6-13 carry again. After R47: **S6-08** and **S6-13**. R48
met Black's C24 and fixed the slots test flake (D335); S6-08 and S6-13
carry. R48's look at S6-13: on the credit path each item already
travels as its own frame (types 15 to 18 and 84), so no chunk is cut
inside an item there, and the pool-wide path's `split` keeps items whole
(one larger than a chunk goes alone). What S6-13 has left is the size
bound: no series parameter bounds a pool entry or a credit entry below
`MaxFrame`, so a legal item over 16 MiB could not be sent on the credit
path at all. That needs a parts form for credit items (as D117's
`TypeLarge`/`TypePart` for the pool-wide path) behind a feature both
peers state, with the pool entry's credit entries sent after it. After
R48: **S6-13** first (Rainbow: pair a short condition with it), then
**S6-08**. R49 met Black's C24.1 and built S6-13 (D337): credit items
over `PartsOver` go as type 85 parts behind `credit-items` 9. After R49:
**S6-08** (extension forms and step back), with a short condition beside
it. R50 met Black's C27.2 and White's W-53 and W-54, put the parts limits
in node.json, and built S6-08 (D339). After R50: **S6-09** (top K and
weight check, which needs S6-08) and **S6-10** (stated entry weights).
R51 met Black's C28 and White's W-55 and built both (D340). After R51:
**S6-21** (chasing per level, which S6-10's stats now feed, with
Black's "near" fallback and C3, C12.1, C13.2) and **S6-02**'s rest
(retiring type 11 from the credit-series path; 14 and 19 wait on W-51).
R52 met Black's C29 (the regular check, RED-199) and White's W-56, fixed
the late-host flake (a slow peer's late answer is not a push) and built
S6-21's regular check and near fallback (D342). After R52: **S6-21**'s
rest (C3, C12.1, C13.2: weight through unfollowed pools and dropped
versions) and **S6-02**'s rest (type 11 with the pool-wide path).
R53 met C13.2 and C3, wrote the order-independence test, made Black's
two BLUE-087 timing tests hold under load (D344), and found that
retiring 11 waits on the credit-path builder (step 8). After R53: if
Black agrees S6-02's last part moves to step 8, nothing is left to build
in step 6; **R54** is its last round (Red's full sweep, Orange's low run,
Rainbow), with Black's backlog (the weigh rotation by range).
Black agreed in R53 D (#713); R54 marked the list final (D346). After
R54: step 6 ends at Black's confirmation; the next pair is named from
step 7's list. **Black confirmed step 6 in R54 D (#716, CREDIT-ROUND-54D)**;
step 7's list is [credit-series-step-7.md](credit-series-step-7.md) (R55, D347).

Step 6's last round is marked one round ahead (Rainbow R38-R42). It was
about R46; with S6-02's rest, S6-08, S6-09, S6-10, S6-13 and S6-21 still
to build at about two a round, it is now about **R49**. Rainbow's R43-R47
review: six items are left and S6-09 needs S6-08, so the earliest is R50;
the range is **R50 to R52**. After R51, with S6-21 and S6-02's rest
left (S6-21 the larger), it is **R52 to R53**. After R52, with the
same two items left, smaller now, it is **R53 to R54**; R52 is not the
last round. After R53 it is **R54**. That round brings Red's full sweep, Orange's low run and Rainbow.

## Count

30 items: 28 done, 2 decided (S6-02's last part moved to step 8, R54), 0 partly, 0 open. **Final.**
