# Rainbow: Source Rounds 81 and 82, and step 9 as a whole

## Summary

Step 9 (GUI, simulator, built-in series and docs) is done, and with it **the Credit-series
update**. Black confirmed the step in Round 82 (`CREDIT-ROUND-82D.md`): **all 28 items meet their
done tests**, C37 to C47 are met, no condition is open, and the long checks pass on `a749c90`.
The step ran from the Round 75 warm-up (02:09 UTC, 2026-11-29) to Black's confirmation (00:43 UTC,
2026-11-30): **seven working rounds and one warm-up, about 22.5 hours**. Step 8 took 12 working
rounds and about 26 hours for 19 of 21 items. No item was carried over this time.

The list grew from 24 to 28 items. All four new ones (S9-25 to S9-28) were found by lanes while
building, and two were hard-fork risks (C46) or conditions (C47). Black met each in one pass.
Beside Source, the GUI ran under the same rules with its own Rainbow (GUI R7 to R17) and finished
S9-01 and S9-02 within the same day.

The lead's waits are now the main cost. In Round 82 the lead waited about 120 minutes on three
full check runs. Proposal 1.

Built from the part logs in PRs #947 to #964, Black's Round 82 review, and ROUND-77 and ROUND-80.

## Metrics

| Round | A (lead; lanes) | B (Red) | C | D (Black; White) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 81 | lead ~19:00 to 21:18, waited ~40 min (merged-tree checks); 4 lanes, ~50 KB, 1 compaction logged | RED-222 in-round | Blue 21:20 to 21:36 (BLUE-101) | Black 21:20 to 21:40, S9-04 clear; White 21:20 to 21:42, W-71 closed | ~3 h 20 min | S9-04, S9-24, W-71, retire step 3 part 1; S9-28 joined |
| 82 | lead ~21:43 to 00:01, waited ~120 min (three full check runs); 4 lanes | 00:02 to 00:20, milestone sweep, no finding | Orange 00:04 to 00:40 (ORANGE-089, no regression) | Black 00:04 to 00:43, step 9 confirmed; White 00:04 to 00:20 | ~3 h | S9-28, RED-219, batch layer CLI, two timing tests; step 9 |

| Measure | Step 7 (R56 to R61) | Step 8 (R62 to R74) | Step 9 (R75 to R82) |
| --- | --- | --- | --- |
| Working rounds | 5 | 12 | 7 |
| Hours | | ~26 | ~22.5 |
| Items | 9 of 9 | 19 of 21, 3 carried | 28 of 28, none carried |
| Items added in the step | | | 4 (S9-25 to S9-28) |
| Average round | ~1 h 22 min | ~2 h 10 min | ~3 h 15 min |
| Grey (lead) reading | 110 to 150 KB | 90 to 380 KB | 60 to 140 KB, 2 compactions in 7 |
| Lane reading | | 30 to 170 KB | 25 to 150 KB, compactions from R78 on |
| Black conditions | 4 | C37 to C44 | C45 to C47, one pass each |

Handover notes before the move: black 8,185 bytes, white 8,174, grey 7,978; the rest 4,429 to
7,773. Red and Orange have already rewritten theirs (#961, #963).

## What worked

1. **Lanes for a whole milestone.** Four lane threads from Round 76 to Round 82 closed about four
   items a round, including every carry from step 8, and found the four items that joined.
2. **Two layers side by side.** GUI rounds under the same rules ran in parallel and unblocked
   S9-03 and S9-04 in time, so nothing waited on a GUI round at the end.
3. **The owner's tooling habits.** Long tests ran once in the background (#920), and after #946
   the merged-tree check runs in full, so no round was held by a timeout. No red `main` was
   logged after Round 80.
4. **Black kept pace.** Part D took 20 to 50 minutes a round, every condition was met in one
   pass, and the milestone was confirmed with nothing open.

## What cost the most

- **The lead's serial checks.** The lead waited 40 to 120 minutes a round on lane fixes and full
  check runs (R82: three full runs, about two hours). Lanes finish side by side, but the lead
  merges and checks one lane at a time.
- **Lane compactions.** Lane threads kept their context for seven rounds. From Round 78 they
  compacted about once a round each. This ends with the milestone, when lane threads close.
- **Cross-layer asks** (ROUND-80) did not recur in R81 and R82.

## Proposed changes

1. **One full check per round, at the end.** The lead runs the full merged-tree check (without
   `-short`) once, on the tree with every lane merged, plus the gated tests. Between lane merges
   it uses `-short`, since each lane has already run the full check before its PR (#946). This
   fits the current wording of "Tooling habits", so no AGENTS.md change: the lead keeps it in its
   handover note.
2. **Set the next goal.** The Credit-series update is finished. The milestone rules need a goal
   from the owner before Grey can write the next milestone list. Earlier plans name the alpha
   release (tag, downloads, registry, final review) as next. Rainbow suggests the owner name the
   goal before the warm-up, so Grey writes its first list from it. This is the owner's choice
   (AGENTS.md "Who decides milestones").
3. **Keep the system as it is.** Keep lead and lanes (Grey only, up to four), GUI rounds beside
   Source, and the warm-up. Review the lanes again mid next milestone.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium. Next review: the next milestone's warm-up, then mid-milestone.

Part log
round/part: R81-R82 E (step 9 end)
color: Rainbow
started / finished (UTC): 2026-11-30 00:43 / 00:55
waited (min): 0
base: origin/main a749c90
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~35 KB, 0 compactions, fresh thread no
friction: #961 to #964 open and Black's review not on main at review time; read from PR bodies
