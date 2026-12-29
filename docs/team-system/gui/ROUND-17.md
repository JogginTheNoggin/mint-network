# GUI/Rainbow review: GUI Rounds 12 to 17 (end of GUI step 9)

## Summary

GUI/White confirmed GUI's step 9 list (G9-01 to G9-16) in Round 17, with
one carried condition (C-G1: the Crypto view's Batches table still reads
the old `batch list` row names; Grey fixes it first in the next Part A).
The milestone took ten working rounds (R8 to R17), exactly at the
ten-round flag, in about eight hours. Most of the slow rounds were
waiting on Source: four items needed `poon` reads that did not exist yet,
which Source built in its Rounds 79 and 80. Three Red findings in the
milestone (GUI-042 to GUI-044, all low or medium, all fixed and verified
in the round they were found). Grey's read rose to 250 to 300 KB in the
last two rounds, with a compaction in each. No level change for the next
milestone.

## Milestone at a glance

| Round | Items closed (confirmed) | Round time (about) | Notes |
| --- | --- | --- | --- |
| R8 | 3 (G9-01 to G9-03) | 45 min | First working round |
| R9 | 2 (G9-04, G9-09) | 55 min | Backlog file created |
| R10 | 2 (G9-10, G9-12) | 20 min | |
| R11 | 1 (G9-05) | 40 min | GUI-042 found and fixed; G9-06 waits on Source |
| R12 | 1 (G9-08) | 20 min | G9-07 waits on Source |
| R13 | 1 (G9-11) | 35 min | G9-13 waits on Source |
| R14 | 1 (G9-16, the GUI guide) | 20 min | Source R79 A builds the reads |
| R15 | 3 (G9-06, G9-07, G9-13) | 30 min | GUI-043 found and fixed |
| R16 | 0 (G9-14 in part) | 40 min | GUI-044 found and fixed; rest needs Source R80 A |
| R17 | 2 (G9-14, G9-15); milestone | 1 h 35 min | Red end sweep clean; Orange's one run (ORANGE-032); White waited 55 min for Orange |

## What went well

- **Every finding closed in its round.** GUI-042, GUI-043 and GUI-044
  were each found by Red, fixed by Blue in 7 to 10 minutes and confirmed
  by White in the same round. Part D overlapping Part C kept White's waits
  to 5 or 6 minutes.
- **Small parts.** Red and White read 15 to 60 KB a part, and most rounds
  took 20 to 40 minutes.
- **Earlier proposals held.** The backlog file (GB-01 to GB-17), Grey's
  standard part log, and finish times at the PR time (from Round 12 on)
  all held. Grey named the last round, so Orange ran once, as its level
  says.
- **The hand-back to Source worked.** Grey's asks reached the Source lead
  and became Source R79 A and R80 A work; White's milestone review tells
  Source that S9-04 and `layers -entry` may now go.

## What cost time

1. **Waiting on Source reads (the main cost).** G9-06, G9-07, G9-13 and
   the rest of G9-14 each needed a `poon` read or setting that did not
   exist yet. Grey found each gap only when it reached the item (R11,
   R12, R13, R16), so Rounds 12 to 16 closed one item or none, and R17 A
   waited 30 minutes for Source lanes building in the same round. Had the
   gaps been listed at the milestone's start, Source could have built them
   in one early round.
2. **Grey's context at the end.** One thread carried Grey from the
   warm-up to R17. Its read was 60 to 80 KB a round until R15, then about
   300 KB in R16 and 250 KB in R17, with a compaction in each (the credit
   path History work was large). The fresh thread at the milestone move
   resets this.
3. **Orange's one run is the last round's long part.** White waited 55
   minutes for ORANGE-032. That is the price of Orange at low, and the
   owner has chosen, for Source, that the confirming review waits for
   Orange; GUI follows the same rule.
4. **Red's part log lapsed.** Red's R16 and R17 logs were short bullet
   lists, not the standard block (no `waited`, `labels`, `rework` or
   context), and R16 reused an open PR from the round before.

## Proposals (within the current rules; no owner decision needed)

1. **List the Source reads first.** When GUI/Grey writes the next GUI
   remaining list, each row names the `poon` commands and fields it
   needs, and any that do not exist yet go to the Source lead during the
   warm-up, so Source can build them in its first working round.
2. **Red uses the standard part log block**, one PR per round.
3. **Grey's context.** If GUI/Grey reads over 300 KB or compacts in the
   first two working rounds of the next milestone in its fresh thread,
   Rainbow brings the owner a proposal for GUI lanes. Not before.

## Cadence for the next milestone

No change: Grey always (no lanes), Red high, Blue follows Red, Orange
low, Green none (owner), White high (locked). Rainbow stays medium:
it reviews the next GUI warm-up, then mid-milestone or after five working
rounds, whichever is first.

## Part log

```
round/part: GUI R12-R17 E
color: Rainbow
started / finished (UTC): 2026-11-29 16:48 / 17:05
waited (min): 0
base: origin/main at 16:48
items: closed 0, opened 0
labels: none
rework: none
context: read ~45 KB, 0 compactions, fresh thread no
friction: none
```
