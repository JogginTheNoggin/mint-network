# Decisions archive: D597 to D608 (Credit-series only 1)

## Summary

This file holds the Source team's decisions D597 to D599 and D601 to D608,
moved unchanged from [`docs/decisions.md`](../../decisions.md) at the end of
milestone "Credit-series only 1", after Black confirmed it (R95 Part D) and
the owner approved starting milestone 2. It covers rounds R89 to R95: the
CO-01 map and the split into two milestones (D597, D598), the removal of the
pool-wide wire and network path (D599) and of the p2p keys only it read
(D601), the grind job's `pool_wide`, the cluster's `-pool-wide` and
`GET /v1/layers` (D602), refusing grind targets with no level (D603), the
header's stated weight and five hello features (D604), the folded test runs
and C50's tests (D605, D606), the final check (D607), and stopping kind 1
bounty offers from travelling (D608).

Three entries of the milestone stay in full in `docs/decisions.md`, because
milestone 2 still works under them: D596 (the owner's Credit-series-only
rule), D600 (no part time limit; working rounds use the shorter checks) and
D609 (milestone 1's line, and history export and import going with CO-12).
Entries are moved whole: no entry is cut, reworded or renumbered, in the
order they had in `docs/decisions.md`. None had a relative link.
`docs/decisions.md` keeps one index line per entry here.
`scripts/check-decisions.sh` checks every number appears exactly once with
unchanged text and that every link to a moved entry resolves.

## Entries

### D597. Credit-series only: CO-01's map, the split into two milestones, and R89 A triage

- **Decision (Grey lead, R89 A; the owner asked for a split if needed, 2026-12-02):** CO-01's map (`docs/milestones/source/co-01-map.md`) found 1,220 hits, 793 of them current code, tests, docs and GUI, and found that the engine still runs the pool-wide history (`pkg/history`), entries (`pkg/entry`) and pending pool, which the credit path leans on. The milestone is split: "Credit-series only 1" (`credit-series-only.md`) closes the wire, switches, builds, RPC, CLI, cluster, tests, docs and GUI paths in about three rounds; "Credit-series only 2" (`credit-series-only-2.md`, draft) takes the engine core (CO-12), the simulator (CO-10) and the final check.
- **Triage:** CO-02 covers every pool-wide type (11 to 14, 19, 20 to 28, 40 to 54), all of which `poolWide()` names and none of which the credit path uses. A removed name (flag, key, field, route) takes the generic unknown path, with no special list of old names (as CU-09). CO-03 is the grind job's `pool_wide` field, since no node.json pool-wide key exists. CO-11 (cluster and sandbox `-pool-wide`) is added. Black's four R88 asks join the done tests of CO-02 and CO-06.
- **Consensus:** none. Black reads the map in R89 D before any removal it marks "Black reads" (types 14 and 19).

### D598. Credit-series only: the CO-01 map keeps types 14 and 19 as a batch's in-memory forms, and the credit path's chase and serve helpers (RED-223, BLUE-102)

- **Decision (Source round 89 Part C, Blue):** the CO-01 map (`docs/milestones/source/co-01-map.md`) no longer marks types 14 and 19 for removal. They are off the wire already (D516), but they are 84's in-memory forms, and the answer accounting (C15, D278; C17, D284) keys on them; CO-02 may rename them to internal batch kinds but keeps an answer distinct from a push. A keep list names the symbols in `chase.go`, `serve.go` and the release path that the credit path calls (the parts directory and disk reserve, `WaitDisk`, `peerByID`, `maxWhole`, `capTo`, `partsCache` while credit parts are served), and CO-02's PR lists every such symbol it finds by building, one row each. Red's three tests (unasked 84 charged, asked 84 not charged, parts refused below the disk reserve) run unchanged before and after CO-02.
- **Why:** the map is CO-02's work order; removing those would break the build or quietly lose an anti-spam rule or the disk bound (RED-223). Black's terms 1 to 4 (R89 D).
- **What it does not change:** docs only. No code, wire, stored-format, setting or consensus change.

### D599. CO-02: the pool-wide wire and network path is removed

- **Decision (Grey lead, R90 A, under D596 and C49):** the node no longer sends, takes or answers types 11 to 13, 20 to 28 or 40 to 54. They take the unknown-type path in `dispatch` (no reply, no offence, link kept, D516), have no names, and their numbers are never reused. `pkg/p2p/chase.go`, `serve.go`, `sweep.go`, `nopoolwide.go` and `hints.go` are removed, with the test-only switches, the D419 finders, `poolWideAsk`, `notePoolWide`, `carried`, D512's exception and the pool-wide counters. Only a pending transaction (10) is pushed outside the credit path's own types. The record is `docs/milestones/source/co-02-inventory.md`.
- **Kept (C49 terms 1 and 2):** 14 and 19 as the in-memory forms of 84, and with them `IsRelease`, `takeAnswerCredit`, `takeMark` and `budgetKind`'s release case; the parts directory and disk reserve (`partsdisk.go`), frame room and the largest whole item (`frames.go`), and `peerByID`.
- **Disk wait (C49 term 6):** the credit path's wait for disk space (an item in parts let go at the reserve) now sets `Host.DiskWaitSince` until `recheckParts` finds room. `/v1/chases` carries it as `disk_wait_since`, `poon doctor` warns on it, and `chases_waiting_disk` counts it.
- **Consensus:** none. No Credit-series type, codec, vector or rule changes. Black reads it in R90 D, and White reads the wire change.

### D601. Credit-series only: the p2p keys and Config fields only the pool-wide path read are removed (RED-225, BLUE-103)

- **Decision (Source round 90 Part C, Blue):** `p2p.no_confirm`, `no_notices`, `gap_order`, `arrival_max` (with `BoundArrivalMax`), `entry_limit`, `hash_limit` and `layer_limit` are removed from node.json, with the `p2p.Config` fields nothing read after CO-02 (`NoConfirm`, `NoNotices`, `GapBySize`, `ArrivalMax`, `ServeEntries`, `ServeHashes`, `RequestTimeout`, `ChaseSlice`, `WeightlessPages`, `ProgressGrace`, `ProgressTTL`, `LayersWhole`) and `wire.Limits`. `p2p.chunk_size` stays: peer discovery requests carry it, now as `Config.ChunkSize`, with the same default (1 MiB). A node.json that still holds a removed key loads as one with unknown settings (W-1, D184): the rest is read, the key is kept on save, and the node starts (RED-217). There is no list of removed keys (D596; the lead's ruling in R90 declined W-75's removed-key list and note). Generic for every unknown key: `poon doctor`'s unknown-setting line is a warning (was a note), worded "a setting this release does not know (from another release, or misspelt)" with the fix "remove it from node.json, or run the release that wrote it"; a bundle still refuses an unknown key, and `NewerKeyHint` no longer says "made by a newer poon: upgrade". The docs say the node does not confirm a stated weight with a second peer.
- **Why:** each key was read only by the pool-wide chase, serve or forward code that CO-02 removed (RED-225). An operator who set one got no effect, and `no_confirm`'s docs described a check the Credit-series node does not have. Black (R90 D): the credit path needs no second-peer confirm, since nothing is taken on a stated weight and every item is checked and weighed locally.
- **What it does not change:** what a node takes, weighs or selects. No kept setting's default or bound changes. No wire or consensus change. The hello's features (`layers-by-arrival`, `entry-weights`, `layers-from`, `many-layers`, `parts`, `release`) are left for R91's wire change with White.
- **Test:** `TestBlue103EveryConfigFieldIsRead` fails when a `p2p.Config` field is only filled and never read. `TestBlue103RemovedP2PKeysLoadAsUnknown` (load), `TestBlue103RemovedP2PKeysRefusedInABundle` (bundle refusal, with the reworded hint) and `cli.TestBlue103DoctorWarnsOnRemovedP2PKeys` (doctor warns and names each key; `poon policy build` loads the file and keeps the keys on save) cover each of the seven keys. GREEN-057's test now expects the warning.

### D602. CO-03, CO-11 and CO-05's `GET /v1/layers`: the grind job's `pool_wide`, the cluster's `-pool-wide` and the pool-wide layers read are removed

- **Decision (Grey lead, R91 A, under D596):** a grind job no longer has `pool_wide`: a tip or pending job with no level is on the credit path, and `poon grind start` loses `-pool-wide`. `poon sim cluster` and `poon sim sandbox` lose `-pool-wide`, and the cluster report loses `pool_wide`, `tips`, `settled`, `entries` and `layers`, which only the pool-wide path filled. `GET /v1/layers` and the client's `Layers` are gone. Each takes the generic unknown path: an unknown flag, an unknown JSON field (HTTP 400 naming it), or an unknown route. There is no list of old names (D597, and the R90 lead ruling recorded in D601).
- **Split (the owner's "split with check as well"):** CO-04 moves whole to R92. Removing `-pool-wide` from `poon build`, `claim` and `work` (with `pool_wide` on `/v1/build` and `/v1/work`) breaks 23 CLI tests that build their state the pool-wide way (wallet, cold keys, bounty, history export, rival claims), and each needs moving to the credit path in the same change. R92 also takes `-credit-path=false`, a new CO-14 (`poon submit entry` and `layer` with `/v1/entry` and `/v1/layer`, which take pool-wide items), and the rest of CO-05 (bounty's RPC `entry` and the kind 1 offer). R93 takes the hello features and header stated weight with White (W-74). The engine's pool-wide history stays until milestone 2 (CO-12).
- **Tests:** a job with `pool_wide` is refused (HTTP 400) and starts nothing. `grind start -pool-wide` is an unknown flag. `GET /v1/layers` is gone. The grind tests that ran pool-wide jobs run credit-path jobs (a credit-path build reports entries, not tries). The cluster tests and the S9-24 matrix run the credit path only (C50 ask 4). The docs test treats the removed flags as dropped.
- **Consensus:** none. No byte form, rule or wire message changes. GUI-facing: `/v1/layers`, the grind job field and the cluster report fields (CO-08). White reads the `/v1` changes.

### D603. Credit-series only: a grind job with a `tx:TID` target, or a hash with no level, is refused (RED-226, BLUE-104)

- **Decision (Source round 91 Part C, Blue):** `grind.Check` refuses a `tx:TID` target and a hash target with no level (`ErrNoLevelTx`, `ErrNoLevelHash`), so `POST /v1/grind` answers 400 and starts nothing. A node.json job with one is refused, that job only ("no level for target T"), through the W-64/W-72 per-job path. The node starts, the job is kept as written on save, and the other jobs run (RED-217). A bundle holding one is refused. A hash with a level (pool-entry, credit-entry, transaction) and `tip`/`pending` jobs are unchanged.
- **Why:** both targets built and ground pool-wide entries and layers, which no peer takes since CO-02 (D596). A `tx:` job ended `done` when the payment's pool-wide from(e) reached `until_from`, a weight only this node held, while the guides presented it as the way to make a payment safe (RED-226).
- **Refused, not moved (Black, R91 D):** the credit path has no payment measure that such a job could end on (`engine.Payment` reads the pool-wide history), and a new safety measure must come from the design docs, not from a Part C. So no job measures a payment as safe. The guides say so.
- **What it does not change:** nothing a peer takes, weighs or selects. No wire or consensus change. The unreachable runner paths (`runner.payment`, `pools` with an entry, `m.build`, `m.work`, `m.workTip`) and the `until_from` field go with CO-04. The GUI Work view's text is GUI's (CO-08).
- **Tests:** `grind.TestBlue104NoLevelTargetsRefused`, `rpc.TestBlue104GrindRefusesNoLevelTargets` and `nodepolicy.TestBlue104NoLevelJobsRefusedTheRestLoad`.

### D604. Credit-series only: the header's stated weight and five hello features are retired (W-74); CO-04, CO-14 and the rest of CO-05 move to milestone 2

- **Decision (Grey lead, R92 A, under D596):** the common header no longer carries a stated weight: after the flags comes the hop count. Wire version stays 1; under D596 nothing built before an agreed release is kept compatible. The hello features `layers-from`, `many-layers`, `parts`, `release` and `layers-by-arrival` are retired: no node lists them, `wire.OwnFeatures` holds `credit-items`, `discovery5`, `entry-weights`, `scope-lists` and `scope5` (plus `bounty` when the market is on), and `wire.Floors` drops `layers-by-arrival`. The names and type 47 are never reused.
- **Why:** after CO-02 nothing read the header's stated weight (the pool-wide chase was its only reader; the credit path states weights in types 87, 89 and 90) and no message the retired features gated is sent or taken. A floor on `layers-by-arrival` refused a peer for leaving out a feature that gates nothing (W-74).
- **Re-plan (Grey splits milestones, the owner's "split with check as well"):** CO-04 was tried in R92 A and reverted. Removing `-pool-wide` from `poon build`, `claim` and `work` breaks 25 CLI tests that read pool-wide state those flags build (history export and import, `poon history`, bounty kind 1 offers, holdings, payment selected). Those reads go with the engine core (CO-12), so CO-04, CO-14 (`poon submit entry|layer`, `/v1/entry`, `/v1/layer`) and the rest of CO-05 (bounty `entry`, the kind 1 offer, `pool_wide` on `/v1/build` and `/v1/work`) move to milestone 2. Milestone 1 now closes every way pool-wide data travels between nodes. The attempt is kept in `/mnt/project-files/source/co04-attempt-r92.patch`. Black's R91 D asks are taken: C50.1 to C50.3 and the `step8whole_test.go` fold join CO-06's done test, and CO-04's PR will list each moved test's old and new check.
- **What it does not change:** what a node takes, weighs or selects; no Credit-series message type, codec or vector. A peer whose hello still lists a retired name is kept (unknown features are skipped). A frame with the old header no longer decodes, which only a pre-Credit-series build sends.
- **Tests:** `wire.TestHeaderRoundTrip`, `TestMalformedHeaders` (a frame cut in the hop count), `TestHelloReleaseFeaturesExt`, `p2p.TestCU11OwnHelloListsEveryFloorUnderEverySetting` (the new floor list), `TestBountyFeatureOnlyWhenOn` (the build's list unchanged by `features()`), `cli.TestPeersShowOwnFeatures`.
- **Consensus:** none. A wire byte-form change: White reads it in R92 D, Black reads the header change.

### D605. Credit-series only: CO-06's last part and CO-07's milestone 1 part

- **Decision (Grey lead, R93 A, under D596):** the tests that ran "with the pool-wide path on and off" run once on the credit path: after CO-02 the test-only `noPoolWide` edit did nothing, so each ran the same check twice. `noPoolWide`, `orDefault` and `settingName` are removed, `poolWideOnOff` becomes `creditRun`, and the step 8 whole step and its joins lose their `poolWide` runs (8 runs become 6). Black's C50 gets its tests: every bounded setting a bundle carries at its floor and ceiling still lets a node reach a heavier credit history (C50.1, RED-043), a peer whose hello lists only the floors or lies still has its heavier history taken (C50.2, D186 term 3), and `poon doctor` warns on the credit path's disk wait (C50.3; doctor's chase notes split out as `chasesNotes`, same output). The docs of what milestone 1 removed are rewritten: the wire spec (the retired types in one row, Replies and Catching up for the credit path, White's four header-weight lines), the p2p and RPC module pages, the consensus audit (the P0 guard's credit-path forms), encoding, architecture and the guides. What stays inside a node until milestone 2 (`-pool-wide` builds, the engine's pool-wide history) is named as such.
- **Why:** the owner's "split with check as well": CO-06 and CO-07 were R93's items, and CO-09 is R94's. A run that repeats another proves nothing more and costs a working round's time.
- **What it does not change:** no code path a node runs except doctor's (same notes and fix). No check is dropped: `TestS819TwoNodesWithoutPoolWideSyncASeries` keeps the stronger of its two forms (14 taken by neither, 84 passed on through c and a). The P0 guard tests went with CO-02 (D599); the audit names their credit-path forms.
- **Tests:** `p2p.TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`, `p2p.TestC50HeavierWhateverTheHelloClaims`, `cli.TestC50DoctorWarnsOnTheDiskWait`; the inventory is `docs/milestones/source/co-06-inventory.md`.
- **Consensus:** none. Black reads the folded runs, the C50 tests and the audit's P0 section in R93 D.

### D606. Credit-series only: C50.1 runs every bound on b's host; a guard checks every bound reaches the node (RED-227, BLUE-105)

- **Decision (Blue, R93 C, on Black's terms):** C50.1 builds b's host as the daemon does, from the whole `p2p.FromPolicy`, a peer book from `BookLimits()` and a tracker from `TrackingConfig()`, overriding only the test's addresses, timings, log and registries, each named. `check_seconds` is not run at its ends (a pace, never an end, D153). A new test, `p2p.TestBlue105EveryBoundReachesTheNode`, fails if a bound at its floor or ceiling changes none of `FromPolicy`, `BookLimits`, `TrackingConfig` or the node's config, unless it is in a short list read directly by the node, checked against the source.
- **Why:** RED-227: the test that pins RED-043 on the credit path ran the peer-book, tracker and discovery bounds at their defaults.
- **What it does not change:** no node code. C50.1 still passes at both ends with every bound applied.
- **Tests:** `p2p.TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`, `p2p.TestBlue105EveryBoundReachesTheNode`.
- **Consensus:** none. Black reads it in R93 D.

### D607. Credit-series only, milestone 1: the final check starts (CO-09)

- **Decision (Grey lead, R94 A):** R94 A merges the round's records and Blue's BLUE-105 (D606), takes Black's R93 D asks (the consensus audit's P0 section names `TestC16DeepRivalIsWalkedBack` and `TestOrange074DeepRival`; C51 goes on milestone 2's CO-10: a credit-path partition scenario in `pkg/sim` replaces `TestPartitionScenario` and `TestLongPartitionLargerNetwork` before they go) and White's two optional `wire.md` notes (N1, N2). No code changes. The lead then runs the full `scripts/checks.sh` (every step, the long one included, no `-skip-long`) on R94 A's final `main`, and Black runs it on the same commit in R94 D, after Orange in R94 C, before confirming milestone 1 (D600: full runs only for the milestone's final check).
- **Consensus:** none.

### D608. Credit-series only: a kind 1 bounty offer does not travel; the -pool-wide help says it stays on this node (RED-228, BLUE-106)

- **Decision (Blue, R94 C, on Black's terms):** a bounty offer of kind 1, a pool-wide layer on an entry, no longer moves between nodes. A node ignores one from a peer (type 70, or inside a type 72 list) as it does an unknown kind, with no offence; lists none of its own (type 72); answers a take on one (type 73) with no lease ("no such open offer"); and answers a claim on one (type 75) as one on an offer it does not have (`Closed`), handing no layer to the engine and counting no offence. `POST /v1/bounty/work` refuses a held kind 1 offer. `POST /v1/bounty` with `entry` still posts one locally until CO-05 removes it in milestone 2 (D604), but it is sent to no peer (`sent` 0), and the reply's new `note` says so. The `-pool-wide` help of `poon build`, `claim` and `work` now says the item stays on this node, since no peer takes pool-wide data (D599), and `-credit-path=false` (`poon address`, `poon wallet`) no longer says "until the tag's floor (D524)".
- **Why:** RED-228: after CO-02 the kind 1 market was the one way left for pool-wide data to travel between nodes, so a worker could be paid for a layer that counted only in the poster's own pool-wide history. The owner's rule (D596): the pool-wide design is not supported. With this, D604's statement that milestone 1 closes every way pool-wide data travels between nodes holds for peers. Red's note: `poon history export` and `POST /v1/history/import` still move pool-wide history by file, by the owner's own choice and fully checked; that goes with CO-12.
- **What it does not change:** leveled offers (kind 2) and their list, take, grant, claim and ack, in bytes and behaviour; the wire types and offer bytes (a kind 1 offer still decodes). No consensus rule. The kind 1 code itself is removed in milestone 2 (CO-05).
- **Tests:** `p2p.TestBlue106PoolWideOffersDoNotTravel` (fails without the fix: "a peer's pool-wide offer (salt 3) was kept"), `rpc.TestBlue106WorkRefusesAPoolWideOffer`, `cli.TestBlue106PoolWideHelpSaysItStaysOnThisNode`; `cli.TestBountyMarket` (the market runs on a leveled pool-entry offer; a pool-wide post goes to no peer and the grinder does not hold it) and `cli.TestBountyMaxStrengthFlow` (leveled offers); `p2p.TestBountyOnALeveledTargetIsPostedAndTaken` unchanged.
- **Consensus:** none. Black reads it in R94 D.
