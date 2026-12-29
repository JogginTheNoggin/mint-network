# RED-203: the stated-form cache keeps every body it saw, and a copy, until 4096 entries, so large items sent once stay in memory

| Field | Value |
| --- | --- |
| Severity | Medium. No fork. But the P2 cache pins up to 4096 credit or pool entry bodies plus their stated copies (about 2× each) for as long as fewer than 4096 have been written since the last purge, idle or not. Entries can be whole frames (up to about 16 MiB). A peer at entry-weights 2 that repeatedly asks for extension pages over large held credit entries makes every answer a fresh encode, so a new cache entry, and the node keeps them all |
| Label (triage) | **In-round** (proposed). This round's new cache (ORANGE-084 P2, D347), and the fix is small. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 682bf64 (BLUE-091) |
| Found | Credit-series Round 55 Part B, on `main` @ `629271f` (#718, D347) |
| Area | `pkg/p2p/statedcache.go` (`statedCache.get`: `statedMax`, `statedFor`, `src`), `pkg/p2p/peer.go` (`writeLoop` → `statedItemOnce`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway internal test of `statedCache.get` |

## What is wrong

`statedCache.get` keys an entry by the body's address and length, and stores the stated form (`sm`, whose body is a new copy of the item plus its stat) and `src`, the original body, so that the address isn't reused. Stale entries (older than `statedFor`, 250 ms) are removed only when the map reaches `statedMax` (4096), and then all at once. Below that, nothing ever leaves. So the cache holds the last up-to-4096 entries written to any entry-weights-2 peer, and each holds the body twice, long after it was sent.

Each extension answer encodes its items afresh (`ce.Encode()`, `e.Encode()`), so every answer's items are new keys. The forced first pool entry and its credit entries go whatever their size (C28), so one large credit entry is enough for each answer.

## Measured

256 distinct 1 MiB bodies through `statedCache.get` with a copying `work` (as `statedItem` makes), then 1 s idle and a GC: **heap still +514 MiB, 256 entries kept.** The worst case is 4096 × 2 × the item size: 8 GiB at 1 MiB entries, and far more for entries near a whole frame. The attacker has to read what it asks for, so it pays about half the pinned bytes in bandwidth. The node keeps them all at no further cost, and an honest node serving large entries keeps them the same way.

## Suggested fix (Red does not implement)

- Bound the cache by bytes (for example 32 MiB of stated forms), not only by count, and evict the oldest first in O(1) (an arrival-order ring) on every insert, not only when full.
- Do not cache an item above a small size (for example 64 KiB). The P2 saving is for fan-out of small items, and a large one is cheap to work out again compared with its send.
- Drop entries older than `statedFor` on a timer or on each get, so an idle node keeps nothing.

## Test to keep

Through `statedCache.get`, 256 distinct 1 MiB bodies, then wait past `statedFor`: assert the heap retained by the cache is under the byte bound.

## Resolution

Fixed by BLUE-091 (D348), as suggested: an item above `statedItemMax` (64 KiB) is never kept; the forms kept are bounded by `statedBytes` (16 MiB) as well as `statedMax`; every insert drops the oldest first in O(1) amortized (the forms past `statedFor`, and those over a bound), and `retryExtAsks` sweeps the stale ones each second, so an idle node holds none for long.

Test: `TestBlue091StatedFormsAreBoundedInBytesAndAge`.
