# BLUE-050: pending resent only when stranded, a tie that shows nothing led nowhere, and poon sim stops on an interrupt

| Field | Value |
| --- | --- |
| Fixes | RED-145 (low to medium), RED-146 (low), RED-147 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `5b9e3b0` (Source Round 49 Part C) |
| Code | `daa962f` |
| Decisions | D226 |
| Not merged | ORANGE-055 (#433), a proposal for the next Part A; these fixes keep out of the lines it changes. |
| Review | No consensus change. |

## Summary

- **RED-145.** `strandedSet`: `onKept` remembers a transaction it had no peer to forward to; `resendPending` sends a newly verified peer only those, each once.
- **RED-146.** `runJob`: a `Caught` with a reason (a tie whose top-up brought nothing) records led nowhere; still no backoff. The finding's own-ledger case already ended `Nowhere`; the tie needs a branch of equal weight.
- **RED-147.** `sim.Config.Ctx`/`Net.Ctx` stop the event loop and the searches; `poon sim` writes `"interrupted": true` and exits 1; `-threshold auto` is overflow-checked.

## Consensus

None.

## Tests

- `pkg/p2p/blue050_test.go`: `TestBlue050OnlyStrandedResent`, `TestBlue050TieShowingNothingLedNowhere`
- `pkg/cli/blue050_test.go`: `TestBlue050SimInterrupt`, `TestBlue050AttackThresholdWrapRefused`
- All fail on the code before the fix (the interrupt test never ends there).
