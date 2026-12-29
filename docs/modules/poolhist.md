# pkg/poolhist

## Summary

The pool histories of one pool and the choice among them (TE 5, PP 6,
Credit-series step 4c-1, D248). A `Pool` holds the selected history and
the inactive ones as one tree of pool entries from the pool root, keeps
the head table at the selected tip, and keeps for each selected pool
entry what it changed in the table, so a switch rolls the table back to
the fork and forward along the rival (G8.4, G10.6).

The selected history changes only to one with strictly more weight after
the fork; on a tie the held history stays; there is no depth limit (TE
5.3, G10.4). A history's weight is the sum of own(p) (`pkg/tally`); each
pool entry keeps its own(p) and works it out again only after `Touch`, so
choosing never walks every layer (ORANGE-061 P6). The pool entries are
kept as branches, each with a Fenwick tree over own(p), so a history's
weight, the weight after a fork and the fork itself take a few steps per
branch on the way, never one per pool entry, and `Reselect` and `Prune`
look only at the held histories' tips (RED-160, D249). The engine moves to
it in step 4c-2.

## API

- `New(s, k, t)`: the histories of pool k, counting layers in tally t.
- `Switch` (D381): besides `Fork`, `Out`, `In` and `Displaced`, a switch
  that displaces credit entries names `Included`, the tids the credit
  entries of `In` hold for the displaced credits (a displaced
  transaction among them is unchanged). `Carried` and `Void` are left
  empty here; the engine fills them when it offers the displaced
  transactions back to the pending transactions per credit.
- `Settle(serial, tid) (Settle, bool)` (S8-06, D371): the selected pool
  entry including credit serial's credit entry with tid (found through
  the tid's target index), with own(m), from(p) and bar_X(p) (PP 7.2),
  read from branch sums: own(p), each pool entry's pool part, and per
  credit own(m) of its credit entries, each a Fenwick tree per branch
  that `Touch` keeps current, so it walks nothing (RED-212, D372); false
  when no selected pool entry includes it. It changes nothing. Its
  `Rival` and `Rivals` (D393) group the conflicting spends from the
  spends index (a set per spend key, so a drop removes its own in O(1))
  by branch once, positions sorted with the lowest tid up to each, and
  each held tip looks up the branches on its history: the cost is the
  conflicting spends plus the held tips times the forks, not their
  product, with the pairwise answer (RED-216, D398).
- `Proof(serial, at, window) (poolentry.Proof, *poolentry.Entry, error)` (S8-17, D375, D376): the head proof of credit serial as of held pool entry `at` (the selected tip when zero), moving the head table there and back to the selected tip before it returns, so the next `Heads()` rolls nothing. With `window` 0 or more, only the tip or one of the `window` pool entries below it on the selected history is served (`ErrProofTooOld` otherwise, before anything moves); below 0, any held pool entry. `ErrNoProof`: no such pool entry, body or serial (RED-214).
- `Add(e, entries) (Outcome, *Switch, error)`: `Known`, `Extended`,
  `Inactive` or `Switched`; `ErrOrphan` when the previous pool entry is
  not held; the `poolentry.Check` errors otherwise. Each credit entry
  must already be valid against its own credit's chain (`credit.Check`),
  which does not depend on the pool history; `Add` checks the pool entry
  against the head table after its previous pool entry, rule 2 ("extends
  the head") included for every credit entry (B1.6).
- `Touch(level, target)` after the tally takes in a layer, then
  `Reselect() *Switch`, which returns at once unless a layer changed a
  pool entry off the selected history (ORANGE-062 P3, D250).
- `Switch{Fork, Out, In, Displaced}`; `Sort(h, displaced, inNew, valid)`
  sorts their transactions in old order into `Unchanged`, `Carried` or
  `Void` (TE 5.4).
- `Prune(keep)`: keeps the selected history and the `keep` heaviest
  inactive ones (G10.5), as storage policy, and never drops one heavier
  after its fork than the selected history, whatever `keep` is (D250).
- `Tip`, `Height`, `Heads`, `Has`, `Len`, `Weight`, `WeightOf`; `Entry(ph)`, a held pool entry by hash (D278).
- `RollCost(prev)`: how many pool entries `Add` rolls the head table over
  for a pool entry after `prev`, from where the table stands (it moves
  only when asked, ORANGE-062 P1, D250; 0 when it stands at `prev`); the
  engine charges it to the sender like an entry's revert cost (RED-160,
  D249) under Black's C6: over budget a pool entry goes to the chase,
  never refused.
- `AddPaying(e, entries, pay)`: `Add` that asks `pay` for the roll cost
  once the pool entry is known to be new and its previous held, before
  the check; `ErrOverBudget` when refused, with nothing changed (C6,
  D254).
- `PruneSparing(keep, spare)`: `Prune` that also keeps every pool entry
  `spare` reports and the history up to it; the engine spares what it
  took in since its last prune, so asked-for layers arrive first (C7,
  D254). `Holds(v, target)`: whether a held pool entry is or includes
  the target.

## Guarantees

- Holders (Black's C5): each pool entry kept, each credit entry it
  includes and each of their tids are held in the tally once per pool
  entry, and released when that pool entry is dropped. The tally forgets
  a target only at its last holder, so a credit entry copied into a rival
  history, or a tid also held pending, keeps its layers while anything
  kept includes it.
- A batch version has its own pool ids, so a `Pool` is one pool of one
  version, and a pool entry is never judged against another version's
  table (Black's C4).
- A refused pool entry changes nothing. Ties among several rivals that
  each beat the selected history go to the heaviest in total, then the
  lower tip hash, so nodes with the same entries and layers agree.
- Not safe for use by many goroutines; the engine holds its lock.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Class` | Class is how a displaced transaction fares after a switch (TE 5.4). |
| `Outcome` | Outcome is what adding a pool entry did. |
| `Pool` | Pool is the pool histories of one pool. |
| `Rival` | Rival is one known inactive history holding a spend that conflicts with a payment (PP 7.3): its tip, the last pool entry it shares with the selected history (the pool root when none), the conflicting tid (the lowest it holds), the selected history's weight after the fork (Payment) and the rival's (Weight). |
| `Settle` | Settle is what protects a transaction its selected history includes (PP 7.2, G10.8, S8-06): the pool entry p that includes the credit entry m holding it, with own(m), from(p) and bar_X(p). |
| `Sorted` | Sorted is one displaced transaction and its class. |
| `Switch` | Switch is what a change of the selected history did. |
| `Tip` | Tip is one held history's last pool entry and the history's weight. |
