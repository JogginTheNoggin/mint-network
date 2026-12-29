# Credit-series Round 5, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 5 as it stands for Part D:

- `main` at `838fd0f`:
  - #489 (D243, D244): the owner's Round 3 answers recorded, and
    ORANGE-060 merged with BLUE-055;
  - #490 (D245): step 4b, `pkg/tally` (own(m), own(p) and a pool
    history's weight).
- Red's PR #491 (RED-159: the tally never forgets a layer).
- Blue's PR #493 (BLUE-056, D246: `Tally.Forget`).
- Orange's PR #492 (ORANGE-061: tally benchmarks, one running sum per
  own(p) and history, shared strength weights, routing that lists series
  only on a miss, and a shutdown fix in p2p).

**Result: 8 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Step 4b is TE 5 exactly.** The three formulas are:
  - own(m) = the layers on m + weight(hash(m)) + the layers on each tid
    in m;
  - own(p) = the layers on p + weight(hash(p)) + own(m) of each credit
    entry p includes;
  - a history's weight = the sum of own(p).

  Each layer counts once by its hash, at its own level, and only at or
  above the minimum layer strength. Black recomputed the new weight
  vectors in `entries.json` by hand in Python and every value matches:
  own(C1) 5, own(C2) 6, own(D1) 2, own(P1) 6, own(P2) 24, own(P3) 2,
  and the history 32.
- **D243 and D244 add no rule.** D243 records the owner's two answers
  as Black wrote them (the head table's cost is now counted in the
  design document, and address strings carry a label version that is a
  wallet format only). D244 merges the routing caches, bounded at 65,536
  each, with `CheckCredit` run on every hit and C4 carried to step 4d.
- **Red, Blue and Orange add no rule.** RED-159 is memory. `Forget` is
  the tool G9.2 needs. Orange's changes give the same sums with fewer
  allocations.
- **One condition, C5, for step 4c (when the engine uses the tally).**
  A target is forgotten only when the node holds it nowhere. Targets
  are shared: a tid's layers count in every credit entry that includes
  the transaction, and a credit entry copied unchanged into a rival
  pool history brings its layers along (TE 5.1). If the engine forgets a
  target because one holder went away (a pending transaction expired, an
  inactive history pruned) while a history it keeps still includes the
  target, that history's weight drops below what the design says it is.
  Two nodes holding the same entries could then rank the same histories
  differently because of when things expired. That is a hard fork in
  the owner's sense.
- **#492 and #493 both change `OwnCredit`, `OwnPool` and `History` and
  will conflict.** Both give the same sums. Blue reads a history one
  pool entry at a time under the lock, and Orange holds the lock for the
  whole history. That is a speed and lock-time choice, which is Grey's
  call.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `tally`, `weight`, `engine`, `p2p` and `series` pass on
  both. Black's step 2 id tests still pass, so the series, batch and
  pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #489, D243: the owner's answers recorded | clear | As the owner gave them. The design document change (Pools and Portions section 8) adds a cost line, not a rule, and the earlier export is kept under `knowledge/superseded/`, so nothing was lost |
| 2 | #489, D244: ORANGE-060 merged with BLUE-055, both caches bounded | clear | The pool id cache can only give the id the held batch gives, which today never changes, and C4 is recorded for step 4d. The engine's index is a hint: `CheckCredit` runs on every hit, and a series no longer followed is never answered from it. Emptying a cache at 65,536 entries changes speed only |
| 3 | #490, D245: `pkg/tally`, own(m), own(p) and history weight | clear | TE 5's formulas, term for term (above). Layers below the minimum layer strength are ignored (`ErrWeak`), and an unknown level is refused. Entry hashes weigh 2^strength, and an entry is valid only at or above the minimum entry strength. A transaction can't appear twice in one credit history, and a credit entry can't be included twice in one pool history (it must extend the head), so nothing is counted twice. Batch level layers stay out of pool history weight. They belong to from(batch k) in step 4d |
| 4 | #490: the weight vectors in `entries.json` | clear | Black's Python recomputes every value from the entry hashes and the four layer encodings (levels 0 to 3, floor 0), and all seven match |
| 5 | #490: what stays with the caller (G9.2 holding, G7.4 inclusion) | clear, with C5 for step 4c | Correct for a library. The engine must add a layer only once it holds the layer's target, count a pending credit entry toward a pool history only once a pool entry includes it, and forget targets only as C5 says |
| 6 | #491, RED-159 (finding only) | clear | Memory, not a rule. Red's side note (a layer landing between two reads in `OwnPool`) can only make a result low for an instant, never wrong once the layer is in, and Blue's #493 removes it |
| 7 | #493, BLUE-056, D246: `Tally.Forget` and seen sets per target | clear, with C5 for step 4c | A leveled layer's hash covers its level and target, so a layer hash sits under exactly one key, and "each layer counts once by its hash" still holds. `Forget` itself is right, and C5 is about when the engine calls it. A forgotten target held again is lack of information: its layers are passed on again or found by the chase, as D246 says, so the node never stays lighter for good |
| 8 | #492, ORANGE-061: one running sum per own(p) and history, and shared strength weights | clear | The same terms are added, in the same totals. The shared weights 2^0 to 2^256 are never changed in place: a `Weight`'s number is private to the package, `Sum` always adds into a fresh number it owns, and `Sum.Weight` hands its number over and starts again. So sharing can't corrupt a weight. Race tests pass |
| 9 | #492: routing lists the series only on a miss, and the p2p shutdown fix (`errStopping`) | clear | The hint is still checked with `CheckCredit` before it is used. A handshake that ends after `Run` stops is refused. That is node lifecycle, not a rule |

## Condition C5: forget a target only when nothing the node holds includes it (step 4c)

**What happens now.** `Tally.Forget(level, target)` drops a target's
layers. D246 asks the engine, in step 4c, to call it "whenever a target
stops being held": a pending transaction expires, a pending credit entry
ages out, an inactive history falls out of the top K, or a batch version
loses.

**Why it matters.** One target can be held in several ways at once:

- **a tid** can be pending and also inside a credit entry of the
  selected history or of an inactive history. Its layers follow the
  transaction into every credit entry that includes it (TE 5.1, G9.3);
- **a credit entry** can sit in the selected pool history and, copied
  unchanged, in a rival one. TE 5.1 says its layers then count for
  both;
- **a pool entry** shared by two pool histories up to their fork
  counts for both.

If the engine forgets a target when only one of those holders goes
away, own(m) or own(p) of a history the node still keeps loses those
layers. Two nodes holding the same entries and layers could then work
out different weights for the same history, just because something
expired at different times on each. One could select history A and the
other history B, each judging its own choice heavier. That is two nodes
with the same information deciding different heavier ledgers: a hard
fork in the owner's sense.

**Condition.** In step 4c:

- the engine forgets a target only when no history it keeps (selected
  or inactive), no pending transaction or credit entry, and no held
  batch version includes it. In other words, it counts holders per
  target, or checks every holder before forgetting;
- a test should show that a tid whose pending copy expires keeps its
  layers while a kept history's credit entry still includes it, and
  that a credit entry copied into a rival history keeps its layers when
  the other history is pruned.

Black checks this in the 4c review.

## Notes

- **For Grey (merging #492 and #493).** Both restructure
  `OwnCredit`, `OwnPool` and `History` the same way: one running sum,
  with a part read under one hold of the lock. They differ only in how
  long `History` holds the lock. Either is fine for consensus.
- **For step 4c and the chase.** C3 still holds: when the chase moves
  to credit and pool entries, a listed hash counts at the floor until
  shown, and no chase ends as not heavier while unchecked claims could
  beat.
- **For step 4d.** C4 still holds: pool ids follow the batch version of
  the history being judged.

## How Black checked

- Read D243, D244 and D245 and `pkg/tally` on `main` at `838fd0f`,
  against TE 5 and 5.1 and G9.2, G9.3, G7.4 and G10.7.
- Recomputed `entries.json`'s `weights` in Python, independent of the
  code (SHA-256, strengths from the hashes, the four layers at floor 0).
  All seven values match.
- Read RED-159 (#491), BLUE-056 and D246 (#493), and ORANGE-061 (#492).
  Checked that nothing in `pkg/weight` changes a shared number in place.
- On #492 and #493: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `tally`, `weight`, `engine`, `p2p` and `series`. Black's
  step 2 tests ran again on #493.
