# RED-155: A max_witness_size above 2^31 − 1 is read as no limit

| Field | Value |
| --- | --- |
| Severity | Low (a node accepts witnesses the series refuses. Every node of this code agrees, but another implementation that follows the documents would not, which is a hard fork in shape) |
| Status | fixed |
| Found | Credit-series Round 2 Part B, on `main` @ `d3ea39c` (D235) |
| Area | `pkg/series/series.go` (`MaxWitnessSize`), `pkg/policy/policy.go` (callers) |
| Fixed by | `claude/project-thread-ggo8dt` @ df3fcb3 (BLUE-053) |
| For Black | Consensus: G3.5 and RK1.4 say u64 limits are read as u64. `max_witness_size` is a validity rule. |

## What is wrong

`Series.MaxWitnessSize()` returns an `int` that the policy checks use with "0 means no limit":

```go
case m == NoLimit || m > math.MaxInt32:
    return 0
```

So a series whose `max_witness_size` is any value from 2^31 to 2^64 − 2 is treated as having no limit. The definition says 2^64 − 1 alone is "none". A witness of, say, 3 GiB is valid at this node under a series with `max_witness_size` 2,500,000,000, and invalid by the documents.

Entries have no size bound and arrive in parts, so this is not ruled out by the frame limit, though it is far beyond practical memory today. The byte form and the JSON both carry the full u64, so the gap is only in this conversion.

## How I checked it

Code read of `MaxWitnessSize` and its four callers in `pkg/policy` (`CheckMessage`, `CheckCached`, `Spendable`, `CheckAll`), which all treat 0 as no limit. I did not build a 2 GiB witness.

## Suggested fix (Blue's call)

- Carry the limit as `uint64` through `policy.Rules` (`MaxWitnessSize() uint64`, with `NoLimit` meaning none), and compare `uint64(w.Size()) > max`.
- Or keep `int`, but map values above `math.MaxInt32` to `math.MaxInt` on 64-bit builds. On 32-bit builds no witness can pass `MaxInt32` bytes in memory anyway.
- Add a test with `max_witness_size` = 2^31 + 1 and a witness check that sees the limit.

## Not tested

32-bit builds.

## Resolution

Fixed by BLUE-053 (D236), the second suggested fix, in the exact form: only `NoLimit`, or a limit past `math.MaxInt` that no witness's size (an `int`) can reach, means none. Every other value is kept, on 32-bit builds too. Test: `TestBlue053WideWitnessLimitKept`. Flagged for Black in D236, since `max_witness_size` is a validity rule; the change makes the node match the definition and adds no rule.
