# GUI White review, Round 20 (clean up milestone)

## Summary

Base reviewed: `main` @ `68d09f8` (#990, GUI R20 A: GC-04, GC-09,
GC-10, GC-12, GC-13, GC-17, GC-18; D548 to D552). Also read: GUI/Red's
#991 (Part B, no finding, GC-17 and GC-18 verified, one backlog note).
No Part C (Red left no in-round finding; Orange not due).

**Confirmed: GC-09, GC-10, GC-12, GC-13, GC-17, GC-18. GC-04 is
confirmed for compatibility; its numbers wait on GUI/Orange's low
round, as its done test says.** Items: 7. Suggest change: 0. New
suggestion: S11 (backlog). Release blockers: 0 new. Next suggestion
S12, next condition C-G2 (none open).

**For Source:**

- **The GUI no longer runs plain `poon pools`** (GC-12). Nothing in
  `gui/web/static` calls it; the History Pools screen reads `poon series
  followed` and `poon pools -credit-path -series S -limit 500` (with
  `-from` for later pages). Whether plain `pools` stays is Source's
  call; the GUI does not need it.
- **Keep:** `followed`, `start_credit_serial_id` and
  `end_credit_serial_id` on `pools -credit-path` rows (CU-17);
  `level_name` on `bounty list` offers (CU-18); `policy export
  -network` and its `{"network": ...}` reply (D229). The GUI now reads
  each of them.
- **S11 (ask, backlog):** a `-followed` filter on `pools -credit-path`
  (Red R20 B note). Today the GUI skips rows with `followed: false`
  itself and may read many 500-row pages to find a few followed pools in
  a large series. With the filter, the node answers the question and the
  GUI only lays it out (White's standing rule: ask Source for the figure
  rather than match in the GUI). Until then the GUI's skip is a filter
  on a field the node prints, not arithmetic, so no change is asked now.

## Checks

On `68d09f8`, local (worktree): `gofmt -l .` clean; `go -C gui vet
./...`; `go -C gui test -race -count=1 ./...`; Windows and macOS
builds; `go test ./pkg/cli -run Doc`; `poon-gui` built and every
gui-e2e script run with `node gui/e2e/<name>.mjs <binary>`:
all 12 pass (terminal, views, qol, watch, viewonly, bounds, work,
streams, parity, variable, network, history).

GitHub Actions: still stopped (account billing); no run started steps
on #990, so local runs are the record (G8).

## Items

| Item | Verdict | Notes |
| --- | --- | --- |
| GC-04 (ORANGE-032 P1, D548) | clear for compatibility; numbers wait on Orange | Reads go one after another (`history.mjs` stubs two followed series and sees one credit-path read before the first rows, then Show more reads the next). Against an older node: a row without `followed` is shown (only an explicit `false` is skipped); a failed page shows poon's error and keeps the rows drawn. Reads, bytes and peak memory against Orange's R17 figures are GUI/Orange's check in its low round |
| GC-12 (D548) | clear | No plain `poon pools` left in `gui/web/static`; `history.mjs` asserts the two commands; `parity.mjs` passes |
| GC-13 (D549) | clear | Both Bounty tables show `level_name` as the node prints it; the GUI maps no number; a missing name shows empty. GB-11 done, GB-09 closed with its reason |
| GC-17 (D550) | clear | At level batch Pool and serial are hidden and so not sent (`views.js` sends `''` for a hidden field); a separate required Batch version id field fills `-target`; `work.mjs` asserts both directions |
| GC-18 (D551) | clear | The Versions table's batch id is drawn by `render`, so a click copies the whole id |
| GC-10 (D552) | clear | `network.js` runs `poon policy export -network` (a flag `poon policy export -h` lists) and shows only `test` or `real`; anything else is unknown, as before. `network.mjs` asserts every network read is that line |
| GC-09 | clear | `grep -rnE "until S[0-9]\|retires it\|once a GUI round" gui/` finds nothing; the reworded reasons (pool-wide reads for rival claims and older-style data until the first tag, D512, D524) are true |

Checklist (`README.md`, 17 lines): no `/api/` shape, saved browser key
or settings file changed; every new read or flag is one `poon CMD -h`
lists; no human-text parsing; the only GUI-side selection is S11's skip
(noted above). Lines 1 to 17 hold or are n/a.

## Open rows after this round

GC-03, GC-07, GC-11, GC-14, GC-15 and GC-04's Orange check. White's
own: fill its cells in `security/gui/UNREVIEWED.md` (GC-14) when Grey
takes that row.

Part log
round/part: GUI R20 D
color: White
started / finished (UTC): 2026-12-02 01:53 / 2026-12-02 01:57
items: confirmed 6 (GC-09, GC-10, GC-12, GC-13, GC-17, GC-18), GC-04 for compatibility (numbers wait on Orange)
suggestions: 1 (S11, backlog: Source `pools -credit-path -followed`)
context: read ~40 KB this part, 0 compactions, thread from R18
friction: Actions stopped (billing); local runs only
