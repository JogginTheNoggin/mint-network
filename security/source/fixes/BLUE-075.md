# BLUE-075: an entry ask is held only while its peer walks the chain below it, and the peer walking the chain is asked on

| Field | Value |
| --- | --- |
| Fixes | RED-183 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `f3b6ca7` (Credit series round 24 Part C) |
| Code | `00749c19`, `fd8a0d83` |
| Decisions | D293 |
| Review | No consensus change. It only changes which peer a node asks for an entry, and when. C18.2 is kept: no depth limit and no cap on asking again. |

## Summary

- **Held by walking it (suggestion 1).** `coveredBy` holds an entry ask back from other peers for `askHandoff` from when it was sent. Past that, and never past askTTL, it holds it only while the asked peer walks the chain below it. That means the peer sent the entry asked for (`entryAsk.got`, from `gotEntry` in `takeCreditItem`), and the ask that entry or its answer made of the same peer (`entryAsk.below`, from `linkBelow` in `waitAsk`) is live in the same way, down to one sent within `askHandoff`. `peer.answeredAt`, which any requested entry from any ask refreshed, is removed.
- **The peer walking the chain is asked on (suggestion 3).** When an item that is part of a peer's answer to an ask waits on an older entry, `waiting` calls `waitAsk` with that ask. That peer is asked even if another peer covers the ask, and it becomes the ask's holder, linked below the ask it answered. Pushes still defer as in D292.
- **Not built:** suggestion 2 as a separate step, because `sendDeferred` already sends the deferred asks once the ask is no longer covered, and the first ask stays open.
- **ORANGE-080 (#606):** it prototypes a hedge in the same `coveredBy`. In a trial merge, the walk check uses `h.hedge()` for `askHandoff` and keeps Orange's slow-peer check in front. Orange's `TestALateHostLeavesASlowPeerForAQuickerOne` and `TestALateHostLeavesAFrozenPeerForAnother` pass there. The frozen-peer test is what showed that "sent the entry" alone, held until askTTL, was not enough. Under the hedge, the timings in this PR's tests become `hedge`. Orange has been told.

## Tests

- `TestBlue075AnAskIsHeldOnlyByAnsweringIt` (internal):
  - `M` asked first for `x` answers another ask and sends extras naming `x` every second, never `x`, and `H` is asked for `x` at `askHandoff`;
  - `M` sends `y` and walks on below it, so `H` is not asked for `y`; once the walk below `y` is no longer `M`'s, or `M` stops, `H` is asked;
  - `H`'s answer waiting on `z`, which `M` was asked for first, asks `H` at once, while `H`'s push on another entry defers.
- `TestBlue075AnEntrySentKeepsItsAsk` (raw peers on a real host): `r` walks a chain down with `a`, sending each entry 2 s after its ask, so the walk takes over 12 s; `c`, deferred, is never asked, and `a` takes the chain.
- `TestStep6iAnEntryIsAskedOfOnePeerAtATime` is moved to the new rule.

Each of these reverts makes a test fail:

- holding the ask until askTTL once the entry is sent;
- following the walk without the entry sent;
- no link below;
- following a link to another peer's ask;
- `gotEntry` marking another peer's ask;
- deferring an answer's own ask;
- no `gotEntry` call in `takeCreditItem`.
