# BLUE-063: rivals are new only once

| Field | Value |
| --- | --- |
| Fixes | RED-169 (medium) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `3b09c3a` (Credit series round 12 Part C) |
| Code | `86eaaef2` |
| Decisions | D268 |
| Review | No consensus change. `Dropped` only delays: `AddRelease` takes a dropped version again, as the chase will for one stated heavier (4d-3b-2), and `Prune` never drops a heavier version. |

## Summary

- **Builds on #534.** The first commit takes #534's `pkg/node` files unchanged (ORANGE-068 P1: `versions.json` written in batches), so the two PRs merge cleanly in either order.
- **Pruning by count.** `TakeRival` prunes only when `seriesver.Holder.PruneDue()` is true. That happens once `Config.PruneAfter` versions (default 64, range 1 to 4,096) have been taken off the selected chain since the last `Prune`.
- **Dropped set.** `Prune` remembers the last `Config.RememberDropped` batch ids it dropped (default 4,096, range 1 to 2^20). `Dropped(id)` stays true until that version is held again.
- **Re-sent dropped rivals.** `TakeRival` answers a release of a dropped version with `RivalAdded.Dropped`. The p2p host's existing branch then counts it as a repeat: no first delivery, no announce, no write.

## Tests

- `pkg/node/blue063_test.go`: `TestBlue063RivalsSentAgainAreNotNew`.
  - 10 rivals sent 5 times give 10 `Added`. With the old prune-before-add and no dropped set, the same sends give 34.
  - 138 rivals sent 5 times give 138 `Added`, and the re-sends of dropped rivals come back `Dropped`. Without the dropped set they give 672.
- `pkg/seriesver/blue063_test.go`: `TestBlue063DroppedAndPruneDue` covers `PruneDue`, `Dropped`, a dropped version held again, and the oldest dropped id being forgotten first.
