# BLUE-064: void entries are checked, and cost what is on disk

| Field | Value |
| --- | --- |
| Fixes | RED-170 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `bf69e43` (Credit series round 13 Part C) |
| Code | `89e38631` |
| Decisions | D271 |
| Review | No consensus change. This affects only which stores a start moves aside, and they are moved, never deleted. |

## Summary

- **Builds on #540.** The first commit takes #540's `pkg/node` files (ORANGE-069) unchanged, so the two PRs merge cleanly in either order.
- **Entries are checked against held versions.** `applyVoid` drops a void entry whose batch is on the running chain, or which the batch versions do not hold. For the entries it keeps, it takes the pool range from the held release (new `seriesver.Holder.Release`), not from the entry.
- **The loop runs over the stores on disk.** It goes through the store files in the directory, not through every pool number in a batch's range, so the cost is what is on disk.
- **Remaining case:** stores are still named by pool number, so an edited entry that names a held rival can set aside that rival's range. Those stores are moved, never deleted, and are fetched again.

## Tests

- `pkg/node/blue064_test.go`: `TestBlue064VoidEntriesAreChecked`. It fails if either guard is turned off: without the running-chain check, the running pool 0 store is moved; using the entry's range moves pools 2 and 3.
- `pkg/node/orange069_test.go`: the void entry now names `y[0]`, a held rival whose pools include k. Before, it named `y[1]`, which that test did not hold.
