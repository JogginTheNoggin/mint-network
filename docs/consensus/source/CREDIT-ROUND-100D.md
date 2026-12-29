# Credit-series only Round 100, Part D (Black)

## Summary

This review covers Source Round 100 of "Credit-series only 2": the
lead's #1104 (D617, CO-12b: the credit path takes every transaction on
its own; map rows U1, U2, U4), Red's #1105 (RED-233) and Blue's fix for
it (#1106, BLUE-111, D618, head `cb33a50`). White reviews `creditpending.log` and `/v1/tx` beside
Black.

- `main` at `acade76`. This is the first CO-12 part inside the engine:
  `engine/credittx.go`, `engine/engine.go`, `node/creditpending.go`,
  `node/node.go`, `p2p/discovery.go` and `rpc/rpc.go` change outside
  tests. No validity, weight, selection or byte-form rule changes: the
  set per credit's checks are the ones a credit entry's transactions
  already get, and pending transactions are not part of any ledger's
  weight.

**Result: 8 clear, 0 blocked. C52.1 to C52.4 are met.** C51 stays open on
CO-10; C52.5 to C52.8 wait on CO-12c to CO-12e. Next condition C53 (not
used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D617, CO-12b intake (U1) | Clear. `TakeTx` (and so `SubmitTx` and the node's `HandleTxFrom`) routes the credit (`creditHome`), checks the seen list, then `holdCreditTx(..., nil)`: the stateless checks under the credit's batch version, the state at the credit's head, then the set's bounds. No pool-wide pending pool is asked, and `lacksInputs` and `CreditOnly` go. A transaction the set refuses is no longer forwarded on a pool-wide accept: a refusal is the set's alone. The only peer offence on a pushed transaction is still `tx.ErrWitness` (`p2p/forward.go`); a set refusal (bounds, conflict, missing input) costs the peer nothing |
| 2 | C52.1 | Met. `TestCO12bAPoolWideRefusalNoLongerRefuses`: a claim the pool-wide pool refuses as a conflict is held per credit and forwarded; a repeat is `ErrSeen`. Mutation by Black: putting the pool-wide `handleTx` back in front of `holdCreditTx` fails it |
| 3 | C52.2 | Met. The tid goes on the seen list only after the set holds it. `TestCO12bMissingInputIsTakenLater`: a spend refused for a claim not held is taken after the claim is built. Mutation by Black: adding the tid before the hold fails it. The seen list stays a bounded ring (`engine/seen.go`) that lists only valid items, so a dropped or displaced transaction can be taken again once it falls out; and every origin checked it before CO-12b too |
| 4 | C52.3 | Met. `TakeTx` passes `checked = nil`, so `set.Add` runs the stateless checks under the credit's batch version for every transaction; `AddChecked` is left only for a transaction read back from an older pool log through `HandleTx` (until CO-12c) |
| 5 | C52.4 (U4) | Met. `PreverifyTx` finds owners at the credit's head under `ctMu` (after `tx.CheckForm`, skipping a tid the set holds) and only caches witness results (`tx.Preverify`); it returns nothing and refuses nothing. A transaction whose owners it cannot find goes to `TakeTx`'s full check. RED-233 (item 7) is the cost side of this |
| 6 | D617, pending log (U2) and resend | Clear. `CreditPendingAll` lists every held transaction; the node appends each taken one to `creditpending.log`, and replays it through `TakeTx` (`Stored`), so each is fully checked again (Red confirmed). `resendPending` sends the same list. `/v1/tx` loses `credit_only` (White) |
| 7 | RED-233 (#1105) | Clear: findings only. A claim on an already-claimed credit has its witnesses verified under the locks before `CheckAgainst` refuses it: a cost, no verdict change |
| 8 | BLUE-111 (#1106, D618) | Clear, on Black's terms. Blue took Red's option 2, not a reorder: `PreverifyTx` takes a claim's owners from its outputs (`tx.ClaimOwners`, the former `claimOwners` exported, unchanged) whatever the head says, so a rival claim's witnesses are verified off the lock and `TakeTx` finds them remembered. No check moves, so every verdict and error is unchanged; a badly signed rival claim is still refused `ErrWitness`, with its offence. `tx.Check` and the entry paths are untouched (C9: a rival claim in a credit entry is checked and weighed as before); the witness cache is fed exactly the owners `CheckStateless` uses; no new state read; `PreverifyTx` refuses nothing (C52.4); the seen list is untouched (C52.2). Mutation reproduced by Black: with the claim case off, `TestBlue111RivalClaimIsVerifiedOffTheLock` fails ("0 satisfy calls ahead, want 100"), restored passes; `pkg/engine` and `pkg/tx` pass on `cb33a50` |

## Checks

`scripts/checks.sh -skip-long` (D600) on a fresh worktree of `acade76`, started with `setsid`, 4 cores, 18:52 to 19:11 UTC: gofmt, vet, build, cross-build ok; test ok 457 s; gui ok; demo ok; fuzz ok 238 s; release build ok; browser ok; end to end ok 244 s (`gui watch e2e: ok`). "checks.sh: every step passed".

## Holds and watch list

- C9 and C12.3: CO-12b touches them as the map's U1 row says; with
  C52.1 met, no transaction a new-build peer holds is refused by another
  for a pool-wide reason. C5 and C7 hold (C7's "missing data is never
  invalid" now also covers loose transactions, C52.2). P0 not touched.
- C51 open on CO-10. C52.5 to C52.8 wait on their parts.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R101 A: CO-12c (the engine's pool-wide intake),
under C52.5; Black's hard-fork review of the S9-12 verdicts and vectors.
