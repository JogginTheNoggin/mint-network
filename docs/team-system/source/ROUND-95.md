# Rainbow: Source Rounds 90 to 95, the "Credit-series only 1" milestone

## Summary

Milestone 1 of "Credit-series only" is done. Black confirmed it in Round 95
Part D (#1069) on the final `main` 4010e19: two full `scripts/checks.sh` runs
(the lead's and Black's) passed every step on the same commit, and no
condition is open. The milestone ran from the Round 88 warm-up (20:25 UTC,
2026-12-02) to Black's confirmation (04:24 UTC, 2026-12-03): **one warm-up,
one map round and six working rounds, about 8 hours**. The clean-up took
four working rounds and about 19.5 hours.

Rounds got much shorter. With the lead working alone and the shorter
`scripts/checks.sh -skip-long` in working rounds (D600), each round took
about 1 to 1 h 50 min, against 2 h to 7 h 20 min for the lane rounds of the
clean-up. No full run failed late, so nothing was run twice for a fix.

The list's own plan was three working rounds (R90 to R92); it took six.
The scope also shrank: CO-04, CO-14 and the rest of CO-05 moved to
milestone 2 (D604), and CO-08 stays with GUI. The extra rounds came from
one Red finding in most rounds (RED-225 to RED-228), White's header work
(W-74, R92), and CO-09 restarting once after Red's end sweep (RED-228,
R94 to R95).

Built from the PRs #1044 to #1069, their part logs, and Black's Round 94
and 95 reviews.

## Metrics

| Round | A (lead) | Checks in A | B (Red) | C (Blue; Orange) | D (Black; White) | Round ends |
| --- | --- | --- | --- | --- | --- | --- |
| 90 | 20:47 to 21:55 (68 min), CO-02 (-10,364 lines) | `-skip-long` ok | RED-225 | BLUE-103 | clear, C49 met; White called | ~22:35 |
| 91 | 22:27 to 23:17 (50 min), CO-03, CO-11, `/v1/layers` | `-skip-long` ok | RED-226 (23:17 to 23:26) | BLUE-104 + W-76 wording | clear; White called | ~23:53 |
| 92 | to 00:31 (no log), W-74, D604 move | `-skip-long` ok | none | none | clear; White called | ~00:53 |
| 93 | to 01:30 (no log), CO-06, CO-07 | `-skip-long` ok | RED-227 (01:30 to 01:45) | BLUE-105 (01:33 to 02:05) | clear, C50 met; White called | ~02:06 |
| 94 | 02:06 to ~02:37 (no log), CO-09 starts; full run | full | RED-228, end sweep (02:37 to 02:52) | BLUE-106 (02:41 to 03:17); ORANGE-091 (02:40 to 03:10) | full run ok; confirm moves to R95 | ~03:22 |
| 95 | 03:22 to ~03:56 (no log), BLUE-106; full run | full | none | none | 03:56 to 04:24, full run ok, confirmed | 04:24 |

- Full runs: Black's two (R94 D, R95 D) passed every step: test 467 to
  488 s, long step 493 to 623 s, fuzz 227 s, end to end 244 s. `-skip-long`
  runs in Part A: test 443 to 594 s.
- Benchmarks: the lead's A/B run found one to seven rows over 1.25 in four
  rounds; each 8-round rerun read noise (0.91 to 1.10). Orange (low) ran
  once, in R94 C (ORANGE-091), as planned.
- White was called in four of six rounds (wire, hello floors, header,
  `wire.md`), as the on-call level intends.
- Context: Blue read 120 to 150 KB per part with at most one compaction.

## What worked

1. **Lead alone plus short checks.** Part A ran 30 to 70 minutes with no
   lane waits. The serial waits that set the clean-up's length (90 to 300
   min a round) are gone.
2. **Full runs only at the end.** Both CO-09 runs passed first time; the
   R87 pattern (late failures, a new 45-minute run per fix) did not recur.
3. **Moving scope early.** D604 moved CO-04, CO-14 and part of CO-05 to
   milestone 2 in R92 instead of stretching milestone 1.
4. **Red's end sweep earned its round.** RED-228 (kind 1 bounty offers
   travelling) was a real gap against the milestone's line; D609 now states
   that line exactly.

## What to watch

1. **The lead's part log.** R92 to R95's Part A PRs have a "Checks" section
   but no part log block (start, done, waits), and their squash commits
   carry none. ROUND-87 proposal 2 held in R89 to R91, then lapsed. Round
   times above for those rounds are read from merge times.
2. **Round plans.** The list planned three working rounds and took six.
   Milestone 2 holds the engine core (CO-12), which is larger.
3. **The fixed-sleep audit** (backlog row from R87) is still open, after
   two reviews asked for it to be taken (ROUND-87 proposal 1, ROUND-89
   proposal 1). Either take it or close it on purpose.
4. **"Done" in part logs** still differs from when a PR went up (Red R94 B:
   PR 02:40, log done 02:52). Minor.

## Proposals (within rules, no approval needed)

1. **The lead's Part A carries the standard part log block** (AGENTS.md
   template: started / done, waits, checks, decisions) in its PR body and
   squash commit, every round, including rounds whose checks run on the
   merge commit (add the run's summary when it finishes).
2. **Plan milestone 2 by parts.** Before CO-12's first working round, the
   lead splits CO-12 into round-sized parts in the list (as CO-01's map did
   for milestone 1), so the plan and the result can be compared.
3. **Decide the fixed-sleep audit row** in milestone 2's first Part A: join
   it to CO-12 for the p2p tests CO-12 touches, or close it with a reason.

## Cadence

No change. The levels held: Red high found an in-round issue in four of six
rounds; Orange low ran once at the end; White on call came in four times;
Black high (locked). Rainbow stays medium: it reviews milestone 2's warm-up
(if one runs), then mid-milestone or after five working rounds, and flags
milestone 2 past ten working rounds.
