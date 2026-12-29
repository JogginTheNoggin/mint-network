# RED-180: a peer can mark the next running-chain batch as an answer, so the node never passes it on, and honest pushes of it are dropped as held

| Field | Value |
| --- | --- |
| Severity | Low to medium. This is RED-179 again, now on the running chain, where D285's fix does not reach. It is a delay, not a fork: every node still takes the batch and weighs it the same way. But the running chain's new batches are how a series grows, and a node can be the only path to some of its peers |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 854b3ffc (BLUE-072) |
| Found | Credit-series Round 21 Part B, on `main` @ `d0d25f8` (D286, step 6f) |
| Area | `pkg/p2p/release.go` (`handleRelease`: `marked`, the `s.Holds(r)` case); `pkg/p2p/releasechain.go` (`heldCand.asked`, `workChain`, `announceRun`); `pkg/p2p/withheld.go` (rivals only) |
| For Black | Not a rule. Forwarding is node policy. Same ground as C17 and RED-179 |
| Tested | Yes, end to end. A throwaway test in `pkg/p2p` (built from `TestRunningChainAnswerIsNotPassedOn`) runs a real node with three raw peers |

## What is wrong

With D286, a type 19 release that takes a mark (`p.takeMark`, within `answerCredit`) goes into the chain buffer as `asked`. Once `workChain` takes it on the running chain, it is not rewarded, and `announceRun` leaves it out. Nothing checks that the release has anything to do with what was asked. Any running-chain release the peer marks within its credit is treated as requested.

RED-179's fix (D285, `withheldSet`) remembers rivals taken as answers, so that another peer's honest push announces them. It covers only rivals: `takeRivalOne` adds to it, and only its `rv.Known` case reads it. A running-chain release taken as asked is never added. When an honest peer pushes the same release later, `handleRelease` reaches `s.Holds(r)` and returns at once ("nothing to take, and not a repeat"). The release is never passed on.

The same holds while the marked release is still in the chain buffer. An honest copy offered meanwhile is "taken by another call" and dropped, with no reward and no announce.

So a peer this node has an ask open to can do this:

- it takes the series' next batch from the network as soon as it appears;
- it sends it here first, as type 19;
- the node takes it and never passes it on, even when honest peers push it afterwards.

The ask can be any batch-of or walk ask. Asks are common in catch-up, and a peer can bring one on itself by pushing a pool item of a pool this node doesn't hold, as `TestRunningChainAnswerIsNotPassedOn` does. Each ask gives 64 marks, up to 256, for 30 s.

## How I checked it

The throwaway test was removed after the run (kept in Red's scratchpad). It used the setup of `TestRunningChainAnswerIsNotPassedOn`: node `a` holds batches 1 to 4, and the full chain has 6.

1. Peer `r` pushes a credit entry of batch 5's pool, and `a` sends `r` a batch-of ask.
2. `r` sends batch 5 as a plain type 14 push, and `a` takes it.
3. `r` sends batch 6, which nobody asked for, as type 19. `a` takes it (`hd.Has`), and peer `other` is not sent it within 2 s.
4. Peer `honest` pushes batch 6 as type 14. `other` is still not sent it within 3 s.

The test passed. The same test with batch 6 sent as type 14 in step 3 is `TestRunningChainAnswerIsNotPassedOn`'s last step, which announces it.

## Suggested fix

These are suggestions only. Red does not build fixes.

1. **Withhold running-chain answers the way rivals are withheld.** When `workChain` takes a candidate with `asked` set, add its batch id to `h.withheld` with the sender. In `handleRelease`'s `s.Holds(r)` case, and for a candidate dropped as "taken by another call", call `h.withheld.pushed(bid, p.id, now)` for an unmarked release. When it reports true, pass the release on (`Released`/`announceRun` for that one release).
2. **Better, hold the mark to the asked chain (C17.1's second bullet, as RED-179 suggestion 2).** A batch-of answer to a node behind on its running chain is the batch holding the asked pool id, and the batches between it and the node's tip. The node knows its tip, so a marked release past the asked batch's serial, or of a batch not on the path to it, is a push. For a walk ask, only the asked id and the releases a walk kept are answers.
3. **Regression test:** with an ask open to `r`, a running-chain release that `r` marks but that was not asked for is announced to `other`, or at the latest once `honest` pushes it.

## Checked with no finding

- **Lookup by pools (ORANGE-076 P2).** `answersAsk` reads up to `PoolCount` pool ids only when that is no more than the open batch-of asks (at most 256), and falls back to `BatchOf` when not all are indexed. `PoolCount` is read from a release already taken.
- **The mark through the chain buffer.** `takeMark` uses a counted mark once, before the release is offered, so a release parked by `ErrBatchWaiting` keeps its mark, and one that turns out to be a rival goes to `takeRival` as requested. A mark is not left behind by a release this node already holds.
- **Unmarked answers from version 2 peers** are matched by `answersAsk` after `workChain` takes them, so only the batch holding an asked pool id is withheld. That needs a real ask, so it gives a peer nothing beyond this finding.
- **D285 (RED-179's fix).** The withheld set is bounded at 4,096, expires after 4 × `askTTL`, and passes a rival on when another peer pushes it.
- **Implied series** are left out by D286 and still reward and pass on their answers, as the decision says.

## Resolution

Fixed by BLUE-072 (D287). Suggestion 1 is built:

- `workChain` notes each release it takes as asked in `Host.withheld`, together with its sender.
- In the `Holds` case, `handleRelease` announces the release once when another peer pushes it unmarked.
- For the case Red describes as "taken by another call", where the honest copy arrives while the marked one waits in the chain buffer: `chainQueue.offer` turns the held marked copy into the pushing peer's push. It is then rewarded and passed on when its turn comes.

Suggestion 2 (holding marks to the asked chain) is not built, for D285's reasons.

Test (suggestion 3): `TestBlue072RunningChainAnswerIsPassedOnWhenPushed`, built from `TestRunningChainAnswerIsNotPassedOn`. It checks three cases:

- a batch marked by `r` that nobody asked for reaches `other` when `honest` pushes it, and not when `r` pushes it again;
- the true answer reaches `other` when `honest` pushes it;
- a marked batch waiting for its previous batch reaches `other` once `honest` pushed it meanwhile.
