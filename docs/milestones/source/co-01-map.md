# CO-01: map of the pre-Credit-series paths

## Summary

This map is item CO-01 of the "Credit-series only" milestone (D596, D597). It lists every place in the repo that exists only for the pool-wide path or another prototype form, gives each a verdict, and names the item and milestone that removes it. Black reads it in R89 D before any removal it marks "Black reads". It was written on `main` after the R88 handover notes (dd59ec5).

**What it found.** There are 1,220 hits of `git grep -i 'pool.\?wide'` in 225 files (archives left out). 427 are records: decisions, the changelog, milestone lists, reviews, findings and proposals, which say what happened and are kept. The other 793 hits are current code, tests, docs and GUI, and all of them go. Nothing found serves a Credit-series rule.

**The size changes the plan.** The pool-wide path is more than a wire path. The engine still runs the pool-wide history (`pkg/history`, 4,684 lines, imported by 23 non-test files), the pool-wide entries (`pkg/entry`, 743 lines) and the pool-wide pending pool. The credit path leans on that pool today: a transaction is added there first, and `lacksInputs`, `creditSync` and `pkg/node/creditpending.go` work around it. Taking that out is a refactor of the engine with stored-format changes, not a removal. So the milestone is split in two (D597):

- **Credit-series only 1 (this list):** close every way pool-wide data enters or leaves a node: the wire, the policy and job switches, the builds, the RPC, the CLI, cluster and sandbox, the tests and docs for those, and GUI. About three working rounds (R89 to R92).
- **Credit-series only 2 (`credit-series-only-2.md`):** the engine core (`pkg/history`, `pkg/entry`, the pool-wide pending pool), the simulator's older-style model, the last docs, and the final check. At least three working rounds. Its list is final only after milestone 1 ends.

## Verdict key

| Verdict | Meaning | Milestone |
| --- | --- | --- |
| K-REC | Keep. A record (decisions, changelog, milestone lists, reviews, findings, proposals, backlog, team-system) says what happened, not what the node does | none |
| CO-02 | Wire and network: types 11 to 13, 20 to 28 and 40 to 54 no longer sent, taken or answered (14 and 19 stay as a batch's in-memory forms, RED-223) | 1 |
| CO-03 | Test-only switches (`SetNoPoolWide`, `SetPoolWideAlways`) and the grind job's `pool_wide` field | 1 |
| CO-04 | CLI builds and reads: `-pool-wide`, `-parent`'s pool-wide form, `-credit-path=false`, layer `-entry` | 1 |
| CO-05 | RPC: `GET /v1/layers`, bounty's `entry` and pool-wide layer offers, `pool_wide` on `/v1/build` and `/v1/work` | 1 |
| CO-06 | A test of a removed path: removed with it, or moved to the credit path, with an inventory row in the same PR. "CO-06 with CO-0N" means it goes in CO-0N's PR | 1 |
| CO-07 | Current docs: they describe the Credit-series node only | 1 (surface), 2 (engine) |
| CO-08 | GUI (GUI team, through the coordinator, after CO-04 and CO-05) | 1 |
| CO-10 | Simulator's older-style model (D513) and `poon sim` | 2 |
| CO-11 | `poon sim cluster -pool-wide` and `poon sim sandbox -pool-wide` and their report field | 1 |
| CO-12 | Engine core: pool-wide history, entries and pending pool, and the comments that describe them | 2 |

## Wire types (CO-02)

`pkg/p2p/nopoolwide.go`'s `poolWide()` already names the whole set. Every one goes except 14 and 19: on the wire a release travels as a batch (84) to every peer at credit-items 7 or higher (D328), and `dispatch` already ignores a raw 14 or 19 (D516), but inside the node 14 and 19 are the batch's in-memory forms, and the answer accounting keys on them (RED-223, below).

| Type | Name | Verdict |
| --- | --- | --- |
| 11, 12, 13 | entry, layer, notice | remove (D524's list) |
| 14 | release (pushed) | **keep** as 84's in-memory form of a pushed release (RED-223). Off the wire already (D516); CO-02 may rename it to an internal batch kind but must keep it distinct from 19. Black reads |
| 19 | answer-release | **keep** as 84's in-memory form of an answer (RED-223), same terms as 14. Black reads |
| 20 to 28 | the pool-wide requests | remove (Red's question, R88) |
| 40 to 54 | their replies | remove |

Kept, as the credit path: 1 (hello), 10 (transactions, D404), 15 to 18 (credit entry, pool entry, leveled, credit ask) and the credit-path types from D516's list. The numbers removed are never reused (D516, Black's ask). Each type removed answers as any unknown type, at the cheapest point (Red tests this).

**What still carries each item (Black's ask 3).** Every removed finder or send path is covered by a credit-path ask:

- The connect sweep's weight ask and the regular check's every-tenth-round ask (the D419 finders) are replaced by the C44 credit sweep and the versions check (D496).
- `poolWideAsk`, and the pool-wide pushes `carried` keeps (D512's exception), are covered as follows. A rival claim travels as types 15 and 16 since S9-28 (D522). C9 on the credit path alone (S9-28 terms 2 and 3) is shown in CO-02's PR.
- Layers on a pool-wide entry (12, 24, 27, 28) are replaced by batch layers (D488) and leveled items (17).
- A release on the wire (14, 19) is replaced by the batch (84, D328). The in-memory forms stay (RED-223).

Removal is only where every item keeps another path. After CO-02 and CO-04, no node makes a pool-wide item, so CO-12's stores receive nothing new.

## Symbols and settings (CO-02, CO-03)

- `pkg/p2p`: `nopoolwide.go` (whole file); `poolWideAsk`, `notePoolWide`, `carried`, `pushPoolWide`, `showedPoolWide`, the D419 finders in `sweep.go` and `chase.go`, the counters `poolWideOut`, `poolWideIn`, `poolWideSent` and `poolWideIdle` in `host.go`, the 11-to-13 branches in `forward.go` and `peer.go`, and the codecs for 11 to 13, 20 to 28 and 40 to 54 in `pkg/wire` (not 14 and 19: see the keep list below). `wire.Floors` and the hello features list only what the credit node speaks. White checks the bytes.
- There is no node.json pool-wide key. The pool-wide switches are test-only Config fields (`noPoolWide`, `poolWideAlways`) and go with CO-02. Under D597, CO-03 is therefore the grind job's `pool_wide` field (`pkg/grind/jobs.go`) and the comments in `pkg/nodepolicy`. A job file that still holds `pool_wide` takes the generic path: an unknown key in a job refuses that job (W-64, strict jobs), with no special message. White reads it as a stored-format change.

## Keep list: what the credit path runs on in the files CO-02 trims (RED-223)

A file named here loses its pool-wide parts in CO-02, but these symbols stay (moved into a credit-path file in CO-02's PR before the rest of the file goes, or left where they are). Each keeps its tests unchanged, with an inventory row saying it stays.

| Where | Kept symbol | Why (Credit-series rule it serves) |
| --- | --- | --- |
| `pkg/wire` | `TypeRelease` (14), `TypeAnswerRelease` (19), `IsRelease`, the release body codec | `wire.FromBatch` turns each incoming 84 into a 14 (pushed) or 19 (answer) and `wire.AsBatch` turns them back on the way out (`batch.go`, `peer.go` send path); `batchask.go:273` builds a 19 for each version a batch answer carries; `sendlater.go:66` keys on them. When `nopoolwide.go` goes, its 14/19 case must not move into the unknown-type path: a 14 or 19 made from an 84 is still taken |
| `pkg/p2p/peer.go` | `dispatch`'s release branch and `budgetKind`'s `IsRelease` case | A pushed release is charged to the entry budget unless `takeAnswerCredit(now, m.Type == wire.TypeAnswerRelease)` lets an answer through (C15, D278) |
| `pkg/p2p/creditask.go`, `release.go` | `takeAnswerCredit`, `takeMark` and the `TypeAnswerRelease` mark in `release.go` | An answer is "taken as requested" only when it is a 19 (C17, D284) |
| `pkg/p2p/chase.go` | `partsDir`, `diskSpace`, `partsRoom`, `errPartsSpace`, `WaitDisk` | `creditpart.go` writes a large credit item's parts with `os.CreateTemp(h.partsDir(), …)` and refuses when `partsRoom` fails (the parts reserve, RED-022 condition D124, RED-197); `WaitDisk` is read by `rpc/metrics.go` and `poon doctor`. The parts directory (`daemon.PartsDirName`, `Config.PartsDir`) stays |
| `pkg/p2p/chase.go` | `peerByID` | Used by `extension.go`, `itemchase.go`, `retakeprobe.go` and `weightask.go` |
| `pkg/p2p/serve.go` | `maxWhole`, `frameRoom`, `chunkRoom`, `capTo` | `maxWhole` bounds `PartsOver` (`host.go`) and `joinInMemory` (`creditpart.go`) and the send path's frame check (`peer.go`); `capTo` and `frameRoom` size peer-list discovery replies (`discovery.go`) |
| `pkg/p2p/serve.go` | `partsCache` (`partsCacheBytes`, `partsCacheFor`) | Held by `host.go` (`encoded`); keep while any credit item is served in parts, else it goes with the pool-wide serve path. CO-02's build decides |

**How CO-02 finds the rest.** These rows come from reading and `grep -w`, which is noisy for short names. CO-02's PR lists every symbol in a removed file or part that a kept file calls, one row each (Black's term 3). Before writing it, delete the pool-wide parts of each trimmed file, build (`go build ./... && go vet ./...`), and give each "undefined" error a row here: keep (with the rule it serves) or remove with its caller. Do the same for `forward.go`, `sweep.go`, `hints.go` and `host.go`.

**Tests that stay as they are (C15, C17, parts reserve).** Any test calling `takeAnswerCredit` or checking that an unasked release is charged; a peer pushing 2,000 unasked releases as 84 mark 0 is charged to the entry budget and dropped over it; after a batch-of ask, answers as 84 mark 1 are not charged and are noted as answers; a large credit item pushed in parts below the disk reserve is refused and shows `WaitDisk`. All run unchanged before and after CO-02.

## Builds, RPC and CLI (CO-04, CO-05, CO-11)

- `poon claim -pool-wide -parent`, `poon build -pool-wide [-parent]`, `poon work -pool-wide [-entry]` and `-credit-path=false` on holdings reads (`pkg/cli/node.go`); the grind CLI's `-pool-wide` (`pkg/cli/grind.go`). A removed flag is a plain unknown flag (D597, Green's question).
- RPC: `pool_wide` on `/v1/build` and `/v1/work` and the client's `Build`, `Work` and `BuildParent` forms (`rpc.go`, `client.go`, `creditbuild.go`); `GET /v1/layers` (`view.go`); bounty's `entry`, `KindLayer` and the `pool-wide` level name (`rpc/bounty.go`, `pkg/bounty`). An offer list keeps only leveled kinds. GUI-facing: tell the coordinator before merging. White reads.
- `poon sim cluster -pool-wide` and `poon sim sandbox -pool-wide`, `ClusterReport.PoolWide`, `poolWideAgree` and `poolWideHoldings` (CO-11, new by triage).

## Tests (CO-06)

There are 67 test files with hits. The heaviest are `p2p/s819_test.go` (25), `d419_test.go` (21), `s928_test.go` (18), `export_test.go` (17), `c46_test.go` (17), `cli/s924_test.go` (17), `step8whole_test.go` (16), `cli/s927_test.go` (14), `rivalclaim_test.go` (13) and `c43_test.go` (12). Each goes in the PR of the path it tests.

- A test of the pool-wide path alone (S8-19's switch tests, the D419 finder tests, `orange029_test.go`'s `SetPoolWideAlways`) is removed, with an inventory row.
- A matrix that runs pool-wide on and off (S9-24, C43, C44, the step 8 joins, `orange079_test.go`'s `O79_NOPW`) keeps its credit half. It runs at every floor and ceiling, with S9-28, C18.2 and `TestOrange083Adoption` in the same run (Black's ask 4).
- `.github/workflows/ci.yml` names pool-wide in 2 lines; `scripts/checks.sh` mirrors it (`TestDocsChecksScriptMirrorsCI`).

## Engine core (CO-12, milestone 2)

`pkg/history`, `pkg/entry`, the pool-wide pending pool in `pkg/mempool`, and the engine paths that keep them in step with the credit path: `creditSync`, `lacksInputs`, `HandleTx`'s pool-wide Add, `AddCarried`, `Holdings` from the pool-wide path, and `pkg/node/creditpending.go`. Also `pkg/node/switch.go`'s pool-wide pools and the comments in `credit`, `creditpool`, `poolentry`, `poolhist` and `layer`.

This work changes what a node stores, and how a transaction is taken, so White and Black read each step. The credit path must take every transaction on its own first. That is milestone 2's first item, mapped again then in detail.

## Simulator (CO-10, milestone 2)

`pkg/sim` runs pool-wide scenarios as the older-style model (D513). It goes or moves to the credit path. The S9-05 credit scenarios stay.

## Hits per verdict

| Verdict | Hits |
| --- | --- |
| K-REC | 427 |
| CO-02 (incl. its tests) | 301 |
| CO-04 | 144 |
| CO-07 | 134 |
| CO-12 | 64 |
| CO-05 | 51 |
| CO-11 | 39 |
| CO-03 | 28 |
| CO-08 | 25 |
| CO-10 | 5 |
| CO-06 (CI) | 2 |
| **Total** | **1,220** |

## Every hit

Generated with `git grep -n -i 'pool.\?wide' -- . ':!docs/archive'` on dd59ec5. Line numbers, per file. Test files carry "CO-06 with" the item whose PR removes or moves them.

| File | Hits | Verdict | Lines |
| --- | --- | --- | --- |
| `.github/workflows/ci.yml` | 2 | CO-06 | 47; 50 |
| `CHANGELOG.md` | 23 | K-REC | 383; 399; 416; 417; 426; 435; 436; 437; 438; 441; 452; 471; 472; 473; 503; 523; 535; 644; 660; 693; 695; 707; 722 |
| `docs/FEATURES.md` | 6 | CO-07 | 30; 70; 84; 95; 115; 123 |
| `docs/architecture.md` | 9 | CO-07 | 34; 36; 40; 41; 42; 43; 150; 244; 246 |
| `docs/backlog/source.md` | 14 | K-REC | 38; 39; 40; 41; 44; 55; 57; 59; 65; 71; 73; 76; 81; 84 |
| `docs/consensus-audit.md` | 14 | CO-07 | 52; 53; 73; 76; 77; 259; 292; 311; 314; 316; 322; 323; 330; 398 |
| `docs/consensus/source/CREDIT-ROUND-10D.md` | 1 | K-REC | 38 |
| `docs/consensus/source/CREDIT-ROUND-44D.md` | 1 | K-REC | 127 |
| `docs/consensus/source/CREDIT-ROUND-63D.md` | 8 | K-REC | 16; 19; 37; 59; 90; 96; 97; 159 |
| `docs/consensus/source/CREDIT-ROUND-6D.md` | 2 | K-REC | 75; 84 |
| `docs/consensus/source/CREDIT-ROUND-71D.md` | 2 | K-REC | 49; 59 |
| `docs/consensus/source/CREDIT-ROUND-72D.md` | 15 | K-REC | 25; 27; 39; 56; 57; 72; 74; 75; 100; 104; 110; 121; 123; 148; 153 |
| `docs/consensus/source/CREDIT-ROUND-73D.md` | 4 | K-REC | 51; 58; 109; 159 |
| `docs/consensus/source/CREDIT-ROUND-74D.md` | 17 | K-REC | 16; 34; 37; 57; 58; 59; 60; 62; 70; 71; 75; 120; 133; 160; 208; 224; 227 |
| `docs/consensus/source/CREDIT-ROUND-76D.md` | 2 | K-REC | 181; 188 |
| `docs/consensus/source/CREDIT-ROUND-77D.md` | 8 | K-REC | 41; 76; 91; 92; 112; 113; 121; 193 |
| `docs/consensus/source/CREDIT-ROUND-78D.md` | 2 | K-REC | 49; 147 |
| `docs/consensus/source/CREDIT-ROUND-79D.md` | 2 | K-REC | 114; 117 |
| `docs/consensus/source/CREDIT-ROUND-80D.md` | 1 | K-REC | 134 |
| `docs/consensus/source/CREDIT-ROUND-81D.md` | 18 | K-REC | 10; 38; 39; 40; 41; 44; 50; 54; 58; 60; 61; 82; 130; 139; 146; 149; 181; 182 |
| `docs/consensus/source/CREDIT-ROUND-82D.md` | 4 | K-REC | 42; 44; 90; 96 |
| `docs/consensus/source/CREDIT-ROUND-84D.md` | 3 | K-REC | 100; 117; 143 |
| `docs/consensus/source/CREDIT-ROUND-85D.md` | 1 | K-REC | 93 |
| `docs/consensus/source/CREDIT-ROUND-87D.md` | 1 | K-REC | 155 |
| `docs/consensus/source/CREDIT-ROUND-8D.md` | 4 | K-REC | 83; 99; 104; 165 |
| `docs/consensus/source/README.md` | 4 | K-REC | 318; 319; 320; 326 |
| `docs/cryptography.md` | 2 | CO-07 | 19; 213 |
| `docs/decisions.md` | 27 | K-REC | 448; 477; 492; 508; 572; 579; 729; 753; 767; 794; 825; 852; 854; 855; 856; 858; 860; 877; 890; 891; 892; 894; 895; 903; 905; 945; 1042 |
| `docs/glossary.md` | 2 | CO-07 | 23; 24 |
| `docs/gui.md` | 1 | CO-07 | 156 |
| `docs/guide/headless/3-how-to-check-your-balance.md` | 1 | CO-07 | 48 |
| `docs/guide/headless/4-how-to-browse-the-history.md` | 1 | CO-07 | 71 |
| `docs/guide/headless/5-how-to-claim-a-credit.md` | 1 | CO-07 | 99 |
| `docs/guide/headless/5-how-to-grind.md` | 3 | CO-07 | 55; 56; 58 |
| `docs/guide/headless/6-reference-commands.md` | 4 | CO-07 | 81; 98; 118; 119 |
| `docs/milestones/gui/cleanup-gui.md` | 2 | K-REC | 47; 62 |
| `docs/milestones/gui/credit-series-step-9-gui.md` | 3 | K-REC | 11; 87; 102 |
| `docs/milestones/source/clean-up.md` | 6 | K-REC | 59; 66; 99; 107; 115; 124 |
| `docs/milestones/source/credit-series-only.md` | 12 | K-REC | 12; 13; 14; 15; 42; 45; 59; 65; 66; 72; 74; 76 |
| `docs/milestones/source/credit-series-step-6.md` | 4 | K-REC | 29; 149; 154; 171 |
| `docs/milestones/source/credit-series-step-8.md` | 11 | K-REC | 8; 23; 54; 62; 71; 72; 93; 97; 104; 112; 119 |
| `docs/milestones/source/credit-series-step-9.md` | 19 | K-REC | 25; 27; 28; 58; 69; 76; 114; 115; 116; 117; 123; 128; 149; 150; 151; 152; 153; 156; 159 |
| `docs/milestones/source/cu-11-dead-code.md` | 9 | K-REC | 70; 84; 111; 139; 145; 146; 147; 150; 151 |
| `docs/milestones/source/cu-15-white-rows.md` | 1 | K-REC | 96 |
| `docs/milestones/source/s8-19-test-inventory.md` | 29 | K-REC | 1; 8; 10; 12; 16; 18; 19; 31; 56; 60; 66; 88; 95; 114; 116; 118; 130; 135; 141; 145; 160; 161; 163; 166; 187; 189; 190; 191; 197 |
| `docs/modules/bounty.md` | 4 | CO-07 | 31; 34; 51; 205 |
| `docs/modules/credit.md` | 1 | CO-07 | 11 |
| `docs/modules/creditpool.md` | 1 | CO-07 | 11 |
| `docs/modules/engine.md` | 11 | CO-07 | 24; 46; 135; 141; 166; 167; 168; 170; 172; 175; 233 |
| `docs/modules/layer.md` | 1 | CO-07 | 19 |
| `docs/modules/mempool.md` | 1 | CO-07 | 46 |
| `docs/modules/node.md` | 3 | CO-07 | 47; 57; 77 |
| `docs/modules/nodepolicy.md` | 1 | CO-07 | 317 |
| `docs/modules/p2p.md` | 18 | CO-07 | 96; 456; 457; 463; 465; 466; 467; 470; 471; 472; 476; 477; 478; 479; 480; 483; 488; 491 |
| `docs/modules/poon.md` | 11 | CO-07 | 50; 51; 52; 54; 58; 66; 67; 83; 84; 89; 123 |
| `docs/modules/rpc.md` | 5 | CO-07 | 44; 47; 69; 72; 212 |
| `docs/modules/sim.md` | 4 | CO-07 | 163; 164; 165; 167 |
| `docs/modules/wallet.md` | 1 | CO-07 | 163 |
| `docs/proposals/README.md` | 2 | K-REC | 159; 161 |
| `docs/proposals/credit-series/grey-to-change.md` | 1 | K-REC | 268 |
| `docs/proposals/credit-series/retire-types-11-14.md` | 6 | K-REC | 21; 44; 49; 57; 60; 69 |
| `docs/proposals/gui/orange/ORANGE-032-pools-screen-reads-what-it-draws.md` | 1 | K-REC | 74 |
| `docs/proposals/source/ORANGE-064-credit-pools-measured.md` | 1 | K-REC | 182 |
| `docs/proposals/source/ORANGE-085-step7-end-measured.md` | 1 | K-REC | 167 |
| `docs/proposals/source/ORANGE-086-per-credit-hold-measured.md` | 3 | K-REC | 33; 127; 141 |
| `docs/proposals/source/ORANGE-087-step8-end-measured.md` | 8 | K-REC | 14; 20; 38; 83; 97; 99; 103; 153 |
| `docs/proposals/source/ORANGE-089-step9-end-measured.md` | 9 | K-REC | 17; 36; 37; 107; 109; 111; 113; 115; 124 |
| `docs/protocol/encoding.md` | 2 | CO-07 | 23; 25 |
| `docs/protocol/wire.md` | 10 | CO-07 | 447; 449; 452; 454; 459; 460; 464; 466; 467; 468 |
| `docs/running-a-node.md` | 8 | CO-07 | 256; 257; 258; 259; 260; 360; 361; 376 |
| `docs/simulation.md` | 8 | CO-07 | 181; 185; 213; 252; 253; 255; 257; 272 |
| `docs/team-system/source/handover/black.md` | 7 | K-REC | 48; 49; 50; 51; 59; 63; 81 |
| `docs/team-system/source/handover/blue.md` | 3 | K-REC | 41; 42; 43 |
| `docs/team-system/source/handover/green.md` | 3 | K-REC | 61; 63; 64 |
| `docs/team-system/source/handover/grey.md` | 2 | K-REC | 20; 81 |
| `docs/team-system/source/handover/orange.md` | 9 | K-REC | 8; 14; 15; 65; 68; 94; 95; 96; 99 |
| `docs/team-system/source/handover/red.md` | 5 | K-REC | 62; 63; 75; 88; 90 |
| `docs/team-system/source/handover/white.md` | 1 | K-REC | 26 |
| `docs/white/gui/ROUND-16.md` | 3 | K-REC | 28; 67; 113 |
| `docs/white/gui/ROUND-17.md` | 4 | K-REC | 24; 55; 100; 134 |
| `docs/white/gui/ROUND-20.md` | 1 | K-REC | 58 |
| `docs/white/gui/ROUND-21.md` | 1 | K-REC | 61 |
| `docs/white/source/CREDIT-ROUND-43D.md` | 1 | K-REC | 80 |
| `docs/white/source/CREDIT-ROUND-44D.md` | 1 | K-REC | 72 |
| `docs/white/source/CREDIT-ROUND-63D.md` | 2 | K-REC | 8; 71 |
| `docs/white/source/CREDIT-ROUND-65D.md` | 9 | K-REC | 21; 22; 24; 55; 66; 70; 74; 79; 93 |
| `docs/white/source/CREDIT-ROUND-71D.md` | 3 | K-REC | 17; 30; 75 |
| `docs/white/source/CREDIT-ROUND-72D.md` | 3 | K-REC | 64; 89; 90 |
| `docs/white/source/CREDIT-ROUND-74D.md` | 9 | K-REC | 9; 10; 11; 14; 24; 43; 48; 49; 55 |
| `docs/white/source/CREDIT-ROUND-79D.md` | 1 | K-REC | 89 |
| `docs/white/source/CREDIT-ROUND-80D.md` | 8 | K-REC | 16; 69; 78; 91; 92; 93; 94; 126 |
| `docs/white/source/CREDIT-ROUND-81D.md` | 8 | K-REC | 16; 76; 77; 78; 79; 80; 83; 94 |
| `docs/white/source/CREDIT-ROUND-82D.md` | 11 | K-REC | 8; 12; 13; 16; 40; 46; 47; 52; 67; 77; 87 |
| `docs/white/source/CREDIT-ROUND-85D.md` | 1 | K-REC | 157 |
| `docs/white/source/CREDIT-ROUND-86D.md` | 1 | K-REC | 158 |
| `docs/white/source/WHITE-001-first-public-release.md` | 9 | K-REC | 165; 179; 180; 181; 183; 185; 191; 192; 193 |
| `gui/e2e/history.mjs` | 1 | CO-08 | 205 |
| `gui/e2e/parity.mjs` | 15 | CO-08 | 34; 35; 39; 42; 43; 44; 56; 60; 63; 64; 70; 72; 73; 82; 83 |
| `gui/e2e/views.mjs` | 1 | CO-08 | 269 |
| `gui/e2e/watch.mjs` | 2 | CO-08 | 78; 349 |
| `gui/web/static/views/bounty.js` | 2 | CO-08 | 73; 186 |
| `gui/web/static/views/pools.js` | 3 | CO-08 | 116; 130; 131 |
| `gui/web/static/views/watch.js` | 1 | CO-08 | 10 |
| `pkg/bounty/bounty.go` | 4 | CO-05 | 29; 87; 88; 93 |
| `pkg/cli/blue036_test.go` | 3 | CO-06 with CO-04 | 37; 41; 48 |
| `pkg/cli/bounty.go` | 1 | CO-04 | 75 |
| `pkg/cli/bounty_test.go` | 3 | CO-06 with CO-04 | 76; 202; 262 |
| `pkg/cli/buildcredit.go` | 3 | CO-04 | 24; 163; 179 |
| `pkg/cli/cluster.go` | 30 | CO-11 | 48; 49; 126; 127; 128; 137; 138; 143; 172; 174; 221; 260; 267; 581; 583; 752; 841; 846; 887; 888; 946; 972; 977; 983; 987; 988; 991; 992; 1087; 1110 |
| `pkg/cli/coldkeys_test.go` | 2 | CO-06 with CO-04 | 45; 70 |
| `pkg/cli/creditread.go` | 2 | CO-04 | 25; 45 |
| `pkg/cli/creditviews.go` | 1 | CO-04 | 21 |
| `pkg/cli/docs_test.go` | 2 | CO-06 with CO-04 | 33; 34 |
| `pkg/cli/green058_test.go` | 2 | CO-06 with CO-04 | 25; 26 |
| `pkg/cli/green060_test.go` | 2 | CO-06 with CO-04 | 56; 86 |
| `pkg/cli/green061_test.go` | 2 | CO-06 with CO-04 | 33; 35 |
| `pkg/cli/green062_test.go` | 1 | CO-06 with CO-04 | 64 |
| `pkg/cli/green063_test.go` | 2 | CO-06 with CO-04 | 37; 66 |
| `pkg/cli/green064_test.go` | 1 | CO-06 with CO-04 | 48 |
| `pkg/cli/green067_test.go` | 5 | CO-06 with CO-04 | 21; 23; 24; 29; 30 |
| `pkg/cli/green069_test.go` | 3 | CO-06 with CO-04 | 84; 87; 104 |
| `pkg/cli/grind.go` | 4 | CO-04 | 285; 287; 303; 314 |
| `pkg/cli/historyport_test.go` | 2 | CO-06 with CO-04 | 18; 19 |
| `pkg/cli/keyalg_test.go` | 1 | CO-06 with CO-04 | 47 |
| `pkg/cli/main.go` | 2 | CO-04 | 123; 139 |
| `pkg/cli/node.go` | 17 | CO-04 | 828; 837; 838; 879; 1073; 1162; 1163; 1172; 1173; 1194; 1284; 1285; 1298; 1299; 1300; 1301; 1302 |
| `pkg/cli/node_test.go` | 5 | CO-06 with CO-04 | 74; 83; 88; 95; 224 |
| `pkg/cli/poolwide_test.go` | 3 | CO-06 with CO-04 | 5; 6; 8 |
| `pkg/cli/rivalclaim_test.go` | 13 | CO-06 with CO-04 | 9; 10; 14; 32; 47; 53; 65; 68; 150; 158; 164; 170; 198 |
| `pkg/cli/s809_test.go` | 1 | CO-06 with CO-04 | 48 |
| `pkg/cli/s814_test.go` | 7 | CO-06 with CO-04 | 15; 43; 63; 64; 71; 129; 143 |
| `pkg/cli/s818_test.go` | 2 | CO-06 with CO-04 | 36; 38 |
| `pkg/cli/s906_test.go` | 3 | CO-06 with CO-04 | 23; 26; 33 |
| `pkg/cli/s924_test.go` | 17 | CO-06 with CO-04 | 27; 39; 40; 42; 45; 47; 59; 67; 68; 75; 76; 78; 95; 130; 131; 213; 214 |
| `pkg/cli/s927_test.go` | 14 | CO-06 with CO-04 | 14; 17; 18; 43; 72; 75; 83; 87; 89; 92; 94; 97; 98; 99 |
| `pkg/cli/s928_test.go` | 4 | CO-06 with CO-04 | 15; 17; 63; 93 |
| `pkg/cli/sandbox.go` | 9 | CO-11 | 38; 108; 165; 169; 260; 261; 263; 314; 365 |
| `pkg/cli/sim.go` | 1 | CO-10 | 36 |
| `pkg/cli/sim_test.go` | 2 | CO-06 with CO-10 | 108; 116 |
| `pkg/cli/submit_test.go` | 2 | CO-06 with CO-04 | 85; 97 |
| `pkg/cli/view.go` | 5 | CO-04 | 81; 104; 139; 472; 476 |
| `pkg/cli/view_test.go` | 2 | CO-06 with CO-04 | 75; 76 |
| `pkg/cli/wallet.go` | 2 | CO-04 | 77; 265 |
| `pkg/cli/wallet_test.go` | 3 | CO-06 with CO-04 | 28; 30; 55 |
| `pkg/credit/credit.go` | 2 | CO-12 | 22; 136 |
| `pkg/creditpool/creditpool.go` | 1 | CO-12 | 9 |
| `pkg/daemon/grind_test.go` | 2 | CO-06 with CO-12 | 26; 85 |
| `pkg/engine/blue094_test.go` | 7 | CO-06 with CO-12 | 36; 38; 73; 94; 96; 155; 180 |
| `pkg/engine/credittx.go` | 19 | CO-12 | 27; 112; 176; 313; 314; 315; 318; 320; 325; 329; 398; 399; 403; 409; 431; 432; 466; 467; 470 |
| `pkg/engine/creditviews.go` | 1 | CO-12 | 11 |
| `pkg/engine/engine.go` | 6 | CO-12 | 440; 754; 1269; 1273; 1274; 1410 |
| `pkg/engine/followbatch_test.go` | 1 | CO-06 with CO-12 | 14 |
| `pkg/engine/holdings.go` | 1 | CO-12 | 15 |
| `pkg/engine/rival.go` | 1 | CO-12 | 21 |
| `pkg/engine/s804_submit_test.go` | 7 | CO-06 with CO-12 | 44; 69; 79; 120; 122; 138; 144 |
| `pkg/grind/grind_test.go` | 6 | CO-06 with CO-03 | 251; 268; 364; 376; 600; 606 |
| `pkg/grind/jobs.go` | 12 | CO-03 | 65; 72; 79; 84; 89; 407; 408; 456; 461; 462; 475; 489 |
| `pkg/grind/s808_test.go` | 1 | CO-06 with CO-03 | 20 |
| `pkg/grind/s927_test.go` | 7 | CO-06 with CO-03 | 13; 30; 50; 63; 64; 70; 71 |
| `pkg/layer/level.go` | 1 | CO-12 | 52 |
| `pkg/mempool/credits.go` | 2 | CO-12 | 19; 212 |
| `pkg/node/blue094_test.go` | 2 | CO-06 with CO-12 | 17; 52 |
| `pkg/node/builder.go` | 1 | CO-12 | 244 |
| `pkg/node/creditpending.go` | 4 | CO-12 | 16; 17; 33; 89 |
| `pkg/node/node.go` | 2 | CO-12 | 1037; 1045 |
| `pkg/node/switch.go` | 1 | CO-12 | 332 |
| `pkg/nodepolicy/grindjob.go` | 1 | CO-03 | 26 |
| `pkg/nodepolicy/nodepolicy.go` | 1 | CO-03 | 212 |
| `pkg/p2p/blue100_test.go` | 3 | CO-06 with CO-02 | 33; 39; 140 |
| `pkg/p2p/blue101_test.go` | 1 | CO-06 with CO-02 | 66 |
| `pkg/p2p/bounty.go` | 1 | CO-02 | 502 |
| `pkg/p2p/c43_test.go` | 12 | CO-06 with CO-02 | 17; 18; 38; 51; 69; 168; 180; 191; 236; 241; 248; 249 |
| `pkg/p2p/c44_test.go` | 8 | CO-06 with CO-02 | 20; 94; 120; 163; 167; 168; 178; 179 |
| `pkg/p2p/c46_test.go` | 17 | CO-06 with CO-02 | 277; 281; 284; 352; 375; 386; 399; 411; 424; 434; 438; 439; 442; 446; 447; 510; 515 |
| `pkg/p2p/chase.go` | 2 | CO-02 (trim; keep list, RED-223) | 37; 39 |
| `pkg/p2p/creditcheck.go` | 1 | CO-02 | 414 |
| `pkg/p2p/d404_creditonly_test.go` | 3 | CO-06 with CO-02 | 17; 51; 88 |
| `pkg/p2p/d413_test.go` | 2 | CO-06 with CO-02 | 17; 61 |
| `pkg/p2p/d419_test.go` | 21 | CO-06 with CO-02 | 16; 17; 46; 47; 50; 52; 56; 63; 64; 69; 78; 83; 93; 111; 135; 156; 158; 217; 218; 221; 247 |
| `pkg/p2p/d510_test.go` | 2 | CO-06 with CO-02 | 27; 98 |
| `pkg/p2p/d518_test.go` | 1 | CO-06 with CO-02 | 26 |
| `pkg/p2p/discovery.go` | 1 | CO-02 | 712 |
| `pkg/p2p/export_test.go` | 17 | CO-06 with CO-02 | 386; 387; 388; 390; 391; 393; 395; 396; 398; 400; 402; 404; 406; 408; 409; 412; 413 |
| `pkg/p2p/followswitch_test.go` | 4 | CO-06 with CO-02 | 31; 42; 43; 64 |
| `pkg/p2p/forward.go` | 5 | CO-02 | 54; 57; 90; 91; 172 |
| `pkg/p2p/host.go` | 17 | CO-02 | 157; 159; 160; 161; 162; 163; 164; 646; 647; 648; 649; 650; 652; 653; 656; 657; 658 |
| `pkg/p2p/nopoolwide.go` | 61 | CO-02 | 14; 16; 20; 23; 25; 26; 27; 30; 44; 45; 47; 52; 54; 55; 58; 62; 65; 66; 69; 74; 76; 77; 78; 81; 84; 85; 87; 91; 95; 97; 98; 100; 101; 105; 107; 108; 110; 112; 114; 115; 118; 119; 120; 125; 127; 131; 154; 177; 178; 181; 183; 185; 187; 188; 189; 206; 207; 209; 210; 215; 219 |
| `pkg/p2p/orange029_test.go` | 2 | CO-06 with CO-02 | 37; 39 |
| `pkg/p2p/orange055_test.go` | 1 | CO-06 with CO-02 | 69 |
| `pkg/p2p/orange079_test.go` | 2 | CO-06 with CO-02 | 54; 59 |
| `pkg/p2p/p2p_test.go` | 5 | CO-06 with CO-02 | 182; 186; 187; 319; 394 |
| `pkg/p2p/peer.go` | 18 | CO-02 | 185; 186; 187; 188; 649; 673; 674; 994; 997; 1236; 1237; 1238; 1240; 1241; 1243; 1246; 1247; 1248 |
| `pkg/p2p/red219_test.go` | 1 | CO-06 with CO-02 | 26 |
| `pkg/p2p/s814_test.go` | 1 | CO-06 with CO-02 | 78 |
| `pkg/p2p/s819_test.go` | 25 | CO-06 with CO-02 | 26; 27; 33; 39; 40; 43; 62; 65; 81; 85; 198; 227; 232; 233; 238; 240; 256; 275; 291; 365; 366; 377; 390; 404; 405 |
| `pkg/p2p/s819_twins_test.go` | 9 | CO-06 with CO-02 | 31; 234; 261; 263; 264; 265; 280; 292; 300 |
| `pkg/p2p/s904_test.go` | 11 | CO-06 with CO-02 | 17; 24; 25; 33; 49; 143; 145; 146; 151; 152; 156 |
| `pkg/p2p/s924_test.go` | 6 | CO-06 with CO-02 | 19; 34; 35; 53; 75; 76 |
| `pkg/p2p/s925_test.go` | 3 | CO-06 with CO-02 | 36; 48; 102 |
| `pkg/p2p/s928_test.go` | 18 | CO-06 with CO-02 | 21; 37; 125; 126; 168; 177; 186; 191; 195; 196; 212; 213; 217; 234; 351; 352; 354; 355 |
| `pkg/p2p/step8whole_test.go` | 16 | CO-06 with CO-02 | 49; 52; 277; 282; 283; 289; 329; 330; 591; 592; 595; 609; 618; 620; 621; 629 |
| `pkg/p2p/sweep.go` | 4 | CO-02 | 39; 40; 41; 42 |
| `pkg/poolentry/poolentry.go` | 1 | CO-12 | 23 |
| `pkg/poolhist/branch.go` | 1 | CO-12 | 21 |
| `pkg/rpc/bounty.go` | 5 | CO-05 | 52; 55; 56; 57; 258 |
| `pkg/rpc/client.go` | 8 | CO-05 | 182; 183; 187; 191; 195; 201; 208; 220 |
| `pkg/rpc/creditbuild.go` | 2 | CO-05 | 376; 520 |
| `pkg/rpc/creditviews.go` | 2 | CO-05 | 16; 100 |
| `pkg/rpc/cu18_test.go` | 3 | CO-06 with CO-05 | 11; 27; 28 |
| `pkg/rpc/grind_test.go` | 3 | CO-06 with CO-05 | 63; 64; 65 |
| `pkg/rpc/rpc.go` | 9 | CO-05 | 710; 948; 950; 951; 978; 1064; 1065; 1069; 1078 |
| `pkg/rpc/s807_test.go` | 2 | CO-06 with CO-05 | 56; 58 |
| `pkg/rpc/s927_test.go` | 6 | CO-06 with CO-05 | 19; 49; 86; 95; 97; 101 |
| `pkg/rpc/s928_test.go` | 2 | CO-06 with CO-05 | 22; 80 |
| `pkg/rpc/view.go` | 5 | CO-05 | 183; 184; 185; 186; 187 |
| `pkg/sim/credit.go` | 1 | CO-10 | 19 |
| `pkg/sim/creditscenario.go` | 1 | CO-10 | 18 |
| `pkg/wallet/s804_test.go` | 1 | CO-06 with CO-12 | 31 |
| `security/gui/UNREVIEWED.md` | 1 | K-REC | 27 |
| `security/source/UNREVIEWED.md` | 6 | K-REC | 77; 78; 80; 82; 86; 87 |
| `security/source/findings/README.md` | 1 | K-REC | 219 |
| `security/source/findings/RED-159-the-tally-never-forgets-a-layer-so-layers-on-targets-the-node-later-drops-stay-counted-and-held-for-good.md` | 1 | K-REC | 25 |
| `security/source/findings/RED-160-pool-history-selection-walks-every-history-back-to-the-root-so-a-few-hundred-cheap-rivals-make-each-layer-cost-a-tenth-of-a-second.md` | 2 | K-REC | 40; 42 |
| `security/source/findings/RED-209-the-pending-set-per-credit-never-lets-go-of-a-transaction-the-pool-wide-path-included-so-it-fills-and-stays-full.md` | 12 | K-REC | 1; 16; 21; 23; 27; 33; 37; 41; 52; 59; 66; 67 |
| `security/source/fixes/BLUE-094.md` | 6 | K-REC | 1; 10; 14; 22; 28; 31 |
