# Credit-series only Round 95, Part D: milestone 1 confirmed (Black)

## Summary

This review covers Source Round 95, the last round of "Credit-series only
1": the lead's #1068 (D609), which merges BLUE-106 (D608) and states the
milestone's line. Red found nothing; the lead's bench of BLUE-106 showed
no slowdown, so Orange was not recalled (ORANGE-091 in R94 C stands).
There is no Part C.

- `main` at `4010e19` (tree `bbcfce0`). The lead's full CO-09 run on it:
  all 12 steps ok (project files, `source/co09-lead-run-r95/`).

**Result: 2 clear, 0 blocked. Milestone 1 ("Credit-series only 1") is
CONFIRMED.** Every item's done test is met, both CO-09 full runs on the
same final commit are all ok, `watch.mjs` passes in both, Orange's
milestone-end run showed no regression, and C5, C7, C9 and C12.3 hold for
the credit path alone. No consensus rule was added or changed in the
milestone; two new-build nodes with the same data agree; no node policy
can make a heavier ledger unacceptable.

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | BLUE-106 as merged (#1068) | Clear. `pkg/` in `4010e19` is identical to Blue's reviewed head `a0f3dd4` (`git diff a0f3dd4 4010e19 -- pkg` is empty), cleared and mutation checked in CREDIT-ROUND-94D |
| 2 | D609, milestone 1's line | Clear. No pool-wide data travels between nodes by their own messages: no pool-wide type is sent, taken or answered (D599), and no kind 1 bounty offer, take or claim moves (D608). The one exception is the owner's `poon history export` and `/v1/history/import`, by file, by hand, with every item fully checked on import, which goes with CO-12. What remains of the pool-wide path inside a node (local `-pool-wide` builds, local kind 1 posts, the engine's pool-wide history) cannot reach a peer and goes in milestone 2 |

## CO-09

| Part | Status |
| --- | --- |
| C5, C7, C9, C12.3 for the credit path alone | met (rewritten in CREDIT-ROUND-94D; their tests ran in both runs below) |
| Lead's full run on `4010e19` | all ok (test 432 s, long step 543 s, `gui watch e2e: ok`) |
| Black's full run on `4010e19` | all ok (below) |
| Orange before confirming | met (ORANGE-091, #1065; BLUE-106 benched by the lead, no slowdown) |
| Black confirms | **confirmed** |

## The milestone's items

| Id | Done test | Met |
| --- | --- | --- |
| CO-01 | map with a verdict per hit; Black read it | R89 D |
| CO-02 | removed types answer as unknown; numbers never reused; credit types, vectors, S9-12 verdicts unchanged; C9 credit-only; White read the bytes; C49 | R90 D |
| CO-03 | `pool_wide` job refused; dead p2p keys removed (BLUE-103) | R90 D, R91 D |
| CO-05 (milestone 1 part) | `GET /v1/layers` gone | R91 D |
| CO-06 | folded runs; S9-24, C43, C44, step 8 on the credit path; C50 | R93 D |
| CO-07 (milestone 1 part) | wire, module pages, audit, guides | R93 D |
| CO-11 | cluster and sandbox `-pool-wide` gone | R91 D |
| CO-09 | as above | R95 D |

CO-04, CO-14, the rest of CO-05, CO-08 (GUI), CO-10 and CO-12 are in
milestone 2 (D604). Open there: C51 (a credit-path partition scenario in
`pkg/sim` before CO-10 removes the older-style P0 sims).

## Black's full run

`scripts/checks.sh` (every step, no `-skip-long`, started with `setsid`,
not nohup) on a fresh worktree of `4010e19` (tree `bbcfce0`), 4 cores,
03:56 to 04:21 UTC: gofmt ok, vet ok, build ok, cross-build ok, test ok
467 s, gui ok 13 s, heavier history, large items and long runs ok 493 s
(`pkg/p2p` 427 s, `pkg/cli` 61 s), demo ok, fuzz ok 227 s, release build
ok 61 s, browser ok, end to end ok 244 s (`gui watch e2e: ok`).
"checks.sh: every step passed". Logs in the project files,
`source/co09-black-run-r95/`.

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path. C51 open on milestone 2.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C52. Black agrees milestone 2's list and done tests in its
first working round's Part D, with C51 on CO-10 and the R92 D note that
CO-04's PR lists each moved test's old and new check.
