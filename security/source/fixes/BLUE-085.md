# BLUE-085: what one stater can hold on probation is bounded

| Field | Value |
| --- | --- |
| Fixes | RED-195 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `f10d5a0` (Credit series round 47 Part A) |
| Code | `243b843` |
| Decisions | D334 |
| Review | No consensus change. No depth limit. C12.1 and C23 kept: only a stater that left its own layers ask stale is held back, for a growing wait; a queued (unsent) ask still counts as slow. |

## Summary

- **`retakeProbe.until` / `holdBack`.** When `weighRetakes` judges a version whose layers ask the stater left stale, it keeps that stater's growing wait (`retakeWait << n`) for that version, as well as scheduling the re-ask as before.
- **`retakeProbe.room(bid, from, now)`**, called from `handleBatchReply`, refuses the retake in three cases:
  - while that stater's wait for `bid` runs;
  - when the stater already holds `retakeProbePeer` (512) versions;
  - when the node-wide cap (4,096) is reached.
- **`retakeProbe.drop`** keeps the per-stater counts straight.
- **Not built:** suggestion 2, because a queued ask stays slow under C23; and suggestion 4 (see D334).

## Tests

- `TestBlue085WhatOneStaterHoldsOnProbationIsBounded` (`pkg/p2p/blue085_internal_test.go`):
  - the share, and a freed slot coming back to its stater;
  - the wait binding one stater and not another, and ending;
  - the waits bounded at `retakeProbeMax`.
- `TestBlue085AHeldBackStaterCannotRetakeButAnotherPeerCan` (`pkg/p2p/blue085_test.go`): a held-back stater's push starts a versions ask, but its stated weight takes nothing; a second peer's stated weight takes the version again.
- `TestBlue085AStaterThatLeftItsLayersAskStaleIsHeldBack`: a silent stater's layers ask goes stale, and the version is dropped with that stater held back. About 30 s; skipped with `-short`.

Each of these reverts makes a test fail:

- no per-stater cap;
- no wait check;
- no `holdBack` on a stale drop;
- `room` not given the stater.
