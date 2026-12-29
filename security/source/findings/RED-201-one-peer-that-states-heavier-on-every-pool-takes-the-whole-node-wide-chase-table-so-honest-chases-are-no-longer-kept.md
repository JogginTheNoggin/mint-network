# RED-201: one peer that states heavier on every pool takes the whole node-wide chase table, so honest chases are no longer kept

| Field | Value |
| --- | --- |
| Severity | Low. No fork. Once a node holds tips of 4096 or more pools, a single verified peer that states a huge weight for each pool it is weighed on fills `ccMax` (4096 chases, node-wide) over time. Its chases never end while it stays connected. After that, an honest heavier peer's chase is not kept: it gets one extension ask at its weight reply and nothing more until the rotation weighs that pair again. The liar's chases also take most of the 64 due slots in each round |
| Label (triage) | **Backlog** (proposed). It needs many pools held (a mature network; the default series has 32768 pools), and a page chain that does not stop still catches up. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ ef1f825 (BLUE-089) |
| Found | Credit-series Round 52 Part B, on `main` @ `e44368c` (#708, C29 / S6-21 / D342) |
| Area | `pkg/p2p/creditcheck.go` (`ccStated`, `ccMax`, `creditCheck`) |
| For Black | No consensus rule is touched. Selection is still on computed weight |
| Tested | Yes. A throwaway internal test of `ccStated` |

## What is wrong

`ccStated` keeps one chase per (peer id, series, pool) whose stated weight is above the node's own, up to `ccMax` = 4096 **over all peers**. A chase ends only on catch-up or when the peer goes. A peer that states a weight nobody reaches (any big number passes the decode) gets a chase for every pool the rotation weighs it on, and keeps each one. When the table is full, `ccStated` returns true (one ask now) but keeps nothing. So the chase's purpose, asking again after paging stopped (retries spent, a gap, a step back meeting an unheld entry), is lost for every honest peer. Its next try waits until the rotation weighs that (pool, peer) pair again: pools × peers / 64 rounds, which is hours with thousands of pools. Meanwhile about 4096 / 64 = 64 liar chases fall due each round, which is the whole `ccPerRound` budget, and the due picks are taken in map order.

## Measured

An internal test: one peer's stated weights for 4096 pools through `ccStated`, then an honest peer's heavier stat. Result: **4096 chases kept, all the liar's; the honest chase not kept.** In a live node the rotation fills it at about 64 / number-of-peers pools a round, so more liar ids (verified peers) fill it sooner.

## Suggested fix (Red does not implement)

- Cap the chases per peer (for example ccMax / 16, or ccMax divided by the peers that answer weight asks), and when a cap is hit drop the chase of the peer holding the most.
- Spend the due slots per peer in rotation, not in map order, so one peer's chases cannot take a round.
- Retire a chase whose peer, after it has delivered its pages, is still stated above what the node computes (the `statedShort` signal), with a long back-off instead of the 64-check cap.

## Test to keep

One peer stating heavier on 4096 pools, then an honest heavier peer: assert the honest chase is kept and gets a due slot within two rounds.

## Resolution

Fixed by BLUE-089 (D343), as Black's C30:

1. **Shared by address range.** The peers of one range keep at most `ccMax/ccRangeShare` (512) chases. With the table full, a new chase takes the place of the one due last of the range holding the most, if that range holds more than the new chase's would with it (`ccEvictLocked`).
2. **Due in turn by peer.** `ccDue` takes due chases one peer at a time, each peer's oldest due first, from a peer that moves on each round.
3. **Only new pool entries reset a chase's wait** (with RED-200), and **each pool is weighed once** in the rotation.

The third suggestion (retiring a chase still stated above after its pages) is not taken: a chase still ends only on catch-up or when its peer goes (C29), and its wait already doubles to 64 checks.

Test: `TestBlue089ChasesAreSharedByRangeAndDueInTurn` (the liar keeps 512 of 4,096 pools; the honest chase is kept and gets a due slot in the first round).
