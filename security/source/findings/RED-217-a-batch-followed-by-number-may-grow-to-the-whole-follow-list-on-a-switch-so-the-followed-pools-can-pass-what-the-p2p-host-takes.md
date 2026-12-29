# RED-217: a batch followed by number may grow to the whole follow list on a switch, so the followed pools can pass what the p2p host takes

| Field | Value |
| --- | --- |
| Severity | Low. No fork and no wrong answer, and nothing a peer controls. Only an issuer can make it happen, by releasing a rival batch version with more pools in a series whose `max_pools_per_batch` allows it (not the default series: 32). If it happens, the pools a node follows can pass the 4,096 sections that `p2p.New` takes, and the host then refuses to start (`p2p: following N separate pools`) until node.json is edited |
| Label (triage) | **Backlog** (proposed): unreachable in the default series and needs the issuer, but it undoes RED-205's guarantee that "the caller counts what a follow list holds". Grey decides |
| Status | fixed (R76 A) |
| Fixed by | #857, Grey R76 A (follows lane): D427, one budget for batch follows in the order named; D428, `p2p.New` trims coverage with a warning, never refuses to start |
| Found | Credit-series Round 74 Part B (milestone-end sweep), on `main` after #843 (#839 whole-step lane, D421) |
| Area | `pkg/node/node.go` (`configure`: `most := nodepolicy.MaxSections - batchPools`), `pkg/engine/engine.go` (`FollowBatch`, `follow.batchHas`, `eachBatchPool`), `pkg/p2p/host.go` (`len(h.coverage) > 4096`) |
| For Black | Node policy only (what a node follows). The fix changes nothing taken, checked or selected |
| Tested | No, by reading. The steps are below; the engine has no direct test of the sum |

## What is wrong

D421 follows a batch by number: the engine reads the batch's pools from the selected version each time, and follows the batch while it holds at most `most` pools. `configure` gives each batch `most = MaxSections − batchPools`, where `batchPools` counts only the batches named before it, at their sizes when the node starts. The cap is per batch, so no total is kept:

- The first batch named gets `most = 4096`, whatever the batches after it and the follow rule's `Pools` take.
- After a switch of the selected version, each batch may grow up to its own `most`. The total can then reach about k × 4,096 for k batches named, plus the listed pools.

`FollowedPools`, `FollowedCount`, `EachFollowedPoolOf` and `ListedPools` all add `eachBatchPool`. The p2p host builds its coverage from `EachFollowedPoolOf` and refuses to start over 4,096 sections. That is lesson 3 again: the cap is counted when the rule is written, and the batch grows afterwards.

Example: a series with `max_pools_per_batch` of 4,096, a node that follows batches 0 and 1 at 2,000 pools each (4,000 at start, accepted), and the issuer releases a rival version where batch 0 holds 4,000 pools (under its `most` of 4,096) and batch 1 holds 2,000 (under its `most` of 2,096). Once that version is selected, the node follows 6,000 pools. The next host start (the reload after a switch, or any restart while node.json still names the old chain and the holder selects the new one) fails at coverage.

## Suggested fix (Red does not implement)

1. Keep one budget for all batch follows: `MaxSections` minus the listed pools and sections. In `eachBatchPool`, and in `batchHas`, follow batches in the order they were named, and stop following a batch once the running total would pass that budget. Log once, as `configure` does for RED-205.
2. Or give each batch `most = MaxSections − (every other named batch's count and listed pools)`, computed after the whole rule is read. That is simpler, but it still allows growth past the total when two batches grow together.
3. Either way, have `p2p.New` trim the coverage to 4,096 with a warning, never refuse to start, so a follow list that grew is never fatal.

## Test to keep

Follow two batches whose counts sum to just under 4,096. Switch the selected version to one where both batches are larger, each still under its own `most`. Then `FollowedCount()` stays at or under 4,096, the batch past the budget is named in the log or in `skipped`, and a host built on the engine starts.
