# Credit-series step 8: wallet, grind, bounty, RPC and CLI (final list, milestone confirmed in R74 D)

Step 8 of the Credit-series update is "Wallet, grind, bounty, RPC and
CLI (G19 to G22)" in
[grey-to-change.md](../../proposals/credit-series/grey-to-change.md)
(section 28, item 8). It also takes what earlier steps moved here: the
credit-path builder (G13.4, which step 6 and step 7 waited on), building
choices (S7-06, G17.3) and retiring type 11 with the pool-wide path
(S6-02's last part). This is its remaining list, written at the step 7
milestone end (after R61, before the warm-up round) under AGENTS.md
"Milestone lists, triage and the part log", in the format of
[step 7's](credit-series-step-7.md). Black agrees the list and its
"done" tests in the first working round's Part D; items join only
through triage. The step ends when every item's tests pass and Black's
open conditions are met.

What step 8 starts from (checked on `main` after #755):

- The credit path carries everything between nodes: credit entries,
  pool entries, layers at each level, batches, extension, top K, stated
  weights and chasing (steps 3 to 6). `credit.Build` and
  `poolentry.Build` exist, but only tests and vectors call them (D344).
- Everything a node *makes or reads for a person* is still pool-wide:
  `poon build`, `poon work`, `node.Build` (`entry.Entry`, sent as type
  11), the wallet's claims and payments, the pending pool (`mempool`),
  the RPC reads and writes (`/v1/build`, `/v1/entry`, `/v1/layer`,
  `/v1/pools`, `/v1/unspent`, `/v1/tx`, `/v1/pending`) and the watch
  stream's kinds (tx, entry, layer, dropped, selected, grind).
- Already in the new form: `poon series new` (pool size, min and max
  pools, max batches, issuer; G22.1 in step 2), `poon init` with the
  default, testnet and quick testnet series (G22.6), `poon history` in
  place of `poon ledger` (G22.5's rename), bounty offers on a layer at a
  level (`bounty.KindLeveled`, D315, G20.2 in part), head proofs in
  `pkg/poolentry` (`Proof`, no command yet), and batch releases through
  `poon series release|batches|add-release`.

The table says what is left. Ids are S8-NN. Each row lists the
checklist items it covers (G ids, Red RK, Blue BC, Black B3), so the
paths it must cover are named (Rainbow R54 proposal 2).

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **decided**: settled another way in an earlier decision; nothing to
  build unless Black disagrees.
- **waits**: waits on the owner.

## Building (G13, G17.3)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-01 | G13.1, G13.3 Pending transactions per credit: held per credit and checked at the credit's head in the selected history, first seen wins on a conflict, a spend of a pending output not held; pending copies dropped when a credit entry includes them, and everything rechecked after a batch or history switch | done (R63 A, D357; with C37 met by BLUE-094, R64 A, D359: `mempool.Credits`, engine `HoldCreditTx` / `RecheckCredits`, `credit.pending_tx_per_credit`; tests `TestS801Credits*`, `TestS801EngineHoldsPerCreditAndDropsWhenIncluded`; RK10.2 by the unchanged stranded path, `TestBlue050OnlyStrandedResent`, `TestBlue051StrandedSurvivesAFirstStranger`; the pool-wide pool still answers `HandleTx` until S8-19) | none | A transaction valid at its credit's head is held and one that is not is refused; of two that conflict the first seen stays; one spending a pending output is not held; after a credit entry includes it, it leaves the pending set; after a switch every pending item is rechecked and the ones the new history makes invalid go; RK10.1: the per-credit bound has a floor and ceiling and a peer cannot crowd out the user's own payment; RK10.2: a stranded payment (RED-148) is resent with a bound (RED-145); B3.21: no pending choice calls a transaction invalid that TE 3 accepts; RED-209 (Black R63 D amendment 1): a transaction included on the pool-wide path leaves the set, a switch that carries one back puts it back, and one no path includes leaves by age (`pkg/engine/blue094_test.go`) |
| S8-02 | G13.4 The credit-path builder: the node builds credit entries (`credit.Build`) from the pending transactions of a credit, and pool entries (`poolentry.Build`) from pending credit entries, grinds their nonce, takes them as its own items and sends them on the credit path | done (R64 A, D360, with RED-210 met by BLUE-095, D363; R65 A, D364, the ask and chase paths: `TestS802SecondSeenTakenOnAskAndChasePaths`; R64 A: `Engine.BuildCreditEntry` / `BuildPoolEntry`, `creditpool.PlanPoolEntry` and `Head`, `poolentry.Plan` / `Grind`, `Node.BuildCreditEntry` / `BuildPoolEntry` passing the items as types 15 and 16; tests `TestS802BuildsCreditAndPoolEntriesAPeerTakes`, `TestS802PeerEntryWithSecondSeenTakenAndHeavierWins`, `TestS802PaymentBuiltOnOneNodeSelectedOnAnother` (end to end, and B3.21 on the take and push paths); the RPC and CLI triggers are S8-10 and S8-15) | S8-01 | A node with pending transactions builds a credit entry on the credit's head and a pool entry on the pool's selected tip, with the head root right; both pass the checks a peer's would (RK10.3: nothing unchecked is ever included; G7.3, G8.5) and reach a peer as credit-path items (types 15 to 18), never as type 11; a payment made on one node is included and selected on another end to end; B3.21 on every path (Black R63 D amendment 2): a peer's credit entry holding the second seen of two conflicting transactions (one this node's set refused) is taken on the take, push, ask and chase paths, and its pool history selected when heavier; no advantage for the node's own items (amendment 3): the builder builds only on the selected tip, its own credit and pool entries get no weight or choice advantage, and a peer's heavier history replaces them (C9) |
| S8-03 | S7-06, G17.3 Building choices (NP 10): which credits and pools to build for, when, and the rule for choosing among rival credit entries for one head | done (R66 A, D367: node.json `build` (`off`, `no_credit_entries`, `no_pool_entries`, `for` with `pools` and `credits`, `rivals`: transactions, weight or first-seen, each held first as D366 requires), `Node.BuildCreditEntry` / `BuildPoolEntry` refusing with `ErrNotBuilding`, `creditpool.PlanPoolEntryBy`, `Engine.BuildPoolEntryBy`; when to build is when the owner asks, S8-15; tests `TestS803RivalRulesRankHeldFirst`, `TestS803ARuleNeverOutweighsAHeavierPeerHistory`, `TestS803ANodeSetToBuildForPoolPBuildsOnlyForP`, `TestS803BuildSettings`) | S8-02 | Unchanged from step 7: a node set to build for pool P builds only for P; given two rival credit entries for one head it builds on the one the rule picks, and a peer's heavier history still wins (C9); RK6.3: a peer cannot steer the choice with stated weights it has not proven; Black in that Part D; no advantage for the node's own items (Black R63 D amendment 3) |

## Wallet (G19)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-04 | G19.1, G19.2 Holdings by credit_id and payments: balances per credit and per series; one transaction per credit, a multi-credit payment as several transactions (not atomic), few credits preferred (PP 7.6), change to a fresh address | done (R65 A, D364: `creditpool.Series.Holdings`, `Engine.CreditHoldings` / `CreditBalance`; tests `TestS804PaymentOverThreeCreditsOnTheCreditPath`, `TestS804HoldingsFollowASwitchBetweenRivalSpends` (RK5.1), `TestS804ChooseAt10kPortions` (O12.1, about 30 ms); R71 A, pay lane, #814, D388, D389: wallet reads and `poon pay` go by the credit path by default (`-credit-path=false` for the pool-wide ledger); a submitted payment whose inputs only the credit path holds is taken there (`Engine.SubmitTx`); tests `TestS804Submit*`; passed on to peers and kept across a restart since R72 A (D404, D405)) | S8-01 | Holdings and balances read from credit chains, by credit_id; a payment over three credits makes three transactions, each valid at its credit's head; the coin choice prefers fewer credits; change goes to an unused address; RK5.1: two rival credit entries spending one portion are both handled and a switch undoes cleanly; O12.1 (Orange): building a payment at 10k portions stays under 100 ms |
| S8-05 | G19.3 Claims, open and closed | done (R67 A, D370: `wallet.Claim` claims a closed batch's credit to its claim address with the wallet's key, else `ErrClosedBatch`; `ClaimUnsigned` checks the policy's address; test `TestS805OpenAndClosedClaimsOnTheCreditPath`) | S8-04 | An open claim takes any outputs; a closed claim pays exactly one output to the claim address and is signed by its policy; RK5.3: a closed claim with two outputs is refused, and an open claim of a credit someone holds is refused |
| S8-06 | G19.4 Settlement reads per level (transaction, credit entry, pool entry, batch), with bar and margin (G10.8) | done (R67 A, D371: `Engine.Settlement` with `Level` and `Settled`, `creditpool.Series.Settlement`, `poolhist.Pool.Settle` (own(m), from(p), bar_X(p)), `seriesver.Holder.BatchFrom`; tests `TestS806*`; left: the margin against a known rival; R68 A, D372: the read sums branch sums with no walk (RED-212), and D373: the RPC read `/v1/settlement` and the wallet's credit-path status; R71 A, margin lane, #813, D393: the margin against a known rival (`poolhist` spends index, `Settle.Rival`, no walk, no depth stop), tests `TestS806MarginAgainstAKnownRival`, `TestS806MarginAtDepth`, `TestS806MarginThroughTheEngine`; a rival conflicting only with an ancestor is a backlog row) | S8-04 | Each level's read names the item it rests on; RK5.6 and BC3.26: a payment supported only by a pending or unheld item is never called settled; B3.28: thresholds are local reads and change no verdict |
| S8-07 | G19.5, G19.6 Proofs kept, cold keys and `poon sign`: the wallet keeps credit chains and head proofs (PoO 17.6), and a signed payload holds credit_id | done (R70 A, Grey wallet lane, #803: D377 `GET /v1/proof/credit`, `rpc.CheckCreditProof`, `poon proof credit`, proofs kept with `wallet.KeepProof`, carrying the head proof, the credit chain and the pool entries back to an anchor (Black's R69 D note), proof files with a format number (W-67); D378 wallet file format 2 under `PO-` tags, older files refused with `ErrOldWallet`; D379 payment legs name their credit_id, `ErrOtherCredit`; tests `TestS807*`, `TestRK54APayloadSignedForOneCreditIsRefusedOnAnother`, `TestRK55WalletsFromBeforeTheTagChange`, `TestW67ProofFilesCarryAFormatNumber`; the PoON-key-v1 tag waits for G2.4) | S8-04 | A wallet's payment carries the chain and head proof a light verifier checks; RK5.4: a payload signed for one credit is refused on another; RK5.5: a wallet file from before the key derivation tag change is refused or converted as the design says, with no key reuse and no secret logged |

## Grind and bounty (G20)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-08 | G20.1, G20.3 Grind jobs and schedules target (level, hash); RPC, CLI, GUI and schedule file formats gain a level; `-work auto` sizes against min_layer_strength | done (R65 A, D365: `Engine.GrindLeveled`, `Node.WorkLeveled` passing type 17, `grind.Spec` and `nodepolicy.GrindJob` `level` / `pool_id`, `poon grind start\|run\|schedule add -level -pool-id`; tests `TestS808*`; R71 A, grind lane, #812, D395, D396: `poon build credit|pool -work N|auto` at the built item's level, O12.3 met (`BenchmarkO123GrindLeveledSwitch`); the GUI forms go to a GUI round) | S8-02 | A job on a credit entry, a pool entry and a transaction grinds a layer at that level which a peer takes; a schedule file with a level round-trips; one from before the change reads as the pool-wide target or is refused with a clear message (White on the file format); O12.3: job switch across levels keeps tries per second |
| S8-09 | G20.2 Bounty offers name a level and target: `poon bounty post -entry` becomes `-target` with `-level`; workers still state their maximum strength | done (offers on a layer at a level, `KindLeveled`, D315; R70 A, Grey bounty lane, #802, D386, D387: `poon bounty post -target -level`, `bounty work` grinds at the offer's level, RK13.5 pinned; tests `TestS809*`; `-entry` stays for the pool-wide offer until the GUI moves and S8-19) | S8-08 | Posting, taking and paying an offer at each level end to end; RK13.5: an offer cannot be replayed at another level or target; the S6-14 bounty test's "paid" half (moved to the payments step, owner S6 decision) passes here |

## RPC and watch (G21)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-10 | G21.1 to G21.3 Endpoints and JSON fields: renamed (old names not kept, Q2); new reads (batches with chain, versions, releases and weights; pool history; credit chain; head proof; pending credit entries; layers by level; bar and margin per payment); new writes (submit a batch or release; build a credit or pool entry; add layers at a level) | done (batch layer and release writes exist: `/v1/series/release`, `/v1/series/batch-layer`; the build and leveled work writes `/v1/build/credit`, `/v1/build/pool`, `/v1/work/leveled` came with S8-15, R66 A, D368; R68 A, D373: the reads `/v1/settlement` (bar per payment), `/v1/credit/holdings` and `/v1/credit/pending`, tests `TestS810*`; head proof came with S8-17 (D375); R70 A: the credit chain read `GET /v1/credit/chain` (wallet lane, D377), and `/v1/batches`, `/v1/batch/versions`, `/v1/pool/history`, `/v1/layers/level` (reads lane, #801, D383 to D385, tests `TestS810BatchVersionsAndChainReads`, `TestS810PoolHistoryAndLevelLayers`, `TestS810ReadsOfASeriesWithOneVersionPerBatch`, `TestS810BatchAndHistoryReadsAreBounded`); R71 A: pages on `GET /v1/credit/chain` (proof lane, #811, D392), `margin` on `GET /v1/settlement` (margin lane, #813, D394); R72 A, renames lane, #824, D406: `POST /v1/batch/release`, `/v1/batch/layer`, `credit_serial_id`, `previous`, `inactive_histories` (`poon status` and `poon layers` keep `branches` and `parent` beside them until S8-18), test `TestS810RenamedRoutesAndFields`; D407: O12.2 measured, `BenchmarkO122TipReads`, every tip read under 1 ms at 240 pool entries) | S8-02, S8-06 | Each read answers from the node's checked state; each write goes through the same checks as a peer's item; RK13.2: every new input (scopes, credit_ids, levels, proof requests) is bounded and bad input is refused without a panic; O12.2: reads under 10 ms at the tip; every RPC write and import goes through the same full checks as a peer's item (Black R63 D amendment 3) |
| S8-11 | G21.4, G21.5 Watch event kinds and the view-only token: credit entry, pool entry, batch, batch switch, history switch, carried and void transactions; the view-only rules carry over | done (R69 A, D374: kinds `credit-entry`, `pool-entry`, `history-switch`, `batch-switch` from `Node.ObservePools`; `Handler.Routes` and the route-table walk; tests `TestS811CreditPathWatchKinds`, `TestS811ViewTokenWalksTheRouteTable`; R70 A, Grey history lane, #804, D380, D381: the `batch` kind, carried and void on the credit path, tests `TestS811BatchKind`, `TestS811CarriedAndVoid`, `TestSwitchNamesTheIncludedTIDs`; R72 A, renames lane, #824, D407: O12.2 measured, `BenchmarkO122WatchFanOut`, 64 watchers cost about 2% of a core at 1,000 items a second; R73 A, credit-path lane, #831, D414: pending transactions per credit of the batches a switch moves out are let go of and told as `void` before the reload, `TestD414BatchSwitchToldAsVoid`) | S8-10 | Each new kind is sent once per event and filtered by `-kind`; RK13.1 and BC3.25: a test walks the RPC route table, not a hand list, and every write refuses the view-only token; watch under 1k events a second does not slow the engine (O12.2) |

## CLI (G22)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-12 | G22.1 `poon series new` and `series info` | done (R64 A, D361: `series new` refuses `-mints`, `-credits`, `-supply`, `-variable`, `-part-size` and `-max-parts` with what replaced each; `series info` adds `supply_ceiling` and `implied_batches`; test `TestS812SeriesNewRefusesOldFlagsAndInfoShowsCeiling`) | none | `series new` makes every new field and refuses the old flags with a pointer; `series info` shows the supply ceiling and implied batches |
| S8-13 | G22.2 A new `batch …` command replaces `series release|batches|add-release`: new, sign (release), info, check, list (chain and versions), add | done (R63 A, D358: `poon batch new|sign|info|check|list|add`, `TestS813*`; R70 A, reads lane, #801, D383: `poon batch list -versions` shows rival versions, `TestS813BatchListShowsRivalVersions`; the old subcommands stay until the GUI moves, then go in S8-18) | S8-10 (versions view) | Each subcommand round-trips a batch and its release; `batch add` keeps the `no_import` rule (S7-02) and the full check; the old subcommands point to the new ones; BC3.24 and RK13.3: the RED-136 `-force` and RED-144 `.bak` guards carry over |
| S8-14 | G22.3 `poon claim`, `pay` and `address` take credits, with closed-batch claims | done (R68 A, D373: `-credit-path` on `poon pay` and the wallet commands that read the node, through `rpc.NewCreditWalletNode`; `poon claim` refuses a closed-batch claim elsewhere before sending; tests `TestS814ClaimAndPayByCreditOnTwoNodes` (the done test, on two nodes), `TestS814WalletAndPayReadTheCreditPath`, `TestS814ClosedClaimPaysOnlyTheClaimAddress`; R71 A, pay lane, #814, D389, D390: the credit path is the default, `poon address -credit-path` and `GET /v1/credit/address`; tests `TestS814*`; `poon address` defaults to the credit path once the GUI's address view moves, an S8-19 backlog row) | S8-04, S8-05 | Claim and pay by credit end to end on two nodes; a closed-batch claim pays the claim address only |
| S8-15 | G22.4 `poon build` splits into credit entry and pool entry builds (`build credit -serial N`, `build pool -pool K`); `work` takes a level and a target (`-level L -target H`, planned) | done (R66 A, D368: `poon build credit -serial N`, `poon build pool -pool K`, `poon work -level L -target H` over `POST /v1/build/credit`, `/v1/build/pool`, `/v1/work/leveled`; tests `TestS815BuildCreditAndPoolAndWorkAtALevel`, `TestS815BuildWritesAreBounded`; GUI forms LEFT_OUT for a GUI round) | S8-02, S8-08 | Each build makes the item S8-02 makes and prints its hash; `work` grinds a layer at the named level and target |
| S8-16 | G22.5 `poon history` fields: `pools`, `pending`, `tx`, `unspent` and `watch` renamed; `-kind` gains the new kinds | done (`ledger` renamed to `history`; R70 A, Grey history lane, #804, D382: every view and the watch stream print credit-series names with the old names beside them (`watch.OldNames`) until S8-18 drops them; `-kind` takes every kind; tests `TestS816NewAndOldNames`, `TestS816TableShowsTheNewNameOnly`) | S8-11 | Every field in the credit-series names; `-kind` takes each new watch kind |
| S8-17 | G22.7 New `proof head -serial N [-at POOL_ENTRY]` and `proof check FILE` commands | done (R69 A, D375: `poon proof head`, `poon proof check`, `GET /v1/proof/head`, `rpc.CheckHeadProof`, `poolhist.Pool.Proof`; tests `TestS817HeadProofsCheckAndForgeriesFail`, `TestS817ProofHeadAndCheckOffline`) | S8-10 | A proof made on one node checks on another and offline; RK6.6 and RK13.4: every forged proof (wrong sibling, depth, tag, padding position) fails |
| S8-18 | G22.8 `poon demo`, doctor, completion and help follow every rename; the docs test (`TestDocsNameRealCommands`) and the GUI parity list too | partly (R72 A, demo lane, #822, D399: `poon demo` on the credit path, `TestS818DemoRunsOnTheCreditPath`; D400: help, completion and doctor name every step 8 command, flag and kind, `TestS818HelpAndCompletionNameStep8`, `TestS818HintsNameTheBatchCommand`; `TestDocsNameRealCommands` and parity pass; left until the GUI moves: `watch.OldNames`, `branches`/`parent` in `poon status` and `poon layers`, the old `series release|batches|add-release` subcommands, `-entry` on `bounty post`) | S8-12 to S8-17 | `poon demo` runs on the credit path; `TestDocsNameRealCommands` and `node gui/e2e/parity.mjs` pass; each new or changed command has a GUI form or a `LEFT_OUT` entry in the same Part A (Grey lesson 5) |

## Retiring the pool-wide path (S6-02's last part)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-19 | Retire type 11 with the pool-wide path (12, 13, 20 to 28) for a credit series, by `retire-types-11-14.md` step 3: a test inventory first (BC4.6, RC8.6: each pool-wide test ported or listed as retired with its reason), then the node stops sending them and keeps taking them until a floor allows otherwise | done (R74 D, Black: moved from step 6, R53 D, D344, D346; R71 A, grind lane, #812, D397: step 1, the test inventory `docs/milestones/source/s8-19-test-inventory.md`, 96 tests, 69 port, 27 retire; R71 A, pay lane, D388: the node takes a submitted credit-only payment; R72 A, retire lane, #825, D401: the test-only `noPoolWide` setting and the done test (`TestS819TwoNodesWithoutPoolWideSyncASeries`, `...AdoptAHeavierRival`, `TestS819C18LongChainWithoutPoolWide`); D402: 12 of 13 twins and setup ports (`s819_twins_test.go`); D403: default sending unchanged; R72 A, pending lane, #823, D404, D405: a credit-only payment is passed on (type 10) and peers take it, and it is kept across a restart in `creditpending.log`; R73 A, catch-up lane, #833, D408 to D410: C43 met, a catch-up walk stopped at the ask bound goes on until the history is placed on all three paths, with `noPoolWide` on and off (100,000 bare run, a rival 10,000 back, the 4,200 case); R73 A, credit-path lane, #831, D413: a stranded credit-only payment is resent, `TestD413StrandedCreditOnlyPaymentIsResent`, and the bad-witness setup port `TestS819BadWitnessCreditTxIsOffence`; R74 A, credit-path lane, #841, D419: by default a credit series' pool-wide requests go out only where the pool or peer carries pool-wide data, with the connect sweep and a paced regular check (`poolWideIdleRounds`); pushes of 11 to 13 (only what a pool-wide command made), taking and answering unchanged (`TestD419*`); C44 met (catch-up lane, #842, D417, D418); Black confirmed it in CREDIT-ROUND-74D and White found D419 compatible (#845); the rest, stopping the 11 to 13 pushes for pool-wide-command entries and the two finders, is carried to the step 9 list with S8-18) | S8-02, S8-04, S8-08, S8-10 (nothing a node makes may still travel only as 11) | Unchanged from step 6 (S6-02): a test-only `p2p.Config` setting makes a node neither send nor take 11 and 14; two such nodes sync a series end to end (releases, pools, layers); a third without it takes everything as before; two such nodes adopt a heavier rival history from the pool root by the credit path only (as `TestOrange083Adoption`); C18.2 still met with the setting on; Black and White in that Part D |
| S8-20 | Types 14 and 19 (answer release) | waits (owner, W-51) | the owner's W-51 answer | By `retire-types-11-14.md` step 2: if the first tag sets a `credit-items` floor, a peer below it is refused at the hello with a clear log reason, no flag or bad mark, and every release still reaches every peer at the floor; if the tag keeps pre-tag paths, the step is dropped |

## Whole-step test (Black R63 D amendment 4)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S8-21 | The whole-step test, written now and closing the milestone (step 7's lesson) | done (R73 A, whole-step lane, #832, D411, D412: `TestStep8WholeStepAtEveryFloorAndCeiling` (eight runs: each `credit.*` bound at its floor and ceiling, `build.rivals` at each rule, `build.for` narrowest and widest, the wallet's thresholds, `noPoolWide` off and on), `TestStep8WholeStepBuildSwitches`, `TestStep8BoundsListEveryCreditBound`; C43's three paths joined through `step8Joins` by the catch-up lane, #833, D410) | each setting as it lands | Every step 8 setting at its floor and at its ceiling (`credit.pending_tx_per_credit`, `credit.pending_age_seconds` now that it also bounds pending transactions, the building choices, the wallet's thresholds): a connected peer's heavier history and heavier batch version are fetched by the chase and selected, no setting limits by depth, and order independence holds at the floors |

S8-19 and S8-03 keep their done tests unchanged (S6-02's and S7-06's),
with Black and White in those Part Ds; S8-20 waits on the owner's W-51
answer (Black R63 D amendment 5).

## Whole step (for Black)

- **The pool-wide path no longer carries anything a node makes.** After
  S8-19, every entry, layer, payment and claim a node makes travels and
  is read on the credit path; S6-02's done test is the check.
- **What policy may never do (G17.4).** Building choices (S8-03), the
  pending bounds (S8-01) and the wallet's thresholds (S8-06) choose only
  what the node makes or shows; none refuses a heavier checked history
  or batch version, and none limits by depth.
- **Regression tests carried (BC4, RC8).** Each pool-wide test is
  ported in the same PR as the part that removes its object, shown to
  fail without its fix, or listed as retired with its reason. No test is
  skipped or deleted without a row.
- **Wire and stored formats.** New RPC JSON, schedule files, wallet
  files and watch kinds are local formats: White checks each one that
  changes a file a release reads (wallet, schedule, node.json). Any new
  wire message goes behind a feature both peers state, with White called
  into that Part D.

## Open conditions carried

The holds from step 6 and step 7 carry (Black, R61 D,
CREDIT-ROUND-61D.md):

| Hold | What it says | Step 8 items that touch it |
| --- | --- | --- |
| C5 | Forget a target's layers only when nothing held includes it | S8-01, S8-19 |
| C7 | Anything pruned can always be fetched again, with its layers | S8-01, S8-19 |
| C9 | A version's weight counts every pool, and every version is reachable | S8-03 (building never outweighs a peer's heavier history), S8-19 |
| C12.3 | A known item isn't a repeat, and no count cuts off a peer stated heavier before the chase has asked it | S8-01 (pending transaction bounds), S8-02 |
| C36 | Only if ORANGE-085 P2 is adopted: aged records kept in the log must not take pending slots at the next start | backlog (ORANGE-085 P2) |

## Needs

The Needs column names what an item waits on. "none" means it can be
taken now (S8-01 done and S8-13 partly in R63 A; S8-12 done and S8-02
partly in R64 A, whose builder S8-03, S8-08 and S8-15 can now build on). The builder (S8-02) unlocks most of
the rest; the wallet (S8-04) unlocks claims, settlement and the CLI's
payments; S8-19 comes last, once nothing a node makes travels only as
type 11.

## Next pair

Named at the end of each Part A. **Milestone confirmed in R74 D**
(Black, CREDIT-ROUND-74D): step 8 is done. Its carries go to the
[step 9 list](credit-series-step-9.md): S8-18's rest and S8-19's rest
(the GUI round, Black and White in its Part D) and S8-20 (W-51). R74 A took
C44 (catch-up lane, D417, D418) with **S8-19**'s last step (credit-path
lane, D419, waits on R74 D), and as lanes two backlog rows, the followed
batch range after a switch and `PoolsOf` (whole-step lane, D421, D422),
and W-58 with a two-peer order test (pending-set lane, D423). R73 A took C43 (catch-up lane, D408 to D410) with **S8-21** (the
whole-step test, done), and as lanes **S8-11**'s void (done) with
S8-19's resend and bad-witness port (credit-path lane, D413, D414), and
the pending set's 65th entry (pending-set lane, D415, D416). R72 A took **S8-18**
(demo lane, partly) with **S8-19** steps 2 and 3 (retire lane, partly),
and as lanes the forwarding and keeping of credit-only payments (pending
lane, D404, D405) and **S8-10**'s renames with O12.2 (renames lane, S8-10
done); BLUE-098 merged (D398). R71 A
took **S8-04** with **S8-14** (pay lane, both done), and as lanes RED-215
(proof lane, D391, D392), **S8-06** (the margin, done) and **S8-08**
(`-work auto`, done) with S8-19's step 1. R70 A
(the first lead and lanes Part A) took **S8-07** (proofs kept, done) with
**S8-16** (history names, done), and as lanes S8-10's remaining reads,
S8-11's leftovers, S8-13 (done) and **S8-09** (bounty offers by level,
done); BLUE-097 merged (D376). R69 A took **S8-11** (the credit-path watch kinds and
the route-table walk, partly) with **S8-17** (head proofs, done). R68 A took **S8-10** (the settlement,
credit holdings and pending reads, partly) with **S8-14** (claim and pay
by credit, partly) and fixed RED-212 (D372). R67 A took **S8-05** (claims, done)
with **S8-06** (settlement reads, partly) and met C40 (D369). R66 A took **S8-03** (the
building choices, done) with **S8-15** (`poon build credit|pool` and
`poon work -level -target`, done) and merged BLUE-096 (D366). R65 A took **S8-04** (holdings by credit_id, partly) with **S8-08** (grind
jobs at a level, partly), and finished S8-02. R64 A took **S8-02**
(the credit-path builder) with **S8-12** (`series new` and `series
info`). R63 A took **S8-01** with **S8-13** (pending transactions
per credit, which the builder needs, and the new `batch` command, which needs
nothing). Also for that Part A: ORANGE-085 P1 (the age sweep's lower
bound) came to `main` with Orange's #754, cleared by Black in R61 D;
Grey records it as a decision and closes its backlog row. P2 to P4 stay
backlog rows (P2 with C36 if adopted).

## Count

21 items (S8-21 joined in R64 A): 19 done (S8-01 to S8-17,
S8-19, S8-21), 1 partly (S8-18, waiting on the GUI; carried to step 9),
0 open, 1 waits on the owner (S8-20). (At the list's writing: 0 done, 3
partly, 16 open.)
