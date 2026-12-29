# GUI White review, Round 12

## Summary

Base reviewed: `main` @ `5e4c3d8` (#901, GUI R12 A: G9-08 D468, G9-07
waits D469, and Blue's GUI-042 fix from the closed #898 merged in). Also
read: GUI/Red's #902 (docs only, no finding, GUI-042 verified). No
Part C this round.

Items: 4. Suggest change: 0. Release blockers: 0 new. **G9-08 is
confirmed**, with one note (S8). **G9-07's wait is agreed.** GUI-042's
fix is on `main` as White confirmed it in R11 D.

| Item | Verdict |
| --- | --- |
| #901 G9-08 (Claim a credit: open or closed batch) | clear with notes (S8) |
| #901 G9-07 to waits (D469) | clear |
| #901 GUI-042 fix (from #898) | clear |
| #902 Red (docs) | clear |

## What White checked

- GUI checks on `5e4c3d8`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; all twelve gui-e2e scripts pass against a build in one
  run (terminal, views, qol, watch, viewonly, bounds, work, streams,
  parity, variable, network, history). Grey's one-off `watch.mjs` fail
  at the GUI-008 stream count did not recur here.
- GUI-042: `credits.js` on `main` matches #898 (both checks send
  `where.flags()`); Red verified it on this build.
- Compatibility: no browser storage key, `/api/` path, server or
  packaging change (lines 8 to 13). The claim form sends exactly the
  flags it sent before. CHANGELOG and FEATURES are updated.

## Items

### G9-08 (#901, D468): open or closed batch on Claim a credit

Verdict: clear with notes. **Confirmed.** Done test met: `variable.mjs`
claims credit 5 in an open batch and shows `poon`'s closed-batch refusal
for credit 1, on a node under its own policy.

Divergence check: the claim itself is unchanged and `poon` decides it.
The new line, though, is worked out in the GUI: `batchKindOf` finds the
release whose range holds the serial, reads a closed batch from a
non-zero `claim_address` (the same rule as `series.Batch.Open`), and
picks the series by matching the Wallet's Series field against
`series followed` (id prefix or built-in name). Each step reads printed
fields, so nothing is wrong today, but it is the GUI interpreting
`poon`'s output rather than showing it, and the series match repeats
`poon`'s own `-series` resolution. Red's notes 1 and 2 show where such a
copy drifts (a stale line after a Series change; "pays this wallet's
address" when To a wallet policy is set).

**S8 (backlog, for Source through GUI/Grey):** ask Source for `poon` to
print the batch and its kind for a serial (for example `batch` and
`open` on `poon wallet claim`'s preview, or a per-serial batch list
row), so the line shows a printed field and the GUI matches no series
itself; until then, re-run the line on a Series or To a wallet policy
change (Red's notes) and keep it a hint. Same standing rule as S5: take
a field from `poon` rather than derive it in the GUI.

### G9-07 to waits (#901, D469)

Verdict: clear. Layers per level, settlement with bar and margin, and
the credit chain exist only as RPC (`/v1/layers/level`,
`/v1/settlement`, `/v1/credit/chain`). The GUI runs only `poon`, so
waiting for the CLI reads (Source R79 A, with G9-06's pool history) keeps
it a visual layer. White agrees. G9-07's done test should name those
commands once they exist.

### #902 GUI/Red, Part B

Verdict: clear. Docs only. Red's two notes are agreed and folded into
S8.

## GUI list

9 of 16 done; G9-06 and G9-07 wait on Source's CLI reads (R79 A); G9-11
still holds `-entry` for S9-03.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `5e4c3d8` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (S8, with Red's two notes); the coordinator (G9-08 confirmed,
G9-07's wait agreed).
