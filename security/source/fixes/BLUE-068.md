# BLUE-068: an ask by hash looks in one pool, and items not taken leave no pool

| Field | Value |
| --- | --- |
| Fixes | RED-176 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `578f511` (Credit series round 17 Part C) |
| Code | `7f81b52f` |
| Decisions | D279 |
| Review | No consensus change. What an ask is answered with, and what a node takes, are unchanged. |

## Summary

- **An index from hash to pool (RED-176.1, .2).** Each `creditpool.Series` keeps `creditAt` and `poolAt`, filled when a chain takes a credit entry and when a pool's histories take a pool entry. `CreditEntry` and `PoolEntry` look in the one pool the index names, under the version's lock for one lookup, so an ask's cost no longer grows with the pools touched. `Prune` keeps the index to what the pools hold, and a lookup that finds its entry gone drops it. The design is Orange's prototype in ORANGE-073.
- **Items not taken leave no pool (RED-176.4).** `dropIfEmpty` forgets a pool made for a call that took nothing: an orphan credit or pool entry waiting on an ask, one over budget, an invalid one, a credit entry of another pool, a layer on a target not held, and the reads `Selected` and `AtHead`. The empty chain such a call made is dropped too.
- **Not built:** charging an ask per hash (RED-176.3). With the index an ask costs microseconds whatever it names. The reason is in D279.

## Tests

`pkg/creditpool/blue068_test.go` has three tests:

- `TestBlue068AskLookupIsIndexed`: every held credit and pool entry is found from its pool; a rival credit entry the Prune lets go leaves the index and is no longer found, and what it keeps still is.
- `TestBlue068ItemsNotTakenTouchNoPool`: orphans, a pool entry waiting on its credit entry (alone and as a page), a layer on a pool entry not held, a credit entry of another pool, and the two reads, over 64 pools, leave no pool. A pool holding a credit entry stays.
- `TestBlue068AskLookupDoesNotGrowWithPools`: 64 lookups of hashes not held cost about the same beside 16,384 pools as beside 16. Before, 16 µs became 31 ms.

Each test fails if its fix is reverted. These five reverts were each checked:

- not indexing a credit entry;
- not indexing a pool entry;
- not dropping a pruned credit entry from the index;
- not dropping an empty pool;
- the old scan over every pool.
