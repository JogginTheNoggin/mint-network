# BLUE-100: layered searches start near the tip and go back a segment at a time, and a finished one is not repeated on a reconnect

| Field | Value |
| --- | --- |
| Fixes | RED-221 |
| Branch | `claude/project-thread-fn4qce` (PR against `main`) |
| Base | `main` @ `d63b3c8` (Credit series round 80 Part A) |
| Code | `8b06bda` |
| Decisions | D511 |
| Review | No wire, byte-form, stored-format, setting or consensus change; no depth limit. Black B1 to B4: a pace and never an end (a segment that brings nothing does not end the search; it reaches the root, or this node counts the stated weight); a host mark that skips only a search that finished clean, for the same stated weight, within a time bound; every layer checked and counted as before. |

## Summary

- **New `pkg/p2p/layersearch.go`.** `searchLayers` replaces the two layered pagings from the pool root: D447's (a peer stated heavier, and its extension from this node's tip brought no pool entry) and D510's (a peer weighed after a held push, on this node's own tip at another weight, with no weight to beat). Each now starts `extMaxEntries` (64) pool entries before this node's tip (`stepBack`; a pool entry not held on the way gives the pool root, the whole history as before).
- **Segments.** The first segment pages from its start to the peer's end. When a segment ends (the reply says no more, or a page reaches the pool entry the segment stops at, `pageOn`), `segmentDone` finishes the search if it was started by a stated weight (D447) and this node now counts at least that weight, or if the segment started at the pool root. Otherwise the next segment starts twice as far back and pages only up to where the one before started. D510's search has no weight to reach, so it always goes to the pool root (B1). "Not heavier" from the peer finishes a search; "not from this entry" steps back as before and moves the segment's start with it.
- **Host mark.** `searchMarks` keeps, per (address range, series, pool), when the last search started, the weight the peer stated for it, and whether it finished clean (no pool entry new here and this node's weight unchanged). A search with the same stated weight is skipped while the last one finished clean less than eight check intervals ago (`layerSearchFor`). A search that did not finish (peer gone, retries spent, a page not followed, no room) leaves its mark unfinished, so the next one runs (B2). Loopback addresses are keyed by host without the port. At 4,096 marks the expired ones go; if still full, a search is not marked, so it is never skipped.
- The per-connection `tipWeighed` mark stays: it bounds only the weight ask, which is cheap; the history paging is what the host mark paces.

## Paths (Black B1 to B4)

- The two variant-2 pagings from the root (`extension.go`, D447; `weightask.go`, D510) go through `searchLayers`; no other variant-2 ask changes.
- B1: `segmentDone` (goal or root only). B2: `searchMarks.skip`, `begin`, `finish`. B3: items are taken by the same paths; no wire change. B4: tests below.

## Tests

- `TestBlue100ALayerDeeperThanTheFirstSegmentIsTaken` (B4 i): a history of 150 pool entries; the heavier node's one extra layer sits 100 back. The lighter node's search goes past its first segment and takes it.
- `TestBlue100TheBeat0SearchReachesThePoolRoot` (B4 iii): the lighter node's layer sits 140 back, in the segment from the root; the heavier node's D510 search reaches the root and takes it, and both end on the union.
- `TestBlue100AReconnectSearchesAgainOnlyWhenTheLastOneDidNotFinish` (B4 ii, Red's second test to keep): a raw peer pushes the node's tip, states it lighter and drops the connection before answering; on a reconnect the node searches again. After it answers "not heavier", three reconnects with the same stated weight are not searched, and one with another stated weight is.
- `TestBlue100ALayerOnTheTipIsTakenFromTheFirstSegment` (Red's first test to keep, one pool): 640 pool entries, one more layer on the heavier tip. The lighter node sends at most 4 extension asks (11 with a paging from the root).
- `TestC46LayersOnAHeldTipAreTaken` (D447) and `TestD510*` pass unchanged.

Each of these mutations makes a test fail: stopping after the first segment; the goal test inverted; skipping an unfinished search; ignoring the stated weight; no skip at all; starting from the root.

## Not done here

- Red's first test asked that both sides stay under 4 pages a pool. The heavier side's D510 search has no weight to reach and must reach the root (Black B1), so it pages the whole history once; the host mark keeps it from doing so again on each reconnect.
