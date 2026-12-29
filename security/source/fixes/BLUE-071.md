# BLUE-071: a rival taken as an answer is passed on when another peer pushes it

| Field | Value |
| --- | --- |
| Fixes | RED-179 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `d249d42` (Credit series round 20 Part C) |
| Code | `73bac6e4` |
| Decisions | D285 |
| Review | No consensus change. Only which releases a node passes on, and when, changes. |

## Summary

- **Remembered.** A rival release taken as an answer, and so not announced, has its batch id noted in `Host.withheld` with the peer it came from. Notes last 4 × `askTTL`, up to 4,096 ids, and `askLoop` sweeps them (`withheld.go`).
- **Passed on when pushed.** A held rival is announced once when another peer pushes it in the `Known` case, as long as the push is not itself requested or marked as an answer. The sender of the answer pushing it again announces nothing. This also passes on rivals the node walked back, once anyone pushes them.
- **Not built:** holding marks to the asked chain. The reason is in D285.

## Tests

- `TestBlue071RivalTakenAsAnAnswerIsPassedOnWhenPushed` (`pkg/p2p/blue071_test.go`), built from `TestC17PushDuringAskIsAnnounced`:
  - `r` marks an unrelated rival as an answer. It is taken and not passed on.
  - `r` pushes it again. Still not passed on.
  - `honest` pushes it. It is passed on to `other`.
  - The true answer is taken unannounced, and passed on when `honest` pushes it.
- `TestBlue071WithheldRivals` (`pkg/p2p/blue071_internal_test.go`): the set passes a rival on at most once, never at its own sender's push, never after the window, and holds at most `withheldMax`.

Five reverts were tried, and four of them make a test fail:

- not noting the rival;
- not checking which peer it came from;
- no window;
- no bound.

The fifth guard, that a push of the held rival marked as an answer by another peer announces nothing, is not reached by these tests. Setting it up needs a second open ask from another peer.

`TestC17PushDuringAskIsAnnounced` failed once in the full race run of this round. The `verified` helper returns as soon as any peer is verified, so the second raw peer was not yet listed for announcements when the push was passed on. That test and the new one now wait with `verifiedN` until the node lists all of their raw peers as verified.
