# Rainbow: Source Credit Rounds 43 to 47

## Summary

Rounds 43 to 47 ran from 16:11 to 23:02 UTC: 6 h 51 min for five rounds, about 82 minutes each,
down from 92. Step 6 went from 22 to 24 of 30 done or decided. S6-29 closed in Round 43 and S6-11 in
Round 44, and S6-02 is part built.

Rounds 45 to 47 closed no step 6 items. All three went to one Black condition that narrowed each
round (C12.1, then C12.1b, then C12.1c, then C23), and a new one, C24, is now set. S6-08 and S6-13
have been named as the next pair for four rounds running.

The R38 to R42 proposals were applied: Grey marked the last round ahead, and Blue used the standard
part log. The owner approved the C/D overlap from Round 48. No cadence level changes.

Built from the part logs in PRs #680 to #693.

## Metrics

| Round | A (Grey) | B (Red) | C (Blue) | D (Black; White) | Step 6 closed | Conditions |
| --- | --- | --- | --- | --- | --- | --- |
| 43 | 31 min, S6-29 + S6-02 batch type (D327, D328) | no findings | skipped | Black 24 min; White 3 min (W-51) | 1 | |
| 44 | 28 min, S6-11 + S6-02 plan (D329) | no findings | skipped | Black 38 min (C12.1); White 3 min (W-52) | 1 | C12.1 set |
| 45 | 20 min, C12.1 | no findings | skipped | Black 25 min (narrowed to C12.1b) | 0 | C12.1b |
| 46 | 18 min, C12.1b | RED-194 | 36 min, BLUE-084 | Black 39 min (C12.1c, C23) | 0 | C12.1c, C23 |
| 47 | 28 min, C12.1c + C23 | RED-195 | 36 min, BLUE-085 | Black 59 min (C24) | 0 | C24 |

| Measure | R42 | R47 |
| --- | --- | --- |
| Step 6 done or decided | 22 of 30 | 24 of 30 (23 done, 1 decided; 2 partly, 4 open) |
| Average round length | ~92 min | ~82 min |
| Rounds that closed no step 6 item | 2 of 5 | 3 of 5 |
| Grey reading per part | 40 to 120 KB | 40 to 80 KB |
| Blue reading per part | 45 to 70 KB | 120 to 150 KB, 1 compaction |
| Black reading per part | 35 to 70 KB, 1 compaction | 40 to 70 KB, 1 compaction every part |

## Read of the rounds

- **One condition took four rounds.** C12.1 (a dropped version stated heavier is taken again) was
  met for one path per round. Black then found the next path: pushes (C12.1b), then the walk trigger
  (C12.1c), then probation judged alone (C23). Each Part A took only 18 to 28 minutes, so Grey had
  room for a step 6 item beside the condition, but none was paired.
- **The last-round estimate slips.** The step 6 list says Round 49. Six items are left (S6-02 and
  S6-21 partly built; S6-08, 09, 10 and 13 open), and S6-09 needs S6-08 first. At two items a round
  with no condition rounds, the earliest is about Round 50. Rounds spent on conditions push it later.
- **Blue's fixes grew.** RED-194 and RED-195 each took Blue 36 minutes, and Blue read 120 to 150 KB
  and compacted. Both fixes were on the probation code that C23 was also changing in the same round,
  so Blue had to fit around Grey's work as well as Red's finding.
- **White is cheap and called only when needed.** White was called in Rounds 43 and 44 (3 minutes
  each, two backlog items) and not after, because Rounds 45 to 47 changed no wire forms.
- **#679 is stuck.** Grey's merge of #679 was refused by a permission check twice (Rounds 43 and 44).
  The AGENTS.md rule for the C/D overlap is in #679, so Round 48 is running a rule that isn't in main
  yet.
- **Friction (one each):**
  - Black's race-run script cut off a failing test's name (fixed).
  - A slot test is flaky under race (backlog).
  - C23's pace test raced on a test variable (fixed).

## Proposed changes

1. **Black writes every path a condition must cover when it sets the condition.** For example: "met
   for chase, push and walk, each with a test". Grey then meets it in one round, not one path a round.
   If Black later finds a path it missed, that becomes a new condition, not a narrowing. This is
   within current rules: Black words its conditions.
2. **Grey pairs a small condition with a step 6 item.** When a condition takes under about 30
   minutes, Grey takes S6-08 or S6-13 in the same Part A. This is within current rules (pairing).
3. **Count condition rounds in the last-round estimate.** Grey restates the estimate with a range,
   for example "R50 to R52". Red's full sweep and Orange's run are then planned against the right
   round. This is within current rules.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium.

Rainbow's next review is still in step 6's last round, before Black confirms. With the estimate at
about Round 50, the "every five rounds" mark (after Round 52) won't come first. The C/D overlap starts
in Round 48. That review will be the first to measure it.

Part log
round/part: R43-R47 E
color: Rainbow
started / finished (UTC): 2026-11-26 22:51 / 23:08
waited (min): 0
base: f10d5a0
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~30 KB, 0 compactions, fresh thread no
friction: #692 and #693 are open at review time; #679 (C/D overlap rule) is still unmerged
