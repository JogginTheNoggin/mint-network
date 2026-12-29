# Credit-series Round 8, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 8 as it stands for Part D:

- `main` at `95ccde7`:
  - #507 (D252, D253): Red #503, Black #506, Blue #505 and Orange #504
    merged, with ORANGE-063 P1 taken in BLUE-058's form;
  - #508 (D254): step 4c-2b, `pkg/creditpool`, which holds each credit
    series' pools for the engine (`Engine.CreditPools`).
- Red's PR #509 (RED-162: an item with no work asks for a long fetch
  list; RED-163: rivals on one head fill the pending set).
- Blue's PR #511 (BLUE-059, D255: form and work before Missing, and
  pending shares).
- Orange's PR #510 (ORANGE-064: credit pool benchmarks, and `Prune`
  skips pools that took nothing in).

**Result: 11 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C6 and C7 are met in `pkg/creditpool`, as far as a library can
  meet them.**
  - The roll cost is charged before a check, whether the item is then
    taken or refused. Over budget the item is `Deferred`: nothing is
    held and nothing is marked invalid. A spend larger than the whole
    budget passes in an empty window. Fetched items with no `Spend`
    pay nothing.
  - A pool entry naming a credit entry the node doesn't hold, and
    either kind of orphan, is `Missing`, with the hashes in `Want`.
    `Invalid` is false for all of them.
  - Every target an item makes newly held comes back as a layer ask.
    `Prune` spares the pool entries taken in since the last `Prune`,
    so those layers have until the next one to arrive.
  - The four tests the conditions asked for exist and pass. One is a
    heavier rival forking at the pool root from a peer with an empty
    budget. Another is a pruned rival fetched again with its layers and
    then selected.
- **What is valid and what is heavier don't change.**
  - `credit.CheckHashed` is `Check` with the hash and tids the chain
    has just worked out from the same entry, so it passes and refuses
    the same entries.
  - The pending set never adds weight to a history (G7.4).
- **Blue's #511 only moves checks earlier and shares the pending set.**
  - `poolentry.CheckForm` and `credit.CheckFormHashed` refuse only
    entries that `Check` refuses anyway: the pool id, the credit
    count, a credit entry named twice, the strength, and TE 4.1's
    stateless form. They run before Missing, so a weak or malformed
    item is refused on its own and not fetched for.
  - Missing data is still never invalid (C7).
  - Evicting a pending entry releases its holds at the tally's last
    holder (C5). The entry stays in its chain. If a pool entry names it
    later, its layers are asked for again.
- **Orange's skip is safe.** A pool that took nothing in and no new
  layer since its last `Prune` holds exactly what that `Prune` left. A
  second `Prune` would drop nothing, and skipping it can only keep
  more. Orange's test compares the skip with a walk of every pool, step
  by step.
- **Condition C8, for steps 5 and 6 (the wire).** `creditpool` drops a
  layer whose target isn't held yet (G9.2). On the wire, layers can
  arrive before their target. The wire must never list such a layer as
  seen, and the same holds for a `Missing` or `Deferred` item.
  Otherwise the seen list would turn the layer away when it comes again
  or is fetched. The history it makes heavier would then weigh less at
  this node than at nodes that got things in another order.
- **#510 and #511 both change `AddCreditEntry` and `Prune`, and will
  conflict.** Both are clear. Notes for Grey are below.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `creditchain`, `creditpool`, `poolentry`, `poolhist`,
  `tally`, `credit`, `engine` and `p2p` pass on both. Black's step 2 id
  tests still pass, so the series, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #507, D252 and D253: the round 7 merge, with ORANGE-063 P1 in BLUE-058's form | clear | As reviewed in CREDIT-ROUND-7D (rows 6 to 9). D252 restates C6, and D253 restates C7 word for word |
| 2 | #508, D254: roll costs in `Chain.AddPaying` and `Pool.AddPaying` | clear (C6 met in the library) | The cost is asked for only once the item is new and its previous is held, before it is checked. So it is paid whether the item is taken or refused, and a known item is never charged. Over budget the result is `ErrOverBudget`, which becomes `Deferred`: nothing held, nothing marked invalid. Budget is the revert budget (D116), whose `Spend` passes an over-size spend in an empty window. A `Sender` with no `Spend` pays nothing. `TestC6HeavierRootRivalFromAnEmptyBudget` and `TestC6OverBudgetWaitsForTheChase` are the two tests C6 part 6 asked for. Sending `Deferred` to the chase is the wire's job (C8) |
| 3 | #508: missing data (`Missing`, `Want`) | clear (C7 parts 1, 2 and 4 met in the library) | A pool entry naming an unheld credit entry, a pool orphan and a credit orphan all come back `Missing` with the hashes to fetch, and nothing is held. `Invalid` is false for missing data, an unfollowed pool, a batch not here yet and a pool too large to hold. A pool or serial the node doesn't follow is `ErrNotFollowed`, which is a lack of information |
| 4 | #508: layer asks, `AddLayer` and `PruneSparing` | clear, with C8 for steps 5 and 6 | A credit entry, tid or pool entry that an item makes newly held (holders 0) is asked for as `WantLayers`. That covers one held again after the tally forgot it (C7 part 3). `PruneSparing` keeps every pool entry taken in since the last `Prune`, and the history up to it, so its layers have one Prune interval to arrive. A history that still looks lighter after that and is dropped can be fetched again when a peer shows it is heavier (C3, C7). `AddLayer` drops a layer whose target isn't held (G9.2). Correct, but on the wire layers can come before their targets, so see C8. `TestC7PrunedRivalIsFetchedAgainWithItsLayers` is C7 part 5's test |
| 5 | #508: `Prune`'s bounds (selected history, `KeepInactive`, pending entries on the head, chains to what is named) | clear | Storage policy (G7.4, G10.5). `poolhist` never drops a history heavier after its fork (CREDIT-ROUND-7D row 2). A credit entry is dropped only when no held pool entry and no pending entry names it, and such an entry adds no weight to anything held. A pending entry that no longer builds on its credit's head is released. Releasing goes through the tally's holder counts (C5) |
| 6 | #508: `credit.CheckHashed`, `Chain.AddPaying` hashing once (ORANGE-063 P2) and `AtHead` (P3) | clear | The chain works out the tids and the entry hash from the entry itself and hands them to the check, so the verdict is the same as `Check`. A wrong tid count is refused as a caller's mistake, never as a property of the entry. `AtHead` reads the credit's state at its head in the selected history, so it changes speed only |
| 7 | #508: `Engine.CreditPools`, one `creditpool.Series` per known series, following the engine's pools | clear | Nothing on the wire feeds it yet, so the pool-wide path still selects. One `Series` is one batch version (C4 stays with step 4d) |
| 8 | #509, RED-162 and RED-163 (findings only) | clear | Fetch cost and pending set fairness. Red's fixes ask for no rule: the checks moved earlier are already in TE 4.1 and 4.2, and the pending set is node policy |
| 9 | #511, D255: `poolentry.CheckForm` and `credit.CheckFormHashed` before Missing | clear | `CheckForm` refuses another pool's id (`Check`: `ErrWrongPool`), more credit entries than the pool has credits, a credit entry named twice, and a weak hash. `Check` refuses all of these too: a valid pool entry names at most one entry per credit, ascending (`ErrOrder`), and no credit past the series' last can have a valid entry, so the tighter count for the last pool refuses nothing `Check` would pass. `CheckFormHashed` is the stateless part of `Check`. "First entry" is read from the entry's own previous (the credit root), so a claim after it is refused with no state needed. A batch not here yet is still `ErrWaiting`, never invalid |
| 10 | #511: pending shares (`PendingRivals`, `PendingPerCredit`) and eviction | clear | Node policy (G7.4). A pending entry adds weight to a history only once a pool entry includes it, so which entries are pending never changes what is heavier. An evicted entry is released through the holder counts (C5) and stays in its chain until `Prune`. If a pool entry names it later, its targets have no holders, so their layers are asked for again (C7 part 3) |
| 11 | #511: `PruneDue` | clear | It only tells the caller to run `Prune` sooner. What `Prune` keeps is unchanged |
| 12 | #510, ORANGE-064 P1: `Prune` skips a pool unchanged since the last `Prune` | clear | Only a credit entry, a pool entry or a new layer changes what a pool holds or how its histories rank. A layer is always for one pool, since every target's hash commits to its pool id. Each of these sets `changed`, and so does a `Prune` that spared fresh pool entries. An unchanged pool holds what the last `Prune` left, so a `Prune` now would drop nothing. `TestOrange064PruneSkipsUnchangedPools` matches a full walk at every step, and Orange reports that it fails without the layer mark |

## Condition C8: the wire never turns away what creditpool couldn't take yet (steps 5 and 6)

**What happens now.** `creditpool` answers an item it can't take yet
in three ways, and none of them is an error:

- a layer whose target isn't held comes back not counted;
- an item waiting for data comes back `Missing`;
- an item over the sender's budget comes back `Deferred`.

Nothing on the wire calls it yet. The pool-wide path adds an item to
the engine's seen list once the item is handled, and then refuses
another copy with `ErrSeen`.

**Why it matters.** On the wire, a layer can easily arrive before the
entry it is on. If steps 5 and 6 copy the pool-wide pattern, the seen
list would refuse that layer when it comes again, after its target. A
layer asked for with `WantLayers` would be refused the same way. The
history it makes heavier would then weigh less at this node than at a
node that got the target first. The two nodes would hold the same
entries and layers but rank the histories differently, just because
of arrival order. That is a hard fork in the owner's sense. A `Missing`
or `Deferred` item listed as seen would be lost the same way, against
C6 part 1 and C7 part 1.

**Condition.** In steps 5 and 6:

1. A layer `AddLayer` didn't count, and a `Missing` or `Deferred` item,
   never goes on the seen list or any known-bad list. Only what
   `creditpool` took in, or found `Invalid`, may be listed (`Seen`
   lists only taken items, as today).
2. Answers to `WantLayers`, `WantCreditEntry` and `WantPoolEntry` are
   taken whatever the seen list says, or the seen list is checked only
   for items the node already holds.
3. `Deferred` goes to the chase with the sender's stated weight, and
   each `Want` is fetched from the sender first and from other peers
   once the item's work is checked. A fetch over any cap waits, never
   refused (C6, D255).
4. **Test.** Over the wire, deliver a strong layer on a rival credit
   entry before that entry, then the entry and a pool entry including
   it. The node should count the layer, from a second copy or from its
   own layer ask, and select the rival history it makes heavier.

Black checks this in the step 5 and 6 reviews.

## Notes

- **For Grey (merging #510 and #511).**
  - In `AddCreditEntry`, put Orange's `p.changed = true` right after
    `p.serialOf[m] = e.Serial`, before Blue's `makeRoom`. That way an
    eviction in the same call marks the pool too.
  - Blue's `p.loose = 0` belongs inside the part of `Prune` that runs
    for a changed pool. A pool with `loose` above 0 has taken in a
    credit entry since its last `Prune`, so it is always changed.
  - With both merged, `TestOrange064PruneSkipsUnchangedPools` and
    `TestBlue059PendingShares` should still pass.
- **Lock order (speed and liveness, not a rule).** A `creditpool.Series`
  call holds the series' lock and then takes the engine's lock to ask
  `Follows`. The engine must never call into `creditpool` while holding
  its own lock, or the two can deadlock. `CreditPools`' comment already
  says so. Red may want a test of it in step 5.
- **Carried conditions:** C3 (the claim check at every level whose
  entry hashes weigh), C4 (pool ids follow the batch version, step 4d),
  and the wire parts of C6 and C7 (C8 above) all still hold.

## How Black checked

- Read D252 to D254, `pkg/creditpool`, and the step 4c-2b changes to
  `pkg/credit`, `pkg/creditchain`, `pkg/poolhist` and `pkg/engine`, on
  `main` at `95ccde7`. Checked them against TE 4.1, 4.2, 5 and 5.1,
  G7.4, G9.2 and G10.5, and conditions C5 to C7. Read the C6 and C7
  tests against what the conditions asked for.
- Read RED-162 and RED-163 (#509), BLUE-059 and D255 (#511:
  `poolentry.CheckForm`, `credit.CheckFormHashed`, `makeRoom`,
  `PruneDue`), and ORANGE-064 (#510: `changed`, `PruneAll`, the test).
  Compared `CheckForm` with `poolentry.Check` line by line.
- Read how the engine's seen list treats pool-wide layers (`HandleLayer`)
  to see what steps 5 and 6 would copy.
- On #510 and #511: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `creditchain`, `creditpool`, `poolentry`, `poolhist`,
  `tally`, `credit`, `engine` and `p2p`. Black's step 2 tests ran again
  on #511.
