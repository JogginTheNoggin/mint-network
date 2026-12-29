# BLUE-044: Pushed entry stats are kept only for held entries, from peers that list the feature, on nodes that use them

| Field | Value |
| --- | --- |
| Fixes | RED-130 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `4827400` (Source Round 43 Part C) |
| Code | `ee2ccaa` |
| Decisions | D214 |
| With | Nothing merged. Green's #392 adds `Host.Stated` over the same hints table; this fix does not change the table, so it still returns a copy taken under the hints lock. |
| Review | No consensus change. Not yet reviewed by Black or White. |

## Summary

- **RED-130.** `noteStat` keeps a pushed stat only when `p2p.no_entry_weights` is unset, the sender lists `entry-weights`, the stat passes the cheap checks and the entry is held after the item was handled. `noteStats` keeps no reply stats when `p2p.no_entry_weights` is set.

## Consensus

None.

## Tests

- `pkg/p2p/blue044_test.go`: `TestBlue044PushedStatsKeptOnlyForHeld` (on the code before the fix, 201 hints in every case)
