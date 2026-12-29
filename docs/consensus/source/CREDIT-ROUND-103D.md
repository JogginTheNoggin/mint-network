# Credit-series only Round 103, Part D (Black)

## Summary

This review covers Source Round 103 of "Credit-series only 2": the
lead's #1122 (D623, CO-10: the simulator runs the credit path alone and
the engine's pool-wide core goes; condition C51), Red's #1123 (RED-236) and
Blue's fix for it (#1125, BLUE-114, D624). White reads `poon sim`'s scenarios, flags
and JSON beside Black.

- `main` at `47e0ee2`. No file in `tx`, `poolhist`, `poolentry`,
  `creditpool`, `seriesver`, `batchver`, `tally`, `wire`, `vectors`,
  `series`, `layer` or `hash` changes, so no verdict, weight, selection or
  byte form can change. Outside tests and `pkg/sim` the change is in
  `engine`, `mempool/credits.go`, `nodepolicy/limits.go`, `node/node.go`,
  `p2p/forward.go`, `rpc/rpc.go` and `cli/sim.go`.

**Result: 7 clear, 1 note for Grey, 0 blocked. C51 is met.** C52.1 to C52.6 stay met; C52.7 and
C52.8 wait on CO-12e (R104). Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | C51, `TestC51PartitionEndsOnTheHeavierSide` | **Met.** In `pkg/sim`: two sides of the network pay and build apart for 30 s (60 s on a 24-node network), the builders stop, the sides rejoin and settle, and the test requires that the sides differed, every pool agrees, credits are conserved, and every node's selected history holds the tip that weighs more at node 0 (`winner == heavier_side`, a tie or a missing tip fails). It runs at the default node policy and at the tightest (`nodepolicy.Tightest`, every bound at its floor), on the default network (3 seeds) and the larger one. It is not one-sided: across the runs side 0 wins some seeds and side 1 others. Mutation by Black: a node that never moves to a strictly heavier rival (`poolhist`'s switch test forced false) fails all four cases. The audit's P0 section names it; `TestRivalBatchScenario` stays. At the tightest policy the `max_pending` floor may lose payments (a node's choice of what to hold), and the heavier side still wins |
| 2 | D623, `Policy.EngineConfig` | Clear. `node.Open` now calls `pol.EngineConfig(versionsConfig)`, which sets the same fields from the same policy values as before (`MaxPending`, `SeenSize`, `PendingPerCredit`, `PendingTxAge` from the credit config, `Credit`, `Versions`); only the pool-wide `History`, which the node fed nothing since CO-12d, goes. So the node and the simulator run the same limits |
| 3 | D623, the engine's pool-wide core and the moved tests | Clear. `HandleTx`, `HandleEntry`, `HandleLayer`, the pool-wide builders and reads, `afterSwitch` and `mempool.AddChecked` go; `TakeTx` (with `HoldCreditTx`) is the one intake, and every transaction now gets the full `tx.Check` (C52.3 holds with no exception left). `recheckCredits` and `afterPoolResults` are unchanged. `TestCO12cAPoolWideSwitchLeavesTheSetAlone` goes with the last pool-wide switch, so C52.5 has nothing left to guard. `TestCO12bAPoolWideRefusalNoLongerRefuses` keeps C52.1 through `TakeTx` alone (an aged-out claim's rival is held and forwarded). `TestPanicMidChangeFailsTheEngine` becomes `TestUnderFailsTheEngine` (a panic under the engine's lock fails the engine and nothing runs under it after) |
| 4 | D623, `ListedPools` (series of 65,536 pools or more) | Clear. A large series followed whole no longer lists the pools in use (that list came from the pool-wide state); it lists the pools followed by index or by batch. It is a list for reports, queries, grind targets and the p2p index, and limits nothing followed or accepted: a pushed transaction in a pool of a large series still resolves its pool on arrival (`resolveBig`). RED-236 is the grind side of this |
| 5 | Note for Grey (not blocking) | `poon sim load -series testnet-quick`, seed 1 (White's read): `agree` is false. Black traced it: at the end every node holds the same two tips of pool 1 with exactly the same weight, and each keeps the one it held, as the tie rule says (audit, D248, TE 5.1). It stays so after 600 s of settling with the builders stopped, and any later weight decides it. Not a hard fork and not C51. D623 removed load's `ties` count, so a tie now reads as a disagreement: Black suggests load and churn count a pool whose differing tips weigh the same as a tie, not as `agree: false` |
| 6 | The end-to-end step on `47e0ee2`, fixed by GUI #1124 (not consensus) | On `47e0ee2`, `gui/e2e/views.mjs` (line 683) waits for the Simulate view to show "... N payments settled", which `views/crypto.js` built from the load report's `settled`. D623 renamed that field to `included`, so the wait timed out. GUI's #1124 (shared list G16), merged after, reads `included`. Black ran the browser and end-to-end steps on `main` at `9b64ea6`, and they pass (248 s). Display only: no verdict reads it |
| 7 | RED-236 (#1123) | Clear: findings only (the grind pool source on a large series, dead fields) |
| 8 | BLUE-114 (#1125, D624, head `9911eb8`) | Clear. The new `engine.PoolsInUse` lists a series' pools that hold credit-path state (`creditpool.Series.TouchedPools`, under each held batch version of the selected chain) or a pending transaction. For a series of 65,536 pools or more followed whole, `ListedPools` adds them, filtered by the follow rule, so grind jobs, status and p2p's start-up index find them again. Both are reads: what is followed or accepted, `ListAll`, and every verdict and weight are unchanged. `ListedPools` takes the credit pools' locks and `ctMu` with `e.mu` released, then sorts and dedupes. The removed `Grind.EntryWorkers`, `Plan.entryThreads` and `Origin.checksSeen` had no readers. gofmt and vet are clean, and `engine`, `creditpool`, `grind` and `p2p` pass under `-race` on the head. Mutation by Black: with `ListedPools` not reading `PoolsInUse`, both Blue114 tests fail |

## Checks

`scripts/checks.sh -skip-long` on `47e0ee2` (started without `nohup`):

- gofmt, vet, build, cross-build, test (739 s), gui, demo, fuzz (239 s),
  release build and browser pass.
- end to end fails in the gui e2e Simulate view only (item 6): the
  view still read the load report's `settled`, which D623 renamed. GUI
  #1124 fixed it, and the browser and end-to-end steps pass on `main`
  at `9b64ea6`.
- `TestC51PartitionEndsOnTheHeavierSide` passes on its own run too, in
  about 5 s.

GitHub Actions do not start on this account (spending limit), so local
checks are the basis.

## Holds and watch list

- C5, C7 hold. C9, C12.3 hold on the credit path; P0's `pkg/sim` guard is
  now C51's test. C51 met. C52.1 to C52.6 met; C52.7 and C52.8 wait on
  CO-12e.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R104 A: CO-12e (`wire` stops importing the pool-wide
packages), under C52.7 and C52.8: `TestByteFormDigest` and the credit
vectors unchanged.
