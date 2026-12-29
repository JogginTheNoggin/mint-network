# RED-202: the rival pools listed each round always start from the first contested version, so pools past the cap are never weighed

| Field | Value |
| --- | --- |
| Severity | Medium for a series whose batches are large (`max_pools_per_batch` up to NoLimit is allowed); low for the reserve series (32 pools a batch). No fork rule changes. But C13.2's purpose fails for large series: a rival version that is heavier only through pools past the first `ccContested` (65536) is never weighed, so the node never learns of it and stays on the lighter version. And for every series, the rival pools share the same 64-asks-a-round rotation as the pools the node follows, so the followed pools are weighed `(followed + rival) / followed` times less often |
| Label (triage) | **In-round** (proposed). This round's new listing (C13.2, D344), and the fix is small. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 35e46e4 (BLUE-090) |
| Found | Credit-series Round 53 Part B, on `main` @ `927d72c` (#711, C13.2 / C3 / D344) |
| Area | `pkg/p2p/creditcheck.go` (`creditCheck`: the `contestedVersions` loop and `ccContested`; the rotation over `pools × peers`) |
| For Black | No consensus rule is touched. This is about which pools the node ever asks about (liveness of the fork choice), not the rule |
| Tested | Yes. A throwaway end-to-end test, plus the rotation arithmetic below |

## What is wrong

Each round, `creditCheck` rebuilds `pools`: the followed tips first, then, for each contested version in `held` order, `hd.PoolIDs(bid, from, …)` **from pool 0**, until `contested` reaches `ccContested`. The cap is applied to the same prefix every round. Nothing carries a cursor across rounds. So:

1. **Truncation.** If the contested versions hold more than 65536 pools in total, the pools after the first 65536 never enter `pools`, in any round. With two versions of batch k of 70000 pools each, version A's first 65536 fill the cap, and **no pool of rival B (or of any later batch) is ever weighed**.
2. **Dilution.** The rotation asks `min(64, pools × peers)` pairs a round and moves on 64. Rival pools and followed pools are one list, so a followed pool's turn comes once every `len(pools) / 64` rounds for each peer. With 100 followed pools and 65536 listed rival pools at one check a minute, that is about once every 17 hours instead of every 2 minutes. On the reserve series it is milder (at most about 32 batches × the versions kept × 32 pools, so a few thousand) but still a 10 to 50 times slowdown while any batch has rivals.

Rivals need the issuer's signature, so an outsider cannot create them. But issuer equivocation is exactly the case C13.2 exists for. An issuer that signs a rival with a huge `pool_count` both hides its other rival behind the cap and dilutes everyone's weighing of their followed pools.

## Measured

A node on an explicit series that allows large batches holds batch 1 as version A (70000 pools) and a rival B (70001 pools), and one verified raw peer answers every weight ask. All weight asks were collected over 15 s: **240 asks (the ask pace), all on pools of A, in index order; none on B.** The pace stops a test from walking a full cycle, but by the code every cycle lists the same 65536 pools of A, so B never comes up.

## Suggested fix (Red does not implement)

- Keep a persistent cursor over the contested pools, across rounds and versions, so each round lists the next slice and every pool of every contested version comes up in turn. Better still, interleave versions (pool i of each version in turn), so rivals are weighed side by side.
- Give the rotation two budgets, for example half of `ccPerRound` for followed pools and half for rival pools, so rival pools cannot dilute the followed ones.
- Optionally, weigh a rival version first by a sample of its pools (or by the stated version weight from batch asks) before walking all of them.

## Test to keep

Two contested versions of 70000 pools each, with `ccContested` lowered for the test: assert every pool of both versions is weighed within `ceil(total / slice)` rounds, and that a followed pool is weighed at least once every two rounds.

## Resolution

Fixed by BLUE-090 (D345), as Black's C31, with the first two suggestions:

1. **A cursor per contested version, across rounds.** Each version keeps its own cursor over its pools; the versions take turns, one ask each (interleaved), series by id; each pool is asked of every peer in turn; a version wraps after its last pool. Every pool of every contested version comes up, past 65,536 or in a later version. A version that comes or goes moves no other cursor, so pushed rival versions cannot starve the pools after them.
2. **Two shares.** While there are rivals, followed pools take at most half of the round's 64 asks and rival pools the rest.

The third (sampling a rival first) is not taken: every pool is walked in turn.

Tests: `TestBlue090RivalCursorsReachEveryPool`, `TestBlue090ANewVersionMidWalkMovesNoOtherCursor`, `TestBlue090FollowedAndRivalPoolsShareTheRound`, `TestBlue090AFollowedPoolIsWeighedEachRoundWhileRivalsExist`.
