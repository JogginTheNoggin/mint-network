# Credit-series only Round 97, Part D (Black)

## Summary

This review covers Source Round 97, the first working round of
"Credit-series only 2": the lead's #1086 (D610, CO-12a: the pool-wide
history's readers go) with the C52 map
(`docs/milestones/source/credit-series-only-2-map.md`), Red's #1087
(RED-229, RED-230) and Blue's fix for them (#1088, BLUE-107 and BLUE-108, D611, head `4c18b0f`).

- `main` at `e653346`. No consensus package changed: the diff from
  `51e04af` touches no file in `engine`, `history`, `entry`, `tx`,
  `wire`, `vectors`, `series`, `poolhist`, `poolentry`, `creditpool`,
  `tally`, `p2p`, `chase`, `mempool`, `store` or `node` outside tests.
  Only local reads (CLI, RPC, watch views, the wallet's read) go.

**Result: 5 clear, 0 blocked. C52 is agreed:** milestone 2's list and done
tests stand, with the terms below added to CO-12b, CO-12c, CO-12d and
CO-12e. C51 stays open on CO-10. Next condition C53.

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D610, CO-12a (#1086) | Clear. Every removed command, flag and route is local and read-only; each answers as a plain unknown with no list of old names (D597; Red checked it on a live node). The credit-path reads are unchanged. The wallet's credit read now also fetches the transaction from `GET /v1/credit/tx` and checks its tid (`creditTxOf`): a holder's habit, no rule. The 37 moved or dropped tests are listed with old and new checks, as R91 D and R92 D asked; none of the C5, C7, C9, C12.3 or P0 tests is among them |
| 2 | The C52 map | Clear, and it meets asks 1 and 6 of the R96 note. Checked: the 24 non-test files that still import `pkg/history`, `pkg/entry` or `pkg/chase` on `e653346` are the map's Part 2 rows less the two CO-12a removed (`watch/layers.go`, `watch/query.go`). The credit-path files (`pools.go`, `poolhome.go`, `rival.go`, `settle.go`, `builder.go`, `reads.go`, `holdings.go`, `leveled.go`) do not touch `p.history`, `p.pending` or `poolState`; the only pool-wide read in `credittx.go` is U2 (`CreditOnlyPending`, line 457). Part 3's corrections are accepted |
| 3 | History export and import staying past CO-12a (map Part 3 item 5) | Clear. D609's exception goes on while the owner's answer about the GUI forms is open; every imported item is still fully checked. When they go, they go as plain unknowns |
| 4 | RED-229 and RED-230 (#1087) | Clear: findings only. RED-230 is a wallet habit (the dead `ahead` check); the settled verdict is unchanged |
| 5 | BLUE-107 and BLUE-108 (#1088, D611; code `b5925c8`, records `fd8bba3`, `main` merged in at `4c18b0f`) | Clear, on the terms Black sent before the push. No consensus package changed. The views register only the flags their credit-path read uses (`filter.ViewFlags`), so a removed flag is a plain unknown, and `poon watch` keeps the whole filter; `Handler.creditRef` is deleted; `rpc.md` drops the removed routes and the docs test refuses them. The wallet's dead `Rival`, `Ahead`, `Rivals` and `Settled`'s `!Ahead` go; `Settled` is "selected and from(e) at least the threshold" (B3.28). No new payment measure (D603); the margin stays `GET /v1/settlement`'s, direct conflicts only (C42.2). The GUI reads none of the removed JSON fields. Mutation reproduced by Black: the views given the full filter again fail `TestBlue107ViewsTakeOnlyTheFlagsTheyRead` (43 lines), restored passes; `pkg/wallet`, `pkg/filter` and the docs test pass on `b5925c8` |

## C52: milestone 2's list, agreed

Each item's done test in `credit-series-only-2.md` stands. These terms
are added (map rows U1 to U6):

- **C52.1 (CO-12b, U1).** After the pool-wide pending pool goes, a
  transaction is refused only by the set per credit's own rules (its
  checks at the credit's head and its node-policy bounds). A test sends
  a transaction the old pool-wide pool refused for a non-`lacksInputs`
  reason (a conflict there, or a pending input it did not hold) and the
  set holds it, on two new-build nodes alike.
- **C52.2 (CO-12b, seen list).** A tid goes on the seen list only once
  the set holds it, as today only on an accept. A transaction refused
  because its credit or inputs are not held yet is taken when it comes
  again after them (missing data is never invalid, C7).
- **C52.3 (CO-12b, full checks).** With no pool-wide `Add` before it,
  every transaction gets the stateless checks under its batch version
  (`set.Add`, not `AddChecked` without a check before it).
- **C52.4 (CO-12b, U4).** If pre-verification moves to the credit head,
  a transaction whose owners it cannot find (a pending input, a credit
  not held) falls through to the full check under the lock; it is never
  refused there.
- **C52.5 (CO-12c, U3).** Removing `syncCredits`, `creditSync` and
  `afterSwitch` leaves `afterPoolResults` and `recheckCredits` as they
  are; the C5 and C7 tests pass unchanged.
- **C52.6 (CO-12d).** Removing the pool-wide `history.Config` keys from
  `nodepolicy` removes no credit-path bound or its floor and ceiling;
  `TestBlue105EveryBoundReachesTheNode` and
  `TestC50BundleSettingsCannotRefuseAHeavierCreditHistory` pass unchanged.
- **C52.7 (CO-12e).** `TestByteFormDigest` and the credit-series vector
  list are unchanged when the pool-wide entry vectors go; Black reads the
  list of removed vectors.
- **C52.8 (shared leftovers list, `docs/milestones/shared/old-version-leftovers.md`).** Its new Source rows join through triage. S14 (the D117 uncapped pool-wide transaction count path in `pkg/credit`) goes without adding any count or size cap to the credit path (D117). S16 (the grind schedule's pool-wide default) and S18 (the `tx` and `dropped` watch kinds re-emitted from the credit set) are local policy and display: no verdict reads them.
- Each CO-12 part's PR names the C5, C7, C9, C12.3 and P0 rows it
  touches (the map's "Touches" column), as #1086 did.

## Checks

`scripts/checks.sh -skip-long` (D600) on a fresh worktree of `e653346`, started with `setsid`, 4 cores. A first run was lost when the container restarted mid-test (07:22); the rerun, 08:25 to 08:44 UTC: gofmt, vet, build, cross-build ok; test ok 487 s; gui ok; demo ok; fuzz ok 250 s; release build ok; browser ok; end to end ok 244 s (`gui watch e2e: ok`). "checks.sh: every step passed". GUI's #1089 (D612, `gui/` and records only, merged outside the round) changes no Source code and is GUI White's.

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path (no test of theirs moved).
  C51 open on CO-10. C52 agreed; its terms are met part by part.
- Red's note: `-credit-path` (true only) stays until GUI's CO-08, after
  Source's milestones. Not a consensus matter; scheduling is the owner's.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R98 A: CO-04, with its moved tests listed.
