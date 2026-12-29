# Credit-series checklists

## Summary

The Credit-series design (the "Credit-series" documents in the project's
knowledge folder, navigated with its Major Change Map) replaces the
protocol's core objects. Before any implementation round, each team
writes its checklists here. No implementation starts until every team
has finished its checklists.

| File | Team | What it lists |
| --- | --- | --- |
| [grey-to-change.md](grey-to-change.md) | Grey | Everything the current code and docs must change to match the design |
| [orange-to-check.md](orange-to-check.md) | Orange | Performance checks on Grey's changes: what to measure, the baseline, and the bar to pass |
| [red-to-change.md](red-to-change.md) | Red | What Red's own tests, harnesses, fuzz seeds and simulations must change |
| [red-to-check.md](red-to-check.md) | Red | Security and pen-testing checks on each of Grey's changes |
| [black-to-check.md](black-to-check.md) | Black | What to check on Grey's list for the new consensus model and the documents; rulings on Grey's questions Q1 to Q10 and its section 31 gaps |
| [blue-to-change.md](blue-to-change.md) | Blue | The test kit, product guards, fuzz targets and test carry-over Blue builds so Red's checks can run and pass |
| [retire-types-11-14.md](retire-types-11-14.md) | Grey | The plan for retiring types 11 and 14 from the credit-series path (S6-02), for Black before any of it is built |

Other teams add their files here, named `<team>-to-change.md` and
`<team>-to-check.md`, and add a row to this table:

- Red: what to change (its tests and tools) and what to check
  (security and pen testing), from Grey's list.
- Blue: what to change, from Red's two lists.
- Orange: what to check, from Grey's list.
- Black: what to check, from Grey's list, for adherence to the new
  consensus model and the design documents. Black may critique Grey's
  items.

Each item cites Grey's ids (G*n.m*) where it builds on one. Commands
named here may not exist yet, which is why these files sit under
proposals.
