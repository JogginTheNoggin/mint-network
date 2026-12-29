# BLUE-087: items in parts are charged as they come, bounded apart from fetches with one large join per range taking turns, on disk only from a verified peer, with a minimum rate that halves per cut

| Field | Value |
| --- | --- |
| Fixes | RED-197 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `aaf88e9` (Credit series round 49 Part A) |
| Code | `56a79a4`, `64f0a4a` (C27), `4b19e10` (C27.1) |
| Decisions | D338 |
| Review | No consensus change. No size cap on an item (D117). C26 (Black early read): an answer let go leaves its ask open; a pushed item let go for room has its peer reconnected for its tips; joins bounded in time, rate and memory. C27 (Black review): the bounds limit how many large joins run at once, not item size; answers are outside the push bounds; over budget the read waits; each rate cut halves the rate needed; an inbound pusher is redialed at its contact. C27.1 (Black review): one over-share join per range, read in turns; at the reserve the range holding the most disk is let go first. |

## Summary

- **`joinPart`** charges each part but the last to the sender's entry budget (`tr.Budget`, `act`) as it comes. While the budget is spent, the read waits (`budgetPoll`), the last part too, and the wait counts in `partJoin.paused`, not against the sender's rate.
- **`partJoins`** (`Host.joins`) counts what joins hold: pushed joins' bytes in `all` against `Config.PartsPushed` and per address range against `partsShare` (an eighth, at least two joins in memory); all joins' memory in `mem` against `Config.PartsMemory`. A verified pushed join past `all` or its share takes its range's over-share slot (`partJoins.big`) if it is free, and is then bounded only by `partsRoom`; another from that range is let go meanwhile (`errPartsBound`).
- **`waitTurn`** (C27.1 (a)): over-share joins of different ranges read in turns of `turnSlice` (2 s, at most `maxTurnWait`/N): one not on its turn waits before its next part is kept, the wait in `paused`; a waiter takes the turn once the holder's slice is over, and a holder past its slice with others waiting passes it.
- **`keepPart` at the reserve** (C27.1 (b)): the join with the most disk in the range holding the most (`diskHog`, from `partJoins.disk` and `files`) is told to let go (`partJoin.evict`, `errPartsEvicted`, acted on at its next part or in `waitTurn`), and this join waits for the room (up to `evictWait`); only if it is that join is it let go. A join answering an open entry ask (`peer.partAnswers`) is never counted against the push bounds.
- **`keepPart`**: past memory (or the memory bound), only a verified peer's join or an answer goes to a file; others are let go (`errPartsUnverified`). Disk time counts in `paused`.
- **`readLoop`** sets a read deadline from `readBy` (start, `paused`, the join's grace and rate) while a join is open. A timeout calls `cutJoin`: the item's key (`cutKey`: kind, total, the sender's host range) gets a cut, so `paceFor` gives its next try half the rate and twice the grace (at most `maxRateCuts`).
- **`notePush`** notes the peer of a pushed item (no request id) from a verified peer that is let go or cut, with its address (`p.addr` if outbound, else its contact). `recheckParts`, every `partsRecheck` and when the slot frees, once the disk has a frame above its reserve, `PartsPushed` a frame's room (or a share's) and the slot is free, closes a still-open connection (`errPartsAgain`, no offence) and dials the address, so the catch-up sends the tips again. An answer let go is not noted: its ask is never marked answered, so it times out and is asked again.
- **Config:** `PartsPushed` (0: 1 GiB, floor 64 MiB), `PartsMemory` (0: 256 MiB, floor 16 MiB), `PartsMinRate` (0: 16 KiB/s, held to 1 KiB/s..1 MiB/s).

## Tests

- `TestBlue087AnUnverifiedPeersPartsNeverGoToDisk`: an endless item from a peer that follows nothing leaves no file and is given back; a verified peer's goes to disk.
- `TestBlue087AnItemPastTheShareAndTheBudgetIsTaken` (C27 (a)): a verified honest peer pushes a legal item about four times its share, and past `PartsPushed`, at once on an entry budget of 3 a second: it is taken with no let-go, after the budget's waits.
- `TestBlue087ATricklingLiarCannotHoldOutAnHonestItem` (C27.1): a verified liar trickles an endless item just above `PartsMinRate` and holds its range's turn; an honest peer from another range pushes an item about four times the share, and it is taken while the liar still sends.
- `TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst` (C27.1): a liar has filled the disk near its reserve and trickles on; an honest item from another range needs the rest: the liar's join is let go and the honest item is taken.
- `TestBlue087AHalfRateSenderFinishesOnItsNextTry` (C27 (b)): a legal item over its share at half `PartsMinRate` is cut once; sent again from the same address at the same rate, it is taken.
- `TestBlue087AStalledItemEndsItsConnection`: one part, then nothing: the connection ends and the join is given back.
- `TestBlue087APushedItemLetGoForRoomIsSentAgain`: with the disk full, a pushed credit entry and one with a request id are let go; once there is room the pusher is disconnected for its tips and the other is not; the item sent again on a new connection is taken.
- `TestBlue087AnswersAreOutsideThePushBoundsAndOneJoinPerRangeIsOverShare` (unit): an answer past `PartsPushed` is taken; an unverified join past its share is refused; one verified over-share join per range, of any size, another range's too; the most disk goes first; the slot freed, the range's next takes it; a part answers only an open ask of its kind.

Each of these reverts makes a test fail:

- no back-pressure on the budget;
- no halving of the rate per cut;
- answers counted against the push bounds;
- no over-share slot;
- any number of over-share joins from one range;
- one over-share slot for the whole node;
- no turns;
- no let-go of the range holding the most disk;
- every peer counted as verified;
- no read deadline;
- no note of a pushed item let go;
- answers noted as pushed items.
