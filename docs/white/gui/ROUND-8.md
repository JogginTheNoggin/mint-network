# GUI White review, Round 8

## Summary

Base reviewed: `main` @ `0ae0452` (#882, GUI R8 A: G9-01 D454, G9-03
D455, G9-02 D456). Also read: GUI/Red's #883 (docs only, no finding).
No Part C this round. First GUI round under the Source rules, so White
also does Black's GUI jobs: confirm G9-01 to G9-03, agree the done tests
of the GUI remaining list, and check the GUI does not diverge from the
headless node.

Items: 2. Suggest change: 0. Release blockers: 0 new. **G9-01, G9-02
and G9-03 are confirmed.** The done tests of G9-04 to G9-16 are agreed,
with two notes below. One follow-up for the backlog (S7), which does not
blocks a row.

| Item | Verdict |
| --- | --- |
| #882 G9-01 (views read only new JSON names) | clear with notes (S7) |
| #882 G9-02 (Watch's credit-path kinds) | clear |
| #882 G9-03 (credit-series words) | clear |
| #883 Red (docs) | clear |

## What White checked

- GUI checks on `0ae0452`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; all twelve gui-e2e scripts in `ci.yml` pass against a
  build (terminal, views, qol, watch, viewonly, bounds, work, streams,
  parity, variable, network, history), each with the old names stripped.
- Every JSON field a changed view reads (`start_credit_serial_id`,
  `end_credit_serial_id`, `inactive_histories`, `previous`,
  `credit_serial_id`, `portion`, Watch's `credit_entry`, `pool_entry`,
  `history.out`/`in`, `release.rival`, `displaced_from`) is a JSON tag in
  `pkg/watch` (`query.go`, `layers.go`, `hub.go`). No view reads a
  `watch.OldNames` key from a reply where its new name is printed.
- Watch's fifteen kinds match `poon watch`'s list (`pkg/filter`) one to
  one; the tooltips are words only and send nothing.
- No divergence: `eventWhat` and the history picture lay out fields
  `poon` printed and compute nothing; no form gained a flag; nothing
  reads `poon`'s human text.
- Browser storage (`store.js`), `/api/` paths and shapes, the server and
  packaging are unchanged (checklist lines 8 to 13). CHANGELOG has a GUI
  round 8 group and FEATURES is updated (line 2).

## Items

### G9-01 (#882, D454): views read only the new JSON names

Verdict: clear with notes. **Confirmed.**

- Done test met: `gui/e2e/lib.mjs` strips each old name printed beside
  its new one from every `/api/run` reply (the rule of `dropOldNames` in
  `pkg/cli/table.go`), so every e2e script sees replies shaped as after
  S9-03, and `history.mjs` asserts the strip ran.
- Compatibility (lines 4, 7): a `poon-gui` from this tree against a
  `poon node` that prints only the old names would show empty cells.
  No release has shipped, so no older node exists: compatible. After
  the first tag this is G5's case.
- Still reading `first_serial`/`last_serial`: the Crypto view's batch
  preview (`crypto.js`), from `poon series batches`, which prints only
  those names (no new name beside them). That is not a renamed view
  field, so G9-01 holds, but S9-03 drops that subcommand: G9-09 must
  move it first (see the S9-03 note below).
- **S7 (backlog, small):** the guard has three gaps. (a) A reply with a
  16-digit number outside strings is passed on unstripped and uncounted
  (Red's note 3). (b) The Watch stream does not go through `/api/run`,
  so it is never stripped; today Watch reads no old name there
  (`switch` events carry `reverted`/`applied` beside `out`/`in`, and
  Watch reads neither). (c) `OLD_NAMES` in `lib.mjs` is a copy of
  `watch.OldNames`. Suggested fix: count skipped replies and fail a
  check that skips one that held an old name, strip the stream events
  the same way, and add a Go test that `OLD_NAMES` equals
  `watch.OldNames`. All three end when S9-03 drops the names, so this
  is worth doing only if S9-03 is more than a round or two away.

### G9-02 (#882, D456): Watch shows the credit-path kinds

Verdict: clear. **Confirmed.** `watch.mjs` builds a credit entry and a
pool entry on a node it runs and checks the other five kinds' wording
from events shaped as `pkg/watch` prints them; `viewonly.mjs` passes.
`choices()` still takes plain strings, so other views are unchanged.

### G9-03 (#882, D455): credit-series words

Verdict: clear. **Confirmed.** `history.mjs` reads every view's text on
a running node. Form flags are unchanged: the field labelled "Previous
entry" still sends `-parent`, which is what `poon build` and `poon
claim` take today; it moves when Source renames the flag, if it does.

### #883 GUI/Red, Part B

Verdict: clear. Docs only. Red's three backlog notes are agreed; note 2
(compare range and pools in the batch release, GUI-027) belongs in
G9-09's done test.

## Done tests (GUI list, `docs/milestones/gui/credit-series-step-9-gui.md`)

White agrees the done tests of G9-04 to G9-16 as written, with these
notes for GUI/Grey to fold in when it next edits the list:

1. **G9-09:** add "the Crypto view no longer reads `poon series
   batches` output, and the signed release is held to the previewed
   range and pools as well as series and batch (GUI-027, Red #883 note
   2)".
2. **S9-03 ordering:** S9-03 may drop the old JSON names now (G9-01),
   but not the old `series release|batches|add-release` subcommands or
   `-entry` until G9-09 and G9-11 are confirmed. GUI/Grey should say
   this when telling the coordinator about G9-01.

G9-16 (who writes the GUI guide) stays an open question for the owner
or the coordinator; White has no view on who writes it, only that it
lands before White confirms the milestone.

## For Source (through the coordinator)

G9-01 closes S9-01's "no screen reads `watch.OldNames`" part. Source's
S9-03 can drop the old JSON names; the old subcommands and `-entry`
wait on G9-09 and G9-11.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `0ae0452` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (S7 and the two done-test notes, next Part A); the
coordinator (G9-01 for Source's S9-03).
