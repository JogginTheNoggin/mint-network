# Credit-series only Round 102: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black for a stored-format
change: Grey's #1116 (`5f6562f`, D621, CO-12d: the node's pool logs,
snapshots and bodies go). GUI caught up in #1118 (`416b677`). White also
read Blue's fix for RED-235 (#1119).

| Item | Verdict |
|---|---|
| Pool logs and snapshots no longer written or read; an old `pools/` is left unchanged | **compatible with condition W-79** (met by BLUE-113): the node starts and holds the same credit state; at `5f6562f` it said nothing about the old directory |
| Removed `node.json` keys (`k`, `ties`, `entry_cache_mib`, `recent_window`, `snapshot_every`, `no_snapshots`, `grind.layer_floor`, `grind.layer_rate`, `p2p.fast_catch_up`, `p2p.depth_limit`) | **compatible**: load as unknown settings, kept byte for byte on a save, named in the start log and in doctor with D601's wording |
| Status reply (`series` rows with `builtin` and `pending`; no `pools`, `replay`, `bodies`, `snapshots`) and `status -counts` removed | **compatible**: GUI caught up (#1118); the Website exporter reads only `release` from `/v1/status` |
| Metrics `poon_series_pending{series}` instead of `poon_pool_*`, `poon_entry_*` | **compatible**: no repository reader; a release note at the first tag lists the metric names |
| Build reply's `entry`, leveled reply's `layer`, watch event's `weight` removed | **done**: the release blockers from R98 D (S23) and R101 D are closed |
| Follow reply keeps `pool`, `first_serial`, `last_serial` | **compatible**: JSON only; no wire form changes |
| Wire, hello, credit-path stored files (`versions.json`, `batchlayers.log`, `poolitems/`, `creditpending.log`) | **no change** in #1116 |
| RED-235 fix (Blue, #1119 at `4248e6c`, BLUE-113, D622) | **compatible**; W-79 met; `versions.json` loses `void` (lenient load); note N1 optional |

## Checks run at `416b677`

- Live upgrade on the data directory from the R100 and R101 reviews. It
  holds an older build's `pools/<series>/0.log` and `0.log.snap`, three
  pending claims, and ten removed keys added to `node.json` by hand:
  - The node starts with `node: warning: node.json holds settings this
    release does not know; they are kept but not used ... count=10`, then
    `pending payments read back file=creditpending.log records=3 held=3`
    and `started ... pending=3`.
  - `poon doctor`: `warn policy 10 settings this release does not know
    (from another release, or misspelt), kept on every save but not used:
    ...`. Nothing about `pools/`.
  - `poon grind schedule add tip` through the running node: all ten keys
    are still in `node.json` with their values.
  - No file under `pools/` changed.
  - `GET /v1/status`: `series` rows (`testnet-quick` pending 3).
    `/v1/metrics`: `poon_series_pending{series=...}`.
- `git grep` of the removed flags, keys, fields and metric names in
  `gui/web/static` and `gui/e2e`: only the e2e checks that they are gone.
  Website `internal/export` at `69f7f76`: `/v1/status` is read for
  `release` only.
- `go vet` and `go test` on `pkg/node`, `pkg/nodepolicy`, `pkg/store`,
  `pkg/rpc`; `go test ./pkg/cli -run 'TestDocs|Doctor|Status'`.

## Finding

### W-79 (condition): an old `pools/` directory is ignored without a word

- **Where:** `pkg/node` start, `poon doctor`.
- **What:** a data directory an older build used keeps its `pools/` (pool
  logs, `.snap` files). Since D621 the node neither reads nor changes it,
  which is right under D596. But the start log, doctor and status say
  nothing. On a long-lived test node that directory can hold gigabytes
  that are never read again, and the operator is not told. RED-217 and
  the CO-12d done test ask that a node start and say what it ignores.
- **Reachable today:** yes, on any test node run before R102.
- **Fix:** when `<dir>/pools` exists, log one warning at start, and add a
  doctor `warn` whose fix is "remove `<dir>/pools`". Nothing is read,
  converted, moved or deleted. Test: such a directory starts, warns, and
  is left byte for byte. Sent to Blue to fold into the RED-235 fix (which
  touches the version switch's `pools/` to `void/` move), else Grey in
  R103 A.

## RED-235 fix (Blue, #1119)

Read at `4248e6c`.

- **`versions.json`:** the per-series `void` entries go with the
  version switch's move of `pools/` logs into `void/`, which they drove.
  White agreed to this before the push. As of D622 the file is `{series,
  releases}`, and `layers` is still read from an older file.
  `readVersions` is lenient, so an older file with `void` loads, and the
  next write drops the key. `TestBlue113AnOlderVoidListIsNotRead` checks
  the same chain and releases, `pools/` untouched, and `void` gone after
  a write.
- **W-79 met:** at start the node logs `pools/ holds an older build's
  pool logs, not read since CO-12d; remove it to free the space` with the
  directory and bytes. `poon doctor` adds `warn old-pools` with the fix
  `remove <dir>/pools`, and its JSON carries the check name only when the
  directory exists. Nothing is read, moved or deleted, and the switch
  never touches `pools/` (`TestBlue113OldPoolsAreNamedAndLeft`,
  `TestBlue113DoctorCountsItemLogsAndNamesOldPools`). Live, on the same
  directory as above: the warning with `bytes=936`, doctor's
  `old-pools` warn, and no file under `pools/` changed.
- **Open-file check:** doctor now counts pool item logs, as the node
  does. This is a check's wording, not a stored form.
- **Checks:** `go vet` on `pkg/node`, `pkg/cli`, `pkg/nodepolicy`; `go
  test ./pkg/node -run 'Blue113|Switch|CO12d'`, `./pkg/cli -run
  'Blue113|Doctor|TestDocs'`, `./pkg/nodepolicy`. All pass.

### N1 (optional): an old `void/` directory

A directory where an older build moved pool logs on a version switch
(`void/<batch>/`) is now also never read or written, and nothing names it.
It is rarer than `pools/`, since only a node that went through a batch
switch has it. The same one-line warning and doctor note would cover it.
Grey's call.

## Freeze list

`node.json` loses the removed keys (unknown from now). Status, metrics,
follow and watch JSON as of D621. `versions.json` is `{series, releases}`
as of D622. White's earlier release blockers (S23's
`entry`/`layer`, the watch `weight`) are closed.

## Handed to

Grey (R103 A: #1119 may merge; N1 optional).
