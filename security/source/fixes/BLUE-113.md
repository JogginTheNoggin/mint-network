# BLUE-113: doctor counts what the node counts; the void switch leaves pools/; an old pools/ is named

| Field | Value |
| --- | --- |
| Fixes | RED-235 items 1 to 3; White's W-79 (R102 D); Black's gofmt note |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `416b677` (`5f6562f`, Source round 102 Part A, CO-12d, D621, plus GUI #1118) |
| Decisions | D622 |
| Review | Black R102: (a) a switch's fork, rival write, node.json order, retry, `DropBatchPending` and `emitVoid` as before, with the switch tests unchanged; (b) an older `versions.json` with `void` entries still loads with the same versions; (c) the doctor change is display only, with no node.json bound moving. White R102: drop `void` together with the move, with a test and the key's removal named in the decision (freeze list); W-79 (say that an old `pools/` is there, change nothing). |

## Summary

1. **Doctor's open-file count.** `poon doctor` counts the pool item logs the data directory holds (`node.PoolItemLogs`: `versions/SERIES/BATCH.log` and an implied series' `credit-pools.log`, one per batch version), which is what the node counts at `Open`. It used to count one store per followed pool. `nodepolicy.FollowedPools` had no other caller, so it goes with its two tests. `FileLimit`'s comments and `String` say "one pool item log per batch version". The guide's `open-files` row says the same.
2. **The void switch.** `applyVoid` and `setAsideDir` go: they only moved an older build's pool logs under `pools/SERIES/` into `void/BATCH/`. The `void` list in `versions.json`, which existed only to drive that move, goes with them: `versionsEntry` loses `Void`, and a switch writes no void entries. `readVersions` is a plain `json.Unmarshal`, so an older file's `void` key is not read, and it goes on the next write of that series' entry. The switch itself is unchanged: the same fork, the rivals written first with `writeVersionsEntry` and node.json second, the same failure retry, and `DropBatchPending` and `emitVoid` for the batches moved out, now listed directly from the fork. `node.md` is updated.
3. **Guides and the uncalled helper.** The troubleshooting guide loses the `bodies` and `snapshots` rows. The run guide's "writes snapshots and exits" becomes "saves its state and exits". `cli.reasons` goes.
4. **W-79.** When the data directory has a `pools/` directory, `Open` logs one warning naming it and its size in bytes, and `poon doctor` adds an `old-pools` warning whose fix is `remove <dir>/pools`. Nothing in it is read, moved or deleted (`node.OldPools` only sums file sizes). The guide has an `old-pools` row.
5. **gofmt.** `pkg/nodepolicy/bundle.go` `ExportPolicy`: whitespace only (Black's note), so the round's gofmt step passes.

Not done (backlog, optional): the ORANGE-033 backlog rows (Grey's file) and the decoders deadcode lists (`entry.Decode`/`DecodeFrom`, `layer.Decode`/`DecodeFrom`, `history.NewBodyCache`, `history.Restore`), which are left for Grey or for CO-10's row.

## Tests

- `node.TestBlue113AnOlderVoidListIsNotRead` (new, replaces `TestVoidOfAnUnfinishedSwitchIsDropped`): a `versions.json` with a `void` list naming a batch off the running chain loads; the node runs the same chain and holds both rival releases; the void pool's old store under `pools/` is left byte for byte, nothing is set aside, and the next `SaveVersions` writes no `void`. On the old code it fails (the store was moved).
- `node.TestHeavierVersionIsRun`: after the switch and two starts, the old chain's pool stores are left byte for byte and nothing is set aside (it checked the move before). On the old code it fails.
- `node.TestBlue113OldPoolsAreNamedAndLeft` (new): with a `pools/` file, the start log names `pools/` and its 25 bytes, and the file is unchanged; with an implied series' item log, `PoolItemLogs` is 1 and the node's need is 1 plus `FileRoom`; without `pools/`, nothing is logged. With the warning off it fails.
- `cli.TestBlue113DoctorCountsItemLogsAndNamesOldPools` (new): on a fresh `-example` node, `open-files` needs `FileRoom` and no more; a `pools/` file gives an `old-pools` warning naming the folder and its bytes, and is left unchanged. With 4 added to the count it fails.
- `cli.TestBlue113GuideDoctorLinesAreDoctorChecks` (new): every line the troubleshooting guide explains is a check `doctor.go` can print. With the old guide it fails on `bodies` and `snapshots`.
- Removed with what they tested: `TestBlue064VoidEntriesAreChecked`, `TestBlue067SetAsideStoresAreNeverReplaced`, `TestOrange069VoidSetsAsideOnlyItsPools`, `nodepolicy.TestFollowedPools`, `TestBlue092FollowedPoolsSaturates`. The other switch tests (`TestBlue067SwitchWaitsForTheSelectionToSettle`, `TestBlue067FailedSwitchWriteIsNotTheItems`, the `TestBlue099` switch) pass unchanged.
