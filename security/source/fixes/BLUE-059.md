# BLUE-059: form before fetching, and pending shares

| Field | Value |
| --- | --- |
| Fixes | RED-162 (low, medium once wired), RED-163 (low, medium once wired) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `95ccde7` (Credit series round 8 Part C) |
| Code | `87d22d2f` |
| Decisions | D255 |
| Review | No consensus change. RED-162 only reorders checks that TE 4.1 and 4.2 already make and that need no state; C7 holds (missing data is never invalid). RED-163 is pending-set policy (G7.4), which never decides weight; evicted entries stay held until Prune. |

## Summary

- **RED-162.** `credit.CheckFormHashed`; `Chain.AddPaying` runs it before reporting an orphan. `poolentry.CheckForm` (pool id, credit count, no repeat, strength); `creditpool.addPoolEntry` runs it before any `Want`.
- **RED-163.** `Config.PendingRivals` (4) and `PendingPerCredit` (64) shares; `makeRoom` evicts a pending leaf worth less (empty under paying), or, in a full pool, from the most crowded credit one worth no more; `Result.Evicted`; `Result.PruneDue` after more than `MaxPending` held-but-not-pending entries since the last Prune.
- Not built: a per-sender share (no sender identity yet).

## Tests

- `pkg/creditpool/blue059_test.go`: `TestBlue059FormBeforeMissing`, `TestBlue059PendingShares`. Each fails with its guard turned off (Missing with a want for a weak credit entry; 64 empty rivals pending).
