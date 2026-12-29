# BLUE-070: a peer gone keeps nothing waiting

| Field | Value |
| --- | --- |
| Fixes | RED-178 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `a611a24` (Credit series round 19 Part C) |
| Code | `be89485a` |
| Decisions | D283 |
| Review | No consensus change. It only changes what a node keeps in memory for a peer. |

## Summary

- **Marked gone on disconnect.** The disconnect path calls `leaveLocked` under `p.mu`. It sets `gone`, drops every waiting item and gives its bytes back, and clears the peer's asks and walk.
- **A peer gone keeps nothing.** `keepLocked`, `waitOn` and `walkBack` check `gone` under the same lock. A job still being handled when the peer closed keeps no item and opens no ask, so no bytes are counted that nothing would give back.
- **Not built:** dropping the waits only after the last job finishes, and recomputing the total in `askLoop`. The reasons are in D283.

## Tests

`pkg/p2p/blue070_internal_test.go` has one test, `TestBlue070JobsAfterADisconnectKeepNothing`. For each of 20 peers it keeps an item, then runs the disconnect path, then sends a 4 MiB orphan job after it. At each step it checks:

- the disconnect leaves no ask and no bytes;
- the late job opens no ask and keeps nothing.

At the end the total is 0, and an honest peer still keeps its item.

Five reverts were checked, and each makes the test fail:

- no `gone` check in `keepLocked`;
- no `gone` check in `waitOn`;
- not clearing the asks on disconnect;
- not dropping the waits on disconnect;
- not setting `gone`.

The race detector also caught a data race in a test, `TestProbeNeverFlagsAMultiChunkSender` (`blue014_test.go`). The test read the honest sender's recorded offsets while the sender's goroutine could still be writing them. It now waits for that goroutine to stop before it reads them.
