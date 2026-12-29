# GUI/Rainbow review: GUI Rounds 20 to 22 (end of the GUI clean up milestone)

## Summary

GUI/White confirmed the GUI clean up milestone in Round 22 (#1001): 19
rows, GC-01 to GC-19, three of them added in-round from Red's notes. One
condition is carried, C-G2. It is GC-03's GB-04 and GB-05, which became
GUI work only when Source CU-09 (#989) dropped the old names at 02:53 UTC,
during White's Part D. Grey takes it first in the next GUI Part A.

The milestone took a warm-up and four working rounds (R19 to R22), about
4 h 40 min from the warm-up's start to White's confirmation. That is well
inside the six-round flag. Red found nothing in the whole milestone, and
its end sweep (#997) was clean. Orange's one low run (ORANGE-033, #1000)
confirmed GC-04: 90 ms and 2 reads at 256 series, against 6.2 to 6.9 s
and 257 reads before. Grey's context stayed at 120 to 150 KB with no
compaction. GitHub Actions were stopped on billing from 01:04 UTC, so
R20 to R22 ran on local checks alone and lost no time to runners.

Part logs are the one habit that keeps slipping. No cadence change.

## Milestone at a glance

| Round | Rows closed (confirmed by White) | Round time (about) | Notes |
| --- | --- | --- | --- |
| R18 | warm-up | 5 min | All six ready by 23:02; 2 of 6 full warm-up logs |
| R19 | 6 (GC-01, 02, 05, 06, 08, 16) | 1 h 55 min | About 75 min of it was Actions; C-G1 closed |
| R20 | 6 (GC-09, 10, 12, 13, 17, 18) | 35 min | GC-04 built, numbers waited on Orange; GC-17, GC-18 from Red's R19 notes |
| R21 | 4 (GC-07, 11, 19, GB-03 part of GC-03) | 40 min (Grey's start not logged) | GC-19 from Red's R20 note |
| R22 | 3 (GC-04, 14, 15) and the milestone | 50 min | Red end sweep clean; Orange 43 min; White waited for Orange and re-ran checks after Source CU-09 merged |

## What went well

- **Source reads up front (ROUND-17 proposal 1) worked.** Both GUI asks
  (CU-17, CU-18) were built in Source's first working round. No GUI row
  waited on a missing read. On step 9, four rows waited rounds.
- **Red's notes became in-round rows.** Grey triaged each note the next
  Part A (GC-16 to GC-19), Red verified them, and White confirmed them in
  the same round. Nothing piled up in the backlog.
- **Fast B and D parts.** Red took 2 to 5 minutes and White 3 to 7, apart
  from the last round.
- **No lanes needed.** Grey stayed far under 300 KB in its fresh thread
  (ROUND-17 proposal 3 did not trigger).
- **Orange's measure closed the open performance item.** ORANGE-032 P1
  (GC-04) was cut from 257 reads to 2.

## What cost time

1. **Actions in R19.** Covered in ROUND-19. Once Actions stopped on
   billing, rounds were 35 to 50 minutes. Local checks are the merge
   basis, so nothing was blocked. The docs-only CI suggestion (ROUND-19
   proposal 2) still waits on the owner, along with the billing stop.
2. **A Source merge during the GUI round.** Source CU-09 merged at 02:53,
   three minutes into White's Part D. White ran the full check set twice,
   and GC-03's tail turned into a carried condition (C-G2) instead of a
   closed row.
3. **Orange's run is the last round's long part (43 min).** This is
   expected at low and follows the owner's Source rule (the confirming
   review waits for Orange).
4. **Part logs.** Red's logs were short bullet lists in all five rounds
   (ROUND-17 proposal 2 and ROUND-19 proposal 1 have not held). Grey
   dropped the standard block in R21 and R22 (no started, finished or
   context lines). Orange's log has no finish time. White's logs were
   standard every round.

## Proposals

1. **Part logs become a rule check (for the owner).** Asking has not
   worked for two milestones. Proposal: GUI/White's Part D lists any part
   in the round whose PR lacks the standard block, and the coordinator
   asks that colour to fix its PR body before the round closes. This is a
   process change, so it needs the owner's OK before Rainbow writes it
   into AGENTS.md.
2. **Source tells GUI before a GUI-facing merge (within the rules).** When
   a Source PR changes something the GUI reads (names, JSON, commands) and
   a GUI round is running, the Source lead tells the coordinator, who
   tells GUI/Grey and GUI/White. Then White checks against a known commit,
   or the row waits a round on purpose. In R22 this was a two-minute
   difference.
3. **Carry the docs-only CI suggestion (ROUND-19 proposal 2) to the
   owner again** when Actions billing is sorted out, before Actions
   restart.

## Cadence for the next milestone

No change: Grey always (no lanes), Red high, Blue follows Red, Orange
low, Green none (owner), White high (locked), Rainbow medium. Rainbow
reviews the next GUI warm-up with the first working round, then
mid-milestone or after five working rounds, and the milestone's end.
Blue did not run in this milestone, because Red left no findings.

## Handover

Every GUI colour above none writes its handover note and moves to a fresh
thread at the milestone end (AGENTS.md). GUI/Rainbow's note is updated in
this PR for the move. This thread closes as `CLOSED: [GUI/Rainbow]
R18-R22`. The next GUI milestone is not set yet.

## Part log

```
round/part: GUI R20-R22 E
color: Rainbow
started / finished (UTC): 2026-12-02 03:35 / 03:50
waited (min): 0
base: origin/main ee7c5721 (with #997, #1000, #1001 open)
items: closed 0, opened 0
labels: none
rework: none
context: read ~30 KB, 0 compactions, fresh thread no (from R18)
friction: Actions stopped (billing)
```
