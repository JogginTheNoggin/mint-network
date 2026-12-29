# BLUE-101: layered search marks are keyed on what this node holds, never on the weight a peer states

| Field | Value |
| --- | --- |
| Fixes | RED-222 |
| Branch | `claude/project-thread-fn4qce` (PR against `main`) |
| Base | `main` @ `8031813` (Credit series round 81 Part A) |
| Code | `04eddf0` |
| Decisions | D521 |
| Review | No wire, byte-form, stored-format, setting or consensus change; no depth limit. Black R1 to R6: marks keyed on this node's selected tip and own weight per (range, series, pool, branch); a stated weight may reopen a mark, never hold a skip; a skip never refreshes a mark; only the layered search is skipped; B1 unchanged. |

## Summary

- **The gap (RED-222).** D511's mark skipped a repeat only for the same stated weight, which the peer picks. With D518's weigh every 10 s, a peer re-pushing the node's tip with a new weight each time got a layered search to the pool root every 10 s per pool.
- **One mark per branch** (`searchKey.heavier`): D510's search (no goal) and the heavier one (D447, goal = the stated weight) each have their own mark per (address range, series, pool).
- **What keeps a skip** (`searchMarks.skip`): the last search there finished, it started less than `layerSearchFor` ago, and this node's selected tip and own weight are what that search left them (`finish` now stores them). A raise of this node's weight (new layers from any peer) or a tip move always searches again. Then:
  - D510's branch is skipped if the search was clean, whatever the peer states now (R2).
  - The heavier branch is skipped if the search ended without this node counting its goal (the stated weight not backed down to the pool root), whatever is stated now; if it reached its goal, unless the peer now states more than it did (R3).
- **Unfinished searches never skip**, and a finish is matched to its search by a number, so an older search cannot close a newer mark.
- **A skip only reads** (R4): `begin` is the only place a mark's time is set, so a mark lapses `layerSearchFor` after its search started, whatever is pushed meanwhile.
- Only `searchLayers` reads the marks (R5). The chase, the extension and weight asks, the regular check, the C44 sweep and B1's segments are unchanged.

## Tests

- `TestBlue101SearchMarkRules` (internal, R1 to R4): a new lighter stated weight does not reopen a clean lighter mark; a raise of own weight or a tip move does; skips each second for 59 s leave a 60 s mark to lapse at 60 s; a lighter search that brought something keeps no skip; an unbacked heavier mark holds against a higher stated weight but not against a raise of own weight; a reached heavier mark reopens only for a higher stated weight; an older search's finish leaves a newer mark open; ranges and branches are apart.
- `TestBlue101AnUnbackedHeavierWeightIsSearchedOncePerBound` (R6 ii, iii): a raw peer states a heavier weight it does not back; the D447 search reaches the root without counting it; three reconnects stating ever higher weights get no layered ask inside the bound; after this node gains a layer, the next one is searched at once.
- `TestBlue100AReconnectSearchesAgainOnlyWhenTheLastOneDidNotFinish` (R6 i, updated): after a clean D510 search, reconnects with the same or another lighter stated weight get no search inside the bound; one after this node's own weight rose does. The test uses reconnects rather than a 10 s re-push: the mark is the same either way, and it saves over 30 s of suite time.
- The BLUE-100, D447 (`TestC46LayersOnAHeldTipAreTaken`), D510 and D518 tests pass.

Each of these mutations makes a test fail: an unbacked heavier mark reopened by a higher stated weight; no check of own tip and weight; the lighter mark keyed on the stated weight again (the old behaviour); a skip that refreshes the mark; every heavier search counted as reached.
