# RED-199: an extension reply may name any held pool entry as Last, so a peer keeps the node paging forever

| Field | Value |
| --- | --- |
| Severity | Low, and dormant today. No production code calls `Host.Extend` or `Host.Weigh`. Once auto-use does, one peer can keep an extension chase going forever, paced by the ask pace, and each of its answers may carry up to `extMaxItems` (4096) items taken as requested, so uncharged |
| Label (triage) | **Backlog** (proposed). Fix before anything calls `Extend` or `Weigh` on its own. Grey decides; Black may override |
| Status | fixed (Grey R71 A, D391, D392) |
| Found | Credit-series Round 51 Part B, on `main` @ `7820535` (#704, C28 / S6-09 / D340) |
| Area | `pkg/p2p/extension.go` (`handleExtensionReply`, case `ExtFollows`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What is wrong

C28 made the answerer put only a sent pool entry in `Last`. The asker, though, checks only that `rep.Last` is not zero, is not the anchor, and is held here (`hd.PoolEntry(rep.Last)`). It never checks that `Last` came in this answer, or that it lies after the anchor. So a peer that answers `ExtFollows`, `More = true` with `Last` alternating between two pool entries the node already holds (its own history, which the peer can read from it) sends the node to and fro between them for as long as it likes. Every reply is the first reply to an open ask, so it is free (`claimExtAsk`). Every answer may also bring up to 4096 items that `extAnswer` takes as requested.

## Measured

A node with 4 pool entries, `Extend` toward a verified raw peer at a page of 1. The peer answers every ask `ExtFollows`, `More`, with `Last` = hist[0], or hist[1] when the anchor is hist[0]. Result: **240 asks in 10 s, still going** when the test stopped (the ask pace was the only limit). The chase never ends on its own.

## Suggested fix (Red does not implement)

- Go on from `Last` only if it is a pool entry that came with this ask's request id (track the pool entries `extAnswer` took for the rid), and only if its `Previous` chain reaches the anchor within the page.
- Or bound a chase: stop when a page brings no pool entry this node did not already hold, or after the pages that the stated weight minus the computed weight can justify.

## Test to keep

The liar above: assert the node stops after at most two asks.
