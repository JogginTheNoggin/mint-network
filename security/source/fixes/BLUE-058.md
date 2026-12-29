# BLUE-058: a credit chain's roll cost and pruning

| Field | Value |
| --- | --- |
| Fixes | RED-161 (low, medium once 4c-2b wires it in) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `386e322` (Credit series round 7 Part C) |
| Code | `97a035c1` |
| Decisions | D252 |
| Review | No consensus change. The charge follows Black's C6 (over budget waits in the chase queue, never refused; any depth gets through). Pruning keeps what held histories and pending entries name; a dropped entry is fetched again, so it delays and never refuses or drops a heavier history. No depth limit. |

## Summary

- `Chain.RollCost(prev)`: state steps (one per entry and per transaction) from where the state stands to after `prev`; nodes keep depth and steps from the root.
- `Chain.Prune(keep)`, `Chain.Leaves()`: drop what nothing kept names, from each tip back.
- `Drop` moves the state only when it stands on the dropped entry; `fork` uses kept depths.
- D252 says who charges (the engine, 4c-2b, under C6, taken or refused) and who bounds held rivals (the engine, with its pool histories and pending set).

## Tests

- `pkg/creditchain/blue058_test.go`: `TestBlue058RollCostAndPrune`. The API is new, so the old code does not build the test.
