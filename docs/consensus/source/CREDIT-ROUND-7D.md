# Credit-series Round 7, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 7 as it stands for Part D:

- `main` at `386e322`:
  - #501 (D250): ORANGE-062 merged on top of BLUE-057, and `Prune` now
    keeps any rival heavier than the selected history;
  - #502 (D251): step 4c-2a, `pkg/creditchain`, where each credit entry
    is checked against its own credit's state.
- Red's PR #503 (RED-161: credit chain rolls go unreported, and rivals
  are held forever).
- Blue's PR #505 (BLUE-058, D252: `Chain.RollCost` and `Chain.Prune`).
- Orange's PR #504 (ORANGE-063: each node keeps its height).

**Result: 8 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Round 6's C6 is met where it applies today.** `poolhist.Prune` now
  never drops a history heavier after its fork than the selected one,
  whatever `keep` is, with a test. The roll cost charging rules are
  written into D250 and D252 word for word, for step 4c-2b.
- **Step 4c-2a matches TE 4.1.** A credit entry is checked once, in
  full, against its credit's state after its previous entry. That state
  depends only on the entries before it in the credit's own chain,
  never on a pool history.
- **Blue's rival pruning (#505) is safe as written.** That was the
  coordinator's question.
  - `Chain.Prune` drops only entries the caller doesn't keep and that no
    kept entry builds on, so it never cuts a kept chain.
  - A credit entry that no held pool history and no pending set names
    adds no weight to any history this node holds (G7.4). Dropping it
    can't make the node select differently from what it already knows.
  - What it does is make the node lack that entry until it is sent
    again. That is a lack of information, not a refusal.
- **Condition C7, for step 4c-2b.** A pruned entry stays harmless only
  if it can always be fetched again. When a pool entry names a credit
  entry the node doesn't hold, or a credit entry builds on one it
  doesn't hold, the node must fetch it, and its layers, and treat it as
  missing, never as invalid. That is how D252's "fetched again when a
  heavier history names it" is made true.
- **#504 and #505 both add a kept depth to each node and will
  conflict.** Both are clear. Blue's version also keeps steps for
  `RollCost`, so it covers Orange's.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `creditchain`, `poolhist`, `tally`, `credit`, `engine` and
  `p2p` pass on both. Black's step 2 id tests still pass, so the series,
  batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #501, D250: ORANGE-062's movable head table and `Reselect` skip on top of BLUE-057's branch sums and tips | clear | As reviewed in CREDIT-ROUND-6D (rows 9 and 10). The two random tests, which compare against sums worked out from scratch, pass on the merge |
| 2 | #501: `poolhist.Prune` skips any tip heavier after its fork than the selected one | clear (C6, part 5 met) | `Prune` checks `after(f, tip) > after(f, selected)` before dropping, whatever `keep` is and whether or not `Reselect` has run. Walking back from a dropped tip stops at any pool entry with a child, so nothing a skipped heavier tip needs is dropped |
| 3 | #502, D251: `pkg/creditchain`, entries checked with `credit.Check` against the state after their previous entry | clear | TE 4.1: previous is the credit root or a held entry of the same credit (`ErrOrphan`, `ErrOtherCredit`). The transactions are valid against the state of that branch, with no dependence, no conflict, ascending tids, the claim placed right and enough strength. The state is per credit, so claimed and unspent are judged in that credit's history alone. TE 5.4 says an entry already checked is known by hash and not checked again |
| 4 | #502: the chain's state moves only when asked, with an undo record per entry | clear | The same design as the head table (D250). `moveTo` reverts to the fork and applies forward, and every entry was checked when it was added, so applying it again can't fail. Moving the state never changes a verdict |
| 5 | #503, RED-161 (finding only) | clear | Speed and memory. Red asks for no depth limit and no cap that refuses a heavier history |
| 6 | #505, D252: `Chain.RollCost` | clear, under C6 | A count of state steps from heights and the fork, read before `Add`. Nothing charges it yet. D252 restates C6 for 4c-2b: over budget the entry goes to the chase queue and is never refused; entries fetched after their work is checked are never charged; a spend larger than the budget passes in an empty window. Black checks it there with the pool's roll cost |
| 7 | #505, D252: `Chain.Prune(keep)` | clear, with C7 for 4c-2b | It drops from each tip back only while an entry has no child and `keep` doesn't report it. A kept entry's ancestors always have a child, so a kept chain is never cut. The engine keeps what any held pool history (selected or kept inactive) or the pending set names. Since `poolhist.Prune` keeps every heavier rival (row 2), their credit entries are kept too. A dropped entry adds no weight to anything held. See C7 for getting it back |
| 8 | #505: `Drop` moves the state off an entry only when the state stands on it, and `fork` uses kept depths | clear | An entry with no child can be on the state's path only as its end, so the old `onPath` check and the new `n == cur` check agree. `fork` with kept depths gives the same shared entry as the walk |
| 9 | #504, ORANGE-063: each node keeps its height | clear | The same as Blue's kept depth, and gives the same `fork` |

## Condition C7: anything pruned can always be fetched again (step 4c-2b)

**What happens now.** `Chain.Prune` and `poolhist.Prune` let go of
entries the node doesn't need now, and the tally forgets their layers at
the last holder (C5). D252 says a dropped entry "is fetched again when a
heavier history names it". Nothing fetches yet, because the engine
doesn't use these libraries until 4c-2b.

**Why it matters.** Dropping an entry is safe only because the node can
get it back. If, after pruning, a node met a pool entry naming a credit
entry it had dropped, and treated that as invalid or simply ignored it,
the history behind it could never be reached from this node. That would
be node policy making a heavier history unreachable, which the owner's
rules forbid. And if the node fetched the entry again but not its layers
(credit entry and tid layers, which the tally forgot), it would weigh
the history too low and might never see that it is heavier.

**Condition.** In step 4c-2b:

1. A pool entry that names a credit entry the node doesn't hold is
   missing data, like `ErrOrphan`. The node asks for the credit entry by
   hash, from the sender and from other peers. It never marks the pool
   entry, its hash or its branch invalid or known-bad for this.
2. The same applies to a credit entry whose previous entry isn't held
   (`creditchain.ErrOrphan`), and to a pool entry whose previous pool
   entry isn't held (`poolhist.ErrOrphan`).
3. A credit entry or tid held again after being forgotten has its
   leveled layers asked for again before the history it belongs to is
   judged lighter. Otherwise its weight counts low.
4. These fetches follow C6: work-checked fetches are never charged, and
   anything over budget waits, never refused.
5. **Test.** Prune a rival credit entry and its layers. Then deliver a
   pool history heavier only because it includes that entry and its
   layers. The node should fetch both and select that history.

Black checks this in the 4c-2b review.

## Notes

- **For Grey (merging #504 and #505).** Both add a kept depth to each
  credit chain node. Blue's `depth` and `steps` cover Orange's
  `height`, so taking Blue's and dropping Orange's field is the simplest
  merge.
- **Carried conditions:** C3 (the claim check at every level whose
  entry hashes weigh), C4 (pool ids follow the batch version, step 4d),
  and C6 (roll costs only delay, step 4c-2b) all still hold.

## How Black checked

- Read D250, D251, `pkg/poolhist` (`Prune`) and `pkg/creditchain` on
  `main` at `386e322`, against TE 4.1, 5.4 and G7.4.
- Read RED-161 (#503), BLUE-058 and D252 (#505: `RollCost`, `Prune`,
  `Drop`, `fork`), and ORANGE-063 (#504).
- On #504 and #505: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `creditchain`, `poolhist`, `tally`, `credit`, `engine` and
  `p2p`. Black's step 2 tests ran again on #505.
