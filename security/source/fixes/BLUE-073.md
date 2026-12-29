# BLUE-073: answers waiting for a slow reader are bounded, and a chain answer must follow the chain

| Field | Value |
| --- | --- |
| Fixes | RED-181 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `9c8013f` (Credit series round 22 Part C) |
| Code | `ab089fea` |
| Decisions | D289 |
| Review | No consensus change. It only changes what a node sends a peer, when, and how it charges entries sent as answers. |

## Summary

- **One queue per peer (suggestion 1).** `sendRoomy` and `sendPaced` send what fits below half the peer's send queue, as before. The rest now goes to `sendLater` (`pkg/p2p/sendlater.go`): the peer's one queue, at most `laterBytes` (4 MiB) of message bodies, drained in order by one goroutine (`drainLater`), releases at `releasePace`. What does not fit is dropped; the asker asks again (C8). The queue is dropped when the connection closes.
- **Order.** While anything waits (`waitingLater`), new messages queue behind it even when the send queue has room.
- **Chain answers (also noted).** `chainAnswer` takes an entry of the asked kind as requested only if its `Previous` is the entry taken before it for that ask (`peer.extraLast`). The first is free; a pool ask's credit entries stay allowed; anything else is a push and charged. `extraLast` is cleared with its ask and on leave.
- **Not built:** suggestion 2 (refuse answers while one waits) and suggestion 3 (close a slow reader). See D289.

## Tests

`pkg/p2p/blue073_internal_test.go`:

- `TestBlue073AnswersToASlowReaderAreBounded`: 600 answers of 1 MiB to a peer whose queue stays half full hold at most `laterBytes` and start at most one goroutine (suggestion 4). Once the peer reads, what waits goes in order with a paced run behind it, and the sender ends. With one message waiting and room in the queue, new answers and releases wait behind it. When the peer goes, what waits is dropped.
- `TestBlue073ChainAnswerFollowsTheChain`: entries that follow the chain are taken, one off it is not, the chain then goes on; a pool ask's credit entries are taken, a pool entry off the chain is not; the bound of `askReleases` holds; `unask` clears the chain.

Each of these reverts makes a test fail:

- no byte bound in `sendLater`;
- no `waitingLater` check in `sendRoomy`, or in `sendPaced`;
- `drainLater` not dropping the queue when the peer goes;
- no `Previous` check in `chainAnswer`.
