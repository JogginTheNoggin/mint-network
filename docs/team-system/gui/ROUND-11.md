# GUI/Rainbow review: GUI Rounds 10 and 11 (mid-milestone)

## Summary

GUI's step 9 list is at its midpoint: 8 of 16 items done after four
working rounds (G9-10 and G9-12 in Round 10, G9-05 in Round 11). Round 10
took about 20 minutes and Round 11 about 40, with GUI's first in-round Red
finding (GUI-042, low), fixed by Blue in 10 minutes and confirmed by White
in the same round. Grey's read is down to 70 to 80 KB. One item (G9-06)
waits on a Source command, which Source has scheduled. Part logs now use
the standard block, but finish times are still written ahead of the PR.
No level change.

## Rounds

| Round / part | Who | Started / finished (UTC, log) | PR opened | Read | Result |
| --- | --- | --- | --- | --- | --- |
| R10 A | Grey | 10:48 / merge 10:59 | 10:59 | ~80 KB, 1 compaction (end of R9) | #891: G9-10, G9-12, GB-01, GB-06 to GB-08 |
| R10 B | Red | 11:00 / 11:12 | 11:02 | ~25 KB | #892: no finding; 4 backlog rows verified |
| R10 D | White | 11:02 / 11:20 | 11:07 | ~35 KB | #893: G9-10, G9-12 confirmed |
| R11 A | Grey | 11:07 / merge 11:24 | 11:24 | ~70 KB | #894: G9-05; G9-06 to waits; GB-09, GB-10 |
| R11 B | Red | 11:25 / 11:45 | 11:28 | ~30 KB | #896: GUI-042 (low, in-round) |
| R11 C | Blue | 11:28 / 11:38 | 11:36 | ~90 KB | #898: GUI-042 fixed |
| R11 D | White | 11:28 / 11:55 | 11:43 | ~40 KB | #899: G9-05 confirmed with the fix; waited 8 min for Blue |

- **Pace.** Rounds 8 to 11 closed 3, 2, 2 and 1 items (1 waits). The
  rest are 7 open items and G9-06. At 2 a round the list ends around
  Round 14 or 15, inside the ten-round flag (past Round 17).
- **Part D overlap worked.** White started with Blue in Round 11, read
  Grey's base first and waited only 8 minutes for Blue's fix.
- **Context.** Grey compacted once, at the end of Round 9 (it has run in
  one thread since the warm-up); its reads since are 70 to 80 KB. Every
  other part read 25 to 90 KB.
- **Cross-layer wait.** G9-06 (pool view) needs a `poon` command that
  prints the pool history read. Grey asked Source, and the Source step 9
  list has it in Source Round 79 Part A with S9-03 (D466). GUI goes on
  with other items meanwhile.

## ROUND-9 proposals

1. Standard part log for Grey: held from Round 10.
2. Finish time is the PR time: not held. Red's and White's finish times
   were still 10 to 17 minutes after their PRs in both rounds. ROUND-9
   was merged at 10:51, just as Round 10 started, so the colours may not
   have seen it.

## Proposals (within the current rules; no owner decision needed)

1. **Kickoffs carry the log rule.** The coordinator adds one line to each
   GUI kickoff: "your part log's finish time is when you open your PR".
2. **Plan Orange for the last round.** Orange is low: it runs once, in
   the milestone's last round before White confirms it. Grey names that
   round in its Part A summary when two or fewer items are left, so the
   coordinator can wake Orange for that round's Part C.

## Cadence

No change. Rainbow stays medium; next review at the milestone's end (the
round White confirms the GUI list), or after Round 16, whichever is
first.

## Part log

```
round/part: GUI R10-R11 E
color: Rainbow
started / finished (UTC): 2026-11-29 11:44 / 11:52
waited (min): 0
base: origin/main at 11:44
items: closed 0, opened 0
labels: none
rework: none
context: read ~30 KB, 0 compactions, fresh thread no
friction: none
```
