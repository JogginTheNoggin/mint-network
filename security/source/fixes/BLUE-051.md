# BLUE-051: a stranded payment goes to three peers, and a held pace's re-probes back off

| Field | Value |
| --- | --- |
| Fixes | RED-148 (low to medium), RED-149 (medium) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `aeaa4dc` (Source Round 50 Part C) |
| Code | `a1cdee3` |
| Decisions | D231 |
| Review | No consensus change. Pacing still never refuses a heavier ledger (D115). |

## Summary

- **RED-148.** `strandedSet`: each stranded transaction goes to a peer once and is kept until 3 peers (by tracker key) had it, or a peer it was not sent to pushes it back, or it is no longer pending.
- **RED-149.** `reqWindow`: the wait before a held pace's re-probe doubles with each re-probe that finds the same budget (2, 4, 8, 16, then 30 windows) and starts over after 30 windows with no drops.

## Consensus

None.

## Tests

- `pkg/p2p/blue051_test.go`: `TestBlue051StrandedSurvivesAFirstStranger`
- `pkg/p2p/blue051_internal_test.go`: `TestBlue051ReprobeBacksOff` (Red's two-hour run, at most 8 over-budget minutes in any hour for budgets 50 to 400; 20 with D227 alone), `TestBlue051StrandedFanoutAndSeen`
- The first two fail on the code before the fix.
