# BLUE-092: a batch follow is counted from its range, never listed without a bound

| Field | Value |
| --- | --- |
| Fixes | RED-205 |
| Branch | `claude/project-thread-q8wxy9` (PR against `main`) |
| Base | `main` @ `b377ae4` (Credit series round 56 Part A) |
| Code | `66a5629` |
| Decisions | D350 |
| Review | No wire change, no consensus change, no depth limit. A refusal or skip only limits what a node follows, never what it takes, weighs or selects (C9.1, C13.2; Black C34). |

## Summary

- **`BatchSpan`** (`follow.go`): the first pool of a batch and how many it holds, saturating for a batch spanning every pool id. Every loop over a batch's pools runs by this count, checked first; none ends by `k <= hi` alone, which never ends for a batch ending at pool 2^64 − 1.
- **`RemoveFollow`** from a whole series: each batch is counted before any pool is listed; one that would take more than `MaxSections` (4096) pools off at once is refused with the reason and the way out (unfollow the series and follow what you want, or keep it whole). The follow list is unchanged on a refusal.
- **`joinFollow`** (`poon follow -batch` on a series followed whole, and `addFollows`): a batch's pools come off `Except` by range (`batchRanges.has`), not listed.
- **`setFollowWith`**, **`FollowedPools`** and the import plan (`Merge`): batches are counted from their ranges (`partsPools`), pools and credits inside a batch counted once, saturating. `CheckFileLimit` adds `FileRoom` saturating, so a batch of every pool id is never counted as none.
- **Node start** (`node.configure`): each released batch of a follow rule is counted before any of its pools is followed. One that would take the pools followed through batches, across every rule, past `MaxSections` is skipped: logged as a warning, and kept in `Node.SkippedBatches`, which the follow view shows as `skipped` (`rpc.FollowReply`). This covers a batch named before its release (one section then) and released large.

## Tests

- `TestBlue092BigBatchFollowIsCountedNotListed` (2^23 pools, and a batch ending at pool 2^64 − 1): `RemoveFollow` of the big batch from a whole series is refused at once naming the limit, leaving the list unchanged; batch 0 still goes on `Except`; a whole series less pools 0 and 3 joined with batch 1 leaves only pool 0 excepted; following the big batch alone is refused. Each call finishes within 5 s and 32 MiB of heap.
- `TestBlue092FollowedPoolsSaturates`: a batch to the last pool id is counted near 2^64, not wrapped, and the open file check calls the limit low.
- `TestBlue092ImportOfABigBatchIsQuick`: an import naming the big batch is refused at once; one naming batch 0 and a pool of batch 1 is taken, and the plan counts 3 pools.
- `TestBlue092StartSkipsABatchTooBigToList` (`pkg/node`): a rule naming batch 0 (2 pools) and batch 1 (2^22 pools) opens at once, follows batch 0, skips batch 1, and `SkippedBatches` names it with its size.
- `TestS701*` (including `TestS701ABatchFollowerSelectsARival*`) and `TestANodeFollowsOneBatch` pass unchanged.

Each of these reverts makes a test fail:

- no count check in `RemoveFollow` (still running at 5 s);
- `joinFollow` keeping a batch's pools on `Except` (pool 3 left excepted);
- `setFollowWith` not counting released batches (big batch follow taken);
- `CheckFileLimit` adding without saturating (limit not low);
- no count check at node start (the node follows 4,194,304 pools).

The saturation in `BatchSpan` itself (a batch of 2^64 pools) cannot be built by a test, since a batch's pool count is a uint64; it is kept as a guard.

## Not done here

- Black's recommendation (C34, not a condition): resolve a batch range against the batch's selected version when it is read. The engine still follows pools fixed from `ReleaseOf` at start, so after a switch to a version with other pools the new ones are followed from the next start. Put in the backlog.
- `seriesver.Holder.PoolsOf` loops `k <= b.EndPool`, the same wrap for a version whose batch ends at the last pool id. It predates S7-01 and is outside RED-205; put in the backlog for Red and Grey to triage.
