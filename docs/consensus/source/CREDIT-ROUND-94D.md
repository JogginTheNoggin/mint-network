# Credit-series only Round 94, Part D: milestone 1's check, RED-228 (Black)

## Summary

This review covers Source Round 94, the planned last round of "Credit-series
only 1": the lead's #1063 (D607, CO-09 starts), Red's milestone-end sweep
RED-228 (#1064), Blue's fix (BLUE-106, D608, #1066) and Orange's
ORANGE-091 (#1065, low cadence, last round before Black confirms).

- `main` at `e4d6c80` (records, BLUE-105, the audit's deep-fork forms,
  C51 on milestone 2's CO-10, White's two `wire.md` notes; no code).
- The lead's full CO-09 run on `e4d6c80`: all 12 steps ok (logs in the
  project files, `source/co09-lead-run-r94/`).

**Result: 4 clear, 0 blocked. Milestone 1 is NOT confirmed in this
round.** RED-228 shows that bounty kind 1 offers and claims still moved
pool-wide layers between nodes, so D604's milestone line did not hold on
`e4d6c80`. Blue's fix is node code, so the final `main` is the commit
that merges it (R95 A). The lead agreed: both CO-09 full runs repeat on
R95 A's final `main`, and Black confirms in R95 D. Everything else in
CO-09 is checked here (below), and Black's full run on `e4d6c80` is a dry
run, all ok.

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D607 (#1063) | Clear. Records and tests only. The audit's P0 section names `TestC16DeepRivalIsWalkedBack` and `TestOrange074DeepRival`; C51 is on CO-10 in `credit-series-only-2.md` |
| 2 | RED-228 (#1064) | Clear, real, no fork. A kind 1 offer (types 70 and 72) was kept and listed by a peer, worked with `layer.GrindHash`, and its claim (75) went into the poster's pool-wide history through `HandleLayerFrom`: the last route by which pool-wide data moved between nodes, and the RED-226 harm through the market. The three `-pool-wide` help strings said the opposite of D599 |
| 3 | BLUE-106 (D608, #1066, head `a0f3dd4`) | Clear. Meets Black's four terms. `travels(o)` is true for `KindLeveled` only: a peer's kind 1 offer is not kept or listed, a take gets no lease, a claim on it is answered as one on an offer this node does not have and its layer is dropped, all with no offence; `bountyWork` refuses kind 1 (400). A local kind 1 post stays until CO-05 but is sent to 0 peers, with a `note`. Help strings corrected. The leveled path (`claimLeveled`, list, take) and every bounty codec are unchanged. Black ran `go test -race -count=2 -run 'Blue106|Bounty'` on `./pkg/p2p ./pkg/rpc`, the CLI bounty and help tests, and a mutation (`travels` always true): `TestBlue106PoolWideOffersDoNotTravel` fails ("a peer's pool-wide offer (salt 3) was kept"), restored passes |
| 4 | ORANGE-091 (#1065) | Clear. No regression at `e4d6c80` against `a2e1501` (median 0.99); C18.2 same time with 1.8% fewer bytes (W-74's header); no pool-wide frames either side; adoption unchanged. Black's milestone-end wait for Orange is met; the lead benches #1066 in R95 A and calls Orange again only past 25% |

## C5, C7, C9, C12.3 for the credit path alone (CO-09)

Rewritten here as CO-09 asks; each holds on `e4d6c80` (the tests ran in
both full runs).

- **C5 (credit path).** A credit-path item or layer is forgotten only
  when nothing a node holds includes it: a pending transaction keeps its
  layers while included, a copied credit entry keeps its layers when its
  rival is pruned, a release is forgotten at its last holder.
  `TestPendingTidKeepsLayersWhileIncluded`,
  `TestCopiedCreditEntryKeepsLayersWhenRivalPruned` (`pkg/poolhist`),
  `TestReleaseForgetsAtTheLastHolder` (`pkg/tally`).
- **C7 (credit path).** Anything pruned is fetched again with its
  layers, and missing data is never invalid, through the credit path's
  own asks (credit ask, batch-of, batch layers, leveled items).
  `TestC7MissingDataIsFetchedNotRefused`,
  `TestC7PrunedRivalIsFetchedAgainWithItsLayers` (`pkg/creditpool`),
  `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers` (`pkg/p2p`).
- **C9 (credit path).** A batch version weighs every one of its pools
  whatever a node follows, every version stays reachable, and a rival
  claim reaches every node and is selected once heavier, with no
  pool-wide path. `TestC9RivalOfBatch0HeavierThroughLaterPoolsIsSelected`,
  `TestC9PrunedVersionShownHeavierIsFetchedAgain` (`pkg/seriesver`),
  `TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain`
  (`pkg/batchver`), `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected`,
  `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath` (`pkg/p2p`).
- **C12.3 (credit path).** No repeat count, budget or bound refuses a
  heavier checked credit history or silences its peers; a dropped pending
  entry sent again is not charged as a repeat; every bounded setting at
  its floor and ceiling still reaches a heavier credit history.
  `TestBlue093AgedPendingEntriesGoOnTheTimerAlone`,
  `TestC121cAWalkAnswerOfADroppedVersionStartsAVersionsAsk`,
  `TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`,
  `TestBlue105EveryBoundReachesTheNode`.

## CO-09 status

| Part | Status |
| --- | --- |
| C5, C7, C9, C12.3 rewritten and holding | done (above) |
| Lead's full run | on `e4d6c80`, all ok; repeats on R95 A's final `main` |
| Black's full run | on `e4d6c80`, all ok (dry run, below); repeats on R95 A's final `main` |
| `watch.mjs` in both runs' GUI e2e | ok in both (`gui watch e2e: ok`) |
| Orange before confirming | met (ORANGE-091) |
| Black confirms | R95 D, on the commit that merges #1066 |

## Black's full run (dry run)

`scripts/checks.sh` (every step, no `-skip-long`, started with `setsid`,
not nohup) on a fresh worktree of `e4d6c80`, 4 cores, 02:40 to 03:08 UTC:
gofmt ok, vet ok, build ok, cross-build ok, test ok 488 s, gui ok 14 s,
heavier history, large items and long runs ok 623 s (`pkg/p2p` 547 s,
`pkg/cli` 70 s), demo ok, fuzz ok 227 s, release build ok 33 s, browser
ok, end to end ok 244 s. "checks.sh: every step passed". Logs in the
project files, `source/co09-black-dry-run-r94/`.

## Holds and watch list

- C5, C7, C9 and C12.3 now read for the credit path alone (above). C51
  open on milestone 2's CO-10.
- Watch list unchanged.

## Next

Next condition C52. Review: CREDIT-ROUND-95D (milestone 1 confirmation:
Black's full run on R95 A's final `main`).
