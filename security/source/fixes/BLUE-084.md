# BLUE-084: a version taken again on a stated weight is on probation

| Field | Value |
| --- | --- |
| Fixes | RED-194 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `cd85491` (Credit series round 46 Part A) |
| Code | `3b0604e` |
| Decisions | D332 |
| Review | No consensus change. Holding, passing on and pruning only. No depth limit. C12.1 kept: the retake is unchanged, and a version whose weight comes is never dropped. |

## Summary

- **`retakeProbe`** (`pkg/p2p/retakeprobe.go`): `handleBatchReply` puts each version it takes again on a stated weight on probation (`probeRetake`), and notes its weight here once taken (`see`).
- **Not passed on.** `takeRivalOne` does not announce a version on probation, and gives no first-delivery credit for it. Its Known branch does not pass one on when another peer pushes it.
- **`weighRetakes`**, one timer per series:
  - after `retakeWait` (4×`askTTL`), a version whose weight here grew gets another wait;
  - the rest are aged (`Holder.Age` → `batchver.Versions.Age`) and pruned (`node.PruneRetaken`, which shares `pruneVersions` with `TakeRival`);
  - one that stays and is the heaviest held of its batch is announced.
- **Bound:** at most `retakeProbeMax` (4,096) on probation at once, a pace on new retakes.
- **Not built:** charging a peer whose stated weights never show up (see D332).

## Tests

- `TestBlue084AStatedRetakeWithNoWeightIsDroppedAgainAndNotPassedOn` (`pkg/p2p/blue084_test.go`), with a 1 s wait:
  - a peer states a dropped version heavy and never sends layers;
  - a second peer pushes the version while it is on probation;
  - the version is dropped again, and the watching peer never gets it.
- `TestBlue084AStatedRetakeWhoseWeightComesStaysAndIsPassedOn`: the layers come, the node ends on the version, keeps it past probation and passes it on.
- `TestADroppedVersionStatedHeavierIsTakenAgain` and `TestPushesOfADroppedVersionOpenOneVersionsAsk` (D330/D331) still pass.

Each of these reverts makes a test fail:

- no relay gate;
- no Prune after the wait;
- no aging (the Prune spares it);
- no announce of a version kept by its weight.
