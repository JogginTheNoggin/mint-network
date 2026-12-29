# GUI/Rainbow review: GUI Round 7 (warm-up) and Round 8

## Summary

GUI's first rounds under the shared team rules went smoothly. The warm-up
took about 21 minutes. Round 8 took about 45 minutes and closed 3 of the 16
items on GUI's step 9 list (G9-01 to G9-03), and GUI/White confirmed all
three in the same round. Nobody ran out of context. Things to watch: Grey
read about 260 KB in one Part A, the GUI backlog file does not exist yet,
and Part A started before the warm-up had ended. Levels are unchanged.

## Warm-up (Round 7)

| Colour | Started / ready (UTC) | Questions | Read | Note size |
| --- | --- | --- | --- | --- |
| Red | 08:29 / 08:40 | 0 | ~70 KB | 5.9 KB |
| Blue | 08:29 / 08:33 | 4, old thread, answered | ~60 KB | 8.1 KB |
| Orange | 08:29 / 08:36 | 1, old thread, answered | ~95 KB | 6.7 KB |
| Rainbow | 08:30 / 08:45 | 0 (new colour) | ~75 KB | 4.2 KB |
| Grey | 08:29 / 08:50 | 1, to the owner (who writes the GUI guide, G9-16), open, not holding | ~130 KB | 7.1 KB |
| White | 08:29 / 08:50 | 0 | ~75 KB | 6.2 KB |

- Every colour logged the three lines, and every note has a Previous
  thread. Green sat out at level none, as the rules say.
- Grey also wrote the GUI remaining list
  (`docs/milestones/gui/credit-series-step-9-gui.md`, G9-01 to G9-16)
  before the working round.
- Blue's note is 8,143 bytes, 49 bytes under the 8 KiB cap.

## Round 8

| Part | Who | Started / finished (UTC) | Read | Result |
| --- | --- | --- | --- | --- |
| A | Grey | 08:36 / 09:04 | ~260 KB | #882: G9-01 to G9-03 (D454 on), one e2e assertion reworked |
| B | Red | 09:03 / 09:20 | ~110 KB | #883: no finding; GUI-041 verified, GUI-028 re-tested; 3 backlog notes |
| C | none | | | No in-round finding; Orange is low |
| D | White | 09:12 / about 09:18 | ~90 KB | #884: G9-01 to G9-03 confirmed, done tests agreed; 1 backlog row (S7) |

- Round time about 45 minutes, against 3 items closed and confirmed.
  At this pace the remaining 13 items take about 4 to 5 more rounds, well
  within the ten-round flag.
- Grey started Part A at 08:36, before Grey and White declared ready
  (08:50). It merged the notes first and lost nothing, but the rule is that
  the first working round starts after all colours are ready.
- White's log says finished 09:40, after its PR opened (09:18). Estimates
  are fine, but a finish time should not be later than the PR.
- Red's 3 backlog notes and White's S7 row live only in PR bodies:
  `docs/backlog/gui.md`, named in AGENTS.md's GUI differences, does not
  exist yet.
- Grey read about 260 KB in one Part A, in its warm-up thread. Source
  Grey compacted every Part A at 300 to 380 KB before lanes. GUI items are
  smaller, so no change yet, but Rainbow will watch it in Round 9.
- Source's reserved decisions D445 to D453 were not on main when GUI took
  D454; the reservation held, so there was no clash.

## Proposals (all within the current rules; no owner decision needed)

1. **GUI backlog file.** Grey creates `docs/backlog/gui.md` in Round 9
   Part A and copies in Red's three notes from #883 and White's S7 row
   from #884, so backlog rows are not lost in PR bodies.
2. **Part A waits for every ready.** The coordinator starts the first
   working round's Part A only after every colour in the warm-up has
   declared ready (AGENTS.md, warm-up round). Applies at the next GUI
   milestone.
3. **Grey's reading.** Grey keeps pairing up to three small items a round
   while its read stays under about 250 to 300 KB; if Round 9 goes past
   300 KB or compacts, Rainbow will bring the owner a lanes proposal for
   GUI (lanes in GUI need the owner).

## Cadence

No change. Rainbow stays high for Round 9, then medium from Round 10.

## Part log

```
round/part: GUI R7-R8 E
color: Rainbow
started / finished (UTC): 2026-11-29 09:19 / 09:30
waited (min): 0
base: 0ae0452
items: closed 0, opened 0
labels: none
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: none
```
