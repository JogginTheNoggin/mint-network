# BLUE-109: build takes no grind options of its own; the pool-wide entry item codec and two dead helpers go

| Field | Value |
| --- | --- |
| Fixes | RED-231 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `96fb483` (Source round 98 Part A, CO-04, D613) |
| Code | `bb52d9a` |
| Decisions | D614 |
| Review | Black R98 terms: `EntryItem` is not a C49 form, remove the set; no type number or kept codec changes; `pkg/vectors` and `TestByteFormDigest` unchanged; fuzz targets of kept messages stay; removed build fields are plain unknowns; `-device`/`-threads` refused without `-work`; a build's output and `-work`'s work unchanged; mutation-check a new test. White R98: GUI-facing (the Build form), name it; drop the entry item text from both wire docs; leave `/v1/work` and `poon work` alone. |

## Summary

- **`pkg/rpc`:** `BuildRequest` drops the embedded `GrindOptions`, so `device`, `threads` and `for` on `POST /v1/build` are unknown fields (400). `build` defaults `max_tries` to `MaxBuildTries` with no `For` case; `buildCreditOn`'s refusal of those options is gone (they no longer decode). `PoolRef.key` deleted. `/v1/work` keeps its grind options.
- **`pkg/cli/node.go`:** `poon build` registers `-device` and `-threads` as `-work`'s options only and refuses them without `-work`; `-for` is gone. `poolArgs` deleted.
- **`pkg/wire/messages.go`:** `EntryItem`, `encode`, `decodeEntryItem`, `Size`, `EncodeItem` and `DecodeItem` removed, and the `pkg/entry` import with them.
- **Docs:** `poon.md` (build row), `rpc.md` (`POST /build` row), `docs/modules/wire.md` (summary line, type row), `docs/protocol/wire.md` (the Entry item paragraph).
- **GUI-facing:** `gui/web/static/views/pools.js:43` (Build an entry, `grindFlags`) sends `-device`, `-threads` and `-for` to `poon build`; GUI Grey drops them there (they stay on `poon work`) before this merges (D612).

## Tests

- `rpc.TestBlue109BuildRefusesTheOldGrindOptions` (new): `for`, `device`, `threads` and `device`+`threads`, each on a default build and on a rival build, answer 400 "unknown field"; the claim is still pending afterwards and a plain build builds it. With `GrindOptions` put back on `BuildRequest` it fails 8 checks.
- `cli.TestBlue109BuildTakesNoForAndGrindsOnlyWorksLayer` (new): `-for` is "flag provided but not defined"; `-device` or `-threads` without `-work` is refused; with `-work auto` they parse; `-h` shows the new help. With the `-work` guard off it fails 2 checks.
- `pkg/vectors` (with `TestByteFormDigest`) and `pkg/wire` pass unchanged.
