# RED-161: A credit chain has no roll cost and no bound, so cheap rivals deep in a long credit make every later entry replay the whole credit

| Field | Value |
| --- | --- |
| Severity | Low now (a library, nothing calls it yet), medium once step 4c-2b wires it in. Each rival credit entry far behind the head makes the next honest entry revert and re-apply the whole branch between them, and the chain holds every rival for good |
| Status | fixed |
| Found | Credit-series Round 7 Part B, on `main` @ `386e322` (D251, step 4c-2a) |
| Fixed by | `claude/project-thread-ggo8dt` @ 97a035c1 (BLUE-058) |
| Area | `pkg/creditchain/creditchain.go` (`Add`, `View`, `moveTo`, `Drop`) |
| For Black | Not a rule. No depth limit, and no cap that refuses a heavier history, is asked for. Only that the cost is reported so 4c-2b can charge it, the same way D250 did for pool histories, and that held rivals have a bound the node chooses |
| Tested | Yes, on the example series (minimum entry strength 0) |

## What is wrong

`Chain` keeps one `state.State` that stands after one entry (`cur`). `Add(e)` and `View(at)` both call `moveTo`. That reverts every entry from `cur` back to the fork, then applies every entry forward to the target. This is the same design as the pool history head table (D250).

D250 and BLUE-057 made `poolhist.Pool` report this work as `RollCost(prev)`, so the engine can charge it to the sender (RED-011, RED-160). `Chain` has no such method:

1. **The roll is not reported.** A credit entry whose previous entry is near the credit root, sent while the state stands at a head H entries deep, costs H reverts. The next honest entry on the head then costs H applies. Each one is a `state.Revert` or `state.Apply` over that entry's transactions. Nothing tells the caller how much work the entry caused, so 4c-2b cannot charge it.
2. **Rivals are free to make, apart from the entry hash.** A credit entry after the first may hold no transactions: an empty entry after any held entry is valid. Re-using an honest transaction with another nonce is valid too, and this includes the first entry's claim. So anyone can make rivals at any depth of any credit without a key, for one hash at the minimum entry strength each.
3. **Nothing is ever let go.** `Drop` removes only a leaf, and only when asked. There is no top K, no holder count and no prune. Every rival `Add` takes stays in `nodes` until the caller drops it.
4. **`depth`, `fork` and `onPath` walk parent links.** This costs O(depth) even when no state moves. It is cheap next to the state work, but it is paid on every `Drop` and every off-head move.

## How I checked it

These were throwaway tests in `pkg/creditchain`, removed after the run. On the example series:

| Setup | Result |
| --- | --- |
| A claim, then 20,000 empty entries | Each one taken |
| 200 pairs of (an empty rival after the claim, then one honest entry on the head) | 2.48 ms per pair, and 20,401 entries held at the end. Every rival was kept |
| `View(claim)` then `View(head)`, repeated | 2.56 ms per pair |
| A rival first entry that re-uses the honest claim with another nonce | Taken |
| A claim, then 5,000 entries that each hold one payment, then 100 pairs of (empty rival after the claim, honest payment on the head) | 2.2 ms per pair |

Cost grows linearly with depth and with the number of transactions in the branch walked. A long-lived credit with many payments is the expensive case. Each attacker entry costs its maker one entry hash: 2^12 on the testnet, 2^20 on the default series. Each one costs every node that takes it about 2 × depth state steps.

`credit.Check` only reads the view. A refused entry leaves the state where `moveTo` put it, at the entry's previous entry, which is still a correct state. So the guarantee that "the state is the same as before" holds in content but not in position: the next honest `Add` pays the roll back.

## Suggested fix

These are suggestions only. Red does not build fixes.

1. **Add `Chain.RollCost(prev) uint64`,** the same shape as `poolhist.Pool.RollCost`. It counts the entries from `cur` back to the fork plus the entries from the fork to `prev`, with no walk if the depth is cached on the node. 4c-2b charges it under Black's C6 next to the pool's roll cost. Weighting it by the number of transactions in the branch would be closer to the real cost.
2. **Cache each node's depth** when it is added, as `poolhist` now caches height. Then `fork` and `RollCost` need no first walk.
3. **Give 4c-2b a bound on held credit entries per credit,** as a settable node policy with a floor and a ceiling. For example, keep the entries on the credit's head in each held pool history, plus the heaviest K rivals, and drop the others with `Drop` from the leaves. The chain can stay policy-free if the engine does this, but D251 should say who does it. Dropping a rival never refuses a heavier history, because a dropped entry can be fetched and added again when a heavier pool history names it.
4. **Optionally, check a refused entry without moving the state for good:** move back to the old `cur` after a refusal, or charge the roll even when `Add` refuses. Otherwise a refused entry still costs the node a full roll.
5. **Add a regression test:** a long credit, a rival near the root, then an entry on the head. It should check that `RollCost` reports about 2 × depth, and that held entries stay under the policy's bound once the engine prunes.

## Resolution

Fixed by BLUE-058 (D252):

- `Chain.RollCost(prev)`: the state steps (entries and transactions) from where the state stands to after `prev`. Each entry keeps its depth and steps from the root, so no state is walked. D252 says the engine charges it in 4c-2b under Black's C6, taken or refused.
- `Chain.Prune(keep)` and `Leaves()`: the engine keeps the entries a held pool history or the pending credit entries name and prunes the rest with its pool histories; a dropped entry is fetched again when a heavier history names it, so this only delays. No separate setting: the kept histories and the pending set are already bounded.
- `Drop` and `fork` use the kept depth.
- Test: `TestBlue058RollCostAndPrune` (2,000 entries deep: the roll back to the claim and forward again, 20 rivals pruned with the state standing on one, the credit going on after, and RollCost against a count along the tree at random).
