# RED-197: any connection, even unverified, can push type 85 parts that fill the disk to its reserve, uncharged and unblamed

| Field | Value |
| --- | --- |
| Severity | Medium. No fork. But any connection that lists credit-items 9, before it is verified for anything, can make the node write until its disk is down to the reserve: `max(PartsReserve, 2 % of the disk)`. Nothing is charged to any budget, and the peer is never blamed. That reserve is the same one requested large entries need (RED-022), so while it is used up the node's own fetches of large entries stall ("waiting for disk space") |
| Label (triage) | **In-round** (proposed). This round's new path (S6-13, D337). Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 56a79a4, 64f0a4a, 4b19e10 (BLUE-087) |
| Found | Credit-series Round 49 Part B, on `main` @ `aaf88e9` (#697, S6-13 / D337) |
| Area | `pkg/p2p/peer.go` (`readLoop` joins parts **before** `dispatch`), `pkg/p2p/creditpart.go` (`joinPart`, `keepPart`, `letPartGo`), `pkg/p2p/chase.go` (`partsRoom`) |
| For Black | No consensus rule is touched. The item, once whole, is checked as before |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What is wrong

`readLoop` sends every type 85 frame to `joinPart` before `dispatch`. So the parts of an item pass none of the checks `dispatch` makes: no per-type budget, no request limiter, no category, and no check that the peer is verified. `partPer` is set at the handshake from the hellos alone.

A part's `Total` may be anything (no cap, by D117). The node keeps up to `joinInMemory` (about 16 MiB) in memory, then writes the rest to a file in `PartsDir`, for as long as `partsRoom` allows, which is down to the reserve. After that, the item is let go with no blame ("the disk is this node's own"). Its later parts are still read and checked, and the connection stays open.

So the cheapest attack is a part stream with `Total = 2^62`:

- it is never finished, so it is never dispatched, never charged, and never judged invalid;
- its file lives as long as the connection;
- every connection does the same in parallel, with up to 8 unlisted inbound connections (RED-137's slots) plus any verified ones.

Even a peer that stops just short of `joinInMemory` holds that many bytes in memory for as long as it stays connected. The buffer grows by `append`, so its capacity can reach twice that.

## Measured

A node with `PartsDir` in a temp folder, and raw peers that follow nothing (never verified, silent) and list credit-items 9. Each peer sends pool-entry parts of 4 MiB with `Total = 2^62`.

| Peers | Sent each | Result |
| --- | --- | --- |
| 4 unverified | 96 MiB | **384 MiB in 4 parts files after 3.1 s**; all 4 still connected; nothing charged; no misbehaviour logged |
| 8 unverified | 12 MiB (under `joinInMemory`) | node heap **+96 MiB**, held while connected; all 8 still connected |

On a 100 GB disk, the files can take up to 98 GB, at whatever rate the links carry, and stay there while the connections do. Requested large entries meanwhile hit `errPartsSpace` and wait.

## Suggested fix (Red does not implement)

1. **Charge each part as it arrives**, against the peer's entry budget by bytes (or the request limiter), the way a whole frame of that type would be. An item then costs its sender in proportion to its size, as D117 intends ("the sender pays for every byte it claims by sending it").
2. **Take parts only from a peer verified for the part's section**, the way pushed credit items are handled. An unlisted connection's type 85 is refused, or at least never spilled to disk.
3. **Bound the parts spilled from pushes**, separately from the reserve requested fetches use, with a settable total and per-peer bytes that have floors (for example, the largest legal item a series' parameters allow, or a setting). Then pushes can never starve the node's own fetches.
4. **Close a connection whose item was let go**, or blame it once the disk is short because of its parts, rather than reading on forever. And give an item a deadline to complete (bytes per second over its total), so a stalled join does not hold memory or a file.

A regression test could send the stream above from an unverified peer and expect it closed or charged, with no file left in `PartsDir`.

## Checked and not found

- **Interleaving.** Any other message before the last part, or a part that names another kind, total, section, request id or batch, or that does not start where the last ended, is refused and the peer is closed. The file is removed (`p.join.close`) on refusal and when the read loop ends.
- **Half-sent items on the sending side.** `writeLoop` writes all of an item's parts in one go, with a write deadline for each. A failure closes the connection, so a cut only ever falls between whole items on a live link.
- **A part from a peer without credit-items 9** (`partPer == 0`) is refused.
- `DecodeCreditPart` rejects a part with no data, a kind other than 15 or 16, and data reaching past `Total`. Overflow is checked with `n > Total - Offset`.
- **C24.1:** a later page leaves a kept re-ask in place. The re-ask stays paced and ends with the connection.

## Resolution

Fixed by BLUE-087 (D338), with all four suggestions, and Black's conditions C26 (early read), C27 and C27.1 (review):

1. **Each part but the last is charged** to its sender's entry budget as it comes, and the whole item as before. Over the budget the read waits for room (back-pressure); the item is not let go.
2. **Only a peer verified for the item's section (or answering this node's open ask) puts parts on disk.** An unverified peer's item past memory is let go.
3. **Pushed parts have their own bounds:** `PartsPushed` for what pushed joins hold (0: 1 GiB, at least 64 MiB), an address range at most an eighth, and `PartsMemory` for what joins hold in memory (0: 256 MiB, at least 16 MiB). A verified join past them takes its address range's over-share slot, bounded then only by the disk's reserve; the over-share joins of different ranges read in turns, and at the reserve the range holding the most disk is let go first. So none is refused for its size, and no liar's endless item holds the others out. Answers to open asks are outside these bounds.
4. **An item slower than `PartsMinRate`** (0: 16 KiB/s, held to 1 KiB/s..1 MiB/s) after a 30 s grace, not counting this node's own pauses, ends its connection. Each cut halves the rate the item's next try needs and doubles the grace, so a slow honest sender finishes.

**Also (C26, C27):** a pushed item from a verified peer let go for want of room, or cut for its rate, has that peer reconnected (and redialed, at its contact if it was inbound) once there is room, so its catch-up sends the tips again. An answer let go leaves its ask open, to time out and be asked again.

No size cap on an item (D117), and no consensus change.

Tests:

- `TestBlue087AnUnverifiedPeersPartsNeverGoToDisk`
- `TestBlue087AnItemPastTheShareAndTheBudgetIsTaken`
- `TestBlue087ATricklingLiarCannotHoldOutAnHonestItem`
- `TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst`
- `TestBlue087AHalfRateSenderFinishesOnItsNextTry`
- `TestBlue087AStalledItemEndsItsConnection`
- `TestBlue087APushedItemLetGoForRoomIsSentAgain`
- `TestBlue087AnswersAreOutsideThePushBoundsAndOneJoinPerRangeIsOverShare`
