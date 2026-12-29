# Credit-series only Round 106, Part D: milestone 2 confirmed (Black)

## Summary

This review covers Source Round 106, the last round of "Credit-series
only 2" (CO-13). It covers the lead's #1136 (D628: the last records, no
code), Red's milestone sweep with RED-238 (draft #1137, records only),
Blue's fix for it (draft #1138, BLUE-116, D629) and Orange's milestone run (#1139, ORANGE-092).
None of these three PRs (#1137, #1138, #1139) merges to `main` before
this confirmation.

- `main` at `33a435f`, milestone 2's final commit. The lead's full run on
  it passed every step (project files, `source/co-13-lead-run.md`), and
  so did Black's (below).

**Result: 4 clear, 0 blocked. Milestone 2 ("Credit-series only 2") is CONFIRMED.**

The confirmation rests on the following:

- Every item's done test is met.
- Both full runs on the same final commit pass every step.
- C5, C7, C9, C12.3, the P0 scenario, C51 and C52 hold on the credit
  path alone.
- Across the milestone, no consensus rule was added or changed. In the
  consensus packages the code changes from milestone 1's final `main`
  (`4010e19`) are only removals of unused code, comments,
  `tx.ClaimOwners` exported (BLUE-111) and `creditpool`'s read-only
  `TouchedPools` (BLUE-114). The test vectors (`pkg/vectors/testdata`)
  are byte for byte the same.
- Two new-build nodes with the same data agree.
- No node policy can make a heavier ledger unacceptable.

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D628 (#1136) | Clear. Records only: the last UNREVIEWED rows and the CO-13 row. No code. |
| 2 | RED-238 (#1137, draft) | Clear: findings only. RED-233 and RED-234 still read "open" in their records, though BLUE-111 and BLUE-112 fixed them. Red re-ran both fixes on `33a435f` and they hold. Red's sweep found nothing pool-wide left in code except comments saying what went, and `layer.Layer`'s hash and grind functions, which the grind search and the vectors (C52.7) use |
| 3 | BLUE-116 (#1138 draft, D629, head `5c7d031`) | Clear. It changes only finding records: RED-122 and RED-233 to RED-236 now read fixed, with their fixes named. It adds `pkg/cli/blue116_test.go`, which reads the records. No code, verdict, weight or byte form changes. Mutation by Black: setting RED-233's status back to open fails the test. It waits for this confirmation before it merges |
| 4 | ORANGE-092 (#1139, head `ceb86e3`) | Clear. The milestone-end run shows no slowdown (median ratio 1.01), and all three proposals are backlog. P1 (a leveled range-search hook) and P2 (OpenCL kernels on the leveled form) only change how fast a node's own grinder searches. Black's terms for when they come back: the answer must stay the same (the strongest layer, and the lowest nonce among equals), and the vectors' layer values must still pass. P3 (`poolhist.Touch` adds a layer's weight instead of summing the pool entry again) touches how a pool's own weight is computed, which is consensus. If built, it needs a Black review, and the added weight must equal the full sum in every case, pruning and rebuild included. A property test that compares the two over random insert, prune and rebuild sequences would show that. P4 (close ORANGE-086 P1 to P4): fine. If the check-outside-`ctMu` idea comes back on the credit path, Black's `ctGen` rule (D362) applies |

## CO-13

| Part | Status |
| --- | --- |
| C5, C7, C9, C12.3 for the credit path alone | met. Their tests (CREDIT-ROUND-94D) all exist on `33a435f` and ran in both full runs below. The two edited in milestone 2 (`TestBlue105EveryBoundReachesTheNode`, `TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`) lost only pool-wide rows (R102 D, mutation checked) |
| P0 (a heavier history is always reachable and selected) | met: `TestC16DeepRivalIsWalkedBack`, `TestOrange074DeepRival`, `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`, and in `pkg/sim` `TestC51PartitionEndsOnTheHeavierSide` and `TestRivalBatchScenario` |
| C51 | met in R103 D (the credit-path partition test, mutation checked) |
| C52 (C52.1 to C52.8) | met: C52.1 to C52.4 in R100 D, C52.5 in R101 D, C52.6 in R102 D, C52.7 and C52.8 in R104 D |
| Lead's full run on `33a435f` | every step passed (test 795 s, long step 649 s) |
| Black's full run on `33a435f` | every step passed (below) |
| Orange before confirming | met: ORANGE-092 (#1139), no slowdown (median 1.01), no in-round proposal |
| Black confirms | **confirmed** |

## The milestone's items

| Id | Done test | Met |
| --- | --- | --- |
| CO-12a | the pool-wide history readers go; map and compile-driven pass; Black read the map | R97 D |
| CO-04, CO-14 | `-pool-wide` builds and submits go as plain unknowns; moved tests listed | R98 D |
| CO-05b | bounty kind 1 is an unknown kind; kind 2 is a market format (D616) | R99 D |
| CO-12b | the credit path takes every transaction on its own (C52.1 to C52.4) | R100 D |
| CO-12c | the engine's pool-wide intake goes (C52.5); C37 retired | R101 D |
| CO-12d | the node's pool logs and snapshots go; credit-path bounds kept (C52.6) | R102 D |
| CO-10 | the simulator on the credit path alone (C51) | R103 D |
| CO-12e | `pkg/history`, `pkg/entry`, `pkg/chase` go; vectors and digest unchanged (C52.7, C52.8) | R104 D |
| CO-07b, CO-15 | docs describe the credit path only; test waits instead of fixed sleeps | R105 D |
| CO-13 | as above | R106 D |

## Black's full run

`scripts/checks.sh` on a fresh worktree of `33a435f`. It ran every step, with no `-skip-long`, and was started with `setsid`, not `nohup`. The machine had 4 cores, and the run went from 03:26 to 03:59 UTC.

| Step | Result |
| --- | --- |
| gofmt | ok |
| vet | ok |
| build | ok |
| cross-build | ok |
| test | ok, 861 s |
| gui | ok, 13 s |
| heavier history, large items and long runs | ok, 557 s (`pkg/p2p` 484 s, `pkg/cli` 69 s) |
| demo | ok |
| fuzz | ok, 206 s |
| release build | ok, 35 s |
| browser | ok |
| end to end | ok, 244 s (`gui watch e2e: ok`) |

The script ended with "checks.sh: every step passed". The logs are in the project files, in `source/co13-black-run-r106/`.

## Holds and watch list

- C5, C7, C9, C12.3 and P0 hold for the credit path. C51 and C52 are met
  and close with the milestone.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. At the milestone's end Black writes its handover note
(`docs/team-system/source/handover/black.md`). GUI starts its matching
work only after Source finishes, as the owner set.
