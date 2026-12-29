# BLUE-090: the rival pools are walked by a cursor per version across rounds, and followed pools keep their own share of each round

| Field | Value |
| --- | --- |
| Fixes | RED-202 (Black's C31) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `927d72c` (Credit series round 53 Part A) |
| Code | `35e46e4` |
| Decisions | D345 |
| Review | No wire change, no consensus change, no depth limit. Stated weights only order asks; the node selects on the weight it computes. |

## Summary

- **`creditCheck`** (`creditcheck.go`): series are walked by id. The followed pools (a tip held) are listed as before and rotated over their own pairs; the contested versions (`contestedVersions`) are listed with their pool counts (`rivalVer`), and their pools are taken from `rivalCursors` with the rest of the round. `ccContested` is gone.
- **`ccShares`**: with rivals, followed pairs take at most half of `ccPerRound`, rival pools the rest; with none, followed pools take the round.
- **`rivalCursors.picks`**: a cursor per version (`rivalKey` → `rivalCursor{k, p}`); versions take turns from the one after the last served; each pool is asked of every peer in turn, then the next pool; a version wraps after its last pool; a cursor's peer index is cut to the peers there are; cursors of versions no longer listed are dropped.

## Tests

- `TestBlue090RivalCursorsReachEveryPool` (internal): 70,000 + 70,001 pools and a 3-pool version of another series, all reached within 3×70,001/32+1 rounds; the first round asks one pool of each version; with two peers every (pool, peer) is asked.
- `TestBlue090ANewVersionMidWalkMovesNoOtherCursor` (internal): ten new versions put first each round leave a version going on from pool 20; fewer peers skip no pool; a version that goes drops its cursor.
- `TestBlue090FollowedAndRivalPoolsShareTheRound` (internal).
- `TestBlue090AFollowedPoolIsWeighedEachRoundWhileRivalsExist`: with a rival of 4,096 pools, a followed pool is weighed about once a check and chased.
- `TestC132*`, `TestContestedVersions`, `TestC29*` pass unchanged.

Each of these reverts makes a test fail:

- `main`'s listing (the followed pool weighed once in 10 checks);
- no half share for followed pools;
- cursors reset when the versions listed change;
- no turns (always from the first version);
- fewer peers carrying the cursor to the next pool.
