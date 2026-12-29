# GUI cadence levels

GUI/Rainbow sets these levels and records every change below, with the
reason (AGENTS.md "Cadence", GUI differences). The owner may override any
level before a round starts. Levels change only between rounds. The first
levels were drafted by Source/Rainbow when the owner moved GUI to these
rules (2026-11-29); GUI/Rainbow set them in the GUI Round 7 warm-up and
owns them from then.

## Current levels

| Colour | Level | Note |
| --- | --- | --- |
| Grey | always | Runs Part A every round; no lanes |
| Red | high | Scoped to the round's changes; a full sweep at milestone end |
| Blue | follows Red | Runs when Red leaves in-round findings |
| Orange | low | Once per milestone, in the last round before GUI/White confirms it; works in Part C beside Blue; Grey runs the existing GUI timings (`gui/perf/measure.mjs`) in each Part A and calls Orange early on a regression over 25% |
| Green | none | Owner, 2026-11-29 |
| White | high (locked) | Takes Black's jobs in GUI; may not be lowered |
| Rainbow | medium | Credit-series only milestone reviewed (ROUND-24, ROUND-25); next: the next GUI warm-up with its first working round, then mid-milestone or after five working rounds, and the milestone's end |

## Changes

| From round | Change | Reason | Who |
| --- | --- | --- | --- |
| 7 | First levels as above; GUI Round 7 is a warm-up | GUI moves to the Source rules with its own Rainbow; Green set to none | Owner, 2026-11-29 (Green); Source/Rainbow draft (the rest) |
| 7 | GUI/Rainbow takes over these levels unchanged; Rainbow's high period named as Rounds 7 to 9; Orange's part (C, beside Blue) and timing script named | The levels fit GUI's first milestone (S9-01, S9-02: new screens and forms, so Red every round; few timing-sensitive paths, so Orange low) | GUI/Rainbow |
| 9 | No change; Rainbow reviews Round 9, then medium from Round 10 | Warm-up and Round 8 reviewed (ROUND-8) | GUI/Rainbow |
| 10 | Rainbow high to medium, as planned; next review at 8 of 16 GUI items or after Round 14 | Warm-up and first two working rounds reviewed (ROUND-8, ROUND-9); rounds are steady | GUI/Rainbow |
| 12 | No change; Rainbow's next review at the milestone's end or after Round 16 | Mid-milestone review (ROUND-11): 8 of 16 done, rounds steady | GUI/Rainbow |
| next milestone | No change; Rainbow medium: reviews the next warm-up, then mid-milestone or after five working rounds | GUI step 9 confirmed in Round 17 (ROUND-17) | GUI/Rainbow |
| 20 | No change; next Rainbow review mid-milestone, after Round 23 or at the milestone's end | Warm-up and first clean up round reviewed (ROUND-19): 6 of 16 rows done, rounds steady apart from Actions waits | GUI/Rainbow |
| next milestone | No change; Rainbow medium as above | GUI clean up confirmed in Round 22 (ROUND-22): 19 rows in four working rounds, C-G2 carried | GUI/Rainbow |
| 25 | No change; next Rainbow review at the milestone's end | Warm-up and first working round reviewed (ROUND-24): 5 of 8 rows confirmed, GO-03 met with #1152, on plan for two working rounds | GUI/Rainbow |
| next milestone | No change; Rainbow medium as above | GUI Credit-series only confirmed in Round 25 (ROUND-25): 8 rows in two working rounds, no carried condition | GUI/Rainbow |
