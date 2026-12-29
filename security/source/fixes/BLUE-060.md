# BLUE-060: batch version sums

| Field | Value |
| --- | --- |
| Fixes | RED-164 (low, medium once wired) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `586bde5` (Credit series round 9 Part C) |
| Code | `cb172372` |
| Decisions | D258 |
| Review | No consensus change. Which chain is selected is unchanged: strictly heavier after the fork, ties keep the held chain, the heaviest total and then the lower tip id among several, no depth limit. `Prune` now holds more (versions since the last `Prune`), never less. |

## Summary

- **Builds on ORANGE-065 P1 (#516).** The first commit takes #516's `pkg/batchver` files unchanged, so the two PRs merge in either order. If #516 merges first, this PR's diff is only BLUE-060.
- **Selected-chain Fenwick tree.** Its weight up to or after any of its versions is O(log n), kept by `push` on an extend, `fenSet` on a weight change, and cut at the fork and rebuilt on a switch.
- **Only what can change is looked at.** A gain on the selected chain or a loss on a rival selects nothing. A gain on rival x runs `reselectUnder(x)` over the chains through x, which share one fork with the selected chain. Only a loss on the selected chain runs the full `Reselect`. Versions keep their children, so `From` of a rival walks only what is built on it.
- **Prune.** It spares versions held since the last `Prune` (C7, as `creditpool`). `Loose()` counts versions held off the selected chain since then, for a settable node limit in 4d-3 that brings the next `Prune` forward.
- Not built: batching `SetPools` per page or tick (ORANGE-065 P3, for the 4d-3 caller).

## Tests

- `pkg/batchver/blue060_internal_test.go`: `TestBlue060RivalsCostOnlyTheirSubtree`. It holds 20,000 rival versions of batch 0 next to a selected chain of 32 batches. A selected gain looks at 0 versions and a rival gain at that rival's 2. A heavier rival is selected looking at 1 version. The first `Prune` spares the rivals and the second drops them. The test fails with each guard turned off: a rival gain running the full `Reselect` looks at 20,000 versions; without the sparing the first `Prune` drops 20,001; and a rival loss reselects.
- `TestPrune` now prunes once first to show the sparing.
- ORANGE-065's random test passes, and with its prunes left out it logs the same digests as #516's code.

## Measured (`pkg/batchver` benchmarks from #516, 2,000 iterations, ns/op)

| Benchmark (batches / rivals) | #516 | BLUE-060 |
| --- | ---: | ---: |
| SetPoolsSelected, 1,024 / 256 | 178 | 382 |
| SetPoolsRival, 1,024 / 256 | 120,205 | 106 |
| From (batch 0), 1,024 / 256 | 12,789 | 245 |
| Selected (batch 0), 1,024 / 256 | 1.9 | 1.3 |

SetPoolsRival reports the same weight again, which now takes the no-gain path. A rival gain costs only that rival's subtree plus its branch (see the test). SetPoolsSelected pays a Fenwick update, O(log n) big-integer adds.
