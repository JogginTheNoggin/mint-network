# GUI/Rainbow review: GUI Rounds 23 and 24 (warm-up and first working round, Credit-series only)

## Summary

The GUI's Credit-series only milestone (`docs/milestones/gui/credit-series-only-gui.md`,
GO-01 to GO-08) is on plan. GUI/White agreed all eight done tests in R24
Part D (#1156) and confirmed GO-01, GO-02, GO-04, GO-05 and GO-06. GO-03
is met once Blue's #1152 merges. GO-07 (records) and GO-08 (final checks)
are left for R25, as the list planned. So the milestone should close in
two working rounds, inside the three-round flag.

The warm-up took 13 minutes and R24 about 1 h 20 min, of which Orange's
low run was 54 minutes. The one-pass review of the nine GUI PRs merged
outside rounds (D612) was cheap and found one low bug (GUI-045). Every
part log was in the standard form except Grey's Part A, which had none
for the third round running. No cadence change.

## Rounds at a glance

| Round | Part | Who | Started / finished (UTC) | Notes |
| --- | --- | --- | --- | --- |
| R23 | warm-up | all six | 08:11 / 08:24 | Grey ready 08:15, Orange 08:13, Red 08:14, Blue 08:20, White and Rainbow 08:24. 8 questions in all (Grey 5, Blue 2, Rainbow 1), all answered but Rainbow's to the owner |
| R24 | A | Grey | not logged / 08:37 (PR) | GO-04 (D630), GO-05 closed (D631), GO-06 met, GUI-028 marked fixed, THREADS rows, the warm-up notes merged |
| R24 | B | Red | 08:38 / 08:48 | GO-03 sweep; GUI-045 (low, in-round) |
| R24 | C | Blue | 08:48 / 08:59 | GUI-045 fixed (#1152) |
| R24 | C | Orange (low) | 08:48 / 09:42 | GO-03 numbers: nothing slower; ORANGE-033 moot; ORANGE-034 to backlog |
| R24 | D | White | 08:48 / 09:47 | Ran beside Part C; 8 done tests agreed; 5 rows confirmed, GO-03 met with #1152; S12, S13 |

Round time: R24 from the end of the warm-up (08:24) to White's PR
(09:44), about 1 h 20 min. Context reads stayed small: Grey 115 KB in
the warm-up, Red 140 KB, White 120 KB, Blue and Orange 70 KB, no
compactions.

## Checks against the handover

- **GO-03 covered all nine outside-round PRs.** Each has an
  `UNREVIEWED.md` row (#1089 as "the D612 PR"), and Red, Orange and White
  filled their cells. White counts GO-03 met with #1152.
- **Source asks answered before Part A.** Both were answered in the
  warm-up through the Source lead (GB-22 not needed, D631; no unannounced
  reply changes). No GUI row waited on Source (ROUND-17 lesson held for
  the second milestone).
- **Part D woken with Part C.** White started at 08:48, the same minute
  as Blue and Orange, so the owner-approved coordinator habit (#1141)
  worked in GUI with no idle time.
- **No Source merge touched the GUI mid-round.** Source's #1153 and
  #1154 (09:08 to 09:11) were records only.
- **Handover notes.** All six have a Previous thread heading and are
  under 8 KB, but four are within 90 bytes of it (Red 8190, White 8188,
  Blue 8165, Grey 8130). Expect trimming at the next move.

## Work merged outside rounds (D612): what it cost

Nine GUI PRs were merged during Source's milestone 2 with no Red, Orange
or White review, so the GUI could drop each old-version form before
Source removed its flag. The review afterwards was one pass: Red's sweep
took 10 minutes, Orange's measure 54 minutes (its once-a-milestone run,
which was due anyway) and White's check about an hour beside it. It
found one low bug, GUI-045 (a pool number above 2^53 rounded by
`JSON.parse`, so a Work after a build in such a pool is refused), fixed
in the same round. White's S12 is the same kind in the Bounty view.

In-round review of nine PRs would have been nine Red parts and several
White parts spread over Source rounds. The one pass cost less. The risk
was the gap: the GUI ran a day with unreviewed changes, and GUI-045 was
live in that time. For a short, well-listed removal like D612, review
afterwards worked. It needs the conditions that were met here: an
`UNREVIEWED.md` row for every PR, and a named row (GO-03) in the next
milestone.

## What went well

- **The fastest warm-up yet with full logs.** All six declared ready in
  13 minutes, each with the three-line log.
- **Red's standard part log.** Red used the full block in both warm-up
  PRs and in R24 B, after two milestones of bullets (ROUND-17 proposal 2
  finally held, probably because the warm-up note said so).
- **Red's finding stayed in the round.** Found 08:48, fixed 08:59,
  checked by White on the merged tree before 09:47.

## What cost time

1. **Grey's Part A has no part log** (#1150), as in R21 and R22. The
   round's start time is unknown, and Part A's length can only be
   guessed from the warm-up end (about 13 minutes).
2. **Warm-up notes merged before their colour was ready.** Grey merged
   #1144 to #1148 between 08:14 and 08:16, during the warm-up, while
   AGENTS.md has them merged at the start of Part A. #1144 merged before
   Red's last commit, so Red needed a second PR (#1149).
3. **Orange's shallow clone** lacked the older compare base and had to
   fetch the full history. Minor.

## Proposals

1. **Grey's Part A log is checked at the Part B kickoff (within the
   rules).** The coordinator already reads Grey's "done" report before it
   starts Part B. If Grey's PR body has no standard part log, the
   coordinator asks Grey to add it before starting Part B. This is a
   one-minute check, needs no new rule, and it covers the one colour
   whose log keeps lapsing. ROUND-22 proposal 1 (White lists every
   missing log, needs the owner) stays open with the owner.
2. **Warm-up notes merge at Part A, as written (reminder, within the
   rules).** Grey merges a colour's warm-up note only after that colour
   has declared ready, or all of them in Part A. The coordinator's
   kickoff for the warm-up can say this in one line.
3. **Big numbers in GUI reads (for Red's end sweep, not a process
   change).** GUI-045 and S12 are the same defect in two views. Red's
   milestone-end sweep can grep every view for `JSON.parse` on replies
   that hold uint64 fields, so a third view is not found later.

## Cadence

No change: Grey always (no lanes), Red high, Blue follows Red, Orange
low, Green none (owner), White high (locked), Rainbow medium. Orange's
low run happened in R24 rather than the last round, as the list planned
for its GO-03 numbers; it is not due again in R25 unless Grey's timing
check shows a regression over 25%. Rainbow's next review is the
milestone's end (R25).

## Part log

```
round/part: GUI R23-R24 E
color: Rainbow
started / finished (UTC): 2026-12-04 09:44 / 09:55
waited (min): 0
base: origin/main f4e87bb (with #1151, #1152, #1155, #1156 open)
items: closed 0, opened 3 (ROUND-24 proposals)
labels: none
rework: none
context: read ~150 KB, 0 compactions, fresh thread no (from R23)
friction: Grey's Part A has no part log, so R24's start is estimated
```
