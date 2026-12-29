# Old-version leftovers: shared Source + GUI list

## Summary

The owner wants nothing left from the pre-Credit-series version, in either
layer, and wants Source and GUI to work together on it (2026-12-03 07:07 UTC).
This is the one list of every leftover across both. Source owns the rows
marked Source and GUI owns the rows marked GUI; neither edits the other's
files (Source never edits `gui/`). Where a Source removal needs a GUI change
first, the row says which comes first. Draft by the Source Grey lead
after R97 A (main e653346); GUI Grey adds and corrects its rows, then the
list goes into the repo at `docs/milestones/shared/old-version-leftovers.md`
in the next Part A of each layer.

How it was built: Source rows from the milestone 2 list
(`docs/milestones/source/credit-series-only-2.md`), Black's C52 map
(`docs/milestones/source/credit-series-only-2-map.md`, compile-driven pass:
26 files, 133 uses) and a sweep of `pkg/` for "pool-wide", "older style",
"until the first tag", "legacy" outside tests. GUI rows from a read-only sweep
of `gui/` and the GUI docs for the same words plus `-credit-path`, removed
commands and old names. Done for the whole list = the `git grep -i
'pool.\?wide\|older.style\|until the first tag'` check (CO-07b's) names
nothing as current in code or docs, in both layers.

## 1. Order between the layers

| # | GUI does first | Then Source removes |
| --- | --- | --- |
| X1 | Drop the Pools view's History export and History import forms and their e2e lines (`gui/web/static/views/pools.js` lines ~105 and ~180; `e2e/qol.mjs`, `e2e/views.mjs`) | `poon history export`/`import`, `watch.Export`, node import, `GET /v1/history/export`, `POST /v1/history/import` (the rest of CO-12a) |
| X2 | Stop sending `-credit-path` (history.js, pools.js, credits.js; e2e history.mjs, watch.mjs) = CO-08 | `-credit-path` on pools, tx, pending, unspent, history (true-only no-op since D610) |
| X3 | Drop the Watch view's pool-wide kinds (`entry`, `layer`, `selected`, `reverted`, `switch` in `views/watch.js`; `e2e/watch.mjs`) | The hub's pool-wide events (CO-12c) and their `filter.Kinds` |
| X4 | Drop the Bounty view's `pool-wide` level and `-entry` notes (`views/bounty.js` ~73, ~186) | Bounty kind 1, `KindLayer`, level `pool-wide`, RPC `entry` (CO-05b) |
| X5 | Drop parity LEFT_OUT entries for flags Source removes (`work -pool-wide/-entry`, `build -pool-wide/-parent`, `claim -pool-wide`, `grind -pool-wide`, `tx -in-serial`, `history -below`, `address -credit-path`, pool-wide filter notes) | CO-04 flags (`-pool-wide`, pool-wide `-parent`, work `-entry`) and `/v1/build`/`/v1/work` `pool_wide`. Parity only checks listed flags, so this is cleanup, not a blocker |
| X6 | Drop the Work view's `tx:TID` target, Until from reaches field (`-until-from`), "an entry hash" target words and the jobs table's `until_from` line (`views/work.js`, `views.js` ~427; `e2e/work.mjs` 232-241) | CO-04's `until_from` and the grind entry and `tx:` targets (R98) |
| X7 | Move `e2e/watch.mjs`'s set-up off `poon build -pool-wide` (line ~78, and the line ~349 note), so the script passes once the flag is gone. **Blocker for CO-04:** without it `watch.mjs` fails in R98 | CO-04 `-pool-wide` on build (R98) |
| X8 | Drop the Pools view's Submit an entry or layer form (`views/pools.js` ~225-232; parity and views e2e lines) | `poon submit entry`/`layer`, `/v1/entry`, `/v1/layer` (CO-14, R99) |
| X9 | Source first: the GUI's Simulate form (`views/crypto.js` `simForm`, `simVerdict`) follows whatever CO-10 leaves of `poon sim load/partition/attack/sizing/churn` (moved to the credit model, or gone) | CO-10 done (R103 A, D623): `attack` and `sizing` gone (unknown scenarios), with `-share`, `-threshold`, `-head-start`, `-give-up`, `-sizes`, `-k`; `load`/`churn` report `included` in place of `settled`, no `ties`; `partition` reports `winner`, `heavier_side`, `weights`; GUI next |
| X10 | Source first: `docs/guide/gui/6-reference-settings.md` loses any node.json key or limit CO-12d removes (the Settings view reads `poon policy limits`, so it needs no code change) | CO-12d (R102), then GUI |

## 2. Source rows

| # | Leftover | Where | Item | Round |
| --- | --- | --- | --- | --- |
| S1 | History export/import and their routes | `pkg/cli/historyport.go`, `pkg/watch/export.go`, `pkg/node/import.go`, `pkg/rpc/view.go` | CO-12a rest, after X1 | **done** R98 A (D613) |
| S2 | `-credit-path` true-only flag | `pkg/cli/view.go` | after X2 (CO-08) | **done** R98 A (D613) |
| S3 | `-pool-wide`, pool-wide `-parent`, work `-entry`, `pool_wide` on `/v1/build`, `/v1/work`; runner payment, pools-with-entry, `m.build`/`m.work`/`m.workTip`, `until_from` | `pkg/cli`, `pkg/rpc`, `pkg/engine`, sim runner | CO-04 | **done** R98 A (D613); engine and node builders left as S22 |
| S4 | `poon submit entry`/`layer`, `/v1/entry`, `/v1/layer` | `pkg/cli/submit.go`, `pkg/rpc` | CO-14 | **done** R98 A (D613) |
| S5 | Bounty kind 1, `KindLayer`, level `pool-wide`, RPC `entry` | `pkg/bounty`, `pkg/rpc/bounty.go`, `pkg/p2p/bounty.go` | CO-05b (after GUI X4 or same round) | **done** R99 A (D615) |
| S6 | Pool-wide pending pool before the credit set (`lacksInputs`, `CreditOnlyPending`, handleTx) | `pkg/engine`, `pkg/node/creditpending.go` | CO-12b | **done** R100 A (D617); `HandleTx` kept for old pool logs and the sim until CO-12c and CO-10 (S7, S9) |
| S7 | Pool-wide intake (`HandleEntry`, `handleLayer`, `afterSwitch`, `syncCredits`, `AddCarried`), pool-wide parts of builder/rival/settle/snapshot; hub's pool-wide events | `pkg/engine`, `pkg/watch/hub.go` | CO-12c (with GUI X3) | **done in part** R101 A (D619): `afterSwitch`'s mirror, `syncCredits`, the node's intake and the hub's pool-wide events went; the engine's `HandleEntry`/`HandleLayer`/`HandleTx`, `BuildEntry`, `GrindLayer`, `poolState` and `snapshot.go` stayed for `pkg/sim` and the node's pool-log replay; **done** R103 A (D623) |
| S8 | Node pool logs, pool-wide snapshot/bodies, pool-wide node.json keys and limits; pool-wide reads in grind jobs, p2p bounty/forward, cli submit; `watch.Pools` and follow reply's pools. The pool-log writer, reached only by tests since CO-12c: `Node.record`, `storeFailed` (`node.go`), `noteAppend`, `snapshotLater` (`snapshot.go`), and the test helpers in `export_test.go` that call them (`HandlePoolWideTx`, `HandlePoolWideEntry`, `HandlePoolWideLayer`, `BuildPoolWide`, `WorkPoolWide`) (RED-234, D620) | `pkg/node`, `pkg/nodepolicy`, `pkg/grind`, `pkg/p2p` | CO-12d | **done** R102 A (D621) |
| S9 | Simulator's older-style model and pool-wide scenarios (C51 replacement first) | `pkg/sim`, `pkg/cli/sim.go`, `cluster.go` | CO-10 | **done** R103 A (D623), with the engine's pool-wide core (S7, S22) |
| S10 | Packages `pkg/history`, `pkg/entry`, `pkg/chase`, pool-wide `pkg/mempool`; engine `History`/`Holdings`/`Payment`; pool-wide entry vectors | whole packages | CO-12e | **done** R104 A (D625); with `layer.GrindSearchChunk`, `weight.OfHashes`, `sim.Sim.Pool` (RED-236 item 3); entry vectors frozen in `vectors.json` |
| S11 | Docs describe the Credit-series node only | architecture, modules, glossary, encoding, audit | CO-07b | **done** R105 A (D627); records keep their history; stale code comments and dead p2p fields went too |
| S12 | Fixed sleeps in tests CO-12 keeps | `pkg/p2p` tests | CO-15 | **done** R105 A (D627): connect-then-push sleeps wait for `linked`/`linkedFor`; window checks stay |
| S13 (new) | `showedPoolWide` peer flag and its uses | `pkg/p2p/peer.go` ~166 | propose: CO-12d | R102 |
| S14 (new) | `pkg/credit` comments and the D117 uncapped pool-wide tx count path | `pkg/credit/credit.go` ~22, ~136 | CO-12e | **done** R104 A (D625): comments only; no cap added (D117) |
| S15 (new) | `layer.Layer` (the pool-wide entry's layer) beside the leveled layers | `pkg/layer/level.go` ~52 | CO-12e | **done** R104 A (D625): its codec went; `Layer` stays as the grind search and rate form, checked by the vectors' layer values (Black, C52.7) |
| S16 (new) | Grind schedule's "pool-wide target, as every schedule from before" default | `pkg/nodepolicy/nodepolicy.go` ~212, `grindjob.go` | propose: CO-12d | R102 |
| S17 (new) | `docs_test` `droppedCommands`/`droppedFlags` and `renamed` map stay for records only; check no current doc needs them | `pkg/cli/docs_test.go` | CO-07b check | **done** R105 A (D627): no current doc needs them; they stay as the records-only guard |
| S18 (new) | Watch kinds `tx` and `dropped` are emitted from the pool-wide intake today; they stay as kinds and Source re-emits them from the credit set (`tx` when a transaction is taken, `dropped` when the credit set drops one). `grind` stays as is. `entry`, `layer`, `selected`, `reverted`, `switch` go | `pkg/watch/hub.go`, `pkg/filter` | CO-12b/CO-12c (with GUI X3) | **done in part** R101 A (D619): `entry`, `layer`, `selected`, `reverted`, `switch` gone; `tx` comes from the node's credit-path intake (since CO-12b). **Done** R102 A (D621): `dropped` is sent from the credit set's own drops (recheck and age) |
| S19 (GUI Grey) | Views list filter flags they refuse: pools, pending, unspent, tx, history list `-address`, `-address-policy`, `-tid` (pools also `-pool`, `-serial`; unspent and tx `-pool`); layers lists them plus `-serial`. Each view lists only the flags it takes | `pkg/cli/view.go` (`addView`), `pkg/filter` (`ItemFlags`), `pkg/cli/creditviews.go` | with CO-04 | **done** R97 C (BLUE-107, D611) |
| S20 (GUI Grey) | `-bytes` on `build`, `build credit|pool` and `work` prints hex only `poon submit` takes; goes with `poon submit` (GUI drops its "Also print the hex" boxes then) | `pkg/cli/node.go` `addBytes`, `buildcredit.go` | CO-14 | **done** R98 A (D613) |

| S21 (new, R98) | Grind `layer_floor` and `layer_rate` and `node.WorkWith`'s `KeepMax`: only the removed pool-wide runner read them | `pkg/nodepolicy`, `pkg/grind`, `pkg/node` | CO-12d (with X10) | **done** R102 A (D621) |
| S22 (new, R98) | Engine `BuildEntryOn`, `ClaimParent`, pool-wide `Build`/`BuildEntry*`; `node.BuildOn`, `Build`, `Work`, `WorkWith`: no command calls them since CO-04 (tests only) | `pkg/engine`, `pkg/node` | CO-12c | **done** R101 A (D619); engine `BuildEntry`/`BuildEntryWith`/`GrindLayer` went in R103 A (D623) |
| S23 (new, R98) | RPC replies' `entry` (`BuiltReply`) and `layer` (`LeveledReply`) hex fields, always empty in poon's output since S20 | `pkg/rpc` | CO-12d | **done** R102 A (D621) |

GUI plan (GUI Grey, 2026-12-03): one GUI change now, before Source R98 A,
takes X1 to X8 (G1 to G9, G11 to G15, G18, G19), with LEFT_OUT reasons for
each flag or command `poon` still lists, saying which Source row removes it;
Source deletes those LEFT_OUT entries in the same PR that removes the flag
(parity fails on a listed flag with no form and no entry). X9 and X10
follow Source.

## 3. GUI rows

| # | Leftover | Where | Note |
| --- | --- | --- | --- |
| G1 | History export/import forms | `gui/web/static/views/pools.js`, e2e qol/views | = X1, first |
| G2 | `-credit-path` on every read | history.js (22), pools.js (5), credits.js (2); e2e history.mjs (19), watch.mjs (11), parity.mjs (9) | = X2, CO-08 |
| G3 | Watch view's pool-wide kinds | `views/watch.js` 10-18; `e2e/watch.mjs` | = X3, with Source CO-12c |
| G4 | Bounty view pool-wide level and `-entry` note | `views/bounty.js` ~73, ~186 | = X4 |
| G5 | Pools view comments on pool-wide `-parent`, `work -pool-wide`, "until the first tag (D512, D524)" | `views/pools.js` ~116, ~130-132 | comments describe a removed path |
| G6 | Parity LEFT_OUT reasons naming pool-wide, older style, D524, "kept for" | `e2e/parity.mjs` (~26 lines) | = X5 |
| G7 | `payment`/`holdings` LEFT_OUT_SUBS entries ("older form ... kept for scripts") | `e2e/qol.mjs` 402-403 | commands removed in D610; entries now stale |
| G8 | OLD_NAMES strip in e2e (`dropOldNames`) | `e2e/lib.mjs` 17-97, `e2e/qol.mjs` 18-22 | already carried as GC-03 (C-G2): drop |
| G9 | `tx -in-serial` example in copy-line test | `gui/web/copyline_test.go` 27 | flag removed in D610 |
| G10 | GUI docs naming `holdings`, `payment`, `pools -credit-path`, pool-wide `-parent` | `docs/gui.md` 152, 156; `docs/guide/gui/` (credit-path anchors) | GUI's docs |
| G11 | GUI Go server | `gui/server`, `gui/jobs`, `gui/shell`, `gui/web`, `gui/cmd` | Checked by GUI Grey: the server only proxies `poon` command lines; no route or field is pool-wide. Only `gui/web/copyline_test.go` 27 (= G9) |
| G12 | Work view `tx:TID`, `-until-from`, entry-hash targets, jobs table `until_from` | `views/work.js` 18, 32, 38, 51, 131, 231, 235, 435, 439; `views.js` 427; `e2e/work.mjs` 232-241 | = X6 |
| G13 | `e2e/watch.mjs` builds a pool-wide entry as set-up | `e2e/watch.mjs` 78, 81, 349 | = X7, before R98 |
| G14 | Submit an entry or layer form | `views/pools.js` 225-232; e2e | = X8 |
| G15 | Watch view's pool-wide kinds: also `dropped`? (Source to say which of `tx`, `dropped`, `grind` stay) and the perf fixture's pool-wide events | `views/watch.js`; `gui/perf/perfgui/main.go` 103-116, 149, 173 (`entry`, `layer`, `selected`, old `portion`) | with X3 |
| G16 | Simulate form on the older-style model | `views/crypto.js` `simForm`; `e2e` sim lines | **done** after CO-10 (D623): scenarios load, partition and churn; no Pool sizes field; the verdict reads `included`, and `winner` against `heavier_side` for a partition, with no `ties` |
| G17 | Settings reference keys | `docs/guide/gui/6-reference-settings.md` | = X10, after CO-12d: **done** after R102 A |
| G18 | `docs/FEATURES.md` GUI rows naming history export/import, Submit, pool-wide reads, `tx:` | `docs/FEATURES.md` (GUI part) | with each GUI step |
| G19 | e2e negative checks that name removed reads (`no pool-wide tx`, `no -entry read`, `history.mjs` 157, 205; `views.mjs` 269) | e2e | with X2: a check for a flag `poon` no longer has goes, it tests nothing |
| G20 | The old `#/explore?…` link redirect (an old GUI shim from GUI round 3) | `web/static/app.js`, `render.js`; `e2e/watch.mjs`; `docs/gui.md` | GUI only |
| G21 | Build and Add a layer's "Also print the hex" boxes (`-bytes`) | `views/pools.js`; `e2e/views.mjs` | with S20 (GUI first) |
| G22 | The LEFT_OUT entries the GUI change adds for flags and commands `poon` still lists (S1 to S4, S7, S19, S20): each says which S row removes it | `e2e/parity.mjs`, `e2e/qol.mjs` | **done** after R101 A (D619): every entry is deleted, the last being the `watch -kind` choices (S7) |
| G23 | The e2e stdin tests ran `submit entry -f -` | `e2e/terminal.mjs`, `e2e/views.mjs`, `e2e/streams.mjs`, `gui/server/server_test.go` | moved to `peers import -` so CO-14 breaks nothing |
| G24 (new, R98) | The Work view's "from" column reads a job event's `from`, which Source no longer sends (`Event.From` went with `until_from`, D613) | `views/work.js` | **done** after R98 (GUI cleanup PR) |
| G25 (GUI Grey, after R98) | The Node view's status lines and totals that read pool-wide fields: the entry cache (`bodies`), pool snapshots (`snapshots`), and the Followed pools totals' `entries`, `inactive_histories`, `waiting` and `stored_records` | `views/node.js` (`statusNotes`, `totalsTable`) | **done** on the GUI side (after R101 A): the Node view runs plain `poon status` (no `-counts`), reads only release, file_limit, port_map, policy_changed, bounty and the new series[] {series, builtin, pending}; no entry cache, snapshot or replay lines, no Each pool panel, no `-reverify` box; parity lists `status -counts` and `node -reverify` until CO-12d merges |
| G26 (GUI Grey, after R98) | The Work view's layer floor and layer rate (Schedule defaults fields, the schedule's Defaults line), and the Health check's fix button for `grind schedule set -layer-rate` | `views/work.js`, `views/node.js`; `e2e/work.mjs`, `e2e/watch.mjs` | **done** on the GUI side (after R101 A): no Layer floor or Layer rate fields, no layers in the Defaults line, no fix button for `grind schedule set -layer-rate`; parity lists `grind schedule set -layer-floor`/`-layer-rate` until CO-12d merges |
| G27 (GUI Grey, R98 D) | The Build an entry form sent `-for`, which Blue's RED-231 fix removes from `poon build` and `/v1/build` (White's W-77, D614); `-device` and `-threads` stay, for the layer with `-work` (White's N1) | `views/pools.js`; `e2e/views.mjs`, `e2e/parity.mjs` | **done**: Build sends no `-for`, keeps Device and Threads; no parity entries left after #1094 |
| G28 (GUI Grey, after R101 A) | The Watch view's weight column and `(void)` mark read the event's `weight` and `void`; after CO-12c (D619) `void` is gone and `weight` is no longer set | `views/watch.js`, `gui/perf/perfgui/main.go` | **done** after R101 A; Source drops the unset `weight` field when it suits (no GUI reader left) |

**GUI status (2026-12-03, GUI Grey):** G1 to G15, G18 to G21 and G23 are
done in one GUI change (the PR that brings this list into the repo):
X1 to X8 are done on the GUI side, so Source may take S1 to S4, S7, S19
and S20 whenever its rounds reach them. Open: G16 (after CO-10), G17
(after CO-12d), and G22 (after each Source removal).

**Source status (R98 A, D613):** S1, S2, S3, S4 and S20 are done, and S19
was done in R97 C. GUI Grey may now delete the G22 entries for S1 to S4,
S19 and S20, and take G24.

**Source status (R99 A, D615):** S5 is done (bounty kind 1, `KindLayer`,
level `pool-wide`, the RPC's `entry` and `find_pool`, the post reply's
`note`).

**GUI after R98 (GUI Grey):** the G22 entries for S1 to S4, S19 and S20
are deleted, with the view-filter and `-kind` notes for flags `poon` no
longer lists; G24 is done. G22 keeps only the `watch -kind` choices (S7).
New: G25 and G26, GUI first before CO-12d.


## 4. What is not a leftover

- Records keep the words of their time: `docs/decisions.md`, `docs/archive/`,
  findings, proposals, reviews, round notes, CHANGELOG.
- Message type numbers are never reused (D516); the removed types stay
  named as removed in `pkg/wire` and answer as unknown.
- Types 14 and 19 stay as type 84's in-memory forms (C49, D598).

**GUI after R98 D (GUI Grey):** G27 is done: Build an entry sends no
`-device`, `-threads` or `-for`. Parity lists them under `build` in
LEFT_OUT until Blue's RED-231 fix merges in Source R99 A.

**GUI after R99 A #1094 (GUI Grey):** Build an entry has its Device and
Threads fields again (poon build keeps them with `-work`) and no For; the
parity `build` entries are deleted. G27 is closed.

**GUI after R101 A #1109 (GUI Grey):** the parity `watch -kind` choices
are deleted, so G22 is closed. G28 is done: the Watch view has no weight
column or `(void)` mark. Open on the GUI side: G16 (after CO-10), G17
(after CO-12d), and G25 and G26 (GUI first, once Source's final CO-12d
status-field list arrives).

**GUI before R102 A (GUI Grey):** G25 and G26 are done on the GUI side,
from Source's final CO-12d list. Until CO-12d merges, the Followed pools
table shows only once `poon status` prints series[], and parity lists
`status -counts`, `node -reverify` and `grind schedule set -layer-floor`
and `-layer-rate` (GUI Grey deletes them after CO-12d). The settings
import e2e now changes `credit.keep_versions` instead of
`entry_cache_mib`. Source may land CO-12d.

**GUI after R102 A #1116 (GUI Grey):** the parity entries for `status
-counts`, `node -reverify` and `grind schedule set -layer-floor` and
`-layer-rate` are deleted, so G25 and G26 are closed. G17 is done: the GUI
settings reference no longer lists `entry_cache_mib` or `snapshot_every`.
The other CO-12d removals (`k`, `ties`, `recent_window`,
`p2p.fast_catch_up`, `p2p.depth_limit`, the follow reply's pool rows, the
pool and entry gauges, doctor's lowered-value fix) had no GUI reader. Open
on the GUI side: G16 (after CO-10).

**GUI after CO-10 #1122 (GUI Grey):** G16 is done: the Simulate form
offers load, partition and churn only, and its verdict reads the new
fields. The parity sim tuning list drops the flags CO-10 removed. Every
G row is now done on the GUI side.
