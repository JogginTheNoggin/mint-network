# GUI remaining list: clean up (after Credit-series step 9)

## Summary

The owner set the next milestone: clean up, before any other milestone.
This is the GUI team's remaining list for it, written by GUI/Grey before
the GUI warm-up in fresh threads. It carries what step 9 left open (C-G1,
ORANGE-032 P1), the first GitHub Actions baseline (CI began running on
2026-12-01, and its `gui-e2e` job fails), the lines in GUI records that
still say CI never runs, and the small leftovers of the credit-path move.
Each row has a "done" test. GUI/White agrees the tests in the first
working round's Part D and confirms the milestone at its end (the GUI has
no Black). Items join only through triage.

The GUI stays a visual layer: every screen reads `poon`'s JSON, every form
previews and runs a `poon` command line, and nothing is computed in the
GUI that the headless node does not print. No look changes. Per GUI
Rainbow's R17 proposal 1, each row names the `poon` reads it needs; a
read that does not exist yet goes to the Source lead in the warm-up.

State after GUI R22 A (the last working round): every row is done or
confirmed except GC-14 (GUI/Orange's cells, R22 C), GC-03 (GB-04 and
GB-05 wait on Source CU-09) and GC-04's numbers (GUI/Orange, R22 C).
GUI/White confirms the milestone in R22 D.

## What the GUI starts from (checked on `main` @ a749c90)

- GUI step 9 is done (G9-01 to G9-16, last work #933) and confirmed by
  GUI/White in #938 with one carried item, C-G1.
- The GUI R17 B to E PRs are open: #934 (Red), #937 (Orange,
  ORANGE-032), #938 (White), #939 (Rainbow).
- GitHub Actions now run on PRs. The first run with a GUI job (run
  46756103355, on #965, 2026-12-01 22:06 UTC) failed `gui-e2e` at
  `gui/e2e/watch.mjs:90`, "the watch has a stream". The job runs its
  scripts under `bash -e`, so the eight scripts after `watch.mjs`
  (viewonly, bounds, work, streams, parity, variable, network, history)
  did not run there. The `test` job's failures are Source's
  (`pkg/p2p` timing tests).
- Source keeps the old `batch list` row names until C-G1 lands, then
  drops them.

## Source reads to ask for in the warm-up

| Ask | For row | Status |
| --- | --- | --- |
| Each row of `poon pools -credit-path` carries the pool's credit range (GB-15, ORANGE-032 P2), so the Pools screen never reads plain `poon pools` | GC-12 | built: Source CU-17 (#982): each `rows` object of `pools -credit-path` has `start_credit_serial_id` and `end_credit_serial_id` (inclusive) |
| `poon bounty list` prints an offer's level by name, not a number (GB-11) | GC-13 | built: Source CU-18 (#982): each offer in `mine`, `held`, `done` has `level_name` (`batch`, `pool-entry`, `credit-entry`, `transaction`, `pool-wide`); numeric `level` stays until the GUI moves |
| Source drops the old `batch list` names once GC-02 is confirmed (the tail of S9-03) | GC-02, GC-03 | told R18; Source CU-09 waits on White's confirm |

## Rows

| Row | Item | Source | `poon` reads | Status | Depends | Done test |
| --- | --- | --- | --- | --- | --- | --- |
| GC-01 | Merge the step 9 end PRs #934, #937, #938 and #939 before any code, and fold their notes into the records | GUI R17 B to E | none | done R19 A, confirmed R19 D (#987): all ten PRs merged in the Part A PR; GB-18 added | none | All four merged into `main`; the backlog holds GB-15 to GB-17; `THREADS.md` and the handovers on `main` match |
| GC-02 | C-G1: the Crypto view's Batches table reads the new names | White R17 D (#938), carried | `poon batch list`: `start_credit_serial_id`, `end_credit_serial_id`, `start_pool_serial_id`, `end_pool_serial_id` | done R19 A (D531), confirmed R19 D (#987); C-G1 closed; Source drops the old names (CU-09, D546 to D547) | GC-01 | `crypto.js` `batchChain` reads no `first_serial`, `last_serial`, `first_pool` or `last_pool`; `views.mjs` asserts each Batches row's credit and pool ranges; `lib.mjs` `OLD_NAMES` holds `first_pool` and `last_pool`; GUI/White confirms in the same round's Part D; the Source lead is told so Source can drop the old names |
| GC-03 | The e2e old-name guard covers everything: count skipped answers and fail on one that held an old name (GB-03), strip the Watch stream and job output (GB-04), and a Go test that `OLD_NAMES` matches `watch.OldNames` (GB-05) | Red R8, White R8 | none | done 2026-12-03: GB-03 done R21 A (D554); with CU-09 (#989) `poon` prints no old name, so the strip goes and GB-04 and GB-05 close (shared old-version list, G8) | GC-02 | A seeded old name in a run answer, a Watch event or a job's output fails the e2e; `go -C gui test ./...` fails when the two lists differ; after Source drops the old names, GB-03 to GB-05 are closed |
| GC-04 | ORANGE-032 P1: the History Pools screen reads the followed pool ids, then only the series it draws, one read after another, so the person's Jobs are not crowded out | Orange R17 C (#937), White R17 | `poon pools`; `poon pools -credit-path -series S -limit N` | done R20 A (D548), compatible R20 D (#992); numbers wait on GUI/Orange | GC-01 | At 256 series the screen sends one read for the followed ids plus one per drawn series, never two at once (`history.mjs` counts them); the R17 probes (`/mnt/project-files/node-testing/gui-orange-r17/`: `mkhome.sh 256`, `pools.mjs`, `wire.sh`, `evict.mjs`; `gui/perf/measure.mjs` has no Pools scenario) show the screen's reads, bytes and `poon-gui` peak down against 257 reads, 198 MB and 6.95 to 7.50 s, and the person's job stays in Jobs; GUI/Orange checks it in its low round |
| GC-05 | CI baseline: `watch.mjs` "the watch has a stream" fails on the GitHub runner. Find why the watch job has no open stream when the test asks (a slow runner, the stream not yet opened, or `poon node` stopping), and fix the test's wait or the GUI, never by skipping | Actions run 46756103355 (2026-12-01) | `poon watch -kind tx,selected` | done R19 A (D532), confirmed R19 D (#987) | none | The `gui-e2e` job passes on GitHub, in a run whose jobs started their steps, on a head with the same `gui/` tree, with all 12 scripts run (while Actions are stopped, local runs are the record and the next run that starts is checked); `watch.mjs` passes 20 runs in a row locally; the cause is written in the PR body |
| GC-06 | The "CI never runs" lines in GUI records: the Grey, Red, Blue and Orange handovers and `docs/white/gui/README.md` item 14 say Actions never run. Say instead that Actions run on each PR, local checks still run before a merge, and a red GUI job is a finding to fix. AGENTS.md lines are the Source lead's | Coordinator, 2026-12-01 | none | done R19 A, confirmed R19 D (#987) (D533) | GC-05 | `grep -rniE "never run\|do not run\|no runner\|not running"` over `docs/team-system/gui/` and `docs/white/gui/` finds only dated round logs; the PR comment habit says "local checks plus Actions" |
| GC-07 | Build a rival claim on the credit path: words say pool entry, not entry, and the reply (`PendingBuildReply` since S9-28, D522) shows the pool entry's hash and the next step to grind it, as Build an entry does | Source S9-28 (R82 A) | `poon claim -parent`: `pool_entry.hash` | done R21 A (D555), confirmed R21 D (#995) | GC-01 | The e2e builds a rival claim and sees the pool entry hash and its grind step; `parity.mjs` passes; the guide's rival claim words match |
| GC-08 | Add a layer offers the batch level (`poon work -level batch -target ID`, #957) | Source (#957) | `poon work -level batch` | done R19 A, confirmed R19 D (#987) (D535) | GC-01 | Add a layer lists Batch; `LEFT_OUT_CHOICES['work -level'].batch` is gone; `work.mjs` previews a batch layer line |
| GC-09 | Stale words: the "until S9-04" comments in `pools.js` (pool-wide reads stay for rival claims and older data, D512), and `parity.mjs` reasons that name retired steps or "until a GUI round" (S8-19, "S9-04 retires it", "once a GUI round adopts it") | Grey R17 | none | done R20 A, confirmed R20 D (#992) | GC-08, GC-10 | `grep -rnE "until S[0-9]\|retires it\|once a GUI round"` in `gui/` finds only reasons that are still true |
| GC-10 | The network badge reads `poon policy export -network` (D229), not the whole policy (GB-16, ORANGE-030's GUI half) | Orange R17 (ORANGE-032 P3) | `poon policy export -network` | done R20 A (D552), confirmed R20 D (#992) | GC-01 | `network.js` runs that read; the `policy export` `network` LEFT_OUT entry gives the true reason (parity sees forms only); `network.mjs` passes; perf shows the smaller read |
| GC-11 | GB-17 (`address -holdings`, ORANGE-029's GUI half, low): close it or take it, with the reason | Orange R17 (ORANGE-032 P4) | `poon address -holdings N` | done R21 A (D556: GB-17 closed), confirmed R21 D (#995) | GC-01 | The backlog row says done or closed, with the reason |
| GC-12 | The Pools screen drops plain `poon pools` once Source adds a credit range to `pools -credit-path` rows (GB-15) | Orange R17 (ORANGE-032 P2) | `poon pools -credit-path` with a credit range per row (Source ask) | done R20 A (D548), confirmed R20 D (#992) | GC-04, Source | The screen reads only `pools -credit-path`; `history.mjs` and `parity.mjs` pass. If Source does not add it this milestone, the row moves to the backlog with the reason |
| GC-13 | Backlog triage of GB-09 (release file `/dev/stdin`, low) and GB-11 (offer level and target in the Bounty view) | Red R10, Red R13 | `poon bounty list` level name (Source ask) | done R20 A (D549), confirmed R20 D (#992) | GC-01 | Each row is done, closed with a reason, or left open with the Source ask named |
| GC-14 | `security/gui/UNREVIEWED.md`: every open Red, Orange or White cell is filled or carries a dated reason | Grey records | none | Red cells filled R21 B (#994), White cells R21 D (#995), both kept in R22 A; only Orange cells stay open, for GUI/Orange's low run in R22 C | GC-01 | No blank open cell; GUI/Red, GUI/Orange and GUI/White each read their rows once this milestone |
| GC-15 | Records match the code after the clean up: `docs/FEATURES.md` GUI rows, `CHANGELOG.md`, the GUI guide and `docs/gui.md` | Grey records | none | done R22 A: FEATURES (History, Pools and payments), CHANGELOG, `docs/gui.md` (History and Pools rows on the credit path), guide (Pools stop), `parity.mjs` comment (White R21 note) | GC-02 to GC-10 | `go test ./pkg/cli -run Doc` passes; GUI/White's checklist (`docs/white/gui/README.md`) holds on the last round's commit |
| GC-16 | GB-18: the History credit screen offers Claim it only when the `pending -credit-path -serial` read succeeded and was empty; a failed read says so | Red R17 B note (#934), triaged R19 A | `poon pending -credit-path -serial` | done R19 A, confirmed R19 D (#987) (D534) | GC-01 | `history.mjs` fails the pending read and sees the error and no Claim it link |
| GC-17 | GB-19: Add a layer at level batch hides Pool and serial and asks for a batch version id | Red R19 B note 1 (#986), triaged R20 A | `poon work -level batch -target ID` | done R20 A (D550), confirmed R20 D (#992) | GC-08 | `work.mjs` sees Pool, serial and the tip Target hidden at level batch and the line with only `-level batch -target` |
| GC-18 | GB-20: a batch version id in Batches of a series with Versions copies whole | Red R19 B note 2 (#986), triaged R20 A | `poon batch list -versions`: `batch_id` | done R20 A (D551), confirmed R20 D (#992) | GC-08 | `variable.mjs` finds each version's whole id in its title and the line saying a click copies it |
| GC-19 | GB-21: the Pools screen reads at most four pages with no followed pool per press, says how far it read, and Show more reads on | Red R20 B note (#991), triaged R21 A | `poon pools -credit-path -from` | done R21 A (D553), confirmed R21 D (#995) | GC-12 | `history.mjs` sees four reads, the line, and four more on Show more |

## Order

GC-01 opens the first Part A, then GC-02 (carried, first code) and GC-05
(so CI is green for every later PR), with GC-06 in the same round. GC-03,
GC-04, GC-07 and GC-08 follow, then GC-09 to GC-11, GC-13 and GC-14. GC-12
waits on Source. GC-15 closes the milestone. GUI/Orange (low) runs in the
last round before White confirms.

## Not in this milestone

- New forms: a form for `batch new -next` (White R17 S10) and finished
  offers and `wallet watch -tid` (GUI-GREEN-063). They stay in the backlog.
- Release items: the Linux `poon-gui` on glibc (S6, W-37), licences
  (W-38), the check set on the tagged commit (G8), the CHANGELOG GUI group
  (G7). They belong to the release milestone.
- Look changes: the Steel and Slate look stays.
