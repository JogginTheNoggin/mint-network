# RED-196: the retake hold-back and per-stater share are keyed on the node id a peer picks, so a new id on each reconnect skips both

| Field | Value |
| --- | --- |
| Severity | Low. No fork, no crash, nothing passed on. But the bounds D334 adds for RED-195 do not bind a peer that reconnects. Node ids are free: the hello's `NodeID` is any 32 bytes the peer picks. Changing it brings the whole dropped set back on probation and makes the node do about four times the retake work (signature check, `PruneSome`, a `versions.json` write per judging) |
| Label (triage) | **In-round** (proposed). This round's fix (D334) is what it gets around, and moving the key is a small change. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 3b47900, c433061, 58efac1 (BLUE-086) |
| Found | Credit-series Round 48 Part B, on `main` @ `f04b5ba` (#694, D334, D335 / C24) |
| Area | `pkg/p2p/retakeprobe.go` (`backKey{bid, from}`, `until`, `per`, `roomOr`, `holdBack`, all keyed by `p.id`), `pkg/p2p/peer.go` (`p.id = theirs.NodeID.String()`), `pkg/p2p/batchask.go` (`versionsLater`) |
| For Black | No consensus rule is touched. Selection reads no stated weight |
| Tested | Yes. The throwaway end-to-end loop from RED-194 and RED-195, with and without a new identity |

## What is wrong

D334 bounds a lying stater in two ways:

1. **A hold-back per version and stater.** After a retake is judged with its layers ask left stale, that stater's stated weight cannot take the version again until a doubling wait has passed.
2. **A share of the probation slots per stater**, at most `retakeProbeMax / 8` (512).

Both are keyed by `from`, which is `p.id`, the hex of the hello's `NodeID`. The peer chooses that, and nothing ties it to anything. A peer that reconnects with a new `NodeID` gets:

- no hold-back on any version. `roomOr(bid, newID)` finds no `until` entry, so the next versions reply's stated weight takes back at once versions that were just judged and dropped;
- a fresh 512-slot share, and a fresh `retakeRoom` window of 64.

Its old probations are not tied to the new id either. Once the old connection is gone they are neither `slow` nor `stale`, so they are judged on time with no hold-back left behind.

Several connections at once, one per identity, take several shares. Eight take all 4,096 slots, which is the case D334's share was meant to rule out.

## Measured

Same setup as RED-194 and RED-195: 80 issuer-signed versions of batch 1, pruned to 5 held and 75 dropped, with `retakeWait` 10 s. The peer pushes a dropped version every 0.5 s, answers versions asks with 8 dropped versions stated `0x7fffffff` with More set, and never answers layers asks. Each run lasts 120 s.

| Peer | Versions asks | Retakes | Dropped again | Held max | Held mean after 30 s | Held at end |
| --- | --- | --- | --- | --- | --- | --- |
| One identity | 10 | 72 | 17 | 69 | 57 | 60 |
| New identity every 15 s (8 in all) | 55 | **289** | **214** | **80** | **74** | **80** |

With new identities, the hold-back never applies. The node judges and drops 214 retakes and takes each one back right away, so the whole dropped set stays held.

The one-identity row also shows that RED-195's holding is still mostly there: 57 held on average against a base of 5. That is because a layers ask still waiting in the queue keeps the version `slow` (kept on purpose in D334). It is not filed again here.

## Suggested fix (Red does not implement)

1. **Key the hold-back on the version alone**, or on the version and the stater's address range (`remoteRange(p)`) or tracker key (`p.key`, by IP), not the node id. A version judged with its layers left stale then waits out its backoff whoever states it next. The fact that honest staters may still retake it is what `PruneSome` already decides by the node's own weight.
2. **Count the probation share per address range**, the same way the book's `PerRange` and the ranking's range rules do, so new identities from one range share one budget.
3. Optionally, keep a gone peer's probations counted against its range until they are judged.

## Checked and not found

- `versionsLater` keeps one want per peer and batch number, and dates it ahead so a push starts no second ask. The re-asks are paced and stop once the peer is gone. With many identities, each one's wants are bounded by its batch numbers and end with its connection.
- The `placeMu` priority placement fix: it is taken before any peer's `mu` and released after `setCategory`, with no node call that takes `placeMu` again. No deadlock was seen in the runs.
- `holdBack` and `until` are bounded at `retakeProbeMax`, with entries that have passed cleared first.

## Resolution

Fixed by BLUE-086 (D336), with all three suggestions, and Black's early-read condition C25:

1. **The hold-back is per version and the stater's address range** (`remoteRange`), not node id. New ids from the held range wait out the backoff. Peers in other ranges are not held back, so one liar cannot keep a version from everyone (C25). A peer refused by the wait is asked for the versions again once it ends (C24).
2. **The share is per address range**, so new ids from one range share 512 slots.
3. **A gone stater's probations count against its range** until judged. A stater that leaves without answering its layers ask leaves the version held back for its range.

**Also (C25):** other peers that state a version heavier while it is on probation are noted. If the stater brings no weight, the version's batch layers are asked of one of them before it is judged. They are noted one per address range.

**Also (C25.1):** every peer that states it heavier during probation, noted or not, is asked for the versions again once the probation is judged, so a drop does not end its want.

`retakeRoom` stays per connection; the range share and the range's hold-back bound it.

Tests:

- `TestBlue086ALiarFirstCannotKeepAHeavierVersionOut`
- `TestBlue086AnHonestStaterNotNotedIsAskedAgainAfterTheDrop`
- `TestBlue086OtherStatersAreOnePerRangeAndAllAskedAgain`
- `TestBlue086AHeldBackVersionWaitsForEveryStaterAndIsAskedAgain`
- `TestBlue086AStaterThatLeftLeavesTheVersionHeldBack`
- `TestBlue085WhatOneStaterHoldsOnProbationIsBounded` (new ids from one range; the held range only)
