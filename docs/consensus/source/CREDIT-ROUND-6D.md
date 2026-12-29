# Credit-series Round 6, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 6 as it stands for Part D:

- `main` at `e62d677`:
  - #495 (D247): ORANGE-061 decided, and step 4c split into two parts;
  - #496 (D248): step 4c-1, `pkg/poolhist`. This holds the pool
    histories of one pool, chooses the selected one, switches between
    them, and counts holders per tally target.
- Red's PR #497 (RED-160: selection walks every history back to the root).
- Blue's PR #499 (BLUE-057, D249: branch Fenwick sums, a set of tips,
  and `RollCost`).
- Orange's PR #498 (ORANGE-062: the head table moved only when asked, a
  running weight for the selected history, and `Reselect` only after a
  layer off it).

**Result: 9 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Step 4c-1 matches TE 5, 5.1 and 5.4 and the head root addendum.**
  - The selected history changes only to one with strictly more weight
    after the fork. On a tie the held history stays, and there is no
    depth limit.
  - A switch rolls the head table back to the fork and forward along
    the rival, checking every pool entry again.
  - Displaced transactions are sorted into unchanged, carried or void,
    in their old order.
  - **C5 is met.** `Tally.Hold` and `Release` count holders per target,
    and the tally forgets a target only at its last holder. D248's tests
    show both cases Black asked for.
- **`RollCost` (#499) is safe as written,** which was the coordinator's
  question. It is only a number: how many pool entries the head table
  would be rolled over to check a pool entry off the selected tip. Today
  nothing charges it, refuses anything because of it, or drops anything
  because of it. It never enters selection, and `Add` takes the entry
  whatever it returns. **Its use in step 4c-2 needs condition C6:** the
  charge may delay a pool entry, never refuse or drop it.
- **Red, Blue and Orange change speed only.** Blue's Fenwick sums and
  Orange's running weight give the same weights exactly. Both PRs have a
  random test that compares against sums worked out from scratch, and
  Black read both against the definition. Orange's "Reselect only after a
  layer off the selected history" is sound: a layer on a pool entry, a
  credit entry or a tid of the selected history either adds the same
  weight to a rival that shares it, or adds only to the selected
  history, so neither can make a rival heavier after its fork.
- **#498 and #499 both rewrite most of `pkg/poolhist` and will
  conflict.** Both are clear. Grey picks how to combine them.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `poolhist`, `tally`, `poolentry`, `credit`, `engine` and
  `p2p` pass on both. Black's step 2 id tests still pass, so the series,
  batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #495, D247: ORANGE-061 decided; step 4c in two parts | clear | P1, P3 and P4 are speed and lifecycle. P2 is merged in BLUE-056's form (both give the same sums). P7 is `Forget` under C5 |
| 2 | #496, D248: selection by strictly more weight after the fork | clear | TE 5.1 ("ties keep the held history", "a rival faces the history's growth") and TE 5.3: compare the weight after the fork, no depth limit. A history's weight is the sum of own(p) from the tally (TE 5) |
| 3 | #496: among several rivals that each beat the held history, take the heaviest in total, then the lower tip hash | clear | Any rival that beats the held history after its fork is heavier in total, so the rival taken is the heaviest history held, as TE 5 asks. The lower tip hash only breaks an exact tie between two rivals that both beat the held one, a case where the design leaves the held history no claim. Choosing deterministically helps nodes agree and adds no rule about validity |
| 4 | #496: checking a pool entry against the head table after its own previous, and switching | clear | TE 4.2 rule 2 and the addendum's rules 2 and 3 are checked for every pool entry, off the tip too (B1.6). A switch rolls back with undo records and applies the rival, as TE 5.4 says. A credit entry's validity depends only on its credit's chain before it, so checking it once is right (TE 5.4: "credit entries already checked are known by hash") |
| 5 | #496: `Sort` into unchanged, carried or void | clear | TE 5.4's three states, in old order. A transaction carried earlier counts as pending for later ones, so one that spends a carried transaction's portion waits rather than being voided. That matches TE ("void" is only a portion spent in the new history, or created by a void transaction) |
| 6 | #496: holder counts (`Hold`, `Release`) | clear (C5 met) | A pool holds each pool entry, each credit entry included and each tid, once per including pool entry. The tally forgets only at the last holder. The tests cover a tid with an expired pending copy and a credit entry copied into a pruned rival |
| 7 | #496: `Prune(keep)` | clear, with C6 | Storage policy (G10.5). A history that beats the selected one after its fork is heavier in total, so it ranks first and survives any `keep` of 1 or more. With `keep` 0, or if `Prune` runs while a `Reselect` is owed, it could drop such a history. The history is fetched again later, which is lack of information, but it should never happen. See C6 |
| 8 | #497, RED-160 (finding only) | clear | Speed: with no depth limit, cheap rivals made selection cost tips × height. Not a rule |
| 9 | #499, BLUE-057, D249: branches with a Fenwick tree each, a set of tips, and `RollCost` | clear, with C6 for 4c-2 | The Fenwick sums give the same `cum` (the root-to-entry weight) as the walk. `after(f, n) = cum(n) − cum(f)`, with f an ancestor of n, so the difference is never negative. `fork` by branch finds the deepest shared branch first and so returns the last shared pool entry. When an own(p) rises, `Touch` adds the difference, and if one ever falls the branch is summed again. The new `Prune` stops at any shared pool entry, which always has a child left. `RollCost` is a count read from heights and the fork. It doesn't touch selection, and nothing uses it yet |
| 10 | #498, ORANGE-062: the head table moved only when asked, a running weight for the selected history, and `Reselect` only after a layer off it | clear | `moveTo` rolls back to the fork of where the table stands and the target, then applies forward, checking every pool entry, and `Heads()` moves it to the selected tip first. The running weight adds exactly what each `Touch` changes, and is worked out again from scratch after a switch or a dirty entry. Skipping `Reselect` until a layer lands off the selected history is sound (see the summary). A new pool entry on a rival is still weighed by `consider` in `Add` |

## Condition C6: a roll cost may delay a pool entry, never refuse or drop it (step 4c-2)

**What happens now.** `RollCost(prev)` returns twice the distance, in
pool entries, from the selected tip back to the fork and forward to
prev. D249 says step 4c-2 will "charge it to the sender, as the
pool-wide engine charges an entry's revert cost (RED-011, D111)".

**Why it matters.** A pool entry far off the selected tip is exactly
what a deep, heavier rival looks like. There is no depth limit, so a
rival forking at the pool root must still be reachable. A charge that
ended in refusing or dropping such pool entries for good would let node
policy make a heavier history unreachable. The owner's rules forbid
that.

The pool-wide engine already does this the right way (D116). An entry
over the revert budget goes to the chase queue, never dropped for good.
Entries fetched after the chase has checked their work are not charged.
One spend larger than the whole budget passes in an empty window, so any
depth gets through in time. Step 4c-2 must keep all of that.

**Condition.** When step 4c-2 charges `RollCost`:

1. **Over the budget, the pool entry waits; it is never refused.** It
   goes to the chase queue (or its equivalent for pool entries), with
   the sender's stated weight, as D116 does today.
2. **Pool entries the chase fetches after their work has been checked
   are not charged.** An honest deep rival comes in this way, and must
   not pay at all.
3. **No roll cost is ever too large.** A charge larger than the whole
   budget passes in an empty window, so a rival forking at the pool root
   is taken in, slowly, at any height.
4. **Over the budget is not a false branch.** The sender may be flagged
   for going over its budget, as D111 allows. The pool entry, its hash
   and its branch never go on the known-bad list for this, and the
   history stays reachable from other peers and from the same peer
   later.
5. **`Prune` never drops a history heavier than the selected one.**
   Either run `Reselect` first, or skip any tip that beats the selected
   history after its fork. `keep` 0 included.
6. **Tests.** One test pushes a heavier rival forking at the pool root
   from a peer with an empty budget, and shows the node selects it. A
   second test shows a pushed deep pool entry over the budget is
   offered to the chase and selected after its work is checked.

Black checks this in the 4c-2 review.

## Notes

- **For Grey (merging #498 and #499).** The two fit together: Blue's
  branch sums answer "weight from the root" for any pool entry, and
  Orange's movable table makes a rival delivered in order cheap to
  check. If Orange's table is taken, `RollCost` should be counted from
  where the table stands, as D249 already notes. Orange's
  `rivalTouched` skip can sit on top of Blue's tips set.
- **For step 4c-2.** C3 still holds when the chase moves to pool and
  credit entries. C4 still holds for step 4d: one `Pool` per batch
  version's pool, as D248 already says.

## How Black checked

- Read D247, D248 and `pkg/poolhist` and `pkg/tally` (`Hold`,
  `Release`) on `main` at `e62d677`, against TE 4.2, 5, 5.1, 5.3 and 5.4
  and the head root addendum.
- Read RED-160 (#497), BLUE-057 and D249 (#499, `branch.go`, `RollCost`,
  `Prune`), and ORANGE-062 (#498, `moveTo`, the running weight,
  `rivalTouched`). Read D111, D116, `spendRevert` and `tracking.Spend`
  to see what "charged as the revert cost" means today.
- On #498 and #499: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `poolhist`, `tally`, `poolentry`, `credit`, `engine` and
  `p2p`. Black's step 2 tests ran again on #499.
