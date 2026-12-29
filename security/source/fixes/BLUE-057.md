# BLUE-057: pool history weights without the walk to the root

| Field | Value |
| --- | --- |
| Fixes | RED-160 (low, medium to high once step 4c-2 wires it in) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `e62d677` (Credit series round 6 Part C) |
| Code | `db3b4a21` |
| Decisions | D249 |
| Review | No consensus change: the same history is selected (strictly heavier after the fork, ties keep the held one, then heaviest in total and lower hash). No depth limit. Overlaps ORANGE-062 (P2, P5); P1 and P3 are Grey's and fit on top. |

## Summary

- `pkg/poolhist/branch.go`: branches of pool entries, each with a Fenwick tree over own(p); `cum(n)` (weight from the root), `fork(a, b)` by branch.
- `Touch` works own(p) out at once and adds the difference to its branch (O(log n)).
- `Weight`, `WeightOf`, `consider`, `Reselect` and `Prune` use `cum` and a set of tips; none walks a history.
- `RollCost(prev)`: the roll `Add` makes off the tip, for step 4c-2 to charge to the sender.

## Tests

- `pkg/poolhist/blue057_test.go`: `TestBlue057LayerCostFlat` (height 10,000, 100 rivals at the root: 24.7 ms a layer on the old code, 35 µs now, 110 µs under -race), `TestBlue057WeightsMatchTheSum` (6 seeds of random forks, layers and prunes; every held history's weight against sums from the tally, no held history heavier after its fork, the head table, `RollCost`; passes on the old code too, so it checks the new sums against the old behaviour).
