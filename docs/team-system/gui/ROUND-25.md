# GUI/Rainbow review: GUI Round 25 (end of the Credit-series only milestone)

## Summary

GUI/White confirmed the GUI's Credit-series only milestone in Round 25
(#1161), with no carried condition. All eight rows (GO-01 to GO-08) meet
their done tests on `main` @ 0314d2e. Nothing of the pre-Credit-series
version is left in the GUI, so the GUI now matches Source's milestone 2.

The milestone took a warm-up and two working rounds, as its list
planned: about 2 h from the warm-up's start (08:11 UTC) to White's
confirmation (10:13). That is the shortest GUI milestone so far and
inside the three-round flag. Red found one low bug in the whole
milestone (GUI-045), fixed and verified inside it. Every part in R25
used the standard part log, Grey's included. No cadence change.

## Milestone at a glance

| Round | Rows closed (confirmed by White) | Round time (about) | Notes |
| --- | --- | --- | --- |
| R23 | warm-up | 13 min | All six ready by 08:24, all with the three-line log |
| R24 | 5 (GO-01, 02, 04, 05, 06); GO-03 met with #1152 | 1 h 20 min | GO-03 sweep found GUI-045, fixed in Part C; Orange's low run 54 min |
| R25 | 3 (GO-03, 07, 08) and the milestone | 30 min | Grey 14 min, Red's end sweep 6 min, no Part C, White 8 min |

R25 parts (UTC): A Grey 09:44 to 09:58 (#1159); B Red 09:59 to 10:05
(#1160); no Part C (no in-round finding, Orange already ran); D White
10:05 to 10:13 (#1161). R24's Part E ran beside R25 Part A and held
nothing.

## What went well

- **The plan held exactly.** The list said a warm-up and one or two
  working rounds; it took two. Grey's list named its Source asks up
  front, so no row waited on Source (third milestone running).
- **Reviewing outside-round work in one pass worked** (D612, GO-03; see
  ROUND-24). It cost one Red sweep and Orange's due run, and found one
  low bug.
- **Big-number rounding was closed across the GUI.** Blue fixed GUI-045,
  Grey fixed White's S12 in the Bounty view, and Red's end sweep read all
  21 remaining `JSON.parse` sites (ROUND-24 proposal 3). Two display-only
  hint lines go to the backlog.
- **Part logs were complete in R25.** Grey's Part A log is back
  (ROUND-24 proposal 1), and Red, Blue, Orange and White kept the
  standard block for the whole milestone.
- **Part D beside Part C** (owner-approved coordinator habit) kept White
  from idling in R24.

## What cost time

1. **Orange's low run (54 min in R24)** was the milestone's longest part,
   as expected at low. It found nothing slower and opened ORANGE-034,
   passed to the Source lead (P1) and the backlog (GB-24).
2. **Same-row merges.** Five PRs filled different cells of the same
   `UNREVIEWED.md` rows, and Grey merged them cell by cell with a script
   in R25 A. It cost little, but the friction line names it.
3. **Grey's read grew to 260 KB in R25 A** (115 KB in the warm-up). That
   is close to the 300 KB mark from ROUND-17, but fresh threads at the
   move reset it, so no lanes proposal.

## Proposals

1. **Keep the coordinator's Grey log check (within the rules).** ROUND-24
   proposal 1 worked in its first round. The coordinator keeps checking
   Grey's Part A log before starting Part B in the next milestone.
2. **Same-row cells: one file per colour is not needed yet (no change).**
   The cell-by-cell merge took Grey minutes. Rainbow will propose a
   layout change only if it costs a round again.
3. **ROUND-22 proposal 1 can close (for the owner).** With Red's,
   White's and now Grey's logs complete, the rule check White would run
   has nothing to catch. Rainbow withdraws it unless the owner wants it
   anyway; the docs-only CI suggestion (ROUND-22 proposal 3) still waits
   for Actions billing.

## Cadence for the next milestone

No change: Grey always (no lanes), Red high, Blue follows Red, Orange
low, Green none (owner), White high (locked), Rainbow medium. Rainbow
reviews the next GUI warm-up with its first working round, then
mid-milestone or after five working rounds, and the milestone's end. The
next GUI milestone is not set yet (it follows Source's next step).

## Handover

Every GUI colour above none writes its handover note and moves to a
fresh thread at the milestone end (AGENTS.md). GUI/Rainbow's note is
updated in this PR for the move. This thread closes as
`CLOSED: [GUI/Rainbow] R23-R25`.

## Part log

```
round/part: GUI R25 E
color: Rainbow
started / finished (UTC): 2026-12-04 10:11 / 10:20
waited (min): 0
base: origin/main 0314d2e (with #1160, #1161 open)
items: closed 3 (ROUND-24 proposals), opened 3 (ROUND-25 proposals)
labels: none
rework: none
context: read ~40 KB this part, 0 compactions, fresh thread no (from R23)
friction: none
```
