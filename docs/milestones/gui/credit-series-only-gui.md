# GUI remaining list: Credit-series only (after Source milestone 2)

## Summary

**Confirmed** by GUI/White in GUI R25 D (#1161, `docs/white/gui/ROUND-25.md`)
on `main` @ 0314d2e, with no carried condition. Rounds: R23 warm-up,
R24 and R25. Display-only follow-ups are GUI backlog GB-25 and GB-26.

The owner chose that nothing of the old (pre-Credit-series) version is
left, in either layer. Source confirmed its milestone 2 on `main` @
33a435f. This is the GUI's list for its matching milestone. GUI/Grey
wrote it before the GUI warm-up in fresh threads.

Most of the removal work is already done. During Source's milestone 2
the GUI removed its old-version pieces in step with Source, under D612
and the shared list (`docs/milestones/shared/old-version-leftovers.md`,
rows G1 to G28). Those changes were merged outside any GUI round, so no
GUI review team has looked at them yet. What is left:

- review and confirm that GUI work;
- two backlog items that Source's changes left for the GUI;
- closing the records.

Each row has a done test. GUI/White agrees the tests in the first working
round's Part D, and confirms the milestone at its end (the GUI has no
Black). New items join only through triage.

The GUI stays a visual layer. Every screen reads `poon`'s JSON, every form
previews and runs a `poon` command line, and the GUI computes nothing
the headless node does not print. There are no look changes.

## What the GUI starts from (checked on `main` @ 33a435f)

- Every shared-list G row is done, G1 to G28. Parity has no LEFT_OUT
  entry that names a Source removal row.
- All 12 e2e scripts passed against `poon` after CO-10 (#1124), and the
  network and parity e2e after #1128 (CO-12e wording).
- These GUI PRs were merged outside a round and are not reviewed:
  #1089 (D612), #1093, #1095, #1098, #1110, #1113, #1118, #1124 and
  #1128. `security/gui/UNREVIEWED.md` has a row for each.
- Old items that are already done: CO-08 (the Work view's `tx:TID`,
  entry-hash targets and Until from reaches) went in #1089. So did the
  carried C-G2 / GC-03 e2e old-name strip (`OLD_NAMES`, `dropOldNames`),
  which also closed GB-03 to GB-05.
- GitHub Actions starts no jobs (billing). Local checks are the merge
  basis.

## Source reads to ask for in the warm-up

| Ask | For row | Status |
| --- | --- | --- |
| Is a `-followed` filter for `poon pools` still wanted (GB-22)? `pools -credit-path` is gone, and plain `poon pools` is the credit path now | GO-05 | answered R23: no (D631) |
| Confirm that nothing in milestone 2 changed a reply the GUI reads without telling GUI Grey. Known changes: chases `groups`, sim `tied`, status `series[]`, follow pool rows | GO-03 | answered R23: every change went through the shared list (D610 to D628) |

## Rows

| Row | Item | Source | `poon` reads | Status | Depends | Done test |
| --- | --- | --- | --- | --- | --- | --- |
| GO-01 | Confirm CO-08: the Work view has no `tx:TID` or entry-hash target and no Until from reaches, and its jobs and found tables read no `until_from` or `from` | Source CO-08 (shared X6, G12, G24) | `grind run`, `grind jobs` | met; confirmed by White R25 D (#1161) | none | `work.mjs` passes, including its no-untilFrom check; `git grep -n "until_from\|untilFrom\|tx:TID" gui/web` finds nothing |
| GO-02 | Confirm C-G2 / GC-03: the e2e old-name strip is gone and nothing in the e2e rewrites `poon`'s answers | White R22 D (#1001), carried | none | met; confirmed by White R25 D (#1161) | none | `git grep -n "OLD_NAMES\|dropOldNames\|newNamesOnly" gui` finds nothing; all 12 e2e pass |
| GO-03 | Review the D612 work (G1 to G28) in one pass: Red sweeps the nine PRs for stale links, saved hashes and forms that send a removed flag; Orange checks nothing got slower (the Node view now runs plain `status`); White checks every parity entry and `/api/` shape | shared list | every read the views make | done R24 (Red #1151, Orange #1155, White #1156; GUI-045 fixed #1152), merged R25 A | none | Red, Orange and White have each filled their `UNREVIEWED.md` cells for the nine rows; any in-round findings are fixed |
| GO-04 | GB-23: refused grind jobs (`refused: unknown key`, `unknown target`, `unknown hours`) show in the Work view's jobs and schedule tables with `poon`'s reason. The Node view's Health check shows doctor's three `policy` warnings. A schedule write `poon` refuses shows its error | Source CU-15, R86/R87 (#1013, #1017) | `grind jobs`, `grind schedule`, `doctor` | done R24 A (D630) | none | `work.mjs` adds a refused job to node.json and sees its row and reason, and Remove still works; the Health check shows the warning text |
| GO-05 | GB-22: decide with Source. Either `poon pools` gets a `-followed` filter and the History view drops its stop after four empty pages (D553), or GB-22 closes as not needed | White R20 D S11 | `pools` | closed R24 A (D631): Source plans no filter | Source answer | the backlog row is closed, either with the change (`history.mjs` passes) or with the reason |
| GO-06 | ORANGE-033 (GUI Orange R22 C) is answered by CO-12d: `status` lost `pools[]` and `-counts`. Grey closes P1, P2 and White's compat terms in the Source backlog, with D621 as the reason, or passes on to the Source lead anything still slow | GUI Orange R22 C (#1000) | `status`, `doctor` | done R24 A (D631): Source closed the rows in R103 A | none | The ORANGE-033 rows in `docs/backlog/source.md` say closed, or name the Source row that carries them |
| GO-07 | Records: archive the GUI decisions that are finished; clear `UNREVIEWED.md` rows that are fully reviewed (D557 to D572 are already Unused, D596); FEATURES GUI rows, CHANGELOG and THREADS rows | AGENTS.md (milestone end) | none | done R25 A: GUI decisions archived (`docs/archive/decisions/gui-up-to-credit-series-only.md`); 23 rows cleared; the guide row stays (White checks it at the tag) | GO-03 | `scripts/check-decisions.sh` passes; no `UNREVIEWED.md` row has all its cells filled |
| GO-08 | Final checks on the last round's `main` | milestone rule | all | done R25 D: White ran the full check set on 0314d2e (#1161) | all rows | `gofmt -l .` is clean; `go -C gui vet ./...` and `go -C gui test -race -count=1 ./...` pass; the Windows and macOS builds pass; all 12 e2e pass; `go test ./pkg/cli -run Doc` passes |

## Rounds (plan)

- Warm-up (all colours, no code): handover notes, and the two Source
  asks above.
- Round 1 Part A: GO-04, plus GO-05 if Source answers, plus GO-06's
  records. Part B: Red's sweep for GO-03. Part C: Blue, and Orange at low
  for its GO-03 numbers. Part D: White agrees the done tests and checks
  GO-01 to GO-03.
- Round 2 (if needed): fixes, GO-07 and GO-08, then White confirms.
