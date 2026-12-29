# Credit-series only 2 (Source list)

## Summary

This is the second half of the owner's "Credit-series only" milestone
(D596). It was split off in R89 A (D597), and Grey wrote this final list
at milestone 1's end (Black confirmed milestone 1 in R95 D).

- **Milestone 1** (`credit-series-only.md`) closed every way pool-wide data
  travels between nodes by their own messages (D609).
- **What milestone 2 removes:** what is left inside a node.
  - The engine's pool-wide history (`pkg/history`), entries (`pkg/entry`)
    and pool-wide pending pool, which the credit path still leans on.
  - The local ways to build and submit pool-wide items: CO-04, CO-14 and
    CO-05b (moved here in R92 A, D604).
  - History export and import's pool-wide form, the owner's exception in
    milestone 1 (D609).
  - The simulator's older-style model (CO-10).
- **What it does not do:** add a feature, or change a Credit-series
  consensus rule. Two new-build nodes with the same data must still agree
  on the valid ledger, and no node policy may make a heavier ledger
  unacceptable. Black reads every removal for that.
- **When it ends:** every item's test passes, two full local runs of
  `scripts/checks.sh` on the same final `main` are all ok (one by the
  lead, one by Black), and Black confirms.

**CO-12 is split into round-sized parts** (Rainbow ROUND-95 proposal 2),
so the plan and the result can be compared:

- **Order:** readers of the pool-wide history first, then the local
  builders that feed it, then the credit path taking transactions alone,
  then the engine intake, then the node and store, the simulator, and the
  package deletion last.
- **Each part:** one working round's Part A, and the build and the short
  checks pass after each.
- **Plan:** the list plans ten working rounds (R97 to R106) after the R96
  warm-up. Rainbow flags the milestone past ten working rounds.

Black agrees this list and its done tests in R97 D (C52). Items join only
through triage. Ids are CO-NN; the next new id is CO-15.

**How rounds run (owner, 2026-12-02):**
- Lanes are paused: the Grey lead does all of Part A.
- Working rounds use `scripts/checks.sh -skip-long`. Full runs are only
  for the milestone check, CO-13 (D600).
- Local checks alone are the merge basis.
- The lead's Part A carries the standard part log block in its PR body and
  squash commit (Rainbow ROUND-95 proposal 1).

**What it starts from:** `main` after milestone 1's records (Black's
`4010e19`, then #1069, #1070 and the milestone-end records).
- `pkg/history` and `pkg/entry` are about 5,400 lines.
- `pkg/history` is imported by 20 non-test files in `node`, `watch`,
  `rpc`, `engine`, `sim`, `grind`, `nodepolicy`, `cli` and `p2p`.
- `pkg/entry` is also imported by `vectors` and `wire/messages.go`.
- `pkg/chase` is imported only by `p2p/host.go` and `rpc/manage.go`.
- The engine's pool-wide paths include `TakeTx`'s `lacksInputs` fallback
  and `CreditOnlyPending` (`credittx.go`), `syncCredits`/`creditSync`,
  `HandleEntry`, `handleEntry`, `handleLayer`, `afterSwitch`, `Payment`,
  `Holdings` and `History` (`engine.go`), and the pool-wide parts of
  `builder.go`, `pools.go`, `poolhome.go`, `rival.go`, `settle.go` and
  `snapshot.go`.
- The node's `creditpending.go` keeps the transactions the pool-wide
  pending pool does not hold.

## Status key

- open: not started.
- in progress: being worked on in a named round.
- done: its test passes on `main` and Black has read it in that round's
  Part D.

## Step 1: readers, then builders

| Id | Item | Round (plan) | Status | Done test |
| --- | --- | --- | --- | --- |
| CO-12a | The readers of the pool-wide history go. `Engine.History`, the pool-wide `Holdings` and `Payment`, `poon history`'s pool-wide forms, history export and import's pool-wide form (D609), and the reads in `pkg/watch` (`layers.go`, `query.go`, `hub.go`, `export.go`) and `pkg/rpc` that walk the pool-wide history. `Payment` is removed, not moved: the credit path has no payment measure, and a new one must come from the design docs (D603). The credit path's reads (`CreditHoldings`, `CreditTx`, `CreditChain`, the credit pool views) stay unchanged | R97 | done in R97 A (D610), with three parts moved: the engine's `History`, `Holdings` and `Payment` stay until their last callers go (sim and grind in CO-04 and CO-10, the node in CO-12d); history export and import wait on the owner's answer about GUI forms (map Part 3 item 5); `watch.Pools` stays for the follow reply until CO-12c. The wallet's pool-wide branch and `-credit-path=false` on `poon pay`, `address` and `wallet` came in from CO-04 | Each removed route, flag or field answers as a plain unknown, with no list of old names (D597). The credit-path read tests pass unchanged. The PR lists every test that read pool-wide state, with its old and new check. GUI-facing (`poon history`, holdings): the coordinator is told before merge |
| CO-04 | `-pool-wide` on `poon build`, `claim` and `work`, `-parent`'s pool-wide form, work's `-entry`, `pool_wide` on `/v1/build` and `/v1/work`, and the engine paths only they use. Also D603's unreachable runner paths (`runner.payment`, `pools` with an entry, `m.build`, `m.work`, `m.workTip`) and `until_from`. With CO-12a done, the 25 CLI tests that broke the R92 attempt (`/mnt/project-files/source/co04-attempt-r92.patch`) move to the credit path or go with their reads | R98 | done in R98 A (D613), with CO-14, S1 (history export and import), S2 (`-credit-path`) and S20 (`-bytes`) pulled in | The PR lists each moved test with its old and new check (Black, R91 D and R92 D). A removed flag or field is a plain unknown (D597). GUI-facing: the coordinator is told before merge |
| CO-14 | `poon submit entry` and `poon submit layer`, with `/v1/entry` and `/v1/layer` | R99 | done in R98 A with CO-04 (D613): nothing was left to submit | A pool-wide item's route answers as unknown. The credit path's submit forms pass unchanged. White reads the `/v1` change |
| CO-05b | Bounty's RPC `entry` and the pool-wide layer offer: kind 1, `KindLayer`, and the level name `pool-wide`. Kind 1 already does not travel (D608) | R99 | done in R99 A (D615) | Each answers as an unknown field or kind. Kind 2 offers' behaviour is unchanged, and the bounty tests on the credit path pass. Their bytes changed once afterwards: BLUE-110 (D616) took kind 1's pool number out of every offer, so kind 2 is 121 bytes (was 129), White's call on the market format, not consensus (Black, R99 D). White reads the offer bytes. GUI-facing: the coordinator is told before merge |

## Step 2: the engine core

| Id | Item | Round (plan) | Status | Done test |
| --- | --- | --- | --- | --- |
| CO-12b | The credit path takes every transaction on its own. `TakeTx` and `SubmitTx` hold a transaction in the set per credit with no pool-wide pending pool first. `lacksInputs`, `CreditOnlyPending` and the pool-wide pending pool's use in `handleTx` go. `creditpending.log` keeps every pending transaction, not only the "credit-only" ones (`pkg/node/creditpending.go`) | R100 | done in R100 A (D617) | A payment of credit-held portions is taken, spreads on type 10, and is held again after a restart. Every pending-transaction bound (`credit.pending_tx_per_credit`, `max_pending`, age) still applies. White reads the stored file's changed meaning. Black reads: no transaction a new-build peer holds is refused by another for a pool-wide reason |
| CO-12c | The engine's pool-wide intake goes. `HandleEntry`, `handleEntry`, `handleLayer`, `afterSwitch`, `syncCredits`/`creditSync`, `AddCarried`, the pool-wide pools (`pools.go`, `poolhome.go`), and the pool-wide parts of `builder.go`, `rival.go`, `settle.go` and `snapshot.go` | R101 | done in R101 A (D619), with the engine's pool-wide core kept for its two last callers: `HandleEntry`, `HandleLayer`, `HandleTx`, `BuildEntry`, `GrindLayer`, `poolState` and `snapshot.go` stay for `pkg/sim`'s older model (CO-10, R103, under C51) and the node's pool-log replay (CO-12d, R102), and go with them. `pools.go`, `poolhome.go`, `rival.go`, `settle.go` and `builder.go` are credit-path code and stay (map Part 3 item 1) | The credit path's selection, rival, settle and snapshot tests pass unchanged. The S9-12 verdicts and the credit-series vectors are unchanged. Black's hard-fork review: two new-build nodes with the same data agree, and no policy makes a heavier ledger unacceptable |
| CO-12d | The node, store and policy paths go: the node's pool logs and pool-wide snapshot, import and bodies (`pkg/node`), node-policy keys and limits only the pool-wide path read (`nodepolicy`, `limits.go`), and the pool-wide reads in `grind/jobs.go`, `p2p/bounty.go`, `p2p/forward.go` and `cli/submit.go`. A node directory holding an old pool log is not read for it. It gets no conversion, under D596 | R102 | done in R102 A (D621). `cli/submit.go` was already gone (CO-04); `p2p/bounty.go` and `p2p/forward.go` held no pool-wide read after CO-05b and CO-12c. The engine's pool-wide core and `pkg/history` stay for `pkg/sim` (CO-10, R103). Tests: `TestCO12dAnOldPoolLogIsNotRead`, `TestCO12dRemovedKeysAreUnknown`; C52.6 held | A node directory from milestone 1's `main` with only credit-path data starts and holds the same credit state. A removed node.json key loads as an unknown setting (W-1, D184), with no list of removed keys. White reads the stored-format change |

## Step 3: simulator, deletion and docs

| Id | Item | Round (plan) | Status | Done test |
| --- | --- | --- | --- | --- |
| CO-10 | The simulator's older-style model (D513) and `poon sim`'s pool-wide scenarios go, or move to the credit path. The S9-05 credit scenarios stay | R103 | done in R103 A (D623): `load`, `partition` and `churn` on the credit path, `attack` and `sizing` gone; the engine's pool-wide core went with them; C51 met by `TestC51PartitionEndsOnTheHeavierSide` | `pkg/sim` tests pass, and `docs/simulation.md` describes the credit model only. **C51 (Black, R93 D, carried at R95 D):** before `TestPartitionScenario` and `TestLongPartitionLargerNetwork` go (the audit's `pkg/sim` P0 guard, D79), a credit-path partition scenario in `pkg/sim` replaces them. In it, two sides grow apart and rejoin, and every node ends on the heavier side, at the default settings and at the tightest. The audit's P0 section names it. `TestRivalBatchScenario` stays |
| CO-12e | The packages go: `pkg/history`, `pkg/entry`, `pkg/chase` (with its uses in `p2p/host.go` and `rpc/manage.go`) and the pool-wide parts of `pkg/mempool`. `wire/messages.go` already stopped importing `pkg/entry` in BLUE-109 (D614, Black R98 D); `wire_test.go` and `vectors` stop importing it, and the pool-wide entry vectors go. Types 14 and 19 stay as 84's in-memory forms (C49, D598), renamed if needed | R104 | done in R104 A (D625): the four go, with `GET /v1/chases` `groups`, `layer.Layer`'s codec, `GrindSearchChunk`, `weight.OfHashes` and `sim.Sim.Pool`; `vectors.json` byte-identical (entry hashes frozen, layer values computed; C52.7); `layer.Layer` stays as the grind search form | `go build ./...` and the short checks pass with the packages gone. No Credit-series vector, codec or message type changes (Black reads the vector list). White reads the wire file change |
| CO-07b | The engine core's docs (architecture, modules, glossary, encoding, the consensus audit) describe the Credit-series node only | R105 | done (R105 A, D627) | Run `git grep -i 'pool.\?wide'` outside the records (`docs/decisions.md`, archives, findings, proposals, reviews, CHANGELOG). It names nothing as current. `go test ./pkg/cli -run 'TestDocs\|TestModulePages'` passes |
| CO-15 | The fixed-sleep audit (backlog row from R87; Rainbow ROUND-95 proposal 3). It covers the p2p tests that connect, sleep a fixed time, then push. Joined here because CO-12 touches those tests | with each CO-12 part; closed in R105 | done (R105 A, D627) | Each listed test that CO-12 keeps waits for verification (`pushReady`, `linked`) instead of a fixed sleep, or goes with its code. The backlog row is closed with the list of what was done |

## Step 4: the milestone check

| Id | Item | Round (plan) | Status | Done test |
| --- | --- | --- | --- | --- |
| CO-13 | The milestone check (milestone 2) | R106 | in progress: R106 A merges the last records (D628); the lead's full run, then Orange (R106 C) and Black's full run and confirmation (R106 D), on that final `main` | As CO-09. Two full `scripts/checks.sh` runs pass on the same final `main` commit, by two runners: the lead in the last Part A, Black in the confirming Part D. Every step runs, with no `-skip-long` and not under nohup, and each summary is recorded. `watch.mjs` passes in both runs' GUI e2e steps. Orange runs once in the last round's Part C (low cadence). Black confirms C5, C7, C9, C12.3 and C51 hold on the credit path alone |

## Not in this list

- **CO-08** (GUI Work view `tx:TID` and `until_from` text, and the other
  GUI files) is GUI's. It goes to GUI through the coordinator after
  Source finishes.
- **GUI** starts only after Source finishes both milestones.

## Next items

- **R96:** warm-up in fresh threads. No code, no merges.
- **R97 A:**
  - Rainbow's P3: CO-15 is joined (above).
  - THREADS.md rows for R96.
  - CO-12a.
  - Black agrees this list in R97 D (C52).
- **R98 A:** CO-04, with CO-14, S1, S2 and S20 (D613).
- **R99 A:** CO-05b (D615), with Blue's BLUE-109 (D614) merged first.
- **R100 to R102 A:** CO-12b, CO-12c, CO-12d.
- **R103 A:** CO-10 with C51.
- **R104 A:** CO-12e.
- **R105 A:** CO-07b, and CO-15 closed.
- **R106 A:** CO-13 (the lead's full run). R106 C: Orange. R106 D: Black.

If a part does not fit its round, the lead splits it again in the next
Part A and says so.

## Count

11 items, all open:
- CO-12, as 5 parts: CO-12a to CO-12e.
- CO-04, CO-14, CO-05b, CO-10, CO-07b, CO-15 and CO-13.
