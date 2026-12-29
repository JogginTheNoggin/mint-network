# Decisions archive: D425 to D530 (Credit-series step 9)

## Summary

This file holds the Source team's decisions D425 to D530, moved unchanged
from [`docs/decisions.md`](../../decisions.md) at the step 9 milestone
end, after Black confirmed Credit-series step 9 complete
(CREDIT-ROUND-82D). It covers step 9's rounds, R76 to R82: the test suite
and its timing (D425, D426, D436, D437, D475, D526), batch follows and
coverage (D427, D428, D435), the simulator, cluster and sandbox on the
credit path (D429 to D431, D439 to D441, D449, D513), the built-in pins,
vectors, fuzz targets and printed ids (D432 to D434, D442, D443, D450),
the rewritten consensus audit and its conditions C46 and C47 (D438, D445,
D448, D452, D496, D497), the C44 sweep and asks for missing layers (D446,
D447, D474), the whole-step test (D476, D477, D528, D530), the CLI and RPC
reads on the credit path (D478 to D481, D500 to D502, D527), the docs in
credit-series words (D453, D482, D483, D519, D520, D529), batch layers
(D487, D488), the owner's W-51 answer and the feature floors (D495, D498,
D499, D515, D516), the default build, work and grind on the credit path
(D503 to D505), catch-up and layered searches (D509 to D511, D517, D518,
D521), the end of the pool-wide pushes and finders (D512, D514), the
rival claim on the credit path and what stays until the tag's floor (D522
to D524), and RED-219 (D525). D444 was reserved and not used.

The GUI team's entries in the same range (D454 to D473, D484 to D486,
D489 to D494 and D506 to D508, GUI rounds 8 to 17) are not here: they stay
in full in `docs/decisions.md` until GUI Grey chooses to archive them.
Entries are moved whole: no entry is cut, reworded or renumbered, and
their order is the order they had in `docs/decisions.md`. No entry here
had a relative link, so nothing in them changed. `docs/decisions.md` keeps
one index line per entry here, and new entries still go at its end.
`scripts/check-decisions.sh` checks that every number appears exactly once
with unchanged text and that every link to a moved entry resolves. The
rule is AGENTS.md "Milestone end: archive and fresh threads" (P5).

## Entries

### D425. Credit series round 76: C43's walking test node uses a 10 s request pace window (ORANGE-087 P2, suite lane)

The minute that about a third of `C43/pushed-tip-unheld-pool` floor runs waited was d's `RequestPaceWindow` (Black, CREDIT-ROUND-74D). The window counts by buckets, so a full window empties only after one whole window. C43's test node d now runs with `RequestPaceWindow` 10 s (`shortPaceWindow` in `pkg/p2p/c43_test.go`), `RequestPace` at its default, in `pushedTipTaken`: `TestC43PushedTipOfAnUnheldPoolIsTaken`, `TestC43PushedTipPastTheAskBoundIsTaken` and the whole-step join. Slow runs take about 12 s instead of 62 s.
- The node's default pace, its pace logic and what any test checks are unchanged. The pace itself stays tested on its own (`TestLongChaseIsPaced`, the round 9 and round 10 pace tests).
- Not applied to C44's d: there, under race, it turned the turned-away pool's wait into 30 s ask-TTL retries and once into a 5-minute timeout (backlog row, R76).
- No rule, wire or stored-format change.

### D426. Credit series round 76: the `pkg/p2p` tests that set no package variable run in parallel (ORANGE-087 P3, suite lane)

- **What is parallel.** 81 slow top-level tests in `pkg/p2p` call `t.Parallel()`. A test that writes a package-level variable stays sequential. That covers the `Set*` overrides of `export_test.go` and `delayProxy`'s counters, written directly or through a helper. So does one that measures process-wide memory (`TestABatchScopeOfMillionsOfPoolsSplitsCheaply`). `go test` finishes every sequential test before the parallel ones start.
- **Whole-step joins.** `TestStep8WholeStepJoins` runs a join marked `step8Join.setsVars` (the two C44 joins) inline, and the others as parallel subtests.
- **Guard and fixture.** `TestParallelTestsSetNoPackageVars` fails if a function calling `t.Parallel()` writes a package variable, directly or through any function it names. `testutil.Keys` is locked so the shared `exKeys` can be used side by side.
- **Times** (4 vCPU): plain `go test ./pkg/p2p` went from a timeout at 600 s to 298 s. The race run went from 877 s to 366 s, or 538 s with C44's pre-existing wait.
- Rule for new tests: a test that lowers a package setting must not call `t.Parallel()`; the guard enforces it.

### D427. Credit series round 76: one budget for batch follows (S9-22, RED-217 fix 1, follows lane)

Batches followed by number share one budget: `MaxSections` (4,096, now `engine.MaxSections`) less the follow list's other sections. A series followed whole counts as one, and each pool followed by index as one. The engine takes the batches in the order first named and reads each from the selected version every time (D421). A batch is followed while its pools fit its rule's `most` and what is left of the budget. A batch past it is not followed, and a later batch that still fits is. The batch's whole range counts, even pools also followed by index, so the count stays on the safe side. The node follows each released batch with `most = MaxSections` and names each skipped batch once in its log and in `skipped` (`Engine.BatchesNotFollowed`). This replaces RED-205's per-batch `most = MaxSections − batches before`, which kept no total. It is not a setting, because it comes from the wire's fixed section limit, so it has no floor or ceiling. It is node policy (G17.4): versions are still weighed through every pool (C9, C13.2), nothing heavier is refused, and there is no depth limit. Because of the budget, what a node follows through batches can't pass what it announces after a switch.

### D428. Credit series round 76: `p2p.New` trims coverage and never refuses to start (S9-22, RED-217 fix 3, follows lane)

When the follow list needs more than `engine.MaxSections` sections (for example issuer follows that gained series), the host announces the first 4,096 in coverage order (series by id, a whole series as one, pools by index) and logs one warning: sections, announced, `cut_series`, `cut_pools`, and up to 8 series named. Only the announcement is cut. Every pool is still indexed and followed, its items and asks are taken, and the regular check's sweep still weighs it (C44, D417). Peers may not push a cut pool's items to this node, because it doesn't announce the pool. Catch-up for it goes through the sweep, which paces it but never ends it. It replaces the `p2p: following N separate pools` start error.

### D429. Credit series round 76: the simulator carries the credit path (S9-05)

- **Decision:** `pkg/sim` carries the credit series' own items between simulated nodes, beside the pool-wide entries the first scenarios use (G24.1).
  - The items are: transactions held per credit (`Engine.HoldCreditTx`), credit entries (`AddCreditEntry`), pool entries (`AddPoolPage`), leveled layers at the pool entry, credit entry and transaction levels (`AddLayer`), batch layers (`seriesver.Holder.AddBatchLayer`), and batch releases, rival versions included (`Holder.AddRelease`).
  - A node floods each item it takes in and had not taken before. An item that waits for another (creditpool `Missing`, or a layer whose target is not held) is parked and the missing item is asked of the sender. An item of a pool no held version has (`Unknown`, C10) is parked until a release arrives. Nothing is refused for arriving early.
  - Catch-up after a split, rejoin or restart replays every credit-path item a node took, in the order taken.
  - `CreditBuilder` builds, every period, a credit entry on the head of each credit with pending transactions, then one pool entry on the pool's selected tip naming them. Every work period it grinds one layer, cycling through the levels it was given (selected tip, a credit entry the tip names, a transaction such an entry holds), targets chosen by the run's seed.
  - Reads: `PoolTip`, `PoolAgree`, `CheckCreditConservation` (from the credit chains at the selected tip) and `Included`, for any batch version.
  - The model stays what D71 says: what reaches each node and when, not the byte form or `pkg/p2p`'s asks and budgets. Items are not charged to a sender's budget (`creditpool.Sender{}`). Every choice comes from the seed.
- **Why:** S9-05. The simulator built no credit or pool entries, so nothing measured the credit path on a network. Parking early items rather than dropping them keeps C7 and C10 in the model: an item is never invalid for arriving before what it rests on.

### D430. Credit series round 76: credit load and a switch with carried transactions (S9-05)

- **Decision:** two scenarios on the credit path.
  - `sim.CreditLoad(seed, net, series, payEvery, d)`: claims every credit of the run's pools, runs the net's builders at all three layer levels and random payments for d, stops, settles. Reports agreement on every pool's selected tip and weight, conservation read from the credit chains, payments included at node 0, and credit-path counters. `Vacuous` is set when nothing was included (RED-143's rule).
  - `sim.CreditSwitch(seed, net, series, d)`: splits the network in two for d, each side paying in its own half of the last pool's credits. It then heals, keeps building for 20 s, and settles. Reports whether the sides differed, agreement, conservation, the switches and their `Carried` and `Void` counts (S8-11, D381), and payments `Lost`. Payments that double spend or build on a double spend are counted apart as `Contested`, as `sim.Partition` does.
  - A carried payment that spends what another carried payment made is not held while that one is pending (`ErrDependsOnPending`). D357 calls that the node's choice, and the transaction may be sent again. So after the heal each wallet sends again, every second, any payment of its own that is neither pending nor included at its node, and the report counts these as `Resent`. Without the re-send, those payments were the only ones lost in the first runs: all 27 lost in seed 0 spent another split payment's output.
- **Why:** S9-05's credit and pool entries, credit-level and transaction-level layers, and a switch with carried transactions. The re-send models the wallet D357 assumes. It changes nothing in the node.

### D431. Credit series round 76: a rival-batch scenario (S9-05)

- **Decision:** `sim.RivalBatch(seed, RivalConfig)` runs the credit path on an explicit chain of the issuer's (`testutil.OpenChainParams`): batch 0, then a batch 1 of one pool (`sim.RivalSeries`).
  - After `Before`, the issuer releases at node 0 a rival batch 1 of two pools on the same batch 0. It floods like any item.
  - Holders then claim the rival's credits and builders build in its pools for `After`. With `Abandon`, the held batch 1's builders stop when the rival is released.
  - The report names the version of batch 1 with the larger from(batch 1) at node 0 with every item known (`Heavier`), counts the nodes whose selected chain has it (`OnHeavier`), whether every node selects the same chain (`Agree`), and conservation on the selected version's credits.
  - The test runs both with and without `Abandon` and asks that every node be on the heavier version.
  - Each node keeps its own batch versions. The series value all nodes share is never given a release during a run.
- **Why:** S9-05's rival-batch scenario and the done test, "the rival-batch scenario selects the heavier version on every node" (SB 7, Black's C9). Running it both ways keeps the check about the heavier version, not about the rival.

### D432. Credit series round 76: the built-in series pins come from a real build (S9-08, pins lane)

A build of 6ce7c84 makes the default series id `f4e267b272073f4d0f277e6760f01b43ac50426b30645b160f4b1898063aa241`, the testnet id `d07782af88bc341c7dec87a568e262a21da55eda675da33fd3b76c0350d387b2` and the quick testnet id `be24976f1464853b6fced585b3bcc3014ef41947171d94c1bdeb3225412f7383`. These are the values in `series.ReserveID`, `TestnetID` and `QuickTestnetID` and in `pkg/series/testdata/reserve.json`. The pin tests build each series from its params and compare. The docs' printed ids and vectors (`docs/protocol/encoding.md` tables; `docs/consensus/source/CREDIT-ROUND-2.md` and its README row) match the goldens. Nothing differed, so nothing changed. S9-10 (a test comparing every printed id with a build, and telling the coordinator the final ids) is still open.

### D433. Credit series round 76: a multi-batch example series, separate from `ExampleParams` (S9-09, pins lane)

`testutil.ExampleParams` keeps its one implied batch, because about 130 test files build on it. The multi-batch example is the series of SB 9.1 with the three batches of SB 9.2: `testutil.MultiBatchParams` (1,000 units a credit, pools of 100, 2 to 10 pools a batch, no batch limit, open and closed claims, issuer A, rotation), `MultiBatchSteps`, `MultiBatchReleases` (batch 0 of 4 pools closed to X, batch 1 of 2 open pools, batch 2 of 10 pools closed to Y that rotates the issuer to B, all signed by A) and `MultiBatchSeries`. Its id is `7f0aa500a491e8df647c723162c1329bba5b18666dccf952d9ca31d89262d520`. It replaces `vectors.ExampleBatchParams`, which built the same series, and the vectors are unchanged. `poon series example -batches` prints its params and `poon series example -releases` its releases as a JSON list for `-releases` flags. These flags were chosen over a new command. The example also still takes `-root`, `-policy` and `-dir` and ignores them, as it did before it had flags (the view-only test sends them). The flags are terminal only (parity `LEFT_OUT`). End-to-end test: `TestS909MultiBatchExampleEndToEnd`.

### D434. Credit series round 76: the vectors name every G26.1 hash (S9-11, pins lane)

`pkg/vectors/testdata/entries.json` gains `head_tree` and `witness_message`, regenerated with `-update` from a real build, never typed by hand. `head_tree` has pool 0's four leaves and two nodes after P2, which the generator hashes up to the head root after P2 and refuses otherwise. It also has pool 0's empty value and, for padding, pool 4 of the multi-batch example (100 credits, depth 7, 28 empty leaves): its id, empty value and initial head root, rebuilt by hand and compared with `poolentry.HeadsOf`. `witness_message` is `"PO-witness-v1" ∥ tid` of C1's claim, checked against the claim's witness. `vectors.json` and `batches.json` are unchanged, so `TestByteFormDigest` keeps `4379674d…a035`. `TestG26HashesNamed` maps each G26.1 hash to its file and key and fails if one is missing or is not a hash, if the four layers are not one at each level in order, or if the witness message is not the tag plus the tid. The test id (`batches.json` `test_series_id`) and the four layer levels were already there.

### D435. Credit series round 76: the batch-follow walk is cached and checked on read; a batch dropped at runtime shows in skipped (RED-218, BLUE-099)

D427's walk over every batch followed by number ran on every follow check under the engine lock, so a status read over many pools cost pools × batches (Red: 0.9 s at 4,096 batches). The engine now keeps the walk's answers (each released batch named and whether it is followed, the followed ranges per series, the batches not followed) and uses them only while their inputs are unchanged: the follow rules (`followGen`, moved by `followRule` and `AddSeries`, with the named batches and listed sections checked as well) and, for each named series, the same selected series value holding the same number of batches. Anything else rebuilds them on the next read, so every answer is the walk's at that moment (Black C45.1, C45.2). The node sets its `skipped` list from the engine at start, on each selection change it acts on, on the aging timer and on each read, and logs each (series, batch, pools) once, so a batch dropped or followed again after a runtime switch shows without a restart (C45.5). The budget, order and whole-range count of D427 are unchanged. It is node policy only: nothing taken, checked, weighed or selected changes, there is no new limit and no depth limit, and the sweep still weighs every pool (C9, C13.2, C44).

### D436. Credit series round 77: S9-13's property tests on the credit path, each run on a broken copy too (suite lane)

- **What the tests cover:**
  - The engine selects the same history, with the same weight, heads and owners, from the same credit entries, pool entries and layers given in any order, re-giving early arrivals as the chase does (C7).
  - The head root depends only on the heads, not on the order they were set in, and a pool entry is the same for any order of its credit entries.
  - An empty pool entry repeats the head root and is refused with another.
  - After a switch, every displaced transaction is unchanged, carried or void as PP 6.2's table says, in PP 6.1's order.
- **How each test is shown to bite:** it runs on the real code and on a broken copy kept in the test: a node that drops early arrivals, a running-hash head root, a root that moves at empty entries, and a sort that forgets "after a carried one, carried". The test fails if a broken copy passes.
- **Gap:** PP 6.2's last row (a replaced batch version is void) is not built here and is a backlog row.
- No rule changes. The tests are in `pkg/engine/property_test.go` and `pkg/poolentry/property_test.go`.

### D437. Credit series round 77: S9-15's worked examples TE 7 and PP 11 as tests (suite lane)

- `engine.TestWorkedHistoryPoolOfTwoCreditsTE7` and `engine.TestWorkedExamplePoolOfFourWithARivalPP11` follow the documents step by step, with their numbers: own(p), history weights, from(p) and the bars, the owners, the switch and how each transaction fares.
- One unit is 2^14, made of layers of exactly the strengths of the number's binary digits. Each expected weight adds the real entry hashes exactly.
- PP 11's "a credit entry's hash weighs 1" is a credit-entry layer worth 1, and its pool part is pool layers of that worth.
- TE 6 and SB 9 were already tests. No rule changes.

### D438. Credit series round 77: the consensus audit is rewritten for the Credit series (S9-16, follows lane)

`docs/consensus-audit.md` now audits every rule on `main` at 34e8c2f that decides validity, weight or selection of Credit-series objects. That covers the series and batches, versions, pools and credits, transactions, witnesses, credit and pool entries, the head root, layers at four levels, weight, selection and switching. It checks them against the Credit-series documents and puts each in class (a) from the documents or (b) a concretization, citing the decision that chose it. It found no class (c) rule. The chase, catch-up and node policy are checked against the owner's test: a heavier valid history served by a reachable peer is taken in and selected in the end, whatever the settings. Each mechanism is named with the condition that keeps it a delay. The audit keeps the owner's rulings (no consensus rule outside the documents, no depth limits even as node policy, no size cap every peer would hit, no deep-fork proof of work). It writes down the hard-fork definition: nodes with the same information disagree on the valid or heavier history; a lack of information or slowness is not one. It keeps the P0 test names (`TestHeavierHistoryAlwaysReached`, `TestHeavierHistoryHuge`, formerly `...Ledger...`) with their credit-path counterparts and the `pkg/sim` scenarios. It also keeps the conditions still in force (C5, C7, C9, C12.3 hold; C37 to C45 met) with their tests. Four grey-zone notes go to Black, and none needs code:
1. CH 5.4 still describes a depth limit, which the owner overruled (D116) and which isn't built.
2. The lower tip hash among several new rivals that tie with each other (D248, D257) is a reading of an open choice (PO 10.3, NP 9).
3. The pool-wide path stays beside the credit path until the GUI round (D403, D419).
4. PO 17.8 lists forwarding in the consensus tier, while the code follows *Forwarding* and *History Data* (the first audit's G5).

The single-ledger audit's items were closed by D115 to D121. Docs only.

### D439. Credit series round 77: the cluster and sandbox build the credit path (S9-06)

- **Decision:** `poon sim cluster` and `poon sim sandbox` build the credit path on real nodes through the step 8 RPC (G24.2). In every pool used, each builder:
  - asks each credit's pending set and builds a credit entry for each credit with pending payments (`/v1/build/credit`);
  - then builds one pool entry naming them (`/v1/build/pool`);
  - then grinds a pool-entry layer (`/v1/work/leveled`) on what it built, or on the pool's selected tip when nothing was pending.
- `-pool-wide` (default true) also builds the pool-wide entries and layers as before, so both paths run until S9-04 retires the pool-wide one.
- With `-pool-wide=false`: payments spend the credit chains' holdings, agreement reads `/v1/pool/history`, conservation reads `/v1/credit/holdings`, `vacuous` means a pool still at its root on the credit path, and `credit_settled` counts payments a selected pool entry includes (`/v1/settlement`).
- Everything goes through the RPC the GUI uses, so S9-24 can drive the cluster as is.
- `-pool-wide` is terminal only, like every cluster and sandbox flag (parity LEFT_OUT).
- **Why:** S9-06. The cluster built only pool-wide entries, so no real-node run built credit or pool entries. Keeping `-pool-wide` on by default keeps every run that passes today passing, and lets S9-24 run both ways.
- **Consensus:** none. A test harness only.

### D440. Credit series round 77: a time limit on the cluster's stop (ORANGE-061 P5)

- **Decision:** each stop of a cluster or sandbox node waits at most `-stop-limit`:
  - 30 s by default, floor 1 s, ceiling 10 min, refused outside them;
  - constants `DefaultClusterStopLimit`, `MinClusterStopLimit`, `MaxClusterStopLimit`.
- A node that does not stop in time is left running, with its log open for it. It is marked as hung and never started again, it is noted in `errors`, and it is listed in `not_stopped`. The cluster then exits 1, naming those nodes.
- `stopAll` stops every node at once, so the final stop takes at most one limit, whatever the node count.
- **Why:** ORANGE-061 P5. One node that failed to stop held a run forever, past `-for` and `-settle`. Now a hang is a finding instead of a stuck run.
- **Consensus:** none.

### D441. Credit series round 77: which path gives the cluster's verdict

- **Decision:**
  - With `-pool-wide` (the default), the pool-wide path gives `agree`, `conserve` and `vacuous` as before. The credit path's agreement and conservation are reported apart as `credit_agree` and `credit_conserve` (with `credit_tips`), and do not fail the run.
  - With `-pool-wide=false`, the credit path gives the verdict.
- **Why:** a node restarted from its data does not yet get back to agreement on the credit path. That is the in-round finding in this PR, for S9-25. A default run with kills would fail on it. This way, nothing that checks today gets weaker, the gap is shown in every default run, and the credit-only verdict stays strict. Once S9-25 is fixed, the credit path can join the default verdict.
- **Consensus:** none.

### D442. Credit series round 77: a fuzz target for every Credit-series decoder (S9-14, pins lane)

G26.4's decoders and their targets:
- series params: `pkg/series` `FuzzDecodeParams`.
- batch and release: `FuzzDecodeRelease`, new. It is also the body of wire types 14 and 19, and it runs `AddRelease` on what decodes.
- credit entry: `pkg/credit` `FuzzDecode`.
- pool entry: `pkg/poolentry` `FuzzDecode`.
- layer and leveled layer: `pkg/layer` `FuzzDecode` and `FuzzDecodeLeveled` (new). The leveled one accepts exactly 41 bytes at levels 0 to 3.
- head proof, two new targets:
  - `pkg/poolentry` `FuzzCheckProof` accepts only the vectors' real proof, whatever serial, head and siblings it is given.
  - `pkg/rpc` `FuzzDecodeProof` reads proof files, sets exactly one result and checks it without panicking.
- wire messages:
  - The existing `FuzzDecode`, `FuzzBodies`, `FuzzBatch`, `FuzzBatchReply`, `FuzzWeightedBatchReply`, `FuzzCreditPart`, `FuzzLayersReply`, `FuzzWeightAsk`, `FuzzExtension`, `FuzzScopeList`, `FuzzSection5`, `FuzzScope5Header` and `FuzzDiscovery5Reply`.
  - New: `FuzzCreditAsk` (type 18) and `FuzzLeveled` (type 17).

Each new target ran 60 s clean locally, and all 32 targets run clean at the CI time (5 s). `scripts/fuzz.sh` still finds targets itself. Its header now lists this map. Credit and pool entry bodies on the wire (types 15 and 16) are the `pkg/credit` and `pkg/poolentry` decoders.

### D443. Credit series round 77: a test compares every printed id with a build (S9-10, pins lane)

`pkg/vectors` `TestDocsPrintBuiltIDs` scans every `.md` file in the repository and the GUI's `gui/web` `.js` and `.html` files. It finds full 64-hex ids and short forms (`8 hex…4 to 8 hex`). Each must be an id this build makes: `series.ReserveID`, `TestnetID` and `QuickTestnetID`, built from their params, and every hash that `Compute`, `ComputeBatches` and `ComputeEntries` produce now, not as stored in the golden files. Records print the ids of their time and are left out by path: `CHANGELOG.md`, `docs/archive/`, `docs/backlog/`, `docs/consensus/`, `docs/decisions.md`, `docs/milestones/`, `docs/proposals/`, `docs/team-system/`, `docs/white/`, `security/`, and the superseded `docs/protocol/encoding-v1.md` and `encoding-variable.md`. Any new doc is checked by default. The Go pins are checked by `pkg/series`' pin tests (D432). The final ids are listed in #867 for the coordinator (G25.5).

### D444. Unused (Round 77 Part A)

The pins lane needed two entries; this number was reserved and not used.

### D445. Credit series round 78: one home for the credit path's reads, for either kind of series (C46.1, S9-25)

- **Decision:** `engine.PoolHome(id)` and `engine.PoolsHolding(id, pid)` read where a series keeps its pools:
  - the held batch version holding the pool, for a series with batch versions;
  - the engine's credit pools, for an implied series (D254), with the batch of the running series that holds the pool.

  Every credit-path pull and answer in `pkg/p2p` reads them, not `Engine().Versions`: connect tips, weight asks and answers, the weight check, stated items, extension asks and answers (`ownTip`, `chaseAnchor`, `poolWeight`, `pageWaiting`), credit and pool entry asks, the regular check's pools and C44 sweep, and C43's unplaced walk. Layer asks already read both kinds. What is only about batch versions (rival releases, batch asks, version probation, batch scopes, push order behind a release) still reads `Versions`. The PR lists each use.
- **Why:** S9-25 and C46. The built-in series are implied, so the credit path moved on them only by pushes. A node that missed them never took a heavier history: a hard-fork risk.
- **Tests:** C46.2. The C43, C44 and S8-19 catch-up checks run on an implied test copy of the testnet series, and join the whole-step test on both kinds (`creditKinds`, reusable for S9-24).
- **Consensus:** none. These are reads only. Nothing valid, weighed or selected changes (C46.5). No wire or stored-format change.

### D446. Credit series round 78: the C44 sweep asks each pool of each peer at most once a round, and only with room

- **Decision:**
  - The regular check's sweep takes at most as many picks as there are pairs of a pool of the held versions (or of an implied series) and a peer. So a series of few pools is not asked the same pool twice in one round.
  - It also takes no more picks than the peers have weight-ask room for: open asks under `maxWeightAsks`, and asks under the ask pace (`askRoom`). So the cursor never moves past a pool whose ask could not go out.
  - An implied series is swept as one run of every pool.
- **Why:** the sweep now covers implied series. Before, picks whose ask could not go out still moved the cursor: on 1,024 pools most pools went unasked. The repeats on a small series took the request pace the pool-wide check shares, and starved it at short check intervals. At the default ask pace, a fresh node's full pass over the testnet's 1,024 pools takes a few minutes per peer: a delay, never a loss.
- **Consensus:** none. Node policy only. It asks less, never refuses anything.

### D447. Credit series round 78: layers a node lacks on what it holds are asked for

- **Decision:**
  - A pushed pool item taken in again once what it waited on came (`retake`, for example a connect tip after the walk behind it) asks its sender for the layers on the targets it made newly held. Before, only an entry asked for, or given again by the chase, asked for them.
  - An extension paging that ends having brought no new pool entry, from a peer whose reply still states heavier than this node's own weight, is followed by one paging from the pool root with variant 2 (with layers). It is marked `layered`, so it never starts another.
- **Why:** a node could hold a peer's tip and stay lighter for good.
  - A fresh node took the tip but not the layer on it. The sim lane's S9-25 fresh-node test showed this.
  - A node held the tip before the peer counted more layers on it, the sim lane's cluster with kills, where every node was on one tip but some were short by layers. That is a heavier history offered and never taken (R8 B2's class). It failed on both kinds of series.
- **Consensus:** none. It asks for more data, under the ask pace. The resend is bounded by the history's length, and comes only while a peer states heavier.

### D448. Credit series round 78: an implied series' pool items are kept over a restart (S9-25, C46.4)

- **Decision:** a node keeps the credit-path items an implied series' credit pools take in (credit entries with their arrival time, pool entries, leveled layers) in one log per series, `versions/SERIES/credit-pools.log`.
  - It has the same record kinds and the same pool items log format and format number as a batch version's log (D274), with a new file name only.
  - On start, after the follow rules are applied, each record is taken in again through the engine's full checks, as an item from a peer is (`Engine.AddCreditEntry`, `AddPoolPage`, `AddLayer`).
  - A record not taken is left out, and the log is written again.
  - The engine's credit pools of an implied series are pruned on `PruneDue` and by the one-minute age drop, and the log is written again with only what they still hold (the RED-173 bound).
- **Why:** C46.4. A restarted node rebuilt an implied series' pools from the root and fell out of agreement on the credit path (#868's finding). Batch versions had kept their items since D274; implied series never had.
- **Consensus:** none. Nothing valid, weighed or selected changes: every replayed item goes through the same checks as on arrival. No wire change. No store format change: the existing pool items log format is reused, so White need not be called.

### D449. Credit series round 78: the cluster's default verdict includes the credit path (undoes D441's split)

- **Decision:**
  - `poon sim cluster` and `sandbox` give `agree`, `conserve` and `vacuous` from the credit path always, and from the pool-wide path as well with `-pool-wide` (the default).
  - `credit_agree` and `credit_conserve` are still reported apart, so a failure names its path.
  - D441's split, where the pool-wide path alone gave the default verdict, is undone.
- **Why:** S9-25's done test (C46.3). With D448 and C46.1 (#880), a node restarted from its data, or a fresh one, catches up on the credit path. `TestSimCluster`, with kills and junk, passes with the credit path in its verdict, and #868's repro agrees.
- **Consensus:** none. A test harness only.

### D450. Credit series round 78: the cross-version vectors are re-baselined under the step 3 tags (S9-12, suite lane)

- `pkg/policy/testdata/crossversion.json`'s vectors are signed under `PO-address` and `PO-witness-v1`, the tags this build uses. The file names them in a new `"labels"` field.
- `"old"` was made by a real build of `439b369`. Its `crossversion-old` program sets that build's tags to `"labels"` before judging, as D206 did. It was never hand-edited.
- `TestCrossVersion` judges under this build's tags and fails if `"labels"` differ from them.
- Every verdict is as before. Nothing flipped, so nothing went to Black (amendment 3). The file matched a real build before the re-baseline too.
- No rule, wire or stored-format change.

### D451. Credit series round 78: a displaced or pending transaction of a replaced batch version's pool is void in the engine too (S9-13, PP 6.2's last row, suite lane)

- **Rule applied.** `recheckCredits` looks at a credit through `creditLive`: `creditHome` plus "its pool's batch version is on the selected chain".
- **Effect.**
  - A transaction displaced by a pool switch inside a pool of a replaced version (still held as a rival) is sorted Void, not Carried.
  - A pending transaction of such a pool is let go when its pool is rechecked.
  - This agrees with the node's switch (`DropBatchPending`, `emitVoid`, `applyVoid` at reload) and with PP 6.2: every tid names its pool_id, which covers the batch_id.
- **Scope.** Pending set and watch only. Nothing taken, checked, weighed or selected changes. `creditHome`'s other callers (builder, holdings, settlement reads, `HoldCreditTx`) are unchanged. No new limit, no depth limit, no consensus, wire or stored-format change.
- **Tests.**
  - The fifth S9-13 property, shown to catch a broken copy that sorts by the pool's head alone.
  - A test that the node's switch and the engine's sort both void the same transaction.
  - A control on the selected chain.

### D452. Credit series round 78: superseded marks in the step 6 archive, and the audit names C46 (S9-20, pins lane)

- Under each heading G27.5 lists, `docs/archive/decisions/up-to-credit-step-6.md` gains one note line, marked as added in step 9. Entries are never cut or reworded (AGENTS.md, "Milestone end").
  - D163: superseded by D235.
  - D165: superseded by D235. Its no-cap rule stands (D115).
  - D166: superseded by D235 and D241.
  - D170: superseded in part by D235 and D228. The witness ceiling is the u64 `max_witness_size`, and the reserve id changed.
  - D171: superseded in part by D235.
  - D221: superseded by D235. The test id is `H(series_id ∥ "test")`.
  - D228: superseded in part by D235. Its ids changed; the threshold-only rule stands.
- The single-entry rules D5 (entry nonce), D6 (untagged layer hash) and D16 (empty entries) are superseded by D238. Their notes say the pool-wide path still runs until S9-03 and S9-04.
- D164 is marked "not superseded": it is in G27.5's range, but holds no variable supply rule.
- The pool-wide path's other single-entry decisions get no mark in this round, because their superseder is the pool-wide path's retirement (S9-03, S9-04): D17 (Fenwick tree), D79, D114, and D211 to D216 (entry weights on the pool-wide chase). Mark them when that lands.
- Per Black (R77 D), `docs/consensus-audit.md` names C46 as open for implied series, the built-in series included, in its Summary, in the chase and catch-up table, and in the conditions table, until C46.1 and C46.2 land.

### D453. Credit series round 78: every package has a module page naming its current types (S9-18, pins lane)

- `docs/modules/brand.md` and `plain.md` are new; neither package declares types.
- Every module page ends with a Types table: each exported type of its package with the first sentence of its doc comment, generated from the source with `go/doc`.
- `pkg/cli` `TestModulePagesNameTheirTypes` fails when a package under `pkg/` has no page, when its page does not name one of its exported types, or when a page's Types row names a type the package no longer declares.
- The two packages that share a page (`pkg/testutil` and `pkg/vectors` on `vectors-and-testutil.md`) skip the reverse check, since a row there may belong to either.
- Page prose was not rewritten. G27.3 is met as S9-18's done test words it.

### D474. Credit series round 79: C44's turned-away case runs on a small implied test series (suite lane; Black R78 D option (a))

- **The series.** `smallImpliedParams` is the testnet test copy with 8 batches of 4 pools (32 pools). It is still implied (no releases or batch versions; pools in the engine's credit pools), and a test checks that.
- **What runs on it.** `TestC46AnImpliedPoolTurnedAwayAtMaxUnplacedIsTaken` and the implied whole-step joins `C44/turned-away-at-max-unplaced/implied/*` (`creditKind.swept`).
- **Why.** The pool turned away is taken only by the sweep, which walks every implied pool at the ask pace (D446). On 1,024 pools that wait was 75 to 112 s per case and checked nothing more.
- **What stays.** Every other implied case keeps the testnet's shape. C46.2's coverage stays at both ends. The test checks the same things.
- **Times** (4 vCPU): plain `go test ./pkg/p2p` 653 s → 353 s; race 950 s → 450 to 486 s.
- No pace setting changed for real nodes; no product change.

### D475. Credit series round 79: `pushHeld` waits for the pool entry too (the TestS809 flake, suite lane)

- The layers fixture's `pushHeld` now returns only once the node holds both the credit entry and the pool entry.
- So `TestS809OfferCannotBeReplayedAtAnotherLevelOrTarget` no longer posts a bounty on a pool entry not yet taken in under load (seen once in R78's full run).
- Test only.

### D476. Credit series round 79: the whole-step test of step 9 (S9-24)

- **Decision:** `TestS924WholeStep` (pkg/cli) runs a cluster of 3 real nodes driven only through the CLI and the GUI's RPC.
  - Every `credit.*` bound is set at its floor or its ceiling with `poon policy limits`.
  - Two kinds of series: the built-in quick testnet series (implied, on a test copy with lowered floors), and an explicit open chain that also takes the issuer's rival version of batch 1, made heavier with batch layers at one node.
  - Holders claim and pay by credit, builders build credit and pool entries with layers, and every node ends on the same selection, every claimed credit at its supply, payments settled. On the explicit chain, every node also ends selecting the rival.
  - The whole matrix (two kinds, two ends, pool-wide on and off, with kills) runs in CI's long step behind `S924_ALL`. The plain run takes one case.
- Cluster nodes listen for RPC on a fixed port picked with their peer port, so a node that reloads after a release or a switch keeps its client.
- **Why:** S9-24 (step 7's lesson), Black R76 D amendment 4. A real cluster driven like the GUI is the closest test to a running network. It found S9-26 at once.
- **Consensus:** none. A test, plus a harness port choice.

### D477. Credit series round 79: S9-22's case joins the step 8 joins

- **Decision:** `step8Joins` gains "S9-22/rival-release-past-the-follow-budget". A node following batches 0 and 1 by number (4,094 pools) connects to a peer holding the issuer's rival chain (4,000 and 2,049 pools), heavier by a pool history. It takes the chain from the peer and selects the heavier version, its follows stay within the host's 4,096 sections, and its host keeps running. It runs at every step 8 floor and ceiling, with the pool-wide wire setting on and off.
- **Why:** Black R76 D amendments 1 and 4: S9-22's case joins S9-24 at the step 8 floors and ceilings.
- **Consensus:** none.

### D478. Credit series round 79: CLI reads of the pool history, layers per level, settlement and credit chain (S9-03, follows lane)

- **Decision:** These reads print the RPC replies unchanged, as JSON, for the GUI (D86, D466, D469): `poon history -credit-path -pool K` (with `-after`, `-limit`, `-rivals`, `-heads`, `-heads-from`, D384), `poon layers -level LEVEL -target HASH` (with `-pool`, `-from`, `-limit`, D385), `poon settlement -serial N -tid TID` (with `-at LEVEL -threshold W`) and `poon credit chain -serial N` (with `-from`, `-limit`). The pool-wide flags that don't apply are refused. `poon layers -entry` and the pool-wide `poon history` stay until S9-04.
- **Consensus:** none.

### D479. Credit series round 79: poon credit batch, a credit's batch and its kind

- **Decision:** `poon credit batch -serial N` prints the batch holding credit N from the node's copy of the series (with the node's releases): its serial, id, credit and pool ranges, issuer, and `kind`, which is `open`, or `closed` with its `claim_address`. While the batch waits for its release it prints `held: false` with a note. The GUI's Claim line reads this and no longer works anything out itself (GUI White S8, G9-08).
- **Consensus:** none.

### D480. Credit series round 79: poon policy build reads and sets the building choices (G9-13)

- **Decision:** `poon policy build` prints the D367 building choices with every one spelled out, defaults and bounds included (`max_for` 256, `max_list` 4,096, `rival_rules`), so a node with no `build` section shows them. Its flags (`-off`, `-credit-entries`, `-pool-entries` on/off, `-rivals RULE`, and `-for SPEC`, which replaces the list, `all` empties it) change them. With a node running, the change goes through the new `POST /v1/policy/build`, which saves node.json and reloads. With no node, it goes to node.json under its lock. The result is checked whole (`Build.validate`), and nothing is saved on an error. The form of node.json is unchanged. `settings export` carries `build` once set; a fresh node's export leaves it out (`omitzero`), and changing that is White's to decide. The choices say only what this node builds (G17.4).
- **Consensus:** none.

### D481. Credit series round 79: S9-03 first part, old names dropped

- **Decision:**
  - Dropped: the views' and watch stream's old names (`watch.OldNames`, D382), `branches` in status, and `parent` in layers. GUI White confirmed G9-01.
  - Dropped: `poon series release|batches|add-release`. GUI White confirmed G9-09.
  - Dropped: `-entry` on `poon bounty post`. GUI White confirmed G9-11 in #908. The RPC's `entry` stays until S9-04.
  - Added: `poon batch sign FILE -batch K`, beside the BATCH file form.
  - The batch rows of `batch list`, `batch check` and `series info` print the new range names beside the old ones until the GUI's Crypto view moves (D382's pattern). A table shows only the new names.
  - `TestDocsNameRealCommands` skips "(a record)" sections and refuses a dropped name or flag outside the record paths.
  - Kept for now: `poon layers -entry`, until G9-14 or S9-04. `poon address` keeps the pool-wide default while the GUI's History view still runs it with pool-wide flags; that backlog row stays open with its condition.
- **Consensus:** none.

### D482. Credit series round 79: overview pages in credit-series terms; format 2 and variable supply become records (S9-17, G27.2)

architecture.md, cryptography.md, running-a-node.md, security.md, roadmap.md and glossary.md are rewritten so that none names a retired object (ledger, mint, part, branch, parent) as current. Architecture maps the credit path and marks the pool-wide path as running until S9-03/S9-04; cryptography lists every credit-series hash with its `PO-` tag and keeps the pool-wide entry hash as a marked last row. `encoding-variable.md` is folded whole into `encoding.md` as a section headed "(a record)"; `variable-supply.md` and `gui-variable-supply-plan.md` are replaced by `docs/batches.md`, which keeps both whole as record sections. A section whose heading says "(a record)" keeps the ids and names it was written with: `TestDocsPrintBuiltIDs` skips it to the next heading of the same or a higher level. No content is lost; the PR maps each section to its new place. Docs only; no consensus, wire or format change.

### D483. Credit series round 79: guides, FEATURES, README in the new words (S9-19, S9-21; G27.4, G27.6, G27.7)

The headless and GUI guides say "rival history" for a branch and "previous entry" for a parent; the `-parent` flag, the GUI's Parent field and the `PARENT`/`BRANCHES` columns keep their literal names, explained in the new words. The GUI guide's changes are words only (listed in the PR for GUI Grey). The headless command reference and FEATURES name `poon batch new|sign|check|info|list|add`, not the old `series release|batches|add-release`. FEATURES wording is updated with no status cell changed. README's design in brief describes batches, credit ids, credit entries, pool entries with the head root and leveled layers. AGENTS.md and CONTRIBUTING needed no change; the privacy rule stays vague.

### D487. Credit series round 79: a batch layer counted is told to peers by its version's release (S9-26)

- **Decision:**
  - A node that counts a batch layer, from the RPC or a peer, pushes that version's release again (type 14), once per version per second (`batchLayerPushDelay`).
  - A batch layer itself is never pushed: a leveled item names a pool, so it goes only by a layers ask.
  - A push of a held version asks the pusher for that batch's versions when two or more versions of it are held. It uses `askDropped`'s one-open-ask-per-batch rule, and an answer to a versions ask starts none.
  - No new message.
- **Consensus:** none. Selection reads no stated weight.

### D488. Credit series round 79: batch layers asked for every version taken or stated heavier (S9-26)

- **Decision:**
  - Every rival taken has its batch layers asked of its sender. With the first rival of a batch number, the held version's layers are asked too.
  - A held version a versions reply states heavier than its own `From` here has its batch layers asked.
  - A layers reply's pages go on past batch layers already held, while a page of only held ones starts within the layers counted here.
  - Each layer brought is checked in full and counted like any other (C9, C46: nothing refuses a heavier checked history).
  - An implied series has no batch versions or batch layers, so this does not apply to it.
- **Consensus:** none.

### D495. Credit series round 79: the owner's W-51 answer, pre-tag compatibility paths go at the first tag

- **Decision (the owner, 2026-11-29, W-51 option A):** the first public tag keeps no pre-tag compatibility path. Releases stop travelling as types 14 and 19 by the retire plan's step 2, and the tag sets a `credit-items` floor.
- **What it unblocks:** S8-20's rest, carried as S9-23. S9-23 moves from "waits" to open and is scheduled for R80 A. Its done test is the S8-20 one: a peer below the floor is refused at the hello with a clear log reason, not kept and half served (Black, CREDIT-ROUND-44D, retire plan note 1), and every release still reaches every peer at the floor.
- **Who reviews:** it changes the wire, so Black and White are in that round's Part D.
- **Consensus:** none by itself. Which peers a node talks to changes, and what is valid or heavier does not.

### D496. Credit series round 80: the versions check, a paced ask that never ends (C47.1)

- **Decision:**
  - Each round of the weight check, every peer following a series with batch versions is asked for the versions of one batch number of which two or more versions are held, in rotation per peer.
  - The ask goes through `askDropped`: one open per peer and batch number, under the ask pace.
  - Its stated weights start D488's batch layers asks again.
  - It goes on while the batch is forked here. It is a pace, not an end.
  - No new message and no new setting (it runs at `CheckEvery`).
- **Consensus:** none. Asks only; selection reads no stated weight (C47.4).

### D497. Credit series round 80: a batch layers ask is never dropped (C47.2)

- **Decision:**
  - A batch layers ask that goes stale after `askTTL`, is refused, or finds the wants queue full is asked again.
  - The wait is 1 s at first and doubles up to 16 × `askTTL`, where it stays.
  - It is never dropped while the version is held and the peer is connected. An answer starts the wait again.
  - A sent batch layers ask schedules a pump at `askTTL` + `askRetry`, so it is found stale with nothing else pumping.
  - Each ask, retried or not, pages from 0 (RED-220's terms stay open).
- **Consensus:** none.

### D498. Credit series round 80: the credit-items floor; a peer below it is refused at the hello (S9-23, suite lane; W-51 = A, D495)

- **The floor.** `wire.CreditItemsFloor` = 11 (`WeightAskVersion`), the version this build lists. Every later version only adds kinds this build serves, and W-51 drops pre-tag paths, so the floor is this build's own version. 7 (type 84) would leave the checks for 8 to 11 alive for no build run after the tag.
- **The refusal.** The handshake, inbound and outbound, refuses a hello that lists no `credit-items` or one below the floor. The log says `peer below credit-items 11: upgrade`. There is no tracker mark and no flag: the refusal comes before the tracker hears of the link, and the peer is never kept or half served.
- **D186 term 3 narrowed.** "Nothing is gated on what a hello claims" now has one exception: the floor. A hello that claims the floor and lies is still never trusted beyond that. Everything is still weighed and checked as before (`TestHeavierWhateverTheHelloClaims` still passes).
- **Dead checks.** All feature version checks at or below 11 are now always true for a kept peer. They are listed in this PR and can go in one later change with taking 14/19.
- **Raising the floor** is a wire change for WHITE-001.

### D499. Credit series round 80: no release is sent as 14 or 19; taking them stays (S9-23, suite lane)

- **Sending.** The write loop turns every release into 84 (mark 0 push, mark 1 answer) for every peer. The `batch84` peer field is gone. The batch-of answer always names pools by number (mark 2).
- **Taking.** Taking 14 and 19 is unchanged. No kept peer's build sends them. They go with the retire plan's step 3, together with the dead checks.
- **Test helpers.** Raw peers in tests are raised to the floor (`atFloor`). A test written for a peer below 7 reads 84 back as 14/19 (`unbatch`). `dialBelowFloor` dials with exact features for refusals. Tests that checked a below-version behaviour now check the refusal. No test was skipped.

### D500. Credit series round 80: credit-path forms of the pools, unspent, tx and pending reads (S9-03, GUI R17)

A node that builds only on the credit path shows nothing in the pool-wide views. Each gets a `-credit-path` form, as `poon address` and `poon history` have, printing the node's JSON: `poon pools -credit-path` (`GET /v1/credit/pools`, a page of the series' pools with each selected pool history's tip, height and weight and its pending count, 64 rows by default, at most 1,024, each costing its history's branches, never its length), `poon unspent -credit-path -serial N` (`GET /v1/credit/holdings`), `poon tx -credit-path -serial N TID` (`GET /v1/credit/tx`, the settlement read with whether the node holds it and its bytes), and `poon pending -credit-path -pool K | -serial N` (`GET /v1/credit/pool/pending`, bounded by the series' pending limit, or `GET /v1/credit/pending`). The routes are GETs (view token) and read only checked state; every input is a hash, a serial or pool the series has, or a bounded page. Read-only: no consensus, wire or format change.

### D501. Credit series round 80: the address read defaults to the credit path; the layers read drops its entry flag (S9-03)

`poon address` reads by credit (D390) unless `-credit-path=false` is given; `-credit-path` stays a no-op until the GUI drops it. The pool-wide read stays behind `-credit-path=false` only for the pool-wide tests, and goes with S9-04. `poon layers -entry` (and the positional `poon layers HASH`) is dropped; `poon layers -level` is the read. `GET /v1/layers` stays until S9-04. Closes backlog row "S8-19: poon address defaults to the credit path".

### D502. Credit series round 80: poon tx -credit-path prints the transaction and finds its credit (S9-03, GUI R17)

`GET /v1/credit/tx` (D500) gives the transaction as pool-wide `poon tx` does (`watch.Tx`, bytes in hex as `raw`), replacing the hex string it gave in #929. With no serial the node finds the credit holding the tid: the pending set's index by tid, then, per held pool of every batch version, one lookup in the indexes kept for layers (the pool history's transaction targets and the pending credit entries' tids), reading only the entries that hold it. Nothing found: `held` false, level `none`. Read-only: no consensus, wire or format change.

### D503. Credit series round 80: the default build is on the credit path (S9-27, sim lane)

`POST /v1/build` and `poon build` with no subcommand build the next credit entry of each credit of the pool with pending transactions (at most 64, lowest serial first), then the pool's next pool entry naming them (`node.BuildPending`). The reply is `credits` and `pool_entry`. `pool_wide` / `-pool-wide` builds a pool-wide entry, the older style. `previous`, `txs` and `-parent` need it. The pool-wide client methods send it. Nothing a node takes changes.

### D504. Credit series round 80: the default work is on the credit path (S9-27, sim lane)

`POST /v1/work` and `poon work` with no `-level` grind a pool-entry layer, on the pool entry named or on the pool's selected pool entry (`engine.SelectedPoolTip`), and reply with a `LeveledReply`. `pool_wide` / `-pool-wide [-entry H]` is the older style. `-entry` without it is refused.

### D505. Credit series round 80: tip targets, and grind on the credit path (S9-27, sim lane)

No target on `/v1/work/leveled` and `poon work -level` (or `-target tip`) is the selected tip at the level: the pool's selected pool entry, or with `credit_serial_id` / `-serial` the credit's head. A transaction always names its tid. Grind jobs with `tip` or `pending` and no level run on the credit path (credit and pool entries; pool-entry layers on each followed pool's tip), node.json's included. So does level `pool-entry` with target `tip` and no `pool_id`. `pool_wide` (`poon grind start|run -pool-wide`) is the older style and is not a node.json field. `poon sim cluster` and `poon sim sandbox` default to `-pool-wide=false`.

### D509. Credit series round 80: a chase's wait resets on any gain of the pool's weight

- **Decision:** A credit chase keeps the pool's computed weight from its last ask. When it is next due, a gain since then, by any item or layer (a page of layers only too), resets its doubling wait to one check. A chase whose pool gains nothing still doubles to `ccGapMax`. RED-200's reset on a new pool entry is kept.
- **Consensus:** none. Asks only (C5, C7, C47.4).

### D510. Credit series round 80: a restarted node is weighed into its peers' layers at once, not at the regular check (sim lane, in-round)

- **Decision:** When a peer pushes a pool entry this node already holds (a connect tip to a node that restarted), the node weighs that peer for the pool, once per pool per connection (up to `maxTips` pools; an ask with no room is tried on the next such push). A heavier answer starts the chase and the D447 layered refetch at once. A lighter answer whose pushed tip is the node's own selected tip, at a different weight, means the peer counts other layers on the same history, so the node asks that peer for the history from the pool root with layers, once, with no weight to beat.
- Data a node took by asking is still not passed on (FW 8), so a node that catches up by asking and ends up heaviest is found by its peers' next regular check. `TestSimCluster`'s settle is 90 s for that reason, and it checks credit entries and leveled layers with the pool-wide path off.
- `poon sim sandbox -pay-to` picks holdings from the credit path it builds (it read the pool-wide view, which never moves at the credit-path default).
- Fixes main, red since #932 (the cluster's credit-path default; `TestSimCluster` and `TestSandboxJoinAndPayTo` are skipped under `-short`).
- **Consensus:** none. Node behaviour only: no wire, stored-format or setting change.

### D511. Credit series round 80: layered searches start near the tip and go back a segment at a time; a finished one is not repeated on a reconnect (RED-221, BLUE-100)

D447 and D510 asked a peer for a pool's whole history with its layers from the pool root, on every connection where two nodes held the same tip at different weights, and again on each reconnect. Now a layered search starts 64 pool entries before this node's tip and pages to the peer's end; each next segment starts twice as far back and pages up to where the one before started. It ends only when this node counts the peer's stated weight (D447) or a segment that started at the pool root is done (D510, which has no weight to reach). A segment that brings nothing never ends it (Black B1). The host keeps a mark per (address range, series, pool): a search that finished clean (nothing new, weight unchanged) is skipped for the same stated weight for eight check intervals; one that did not finish, or another stated weight, searches again (B2). It is node policy only: every layer is checked and counted as before, nothing valid, weighed or selected changes, there is no wire change and no depth limit, and the regular check and the C44 sweep still weigh every followed pool (C9, C44, C46).

### D512. Credit series round 81: the default stops the pool-wide pushes and finders, except what only that path carries (S9-04, sim lane)

At the default a node pushes no pool-wide notice (13) and no pool-wide entry or layer (11, 12). The two finders D419 kept (the connect sweep's weight ask and the regular check's every-tenth-round ask) are held to poolWideAsk like every other pool-wide request. It keeps taking 11 to 13 and answering 20 to 28 (the floor rule), and pushes transactions (10) as before (D404). Exception (C9): a rival claim is still a pool-wide entry (claim or build with a chosen parent, D161), and nothing on the credit path builds on an earlier credit head. So the default still pushes, and passes on, what only the pool-wide path carries: every pool-wide entry and layer the node built itself (only on an older-style request); a pushed pool-wide entry that is not a plain extension of its selected history (a rival kept lighter, or one that moved it to another history), or the first entry of a pool's pool-wide history; and layers on an entry carried so (a bounded set, 4,096). An older-style node's plain extensions are not passed on: peers holding the history ask for them. Node behaviour only: no consensus, wire, stored-format or setting change. A credit-path rival claim is S9-28 (later).

### D513. Credit series round 81: S9-24's last clause, and the simulator's workload (sim lane)

"No node sends a pool-wide type" is checked in the step 8 whole-step joins on a host counter of pool-wide pushes and requests written (11 to 13, 20 to 28; answers kept by the floor rule are not counted): every node at the default ends with none. Cluster nodes expose no wire counter and run the same default. The in-process simulator (sim load, partition, attack, sizing, churn) stays the older-style model, marked so in its help and docs/simulation.md: what it measures is weight deciding between histories, the same rule on the credit path, and the credit path runs on real nodes in cluster and sandbox and in pkg/sim's S9-05 scenarios.

### D514. Credit series round 81: GET /v1/layers and bounty post's RPC entry are kept past S9-04 (sim lane)

No GUI view or command reads /v1/layers since S9-03 (D501), and the Website exporter does not call it. But under D512's exception the pool-wide path still carries rival claims and other older-style builds: /v1/layers is the only read of a pool-wide entry's layers, and bounty's entry is how others grind a rival claim. Both go with a credit-path rival claim (S9-28) or at the first tag (W-51 option A, D495).

### D515. Credit series round 81: the other feature floors (W-71, suite lane)

`wire.Floors` is credit-items 11 (D498) and `scope5`, `discovery5`, `scope-lists` and `layers-by-arrival` at version 1. The handshake, inbound and outbound, refuses a hello missing any of them, with the log reason `peer below <feature> <version>: upgrade`, no tracker mark and no flag. Refusing rather than dropping the gates: every build since these features came lists them, refusing makes every "not listed" path unreachable with one rule, and a peer is never written a form it did not ask for. `entry-weights` stays optional (`p2p.no_entry_weights` is a node setting). The gates the floors made always true stay for now and go with the pool-wide path's retirement or step 3's second part. D186 term 3: the narrowing of D498 now covers the floor list; which peers a node keeps changes, what is valid or heavier does not.

### D516. Credit series round 81: the retire plan's step 3, first part (suite lane)

A message 14 or 19 is no longer taken: it is ignored like an unknown type (not an offence; the link stays), and its number is never reused. Internally 14 and 19 remain the in-memory forms of 84's marks 0 and 1. The credit-items version checks at or below the floor are removed (`canAsk`, `canAskBatch`, `canAskLayers`, `canExtend`, `canWeigh`, the unmarked-answer inference, the plain versions reply, the one-by-one entry answer, and the parts and W-53 checks). A release that holds a pool asked of a peer but comes unmarked is now always a push (C17, D284): every kept peer marks its answers. Taking 11 to 13 is unchanged (S9-04 and later). No test skipped; two internal benchmarks of the removed inference path are retired with their reason.

### D517. Credit series round 81: a rival pushed during catch-up is kept and taken after the chain (follows lane)

The explicit-chain worker keeps the releases held below the batch it is taking, up to 64 per run, instead of dropping them. Once the chain is in, it takes each one it does not hold as a rival, with the full checks; a bad one marks the sender as before. A release whose check finds the batch taken meanwhile (`ErrOtherVersion`) is taken as a rival when explicit, otherwise ignored; it is not an offence. Consensus: none; it takes only through the existing rival path.

### D518. Credit series round 81: the tip is passed on again after a catch-up raised its weight (follows lane)

When a layered search finishes or a credit chase is dropped as caught up, and the pool's weight rose since it started, the node passes its tip pool entry on through the push budget, once per pool per raise (it needs a weight above the one last re-sent). D510's weigh mark becomes once per pool per 10 s (`tipWeighAgain`) instead of once per connection, so a re-sent tip is weighed. Consensus: none; pushes and asks only.

### D519. Credit series round 81: the pool-wide path's other single-entry decisions marked superseded (pins lane)

D17, D79, D114 and D211 to D216 get the note line D452 gave the others: superseded by D503 to D505 and D512, since a node builds and works on the credit path by default (S9-27) and pushes pool-wide data only for rival claims and other older-style builds, with no notice (S9-04). The pool-wide history they govern grows only from those and an older-style node's data, which a node still takes. Each note names the credit path's counterpart (D249, D250, D252, D340, D341, D514). The entries are unchanged.

### D520. Credit series round 81: the docs for S9-04 and S9-27 (pins lane)

Architecture, wire, running a node, the headless guide and the consensus audit say that at the default the pool-wide path pushes only a node's own older-style builds, pool-wide rivals and a pool's first entry, with their layers and no notice, so a rival claim still reaches every node until a credit-path rival claim exists (D512, S9-28); that it asks only where it already has data; that the commands build and work on the credit path (D503 to D505); that C47 is met (D496, D497); and that a restarted peer is weighed at once (D510, D511). GET /v1/layers and bounty's entry are described as kept (D514). Docs only.

### D521. Credit series round 81: layered search marks are keyed on what this node holds, never on the weight a peer states (RED-222, BLUE-101)

D511 skipped a repeated layered search only for the same stated weight, which the peer chooses, so with D518's weigh every 10 s a peer stating a new weight each time got a search to the pool root every 10 s per pool. Each branch now has its own mark per (address range, series, pool). A skip needs the last search finished, less than `layerSearchFor` after it started, and this node's selected tip and own weight as that search left them; a raise of this node's weight or a tip move always searches again. D510's branch is then skipped if that search was clean, whatever is stated; the heavier branch (D447) if it ended without this node counting the stated weight, whatever is stated now, or if it reached it and the peer states no more. A stated weight may reopen a mark but never holds a skip, and a skip never refreshes a mark, so it lapses on time: a pace, never a stop (Black R1 to R4). Only the layered search is skipped; the chase, the asks, the regular check and the C44 sweep are unchanged, and B1's segments still go to the goal or the pool root. Node policy only: no wire change, nothing valid, weighed or selected changes, no depth limit.

### D522. Credit series round 82: a rival claim on the credit path (S9-28, sim lane)

`poon claim -parent HASH|root|before-claim` builds a credit entry holding the claim on the credit's root, and a pool entry naming it on the parent: a pool entry hash, the pool root, or the parent of the selected pool entry that names the credit's claim. `-pool-wide` keeps the older pool-wide form (D161). `POST /v1/build` without `pool_wide` takes `previous` with `txs` (one credit) for the same build, and replies `PendingBuildReply`. Node `BuildCreditOn` builds both items, takes them in through `AddCreditEntry` and `AddPoolPage`, and passes them on as types 15 and 16. Engine builder hook `rival.go`: `BuildCreditEntryOn`, `BuildPoolEntryOn`, `CreditHeadAt` and `BeforeClaim`; the head table at a parent is replayed from the held pool entries, and nothing held changes. Step 0 (Black's term 1) found no rule beyond the design documents: the credit entry and pool entry designs, PO, D248/D257 and G3.6 already take and select such a rival (`TestS928ARivalClaimOnTheCreditPathIsTakenAndSelected`). Node behaviour only: no consensus, wire, stored-format or setting change.

### D523. Credit series round 82: a credit-path rival claim reaches every node (S9-28, sim lane)

In a line at the default with no regular check, a rival claim built at one end reaches the other by push. A fresh node, and one holding only the other claim, take it by asking once it is heavier. It is kept while lighter and selected once heavier, by layers at its pool entry or credit entry. Pruned, it is fetched again with its layers on the credit path only. No pool-wide type is sent (D513's counter stays 0). Black's terms 2 to 5 are tested, joined to the whole-step test on both kinds at the floors and ceilings, with the pool-wide path on and off.

### D524. Credit series round 82: what stays until the tag's floor (S9-28 term 6, sim lane)

D512's exception, `-parent`'s pool-wide form (only behind `-pool-wide` now), `GET /v1/layers` and bounty's RPC `entry` all stay until the first tag's floor (W-51 A, D495), because nodes still take 11 to 13: an older-style or `-pool-wide` rival claim must still reach every node (C9), and must be readable and offered on. None is needed for a rival claim at the default any more. Each goes with types 11 to 13.

### D525. Credit series round 82: RED-219 is met by BLUE-100 and BLUE-101 (follows lane)

RED-219 closes with no new code: D511's segmented search and D521's held-state marks meet Black's R78 D terms. A partial search is never counted done. A finished search whose stated weight was not backed is skipped inside the bound whatever the peer states; a search that reached its goal runs again only for a higher stated weight; segments go on to the root. The mark's lapse after 8 checks (B2, R4) is the accepted pace. Shown by `TestRED219ADueChaseDoesNotPageTheHistoryEachTime`, which fails on the code before D511. Consensus: none.

### D526. Credit series round 82: condition waits in two timing-sensitive tests (follows lane)

`TestD413StrandedCreditOnlyPaymentIsResent` waits until the node has let go of every raw peer before it strands the second payment, and checks that the payment is stranded (the cause of its failures: the payment went to a peer whose close was not yet seen). `TestC29ARegularCheckOutlastsDroppedReplies` waits first for the peer to be asked past its dropped replies (bounded by the chase's doubling schedule), then for the selection. What each test checks is unchanged. Tests only.

### D527. Credit series round 82: a CLI command and RPC form that add a batch layer (suite lane)

`poon work -level batch -target ID` grinds a batch layer on batch version ID (from `poon batch list -versions`) in the running node, through `POST /v1/work/leveled` at level `batch`, which no longer refuses it. A batch layer names no pool or credit, so `-pool`/`-serial` are refused with it; a batch has no tip, so a target is required. The node checks the target is a batch version it holds, grinds the strongest layer at or above the series' minimum layer strength in the tries or time given, and takes it in as `POST /v1/batch/layer` does: counted, kept in `batchlayers.log`, passed on. A target not held, or a layer that does not count, is `conflict`; an implied series is `not_found`. The reply is `LeveledReply` with `switched` and a new `reloading`, as in `BatchLayerReply`. Which batch layers count, their bytes and the route a peer's layer takes are unchanged; no consensus, wire or stored-format change, and no new setting.

### D528. Credit series round 82: the whole-step test's batch layers go through the CLI (suite lane)

`TestS924WholeStep` makes the rival version heavier with `poon work -level batch` on node 2, run through the CLI, in place of a layer handed to `POST /v1/batch/layer`, so S9-24's "driven only through the CLI and the RPC the GUI uses" holds for batch layers too; `/v1/batch/layer` stays covered by its own tests. `gui/e2e/parity.mjs` leaves `work -level batch` to the terminal (`LEFT_OUT_CHOICES`) until the GUI's Add a layer offers level batch.

### D529. Credit series round 82: the docs for S9-28 (pins lane)

Architecture, wire, the consensus audit, the grind guide, bounty, glossary and cryptography say that since S9-28 a rival claim at the default is built on the credit path (D522), pushed, passed on and asked for like any credit-path item (D523), and that D512's exception now carries only older-style data: a node's own `-pool-wide` builds and rival claims, a pool-wide rival or first entry passed on, and their layers. That, `-parent`'s pool-wide form, `GET /v1/layers` and bounty's RPC `entry` stay while nodes take types 11 to 13, until a tag sets a floor (D524). The audit adds no condition: C5, C7 and C9 hold for a rival claim on the credit path alone. Docs only.

### D530. Credit series round 82: where each whole-step term is shown (pins lane)

The step 9 list's "Whole step (for Black)" gains a "Where each whole-step term is shown" list naming, for each bullet, the tests and PRs that show it, so Black's milestone check reads one place. Evidence only; status cells stay the lead's. Docs only.
