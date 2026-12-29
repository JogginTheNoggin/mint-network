# BLUE-076: one tick of the hand-on timer walks each chain once

| Field | Value |
| --- | --- |
| Fixes | RED-184 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `d4df221` (Credit series round 25 Part C) |
| Code | `397f4a34` |
| Decisions | D295 |
| Review | No consensus change. What is covered is decided exactly as before; only the cost of working it out changes. C18.2 is kept. |

## Summary

- **Per-tick memo (suggestion 1).** `handOn` makes one `walkMemo` and passes it through `sendDeferredMemo` to `coveredMemo`. `walkFreshLocked` notes every ask on the way down a walk with the latest send time at or below it, and a later walk in the tick stops at the first noted ask. A tick then follows about one link per ask held.
- **Freshness.** Each note keeps its own ask's send time, so an ask sent anew within the tick is walked again. Deeper changes show from the next tick (125 ms).
- **Unchanged outside the timer.** `coveredBy` and `sendDeferred` keep their signatures and walk with no memo.
- `Host.walkSteps` counts the links followed, for the test.
- **Not built:** suggestions 2–4 (see D295).
- **ORANGE-081 (#612):** a memo kept until `entryAsks` changes, in the same function. This one is per tick, so churn elsewhere can't clear it mid-tick. Orange has the merge notes; its stall cover fits after the walk check.

## Tests

`TestBlue076TheHandOnTimerWalksEachChainOnce` (`pkg/p2p/blue076_internal_test.go`): one peer holds two 250-deep walks, the second broken half way, and 24 peers each hold back an ask on every entry, 12,000 in all. Under `-race`:

- one tick follows under 25,000 links (about 485 seen; 930,477 without the memo);
- it decides each ask as a walk from scratch does: covered asks stay held back, and each uncovered ask goes to exactly one peer;
- an ask re-sent within the tick is walked again.

Each of these reverts makes the test fail:

- no memo;
- no send-time check on a note;
- not taking the latest time below;
- not reading a noted ask's time.

Also seen while testing, and not this PR's: `TestALateHostLeavesASlowPeerForAQuickerOne` fails about 3 in 8 runs under `-race` on `main` itself, at 1.75–1.85 MB against its 1.6 MB bound. Orange and Grey have been told.
