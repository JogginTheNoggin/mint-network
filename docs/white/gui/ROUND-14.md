# GUI White review, Round 14

## Summary

Base reviewed: `main` @ `26fef0c` (#909, GUI R14 A: G9-16 the GUI guide
D484, G9-15 parity checks its own lists D485, Red R13 note 2 D486). Also
read: GUI/Red's #910 (docs only, no finding, two notes on the guide).
No Part C this round.

Items: 4. Suggest change: 0. Release blockers: 0 new. **G9-16 is
confirmed**, with two guide notes for the backlog (Red's). G9-15's step
is clear; G9-15 itself closes last.

| Item | Verdict |
| --- | --- |
| #909 G9-16 (GUI guide in the new words) | clear with notes |
| #909 G9-15 step (parity fails on stale lists) | clear |
| #909 D486 (Add a layer fills Series) | clear |
| #910 Red (docs) | clear |

## What White checked

- GUI checks on `26fef0c`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; `go test ./pkg/cli -run Doc` passes; all twelve gui-e2e
  scripts pass against a build in one run (terminal, views, qol, watch,
  viewonly, bounds, work, streams, parity, variable, network, history).
- Guide words: a search of `docs/guide/gui/` for mint, ledger and part
  finds only "the `?t=` part" of a sign-in link, which is not an object.
- Release pages (White's part of the guide): Start here and How to run,
  stop and update still name the `poon-gui-VERSION-OS-ARCH` archive and
  `SHA256SUMS` as `docs/releasing.md` does, say data lives apart from
  the program so replacing it keeps settings, and that the Node view
  shows the node's version beside the GUI's. Upgrade needs no manual
  step, as White's rules ask.
- No divergence: the guide describes only screens that run `poon`; it
  says the building choices live in `node.json` until `poon` has a
  command for them, which matches G9-13's wait. D486 fills Series from
  what the build ran with, a value the person already sent.
- Compatibility: no browser storage key, `/api/` path, server or
  packaging change (lines 8 to 13). CHANGELOG and FEATURES are updated.

## Items

### G9-16 (#909, D484): the GUI guide in the new words

Verdict: clear with notes. **Confirmed.** Done test met: no guide page
says mint, ledger or part for a current object, and
`TestDocsNameRealCommands` passes. The shared `concepts.md` and the
headless guide stay Source's (S9-19).

Notes for the backlog (Red #910, agreed): Prove a credit should say that
Check a proof needs no running node but does read the series from the
node policy Settings names (GUI-042), and that a receiver checking a
payment fills in Must hold transaction with the payment's tid, or any
valid proof of that credit checks. Neither is wrong today; both would
save a confused user.

### G9-15 step (#909, D485): parity checks its own lists

Verdict: clear. `parity.mjs` now fails on a `LEFT_OUT` flag a form
sends, a `LEFT_OUT_SUBS` subcommand a view runs, or a `LEFT_OUT_CHOICES`
value a field offers. That makes the list self-cleaning, which G9-15's
"no `LEFT_OUT` entry for a step 8 command that has a form" needs.

### D486: Add a layer fills Series

Verdict: clear. Closes Red R13 note 2 (`work.mjs` checks it). Red R13
note 1 is GB-11, waiting on `poon` to print an offer's level by name.

### #910 GUI/Red, Part B

Verdict: clear. Docs only.

## GUI list

11 of 16 done. G9-06, G9-07, G9-13 wait on Source R79 A's CLI reads;
G9-14 waits on S9-03 and S9-04 (and must move the History view off
`poon layers -entry`); G9-15 closes last.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `26fef0c` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (Red's two guide notes); the coordinator (G9-16 confirmed).
