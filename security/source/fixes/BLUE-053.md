# BLUE-053: the releases of an explicit batch chain

| Field | Value |
| --- | --- |
| Fixes | RED-152 (medium), RED-153 (medium), RED-154 (low to medium), RED-155 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `d3ea39c` (Credit series round 2 Part C) |
| Code | `df3fcb3` |
| Decisions | D236 |
| Review | No consensus rule added. RED-155 reads `max_witness_size` as the definition says (for Black in Part D). The new setting `p2p.held_releases` has a floor and a ceiling and never refuses a heavier history. |

## Summary

- **RED-152.** `series.addRelease` returns `ErrOtherChain` for the next batch of an explicit chain whose previous is not the batch held, before any other check. `handleRelease` counts it as a repeat, and `takeRelease` and the chain worker drop it, never an invalid-item offence.
- **RED-153.** `pkg/p2p/releasechain.go`: releases past the next batch are held (`p2p.held_releases`, 64 to 1,048,576, default 4096; 4 per batch number; 64 MiB per series; the batches nearest the next are kept) and one worker per series takes them in order. `sendPaced` sends releases at 10 a second, within half the default entry budget, and never past half the peer's send queue.
- **RED-154.** `node.TakeReleaseContext` checks a release against the running series, and `node.SaveReleases` writes that series' releases to node.json and the running policy with no replay. The worker saves once per run of up to 1,024 releases. `Policy.AddRelease` matches by id before building.
- **RED-155.** `Series.MaxWitnessSize` treats only `NoLimit`, or a limit past `math.MaxInt`, as none.

## Consensus

None added. See D236 on RED-155.

## Tests

- `pkg/series/blue053_test.go`: `TestBlue053ReleaseOnRivalVersion`, `TestBlue053WideWitnessLimitKept`
- `pkg/node/blue053_test.go`: `TestBlue053ReleaseCostsNoReplay` (5 releases on a chain of 1,500: at most 15 witness checks; 15,050 with the old save path)
- `pkg/p2p/blue053_test.go`: `TestBlue053ExplicitChainCatchesUp` (3,000 batches over one connection with a 256-message send queue; a node holding 64 ahead takes more than 64), `TestBlue053ReleasesPacedWithinBudget`, `TestBlue053RivalChainNoOffence`
- Each fails with its guard turned off.
- `pkg/series/batch_test.go`: the wrong-previous case of `TestExplicitChainSB9` now expects `ErrOtherChain`.
- Not built: asking a peer for missing batches. A release dropped on the way waits for the next connect, until the batch requests (G14.3) land.
