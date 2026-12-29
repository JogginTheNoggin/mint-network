# RED-198: stated items are noted before any budget, and a full stats map is rescanned on every item, so unverified peers cost 10x CPU

| Field | Value |
| --- | --- |
| Severity | Medium. No fork. Any connection whose hello lists entry-weights 2, verified or not, can keep about one CPU core per connection busy with small type 90 frames. Plain items at the same rate cost about a tenth as much |
| Label (triage) | **In-round** (proposed). This round's new path (S6-10, D340), and the fix is small. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 0730041, b59bf47 (BLUE-088) |
| Found | Credit-series Round 51 Part B, on `main` @ `7820535` (#704, S6-10 / D340) |
| Area | `pkg/p2p/peer.go` (`dispatch`: type 90 goes to `noteStatedItem` first), `pkg/p2p/weightask.go` (`noteStatedItem`, `maxStats`, `statTTL`) |
| For Black | No consensus rule is touched. A stat is never counted |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What is wrong

`dispatch` sends every type 90 frame to `noteStatedItem` before the type checks, the budget and the item's own `Within` check. The comment there says "uncharged and bounded per peer". `noteStatedItem` then:

1. decodes the inner item and hashes it (`itemPoolAndHash`). It does this for any series the node runs. It never checks that the pool is held or that the peer is verified for the section;
2. once `p.stats` holds `maxStats` (4096), scans the whole map under `p.mu` on **every** new stat, looking for one older than `statTTL` (1 minute).

Inside a minute nothing has expired, so the scan finds nothing and the stat is dropped. The next frame scans all 4096 again. The scan costs O(4096) map iterations per frame, the frames are free, and the peer can send them at link speed. The inner item is then taken as its own type. A plain item over budget is dropped cheaply at `Within`, but by then the stat path has already done all of the above.

## Measured

A node holding a small pool, and 4 raw peers that follow nothing (never verified), list entry-weights 2, and don't read. Each peer sends 60,000 frames of about 150 bytes: one valid pool entry body with its nonce changed, so each hash is distinct and needs no work. Times are for the whole test process.

| Flood | Wall time | CPU |
| --- | --- | --- |
| plain type 13 pool entries | 0.29 s | 1.2 s |
| type 90, same entries, 4,000 distinct each (map never full) | 0.35 s | 1.5 s |
| **type 90, 60,000 distinct each (map full after 4,096)** | **2.6 s** | **12.1 s** |

That is about 45 µs of CPU for each frame past the first 4,096, which is about one core per connection for as long as it sends. Every connection stayed open, and nothing was charged or logged. With the unlisted inbound slots (8) plus any verified peers, a few cheap connections take every core.

## Suggested fix (Red does not implement)

- Never rescan on every frame. When the map is full, either drop the new stat without scanning until the oldest kept stat is due (keep its time, or a `nextSweep`), or keep stats in arrival order (a ring or list) and evict from the front in O(1).
- Note a stat only after its item passes the same gate as the item alone: the section verified, the item's budget (`Within`), and the pool held. Or charge type 90 as its item before decoding the inner body.
- Optionally, count the stats a peer sends that never match an entry, so a peer that floods them can be told apart.

## Test to keep

Flood one unverified entry-weights-2 peer with 20,000 distinct stated pool entries and assert the CPU per frame stays near that of the plain flood: for example, the time for frames 10,000 to 20,000 is under twice the time for frames 0 to 4,000.

## Resolution

Fixed by BLUE-088 (D341), with both suggestions:

1. **A stat is kept only past its item's gate.** `dispatch` unwraps type 90 and keeps the stat aside; the item goes through its own type checks and budget (`Within`), and the stat goes with it to the inbox; only once the item is taken for a pool held is the stat checked and kept (`keepStatedItem`), with the item's own hash, and only from a peer verified for the item's section.
2. **The oldest stat goes first, with no scan.** Stats are kept in arrival order (`peer.statQ`); at `maxStats` the oldest is looked at once and goes only if past `statTTL`, else the new stat is not kept.

A stat is never counted (B1.7). No consensus change.

Tests:

- `TestBlue088StatsGoOldestFirstWithNoScan` (unit: a flood of four times the bound past it costs about what the fill did)
- `TestBlue088AStatIsKeptOnlyPastItsItemsGate`
