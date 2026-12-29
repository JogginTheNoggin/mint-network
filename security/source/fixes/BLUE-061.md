# BLUE-061: only a pool id of no pool here is another history

| Field | Value |
| --- | --- |
| Fixes | RED-165 (low, low to medium once routed) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `8cc5efd` (Credit series round 10 Part C) |
| Code | `8f0e8f4d` |
| Decisions | D261 |
| Review | No consensus change. A pool id covers its batch id, so an item naming one of this version's pool ids means the same pool and serial range in every version that has that id; a rival version's item (a pool id not of this version) is still never invalid here (C4). The minimum entry strength is a series parameter, the same in every version. |

## Summary

- **`ErrOwnPoolID`.** A credit entry naming another of this version's pool ids is invalid, not another history.
- **Pool entries are taken in by their own pool.** A pool entry naming another of this version's pools is taken in by that pool, or is `ErrNotFollowed`, so it is never routed back here.
- **Work first.** A credit or pool entry below the minimum strength is `ErrWeak` whatever pool id it names.
- **Pool id index.** Each `creditpool.Series` builds an index from pool id to pool on the first mismatch and grows it with the version.
- **Not built:** dropping unknown pool ids and counting them per sender as junk. This belongs to the 4d-3 caller and is recorded in D261.
- **No clash with #522.** ORANGE-066 changes `pkg/series/version.go` only, and this PR changes `pkg/creditpool` only.

## Tests

- `pkg/creditpool/blue061_test.go`: `TestBlue061OwnPoolIDs`. It covers a credit entry with pool 1's id on a pool-0 serial, weak and strong items with an unknown pool id, and a pool entry with pool 1's id offered as pool 0, both where pool 1 is followed and where it is not. Each guard, turned off, fails it.
- `TestBlue059FormBeforeMissing` now uses a pool id of no pool here for its other-history case. Its old case, pool 1's id, is now taken in by pool 1.
