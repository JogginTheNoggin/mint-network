# Credit-series only Round 98: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black, on `main` at
`96fb483` (#1091, D613). That change removed CO-04, CO-14, S1, S2 and S20:
`pool_wide` on `/v1/build` and `/v1/work`, `/v1/entry`, `/v1/layer`,
`/v1/history/export` and `/v1/history/import`, `-credit-path` on the reads,
`-bytes`, and the grind job's `until_from`. White also reads Blue's fix for
RED-231 (Red R98 B, #1092).

| Item | Verdict |
|---|---|
| Removed routes (`/v1/entry`, `/v1/layer`, `/v1/history/export`, `/v1/history/import`) | **compatible**: each answers a plain 404, the same as any route the node lacks (D597) |
| `pool_wide` on `POST /v1/build` and `/v1/work` | **compatible**: `400 bad_request`, `json: unknown field "pool_wide"`, the same as any unknown field |
| `until_from` in `node.json` grind jobs | **compatible**: that job alone is refused, the node starts, `poon doctor` warns, and the entry is kept byte for byte on a save through the running node (W-64, W-72) |
| Removed flags (`-pool-wide`, build `-parent`, work `-entry`, `-bytes`, `-credit-path`) | **compatible**: unknown flags. No Source caller is left; the GUI dropped its forms first (D612) and cleaned up after (#1093, G22, G24) |
| History file form (D188 to D194) | **compatible** under D596: never released, so no reader is owed |
| Outside callers (Website exporter) | **no change**: it calls none of the removed routes; W-68 and W-70 stay open as before |
| Stored formats, wire, hello | **no change** |
| RED-231 fix (Blue, #1094 at `c2a668c`, BLUE-109, D614) | **compatible**; W-77 met (GUI #1095); note N1 for GUI |

**Nothing blocks the round.** New finding W-77 was a condition on Blue's
RED-231 fix (a GUI caller). White sent it to Blue before the fix landed, and GUI met
it in #1095. Note N1 is optional and for GUI.

## Checks run at `96fb483`

- `go vet` and `go test` on `pkg/nodepolicy`, `pkg/grind`, `pkg/rpc`;
  `go test ./pkg/cli -run TestDocs`. All pass.
- Live node: `poon init -dir D -testnet -quick`, a second grind job with
  `"until_from"` added by hand, `poon node -dir D`, `poon grind jobs`,
  `poon doctor`, then `poon grind schedule add -dir D pending` through the
  running node and a compare of `grind.jobs` before and after.
- RPC with the node's token: `POST /v1/build` and `/v1/work` with
  `pool_wide`, `POST /v1/entry`, `/v1/layer`, `/v1/history/import`,
  `GET /v1/entry`, `/v1/history/export`, and an unknown route for
  comparison.
- `git grep` of the removed flags and routes in `gui/web/static`,
  `gui/e2e`, `docs/` outside the records, and the Website repository's
  `internal/` at `69f7f76`.

## What White checked

### The grind job's `until_from`

The node logs `grind: warning: job from the policy refused job=1
reason="refused: unknown key until_from (from another release, or
misspelt)"`, keeps running, and runs the other job. Doctor says `warn
policy 1 grind job in node.json is refused; it is not run but kept as
written on every save`. After a save through the running node, the refused
entry is still there with its `until_from` value unchanged, and the new
job is added after it. That is the W-64 and W-72 path, with D601's wording.

### `/v1` replies

The removed routes give `404 page not found`, the same as `/v1/nosuch`.
`pool_wide` gives the strict decoder's unknown-field error, as for any
field. Neither names an old name (D597, D601).

The build and work replies still carry `entry` and `layer`, now always
empty. S23 (CO-12d) removes them. They must be gone before the first tag,
because a reply field frozen at the tag must not be always empty.

### Callers

- **GUI:** no form sends a removed flag. `gui/e2e/parity.mjs` still lists
  some of them in `LEFT_OUT` (for example `work -entry`, `build
  -pool-wide`, `-credit-path`). That is harmless: a stale entry fails only
  when a form sends the flag. Tidying it is GUI's job.
- **Website exporter:** it calls `/v1/pools`, `/v1/unspent`, `/v1/series`,
  `/v1/status`, `/v1/peers` and fakes `/v1/ledger` in its tests. None of
  these changed in this round. W-68 and W-70 stand.
- **Docs:** the removed commands and routes appear only in records.
  `TestDocsNameRealCommands` now refuses them elsewhere.

## Finding

### W-77 (condition on the RED-231 fix): the GUI's Build form sends `-device`, `-threads` and `-for` to `poon build`

- **Where:** `gui/web/static/views/pools.js`, line 16 (`grindFlags`) and
  line 43 (the Build form's `args`).
- **What breaks:** RED-231 removes `device`, `threads` and `for` from
  `poon build` and `POST /v1/build`. After that, the GUI's Build an entry
  form fails with `flag provided but not defined` whenever a user fills
  in any of the three fields.
- **Reachable today:** no. It becomes reachable when the RED-231 fix
  merges.
- **Fix:** the Source side stays as Blue builds it, and the removed
  fields answer as plain unknowns. The fix note names the change as
  GUI-facing, and the coordinator tells GUI before Grey merges. GUI then
  drops `grindFlags` from the Build form only. `poon work` and
  `/v1/work` keep `device`, `threads` and `for`, which are live there.
- **Also with the fix:** when `wire.EntryItem`, `EncodeItem` and
  `DecodeItem` go, drop the "Entry item" paragraph in
  `docs/protocol/wire.md` and the line in `docs/modules/wire.md`. Both
  still say these are kept for export and import.

## RED-231 fix (Blue, #1094)

Read at `c2a668c` (BLUE-109, D614).

- **`POST /v1/build`:** `BuildRequest` no longer embeds `GrindOptions`.
  `device`, `threads` and `for` are now the strict decoder's unknown-field
  400, on the default build and on a rival build alike, as `pool_wide` is.
  The hand-written refusal in `buildCreditOn` goes, so the error carries
  no old names (D601). `/v1/work` and `/v1/work/leveled` keep all three.
- **`poon build`:** `-for` is undefined. `-device` and `-threads` stay,
  but only with `-work`, where they choose how the layer grinds. Without
  `-work` they get a clear error, before any dial.
- **W-77:** met. GUI's #1095 (merged) dropped `-device`, `-threads` and
  `-for` from the Build an entry form only. Add a layer (`poon work`)
  keeps them.
- **Wire:** `EntryItem`, `EncodeItem` and `DecodeItem` go. No message
  type used them. No type number, kept codec, vector or fuzz seed
  changes: `pkg/wire` and `pkg/vectors` (`TestByteFormDigest`) pass
  unchanged. The "Entry item" paragraph in `docs/protocol/wire.md` and
  the line in `docs/modules/wire.md` went with them, as White asked.
- **Docs:** `docs/modules/rpc.md` and `poon.md` match the new shape.
- **Checks:** `go vet` on `pkg/cli`, `pkg/rpc` and `pkg/wire`; `go test
  ./pkg/wire ./pkg/vectors`; `./pkg/rpc -run 'Blue109|Auth'`;
  `./pkg/cli -run 'Blue109|TestDocs|S927|S928'`. All pass.

### N1 (optional, GUI): keep `build`'s `device` and `threads` in parity's `LEFT_OUT`

`gui/e2e/parity.mjs` line 41 excuses `device`, `threads` and `for` on
`build`, with "delete after that merges (shared list G27)". But BLUE-109
keeps `-device` and `-threads` on `poon build` (with `-work`). Only `-for`
goes. So once #1094 merges, only the `for` entry should be deleted. The
other two need a new reason (the GUI does not send them for build's
`-work`), or parity will report two flags that no form covers. Through
the coordinator.

## Freeze list

No change. The build and work replies' empty `entry` and `layer` fields
(S23) must go before the first tag.

## Handed to

Grey (R99 A: #1094 may merge, W-77 met), and the coordinator (N1 for
GUI's G27).
