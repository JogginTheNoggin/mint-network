# RED-204: a page asked with limit 0 waits for Last to chain back in one step, so when its reply comes first the paging stops after one page

| Field | Value |
| --- | --- |
| Severity | Low. No fork, and a liar gains nothing from it. But the regular check and the weight-reply chase both ask with limit 0. Whenever a page's reply arrives before its items are taken (the case C32 and D346 exist for: items go through the inbox, the reply does not), the next page is never asked. The paging stops at extTTL, and the chase waits its gap before the next page, so catch-up on a loaded node falls to about a page per check |
| Label (triage) | **In-round** (proposed). This round's C32 check; the fix is one line. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 682bf64 (BLUE-091) |
| Found | Credit-series Round 55 Part B, on `main` @ `629271f` (#718, C32 / D347) |
| Area | `pkg/p2p/extension.go` (`pageWaiting`: `chainedFrom(hd, w.from, w.last, int(w.next.limit))`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What is wrong

`pageWaiting` asks the next page only if `chainedFrom(hd, from, last, int(w.next.limit))` holds, that is, if Last reaches the anchor within `limit` Previous steps. `chainedFrom` walks `max(n, 1)` steps. An ask with limit 0 means "as many as the peer sends", which the answerer holds to `extMaxEntries` (64). So with limit 0 only a one-entry page passes, and any longer page fails the check and waits until extTTL, when the paging stops.

`creditCheck` (due chases) and `handleWeightReply` both open asks with no limit, so this is the live path.

## Measured

A node holding one pool entry of a 12-entry history uses `Extend` toward a raw peer that serves pages of 3, sending each reply 50 ms before the page's items:

| limit | Asks in 5 s | Tip taken |
| --- | --- | --- |
| 3 | 4 (the whole history) | yes |
| **0** | **1** | **no** |

## Suggested fix (Red does not implement)

- Walk the answerer's real bound: `n := int(limit); if n == 0 || n > extMaxEntries { n = extMaxEntries }`, as `handleExtensionAsk` does.

## Test to keep

The test above with limit 0: assert the whole history is taken within a few seconds.

## Resolution

Fixed by BLUE-091 (D348), as suggested: `pageWaiting` looks within `extLimit(limit)` steps, where limit 0 or above 64 is `extMaxEntries` (64), the same `extLimit` that `handleExtensionAsk` now answers with.

Test: `TestBlue091ALimitZeroPageWaitsForAWholePage`.
