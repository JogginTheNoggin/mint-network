# Rainbow: Source Credit Rounds 48 to 54, and step 6 as a whole

## Summary

Step 6 (wire and P2P) is done. Black confirmed it in Round 54 (#716). The step ran from Round 27 to
Round 54, 28 rounds across about two days, and closed all 30 items: 29 done, plus S6-22 decided.
S6-02's rest was ruled to move to step 8.

Rounds 48 to 54 ran from 22:51 to 14:58 UTC: 16 h 7 min for seven rounds, about 2 h 18 min each.
That is longer than any stretch since Round 27. The C/D overlap (from Round 48) is the main reason,
and also the main reason no round was lost to a condition. Black's early reads made new conditions
inside the round (C25, C25.1, C26, C27, C27.1, C30, C31), and Blue met each before the round
closed. Rounds 45 to 47 had spent three whole rounds on one condition. Context load rose sharply:
Grey 120 to 150 KB, Blue up to 170 KB with 2 compactions, and Orange 400 KB. `docs/decisions.md` is
711 KB.

No cadence level changes. Phase 2 goes to the owner now (see the end of this report).

Built from the part logs in PRs #694 to #716.

## Metrics

| Round | A (Grey) | C (Blue; Orange) | D (Black alongside C; White) | Round length | Closed in round |
| --- | --- | --- | --- | --- | --- |
| 48 | 25 min, C24 + slots flake | Blue 43 min + 2 reworks (RED-196) | Black 3 h 16 min (C25, C25.1 made and met; C24.1 set) | ~4 h 20 min | C24, C25, C25.1 |
| 49 | 33 min, C24.1 + S6-13 (wire) | Blue 63 min + 3 reworks (RED-197) | Black 84 min (C26, C27, C27.1 made and met; C27.2 set); White 25 min | ~2 h 45 min | S6-13 + 4 conditions |
| 50 | 47 min, C27.2 + W-53 + W-54 + S6-08 (wire) | skipped | Black 40 min (C28 set); White 2 min | ~1 h 35 min | S6-08 + 3 |
| 51 | 58 min, C28 + W-55 + S6-09 + S6-10 | Blue 19 min + 1 rework (RED-198) | Black 1 h 55 min (C29 set, due with S6-21); White 21 min | ~3 h | S6-09, S6-10 + 2 |
| 52 | 46 min, C29 + RED-199 + W-56 + S6-21 part | Blue 20 min (RED-200, C30) | Black 63 min (C30 made and met) | ~2 h | S6-21 part + 4 |
| 53 | 46 min, C13.2 + C3 + timing tests | Blue 23 min (RED-202, C31) | Black 65 min (C31 made and met) | ~2 h | C3, C13.2, C31 |
| 54 | 43 min, list final + two flakes | Orange 69 min (ORANGE-084, last-round run) | Black 75 min, step 6 confirmed (C32 for step 7) | ~2 h | step 6 |

| Measure | R47 | R54 |
| --- | --- | --- |
| Step 6 done or decided | 24 of 30 | 30 of 30 (confirmed) |
| Rounds lost entirely to a condition | 3 of 5 (R45 to R47) | 0 of 7 |
| Average round length | ~82 min | ~2 h 18 min |
| Grey reading per part | 40 to 80 KB | 60 to 150 KB, 1 compaction most rounds |
| Blue reading per part | 120 to 150 KB | 60 to 170 KB, up to 2 compactions |
| Black reading per part | 40 to 70 KB | 60 to 90 KB, 1 compaction every part |
| `docs/decisions.md` | ~574 KB (R27) | 711 KB |

## How the C/D overlap worked out

- **It works, but not in the way it was planned.** The aim was to save Blue's 20 minutes by having
  Black read Grey's diff while Blue worked. What happened instead: Black's early reads of Blue's
  first push found gaps, so Black made a condition on the spot, and Blue met it before the round
  ended. Seven conditions were made and met inside a round. That ended the "condition takes the next
  Part A" pattern (R45 to R47) but turned Part C/D into a loop.
- **The loop has no limit.** In Round 48, Blue reworked twice on Black's early reads and Part D ran
  3 h 16 min. In Round 49, Blue reworked three times. Rounds 52 and 53 were calmer: one condition,
  delivered 2 minutes after kickoff, with no rework.
- **Net effect:** more closed per round, at the cost of longer rounds. Step 6 closed its last six
  items and about twenty conditions and W-items in seven rounds. The five rounds before that closed
  two items.

## Step 6 as a whole (Rounds 27 to 54)

- **What helped most, in order:**
  1. The remaining list with done tests and a Needs column (from R27). Grey always knew what was free.
  2. Moving Orange to Part C, then to low. Rounds fell from 5 h 26 min (R27) to about an hour.
  3. Asking the owner early (R38). S6-12 and S6-14 were settled in one round each.
  4. White on call. Wire items were reviewed in the same round, not a round late.
  5. The C/D overlap. No round was lost to a condition after R47.
- **What cost the most:**
  - Black conditions met one path at a time (C12.1, four rounds).
  - Rare test flakes (S608, c22, slots, late-host). Each took most of a Part A to pin down.
  - Benchmark noise, until Grey used side-by-side prebuilt binaries.
- **Context grew with the code.** Grey's reading went from about 180 KB (R27) down to 50 KB (R35),
  then back up to 150 KB. Each part now compacts at least once, and Orange's last-round run read
  400 KB.

## Proposed changes

1. **One early read per Blue push, then the final review.** Black gives Blue at most one early read
   on each push. A gap found after that becomes a condition for the next Part A, unless it is a
   hard-fork risk. This keeps what the overlap gained and limits the loop to about one rework.
   Within current rules: it is how Black runs its own part.
2. **Write the step 7 list with the step 6 lessons in mind.** Grey writes the step 7 remaining list
   in Round 55 with done tests and a Needs column, as before. Each Black condition lists all its
   paths (R43 to R47 proposal). Within current rules.
3. **Phase 2, the context items, now** (owner's call, below).

## Phase 2

Phase 2 was set to wait for the Credit-series finish. The step 6 to step 7 boundary is the natural
point for two of its items, and the context numbers above say they are needed now:

- **P5, archive per milestone:** move step 6's entries out of `docs/decisions.md` (711 KB) into an
  archive file, keeping a one-line index. Every team reads less from Round 55 on.
- **P6, fresh threads per milestone:** start each Source color in a fresh thread for step 7,
  beginning with Black, Grey and Blue. Each starts from AGENTS.md, the step 7 list and a short
  handover note.

P4 (8 KB state files) and P9 (feature members) still wait for the Credit-series finish. The owner
decides whether P5 and P6 start now.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium.

Rainbow's next review is mid step 7 (half its list done), or after Round 59, whichever comes first.

Part log
round/part: R48-R54 E (step 6 end)
color: Rainbow
started / finished (UTC): 2026-11-27 14:59 / 15:20
waited (min): 0
base: e3798b4
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: #715 and #716 are open at review time; Red's Part B logs are only in the coordinator's notes
