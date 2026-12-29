# pkg/creditchain

## Summary

The credit entries of one credit, each checked against its credit's state
(TE 4.1, G7, G11; Credit-series step 4c-2a, D251). The entries of one
credit form a tree from the credit root; a credit entry's validity depends
only on the entries before it there, never on a pool history, so a `Chain`
checks it once, when it arrives, and `pkg/poolhist` checks only that it
extends its credit's head where a pool entry includes it.

One `state.State` stands after one entry, with an undo record per entry on
the way, and moves only when asked, so a run of entries on one branch is
checked without going back to the root.

## API

- `New(s, serial)`; `Root()`, `Has(m)`, `Get(m)`, `Len()`.
- `Add(e) (hash, known, error)`: `credit.Check` against the state after
  e's previous entry; `ErrOrphan` when that is not held, `ErrOtherCredit`
  for another credit.
- `View(at)`: the credit's state after entry `at` (or the root), valid
  until the next call.
- `Drop(m)`: drops a credit entry no held entry names as previous.
- `RollCost(prev)`: the state steps (one per entry and per transaction
  reverted or applied) to move the state from where it stands to after
  `prev`, asked before `Add` so the engine charges it to the sender under
  Black's C6, taken or refused (RED-161, D252).
- `AddPaying(e, pay)`: `Add` that asks `pay` for `RollCost` once the
  entry is known to be new and its previous held, before the check;
  `ErrOverBudget` when refused, with nothing held (C6, D254). `Add` hashes
  the entry and its tids once and hands them to `credit.CheckHashed`
  (ORANGE-063 P2).
- `Prune(keep)`, `Leaves()`: drops every entry `keep` does not report and
  no kept entry is built on, from each tip back; the engine keeps those a
  held pool history or the pending credit entries name (D252).

## Guarantees

- Rival credit entries naming the same previous entry are each checked
  against that entry's state, so each is valid on its own branch; a spend
  of a portion already spent on its branch is refused.
- A refused entry is not held, and the state's content is the same as
  before; it may stand after the entry's previous one, which `RollCost`
  counted.
- Each entry keeps its depth and its steps from the root, so `RollCost`
  and finding a fork walk no state, and only parent links from the deeper
  side.
- Pruning only delays: a dropped entry is fetched again when a heavier
  history names it (no depth limit).
- Not safe for use by many goroutines; the engine holds its lock.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Chain` | Chain is the credit entries of one credit. |
