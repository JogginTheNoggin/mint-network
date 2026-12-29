# GUI White review, Round 13

## Summary

Base reviewed: `main` @ `70aa484` (#906, GUI R13 A: G9-11 D471, G9-13
partly and waits D472, GB-10 D473). Also read: GUI/Red's #907 (docs
only, no finding, two backlog notes). No Part C this round.

Items: 4. Suggest change: 0. Release blockers: 0 new. **G9-11 is
confirmed.** **G9-13's wait is agreed** (its numeric limits and the
follow budget's skipped batches are done; the building choices wait on
a Source read and set).

**For Source's S9-03: `-entry` on `poon bounty post` may now be
dropped.** No GUI form sends it. One `-entry` stays in use: the History
view's read `poon layers -entry` (`history.js`), which G9-14 moves; it
is not on S9-03's list, and must stay until GUI/White confirms G9-14.
`poon work -entry` goes with S9-04, and no GUI form sends it either.

| Item | Verdict |
| --- | --- |
| #906 G9-11 (build, grind, work and bounty at a level) | clear |
| #906 G9-13 partly, waits (D472) | clear |
| #906 GB-10 (a throwing `onResult` is reported) | clear |
| #907 Red (docs) | clear |

## What White checked

- GUI checks on `70aa484`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; all twelve gui-e2e scripts pass against a build in one
  run (terminal, views, qol, watch, viewonly, bounds, work, streams,
  parity, variable, network, history). Source R79 A's docs changes on
  `main` break nothing in the GUI.
- `-entry`: no form in `gui/web/static` sends it; parity keeps `work
  -entry` and `bounty post -entry` only as terminal-only entries, each
  naming the Source item that retires it. The one remaining use is the
  History view's `poon layers -entry` read (line 321 of `history.js`).
- No divergence: every new flag is one `poon` takes (Red #907), values
  go as flag values, and Add a layer is filled from `poon`'s printed
  `kind`, `hash` and `pool`; the skipped batches are `poon follow`'s
  `skipped`, drawn as text. GB-10 changes only how a view's own error is
  reported.
- Compatibility: no browser storage key, `/api/` path, server or
  packaging change (lines 8 to 13). Grind jobs and schedules set here
  are written to `node.json` by `poon` (line 17, Source/White's).
  CHANGELOG and FEATURES are updated.

## Items

### G9-11 (#906, D471): build, grind, work and bounty at a level

Verdict: clear. **Confirmed.** Done test met: `-level`, `-pool-id` and
`-target` have left `LEFT_OUT` for those commands; no form sends
`-entry`; `work.mjs` builds a credit entry in the GUI, adds a
credit-entry layer through Add a layer and grinds at the pool-entry
level.

Red's notes are agreed for the backlog: show an offer's level and target
in both Bounty tables (note 1), and fill Series from what the build ran
with on Add a layer (note 2). Neither lets the GUI send something
`poon` would not check.

### G9-13 partly (#906, D472): node policy settings

Verdict: clear. The step 8 numeric limits are in Set limits with
`poon`'s ranges, and the Node view names the batches left out of the
follow budget. The building choices (D367) have no `poon` read or set;
waiting for Source R79 A's command keeps the GUI from writing
`node.json` itself. White agrees. Its done test ("the form refuses
nothing `poon` takes and offers nothing it refuses") applies once that
command exists.

### GB-10 (#906, D473)

Verdict: clear. A throwing `onResult` now shows as a page error and the
form or panel gives its button back (`work.mjs`). That closes White's
R11 note: a lost error can no longer hide a view that misreads `poon`.

### #907 GUI/Red, Part B

Verdict: clear. Docs only.

## GUI list

10 of 16 done. Open: G9-14, G9-15, G9-16. Waiting on Source R79 A's CLI
reads: G9-06, G9-07, G9-13. G9-14 must also take the History view off
`poon layers -entry` before S9-03 or S9-04 drops that flag.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `70aa484` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (Red's two notes; `poon layers -entry` in G9-14); the
coordinator (G9-11 confirmed, S9-03 may drop `bounty post -entry`,
G9-13's wait agreed).
