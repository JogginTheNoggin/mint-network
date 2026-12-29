# BLUE-074: a stalled walk exempts only its own asks, and an answer that leads nowhere is asked again at most four times

| Field | Value |
| --- | --- |
| Fixes | RED-182 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `7bb9068` (Credit series round 23 Part C) |
| Code | `812cd068` |
| Decisions | D291 (the re-ask cap, suggestion 4, was dropped at merge in Round 24 Part A: Black R23 found it stopped an honest walk at small wait bytes, a depth limit; see the D291 amendment) |
| Review | No consensus change. It only changes what a node charges a peer and how often it asks again. C18.2 is kept: no depth limit is added. |

## Summary

- **Only the walk's asks go free (suggestion 2).** While a walk of entries is held up by this node's bounds (`stalledLocked`), `waitOn` skips the charge for an item on a stale ask only if that ask is part of the walk (`walkAskLocked`: on `redo`, in `wins`, or in `chainSeen`). Before, every kind 2 and 3 ask was exempt. An item on any other stale ask, or one dropped unasked at `maxAsked` while such an ask is open, is charged (C15.2).
- **Re-asks are bounded (suggestion 4).** `redoKindLocked` puts one ask on `redo` at most `redoTries` (4) times with nothing of its answer taken in between. Past that it does nothing: the answer is dropped (C8) and the stall is not renewed. `takeCreditItem` calls `tookAnswer` when an entry asked for, or an extra naming the ask, is taken, which starts the count again. The counts are bounded at `redoMax`, expire after 4×askTTL and are cleared on leave.
- **Not built:** suggestion 1 (push out the peer's own pushed items first), because it would drop the entry a walk fetches for; suggestion 3 (refuse orphan answers), because the lowest entry of an honest deep answer is an orphan too. See D291.

## Tests

`TestBlue074APeerCannotStallItselfOutOfTheBudget` (`pkg/p2p/blue074_internal_test.go`) follows Red's steps:

- 8 pushed orphans fill the wait bytes on stale asks;
- the answer to `x` is an orphan, which puts `x` on `redo` and stalls the walk;
- an item on a stale unrelated ask is then charged, while items on asks in `chainSeen` and in `wins` are not;
- answered the same way again and again, `x` goes on `redo` 4 times in all, and after that the stall is not renewed;
- once part of an answer to `x` is taken, it can go on `redo` again.

`TestC18LongChainPastTheWaitBoundsIsTaken` still passes, even with `redoTries` at 1.

Each of these reverts makes the test fail:

- the old exemption of every ask;
- no `redoTries` check;
- no reset in `tookAnswer`;
- no `wins` exemption;
- no `chainSeen` exemption.
