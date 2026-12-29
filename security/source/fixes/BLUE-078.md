# BLUE-078: the chase's senders take turns, and the next turn after a held roll is the next sender's

| Field | Value |
| --- | --- |
| Fixes | RED-186 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `45afc66` (Credit series round 27 Part A) |
| Code | `76314fd9` |
| Decisions | D298 |
| Review | No consensus change. Only the order the chase tries kept entries in changes. C6 and C19 are kept. The D297 step budget is unchanged. No depth limit. |

## Summary

- **Turns (suggestion 1).** `itemChase.take` takes the oldest of each sender keeping any, in turn (`ring`, `next`), in the order the senders began keeping. A sender keeping nothing joins last. ORANGE-082's single `order`, its stale count and its compaction go. Each sender's queue stays, so every operation still costs the same however many are kept.
- **The hold rotates.** When the roll held for its own second (C19) is taken, `chaseTried` calls `itemChase.after`, which gives the next turn to the next sender. Without this, a sender whose rolls fill whole seconds was tried first after its own held roll, refused, and won every hold.
- **Not built:** suggestions 2 and 3 (see D298).
- **ORANGE-083 (#625)** changes `creditask.go` and `pkg/poolhist`, not the chase or the step budget's code, so the two don't overlap.

## Tests

- `TestBlue078ASenderFullOfCostlyRollsDoesNotStarveAnother` (`pkg/p2p/blue078_internal_test.go`): the real `itemChase` and `chaseSteps` with simulated time, as `chaseItemsLoop` and `takeCreditItemFree` drive them. The attacker keeps its quarter full and adds one entry for each taken, running alone for 10 s first. The honest 10-step entry is then kept once, and must be taken within 3 s at attacker rolls of 1/2000, 1/1000, 1/100, 1/10 and 1/2 of the budget, the budget less 5 steps, and twice the budget. It is taken in 70 ms to 1.07 s.
- `TestOrange082TheChaseKeepsAsItDid`: its reference list now takes by turns, and the queues hold one ref for each entry kept.
- `TestStep6kTheChaseKeepsEntriesWithinItsBounds`: takes in the order p q r s t q r s.

Each of these reverts makes a test fail:

- a sender's turn never ending (the same sender is taken until it is empty);
- `after` not moving the turn;
- `chaseTried` not calling `after`.
