# RED-235: CO-12d left doctor counting a store per followed pool, the void switch moving old pool logs, and the guide's bodies and snapshots lines

| Field | Value |
| --- | --- |
| Severity | Low. No fork, no payment or claim goes wrong. These are leftovers of the removed pool logs, against D596 and the owner's "nothing left over". One of them gives a false warning (doctor). One of them changes the old `pools/` directory, which D621 says is "not read and not changed" |
| Label (triage) | **In-round** (proposed) for items 1 to 3: this round's change (#1116, D621) left them. Item 4 is backlog housekeeping. Grey decides |
| Status | fixed |
| Fixed by | items 1 to 3 by BLUE-113 (#1119, D622); backlog part closed in R103 A (D623) |
| Found | Source Round 102 Part B, on `main` 5f6562f (#1116, D621) |
| Area | `pkg/cli/doctor.go` lines 191 to 199 (open-files) and `reasons` (line 401); `pkg/nodepolicy/filelimit.go` (`FileLimit`, `CheckFileLimit`, `String`, `FollowedPools`); `pkg/node/switch.go` `applyVoid` (lines 345 to 441); `docs/modules/node.md` line 131; `docs/guide/headless/7-troubleshooting.md` lines 26, 32 and 33; `docs/guide/headless/4-how-to-run-stop-and-update.md` line 30; `docs/backlog/source.md` lines 91 and 93 (ORANGE-033) |
| For Black | Nothing: a local check, a start-up file move and docs. No verdict, weight or byte form |
| Tested | By reading and running tools. deadcode (v0.53.0) against 5cf54db: `cli.reasons` is newly unreachable; also new are `entry.Decode`/`DecodeFrom`, `layer.Decode`/`DecodeFrom`, `history.NewBodyCache` and `history.Restore` (item 4). `git grep` finds the lines named here |

## What is wrong

1. **Doctor still counts one store per followed pool.**
   - The node now checks its file limit against its pool item logs only (`node.go:272`, `CheckFileLimit(uint64(itemLogs))`; D621 dropped `FollowedCount()`).
   - `poon doctor` still calls `CheckFileLimit(p.FollowedPools(accepted))`. Its comment says "One store file per pool in use".
   - `FileLimit.String` still says "one store file per pool in use ... stores of more pools ... fail with too many open files".
   - With no pool logs, that count is wrong. A policy that follows a whole series of many pools gets a warning and a "raise the open file limit to at least N" fix for files the node no longer opens. For example, 256 test series of 1,024 pools ask for 262,400.
   - The node's own start log and `status`'s `file_limit` use the right count, so doctor and the node now disagree.
   - The guide's `open-files` row (troubleshooting line 26) says "fits the pools followed".
2. **The void switch still moves old pool logs.**
   - `applyVoid` runs on start after a batch-version switch. It reads `pools/SERIES/`, picks every `K.log*` file whose pool is in a void batch, and renames it into `pools/SERIES/void/BATCH/`. Those are the pool-wide logs that D621 says are no longer written, and that "an older build left" and are "not read and not changed".
   - So the node still changes that directory, against D621's rule and `TestCO12dAnOldPoolLogIsNotRead`'s intent. The move is work for files nothing uses.
   - `docs/modules/node.md:131` still says "the next start moves the void pools' stores to `pools/SERIES/void/BATCH/`".
   - Clearing the void entries in `versions.json` (the end of `applyVoid`) is still needed. Only the store move is a leftover.
3. **The guides still describe pool logs.**
   - `7-troubleshooting.md` lines 32 and 33 list doctor lines `bodies` ("entries read back from disk") and `snapshots` ("pool snapshots and their age"). D621 removed both checks.
   - `4-how-to-run-stop-and-update.md:30` says the node "saves its state, writes snapshots and exits".
   - `cli.reasons` ("the per-pool reasons a status reply carries", D184) has no caller left.
4. **Housekeeping (backlog).**
   - `docs/backlog/source.md`'s ORANGE-033 rows (lines 91 and 93) are about `poon status -counts`, which D621 removed. They can be closed as moot.
   - deadcode lists `entry.Decode`/`DecodeFrom`, `layer.Decode`/`DecodeFrom`, `history.NewBodyCache` and `history.Restore` as newly unreachable. Their only reader was the node's pool-log replay, and `pkg/sim` does not use them. They can go now, or be named in the CO-10 row with the rest of `pkg/history` and `pkg/entry`.
   - The `dropped` events D621 brings back carry only series and tid. So `poon watch -address A` or `-serial N` never matches one, though the engine knows the credit for a recheck drop (`Dropped.Credit`). That is a feature gap, not a leftover, so it is for Green or Grey to weigh. The guide's `-address ADDRESS -kind tx,carried,void` example does not offer `dropped`, so nothing promises it.

## Suggested fix (Red does not implement)

1. **Doctor.** Count what the node counts. Either drop doctor's open-files check (the node already reports `file_limit` in `status` and its start log), or have it count the pool item logs the data directory holds (one a batch version). Make `FileLimit`'s comments and `String` say "one log per batch version", and update the guide row. If `FollowedPools` then has no caller, remove it.
2. **Void switch.** Remove the store move from `applyVoid`, and keep only the `versions.json` clearing. Remove or change the tests that build pool logs to test the move (`switch_test.go`, `blue064_test.go`, `blue067_test.go`) and `node.md:131`. A node then never touches `pools/`.
3. **Guides.** Remove the `bodies` and `snapshots` rows, change "writes snapshots" to "saves its state", and remove `cli.reasons`.
4. **Backlog.** Close the ORANGE-033 rows as moot. Remove the six decoders and helpers now, or name them in CO-10's row.

## Test to keep

- `poon doctor` with a policy following a whole large series and a soft limit above the item logs plus room gives no open-files warning.
- A start after a void switch with a `pools/SERIES/K.log` present leaves the file where it was, and clears the void entry.
- `docs_test` (or a grep test) finds no `bodies` or `snapshots` doctor line in the guides.

## Resolution

Items 1 to 3 fixed in R102 Part C by BLUE-113 (D622): `poon doctor`'s open-files check, the void switch and the guides' doctor lines. The backlog part was closed in R103 A (D623). The file's status was set with RED-238's records fix.
