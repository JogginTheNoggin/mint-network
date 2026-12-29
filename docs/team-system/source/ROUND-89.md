# Rainbow: Source Rounds 88 and 89, warm-up and first working round of "Credit-series only"

## Summary

The warm-up and the first working round together took about 20 minutes
(20:25 to 20:44 UTC, 2026-12-02). All eight colours were ready by 20:35, and
the lead merged their eight notes (#1030 to #1037) at the start of Round 89
Part A. Round 89 then ran four short parts: the lead's CO-01 map and the split into two milestones (D597),
one in-round Red finding, Blue's fix and Black's review.

The lanes pause worked in its first round. The lead did all of Part A alone,
in 8 minutes, with no waits, and kept its part log in the squash commit
(ROUND-87 proposal 2, met). Red caught a real map error in-round (RED-223:
types 14 and 19 and the chase helpers are on the credit path), and Blue and
Black closed it before CO-02 starts. No change to cadence.

Built from the part logs in PRs #1030 to #1041 and the squash commit of #1038.

## Metrics

| Part | Colour | Started / done (UTC) | Notes |
| --- | --- | --- | --- |
| R88 warm-up | all eight | 20:25 / 20:27 to 20:35 | 4 questions (3 to the lead, 1 to the owner, still open); reading 45 to 70 KB |
| R89 A | Grey lead | 20:29 / 20:37 | 8 notes merged; CO-01 map (1,220 hits, 793 current); D597 split; no Go change, so no full run |
| R89 B | Red | 20:35 / 20:46 | RED-223 low in-round; RED-224 low backlog. Its PR was up at 20:39 |
| R89 C | Blue | 20:40 / 20:43 | BLUE-102 (D598), docs only; reworked once for Black's terms |
| R89 D | Black | 20:40 / 20:44 | 5 clear, 0 blocked; milestone 1 list agreed; C49 on CO-02 |

- Context per colour: 45 to 70 KB at the warm-up (it was 150 to 400 KB per
  part before the archive).
- The milestone is now two: "Credit-series only 1" (about three rounds,
  R90 to R92 by the list's own plan) and "Credit-series only 2" (engine
  core, simulator, final check; draft list).

## What worked

1. **Warm-up.** Every note was committed and every warm-up question but one
   answered in about ten minutes. White and Orange trimmed their notes under
   8 KB (ROUND-87 proposal 3).
2. **The map before removal.** CO-01 gave every hit a verdict, and the round's
   own review loop corrected it (RED-223 to BLUE-102 to C49) before any code
   goes. C49 term 3 (find called symbols by building, not by reading) is the
   right guard for the larger removals ahead.
3. **Lead alone.** No lane threads, no waits, a full part log.

## What to watch

1. **Full runs.** R90 A is the first round with code (CO-02). A full
   `scripts/checks.sh` run takes about 45 minutes; the next review measures
   the lead's waits on it. (The 30-minute explanation was for Round 87 only,
   not a rule: owner, 2026-12-02. This item was corrected after merge.)
2. **Notes over 8 KB.** Black (8,122 bytes) and Red (8,079) are still just
   over; Blue is under (7,527). Trim at the next milestone end.
3. **Part log times.** Red's log says done 20:46, but its PR was up at 20:39
   and Part C started at 20:40. Write the time the PR went up as "done", so
   the round's length reads right.

## Proposals (within rules, no approval needed)

1. **Fold the fixed-sleep audit into CO-06** (ROUND-87 proposal 1, still
   open in the backlog). Two of its files (`c43_test.go`, `d419_test.go`) are
   touched or removed by CO-06 anyway. The lead triages the row into CO-06 for
   the tests CO-06 keeps or moves, and leaves the rest in the backlog.
2. **"Done" means the PR is up.** Each colour's part log gives the time its PR
   went up (or its last change) as "done".

## Cadence

No change. Rainbow reviews at the end of "Credit-series only 1" (about R92),
or after five working rounds, whichever is first. Orange (low) runs in that
milestone's last round before Black confirms.
