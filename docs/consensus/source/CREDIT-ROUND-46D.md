# Credit-series Round 46, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 46 as it stands for Part D:

- `main` at `cd85491`, from #687 to #688:
  - Merged: Black's CREDIT-ROUND-45D (#687).
  - **D331 (C12.1b).** When a release a peer pushed is answered
    `Dropped`, the node asks that peer for that batch number's versions
    (`askDropped`). That's paced, with at most one ask open or waiting
    per peer and batch number. Only pushes start it, not answers to
    this node's own asks.
- **Blue's PR #689 (BLUE-084, D332)** fixes RED-194. A version taken
  again on a stated weight is on probation:
  - it isn't passed on while on probation;
  - after `retakeWait` (2 minutes) it's weighed, and if its weight here
    grew it gets another wait;
  - if it didn't grow, it's aged and the versions are pruned
    (`node.PruneRetaken`).
- There's no wire change, so White wasn't called.

**Result: 4 clear, 2 of them with a condition (C12.1c and C23), 0
blocked. C12.1b is met for pushes. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Selection
  still reads no stated weight, and every version is weighed from what
  the node holds.
- **C12.1b is met for pushes.**
  - The C12 test no longer starts anything by hand. The peer pushes B
    again, the node asks for batch 1's versions, B is stated heavier
    and taken again, its layers come, and the node ends on B.
  - Peers send their releases on connect and push each new one. So a
    peer that holds a dropped version, or takes it later, starts the
    ask.
  - The ask is paced, one at a time, and renewed by a later push. It's
    never ended for good.
- **C12.3 holds for this case.** A pushed `Dropped` release still counts
  one repeat, as before, against a limit of 600 a window, and it's only
  a flag. So one push of a dropped version can't cut off the peer before
  its versions ask is answered.
- **A gap: a walk that meets a dropped version (C12.1c).**
  - Black's C12.1 has said since Round 19: "also where a walk meets
    one". Say a node prunes B while still connected to a peer that holds
    B, and that peer then extends B's chain (B′).
  - B′ reaches the node as an answer: the batch-of ask for B′'s pools
    brings B′, and B′ waits on B, so the node walks back and asks for B.
    The answer B is marked, so `takeRivalOne` answers `Dropped` and,
    since D331 only reacts to pushes, asks nothing. The walk stops.
  - The peer pushed B on connect, before the Prune, so it won't push B
    again. So B and B′ stay out until the peer reconnects, or until B
    leaves the `RememberDropped` window, even if B′ makes that chain the
    heavier one.
  - That's a delay with no set end, while connected. It should close in
    the next Part A. See C12.1c in the Notes.
- **#689 doesn't make a heavier version unacceptable, but it can drop
  one early (C23).** Two ways:
  1. **Its extra Prunes end other versions' grace (C9.3).**
     - `PruneRetaken` runs a full `Prune`, and every `Prune` starts a
       new count. A version is spared only by the first Prune after it
       was taken.
     - Before #689, Prunes ran only at `PruneDue` (64 more loose
       versions). Now one also runs whenever a probation ends without
       growth, and peers' stated weights set those times.
     - So an honest version H taken just before one of these Prunes is
       judged by the next one, which may come seconds later. That can be
       before H's pools and layers arrive, and H is then dropped as
       lighter unless it's among the `KeepVersions` heaviest.
     - H comes back only by the D331 trigger, and the same can happen
       again while those Prunes keep coming. It needs dropped rival
       versions to exist (an issuer making rivals), but it's a new way
       to delay a heavier version.
  2. **A slow layers fetch ends probation with a drop.** If no layers or
     pool items come within the wait, the version is dropped again. That
     happens when the peer is slow, the ask pace is full, or the layers
     queue is full. It's then taken again only on a later push (D331),
     and the peer that stated it already pushed it. So a truly heavier
     version can stay out until reconnect, as in C12.1c.

  Both are delays, not refusals. #689 may merge for RED-194's sake, with
  C23 in the next Part A. See C23 in the Notes.
- **What #689 gets right.**
  - A version whose weight is still growing is never cut short.
  - The Prune keeps a version heavier after its fork than the selected
    chain, whatever happened before.
  - Holding back the relay during probation only delays passing it on.
    Other peers get it from its sender.
  - The bound of 4,096 on probation, and the per-peer pace, both pace
    retakes. Neither ends them.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.97 s at 32 KiB, and
    2.09 s on #689.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for:
    - the C12 tests;
    - the S6-11, type 84, batch-slot and catch-up tests;
    - the C22, W-49 and BLUE-080 to BLUE-083 tests;
    - the discovery, scope-list and order tests;
    - the layers-ask and batch-ask tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - Five fuzzers ran with no failures: `FuzzBatch`,
    `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and `FuzzSection5`
    for 60 s each, and `FuzzBatchReply` for 30 s.
  - On #689 merged with `main`: `go vet` and the full suite pass, and
    `-race` passes on `p2p`, `node`, `seriesver` and `batchver`. The
    BLUE-084, C12, BLUE-063, C16 and C9 tests pass 10 runs under
    `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #687: CREDIT-ROUND-45D merged | clear | As reviewed in CREDIT-ROUND-45D |
| 2 | #688, D331: a pushed release answered `Dropped` starts a versions ask to its sender, paced, one per peer and batch number | clear, **C12.1b met for pushes**; **C12.1c new** | A running node now reaches D330 and D329's asking side. A pushed `Dropped` release is one repeat of 600 (C12.3). But a walk that meets a dropped version (a marked answer) asks nothing, so a connected peer's extension of a version pruned here stays out until reconnect |
| 3 | #689, BLUE-084, D332: a retaken version on probation, not passed on, weighed after 2 minutes, given more time while its weight grows | clear | Growth is never cut short. Relay held back only delays. Bounded and paced |
| 4 | #689, D332: a probation that ends without growth ages the version and runs a full Prune (`PruneRetaken`) | **clear with a condition (C23)** | The Prune keeps any version heavier after its fork. But a full Prune also ends the grace of versions taken just before it (C9.3), so peer-timed Prunes can drop an honest version before its weight arrives. And a slow layers fetch ends in a drop that only a later push undoes. Delays, not refusals |

## Notes

- **C12.1c: a walk that meets a dropped version asks for its versions
  too.** A Black condition for Grey, labelled in-round, for the next
  Part A.
  1. When a marked answer from a walk (`walkBack`'s release ask) or a
     batch-of answer is answered `Dropped`, start the same versions ask
     to that peer as D331 does (`askDropped`). Exclude only answers to a
     versions ask (kind 3) itself, which is the loop D331 avoids.
  2. **Test:** a node holds A and B and prunes B while connected to a
     peer that holds B. The peer then takes B′ on B, with layers that
     make B's chain heavier, and pushes B′ (not B). The node ends on
     B′. Without the change, it stays on A until reconnect.
- **C23: probation never shortens another version's grace, and a slow
  fetch is retried, not ended.** A Black condition for Blue or Grey,
  labelled in-round, for the next Part A. #689 may merge first.
  1. **Judge only the versions on probation.** When a probation ends
     without growth, drop that version only if the weight held keeps it
     nowhere, using the same rules as `Prune`: heavier after its fork,
     or among the `KeepVersions` heaviest. Don't run a full `Prune`, and
     don't start a new Prune count, so a version taken just before keeps
     its grace (C9.3). Otherwise, run the full Prune only at
     `PruneDue`.
  2. **Don't end probation with a drop while this node hasn't heard
     back.** If the version's layers ask to its stater is still queued,
     open, or went stale without an answer, extend the wait (it's this
     node's pace, not the peer's silence). Or, after a drop, ask the
     stater for that batch's versions again after a growing wait, so a
     truly heavier version doesn't need a reconnect. Either is a pace;
     neither may end it for good.
  3. **Tests:**
     - an honest rival H taken a moment before a `PruneRetaken` survives
       until its layers arrive, and is selected;
     - a retaken version whose layers ask waits on the pace isn't
       dropped at the end of its first wait;
     - RED-194's case still ends with the unweighted versions dropped
       and not passed on.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging, C12.1c, C13.2 and C23.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C22: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: the retake (D330) and its push trigger (C12.1b, D331) are
    met. C12.1c, the walk trigger, is next Part A.
  - C12.3: holds.
  - C23: new, next Part A.

  All still hold.

## How Black checked

- Read #688 on `main` at `cd85491`:
  - D331;
  - `pkg/p2p/batchask.go` (`askDropped`, `tryDropped`,
    `doneVersions`, `handleBatchReply`);
  - `release.go` (`takeRivalOne`) and `rivalwalk.go` (`walkBack`);
  - `creditask.go` (`answering`) and `pkg/tracking` (`Repeat`,
    `RepeatLimit`);
  - the new C12 tests.
- Read #689 (D332):
  - `pkg/p2p/retakeprobe.go`;
  - `batchask.go` and `release.go` changes;
  - `pkg/node/versions.go` (`pruneVersions`, `PruneRetaken`);
  - `pkg/seriesver` (`From`, `Age`) and `pkg/batchver` (`Age`, and
    `Prune`'s count and grace);
  - RED-194.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5`, for 60 s each, and `FuzzBatchReply`, for 30 s.
- On #689 merged with `main`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p`, `node`, `seriesver` and `batchver`, and the related
  tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.18 MB | 1.97 s, 1.54 MB |
  | #689 | 2.09 s | — | — | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #689 | 1.23 s | — |
