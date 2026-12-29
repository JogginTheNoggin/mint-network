# BLUE-067: a switch settles first, set-asides are kept, and a failed switch is the node's own

| Field | Value |
| --- | --- |
| Fixes | RED-174, RED-175 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `1e2dfa9` (Credit series round 16 Part C) |
| Code | `08893f36` |
| Decisions | D277 |
| Review | No consensus change. Selection is unchanged; the node only waits up to the settle time before acting on it. |

## Summary

- **Settle time (RED-174).** With `node.Options.SwitchSettle` set (the daemon uses 10 s, capped at 10 min), a selection that leaves the running chain starts a settle time. When it ends, the node switches to the chain selected at that point and calls `SetSwitchHook`'s hook, which the daemon uses to reload. The deadline is fixed when the settle time starts, so the heavier chain is run at most one settle time late. Flips inside the window cost no reload. A start still switches at once, and so does a caller that passes 0.
- **Set-asides are never replaced.** When a batch is moved out a second time, its pool's stores go into `void/BATCH/2/`, then `3/`, and so on.
- **A failed switch write is the node's own error (RED-175).** It is reported in `PoolsAdded.SwitchErr` and `RivalAdded.SwitchErr`, never as the item's error, so no offence is charged and the item is relayed. The switching mark is cleared, and the next item tries the switch again.
- **Not built:**
  - swapping the chain in place without a reload;
  - holding the relay back;
  - a persisted flip count;
  - an allow-list for `creditpool.Invalid`.

  The reasons are in D277.

## Tests

`pkg/node/blue067_test.go` has three tests:

- `TestBlue067SwitchWaitsForTheSelectionToSettle`: a selection that moves away and back inside the window switches nothing. One that stays switches once when the window ends, the hook is called once, and the reload runs the new chain.
- `TestBlue067SetAsideStoresAreNeverReplaced`: the second set-aside of the same batch lands in `void/BATCH/2/`, and the first is kept.
- `TestBlue067FailedSwitchWriteIsNotTheItems`: with `versions.json` turned into a directory, the pool entry is taken with no error and `SwitchErr` is set. Once the file can be written again, the next layer switches.

Each test fails if its fix is reverted. These five reverts were each checked:

- no settle time;
- overwriting the set-aside;
- returning the switch error as the item's error;
- keeping the switching mark after a failure;
- no retry on the next item.
