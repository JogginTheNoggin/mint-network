# Source cadence levels

Set by Rainbow; the owner may modify or override any level before a round
starts, and the owner's choice wins. Levels change only between rounds. Rules
and level meanings: AGENTS.md, "Milestone lists, triage and the part log",
Cadence.

| Colour | Level | Notes |
| --- | --- | --- |
| Grey | always | Runs every round (Part A) |
| Red | high | Scoped to the round's new changes; full sweep in the milestone's last round |
| Blue | follows Red | Runs whenever Red leaves in-round findings |
| Orange | low | Runs in Part C beside Blue (from Round 30); last round before Black confirms the milestone; called early on a >25% benchmark regression |
| Green | none | |
| White | on call | Any team (Black first) may call it into a Part D when it judges it necessary, for example a byte-form or compatibility change or a release |
| Black | high (locked) | May not be lowered |
| Rainbow | medium | Reviews each milestone's warm-up, then mid-milestone or after five working rounds, and the milestone end (high for Rounds 56 to 59 only) |

## Changes

| From round | Change | Reason | Set by |
| --- | --- | --- | --- |
| 28 | First levels, as above | Credit-series build-out: keep rounds on the milestone list | Owner approved Rainbow's recommendation, 2026-11-25 |
| 30 | Orange moves from Part B to Part C, beside Blue (level unchanged) | Blue no longer waits on Orange's measurements | Owner, 2026-11-25 |
| 31 | Rainbow high to medium, as planned; next review R35 or at half of step 6 | Rounds are stable; a per-round review adds little | Rainbow |
| 35 | White low to on call; any team may call it in. White joins R35 Part D for D307/D309 (S6-01, S6-05) at Black's call | White is needed at specific changes, not on a fixed beat | Owner override, 2026-11-26 |
| 38 | Rainbow stays medium; next review after Round 42 or in step 6's last round, whichever is first | The mid-milestone review ran early in Round 37 (step 6 at 16 of 30) | Rainbow |
| 43 | Rainbow stays medium; next review in step 6's last round, or after Round 47, whichever is first | Step 6 is at 22 of 30, so the milestone end is likely to come first | Rainbow |
| 48 | Part D starts with Part C: Black (and White when called) review Grey's base while Blue and Orange work, then add their output (levels unchanged) | Saves about 20 minutes in each round with a Red finding (ROUND-42 proposal 1) | Owner, 2026-11-26 |
| 48 | Rainbow stays medium; next review in step 6's last round (about R50), or after Round 52, whichever is first | Reviewed R43 to R47 at the five-round mark | Rainbow |
| 55 | Rainbow stays medium for step 7; next review mid step 7, or after Round 59, whichever is first | Step 6 confirmed in Round 54 | Rainbow |
| 56 | Milestone end: Grey archives finished milestones' decisions; each colour hands over to a fresh thread (Grey, Black, Blue from R56; others at their next part). Levels unchanged | Context load rose to 150 to 400 KB per part; decisions.md 711 KB (ROUND-54) | Owner, 2026-11-27 |
| 56 | Rainbow medium to high for Rounds 56 to 59, then medium | A new approach (archive, fresh threads) needs a review every round to check it is working | Owner asked, Rainbow set, 2026-11-27 |
| 58 | Round 58 is a warm-up round (all colours, no code, in their current threads); warm-up rules widened: questions to old threads, current colours or the owner, answers kept in handover notes | Test the warm-up and handover notes before the next milestone | Owner, 2026-11-27 |
| 60 | Rainbow high to medium, as planned; next review in step 7's last round (about R61), then the next milestone's warm-up | The archive and fresh threads are measured (ROUND-59) | Rainbow |
| next warm-up | Each colour logs its warm-up in three lines (start/ready, questions to whom, reading) in its ready message and note commit | Lets Rainbow review the warm-up (ROUND-59 proposal 1) | Owner, 2026-11-27 |
| 62 | Rainbow stays medium for step 8; reviews the step 8 warm-up (R62), then mid step 8 or after five working rounds, whichever is first | Step 7 confirmed in Round 61 (ROUND-61) | Rainbow |
| 70 | Grey runs Part A as a lead plus up to four lanes (P9, AGENTS.md "Grey's lead and lanes"); levels unchanged; Rainbow reviews Round 70, the first round with lanes | Grey read 300 to 380 KB and compacted in every Part A from R64 to R68 (ROUND-68 proposal 1) | Owner, 2026-11-28 |
| next Part A | Grey's lead writes the lanes' decision entries into docs/decisions.md from each lane PR; lanes log in the standard block (levels unchanged) | Every lane merge after the first conflicted in docs/decisions.md in Round 70 (ROUND-70 proposal 1) | Owner, 2026-11-28 |
| next milestone | Rainbow stays medium; reviews the next warm-up, then mid-milestone or after five working rounds | Step 8 confirmed in Round 74 (ROUND-74) | Rainbow |
| 78 | No change; Rainbow reviews mid step 9 or after five working rounds (Round 80) | Warm-up and first two working rounds reviewed (ROUND-77) | Rainbow |
| next round | Two tooling habits in AGENTS.md: long tests once, gated, in the background (`-timeout 30m`, `-short` for quick checks); `-s ours` only for an old branch head (levels unchanged) | Long tests set R73 and R74 length; a `-s ours` merge of main nearly dropped Black files (ROUND-74 proposals 1 and 2) | Owner, 2026-11-29 |
| 81 | No change; Orange (low) runs in step 9's last round; Rainbow reviews step 9's end | Mid step 9 reviewed (ROUND-80) | Rainbow |
| next milestone | Rainbow stays medium; reviews the next warm-up, then mid-milestone or after five working rounds | Step 9 and the Credit-series update confirmed in Round 82 (ROUND-82) | Rainbow |
| next milestone | Rainbow stays medium; reviews the next warm-up, then mid-milestone or after five working rounds | Clean-up confirmed in Round 87 (ROUND-87) | Rainbow |
| 90 | No change; Rainbow reviews at the end of Credit-series only 1 (about R92) or after five working rounds | Warm-up and first working round reviewed (ROUND-89) | Rainbow |
| next milestone | No change; Rainbow reviews milestone 2's warm-up, then mid-milestone or after five working rounds | Credit-series only 1 confirmed in Round 95 (ROUND-95) | Rainbow |
| next milestone | No change; the levels table's Rainbow row corrected to medium (stale since Round 60, a record fix). Rainbow asks the coordinator to wake it at the next list's mid-milestone round | Credit-series only 2 confirmed in Round 106; the mid-milestone review did not run because Rainbow was not woken (ROUND-106) | Rainbow |
| next round | AGENTS.md: long checks rerun only the unfinished steps after a container restart; lanes marked paused; CI marked stopped by the billing limit (levels unchanged) | Black lost about 90 minutes to restarts in R97 and R99; the lanes and CI text was stale (ROUND-106 proposal 3) | Owner, 2026-12-04 |
