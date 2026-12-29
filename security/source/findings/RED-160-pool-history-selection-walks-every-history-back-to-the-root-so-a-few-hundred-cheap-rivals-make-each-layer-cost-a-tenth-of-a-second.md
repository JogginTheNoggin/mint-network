# RED-160: Pool history selection walks every history back to the root, so a few hundred cheap rivals make each layer cost a tenth of a second

| Field | Value |
| --- | --- |
| Severity | Low now, medium to high once step 4c-2 wires it in. Every layer taken in a pool runs a `Reselect` that costs (number of tips) × (height). A few hundred rival tips at the minimum entry strength make that 117 ms per layer at height 20,000, and it grows with both |
| Status | fixed |
| Found | Credit-series Round 6 Part B, on `main` @ `e62d677` (D248, step 4c-1) |
| Area | `pkg/poolhist/poolhist.go` (`after`, `Weight`, `WeightOf`, `consider`, `Reselect`, `Prune`, `at`) |
| Fixed by | `claude/project-thread-ggo8dt` @ db3b4a21 (BLUE-057) |
| For Black | Not a rule. No depth limit and no cap that refuses a heavier history is asked for. Only how the weights are summed. D247 took ORANGE-061 P6 as "selection keeps a running weight per pool history", but each node keeps only its own(p), not the history's sum. |

## What is wrong

Each node caches its own own(p), but every weight question is answered by `after(fork, tip)`, which walks parent links from the tip to the fork and adds them up:

- `Weight()` and `WeightOf()` walk the whole history: O(height).
- `consider(n)`, run on every pool entry added off the selected tip, walks both branches after the fork. For a rival at the root, that is the whole selected history.
- `Reselect()`, which the caller runs after **every** layer it takes in (`Touch` and then `Reselect`), looks at every leaf. For each leaf it walks `after(f, n)`, `after(f, p.tip)` and `after(nil, n)`. That is O(tips × height).
- `Prune()` computes `after(nil, n)` for every leaf too.

Pool entries off the tip also cost the node a full roll of the head table. `Add` runs `at(parent, …)`, which rolls the table back from the selected tip to the fork, forward along the rival path, checks the entry, then rolls the rival back and the selected history forward again. Each step is a `poolentry.Check`, which hashes each included credit entry again. For a rival at the root, that is about 2 × height checks per pool entry added.

A rival pool entry costs its maker one hash at the minimum entry strength: 2^12 on the testnet, 2^20 on the default series. An attacker with a few hundred such entries forking at or near the root makes every honest layer in that pool cost the node (tips × height) work. There is no depth limit, rightly, so a rival at the root is always allowed. Top-K pruning (G10.5) bounds the tips only after `Prune` runs, and `Prune` pays the same walk.

## How I checked it

A throwaway test (copy kept by Red) on the example series (minimum entry strength 0) builds a selected history of 20,000 empty pool entries. Empty entries make each step cheap, so real entries with credit entries cost more:

```
Weight():                                      0.37–0.46 ms each
a rival chain from the root, 50 entries:       11–12 ms per Add
Touch + Reselect, with that chain held:        1.3 ms each
… plus 200 one-entry rivals at the root:      117 ms per Touch + Reselect (20,250 held)
```

All of these grow linearly with the height. The last one also grows linearly with the number of tips. At height 100,000 with 1,000 tips, it would take seconds per layer, by extrapolation.

## Suggested fix (Blue's call)

- Keep a cumulative weight per node (the weight from the root to here), so `after(f, n) = cum(n) − cum(f)`. A layer on a target changes own(p) of the nodes in `byTarget`, which changes `cum` for all their descendants. Use a structure that supports that, such as the branch sums or Fenwick tree the pool-wide `pkg/history` keeps today (G10.7), or a dirty mark per subtree recomputed once per `Reselect`.
- In `Reselect`, look only at the tips whose weight changed since the last call (the descendants of touched nodes), not every leaf.
- For `Add` off the tip, charge the rollback to the sender, as the pool-wide engine does with the revert budget (RED-011, D111), when step 4c-2 wires this in. Or keep head table checkpoints every N selected entries, so the roll back to a deep fork starts from the nearest one.
- Keep a test: with T tips and height H, `Touch` + `Reselect` costs O(T + log H), not O(T × H).

## Not tested

Pool entries holding credit entries, which make each step of the walk and the roll dearer. The engine's use of this comes in step 4c-2.

## Resolution

Fixed by BLUE-057 (D249):

- `pkg/poolhist` keeps its pool entries as branches, each with a Fenwick tree over own(p). A history's weight, the weight after a fork and the fork itself take a few steps per branch on the way; a layer adds to O(log n) sums. `Weight`, `WeightOf`, `consider` and `Reselect` walk no history.
- A set of the held histories' tips is what `Reselect` and `Prune` look at, so a layer costs O(tips × branches × log n), not O(tips × height).
- `RollCost(prev)` gives the roll `Add` makes for a pool entry off the tip, for step 4c-2 to charge to the sender (as RED-011, D111). ORANGE-062 P1, moving the table only when asked, is Grey's to adopt and fits with this.
- Tests: `TestBlue057LayerCostFlat` (height 10,000, 100 rivals at the root: 25 ms a layer on the old code, 35 µs now) and `TestBlue057WeightsMatchTheSum` (random forks, layers and prunes against sums from the tally).
