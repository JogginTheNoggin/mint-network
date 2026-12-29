# Credit-series only Round 103: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black for an
output-format change: Grey's #1122 (`47e0ee2`, D623, CO-10: the simulator
runs on the credit path alone, and the engine's pool-wide core goes).
White also read Blue's fix for RED-236 (#1125).

| Item | Verdict |
|---|---|
| `poon sim attack` and `sizing` removed, with `-share`, `-threshold`, `-head-start`, `-give-up`, `-sizes`, `-k` | **compatible**: `unknown scenario "attack"`, `flag provided but not defined: -share`, the plain unknowns (D597) |
| `load`/`churn` JSON: `included` instead of `settled`, no `ties`, credit counts under `credit` | **compatible, GUI-facing**: the GUI Simulate form still offers `attack` and `sizing` and reads `settled` and `ties` (`gui/web/static/views/crypto.js` lines 346, 354, 389, 390). GUI's G16 is tracked; until it lands, those choices fail with the unknown-scenario error and the summary shows no payment count |
| `partition` JSON: `winner`, `heavier_side`, `weights`, then carried, void, paid, contested, lost, resent | **compatible**: a new terminal-only report; no other reader |
| `node.Open` builds the engine config through `Policy.EngineConfig` | **compatible**: `poon policy limits` prints the same on the same directory with the R102 build (`4248e6c`) and this one; the node starts on the R100 to R102 test directory with its three pending claims |
| Wire, hello, stored files, `node.json` keys, RPC | **no change** |
| RED-236 fix (Blue, #1125 at `9911eb8`, BLUE-114, D624) | **compatible**: a new grind reason and hint (text only); status and grind list a large series' pools in use from the credit path; Go API removals only |

**Nothing blocks the round from Grey's base.** No new finding.

## Checks run at `47e0ee2`

- `poon sim -h`: lists `load`, `partition`, `churn`, `cluster`, `sandbox`.
- `poon sim load -series testnet-quick` (seed 1): the JSON has `series`,
  `seed`, `agree`, `conserve`, `sent`, `refused`, `claims`,
  `claims_refused`, `included`, `credit{...}`, `stats`, and no `settled`
  or `ties`. `poon sim partition -series testnet-quick`: `sides_differed`,
  `heavier_side` 0, `winner` 0, `weights`, `agree` true, `lost` 0.
- `poon sim attack` gives `unknown scenario "attack"`. `poon sim load
  -share 1` gives `flag provided but not defined: -share`.
- `poon policy limits -dir D` from the R102 build and from this one: no
  difference. `poon node -dir D` starts with `pending=3`.

## Passed to Black (not a White finding)

`poon sim load -series testnet-quick` with seed 1 and the default 60 s
ends with `"agree": false` (conserve true, 193 of 195 included). Seeds 2
and 3, `-series example`, and seed 1 with `-duration 120000` all agree.
Black traced it: it is a tie, not an unsettled run or a split. Every node
holds the same two tips of pool 1 with exactly equal weight, and on a tie
the held history stays (D248). Any later weight settles it, so neither
consensus nor C51 is touched. The gap is in the report: with `ties` gone
(D623), a tie reads as `agree: false`. Black notes it for Grey as
non-blocking. White agrees, and adds that the report field should say
"tied" rather than drop the case, since a reader of the JSON otherwise
sees a failure.

## RED-236 fix (Blue, #1125)

Read at `9911eb8`.

- **Pools in use:** for a series of 65,536 pools or more followed whole,
  the engine's pool list (status, grind, the p2p host's start index) is
  now the pools in use on the credit path (`Engine.PoolsInUse`,
  `creditpool.Series.TouchedPools`) instead of the pools with pool-wide
  state, which no longer exist. This is what a node holds, not a stored
  or sent form.
- **Grind reason:** a job on such a series before any pool is in use is
  refused per job (W-64, W-72) with the new reason `no pool of this
  series is in use yet` and a hint. Reasons are text: the GUI Work view
  shows the reason `poon` gives and matches none (`work.js`), and the
  Website does not read grind.
- **Removed Go API:** `engine.Grind.EntryWorkers` and an unexported field.
  No `node.json` key, flag or reply field goes with them.
- **No change** to wire, hello, stored files, `node.json` keys or RPC
  fields.
- **Checks:** `go vet` on `pkg/grind`, `pkg/engine`, `pkg/creditpool`,
  `pkg/p2p`; `go test ./pkg/grind ./pkg/creditpool`, `./pkg/engine -run
  'Blue114|RED236|Grind'`, `./pkg/cli -run 'TestDocs|Blue114'`. All pass.

## Freeze list

`poon sim` output is a terminal report, not a frozen form. No change.

## Handed to

Grey (R104 A: #1125 may merge), GUI through the coordinator (G16: the Simulate form's
scenarios and fields).
