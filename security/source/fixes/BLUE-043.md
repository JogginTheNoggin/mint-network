# BLUE-043: The targeted top-up cannot be kept paging; the layers view holds the lock only to copy nonces

| Field | Value |
| --- | --- |
| Fixes | RED-128 (low), RED-129 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `480eba0` (Source Round 42 Part C) |
| Code | `5109a9e` |
| Decisions | D212 |
| With | ORANGE-052 (#387): its numbers for the layers view, and its proposal 2, which is the RED-129 fix. Its proposal 1 is left for Grey. |
| Review | No consensus change. Not yet reviewed by Black or White (none this round). |

## Summary

- **RED-128.** A layers by arrival page shorter than the least of the
  count asked, 16 and the layers there are is false; a page that repeats
  a nonce is false; 8 pages in a row with nothing new drop the gap, so
  the walk is reached.
- **RED-129.** `watch.LayersOf` copies only nonces under the lock, keeps
  the strongest `limit` in a heap outside it and makes views only for
  those. Lock time at 200,000 layers: 57 to 81 ms before, 4 to 5 ms now.

## Consensus

None.

## Tests

- `pkg/p2p/blue043_test.go`: `TestBlue043ArrivalPagingEnds` (all three cases time out at 478 pages on the code before the fix)
- `pkg/watch/blue043_test.go`: `TestBlue043LayersViewBounded` (fails on the code before the fix on the bytes a layer: about 290, now about 140)
