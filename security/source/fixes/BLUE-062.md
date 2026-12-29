# BLUE-062: bounded work per release and per unknown pool id

| Field | Value |
| --- | --- |
| Fixes | RED-166, RED-167, RED-168 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `81b9935` (Credit series round 11 Part C) |
| Code | `e6523321` |
| Decisions | D264 |
| Review | No consensus change. Every pool of a version is still weighed (C9.1), only paged; an item of a batch not yet held is still never invalid (C10); the strength checks use series parameters, the same in every version. |

## Summary

- **Builds on ORANGE-067 P1 (#528).** The first commit takes #528's `pkg/series` and `pkg/seriesver` files unchanged, so the two PRs merge cleanly in either order. That commit is what fixes RED-167: a version extends its parent's series.
- **RED-166.** A release indexes at most `Config.IndexPools` pool ids (default 1,024, held between 1 and 65,536).
  - The rest are indexed by `PoolIDs(id, from, n)` paging, or by a credit entry's serial.
  - A version asks for its pools with one `WantPools` ask, in place of one `WantPool` per pool.
  - The index stores each pool's number, so routing needs no scan.
  - `PoolsOf` works the ids out outside the lock.
- **RED-168.** An item with an unknown pool id is checked for its own strength first, and a weak one is `ErrWeak`.
  - One that passes asks for its batch once per pool id between Prunes.
  - At most `Config.MaxAsked` pool ids are asked about between Prunes (default 4,096, held between 1 and 2^20).
- **Not built (4d-3b caller):** counting `Unknown` items per sender as junk, and asking the sender before other peers.

## Tests

- `pkg/seriesver/blue062_test.go`:
  - `TestBlue062ReleaseOfManyPools` (2^30 pools).
  - `TestBlue062UnknownPoolIDs`.
- `pkg/seriesver/blue062_witness_test.go`: `TestBlue062WitnessChecksPerRelease`. It fails on main's `seriesver` (the third release costs 3 checks).
- Each guard turned off fails a test:
  - no routing by serial;
  - no dedupe (1,000 asks);
  - no strength check;
  - `Prune` not forgetting the asks;
  - indexing every pool at release (the test does not finish).
- `seriesver_test.go` now expects one `WantPools` ask and pages it with `PoolIDs`. The second item naming the same unknown pool id waits on the first one's ask.
