# BLUE-086: the retake hold-back is per version and address range, other staters' layers are asked, and the share is per range

| Field | Value |
| --- | --- |
| Fixes | RED-196 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `f04b5ba` (Credit series round 48 Part A) |
| Code | `3b47900`, `c433061` (C25), `58efac1` (C25.1) |
| Decisions | D336 |
| Review | No consensus change. No depth limit. C12.1, C23, C24 kept: every refusal by the hold-back or the share is asked again later. C25 and C25.1 (Black early read and review): every stater during probation is asked again after it is judged; the hold-back is per version and range, and a stale, gone or slow stater's probation asks the layers of another peer that stated the version heavier before judging. |

## Summary

- **`retakeProbe.until`** is keyed by version and the stater's address range (`backKey{bid, rng}`): `holdBack(bid, rng, now, d)`. `roomOr(bid, rng, now)` returns `(ok, held, left)`.
- **`handleBatchReply`:**
  - a held-back refusal sets `later` to the wait left, so `versionsLater` asks the peer again then (C24);
  - a reply stating a version heavier while it is on probation under another stater notes this peer (`retakeProbe.other`, at most 4, one per address range, none in the stater's range) (C25);
  - every such reply, noted or not, sets `later` to the time until the probation is judged (at least `askRetry`), so `versionsLater` asks that peer again after the judgement: a drop leaves it a later ask that takes the version back (C25.1, Black's R48 review).
- **`weighRetakes`:**
  - at a look where the stater brought no weight (slow, stale or gone), it asks one untried connected other stater for the batch layers (`wantBatchLayers`) and gives one more wait (C25);
  - a version judged after its stater left with no layers reply is held back for that range (`gone`).
- **`retakeProbe.per`** counts by `remoteRange(p)`. The range is stored on the probe and passed to `probeRetake`.
- **Not changed:** `retakeRoom` per connection (see D336).

## Tests

- `TestBlue086ALiarFirstCannotKeepAHeavierVersionOut`:
  - a liar and an honest peer, in different loopback ranges, both state B heavier;
  - the liar's reply comes first and takes B, and the liar never sends layers;
  - the node asks the honest peer for B's layers and ends on B, with no new push.
- `TestBlue086AnHonestStaterNotNotedIsAskedAgainAfterTheDrop` (C25.1): four liars in four ranges state B heavier during L's probation and fill the noted staters; H states it after them. L answers its layers ask with none and B is dropped. H is asked again, its reply takes B back, it sends the layers, and the node ends on B with no new push.
- `TestBlue086OtherStatersAreOnePerRangeAndAllAskedAgain`: others are noted one per range, none in the stater's range, at most 4; every stater is told the time left (at least `askRetry`).
- `TestBlue086AHeldBackVersionWaitsForEveryStaterAndIsAskedAgain`: a version held back for 3 s; a push and stated weight from the held range do not take it during the wait; the node asks again after the wait, with no new push, and takes it.
- `TestBlue086AStaterThatLeftLeavesTheVersionHeldBack`: the stater retakes and disconnects; once judged, the version is dropped and held back.
- `TestBlue085WhatOneStaterHoldsOnProbationIsBounded` (rewritten):
  - new node ids from one range hold one share;
  - the held range is refused with the wait left reported, and another range is not refused;
  - the waits stay bounded.
- `TestBlue085AHeldBackStaterCannotRetakeButAnotherPeerCan` is removed (the unit test covers another range).

Each of these reverts makes a test fail:

- no note of other staters;
- no re-ask of a stater that states it during probation (C25.1);
- others not kept one per range;
- no layers ask to another stater;
- the hold-back by version alone;
- no re-ask after a hold-back refusal;
- no hold-back for a gone stater;
- the share by node id.
