# BLUE-089: a paging never asks from the same anchor twice, only new pool entries reset a chase's wait, and the chase table is shared by address range

| Field | Value |
| --- | --- |
| Fixes | RED-200, RED-201 (Black's C30) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `e44368c` (Credit series round 52 Part A) |
| Code | `ef1f825` |
| Decisions | D343 |
| Review | No wire change, no consensus change, no depth limit. Stated weights only order asks; the node selects on the weight it computes. A chase still ends only on catch-up or when its peer goes. |

## Summary

- **`handleExtensionReply`** (`extension.go`): each paging keeps the anchors it asked from (`extAsk.anchors`, shared by its asks through `next := *o`). `More` is followed to `Last` only if `Last` is held, is the last pool entry this answer brought (RED-199), and is not an anchor this paging asked from already. `ccProgress` runs only when the page also brought a pool entry new here (`extAsk.fresh`).
- **`takeCreditItemFree`** (`credititems.go`): a pool entry of a chain answer taken new here (`taken`) marks its extension ask fresh (`peer.extFresh`). `askExtension` and the retry path clear `fresh` for each ask sent.
- **`ccStated`** (`creditcheck.go`): chases are counted by the peer's address range (`ccState.rng`, `creditChecks.per`, `ccDropLocked`). A range keeps at most `ccMax/ccRangeShare` (512). With the table full, `ccEvictLocked` drops the chase due last of the range holding the most, if that range holds more than the new chase's would with it.
- **`ccDue`** (split from `creditCheck`): due chases by peer, oldest due first, taken one peer at a time in turn from a peer that moves on each round, up to `ccPerRound`.
- **`creditCheck`**: each pool is listed once in the weigh rotation, however many tips of it are held.

## Tests

- `TestBlue089AHeldTipResentFromBeforeEndsThePaging`: a liar answers "not from" at the tip and re-sends the held entries up to the tip with `More` and `Last` = tip from any entry before. Over 15 checks it is asked at most 2×(2+log2 checks) times.
- `TestBlue089ChasesAreSharedByRangeAndDueInTurn` (internal): a liar stating heavier on 4,096 pools keeps 512; an honest peer's chase is kept and gets a due slot in the first round; with the table full of other ranges, a new range's chase takes a place; range counts match the chases kept.
- `TestC29*`, `TestS608*` and `TestD342*` pass unchanged.

Each of these reverts makes a test fail:

- no anchors check (239 asks in 15 checks);
- a page of held entries counted as progress (18 asks);
- no range share;
- no eviction when full;
- due chases taken a peer at a time to the end.

Not covered by its own test: the weigh rotation listing each pool once (a list built from held tips; it changes only how often a pool with several tips is weighed).
