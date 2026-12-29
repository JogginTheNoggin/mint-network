# RED-179: a peer can mark any rival it pushes as an answer, so the node never passes it on, and an honest push of it later is dropped as held

| Field | Value |
| --- | --- |
| Severity | Low. This is a delay, not a fork. Every node still takes the rival, weighs it the same way, and gets it from its other peers or on connect. But it brings back the stall C17 was meant to remove, now at the choice of the peer instead of by accident |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 73bac6e4 (BLUE-071) |
| Found | Credit-series Round 20 Part B, on `main` @ `d249d42` (D284, step 6e) |
| Area | `pkg/p2p/peer.go` (`dispatch`: `takeAnswerCredit(now, mark)`); `pkg/p2p/creditask.go` (`markAnswer`, `answersAsk`); `pkg/p2p/release.go` (`handleRelease`, `takeRivalOne`, the `rv.Known` case) |
| For Black | Not a rule. Forwarding is node policy. It touches C17.1's third bullet: "one of the answer releases already counted against the ask" |
| Tested | Yes, end to end. A throwaway test in `pkg/p2p` (built from `TestC17PushDuringAskIsAnnounced`) runs a real node with three raw peers |

## What is wrong

A type 19 release counts as an answer when `dispatch` lets it through on `answerCredit`. That credit is 64 releases for each batch-of or walk ask this node sends the peer, up to 256, for 30 s after the last one. Nothing checks that the marked release has anything to do with what was asked. Any rival release the peer marks within the credit is noted in `p.answers` by `markAnswer`. Then `answersAsk` returns true, and `takeRivalOne` takes the rival without a first delivery and without `Announce`.

That alone is no worse than a peer that never forwards. But the node now holds the rival. When an honest peer pushes the same release later, `TakeRival` reports it `Known`, and `takeRivalOne` returns without announcing it. So a peer this node has an ask open to can do this:

- it takes a fresh rival from anywhere;
- it sends it here first, as type 19;
- the node takes it and never passes it on, even when honest peers push it afterwards.

This node's other peers get the rival only from their own links, or when they reconnect. For peers that reach the network only through this node, that is the stall described in C17 ("a node may be the only path to some of its peers").

Asks to the peer are common. Black notes that during a busy catch-up a node may have asks open to its best peers most of the time. A peer can also bring an ask on itself by pushing a pool item of a pool this node doesn't hold, as the C17 test does. Each such ask tops the credit up again.

## How I checked it

The throwaway test was removed after the run (kept in Red's scratchpad). It used the setup of `TestC17PushDuringAskIsAnnounced`:

1. Peer `r` pushes a credit entry of a rival pool, and the node sends `r` a batch-of ask for it.
2. `r` sends `push`, an unrelated rival nobody asked for, as type 19. The node takes it (`hd.Has`), and peer `other` is not sent it within 2 s.
3. A third peer, `honest`, pushes the same release as type 14. Peer `other` is still not sent it within 3 s.

The test passed, so both steps withheld the rival. `TestC17PushDuringAskIsAnnounced` shows the same release, sent as type 14 in step 2, is announced at once.

## Suggested fix

These are suggestions only. Red does not build fixes.

1. **A push of a withheld rival from another peer is announced.** Keep the batch ids taken as answers and not announced, for up to 4 × `askTTL`. When another peer pushes one of them (type 14, the `rv.Known` case), announce it then, and drop it from the set. This also fixes the honest case: a rival this node walked back is passed on once someone pushes it. That follows FW 8, because the push is not requested data.
2. **Hold the mark to the asked chain (C17.1's second bullet).** Answers come oldest first, so the chain can only be checked once the asked batch arrives. Keep marked rivals unannounced until then. When the asked batch (the walk's id, or `BatchOf` of an asked pool id) is taken, follow its `Previous` links through the marked set: those rivals are answers. When the window closes, announce any marked rival not reached.
3. **Regression test:** with an ask open to `r`, an unrelated rival sent by `r` as type 19 is announced to `other` within the window, or at the latest once `honest` pushes it.

## Checked with no finding

- **The walk and batch-of matches.** `answersAsk` matches a walk ask by key, and a batch-of answer by `BatchOf` of each asked pool id. `BatchOf` is an index lookup under the lock, and there are at most 256 asked ids, so the cost per rival is small.
- **Type 19 without credit** is charged as a release (`budgetKind` uses `IsRelease`) and taken as a push. A peer at version 2 is sent type 14. A version 2 node ignores type 19 as an unknown type.
- **Leftover marks.** A counted mark whose release fails decode, or is of a series this node doesn't follow, is not used. A later type 19 past the credit can use it, but that gives the peer nothing beyond what this finding already gives. `expireLocked` clears marks once the window ends.
- **`answers` bounds.** At most 256 entries per peer, each removed after 4 × `askTTL`, and on leave. Filling it with releases of batches already held only makes later answers be announced, which costs traffic.
- **Pushes in the window** are still uncharged and are now rewarded (C17.2). Only valid new rivals earn a first delivery.

## Resolution

Fixed by BLUE-071 (D285). Suggestion 1 is built. `takeRivalOne` notes the batch id of each rival it takes as an answer, and does not announce, in `Host.withheld`, together with the peer it came from. The note is kept for 4 × `askTTL`, at most 4,096 ids, and swept by `askLoop`.

When another peer's push of a held rival reaches the `Known` case, and the push is not itself requested or marked as an answer, the node announces the rival once and drops the note. The sender of the answer pushing it again announces nothing.

Suggestion 2 (holding marks to the asked chain) is not built. The reason is in D285.

Tests (suggestion 3):

- `TestBlue071RivalTakenAsAnAnswerIsPassedOnWhenPushed`: built from `TestC17PushDuringAskIsAnnounced`. Both an unrelated rival that `r` marked as an answer and the true answer reach `other` once `honest` pushes them, and not when `r` pushes them again.
- `TestBlue071WithheldRivals`: covers the set's once-only rule, its window and its bound.
