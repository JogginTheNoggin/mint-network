# BLUE-045: Stated entry weights are kept only for held entries they state more for; one peer holds at most a quarter of the hints

| Field | Value |
| --- | --- |
| Fixes | RED-131 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `cbdfa25` (Source Round 44 Part C) |
| Code | `9fb35c2` |
| Decisions | D216 |
| With | Nothing merged. `Host.Stated` (GREEN-068) still returns a copy taken under the hints lock. |
| Review | No consensus change. Not yet reviewed by Black or White. |

## Summary

- **RED-131.** `keepStats` keeps a stat from a reply or a push only for a held entry it states more for, read in one pass under the engine lock; a stat no longer above forgets the peer's old one. `maxHintsPerPeer` (4,096) bounds one peer's share of the table.

## Consensus

None.

## Tests

- `pkg/p2p/blue045_test.go`: `TestBlue045ReplyStatsKeptOnlyForHeldGaps`, `TestBlue045PushedStatMustStateMore` (both fail on the code before the fix: 504 hints, and an equal stat kept)
- `pkg/p2p/hints_internal_test.go`: `TestEntryHints` (the share per peer)
