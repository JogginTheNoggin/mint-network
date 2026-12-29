# BLUE-103: the p2p keys and Config fields only the pool-wide path read are removed

| Field | Value |
| --- | --- |
| Fixes | RED-225 |
| Branch | `claude/project-thread-cvebc8` (PR against `main`) |
| Base | `main` @ `5de2e78` (Source round 90 Part A, CO-02) |
| Code | `2b92986` |
| Decisions | D601 |
| Review | Node policy only. Nothing the node takes, weighs or selects changes, and no kept setting changes its default or bound (Black term 1). There's no new confirm step (term 2). Removed keys load as plain unknown settings, with no old-name list (term 3, lead's direction under D596). Red's reflection test is added (term 4). No wire or consensus change. |

## Summary

- **Removed node.json keys:** `p2p.no_confirm`, `no_notices`, `gap_order` (and its `score`/`gap` check), `arrival_max` (and `BoundArrivalMax`, so `poon policy limits` no longer lists it), `entry_limit`, `hash_limit` and `layer_limit`. Before CO-02, each was read only in `chase.go`, `serve.go` or `forward.go`'s removed branches.
- **`chunk_size` stays.** Red counted it as dead, but `discovery.go` still sends it in every follow and peer-list request. `p2p.Config.Limits` (`wire.Limits`) becomes `Config.ChunkSize`, with the same default of 1 MiB, and `wire.Limits` is removed.
- **Dead `Config` fields removed** (filled only in `fill()` or `DefaultConfig`): `NoConfirm`, `NoNotices`, `GapBySize`, `ArrivalMax`, `ServeEntries`, `ServeHashes`, `RequestTimeout`, `ChaseSlice`, `WeightlessPages`, `ProgressGrace`, `ProgressTTL`, `LayersWhole`.
- **Old node.json files:** a removed key is now an unknown setting (W-1, D184). The file loads, every other setting is read, the key is kept on save (also by `poon policy build`), and the node starts (RED-217). `gap_order: "points"` is no longer refused. There's no list of removed keys (D596): the lead declined W-75's conditions 1 and 3.
- **Generic wording for any unknown key (the lead's ruling, White's remaining W-75 point):** `poon doctor`'s unknown-setting line is now a **warning** (it was a note): "N settings this release does not know (from another release, or misspelt), kept on every save but not used", with the fix "remove them from node.json, or run the release that wrote them". A bundle still refuses an unknown key, and `NewerKeyHint` now reads "a setting this release does not know (from another release, or misspelt): remove it, or export the bundle again without it" (no "newer poon: upgrade").
- **Docs:** the keys are gone from the headless and GUI settings references, `running-a-node.md`, `modules/nodepolicy.md`, `modules/p2p.md`, `modules/wire.md`, `protocol/wire.md` and `FEATURES.md`. The settings reference and `running-a-node.md` say the node does not confirm a stated weight with a second peer.
- **Hello features:** left for R91. Changing them is a wire change with White (`co-02-inventory.md`, "Left for R91", now listing all six).

## Tests

- `TestBlue103EveryConfigFieldIsRead` (`pkg/p2p`) parses every non-test file under `pkg/`. It fails when a `p2p.Config` field is used only in `DefaultConfig`, `fill` or `FromPolicy`. Mutation: adding `NoConfirm bool` back to `Config` makes it fail.
- `TestBlue103RemovedP2PKeysLoadAsUnknown` (`pkg/nodepolicy`): a node.json holding the seven keys loads, keeps `max_peers` and `chunk_size`, validates, and names each key as unknown. `p2p.arrival_max` is no longer a bounded setting.
- `TestBlue103RemovedP2PKeysRefusedInABundle` (`pkg/nodepolicy`): a bundle setting any of the seven is refused, naming the key, with the reworded hint.
- `TestBlue103DoctorWarnsOnRemovedP2PKeys` (`pkg/cli`): doctor gives one warning naming all seven, with the remove fix; `poon policy build` loads the file and keeps the keys on save.

Test inventory:

| Test | Change |
| --- | --- |
| `nodepolicy.TestGapOrder` (`gaporder_test.go`) | removed with `gap_order` |
| `p2p.TestRequestTimeoutBelowChaseSlice` (`round11_test.go`) | removed: both fields were dead (D143's relation has nothing left to hold) |
| `TestS705KPerPoolAndTheArrivalCap`, the step 7 bound lists (`s707` in nodepolicy and cli, `step7whole`, `step6order`), `limits_test` setter | `arrival_max` dropped; `top_k` and the rest unchanged |
| `blue018_test` `hostile()`, `blue019_test`, `p2p.TestFromPolicy` | removed keys dropped; `chunk_size` checked instead |
| `p2p` `claims_test` `heavierOnlyByClaims` | node b's `EntryLimit = 1` dropped (nothing read it) |
| `p2p_test`, `settings_extremes_test`, `check_never_off_test` start helpers | `RequestTimeout`/`ChaseSlice` assignments dropped |
| `nodepolicy.TestSettingsImportNamesDefences` (`blue018_test`) | `p2p.no_confirm` dropped from the expected defences (the key is gone; Black's note) |
| `cli.TestUnknownInsideListEntriesNamed` (GREEN-057) | expects a warning, not a note, for a kept unknown setting: the new rule (lead's ruling), not a loosened test |
| `nodepolicy` bundle test (W-62) | comment reworded; still checks `NewerKeyHint` |
