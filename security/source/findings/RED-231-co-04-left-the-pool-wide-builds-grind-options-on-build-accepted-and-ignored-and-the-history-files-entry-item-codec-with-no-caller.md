# RED-231: CO-04 left the pool-wide build's grind options on build, accepted and ignored, and the history file's entry item codec with no caller

| Field | Value |
| --- | --- |
| Severity | Low. No fork, nothing a node takes or selects changes, and every removed flag, field and route answers as an unknown (checked on a live node). But the owner's rule (D596; 07:07 UTC: nothing left of the old version) is not met. `poon build` and `POST /v1/build` still take the options that only the pool-wide build used, and ignore them, while the docs promise they work. A decoder that only the history file used stays in `pkg/wire`, with no caller and no test |
| Label (triage) | **In-round** (proposed): both are leftovers of CO-04 and S1 (D613). Grey decides |
| Status | fixed |
| Fixed by | BLUE-109 (D614) |
| Found | Source Round 98 Part B, on `main` 96fb483 (#1091, D613) |
| Area | `pkg/rpc/rpc.go` `BuildRequest` (embedded `GrindOptions`), `build`; `pkg/rpc/creditbuild.go` `buildPending`; `pkg/cli/node.go` `buildCmd` (`addGrindOptions`), `poolArgs`; `pkg/rpc/rpc.go` `PoolRef.key`; `pkg/wire/messages.go` `EntryItem`, `EncodeItem`, `DecodeItem`, `decodeEntryItem`, `EntryItem.Size`/`encode`; `docs/modules/poon.md` (build row), `docs/modules/rpc.md` (`POST /build` row) |
| For Black | Part 2 touches `pkg/wire/messages.go`: please confirm `EntryItem` is not one of the type 14 or 19 in-memory forms C49 (D598) keeps. By reading, it was the pool-wide entry item of the old replies and the history file, and nothing reaches it |
| Tested | Live node from 96fb483. `POST /v1/build {"pool":1,"for":"30s","device":"nosuch","threads":99999}` goes to the build, no 400. `poon build -pool 1 -for 30s -device nosuch -threads 99999` is accepted. `deadcode ./cmd/...` (v0.53.0, Go 1.27.4) on a440f20 and 96fb483. `git grep` finds no caller or test of `EncodeItem`/`DecodeItem` outside `messages.go` |

## What is wrong

**1. Build takes grind options it no longer uses.**
- `BuildRequest` still embeds `GrindOptions` (`device`, `threads`, `for`). Before D613 only the `pool_wide` branch read them (`h.plan`, `grindCtx`). Now `build` sends every request to `buildPending`, which never calls `plan` or reads `for`.
- A request with `"device":"nosuch","threads":99999,"for":"30s"` is not refused. The two invalid values are never checked, and `for` bounds nothing: the build runs up to `max_tries` (2^24) per credit, as with no `for`. `build`'s own `case req.MaxTries == 0 && req.For == ""` is a leftover too.
- `buildCreditOn` (with `previous` and `txs`) does refuse the same options, so the two branches of one route disagree.
- `poon build` (plain form) still registers `-device`, `-threads` and `-for`. It passes `-device` and `-threads` only to `-work`'s layer, and never reads `-for`. So `poon build -pool 1 -for 30s` silently ignores `-for`.
- The docs say the opposite. `docs/modules/poon.md` says "`-for` bounds the time instead (up to 4m). The reply's `grind` says the device, grinder, threads…". But `PendingBuildReply` has no `grind` field. `docs/modules/rpc.md`'s `POST /build` row says `for` (up to 4m) bounds the time.

**2. The history file's entry item codec has no caller.** The CO-02 inventory kept `EntryItem`, `EncodeItem` and `DecodeItem` in `pkg/wire` for "ledger export and import, milestone 2". S1 removed export and import, but not these.
- `deadcode` now lists `EncodeItem`, `DecodeItem`, `decodeEntryItem`, `EntryItem.encode` and `EntryItem.Size` as unreachable.
- Nothing calls them, tests included, and no fuzz target covers them.
- That is a decoder of peer-shaped bytes kept with no use and no test. The milestone list's CO-12e row names `wire/messages.go` only for its `pkg/entry` import, not this codec.

**3. Two helpers are newly dead.** `deadcode` also lists `cli.poolArgs` (only the pool-wide build's next step used it) and `rpc.PoolRef.key` (only the pool-wide build and work used it).

## Suggested fix (Red does not implement)

1. Drop `GrindOptions` from `BuildRequest`, so `device`, `threads` and `for` on `POST /v1/build` are unknown fields (D597), as `pool_wide` is. Drop the `For` case in `build`.
   - On `poon build`, keep `-device` and `-threads` only as `-work`'s options. Say so in their help, or refuse them without `-work`. Remove `-for`.
   - Fix the two doc rows: no `for`, no `grind` in the reply.
2. Remove `EntryItem`, `EncodeItem`, `DecodeItem` and their helpers from `pkg/wire/messages.go` now, after Black confirms part 2 against C49. Or add them to CO-12e's row by name, so they are not missed.
3. Delete `poolArgs` and `PoolRef.key`.

## Test to keep

- `POST /v1/build` with `for`, `device` or `threads` answers 400 `unknown field`.
- `poon build -pool 1 -for 30s` fails with "flag provided but not defined".
- `deadcode ./cmd/...` lists nothing new against R98 A's base.

## Resolution

Fixed in R98 Part C by BLUE-109 (D614), by all three suggestions, on Black's and White's terms. `device`, `threads` and `for` on `POST /v1/build` are unknown fields; `poon build` has no `-for` and takes `-device` and `-threads` only with `-work`. `EntryItem`, `EncodeItem`, `DecodeItem` and their helpers are removed from `pkg/wire` (Black: not a C49 form), which no longer imports `pkg/entry` outside tests. `poolArgs` and `PoolRef.key` are deleted. The `poon.md`, `rpc.md`, `wire.md` and `protocol/wire.md` rows are fixed. Tests: `rpc.TestBlue109BuildRefusesTheOldGrindOptions` and `cli.TestBlue109BuildTakesNoForAndGrindsOnlyWorksLayer`, each failing with its fix reverted. GUI-facing: GUI drops `grindFlags` from its Build form first (D612).
