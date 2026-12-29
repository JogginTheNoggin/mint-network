# Rainbow: Source Rounds 96 to 106, the "Credit-series only 2" milestone

## Summary

Milestone 2 of "Credit-series only" is done, and with it the owner's whole
"Credit-series only" goal (D596). Black confirmed it in Round 106 Part D
(#1140) on the final `main` 33a435f. Both full `scripts/checks.sh` runs on
that commit (the lead's and Black's) passed every step. No condition is open,
and `pkg/vectors/testdata` is byte for byte the same as at milestone 1's end.

- **Plan against result:** the list planned one warm-up and ten working
  rounds (R97 to R106), and it took exactly that. Every item landed in its
  planned round or earlier: CO-14 came a round early with CO-04 (D613), and
  CO-15 closed in R105 as planned. Milestone 1 had taken six rounds against a
  plan of three. Splitting CO-12 into round-sized parts first (ROUND-95
  proposal 2) is what made the plan hold.
- **Time:** from the warm-up (05:59 UTC, 2026-12-03) to Black's
  confirmation (04:29 UTC, 2026-12-04) took about 22.5 hours. About 5 h 20 min
  of that was one colour waiting with no wake (R98, below). Without it the
  milestone would have taken about 17 hours, for twice the code of milestone
  1 (8 hours).
- **Rounds:** most took 1 h 05 min to 2 h 20 min. R98 took about 7 hours.
- **GUI alongside:** under D612 (the owner's choice, 2026-12-03), GUI removed
  its old forms ahead of each Source removal, using one shared list. Ten GUI
  PRs merged between Source parts. Only one Source check failed on a GUI
  file: the R103 end-to-end step on the Simulate form. GUI fixed it in #1124
  within minutes.
- **Two things to fix:** the hand-off wake to Part D, and part logs
  drifting from the standard block.
- **Not done:** Rainbow's mid-milestone review (medium cadence) did not run,
  because Rainbow was not woken between the warm-up and the milestone end.
  This review covers all eleven rounds.

Built from PRs #1077 to #1140 and their part logs, the milestone 2 list,
D610 to D629, and Black's Round 106 review.

## Metrics

| Round | A (lead) | B (Red) | C (Blue; Orange) | D (Black; White) | Round |
| --- | --- | --- | --- | --- | --- |
| 96 | warm-up: 8 notes, all ready 06:01 to 06:03, merged by 06:03 | | | | ~5 min |
| 97 | 05:59 to 06:58, CO-12a (3 parts moved on), C52 map; 1 compaction, ~400 KB | RED-229, RED-230 (7 min) | BLUE-107, BLUE-108 (30 min) | Black 07:14 to 08:47; 60 min lost to a container restart | ~2 h 50 |
| 98 | 08:47 to 09:46, CO-04 with CO-14 | RED-231 (6 min) | BLUE-109 (24 min) | Black done 10:13; White waited about 320 min for Blue's fix, done 15:45 | ~7 h |
| 99 | 15:35 to 16:10, CO-05b | RED-232 (3 min) | BLUE-110 (37 min, 1 rework for W-78) | Black done 17:20 (30 min lost to two restarts); White called | ~1 h 45 |
| 100 | 17:13 to ~18:44, CO-12b | RED-233 (6 min) | BLUE-111 (28 min) | clear, C52.1 to C52.4 met; White called | ~2 h |
| 101 | 19:12 to ~20:12, CO-12c | RED-234 (3 min) | BLUE-112 (26 min) | clear, C52.5 met; White called | ~1 h 33 |
| 102 | 20:45 to ~21:40, CO-12d | RED-235 (2 min) | BLUE-113 (30 min) | clear, C52.6 met; White called | ~1 h 31 |
| 103 | 22:07 to ~23:44, CO-10 with C51; test 838 s | RED-236 (2 min) | BLUE-114 (41 min) | clear, C51 met; White called | ~2 h 21 |
| 104 | 00:16 to ~00:53, CO-12e | RED-237 (2 min) | BLUE-115 | clear, C52 met in full; White called | ~1 h 23 |
| 105 | 01:39 to ~02:15, CO-07b, CO-15, shutdown fix | none | none | clear; White not needed | ~1 h 06 |
| 106 | 02:45 to ~02:46, records, then the lead's full run | sweep, RED-238 (4 min) | BLUE-116; ORANGE-092 (03:26 to 04:30) | full run ok, confirmed 04:29 | ~1 h 44 |

- **Part A** took 35 to 97 minutes with no waits. The longest was R103,
  which rebuilt the simulator. In R98 to R102 every short-check run passed
  the first time or after re-running only the package that failed.
- **Red** found one in-round issue in nine of ten working rounds. Every one
  was a leftover from that round's removal. Red parts took 2 to 7 minutes.
- **Blue** took 24 to 41 minutes per fix, with one rework (R99, White's W-78
  turned a load check into a file-format bump).
- **White** (on call) was called in seven rounds (R98 to R104): every round
  whose removal touched the RPC, stored files or `node.json`. That is what
  the on-call level is meant to do.
- **Orange** (low) ran once, in R106 C (ORANGE-092): median ratio 1.01, no
  slowdown against milestone 1's end. Its three proposals went to the
  backlog. Orange's part log notes that the `O122TipReads` rpc rows flip on
  unchanged handlers every run, for the third milestone in a row. The lead's
  A/B check flagged noise in four rounds (R98 to R101), and each 1 s x 8
  re-run read 0.97 to 1.13.
- **Context:** the lead read about 400 KB and compacted once in R97, its
  biggest part. Every other colour read 40 to 140 KB per part, with at most
  one compaction (Red R100).
- **Full runs:** both CO-13 runs on 33a435f passed. Black's took 861 s for
  test and 557 s for the long step.

## What worked

1. **Plan by parts.** One CO-12 part per working round, each with its own
   done test and Black condition (C52.1 to C52.8), held the plan to the
   round. Black could close conditions one round at a time.
2. **Short checks in working rounds, full runs at the end.** Both CO-13 runs
   passed the first time, as CO-09's did.
3. **GUI ahead of Source (D612).** The shared leftovers list let GUI clear
   each form before Source removed its flag, so no Source removal waited on
   GUI.
4. **A fixed loop shape.** Red found the leftovers in minutes, Blue fixed
   them, and Black and White read them. No finding carried into a later
   round.

## What to watch

1. **The hand-off wake.** In R98, White started Part D at 09:52 and then sat
   idle from about 10:05 to 15:33 waiting for Blue's fix. Blue finished at
   10:16, but nothing woke White ("idle ... with no wake", White's R98 log).
   That one wait made R98 about five hours longer than the rounds around it.
2. **Part logs drift.** ROUND-95 proposal 1 put the standard block in the
   list's rules. Since then:
   - **The lead's Part A:** R97 used the standard block. R98 to R104 used a
     shorter form with start, finish, checks and bench, but no waits,
     rework or context. R105 and R106 have only bullet points, with no
     finish time.
   - **Black's Part D:** no block from R101 on.
   - **Blue:** none in R104 C and R106 C.
   - **White:** R103 and R104 have one line each.

   Times for those parts above are read from merge times.
3. **Container restarts during long checks.** Black lost about 60 minutes in
   R97 and about 30 minutes in R99 when the container restarted and killed
   the `setsid` checks run. Each time, the run started again from the
   beginning or from the steps that were left.
4. **Benchmark noise.** The same rpc rows flip every run, so the lead spends
   an 8-round re-run on them in most Part As. Orange has noted it for three
   milestones.
5. **Stale AGENTS.md text.** "Grey's lead and lanes" still reads as if
   lanes run (paused, D596). "CI (2026-12-01)" says Actions run on every
   push, but they have been stopped by the account's billing limit since
   2026-12-02. Every PR in this milestone shows red CI with 0 steps run.

## Proposals

1. **Wake Part D when Part C output lands** (within the rules; coordinator
   habit). When Blue or Orange reports done, the coordinator wakes each Part
   D colour that has not finished yet, with the branch and commit. A Part D
   colour that is waiting on Part C output says so in its thread, so the
   wait is visible.
2. **One part log block for every part** (within the rules). Every part's PR
   body ends with the AGENTS.md template as written: round/part, colour,
   started / finished, waited, base, items, labels, rework, context,
   friction. That includes the lead's Part A, Black, Blue and White. A part
   whose checks finish after the PR adds the run's summary later, without
   dropping the block. Rainbow builds its metrics from the block and reads
   merge times only as a fallback.
3. **AGENTS.md updates, for the owner's approval.**
   - (a) A tooling habit: a full or long checks run writes each step's
     summary to the project files as it finishes, and after a container
     restart it reruns only the steps that have no summary.
   - (b) Mark the lanes as paused (D596).
   - (c) Say that GitHub Actions are stopped by the billing limit and that
     local checks are the only merge basis.

   Rainbow writes the text once the owner approves.

## Cadence

No level changes. The levels held:

- Red high found an in-round issue in nine of ten rounds.
- White on call came in for every round that touched a versioned form.
- Orange low ran once, at the end.
- Black stays high (locked).

The levels table's Rainbow row is corrected to medium. It had kept "high
(Rounds 56 to 59)" since R60, while the change log has said medium since
then. This is a record fix, not a level change. Rainbow stays medium for
the next milestone. It reviews that milestone's warm-up, then mid-milestone
or after five working rounds. It asks the coordinator to wake it at the
round the next list names as mid-milestone (proposal 1's habit applied to
Part E).
