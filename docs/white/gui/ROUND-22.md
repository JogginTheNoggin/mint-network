# GUI White review, Round 22 (milestone end: clean up)

## Summary

Base reviewed: `main` @ `ebccacb` (#996, GUI R22 A: GC-14 and GC-15
records), and again @ `996daa9` after Source dropped the old `batch
list` names (CU-09, #989, merged 02:53 UTC). Also read: GUI/Red's #997
(milestone-end sweep, no finding) and GUI/Orange's Part C, #1000 (low run, docs only).
This is the clean up milestone's last round; as GUI's Black-role,
White confirms the milestone here.

**The GUI clean up milestone (GC-01 to GC-19) is confirmed, with one
carried condition, C-G2 (GC-03's GB-04 and GB-05, below).** Eighteen
rows are done and each done test holds; GC-03's last two parts only
became GUI work at 02:53 UTC this round, when Source CU-09 merged.
Items: 4 (#996, Red's #997, Orange's #1000, Source CU-09 as it touches
the GUI). Suggest change: 0. Release blockers: 0 new.

**For Source:**

- **The GUI works with no old names at all.** All 12 gui-e2e scripts
  pass on `996daa9`, where the node prints no `first_`/`last_` range names
  and `watch.OldNames` is gone. Nothing in `gui/web/static` reads an
  old name.
- **Keep** what the GUI reads now: `followed` and the credit range on
  `pools -credit-path` rows (CU-17), `level_name` on `bounty list`
  (CU-18), `policy export -network`, and `claim -parent`'s
  `PendingBuildReply` (`pool_entry.hash`).
- Pool-wide reads and builds stay in the terminal for rival claims and
  older-style data until the first tag (D512, D524, W-51); the GUI runs
  none of them, so their removal at the tag needs no GUI change.

## Checks

Full set, local (worktree), on both `ebccacb` and `996daa9`:
`gofmt -l .` clean; `go -C gui vet ./...`; `go -C gui test -race
-count=1 ./...`; Windows and macOS builds; `go test ./pkg/cli -run
Doc`; `poon-gui` built and all 12 gui-e2e scripts run with `node
gui/e2e/<name>.mjs <binary>` (terminal, views, qol, watch, viewonly,
bounds, work, streams, parity, variable, network, history): all pass on
both commits. GitHub Actions are stopped (account billing), so these
local runs are the record (G8).

## The rows (GC-01 to GC-19)

| Row | Done test | Status |
| --- | --- | --- |
| GC-01, GC-02, GC-05, GC-06, GC-08, GC-16 | met | Confirmed R19 D (ROUND-19); C-G1 closed |
| GC-09, GC-10, GC-12, GC-13, GC-17, GC-18 | met | Confirmed R20 D (ROUND-20) |
| GC-07, GC-11, GC-19 | met | Confirmed R21 D (ROUND-21) |
| GC-15 | met | #996: FEATURES, CHANGELOG, `docs/gui.md` (History and Pools rows now list the credit-path reads), guide (Pools stop), the stale `parity.mjs` comment fixed; `go test ./pkg/cli -run Doc` passes; White's 17-line checklist holds on `ebccacb` (no `/api/` shape, saved key or settings file changed this milestone; every flag sent is one `poon CMD -h` lists; no human-text parsing; nothing computed that the node does not print) |
| GC-04 | met | Compatible R20 D; numbers: at 256 followed series the screen opens in 90 to 92 ms with 2 reads (base 6.19 to 6.85 s, 257 reads), `poon-gui` peak 0.49 to 0.50 GB (base 1.08 to 1.11 GB), and the person's job stays in Jobs (#1000) |
| GC-14 | met (with #1000) | Red's and White's cells filled or dated (#994, #995); Orange's: all ten filled with a measurement or a dated reason (#1000); no open cell is left. Grey removes the rows that are now fully reviewed |
| GC-03 | not yet | GB-03 done R21 A (D554). GB-04 (strip the Watch stream) and GB-05 (Go test that `OLD_NAMES` matches `watch.OldNames`) were waiting on Source; CU-09 merged at 02:53 UTC and `watch.OldNames` is gone, so both are now GUI work: GB-05 becomes "remove `OLD_NAMES` and the strip, or keep it as a guard with no Source list to match", GB-04 the same choice for the Watch stream |

## Milestone verdict

Confirmed, with **C-G2 (carried condition, first GUI work of the next
GUI Part A):** close GB-04 and GB-05. With `watch.OldNames` gone, the
e2e `OLD_NAMES` strip has nothing in Source to match. Either drop the
strip and `OLD_NAMES` and assert instead that no `/api/run` answer, Watch
event or job output holds an old name, or keep the list as a frozen
guard and say so. The GUI itself reads no old name, and all 12 e2e
scripts pass on `996daa9` (no old names printed), so this is test
hygiene, not a user-facing gap. White confirms C-G2 in that round's
Part D.

**GUI/Orange's #1000:** GC-04 and GC-10 re-checked and holding (the
network badge now reads 109 B instead of 296 KB); the kit held on every
row. **ORANGE-033** (backlog, Source, no GUI change) is clear from the
compatibility side: P1 adds a query to `GET /v1/status` so the node
serves per-series totals; P2 has `poon doctor` ask once. The printed
JSON of `status -counts` and `doctor` must stay the same, byte for
byte, because the Node view, Getting started and the Health check read
it. One wording change for the Source lead: a newer `poon` against an
older node that lacks the query **must** fall back to adding up the
whole status (the proposal says "can"); an error there would break the
Node view against an older node. No file, wire, stored-form or
consensus change (node output and a local RPC reply only).

The GUI step 9 condition C-G1 was closed in R19 D. No condition but
C-G2 is open.

Part log
round/part: GUI R22 D
color: White
started / finished (UTC): 2026-12-02 02:50 / 2026-12-02 03:33
items: milestone confirmed (19 rows) with C-G2 carried; ORANGE-033 compat clear; full check set on two commits
suggestions: 0
context: read ~40 KB this part, 0 compactions, thread from R18
friction: Actions stopped (billing); Source CU-09 merged mid-part, so the check set ran twice
