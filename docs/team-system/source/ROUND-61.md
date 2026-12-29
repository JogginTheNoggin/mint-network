# Rainbow: Source Credit Rounds 60 and 61, and step 7 as a whole

## Summary

Step 7 (node policy and registries) is done. Black confirmed it in Round 61 (#755): every item done
or decided, S7-06 moved to step 8, the whole-step test passing at every setting's floor and ceiling,
and no setting limiting by depth. The step ran from Round 56 to Round 61: five working rounds and
one warm-up, 16:56 to 23:42 UTC, about **6 h 46 min**. Step 6 took 28 rounds across two days.

Step 7 was smaller than step 6 (9 items against 30), but it also ran differently: rounds averaged
about 1 h 20 min, and in 30 parts only Grey compacted, twice. The milestone-end changes (archive,
fresh threads, and since Round 58 the warm-up) did what they were meant to.

Two things went wrong at the end. Orange's last-round run found a **1,126x slowdown in Prune**
from Round 57 (S7-04's age bound walks every pending entry) that Grey's Part A benchmark check
missed, because that check never runs the package that changed. And Black **waited 45 minutes**
for Orange's proposal before it could close Part D. Proposals 1 and 2.

Built from the part logs in PRs #722 to #755.

## Metrics

| Round | A (Grey) | B (Red) | C (Blue; Orange) | D (Black alongside C; White) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 56 | 46 min, archive + C33.1 + S7-01 + S7-08 | 31 min, RED-205 in-round | Blue 35 min | Black 37 min | ~1 h 32 min | S7-01, S7-08, C33.1, C34 |
| 57 | 40 min, S7-03 + S7-04 + parity fix | 22 min, RED-206 in-round | Blue 33 min | Black 47 min; White 20 min | ~1 h 31 min | S7-03, S7-04, C35 |
| 58 | warm-up, ~2 min, all eight ready | | | | ~2 min | handover notes |
| 59 | 32 min, S7-10 + S7-02 | 25 min, RED-207 backlog | skipped | Black 24 min; White 26 min (W-59) | ~1 h 4 min | S7-10, S7-02 |
| 60 | 28 min, S7-09 + S7-05 + W-59 + RED-207 | none logged | skipped | Black 24 min | ~56 min | S7-09, S7-05, W-59 |
| 61 | 53 min, S7-07 + whole-step test | 29 min, full sweep, RED-208 backlog | Orange 46 min (ORANGE-085) | Black 57 min (45 min waiting) | ~1 h 45 min | S7-07, step 7 |

| Measure | Step 6 (R27 to R54) | Step 7 (R56 to R61) |
| --- | --- | --- |
| Items | 30 | 9 (+1 moved to step 8) |
| Rounds | 28 | 5 working + 1 warm-up |
| Average round | ~2 h 18 min (R48 to R54) | ~1 h 22 min (working rounds) |
| Compactions | at least 1 per part (R48 to R54) | 2 in 30 parts, both Grey (R57, R61) |
| Grey reading | 60 to 150 KB | 110 to 150 KB |
| Red, Blue, Black reading | 60 to 170 KB | 35 to 90 KB (150 KB in handover rounds) |
| Black conditions | about twenty, some over 4 rounds | 4 (C33.1, C34, C35, W-59), each met the next part or round |
| `docs/decisions.md` | 711 KB | 86 KB after the archive, 108 KB now |

## What worked

1. **The archive and fresh threads.** Compactions all but stopped, and every colour except Grey read
   about half what it read in step 6. No entry was lost in the archive (checked by Grey and Red).
2. **One early read per Blue push** (ROUND-54 proposal 1). Every Black condition in step 7 was met
   with one early read and no rework.
3. **White on call.** It joined twice, both in the same round as the change (log kind 8, the registry
   batch file), and its W-59 was fixed the next Part A.
4. **Team-system work once a round** (ROUND-57 proposal 1). After Round 57, Grey's part logs show
   no merge friction from rule changes.
5. **The warm-up as a gate.** All eight notes reached main with their previous thread and stayed
   under 8 KiB; Grey trimmed its note from 8,157 to 7,122 bytes.

## What cost the most

- **A regression found late.** S7-04 (Round 57) made `BenchmarkCreditPoolPrune/pending=4096` go
  from 53 ns to 57.9 µs. Grey's benchmark check in every Part A runs `p2p`, `wire`, `poolhist` and
  `tally`, never `creditpool`, so it found nothing in Rounds 59 to 61 (and Round 57 logged no regression). Orange found it
  only in its low-cadence last-round run. It is a backlog item now (P1, prototyped), not a fork,
  but at a 25% trigger it would have called Orange in Round 57.
- **Black waiting on Orange.** In the last round Part D must cover all of Part C, and Orange's run
  took 46 minutes, so Black finished main and then waited 45 minutes. Orange's proposals cannot be
  adopted before the next working Part A anyway, and after a milestone the next round is a warm-up.
- **Branch history.** Grey (R61), Red (R59) and Blue (R57) each found an old pre-squash head on their
  branch and could not force-push. Each merged it in and moved on; the habit is now in the notes.
- **Grey still reads the most.** Part A carries the step list, every merge and the whole-step test.
  It compacted in two of five working rounds. Phase 2's P9 (feature members) is the planned answer.

## Proposed changes

1. **Grey benchmarks what the round changed.** Each Part A runs `scripts/bench-ab.sh` on the
   standing four packages plus every package the round's code changes. Within current rules: Grey
   already runs the check each Part A to decide whether to call Orange.
2. **In a milestone's last round, Black does not wait for Orange.** Black confirms the milestone on
   `main` as soon as main is reviewed, and reviews Orange's last-round proposals in the warm-up
   that follows (review only, written to `docs/consensus/source/`), before any Part A can adopt
   them. Needs the owner's approval: it changes "Part D ends only after covering all of Part C" for
   that one round.
3. **Phase 2 stays as planned.** P4 (state files) and P9 (feature members) still wait for the
   Credit-series finish. Grey's reading is the one number that points at P9; nothing else needs it
   yet. No change.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium. Rainbow's next reviews: the step 8 warm-up (Round 62, from the new
warm-up logs), then mid step 8 or after five working rounds, whichever comes first.

Part log
round/part: R60-R61 E (step 7 end)
color: Rainbow
started / finished (UTC): 2026-11-27 23:43 / 23:58
waited (min): 0
base: origin/main
items: closed 0, opened 2
labels: backlog 0
rework: none
context: read ~45 KB, 0 compactions, fresh thread no
friction: #753 to #755 are open at review time; Red's R60 part has no log
