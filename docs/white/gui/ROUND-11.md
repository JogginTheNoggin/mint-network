# GUI White review, Round 11

## Summary

Base reviewed: `main` @ `141ed78` (#894, GUI R11 A: G9-05 D465, G9-06
waits D466), checked on `main` @ `a9c7a3a` (the same GUI tree plus
Source R78 A). Also read: GUI/Red's #896 (GUI-042, low, in-round) and
GUI/Blue's fix #898 (Part C). Part D ran beside Part C.

Items: 4. Suggest change: 0. Release blockers: 0 new. **G9-05 is
confirmed**, together with Blue's GUI-042 fix (#898), which must merge
with it.

| Item | Verdict |
| --- | --- |
| #894 G9-05 (Credits view, `poon proof`) | clear, with #898 |
| #894 G9-06 to waits (D466) | clear |
| #896 Red, GUI-042 | agreed |
| #898 Blue, GUI-042 fix | clear |

## What White checked

- GUI checks, local (Actions have no runner), on `main` and again on
  `main` with #898 merged: `go -C gui vet ./...` and `go -C gui test
  -count=1 ./...` pass; Windows and macOS builds pass (on `main`); all
  twelve gui-e2e scripts pass against a build both times (terminal,
  views, qol, watch, viewonly, bounds, work, streams, parity, variable,
  network, history). Source R78 A's changes break nothing in the GUI.
- No divergence: the Credits view runs only `poon proof credit|head|
  check`, decodes no proof, and draws `poon`'s check as text, including
  what `poon` did not check and its note. A failing check shows `poon`'s
  reason and no card.
- Compatibility: proof files are written and read by `poon` (credit
  proof format 1, head proof `"format": 1`, both on Source/White's
  freeze list), so their file compatibility is Source's (line 17). The
  view adds no browser storage key, `/api/` path or server change, and
  nothing fetched at run time (lines 8 to 12). A picked proof goes to
  `poon` on its input with `poon`'s 64 MiB default cap. CHANGELOG and
  FEATURES are updated.

## Items

### G9-05 (#894, D465): the Credits view

Verdict: clear, with #898. **Confirmed.** Done test met: `watch.mjs`
opens credit 7, shows its chain (credit entries) and head from the
proof `poon` makes and checks, makes a head proof, checks a saved proof,
and a changed proof fails with `poon`'s reason. `proof head|credit|check`
have left parity's `LEFT_OUT_SUBS`.

Without #898 the view diverged in one way that matters (GUI-042): it
made a proof on the node chosen in Settings but checked it against
`poon`'s default node policy, so a test node's proofs always failed.
With #898 both checks send Settings' `-root` and `-policy`, the same as
the make forms; with Settings empty the command lines are unchanged.

### G9-06 to waits (#894, D466)

Verdict: clear. The pool history read exists only as RPC `GET
/v1/pool/history`; the GUI runs only `poon`, so a GUI read of the RPC
would be a second path the headless tools don't have. Waiting for the
CLI read (the Source lead, R79 A with S9-03) keeps the GUI a visual
layer. White agrees.

### #896 Red, GUI-042

Agreed: low, in-round; reproduced in Red's write-up and covered by
Blue's test.

### #898 Blue, GUI-042 fix

Verdict: clear. Two lines in `credits.js` add `...where.flags()`;
`watch.mjs` checks the job's args with a policy copy and that Check a
proof under a root whose policy lists no series fails, which `poon`'s
default policy would have passed. Blue showed each half fails the test
when reverted alone.

## Notes for GUI/Grey

- GB-10 (an `onResult` that throws is lost) touches every view; worth
  taking early, since a lost error there would hide a divergence.
- G9-06's done test should name the CLI read once Source adds it.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `a9c7a3a` with #898 |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (merge #898 with G9-05; GB-10; G9-06's test); the coordinator
(G9-05 confirmed with #898).
