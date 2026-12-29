# BLUE-072: a running-chain release taken as an answer is passed on when another peer pushes it

| Field | Value |
| --- | --- |
| Fixes | RED-180 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `d0d25f8` (Credit series round 21 Part C) |
| Code | `854b3ffc` |
| Decisions | D287 |
| Review | No consensus change. It only changes which releases a node passes on, and when. |

## Summary

- **Remembered.** When `workChain` takes a release held as an answer, it notes the release's batch id and its sender in `Host.withheld`, as D285 does for rivals.
- **A push after it is taken.** In `handleRelease`'s `Holds` case, another peer's unmarked push of a noted release announces it, once. The id is worked out only while some release is noted (D165).
- **A push while it waits.** `chainQueue.offer` turns a held marked copy into another peer's push of the same release. That copy is then rewarded and passed on when its turn comes.
- **Not built:** holding marks to the asked chain, for D285's reasons.

## Tests

`TestBlue072RunningChainAnswerIsPassedOnWhenPushed` (`pkg/p2p/blue072_test.go`) is built from `TestRunningChainAnswerIsNotPassedOn`. In order:

- the marked answer is taken and not passed on;
- a marked batch that waits for its previous batch, and that `honest` pushed meanwhile, is passed on once it is taken;
- a batch marked by `r` that nobody asked for is taken; it is not passed on when `r` pushes it again, and it is passed on when `honest` pushes it;
- the answer is passed on when `honest` pushes it.

Each of these reverts makes the test fail:

- not noting the release;
- not turning the waiting copy into a push;
- no announce in the `Holds` case.
