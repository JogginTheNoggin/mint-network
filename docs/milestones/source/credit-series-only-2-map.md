# Credit-series only 2: the CO-12 map

## Summary

This is the map Black asked for before or with CO-12a (C52 asks 1 and 6,
R96 warm-up). The Grey lead wrote it in R97 A on `main` after the R96
handover notes (`51e04af`, code as at `4010e19`).

- **Part 1, the per-use map:** every place the credit path still reads the
  pool-wide history, entries or pending pool, what replaces each read, and
  which CO-12 part removes it. The credit path proper (`credit`,
  `creditpool`, `poolentry`, `poolhist`, `seriesver`, and the engine's
  `credit*.go`, `pools.go`, `poolhome.go`, `rival.go`, `builder.go`,
  `settle.go`, `reads.go`, `holdings.go`, `leveled.go`) reads none of it
  directly. The coupling is in four places: transaction intake
  (`handleTx`), the pending log (`CreditOnlyPending`), the switch
  mirror (`syncCredits`), and pre-verification (`PreverifyTx`).
- **Part 2, the compile-driven pass:** `pkg/history`, `pkg/entry` and
  `pkg/chase` replaced by empty packages, every package type-checked with
  errors tolerated (a small `go/types` driver, so packages behind a broken
  import are still checked). One row per file with its undefined symbols:
  26 files, 133 undefined uses, 37 distinct symbols.
- **Part 3, corrections to the list:** what the map changes in
  `credit-series-only-2.md`. The main ones: `pools.go`, `poolhome.go`,
  `rival.go`, `builder.go`'s pool-entry builders and `settle.go` are
  credit-path code, not pool-wide, and stay; CO-12a moves
  `-credit-path=false` (wallet and address) in from CO-04; and the GUI's
  `-credit-path` flags stay accepted until CO-08.
- **Black's conditions:** each CO-12 part's PR names which of C5, C7, C9,
  C12.3 and the P0 rows it touches (column "Touches" below).

## Part 1: what the credit path reads from the pool-wide side

| # | Where | What it reads | Why it is there | Replacement | Part | Touches |
| --- | --- | --- | --- | --- | --- | --- |
| U1 | `engine.handleTx`, called by `TakeTx` and `SubmitTx` (`credittx.go`) | The pool-wide pending pool (`p.pending.Add(view{p.history}, ...)`), checked first; on its refusal `lacksInputs` decides whether the credit path takes the transaction alone | Older-style nodes could include a payment in a type 11 entry (D388, D405) | The set per credit alone: `holdCreditTx` with the credit's head view (`creditLive`, `AtHead`). The seen list stays | CO-12b | C9 (a transaction a peer holds is not refused for a pool-wide reason), C12.3 |
| U2 | `engine.CreditOnlyPending` (`credittx.go`), read by `node/creditpending.go` | `p.pending.Has(tid)`, to log only what the pool-wide log does not bring back | Two logs held pending transactions (D405) | Every per-credit pending transaction goes to `creditpending.log`; the function becomes "all pending per credit" | CO-12b | White: the file's meaning changes |
| U3 | `engine.syncCredits`, `creditSync`, `afterSwitch` (`engine.go`, `credittx.go`) | What a pool-wide switch dropped or carried, mirrored into the set per credit | RED-209, D359, C37 | Nothing: with no pool-wide switch there is nothing to mirror. The credit path's own recheck (`afterPoolResults`, `recheckCredits`) is unchanged | CO-12c | C5, C7 |
| U4 | `engine.PreverifyTx` (`engine.go`) | The pool-wide pending pool's `Owners(view{p.history}, ...)` to pre-verify a transaction's signatures | Signature checks off the lock (ORANGE pre-verify) | The credit head's owners for the transaction's inputs (the same `tx.Preverify` call fed from `creditLive`); or dropped if the credit path already verifies under its own lock. Orange reads the cost | CO-12b | none (speed only) |
| U5 | `engine.KeyOf`, `PoolKey`, `ListedPools`, `Status`, `Tip`, `Pending` | The pool-wide `poolState` per pool (`e.pools`) | The pool-wide path's own state | Credit pools: `CreditPools`, `CreditPoolPending`, `PoolHome`. `KeyOf` stays as routing (series and pool index of a credit), without `poolState` | CO-12a (readers), CO-12c (state) | none |
| U6 | `engine.Holdings`, `Payment`, `History` | The pool-wide history's state | Pool-wide reads | `CreditHoldings`, `CreditTx`, `CreditChain`. `Payment` has no credit twin and is removed (D603) | CO-12a (RPC, CLI, watch, wallet callers); the methods with CO-04 (grind) and CO-10 (sim) | none |

No credit-path validity, weight or selection rule reads U1 to U6: each is
intake, logging, mirroring or a read. Black's hard-fork question for each
part is therefore whether removing the pool-wide step lets a node refuse a
transaction or item another new-build node takes (U1, U4), not whether a
weight changes.

## Part 2: the compile-driven pass

Files outside the three packages that stop compiling when they are empty.
`ecdsa`, `json/v2` and `node.BodyStats` field errors from the driver's
source importer are left out (they are its limits, not uses).

| File | Undefined symbols | Part |
| --- | --- | --- |
| `pkg/cli/submit.go` | `entry.Decode`, `entry.Entry`, `history.ErrUnknownParent` | CO-14 |
| `pkg/engine/engine.go` | `entry.BuildWith`, `entry.Entry`, `entry.Item`, `history.BodySource`, `history.Branch`, `history.Config`, `history.DefaultK`, `history.ErrUnknownEntry`, `history.New`, `history.Pool`, `history.Refused`, `history.Rival`, `history.Switch` | CO-12a (readers), CO-04 (builders), CO-12c (intake) |
| `pkg/engine/snapshot.go` | `history.ErrNotSnapshottable`, `history.Pool`, `history.Restore` | CO-12c |
| `pkg/grind/jobs.go` | `history.Pool` | CO-04 |
| `pkg/node/bodies.go` | `entry.Decode`, `entry.Entry`, `history.BodyCache`, `history.BodyStats`, `history.Pool` | CO-12d |
| `pkg/node/import.go` | `entry.Entry`, `history.ErrKnownEntry`, `history.ErrKnownLayer` | CO-12a (history import) |
| `pkg/node/node.go` | `entry.Decode`, `entry.Entry`, `history.BodyCache`, `history.BodySource`, `history.NewBodyCache`, `history.Pool`, `history.Refused`, `history.Switch` | CO-12d |
| `pkg/node/snapshot.go` | `history.ErrNotSnapshottable`, `history.Pool` | CO-12d |
| `pkg/nodepolicy/limits.go` | `history.DefaultTies` | CO-12d |
| `pkg/nodepolicy/nodepolicy.go` | `history.Config`, `history.DefaultK`, `history.Unlimited` | CO-12d |
| `pkg/p2p/bounty.go` | `history.Pool` | CO-05b |
| `pkg/p2p/forward.go` | `history.ErrKnownEntry` | CO-12d |
| `pkg/p2p/host.go` | `chase.Config`, `chase.New`, `chase.Queue` | CO-12e |
| `pkg/rpc/client.go` | `entry.Entry` | CO-14 |
| `pkg/rpc/manage.go` | `chase.Group` | CO-12e |
| `pkg/rpc/rpc.go` | `entry.Decode`, `history.ErrInvalidEntry`, `history.ErrKnownEntry`, `history.ErrKnownLayer`, `history.ErrNoClaim`, `history.ErrNotHeld`, `history.ErrUnknownEntry`, `history.ErrUnknownParent`, `history.ErrWeakLayer` | CO-14 (submit), CO-04 (build) |
| `pkg/sim/node.go` | `entry.Build`, `entry.Entry`, `history.ErrUnknownEntry`, `history.ErrUnknownParent`, `history.Pool` | CO-10 |
| `pkg/sim/scenario.go` | `history.Pool` | CO-10 |
| `pkg/sim/sim.go` | `entry.Entry`, `history.Pool` | CO-10 |
| `pkg/vectors/vectors.go` | `entry.Build` | CO-12e |
| `pkg/watch/export.go` | `history.BodyRef`, `history.Pool` | CO-12a |
| `pkg/watch/hub.go` | `history.Displaced`, `history.Pool`, `history.Switch` | CO-12c (the events come from the intake) |
| `pkg/watch/layers.go` | `history.Info`, `history.Pool` | CO-12a |
| `pkg/watch/query.go` | `history.Pool` | CO-12a |
| `pkg/watch/view.go` | `entry.Entry` | CO-12a |
| `pkg/wire/messages.go` | `entry.DecodeFrom`, `entry.Entry` | CO-12e |

Test files are not listed: a test file in a package that fails to
type-check is not checked. Each part's PR lists the tests it moves or
drops, with the old and new check (Black, R91 D and R92 D).

## Part 3: corrections to the list

1. **Credit-path files stay.** CO-12c named "the pool-wide pools
   (`pools.go`, `poolhome.go`), and the pool-wide parts of `builder.go`,
   `rival.go`, `settle.go`". `pools.go`, `poolhome.go`, `rival.go` and
   `settle.go` hold no pool-wide code (they work on `creditpool` and
   `poolentry`), and `builder.go`'s pool-wide part is `BuildEntry*` in
   `engine.go`. CO-12c's engine scope is `engine.go`'s `poolState` and its
   users, `snapshot.go`, and U3.
2. **CO-12a takes the wallet's and address's `-credit-path=false`** from
   CO-04 (previous lead, R96): `rpc.WalletNode`'s non-credit branch reads
   `/v1/payment` and `/v1/holdings`, which CO-12a removes.
3. **`engine.Payment`, `Holdings` and `History` stay in R97.** `pkg/sim`
   (CO-10), `grind/jobs.go` (CO-04) and `pkg/node` (CO-12d) still call
   them. R97 removes their RPC, CLI, watch and wallet callers.
4. **The GUI's `-credit-path` flags stay accepted.** The GUI sends
   `poon pools -credit-path`, `poon tx -credit-path`,
   `poon pending -credit-path` and `poon history -credit-path`
   (`gui/e2e/history.mjs`). The credit form becomes the only form and the
   default; the flag stays as an accepted no-op until GUI drops it in
   CO-08, since Source does not edit `gui/`.
5. **`poon history export` and `import` stay in R97.** D609's exception
   was to end with CO-12a, but the GUI's Pools view has forms for both,
   GUI's parity check fails when a command it has a form for goes, and
   Source does not edit `gui/`. The owner was asked (R97 A) whether
   Source may drop the GUI form in the same PR. Until the answer, both
   commands, `watch.Export`, `node` import and the two `/v1/history`
   routes stay, and they move to whichever round follows the answer
   (CO-04's R98 at the earliest).
6. **The watch stream's pool-wide events** (entry, layer, switch,
   selected, reverted) come from the pool-wide intake and go with CO-12c,
   not CO-12a.
