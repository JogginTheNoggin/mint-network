# BLUE-091: the stated-form cache is bounded in bytes and age, and a limit-0 page waits for a whole page

| Field | Value |
| --- | --- |
| Fixes | RED-203, RED-204 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `629271f` (Credit series round 55 Part A) |
| Code | `682bf64` |
| Decisions | D348 |
| Review | No wire change, no consensus change, no depth limit. A stat is never counted (B1.7). C32 and C29 hold. |

## Summary

- **`statedCache.get`** (`statedcache.go`): an item above `statedItemMax` (64 KiB) is worked out and not kept. Kept forms are counted in bytes (`statedEntry.size`: original body plus stated copy) under `statedBytes` (16 MiB), and in number under `statedMax`. Keys go in arrival order (`statedCache.q`). Each insert calls `dropLocked`, which drops from the oldest the forms past `statedFor` and those that leave no room, skipping keys whose form went or was kept again.
- **`statedCache.sweep`**, from `retryExtAsks` each second, drops the stale forms of an idle node.
- **`extLimit`** (`extension.go`): limit 0, or above `extMaxEntries`, is `extMaxEntries`. `pageWaiting` uses it for `chainedFrom`'s steps, and `handleExtensionAsk` uses it for the page it sends.

## Tests

- `TestBlue091StatedFormsAreBoundedInBytesAndAge` (internal): 256 items of 1 MiB keep nothing; 1,024 items of 64 KiB never take the cache past 16 MiB, the newest is kept, and the order stays as long as the forms; 12,288 small items never pass 4,096; after the sweep nothing is held.
- `TestBlue091ALimitZeroPageWaitsForAWholePage`: limit 0, reply before a page of three; the next page is asked from its last pool entry and no paging stops.
- `TestAStatedFormIsWorkedOutOncePerMessage`, `TestC32*`, `TestD346*`, `TestC28*` pass unchanged.

Each of these reverts makes a test fail:

- limit 0 looking one step back (no next page);
- large items kept (7 of 1 MiB kept, 14 MiB);
- no byte bound (past 16 MiB at 128 forms of 64 KiB);
- forms past `statedFor` not dropped (4,096 left after the sweep).
