# Credit-series step 9: GUI, simulator, built-in series and docs (remaining list)

Step 9 of the Credit-series update is "GUI, simulator, built-in series
and docs (G23 to G27)" in
[grey-to-change.md](../../proposals/credit-series/grey-to-change.md)
(section 28, item 9). It is the last step of the update. It also takes
what step 8 carried (Black, R74 D, CREDIT-ROUND-74D): S8-18's rest and
S8-19's rest, which wait on the GUI moving to the credit path, and S8-20
(W-51). This is its remaining list, written at the step 8 milestone end
(after R74, before the warm-up round) under AGENTS.md "Milestone lists,
triage and the part log", in the format of
[step 8's](credit-series-step-8.md). Black agreed the list and its
"done" tests in R76 D (CREDIT-ROUND-76D), with six amendments folded in at
R77 A. Items join only
through triage. The step ends when every item's tests pass and Black's
open conditions are met.

What step 9 starts from (checked on `main` after #846):

- Everything a node makes and reads for a person is on the credit path
  (step 8): the builder, the wallet, claims and payments by credit,
  grind and bounty at a level, the renamed RPC and watch, and `poon
  batch`, `build`, `work`, `claim`, `pay`, `address` and `history`.
  `poon demo` runs on the credit path.
- The pool-wide path stays only for what the pool-wide commands still
  make (`poon pay -credit-path=false`, `-entry` on `bounty post`) and
  for the GUI's views, which still read pool-wide names. D419 paces the
  pool-wide requests; the 11 to 13 pushes for those entries stay.
- The old names stay beside the new ones until the GUI moves:
  `watch.OldNames`, `branches` and `parent` in `poon status` and `poon
  layers`, and the old `series release|batches|add-release`
  subcommands.
- Already in the new form: the default series (32 batches of 32 pools of
  32 credits, all implied) and the testnet and quick testnet series
  with pinned ids (`pkg/series/reserve.go`, `testnet.go`; G25.1, G25.2);
  vectors of credit entries, pool entries, the head root, a head proof
  and leveled layers (`pkg/vectors/entries.go`) and of batches
  (`batches.go`); fuzz targets for the batch, credit entry, pool entry,
  layer and wire decoders; the SB 9 example (`TestExplicitChainSB9`) and
  TE 6 (`TestWorkedHistoryOneCredit`); order-independence tests at the
  step 6 and step 7 floors and with two peers and layers.
- Not yet in the new form: the simulator, cluster and sandbox
  (`pkg/sim`, `cli/cluster.go`, `cli/sandbox.go`) build no credit or
  pool entries. `docs/consensus-audit.md` still reasons about the single
  ledger. `testutil.ExampleParams` has one batch.

Ids are S9-NN. Each row lists the checklist items it covers.

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **check**: may already be met; the first round that takes it checks
  and records it, or builds what is missing.
- **waits**: waits on the owner.

## GUI and the last of the pool-wide path (G23, S8-18 and S8-19 carried)

GUI items are built in GUI rounds (the GUI team), never by Source,
except the `parity.mjs` and `qol.mjs` lists. The GUI stays a visual
layer over the CLI and RPC.

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-01 | G23.1 to G23.3 GUI words, screens and forms on the credit path: credit, history, batch, scope, weight; series and batches (chain, versions, releases, implied), credit view (chain, head, proof), pool view (pool entries, head root), layers per level, claims on open and closed batches; forms for a new series with every field, batch and release, grind and bounty at a level, follow by scope, the step 8 node policy limits | done (GUI R7 to R17; GUI White confirmed the GUI step 9 milestone, #938) | none (step 8's RPC and CLI exist) | Every screen reads only the renamed RPC fields and the new watch kinds; no screen or form reads `watch.OldNames`, `branches`, `parent`, the old `series` subcommands or `-entry`; `node gui/e2e/parity.mjs` passes |
| S9-02 | G23.4 The e2e suites and parity list (`gui/e2e/*.mjs`) cover the new screens and forms | done (GUI R7 to R17, G9-15 closed in GUI R17 A; GUI White #938) | S9-01 | Each e2e script passes against a build of `poon-gui`; parity has no `LEFT_OUT` entry for a step 8 command that has a form |
| S9-03 | S8-18's rest (carried, Source): drop `watch.OldNames`, `branches` and `parent` in `poon status` and `poon layers`, the old `series release|batches|add-release` subcommands and `-entry` on `bounty post`; `poon address` defaults to the credit path (backlog row) | done (R79 A #911 D481; R80 A #929 and #931, D500 to D502: credit-path forms of pools, unspent, tx and pending; `poon address` reads by credit by default; `layers -entry` dropped. The batch rows' old range names stay until GUI condition C-G1, GUI White #938) | S9-01 (the GUI moved off them) | `TestDocsNameRealCommands` and parity pass; no doc or help names an old name; the completion and doctor lists name only the new ones |
| S9-04 | S8-19's rest (carried): stop the 11 to 13 pushes for pool-wide-command entries and the two pool-wide finders (the connect sweep's weight ask and the every-tenth-round check, D419) once those commands are on the credit path; the retire plan's step 4 | done (R81 A, #948, D512 to D514: at the default no 11 to 13 push for a plain extension and no D419 finder; a node still sends its own older-style builds, pool-wide rivals and a pool's first entry, with their layers, so rival claims reach every node until S9-28; the S6-02 done test passes at the default; docs #947, D519, D520) | S9-03 | The retire plan's step 4 done test (S6-02's, unchanged) runs again with the default; C18.2 met; Black and White in that Part D (CREDIT-ROUND-74D carry 2). The done test also shows C5 and C7 still hold once the pushes and finders stop: something pruned is fetched again, with its layers, from a peer on the credit path only (Black R76 D, amendment 2). |

## Simulator and sandbox (G24)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-05 | G24.1 Simulator scenarios model credit entries and pool entries, credit and transaction layers, and a switch with carried transactions; a rival-batch scenario | done (R76 A, #855, D429 to D431: `sim.CreditLoad`, `CreditSwitch`, `RivalBatch`; no `poon sim` command for them yet, S9-06) | none | `go test ./pkg/sim` runs each scenario on the credit path; the rival-batch scenario selects the heavier version on every node |
| S9-06 | G24.2 Cluster and sandbox use the new commands and build both credit entries and pool entries; ORANGE-061 P5 (a time limit on the cluster harness's stop) | done (R77 A, #868, D439 to D441: cluster and sandbox build credit and pool entries, `-pool-wide`, `-stop-limit`; ORANGE-061 P5 adopted; a restarted node's credit-path catch-up is S9-25) | S9-05 | A cluster run of three nodes syncs a series built by credit, end to end; the stop ends within its limit |
| S9-07 | G24.3 Sizing sweep: pool size against throughput with one credit entry per credit per pool entry (PP 8), and the head table's memory and build time per followed pool (D243) | done (R76 C, ORANGE-088, #862; Black R76 D: met. P1 and P2 backlog, P3 and P4 notes) | S9-05 | Orange's proposal with the measured curves; any default it moves is a node-policy setting with a floor and a ceiling. A simulated value never becomes a consensus number (Black R76 D, amendment 5). |

## Built-in series and pins (G25)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-08 | G25.1 and G25.2 The default series and the testnet series in the new form, pinned | done (R76 A, #856, D432: the three pins match a build of 6ce7c84; nothing changed) | none | The pinned ids come from a real build; record it, or fix what differs |
| S9-09 | G25.3 Example series (`testutil.ExampleSeries`, `poon series example`) in the new form with more than one batch | done (R76 A, #856, D433: `testutil.MultiBatchParams`/`MultiBatchReleases`, `poon series example -batches`/`-releases`, used by `pkg/vectors` and `TestS909MultiBatchExampleEndToEnd`) | none | An example series with several batches, used by the vectors and at least one end-to-end test |
| S9-10 | G25.4 Every pinned id in tests, docs and the GUI is updated from a real build, never by hand; G25.5 the coordinator is told when the ids are final so the Website team can update theirs (with the registry `batches` key, W-61) | done (R77 A, #867, D443: `TestDocsPrintBuiltIDs`; final ids sent to the coordinator for the Website team, G25.5) | S9-08, S9-09 | A test or script compares every id printed in the docs with a build; the coordinator has the ids |

## Tests, vectors and fuzzing (G26)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-11 | G26.1 Test vectors for every hash: series id, test id, batch id, pool id and roots; credit entry, pool entry and head tree (leaf, node, empty); layer hashes at all four levels; tid, address and witness message | done (R76 A, #856, D434: `head_tree` and `witness_message` in `entries.json`; `TestG26HashesNamed`) | S9-09 | `pkg/vectors` golden tests name each hash in the list |
| S9-12 | G26.2 Cross-version test (`policy/testdata/crossversion.json`) re-baselined from a real build under the new tags; old verdicts are not hand-edited | done (R78 A, #872, D450: re-baselined from a build of 439b369 under the step 3 tags; no verdict flipped) | none | The re-baseline's commit says which build made it. A verdict that flips in the re-baseline goes to Black before it is committed; it is a hard fork unless a design document or the owner made the change (Black R76 D, amendment 3). |
| S9-13 | G26.3 Property tests: the same selection from the same objects in any order; the head root order independent; an empty pool entry repeats the head root; a switch yields unchanged, carried or void exactly as PP 6.2 says | done (R77 A #866 D436, R78 A #872 D451: all clauses and PP 6.2's rows tested, each shown to catch a broken copy; the replaced-batch-version row needed an engine fix) | none | One property test per clause, each shown to fail on a broken case |
| S9-14 | G26.4 Fuzz targets for every new decoder: batch, credit entry, pool entry, layer, head proof and the wire messages | done (R77 A, #867, D442: a target per G26.4 decoder, 6 new) | none | `scripts/fuzz.sh` lists a target per decoder; each runs clean for the CI time |
| S9-15 | G26.5 Worked examples as tests: TE 6, TE 7, PP 11 (pool of 4 with a rival), SB 9 | done (R77 A, #866, D437: TE 6, TE 7, PP 11 and SB 9 are tests) | none | One test per example with the document's numbers |

## Docs (G27)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-16 | G27.1 Rewrite `docs/consensus-audit.md` against the Credit-series documents, keeping the owner's earlier rulings (no depth limits, no size cap for every peer, no deep-fork PoW) | done (R77 A, #865, D438; Black reads it in R77 D) | none | Black reads it in that Part D; no rule in it contradicts a design doc. The audit keeps the owner's rulings and states the hard-fork definition: nodes with the same information disagree on the valid or heavier ledger; slowness is not one (Black R76 D, amendment 6). |
| S9-17 | G27.2 Rewrite the protocol and overview pages: `encoding.md` (fold in `encoding-variable.md`), `wire.md`, `architecture.md`, `cryptography.md`, `glossary.md`; `variable-supply.md` and `gui-variable-supply-plan.md` replaced by a batches page; `simulation.md`, `running-a-node.md`, `security.md`, `roadmap.md` | done (R79 A, #905, D482: overview pages rewritten; format 2 folded into encoding.md and the variable supply pages into docs/batches.md as record sections) | S9-05 for `simulation.md` | No page names a retired object as current; the docs test passes |
| S9-18 | G27.3 `docs/modules/*.md` for every renamed, new or reshaped package | done (R78 A, #873, D453: every package has a module page with a Types table; `TestModulePagesNameTheirTypes`) | none | Every package under `pkg/` has a module page that names its current types |
| S9-19 | G27.4 Guides (`docs/guide/headless`, `docs/guide/gui`): every page in the new words | done (R79 A, #905, D483: both guides in the new words) | S9-01 for the GUI guide | No guide says mint, ledger or part for a current object |
| S9-20 | G27.5 `docs/decisions.md`: superseded marks on D163 to D166, D170 and D171 where the witness width changed, D221, D228 and the single-entry decisions, without deleting them (in the archives, a note beside each, as the archive rule allows) | done (R78 A, #873, D452: ten entries marked superseded, D164 marked not superseded; D17, D79, D114 and D211 to D216 wait for S9-03 and S9-04, backlog) | none | Each listed decision has a "Superseded by Dn" note |
| S9-21 | G27.6 and G27.7 FEATURES rows rewritten; README, AGENTS.md and CONTRIBUTING in the new terms (the privacy rule kept vague); W-69: the race command in the docs gives `-timeout 20m` | done (W-69 R76 A #858; R79 A #905, D483: FEATURES wording, README; AGENTS.md and CONTRIBUTING needed no change) | none | The docs test passes; W-69's row closes |

## Before the first tag

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-22 | RED-217: batch follows have no total cap, so after a rival release the followed pools can pass the 4,096 sections the p2p host takes and the node refuses to start. Fix by Red's fixes 3 and 1: never refuse to start; trim to one budget with a floor and a ceiling and a clear log line; trimmed pools stay reachable by the sweep (C44) | done (R76 A, #857, D427, D428: one budget for batch follows; `p2p.New` trims coverage with a warning; Black reads it in R76 D) | none | A node whose batch follows grow past the host's sections after a rival release starts, logs the trim, and still weighs the trimmed pools; Black reads the fix (CREDIT-ROUND-74D). (Black R76 D: the fixed budget stands in for the floor and ceiling; its case joins S9-24.) |
| S9-23 | S8-20 (carried): types 14 and 19, by the retire plan's step 2 | done (R80 A, #936, D498, D499: the credit-items floor is 11; a peer below it is refused at the hello with a clear log reason, no bad mark, no flag; no release is sent as 14 or 19, every release goes as 84; taking 14 and 19 stays until the retire plan's step 3) | the owner's W-51 answer | As S8-20's: if the first tag sets a `credit-items` floor, a peer below it is refused at the hello with a clear log reason and every release still reaches every peer at the floor; if the tag keeps pre-tag paths, the step is dropped |
| S9-25 | A node restarted from its data gets back to agreement on the credit path (joined through triage, R77 A, in-round: found by the sim lane building S9-06). In a 3-node cluster with kills and `-pool-wide=false`, restarted nodes hold none of their earlier credit-path items and the nodes stay on three tips after 150 s. Suspected: (a) an implied series' pool items are not kept over a restart (`loadPoolItems` runs only for series with batch versions, D274); (b) a node is not taking a heavier credit-path history a peer offers (C9) | done (R78 A, #880 and #881, D445 to D449, C46: implied series' credit-path pulls and answers through one home, pool items kept over a restart; #868's repro agrees, a fresh node with pool-wide off takes every pool's credit path, `TestSimCluster`'s default verdict includes the credit path; Black confirms C46 in R78 D) | none | The #868 repro (`poon sim cluster -nodes 3 -builders 1 -pool-wide=false -for 6s -kill-every 3s -down 1s -junk 0 -series testnet-quick -min-entry-strength 2 -min-layer-strength 6 -settle 150s`) agrees, and `TestSimCluster` passes with the credit path in its verdict; Black reads the fix (C9) |
| S9-26 | A rival batch version made heavier only by batch layers wins on every node (joined through triage, R79 A, in-round: found by the sim lane building S9-24). A batch layer added at a node was never passed on, and a version taken from a peer or stated heavier never had its batch layers asked | done (R79 A, #917, D487, D488: a counted batch layer makes the node push its version's release again; every rival taken and every version stated heavier has its batch layers asked; layer replies page past held layers; no new wire message) | none | The S9-24 rival clause passes on every node (explicit chain, every end, pool-wide on and off); three pkg/p2p tests each fail without their fix |
| S9-27 | Every default maker builds on the credit path (joined through triage, R80 A, in-round: S9-04's condition "once those commands are on the credit path" was not yet met): `poon build`, `poon work`, grind tip and pending jobs (node.json's included), `/v1/build`, `/v1/work`, cluster and sandbox; the pool-wide form only behind `-pool-wide` | done (R80 A, #932, D503 to D505; #940, D510 fixed the cluster tests it broke) | none | Each default makes credit-path items; the older style still works behind its flag; `TestSimCluster` and `TestSandboxJoinAndPayTo` pass on the credit path |
| S9-28 | A credit-path rival claim (proposed R81 A by the sim lane, D514): build or claim on an earlier credit head without the pool-wide path, so `-parent`, `GET /v1/layers` and bounty's RPC `entry` can leave it | done (R82 A, #959, D522 to D524: `poon claim -parent` builds the rival claim on the credit path; step 0 found no rule beyond the design documents; Black's terms 2 to 6 tested, D513's counter 0; D512's exception, `-parent`'s pool-wide form, `/v1/layers` and bounty's `entry` stay until the tag's floor; docs #958, D529; Black reads it in R82 D) | S9-04 (done) | A rival claim made at the default reaches every node and is selected when heavier with no pool-wide type sent; `-parent`'s pool-wide form, `/v1/layers` and bounty's `entry` are dropped or kept by a recorded reason |

## Whole-step test

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S9-24 | The whole-step test, written early (step 7's lesson): a cluster of nodes started from the built-in testnet series, driven only through the CLI and RPC the GUI uses, claims, pays by credit, builds credit and pool entries, takes a rival batch version, and every node ends on the same selection; with S9-04 done, no node sends a pool-wide type | done (R79 A #921, D476, D477; R81 A #948, D513: "no node sends a pool-wide type" is checked in the step 8 whole-step joins on a host counter) | S9-05, S9-06 | The test passes at the step 8 settings' floors and ceilings (joined through `step8Joins`'s pattern) with the pool-wide path on and off. It joins `step8Joins`'s pattern at every floor and ceiling, pool-wide path on and off, and takes C44's case and S9-22's (a rival release that takes the batch follows past the budget, the node still selecting the heavier version) (Black R76 D, amendments 1 and 4). |

## Whole step (for Black)

- **The update is finished.** After S9-04, nothing a node makes at the
  default travels on the pool-wide path; since S9-28 a rival claim is
  built on the credit path too (D522), and D512's exception carries only
  older-style data until the tag's floor (D524); after S9-03, no command or view reads an old
  name. The retire plan's step 4 done test is the check.
- **What policy may never do (G17.4).** S9-22's trim chooses only what
  a node follows; it never refuses a heavier checked history, never
  stops the sweep from weighing a trimmed pool, and never limits by
  depth.
- **Pins are made, not typed.** Every id in docs, tests, the GUI and the
  website comes from a build (G25.4).
- **Wire and stored formats.** Nothing on this list is planned to change
  a byte form. If an item does, it goes behind a feature both peers
  state, with White called into that Part D. After the public alpha tag
  consensus bytes are frozen.

### Where each whole-step term is shown

The tests and PRs that show each bullet above (R82 A, pins lane, D530).
Status is the lead's and Black's.

- **The update is finished.**
  - At the default nothing travels pool-wide but rival claims: S9-04,
    #948 (D512, D513): `TestS819TwoNodesWithoutPoolWideSyncASeries`,
    `TestS819TwoNodesWithoutPoolWideAdoptAHeavierRival` and
    `TestS819C18LongChainWithoutPoolWide` (each at the default),
    `TestS904IdlePoolWideFindersStop`,
    `TestS904DefaultTakesAllAnOlderStyleNodeHolds`,
    `TestS904PrunedIsFetchedAgainWithItsLayers`; the host counter
    `poolWideSent` stays at 0 in `TestStep8WholeStepJoins` and
    `TestS924WholeStep` (S9-24's last clause).
  - Rival claims, D512's exception: `TestS904ARivalClaimReachesDefaultPeers`,
    `TestS904DefaultPushesWhatOnlyThePoolWidePathCarries`; on the
    credit path, S9-28 (the sim lane's R82 A PR, D522 to D524, Black's
    terms 2 to 6): `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`,
    `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers` (`pkg/p2p`),
    `TestS928ARivalClaimOnTheCreditPathIsTakenAndSelected`,
    `TestS928ATiedRivalClaimKeepsTheHeldHistory` (`pkg/engine`),
    `TestS928ClaimParentBuildsARivalClaimOnTheCreditPath` (`pkg/cli`),
    `TestS928BuildWithPreviousAndTxsBuildsARivalOnTheCreditPath`
    (`pkg/rpc`).
  - Every default maker builds on the credit path: S9-27, #932 and #940
    (D503 to D505, D510): `TestSimCluster`, `TestSandboxJoinAndPayTo`.
  - No command or view reads an old name: S9-03, #911 (D481), #929 and
    #931 (D500 to D502): `TestDocsNameRealCommands` (`droppedSubs`,
    `droppedFlags`), the GUI e2e scripts' `newNamesOnly` (G9-01), and
    `parity.mjs`. The batch rows' old range names stay under GUI
    condition C-G1.
- **What policy may never do (G17.4).** S9-22, #857 (D427, D428):
  `TestRED217BatchFollowsShareOneBudget`,
  `TestRED217HostTrimsCoverageAndSweepsTheCut`,
  `TestRED217HostStartsAfterABatchGrewOnASwitch`,
  `TestRED217StartNamesTheBatchPastTheBudget`; the sweep still weighs a
  trimmed pool (`TestC44EveryPoolPastTheConnectTipsIsTaken`,
  `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken`); no depth stop
  (`TestC43EmptyNodeTakesAHundredThousandBareRun`,
  `TestC43HeavierRivalFromThePoolRootIsSelected`); every setting at its
  floor and ceiling (`TestStep8WholeStepAtEveryFloorAndCeiling`).
- **Pins are made, not typed.** S9-08 to S9-11, #856 and #867 (D432 to
  D434, D443): `TestDocsPrintBuiltIDs` (docs, guides and the GUI's
  `.js` and `.html`) and `TestDocsPrintBuiltIDsCatchesTypedPins`,
  `TestG26HashesNamed`, the `pkg/vectors` golden files rebuilt only by
  `go test ./pkg/vectors -update`; the final ids went to the
  coordinator for the Website team (G25.5, #867). The cross-version
  file was re-baselined from a build with no verdict flipped (S9-12,
  #872, D450).
- **Wire and stored formats.** No byte form changed in step 9: the
  `pkg/vectors` goldens changed only to name two more hashes (S9-11,
  #856, `head_tree` and `witness_message`, values from a build) and the
  cross-version file only in its re-baseline (S9-12, #872); neither has
  changed since. S9-23 (#936, D498, D499) sets a
  `credit-items` floor at the hello, no byte change
  (`TestS923APeerBelowTheFloorIsRefusedAtTheHello`,
  `TestS923AnOldBuildIsRefusedWhenDialled`,
  `TestS923EveryReleaseReachesEveryPeerAtTheFloorAs84`), with White in
  R80 D. S9-04 changes only what is pushed and asked (White R81 D).

## Open conditions carried

The holds that carry (Black, R74 D, CREDIT-ROUND-74D):

| Hold | What it says | Step 9 items that touch it |
| --- | --- | --- |
| C5 | Forget a target's layers only when nothing held includes it | S9-04 |
| C7 | Anything pruned can always be fetched again, with its layers | S9-04, S9-22 |
| C9 | A version's weight counts every pool, and every version is reachable | S9-05, S9-22, S9-24 |
| C12.3 | A known item isn't a repeat, and no count cuts off a peer stated heavier before the chase has asked it | S9-22 |
| C36 | Only if ORANGE-085 P2 is adopted | backlog |

## Backlog to take early

From `docs/backlog/source.md`, labelled in triage:

- The p2p suite's time (594 s plain, 706 s under race, ORANGE-087 P3):
  the first lane of the first working round. ORANGE-087 P2 (a C43 floor
  run waits one request pace window) can close with a shorter
  `RequestPaceWindow` on the test node, no product change (Black,
  R74 D).
- ORANGE-087 P1 (rival pool history inserts), the host index after a
  batch switch (D421), and the sweep's skips (D417).

## Needs

S9-01 (the GUI round) unlocks S9-02 to S9-04 and the GUI guide. S9-05
unlocks the cluster, the sizing sweep and the whole-step test. The
built-in series items (S9-08 to S9-10) and the tests, vectors and docs
(S9-11 to S9-21) need nothing and can run as lanes from the first
working round. S9-22 must land before the first tag; S9-23 waits on the
owner.

## Next items

Named at the end of each Part A. R76 A closed S9-05, S9-08, S9-09, S9-11
and S9-22; R76 C closed S9-07; R77 A closed S9-06, S9-10, S9-14, S9-15
and S9-16; R78 A closed S9-25 (C46), S9-12, S9-13, S9-18 and S9-20; R79
A closed S9-17, S9-19, S9-21 and S9-26; R80 A closed S9-03, S9-23 and
S9-27; the GUI round closed S9-01 and S9-02 (#938); R81 A closed S9-04
and S9-24. **R82 A** closed S9-28 (a credit-path rival claim), closed
RED-219 (met by D511 and D521) and added `poon work -level batch`.
**Next:** Black's milestone check in R82 D (every item done; "Where each
whole-step term is shown" above); the batch rows' old range names once
GUI condition C-G1 is met (backlog, before the tag).

## Count

28 items: 28 done (S9-01 to S9-28). Black confirmed the step 9 milestone
in R82 D (#964, CREDIT-ROUND-82D). Next: the clean-up milestone
([clean-up.md](clean-up.md)).
