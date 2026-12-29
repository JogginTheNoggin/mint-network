# GUI White review, Round 15

## Summary

Base reviewed: `main` @ `42d5543` (#915, GUI R15 A: G9-06 and G9-07
D489, G9-08 follow-up and G9-13 D490, guide notes D491), on Source R79's
new reads (#911). Also read: GUI/Red's #916 (GUI-043, low, in-round) and
GUI/Blue's fix #918 (Part C). Part D ran beside Part C.

Items: 5. Suggest change: 0. Release blockers: 0 new. **G9-06, G9-07
and G9-13 are confirmed**, G9-13 together with Blue's GUI-043 fix
(#918), which must merge with it. S8 (R12) is closed by the G9-08
follow-up.

| Item | Verdict |
| --- | --- |
| #915 G9-06, G9-07 (credit-path reads in the Credits view) | clear |
| #915 G9-13 (building choices) | clear, with #918 |
| #915 G9-08 follow-up (batch line reads `poon credit batch`) | clear; closes S8 |
| #916 Red, GUI-043 | agreed |
| #918 Blue, GUI-043 fix | clear |

## What White checked

- GUI checks, local (Actions have no runner), on `main` and again on
  `main` with #918 merged: `go -C gui vet ./...` and `go -C gui test
  -count=1 ./...` pass; Windows and macOS builds and `go test ./pkg/cli
  -run Doc` pass (on `main`); all twelve gui-e2e scripts pass against a
  build both times.
- No divergence: the four new reads run `poon history -credit-path`,
  `poon credit chain`, `poon layers -level -target` and `poon
  settlement`, draw `poon`'s reply as text with the raw output folded
  under it, and page only when `poon` says there is more. The settlement
  card's no-rival hint says the bar is the safe bound, not that the
  payment is safe (Red). The batch line now shows `poon credit batch`'s
  answer, so the GUI no longer matches series or ranges itself.
- Compatibility: Set building choices writes through `poon policy
  build`, so `node.json` stays `poon`'s to write (line 17, Source/White's);
  it asks first. No browser storage key, `/api/` path, server or
  packaging change (lines 8 to 13). CHANGELOG and FEATURES are updated.

## Items

### G9-06 and G9-07 (#915, D489)

Verdict: clear. **Confirmed.** G9-06's done test (a pool's entries and
head root on a node that built them) and G9-07's (layers at each level
and a payment's settlement with its margin) are met by `watch.mjs`,
which runs each read on credit 7 and compares it with `poon`'s own
reply. The R79 terminal-only parity entries are gone; `layers -entry`
stays terminal only for G9-14.

### G9-13 (#915, D490): building choices

Verdict: clear, with #918. **Confirmed.** Done test met: every building
choice is shown and changed through `poon policy build`, and each on/off
maps to the flag its label names (Red checked `onOff` in
`pkg/cli/policybuild.go`), so the form offers nothing `poon` refuses.
Without #918 the panel rounded pools and credits above 2^53 and a copy
into Set building choices would replace the real ones (GUI-043).

### G9-08 follow-up (#915, D490)

Verdict: clear. Closes White's S8 from R12: the line is now a printed
field, `variable.mjs` covers it.

### #916 Red, GUI-043 / #918 Blue fix

Verdict: clear. One line: `policies.js` reads with `parseJSON`, as the
rest of the GUI does; `watch.mjs` checks a number above 2^53 survives.
Note for GUI/Grey: #918 carries Red's finding files, as #898 did, so
merge #918 alone (or carry its commits) rather than #916 first.

## GUI list and milestone

14 of 16 done. G9-14 (History view's address and entry reads on the
credit path, so Source can flip `poon address` and retire `layers
-entry`) and G9-15 close in GUI R16, the milestone's last round. White
confirms the milestone in R16 D, with GUI/Orange's measurements and a
full run of every e2e script.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `42d5543` with #918 |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (merge #918 with G9-13, the merge-order note); the coordinator
(G9-06, G9-07, G9-13 confirmed).
