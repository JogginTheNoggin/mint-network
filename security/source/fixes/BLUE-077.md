# BLUE-077: the chase pays its rolls from a node-wide budget of steps a second

| Field | Value |
| --- | --- |
| Fixes | RED-185 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `c1cd792` (Credit series round 26 Part A) |
| Code | `1ff41865` |
| Decisions | D297 |
| Review | No consensus change. What a node accepts and which history it selects are unchanged. C6 is kept: a roll cost delays an entry and never drops it, and its sender is not charged. No depth limit. |

## Summary

- **Step budget (suggestion 1).** `takeCreditItemFree` no longer takes a free re-take with an empty `creditpool.Sender`. Its `Spend` draws the roll's steps from `chaseSteps`, one node-wide budget a second (`chasesteps.go`).
- **Over the budget.** The entry comes back `Deferred` and the existing D296 path keeps it for the chase again. It is taken later, never dropped.
- **Any depth.** A roll larger than the whole budget passes in a second with nothing else spent, as `tracking.Tracker.Spend` lets one pass for a peer.
- **Setting.** `p2p.chase_steps_per_second` in node.json (default 200,000, 1 to 10,000,000; `nodepolicy.BoundChaseStepsRate`), `p2p.Config.ChaseStepRate`.
- **Not built:** suggestions 2-4 (see D297).
- **ORANGE-082 (#618):** this fix does not touch `itemchase.go`, which #618 reworks. It changes only the `Sender` a free re-take is given, so the two should merge without conflict, whatever order the chase hands entries on in.

## Tests

- `TestBlue077TheChasePaysItsRollsFromOneBudget` (`pkg/p2p/blue077_internal_test.go`): the budget's rules: within the rate, over it, a roll larger than it in an empty second, the next second, and the setting's range.
- `TestBlue077TheChaseIsPacedByItsRollWork` (`pkg/p2p/blue077_test.go`): a sender with a revert budget of 1 pushes a five-entry branch, and the chase has 1 step a second. Every entry is held and no offence is counted, and it takes about 2.3 s under `-race` (at least 1.5 s required), against 0.35 s unpaced.

Each of these reverts makes a test fail:

- a free re-take spending nothing (`Spend` returns true);
- no reset each second;
- refusing a roll larger than the budget in an empty second;
- never refusing over the rate.
