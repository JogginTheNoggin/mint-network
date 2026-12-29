# RED-200: a peer that answers "not from" at the tip, and re-sends the held tip from the entry before, keeps the now-live chase paging forever

| Field | Value |
| --- | --- |
| Severity | Low. No fork. The regular check (C29, S6-21) now starts extension chases on its own, so RED-199's loop is live through another door. One peer that states a heavier weight keeps the node asking it at the full ask pace, forever, for every pool it is weighed on. It also bypasses the chase's doubling wait. Measured CPU is small (about 15 ms a second for each loop) and only that peer's ask pace is held, so the harm is waste, not denial |
| Label (triage) | **In-round** (proposed). It completes this round's RED-199 fix (D342), and the fix is small. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ ef1f825 (BLUE-089) |
| Found | Credit-series Round 52 Part B, on `main` @ `e44368c` (#708, C29 / RED-199 fix / D342) |
| Area | `pkg/p2p/extension.go` (`handleExtensionReply`: `ExtFollows` and `ExtNotFrom`), `pkg/p2p/creditask.go` (`chainAnswer`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What is wrong

The RED-199 fix follows `Last` only if it is the last pool entry this answer brought, on a chain from the anchor (`chainAnswer`, `extraLast`). But "brought" includes a pool entry the node **already holds**: `chainAnswer` runs before `AddPoolPage`, so a held entry sets `extraLast` like a new one. And a step back resets `back` after every page (`next.back = 0`). So a peer can loop like this:

1. The ask from the node's tip T gets **not from**. The node steps back 1, to T-1.
2. The ask from T-1 gets the pool entry T again (held, `Previous` = T-1, so on the chain), then `ExtFollows`, `More`, `Last = T`. `brought` is true, so `ccProgress` resets the chase's gap, and the node asks from T.
3. Go to 1.

Every reply is the first to an open ask, so it is free. Nothing in the chain is new, and the chase never ends: the peer's stated weight stays above the node's own.

## Measured

A node with 4 pool entries. `Extend` toward a verified raw peer that plays the loop above. Result: **240 asks in 10 s (120 pages, each bringing only the held tip), still going** when the test stopped. The node used about 150 ms of CPU over the 10 s. In the live build the regular check starts this from a weight reply (`ccStated`), with no `Extend` call needed.

## Suggested fix (Red does not implement)

- Follow `More` only if the page brought at least one pool entry this node did not hold before (progress), or only if `Last` was not held before the page. A page of only known entries ends the paging, and the chase picks it up when it is next due, with its doubling wait.
- Do not count such a page as progress for `ccProgress`, so the gap keeps doubling.
- Optionally, remember the anchors asked in one chain and never ask the same anchor twice in it.

## Test to keep

The liar above: assert at most 4 asks before the node waits for the chase to be due.

## Resolution

Fixed by BLUE-089 (D343), with the first two suggestions in this form:

1. **One anchor once a paging.** Each paging keeps the anchors it asked from (`extAsk.anchors`). `More` is followed to `Last` only if `Last` is not one of them, besides being held and the last pool entry the answer brought (RED-199). The liar's page from T-1 names T, asked from already, so the paging ends there; the chase asks again when next due. An honest paging moves on from a further entry each time, so a heavier history is still reached in one paging (C29).
2. **Only new pool entries are progress.** `ccProgress` resets the chase's wait only for a page that also brought a pool entry new here (`extAsk.fresh`, set in `takeCreditItemFree`), so the liar's chase keeps doubling its wait.

No wire change, no consensus change, no depth limit.

Test: `TestBlue089AHeldTipResentFromBeforeEndsThePaging` (at most 2×(2+log2 checks) asks over 15 checks; 239 with the anchors check off, 18 with a held page counted as progress).
