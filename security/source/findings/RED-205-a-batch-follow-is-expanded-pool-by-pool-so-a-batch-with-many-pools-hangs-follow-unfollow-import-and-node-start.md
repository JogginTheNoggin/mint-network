# RED-205: a batch follow is expanded pool by pool, so a batch with many pools hangs follow, unfollow, import and node start

| Field | Value |
| --- | --- |
| Severity | Low to medium. No fork and no remote peer can trigger it alone. But a batch's size is set by the series' issuer, within `max_pools_per_batch`, which may be `NoLimit`. A batch of millions of pools makes `poon unfollow -batch` and `poon follow -batch` take seconds and hundreds of MiB inside the node's RPC handler, and a batch that ends at pool 2^64 − 1 makes them loop for ever (`k <= hi` wraps). A batch followed before its release counts as one section; once released large, every node start expands it pool by pool, past `MaxSections`, with no check |
| Label (triage) | **In-round** (proposed) for the S7-01 loops (`RemoveFollow`, `joinFollow`, `Merge`); the start loop (`node.configure`, from S6-25, D323) is the same fix and can go with it. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-092 (`66a5629`, D350) |
| Found | Credit-series Round 56 Part B, on `main` @ `b377ae4` (#722, S7-01 / D349) |
| Area | `pkg/nodepolicy/follow.go` (`RemoveFollow` from a whole series, `joinFollow`), `pkg/nodepolicy/bundle.go` (`Merge`), `pkg/nodepolicy/filelimit.go` (`FollowedPools`), `pkg/node/node.go` (`configure`, batch follows) |
| For Black | No consensus rule is touched. A fix only changes how a local follow rule is stored and applied |
| Tested | Yes. Throwaway tests in `pkg/nodepolicy` and `pkg/node` (not committed) |

## What is wrong

S7-01 turns a batch into its pools with a loop over `StartPool..EndPool` in several places, each with no bound on the batch's size:

1. `RemoveFollow` from a series followed whole appends every pool of the batch to `off`, then to `Except` (`for k := lo; k <= hi; k++`).
2. `joinFollow`, when one side follows the series whole, appends every pool of each batch to `back` (`poon follow -batch` on a series followed whole, and `addFollows`).
3. `Merge` (bundle import) fills a map pool by pool, bounded only by `s.PoolCount()`.
4. `node.configure` (S6-25, D323, now reachable from `poon follow -batch`) calls `FollowPool` once per pool of every followed batch at each start, so the engine's follow map holds one entry per pool.

`setFollowWith` caps its own loop at `MaxSections`, but the four above run before or without it. And a batch named before its release (allowed in a series that grows) counts as one section, so when the issuer releases it with many pools, nothing checks the count again: the node follows all of them at the next start.

When the last batch ends at pool 2^64 − 1 (allowed when `pool_size` × (end + 1) ≤ 2^64), `k <= hi` is always true and `k++` wraps: loops 1 and 2 never end, and loop 4 runs until memory is gone.

`FollowedPools` adds `hi - lo + 1`, which wraps to 0 for a batch spanning every pool id, so the open file check counts nothing for it.

## Measured

Series with `pool_size` 1 and `max_pools_per_batch` `NoLimit`; batch 0 of 2 pools, batch 1 of N pools.

| Case | N = 2^20 | N = 2^22 / 2^23 | N = 2^64 − 2 (ends at the last id) |
| --- | --- | --- | --- |
| Whole series, `RemoveFollow` batch 1 | 0.38 s, +58 MiB, Except of 1,048,576 | 4.7 s, +456 MiB (2^23) | still running after 3 s, heap 1.1 GiB and growing |
| Whole series less pool 0, `AddFollow` batch 1 (`joinFollow`) | 0.17 s | 2.5 s (2^23) | (same loop) |
| Batch 1 followed before release, then `node.Open` | 0.33 s, +43 MiB | 2.0 s, +184 MiB (2^22) | not run (one map entry per pool) |

`MaxSections` is 4096; the node opened following 4,194,304 pools without an error.

## Suggested fix (Red does not implement)

- Keep batches as ranges: compare a pool to `[StartPool, EndPool]` (as `FollowsPool` already does with `BatchOfPool`) instead of listing its pools. For `Except`, store excepted batches (or ranges) and refuse to list more than `MaxSections` pool numbers; `RemoveFollow` from a whole series can refuse a batch larger than that and say to unfollow the series and follow the other batches instead.
- In every loop that must list pools, bound it by count first (`hi - lo + 1 <= MaxSections`, checked with no wrap), never by `k <= hi` alone.
- In `node.configure`, follow a batch as a range in the engine (or check the expanded count against `MaxSections` and the open file limit, and log and skip the batch, not hang). Count a released batch's real size in `setFollowWith` and `FollowedPools` each time the policy is loaded, not only when the rule was written.
- `FollowedPools`: add with an overflow check (saturate).

## Test to keep

The tests above: a whole-series `RemoveFollow` and `AddFollow` of a 2^23-pool batch, and of a batch ending at 2^64 − 1, each returning within a second with a bounded heap; a node opening with a batch of 2^22 pools named before its release either refuses or follows it without a per-pool loop.

## Resolution

Fixed by [BLUE-092](../fixes/BLUE-092.md) (D350). A batch is counted from its range (`BatchSpan`, `partsPools`, `batchRanges`) before any pool is listed, and no loop ends by `k <= hi` alone. `RemoveFollow` from a whole series refuses a batch that would take more than `MaxSections` pools off at once, with the reason; `joinFollow` takes a batch's pools off `Except` by range; `setFollowWith`, `FollowedPools`, the import plan and `CheckFileLimit` count by range, saturating. Node start counts each released batch first and skips one too big to list, with a warning and a `skipped` line in the follow view. Measured cases now return at once with a bounded heap (`TestBlue092*`).
