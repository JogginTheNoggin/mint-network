# pkg/p2p

## Summary

The network side of a full node. A `Host` listens for peers, finds and
checks peers for each scope it follows, sorts them into **priority**,
**backup** and **candidate** peers by points, forwards every item the node
keeps, answers the credit path's asks, and **chases**
heavier stated weights without being misled by them. It records what each
peer does in a tracker (`pkg/tracking`) and acts on offences with flags,
timeouts and blocks. It follows the design's "Forwarding", "History Data",
"Peer Discovery and Management", "Address Registries", "Peer Categories
and Ranking", "Peer Tracking and Telemetry" and "Chasing Heavier Histories";
the byte forms are in [../protocol/wire.md](../protocol/wire.md). Every
item still goes through the node and its engine, so validity, selection
and switching are decided exactly as for local items.

## How it fits

```mermaid
sequenceDiagram
  participant P as Peer
  participant H as p2p.Host
  participant T as tracking.Tracker
  participant N as node.Node
  participant E as engine.Engine
  P->>H: credit or pool entry (pushed)
  H->>T: Budget (cheap checks)
  H->>H: inbox queue by P's category
  H->>N: the item, from peer
  N->>E: check, keep, weigh
  E-->>N: kept, forward, switch
  N-->>H: Event (observer, under the node lock)
  H->>T: FirstDelivery, or Offend when invalid
  H-->>Others: the item, to covering listed peers
  Note over H: stated weight above own → weigh and ask
```

## Files

| File | Holds |
| --- | --- |
| `host.go` | `Config`, `DefaultConfig`, `Host`, `New`, `Run`, `Connect`, `Peers`, dialling and the regular check |
| `peer.go` | the hello, a peer's read and write loops and bounded send queue, its standing per scope, dispatch with budgets, offences and their actions, and `ask` (one request and its chunks) |
| `inbox.go` | the queues by category and the worker that empties them; drops of a full queue are counted and logged at most once a minute (ORANGE-072 P3, D278) |
| `rank.go` | placing a newly verified peer, reviews, archiving inactive peers, choosing whom to ask |
| `forward.go` | `onKept` (forwarding; a transaction with no peer to go to is remembered as stranded) and pushed items |
| `releasechain.go` | the releases of an explicit batch chain (RED-153, D236): one past the next batch is held, at most `p2p.held_releases` per series (4 per batch number, 64 MiB), keeping the batches nearest the next; one worker per series takes them in order through `node.TakeReleaseContext`, writes node.json once per run (`node.SaveReleases`, RED-154) and passes them on; a release of another version of the chain, of a held batch number or built on a rival, goes to `node.TakeRival` (D266): one new and checking is rewarded and passed on, one held already is dropped, one waiting for its previous batch counts as a repeat, never an offence (RED-152). On connect a peer is sent the running chain's releases and then the rival versions held, each after the one it builds on. `sendPaced` sends a peer releases at 10 a second and never past half its send queue, on connect and when passing a run on. A release marked as an answer to this node's ask (type 19 within `answerCredit`), or the batch holding a pool id asked of its sender, is held as `asked`: taken with no first delivery and not passed on, and taken as requested if it goes to the batch versions (FW 8, D286) |
| `sendlater.go` | D289 (RED-181): what `sendRoomy` and `sendPaced` cannot send a peer at once waits in that peer's one queue, at most 4 MiB (`laterBytes`), drained in order by one goroutine (releases at `releasePace`), and dropped when the connection closes; while anything waits, new answers wait behind it |
| `credititems.go` | step 6a (D276): credit entries, pool entries and leveled layers (types 15 to 17, feature `credit-items`) pushed in a followed series go to `node.AddCreditEntry`, `AddPoolPage` and `AddLayer`, charged to the sender's revert budget; one taken (held and new) is a first delivery and is passed on to every other peer of the series listing the feature (`PassCreditItem`), and a switch of batch versions reloads the node; one known is nothing; one invalid in itself is an offence; one Unknown, Indexing, Missing, Deferred or not followed is dropped with no offence and nothing kept as seen (C8, C10, C11). Step 6b (D278, C15): an item that waits spends the sender's budget only once the sender was asked for what it waits on (`waiting`) more than 30 s ago; a requested entry is not a first delivery, never spends, and is not passed on (G15.2, FW 8, D282) |
| `askone.go` | step 6i (D292, ORANGE-079 P2): an entry ask live with one peer (`entryAsks`: sent within `askHandoff` 4 s, or within askTTL while that peer sent the entry asked for, `gotEntry`, and walks on below it, `linkBelow`, RED-183, D293) is noted, not sent, for another, unless the item is part of that other peer's own answer (`waitAsk`) (`deferred`, never charged); taking the entry takes every peer's waits on it (`takeOthersWaiting`); a deferred ask no longer live elsewhere is sent on the ask timer (`sendDeferred`), and a leaving peer's entry asks are handed on; step 6j (D294): held-back asks are sent every `handOnEvery` (125 ms) once their hedge passes, only while `deferredN` > 0, and `linkBelow` links only to an ask sent to the same peer, so a walk still streaming an answer is not handed on; one tick of the hand-on timer shares a `walkMemo`, so each chain of linked asks is walked once a tick, not once per ask held back on it (RED-184, D295) |
| `itemchase.go` | step 6k (D296, C6): a credit or pool entry Deferred (its roll cost over the sender's revert budget, its own form and work already checked) is kept (`itemChase`: `p2p.chase_items_mib` in all, a quarter a peer, pushing out the sender's oldest, then the oldest of the peer keeping the most) and handed to the work loop as an uncharged job from its sender (`job.free`, `takeCreditItemFree`) at `p2p.chase_items_per_second`, a tenth each 100 ms; taken, it is a push like any other (rewarded and passed on unless it answered an ask); one whose sender has gone is let go, and nothing is marked bad |
| `chasesteps.go` | RED-185 (D297): the chase's re-takes pay their rolls (selected entries reverted and applied) from one node-wide budget, `p2p.chase_steps_per_second` (`chaseSteps.spend`, a second at a time); one over what is left comes back Deferred and is kept again, and one larger than the whole budget passes in an empty second, so every entry is taken at any depth |
| `batchask.go` | S6-05 (D309, D310): batch asks (types 80 and 81) by number, newest, or every version of a number, paged while pages bring a version held; the first reply to an open ask is uncharged (D312); pages paced and retried (D313) |
| `releasechain.go`, `tipresend.go` (catch-up) | D517: the chain worker keeps the releases of a batch it took another release of (held below the next batch, or after the one taken for that batch: a rival a peer sends after its chain on connect), at most `lateRivals` (64) a run, and takes them as rivals once the run is written (`workChain`'s `late`). `handleRelease`: a release whose batch the worker took between the look at the newest and the check (`series.ErrOtherVersion`) is a rival of an explicit chain, never an offence. D518: when a layered search finishes (`finishSearch`) or a chase ends caught up (`creditCheck`, `ccStated`) with the pool heavier than when it started, the selected tip is pushed to the peers (`caughtUp`, through `PassCreditItem`), once per pool per raise (`tipsTold`, up to `maxTips` pools); a held pool entry pushed weighs its sender for the pool again `tipWeighAgain` (10 s) after the last (D510 was once per connection), so the re-sent tip is weighed |
| `versionscheck.go` (C47) | D496: the versions check, each weight-check round (`checkLoop`, after `creditCheck`): for each followed series with batch versions, every peer following it is asked for the versions of one batch number of which two or more are held (`Holder.Forked`), in rotation per peer (`nextForked`), through `askDropped` (one open per peer and batch number, under the ask pace); the reply's stated weights start the batch layers asks again (`statedHeavier`). A pace, never an end. It also pumps each peer's layers asks, so a stale one is found. D497: a batch layers ask that goes stale after `askTTL`, is refused (`layersAskLocked`) or finds the wants queue full (`maxLayerWants`) is asked again after a wait that doubles from `batchRetryFirst` (1 s) to `batchRetryMost` (16 `askTTL`) and stays there, while the version is held and the peer connected (`retryBatchLayers`, `peer.batchWait`); an answer starts the wait again (`batchLayersAnswered`). A batch layers ask sent sets a pump at `askTTL` + `askRetry`, so it is found stale with nothing else pumping. Asks only: nothing valid, weighed or selected changes |
| `batchlayerpass.go` (S9-26) | D487, D488: batch layers reach every node with no new message (a batch layer is never a pushed item: `wire.DecodeLeveled` refuses one). Every rival version taken has its batch layers asked of its sender, and with the first rival of a batch number (two held) those of the version held before too (`wantVersionLayers` in `takeRivalOne`; a version taken again on a stated weight keeps its own probation ask); a held version a versions reply states heavier than its own `From` has its batch layers asked (`statedHeavier` in `handleBatchReply`); a node that counts a batch layer (`node.ObserveBatchLayers`, from the RPC or a peer) pushes that version's release again after `batchLayerPushDelay` (1 s, once per burst, `onBatchLayer`); a push of a held version, when two or more versions of its batch number are held, asks the pusher for that batch's versions (`passHeld`, `askDropped`). In `layersask.go`, a batch layer already held on a version still held does not end the pages (`versionHeld`): a page of held ones only goes on while it starts within the layers counted here (`heldLayersPast`). Stated weights only start asks; selection reads none |
| `layersask.go` | S6-06, S6-07 (D312): layers asks (types 82 and 83); an entry asked for or chased asks its sender for the layers on each target it makes held, queued per peer, 16 open, paged while pages bring new layers; answered in the tally's arrival order |
| `batchscope.go` | S6-25, S6-26 (D323): `joinBatches` sends the pools that make up a whole batch as one five-field batch scope (hello scope list, direct discovery replies); `splitBatches` reads a peer's batch scope as that batch's pools known here |
| `batchscope.go` (split budget) | RED-192 (D324): `splitBatches` takes each scope it returns from the request's remaining scope budget, shared by every listed peer (`splitListed`, which first gives back the four-field copy the decode counted), and splits a batch named again in one list once |
| `batchscope.go` (pending set) | RED-193 (D326): `pendingOf` looks the split parts up in a set of the batch ids, so it is linear, and `peerFollows` works it out before taking `p.mu` |
| `catchup.go` | S6-20 (D318): `sendTips`, each pool's selected tip in every version held, sent to a peer a second (`tipDelay`) after it is verified, behind its batch's release and within its scope list, so the peer fetches the history behind it |
| `batchscope.go` (C22, W-49) | D325: `joinBatches` tells a whole batch by `PoolCount`, `splitBatches` pages with `PoolIDsAt` within the budget; an unknown batch in the replier's own list is kept as a stand-in part (`pendingBatch`, kept out of the book) and asked for by id (`askPending`, kind 4) |
| `catchup.go` (told pools) | D325: pools a pool entry of which (D327; any item before) is passed to a peer before its tips go out (`noteTold`) get no tip |
| `peer.go` (batch type) | S6-02 (D328): a peer listing `credit-items` 7 (`batch84`) is written every release as a batch push, type 84 (`wire.AsBatch` in `writeLoop`); `dispatch` takes 84 as the release type it stands for (`wire.FromBatch`) |
| `batchask.go` (pool numbers, stated weights) | S6-11 (D329): a batch-of answer to a peer at `credit-items` 8 names each pool asked by number (`poolRefsOf`, 84 mark 2); the asker keeps them (`notePoolRefs`, at most `maxPoolRefs`) and indexes each once the batch is held (`usePoolRefs`, `seriesver.IndexPoolAt`), in `takeRelease`, `takeRival` and for a batch held already; a versions reply states each version's weight (`weightedReply`, `Holder.Stated`), and the asker takes a page heaviest stated first (`byStated`) |
| `batchask.go` (C12.1, C12.1b, C12.1c) | D333: a walk's or a batch-of ask's answer that `TakeRival` answers `Dropped` starts the same versions ask as a push; only the release of a versions reply being taken (`peer.inVersions`, `versionsAnswer`) starts none. D331: a pushed release of a version a Prune dropped (`node.TakeRival` answers `Dropped`) asks that peer for the versions of its batch number (`askDropped`), one open or waiting per peer and batch number (`versionsWant`), paced by the ask pace and tried again while it has no room. D330: a release a versions reply states heavier than the heaviest held of its batch, whose version a Prune dropped, is taken again (`Holder.Undrop`), paced per peer (`retakeRoom`, 64 an `askTTL`), and its batch layers asked for (`wantBatchLayers` in layersask.go) |
| `retakeprobe.go` | RED-194 (D332): a version taken again on a stated weight is on probation (`retakeProbe`): not passed on, then weighed after `retakeWait`; given another wait while its weight here grows, else aged and pruned (`node.PruneRetaken`), so it stays only on the weight held; passed on if it is then the heaviest held of its batch. C23 (D333): judged alone (`Holder.PruneSome`, no new Prune count); while its batch layers ask to the stater is queued or open (`layersPending`) the wait doubles (up to 64 `retakeWait`) instead; if that ask went stale unanswered (`retakeProbe.answered` not set), it is judged and the stater's versions of the batch are asked again after a wait that doubles per such drop |
| `retakeprobe.go` (per stater) | RED-195 (D334): a stater whose layers ask went stale is held back from taking that version again for the growing wait, on every path (`holdBack`, checked in `room` from `handleBatchReply`); other staters are not; each stater holds at most `retakeProbePeer` (512) versions on probation |
| `retakeprobe.go` (per version, per range) | RED-196 and C25 (D336): the hold-back is kept per version and the stater's address range (`until[{bid, rng}]`), so a new node id does not skip it and other ranges are not held back; `roomOr` returns the wait left so the refused peer is asked again then (C24); other peers that state a version on probation heavier are noted (`other`) and asked for its batch layers when the stater brings none; the share is counted per range (`remoteRange`); a stater that leaves unanswered leaves the version held back for its range |
| `batchask.go` (C24) | D335: a dropped version a versions reply states heavier, refused only by this node's bounds (full probation slots, `retakeProbe.roomOr`, or the peer's retakes this window, `retakeRoom`), keeps its versions want and is asked for again (`versionsLater`, through `tryDropped`) after the window ends (`retakeLeft`) or one ask life (`retakeLater`); a stater held back after a stale layers ask (RED-195) is not. |
| `batchask.go` (C24.1) | D337: `doneVersions` keeps a versions want dated in the future, and `versionsLater` keeps a sooner one, so a later page of a reply cannot end a re-ask kept by an earlier page |
| `creditpart.go` (RED-197) | D338: each part but the last is charged to the sender's entry budget as it comes, the read waiting (`budgetPoll`) while it is spent; what pushed joins hold counts in `partJoins` against `Config.PartsPushed` (an address range at most `partsShare`, an eighth), a verified join past them taking its range's over-share slot (`partJoins.big`), the over-share joins reading in turns (`waitTurn`, `turnSlice`) and, at the reserve, the range holding the most disk let go first (`diskHog`, `partJoin.evict`), and an answer to an open ask (`partAnswers`) outside them; in memory, against `Config.PartsMemory`; only a verified peer or an answer spills to disk; `readLoop` sets a read deadline from `readBy` (not counting `partJoin.paused`) so an item below its rate ends its connection, and `cutJoin` halves the rate its next try needs (`paceFor`); a pushed item let go or cut notes its peer (`notePush`), and `recheckParts` reconnects and redials it once there is room (C26, C27); an answer let go leaves its ask open |
| `creditpart.go` (S6-13) | D337: to a peer at `credit-items` 9 (`peer.partPer`, `partsPer`), `writeLoop` writes a credit or pool entry over `PartsOver` as type 85 parts back to back (`wire.SplitCreditItem`); `readLoop` joins them (`joinPart`) and dispatches the item whole; a part out of place is malformed; past one frame's worth the parts go to a file in `partsDir` under `partsRoom` (`keepPart`), and an item the disk has no room for is let go without blame; the file is removed when the item is taken, let go or the peer leaves |
| `creditpart.go` (C27.2, W-53, W-54) | D339: at the reserve the join on disk with the lowest average rate goes first (`slowest`, `joinRate`: bytes taken over the time since its first part, less this node's own pauses; ties to the most disk); a part is charged with `Tracker.Charge` and its read waits while the budget is spent, with no offence; `writeLoop` leaves out, with one line a connection, a credit or pool entry too large for a frame for a peer below `credit-items` 9 (`frameLimit`); the parts limits come from node.json (`p2p.parts_pushed_mib`, `p2p.parts_memory_mib`, `p2p.parts_min_rate_kib`, policy.go) |
| `extension.go` (S6-08) | D339: `Extend` asks a peer at `credit-items` 10 for the pool entries of its selected history after this node's leading pool entry (the pool root: the full history), with this node's pool weight to beat (type 86); `handleExtensionAsk` answers from `creditpool.Series.Extension` (`poolhist.Pool.After`) with chain answers carrying the request id (64 pool entries, 4,096 items, 4 MiB at most) and the reply last (type 87); `handleExtensionReply` asks again from the last pool entry while the reply says more, and steps back to the anchor's previous after "heavier, not from this entry"; what an extension brings is requested data (`chainAnswer`, `extAnswer`), not dropped for the entry budget at dispatch (`extOpen`) |
| `layersearch.go` (RED-221) | D511: `searchLayers` runs the layered searches of D447 (a peer stated heavier on this node's tip) and D510 (the same tip at another weight, no weight to beat): from 64 pool entries before the tip, a segment at a time, each twice as far back and paging up to the one before (`pageOn`, `segmentDone`), until this node counts the stated weight or reaches the pool root; a segment that brings nothing never ends it. `searchMarks` keeps per (address range, series, pool, branch) the last search and this node's selected tip and weight as it left them; a skip needs that search finished, less than eight check intervals (`layerSearchFor`) ago, and the tip and weight unchanged: D510's branch then skips a clean search whatever is stated, the heavier branch one that did not back the stated weight, or reached it with no higher weight stated now (D521). A skip never refreshes a mark; one that did not finish leaves the next free. |
| `extension.go` (C28, W-55, S6-09) | D340: a page's first pool entry and its credit entries go whatever the caps (`add` forced) and `Last` names only a pool entry sent; the asker pages on only from a `Last` it holds (`extStopped`); an unknown variant is answered not held with no offence; `retryExtAsks` (from `askLoop`, each second) asks again an ask unanswered past `extTTL`, twice at most; a step back goes `back` pool entries (1, 2, 4…, never capped) |
| `extension.go` (D346) | A page whose reply names as `Last` the pool entry this answer brought, but which the inbox worker has not taken yet, waits for it up to `extTTL` (`extWait`, at most `maxExtAsks` a peer); `retryExtAsks` calls `pageWaiting` each second, which asks the page once the entry is held, else stops the paging as C28 does. A `Last` not brought stops at once. |
| `extension.go`, `creditask.go` (D347) | C32: a reply whose `Last` is not yet held keeps its ask open and the next page waits (`extWait`); `pageWaiting` asks it once `Last` is held and reaches the anchor within one page (`chainedFrom`, `extLimit`: limit 0 or above 64 is 64, D348), run as items from the peer are taken and each second. C33: credit asks noted for a walk (`walkNoted`, ORANGE-084 P1) carry their walk and section; `flushNoted`, each second from `resumeAll`, sends those whose walk has ended while an item waits on them. |
| `statedcache.go` (ORANGE-084 P2, D348) | `statedCache`: a stated form kept by body for `statedFor` (250 ms), at most `statedMax` (4,096) and `statedBytes` (16 MiB), none above `statedItemMax` (64 KiB); the oldest dropped first in O(1) on every insert (`statedCache.q`, `dropLocked`) and swept each second from `retryExtAsks` (RED-203) |
| `creditask.go` (C33.1, D349) | `expireLocked` leaves a credit ask noted for a walk (`walkNoted`) to `flushNoted`, which sends it (or lets it go) once its walk ends; from then it expires as any ask. Noted just after its walk's ask, it had expired in the same sweep with what waited on it. |
| `weightask.go` (S6-09, S6-10) | D340: `Weigh` asks a peer at `credit-items` 11 for its stated weight and top K (type 88); `handleWeightAsk` answers with `creditpool.Series.TopK` (`poolhist.Pool.TopK`), at most `p2p.top_k` tips, off by default (type 89); `handleWeightReply` extends when the stated weight is above this node's, asks by hash the listed tips heavier than its own (`waitOn`), ignores tips that contradict themselves (`tipsBad`), and `checkWeighed` weighs the tips listed before at the next reply (`statedShort`); `statedItem` writes each whole credit or pool entry to a peer at `entry-weights` 2 as type 90 with this node's stat (`peer.stats2`, `writeLoop`); `dispatch` unwraps it and, once the item passes its budget, `keepStatedItem` keeps the stat (carried in `job.stat`) once `takeCreditItemFree` took the item for a pool held, after the Total check, from a peer verified for the section, with the item's own hash (D341), the oldest first in O(1) (`peer.statQ`, `keepStatLocked`), `checkPoolStat` checks a pool entry's against its credit entries' (`statsBad`); `StatedEntryWeight` reads one (never counted, B1.7) |
| `creditcheck.go` (S6-21, C29) | D342: `creditCheck`, from `checkLoop` each check, weighs held pools of peers at `credit-items` 11 (at most 64 asks a round, pools and peers in rotation, `ccPeers` by node id) and keeps a chase per peer and pool stated above this node's weight (`ccStated`, at most 4,096): an extension from this node's leading pool entry when due, the wait doubling to 64 checks and reset by a page that brings what it names (`ccProgress`); it ends only when this node catches up or the peer goes. `ccNear` asks once more with a zero beat when a peer answers "not heavier" within a sixteenth of this node's weight. `extension.go`: a page naming a `Last` it did not bring stops paging (RED-199); `chainAnswer`: an extension's first pool entry must follow the anchor. `peer.go` `writeLoop`: an item its stat would take past one frame goes plain (W-56, `statedPlain`). `credititems.go`: an item under a request id of an ask dropped as another peer answered it (`peer.late`, `forgetLate`, `lateAnswer`) is a late answer, never charged or passed on (C18.1). D343: `extAsk.anchors` (shared by a paging) stops `More` to a `Last` asked from already, and `extAsk.fresh` (`peer.extFresh`, from `takeCreditItemFree`) lets only a page with a pool entry new here reset the wait (RED-200); `ccStated` keeps at most `ccMax/ccRangeShare` chases a range (`creditChecks.per`), evicting the one due last of the range holding the most when full (`ccEvictLocked`); `ccDue` takes due chases a peer at a time in turn; the weigh rotation lists each pool once (C30, RED-201). D509: a gain of the pool's computed weight between two of a chase's asks (`ccState.own`, by any item or layer, so a page of layers only too) resets its wait to one check |
| `creditcheck.go` (C13.2, C3) | D344: while a batch number is held in more than one version (`contestedVersions`), the rotation also weighs every pool of each version from that number on, held or followed or not (`Holder.PoolIDs`; D345: a cursor per version across rounds, `rivalCursors`, versions in turns, series by id, each pool of every peer in turn; followed pools at most half a round while there are rivals, `ccShares`; D594: the rival picks no more than the peers have room for once the followed asks are out, `weighRoom`, as the sweep since D446, so a pick that could not be asked is asked next instead of skipped for a lap); a chase of a pool held empty asks from the pool root (`chaseAnchor`). `creditpart.go`: the reserve compares joins on their recent rate (`rateMark`, `rateWindow`) and leaves a waiting join's own wait out (`slowest`, `joinRateLess`) |
| `discovery.go` (placing) | D335: `peerFollows` places a newly verified peer (`place`, then `setCategory`) under `Host.placeMu`, one peer at a time, so two peers verified at once cannot both take the last priority slot. |
| `order.go` | S6-18 (D316): items of a batch the release worker took and has not announced are held and passed on after the run's announcement; an item to a peer goes behind its background queue only while a release of its own batch waits there (`peer.laterBatches`, `waitsBehind`; RED-190, D317), else at once |
| `askpace.go` | W-43 (D313, D316): batch and layers asks to one peer go out at most `p2p.asks_per_minute` a minute and within the chase's request window (`paced`), each counted there |
| `itemchase.go` (turns) | RED-186 (D298): the chase takes the oldest of each sender keeping any, in turn (`itemChase.ring`, `take`), so one sender's full share gets no more tries than another's single entry; once a held roll (C19) is taken the next turn is the next sender's (`after`, `chaseTried`), so the next hold is another sender's |
| `creditask.go` | step 6b (D278): credit asks (type 18) for the batch of an unknown pool id or missing credit and pool entries, at most 256 per peer kept 2 minutes (`waitOn`), expired on a timer (`askLoop`, RED-177); items that wait on an ask are kept to be taken in again (`keepWaiting`), at most `p2p.Config.WaitBytes` a peer (4 MiB, ceiling 64 MiB) and `WaitBytesTotal` in all (64 MiB, ceiling 1 GiB), and dropped with their ask (D281); a disconnecting peer is marked gone under its lock, its waits and asks dropped, and a job still handled for it asks and keeps nothing (`leaveLocked`, D283); answers to a batch-of ask spend no entry budget (`takeAnswerCredit`) and are not repeats (`answering`); `handleCreditAsk` answers with releases back to the running chain, and entries by hash, paced. Step 6g (D288): an entry ask from a peer at `credit-items` version 4 is answered with the chain before each entry (`entryChains`, 64 messages, 1 MiB), sent as fast as the peer's send queue takes (`sendRoomy`); the asker takes the extras that name its open ask as their RequestID as requested data (`chainAnswer`, 64 an ask), and one that waits on an earlier entry of the same answer notes the ask without sending it (`chainSeen`, only for an entry kept waiting). Step 6h (D290, C18): an entry taken as requested is noted (`withheldItems`) and passed on once another peer pushes it (C18.1); an answered entry that finds the wait bounds full pushes out the oldest chain answer kept from that peer (`evictLocked`, by RequestID, counted in `wins`), whose ask goes on a stack (`redo`, at most `maxWaiting`), and if its own answer still does not fit, that ask goes on the stack too; once no chain answer is kept, the top of the stack is asked again (`resumeChains`, on each asked entry taken and on a 1 s timer after 2 s idle), an item waiting on an ask on the stack sends it at once, and, while the stack is non-empty or a push-out happened within 4×askTTL (C18.2), items waiting on the walk's own asks (on the stack, kept answers in `wins`, entries in `chainSeen`) are not charged, while items on other stale asks are (RED-182, D291); an ask goes on the stack as often as the walk needs, with no cap (BLUE-074's cap of 4 was dropped at merge, Black R23: it stopped walks at small wait bytes) |
| `creditask.go` (wait set) | RED-187 (D300): `peer.waitSet` counts the items waiting under each ask by type and bytes (`retookKey`), kept in step by `keepLocked`, `evictLocked` and `dropWaiting`, so `waitsOnLocked` (ORANGE-083) is a lookup, not a scan of every body kept |
| `creditcheck.go` (sweep) | C44 (D417): each round the regular check also weighs the followed pools of every held version, held or not, that it does not weigh otherwise, from a cursor over all their pools (`creditChecks.sweep`, the rival cursor's walk): at least `ccSweep` (16) asks, plus what the held and rival pools leave of `ccPerRound`. A pool past the connect tips (`maxTips`) or not noted at `maxUnplaced` is found heavier and fetched with no reconnect or new push |
| `unplaced.go` | C43 (D408, D409): a pushed credit or pool entry that waits on entries before it notes its pool (`noteUnplaced`, from `waiting`); `creditCheck` weighs each noted pool with its peers, held or not, and a peer stating it heavier starts the chase from the leading pool entry or the pool root (`chaseAnchor`), so a walk back that meets `maxAsked` goes on until the history is placed. A pool leaves when its noted entry is held or every weighing peer states it no heavier (`unplacedWeighed`); `maxUnplaced` (65,536) is a memory bound. While an extension paging with a peer is open, layers asks to it take at most half the asks window (`layersRoom`, D409) |
| `rivalwalk.go` | step 6c (D280, C16): a rival release that waits for its previous batch while an ask to its sender is fresh is kept (4,096 releases, 16 MiB a peer) and the sender asked for that batch by id (kind 4), walking the version back to a held batch; kept releases are taken after the one each names (`takeRival`); items waiting on a batch-of ask are not charged while a walk ask is fresh, or while a walk this node stopped at its own bounds keeps its releases (D282); releases taken as answers are not rewarded or announced (G15.2, D282); a release is an answer only when it is a batch a walk asked for or kept, the batch holding a pool id asked for, or marked as an answer (type 19) within the answers the asks allow (`peer.answersAsk`, `markAnswer`), and any other rival is a push, rewarded and announced, still not charged inside the window (C17, D284) |
| `withheld.go` | D285 (RED-179), D287 (RED-180): the batch ids of rival and running-chain releases taken as answers and not announced, kept 4×askTTL (at most 4,096); another peer's push of one, which is not an answer, announces it then, once |
| `stranded.go` | the stranded pending transactions a newly verified peer is sent: each to a peer once, kept until three peers (by address) had it or a peer it was not sent to pushes it back (`resendPending` in `discovery.go`, RED-145, D226, RED-148, D231); `resendPending` reads the payments held per credit (`Engine.CreditPendingAll`, D404; the pool-wide pending pool is no longer read, CO-12b, D617), and a peer it was not sent to pushing back one (the set's `mempool.ErrKnown`) forgets it as `engine.ErrSeen` does (S8-19, D413) |
| `discovery.go` | follow requests (asking, answering, relaying with return paths), peer lists and missing chunks, pings, dropped policies, the connection manager, broadcasts and registries |
| `discovery.go` (reply budgets) | RED-191 (D321): each request decodes its reply within a `wire.ReplyBudget` (`replyBudget`): no more peers than it asked for (none for the verify ask, a broadcast or a relayed reply), and at most `p2p.discovery_sections` scopes of listed peers kept, a peer past it left out |
| `admin.go` | the owner's controls: `TimeOut`, `Block`, `Unblock`, `DeletePeer`, `SetPeerTemplate`, `ClearPeer`, `TrackerReport`, `Tracked` |
| `outsidebatch.go` | outside batch sources (S7-09, D354): `LoadBatches` reads each registry's batch file and the issuer sites (`RegistryBatches`, `IssuerSites`) through `batchClient` (the public dialer for each location, no redirects, 30 s each) and takes each release through `node.AddReleaseContext`, as from a peer, then indexes and announces it (`Released`, `Announce`); 8 bad releases leave the rest of a file |
| `policy.go` | `FromPolicy`: settings from the node policy |
| `portmap.go` | the port mapping (D182): `portMapLoop` maps the listen port through `pkg/portmap`, `confirmSelf` dials the router's address and waits for this node's own listener to receive the dial's random token (D183), `advertised` is the address offered to peers, and `PortMap` is its status |

## Finding and ranking peers

1. After the hello, each side asks the other, with a direct follow request
   for each of its scopes, whether it follows it. A yes or partial
   yes verifies the connection for those policies. It is then **placed**
   (`peers.Slots.Place`): priority if a priority slot is free and its
   flags and the spread rules allow, else backup if a backup slot is free,
   else candidate. A peer returning from a timeout gets back what it held,
   but never more (and only backup with `StrictReturn`).
2. An **outbound** connection that is verified but finds no slot is closed
   and the address retried later. An **inbound** one stays as a candidate
   for what it was verified for. An inbound connection verified for
   nothing stays **unlisted** (a wallet or light node), within
   `UnlistedConns` (8; the least active goes first), is served, and never
   forwarded to.
3. A **review** (`Review`, every 10 minutes) archives priority and backup
   peers not heard from for 30 minutes, then applies `peers.Slots.Review`:
   flags bar priority, free slots fill by points, and a backup swaps with
   the lowest priority peer when its fair points (pings, round trips,
   first deliveries) beat it by the margin.
4. The connection manager (`Manage`, every 30 seconds) dials candidates
   while a policy has fewer listed peers than its slots, then the archive,
   then the unlisted addresses of an imported peer file, a few at a time
   (`peers.Book.PromoteImported`; not with `NoDialImported`, D157), then
   asks a peer for its peer list, broadcasts a follow request and
   loads the registries. Everything learned is a candidate; a blocked or
   timed-out address is never dialled or accepted.
5. Pings: every 2 minutes to priority peers, every 6 to backups; 3 missed
   in a row archive the peering. Candidates and unlisted nodes are not
   pinged.

## Handling what arrives

Every message passes cheap checks first, in `dispatch`: replies go to the
waiting request; everything else is counted against the sender's
**budget** for its kind (dropped and flagged when over), then queued by
the sender's best category. The **inbox** worker takes each round 8 from
the priority queue, 4 from backup, 2 from candidate and 1 from unlisted,
so busy unlisted senders cannot starve peers and nothing waits forever.
Each queue holds 1024 messages and 32 MiB of message bodies
(`QueueBytes`, `DefaultQueueBytes`); beyond either a new message is
dropped, except that an empty queue always takes one, so no message is
too large to be handled (RED-103, D191).

Accepted connections that have not finished their hello count against
`MaxInbound` too: while that many are still saying hello, a new one is
closed at once. Each reads its hello under `wire.MaxHelloFrame` (3 MiB),
and frames are read into memory as their bytes arrive (RED-100, D191).

An offence flags the sender's address (see [tracking.md](tracking.md)):
an invalid pushed entry or layer is a flag; a message that cannot be
decoded is a flag and closes the connection; a provably false branch is a
flag. When the flags reach the timeout or block limit, every connection
from that address closes and new ones are refused until it ends.

## Chasing

A stated weight is only a reason to ask: the node switches only on
weight it computed itself. On the credit path the chasing is spread over
the files above: the regular check weighs each held pool of each peer in
rotation and keeps a chase per peer and pool stated above this node's
weight (`creditcheck.go`, D342), paging the peer's pool entries with
extension asks (`extension.go`, D339, D340) and the layers on each target
with layers asks (`layersask.go`, D312), and searching back from the tip
for layers a peer counted (`layersearch.go`, D511). An item over the
sender's roll budget is kept and taken in again uncharged
(`itemchase.go`, D296), its rolls paid from `p2p.chase_steps_per_second`
(`chasesteps.go`, D297). An item sent in parts that waits for disk space
sets `DiskWaitSince`, which `/v1/chases`, `poon doctor` and the
`chases_waiting_disk` metric read (`partsdisk.go`, C49 term 6). No failed
ask is final, and nothing about a branch's length or depth ends a chase.

`poon chases` shows the disk wait of an item sent in parts.

## Rules it keeps

- A peer is a peer only for what this node verified itself; the hello,
  contacts, peer lists and registries are hints.
- Relay only broadcast follow requests, only as a follower, only to listed
  peers for the policy, below the hop limit; pass replies back as one
  message without peers.
- Forward only what the node kept, only to listed peers, never back to the
  sender, never requested data (FW 8).
- A stated weight only starts asks. Switching happens in the engine, on
  computed weight.
- Answer only for followed pools, within the asker's and this node's
  limits. A panic while
  handling one message closes that peer's connection, is logged with its
  stack, and is not counted against the peer; the node runs on.

## Concurrency

Lock order is node, then engine, then host, then peer. The tracker and
the chase queue have their own locks and call nothing back. Observers run
under the node lock, so `onKept` only queues messages; a peer's send
queue is bounded and a peer that falls behind is disconnected. The host
never calls the node while holding its own lock.

## Tests

`discovery_test.go` runs discovery over loopback TCP: relayed broadcasts,
relay and hop limits, peer lists feeding the connection manager,
registries, archiving its own address, pings ending a silent peering,
dropped policies, the answers to follow requests and pings, rate limits,
peer list chunks and follow replies with peers. `rank_test.go`: placing
peers in slots, closing an outbound peer with no slot, a review swapping
a backup with a priority peer by points, and blocked addresses refused
both ways. `step7whole_test.go` is step 7's whole-step test (D355) and
`step8whole_test.go` step 8's (D411, D412), with the checks later items
join (`step8Joins`: C43, C44, C46, S9-22, S9-28 and others), each at the
floors and at the ceilings. `s819_test.go` is S8-19's done test (two
nodes sync a series end to end, adopt a heavier rival from the pool root
and meet C18.2) and `s819_twins_test.go` its credit-path twins (D402).
`c43_test.go` and `c44_test.go` hold C43's and C44's catch-up tests.
`s904_test.go` (C5 and C7) and `s928_test.go` (S9-28) fetch a pruned
rival again with its layers on the credit path. `co02_test.go` checks
that every retired type is ignored like an unknown type.
`c50_test.go` (Black's C50): every bounded setting a bundle carries, at
its floor and at its ceiling, still lets a node reach a heavier credit
history (C50.1, RED-043), and a peer whose hello lists only the floors,
or lies, still has its heavier history taken (C50.2, D186 term 3).

## Release and features in the hello (D186)

`ownHello` fills the hello's `Release` from `node.RunningRelease()`
(empty when `Config.HideRelease`, from `p2p.announce_version: none`) and
`Features` from `wire.OwnFeatures`. `PeerInfo` shows what each peer
claimed as `release` and `claimed_features`; a peer's extensions are
not kept, since no tag is registered (D190). A bad release, features or
extensions list ends the connection with no lasting offence
(`wire.ErrBadExtras` in `misbehave`, D190). The release and extensions
are read for no decision. The features are read for two: which form or
ask a peer is sent (for example `entry-weights`), and the
feature floors: a peer whose hello lacks one of `wire.Floors` is refused
at the hello, with the log reason `peer below <feature> <version>:
upgrade`, no mark and no flag (D498, D515). Since every kept peer lists
the floor features and our own hello always does
(`TestCU11OwnHelloListsEveryFloorUnderEverySetting`), the node no longer
tests for them per peer (CU-11): frames always use the five-field
framing, direct discovery replies the five-field scope lists, our hello
always carries a scope list when it has one. `p.scoped` is still false for a peer that sends no
scope list or one over `wire.MaxScopeList`. No peer is ranked, scored or
chased differently for its hello, and a heavier history is taken
whatever the hello claims (`TestC50HeavierWhateverTheHelloClaims`).

## Port mapping (D182)

With `PortMap` set (off by default) and no `Advertise`, `Run` starts
`portMapLoop`. It runs these steps:

1. Ask the router for a mapping of the listen port.
2. Refuse an external address that is not public. The exception is
   `AllowLocalPeers`, which test networks use.
3. Dial the address and send a hello carrying a fresh random token.
   Only this node's own listener receiving that token confirms it; what
   the far end answers can only end the wait early with a failure, so an
   echo or a copied hello confirms nothing (D183). A stop ends the dial
   and the wait at once.
4. Offer the address from then on. `contact`, `isSelf`, `Listed` and the
   connection manager's skip list all read it through `advertised`.
5. Renew at half the granted lifetime or of `PortMapLease`, whichever is
   shorter (never sooner than 30 s), confirming again if the address
   changes. A lifetime of 30 s or less is refused: the mapping would lapse
   before the renewal (D183).
6. On a failure or a stop, stop offering the address and remove the
   mapping (with a fresh 3 s context, since the run's own has ended).

`pkg/portmap` leaves nothing behind when a request fails: UPnP asks for
the external address before it adds the mapping, a PCP mapping with an
address the node cannot use is removed, and a request whose answer was
not read (a cancel, or a UPnP connection that failed) gets a short
removal of its own. A PCP lifetime of 0 means no mapping (D183).

Failures wait one minute, doubling to 30. Peers never decide what is
advertised: a peer's report of the node's address is not used at all.
Inbound connections through the mapping meet the same caps as any other.

## Extending

Keep new behaviour out of the engine: the engine stays
transport-independent. A new offence goes in `pkg/tracking` and is raised
here through `Offend` and `act`; a new chase step goes in `runChase`,
keeping the order from cheap to costly.

## The pool index

The host indexes every pool it follows by pool id, since the wire names a
pool only by its id. A series of `engine.ListAll` (65,536) pools or more
followed whole is the exception: it is announced as one series section,
and its pools are indexed as they come into use. That means the pools in
use on the credit path at start (`engine.PoolsInUse`: a pool entry, a
credit entry or a pending transaction held, RED-236, D624), and a pool an
item is kept in, also by a chase. A pushed transaction or entry for
a pool not yet indexed is found by its first credit serial, checked
against the section's pool id. Other messages for such a pool are not
answered until it is in use. That is lack of information, never a
different rule. The sorted list of pools is built once and again only
when a pool is added (RED-049, D154).

A stated weight is only the sender's claim, so a branch offered in a
pool that is not indexed does not index it. The pool's record is held in
`chasing` for the chase alone, and `sweepChasing` drops it at the next
check once the chase queue holds no group for the pool. A chase that
keeps something indexes the pool then (`onKept`). This limits no history
and no follow: a pool offered again gets its record again (RED-057,
D156).

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Config` | Config holds the p2p settings, all node policy. |
| `Host` | Host runs the p2p side of one node. |
| `OutsideResult` | OutsideResult says what one LoadBatches did. |
| `PeerInfo` | PeerInfo describes a connected peer. |
| `PortMapStatus` | PortMapStatus is what poon status shows of the port mapping (D182). |
| `PortMapper` | PortMapper makes and removes port mappings (portmap.Client is one). |
| `Standing` | Standing is a peer's category and points for one scope. |
