# RED-151: Files from before the renames are refused or dropped with messages that blame a later release

| Field | Value |
| --- | --- |
| Severity | Low (misleading error text; it can send an operator to the wrong fix, such as upgrading again or downgrading) |
| Status | fixed |
| Found | Credit-series Round 1 Part B, on `main` @ `a015f44` (D233, the renames) |
| Area | `pkg/series/json.go` (`ErrUnknownKey`), `pkg/node/node.go` (unknown-settings warnings) |
| Fixed by | `claude/project-thread-ggo8dt` @ ea2be13 (BLUE-052) |
| For Black | Not a rule. |

## What is wrong

After D233, files written with the old names are refused or lose keys, as D233 intends. The messages, however, say those files came from a later release:

- A series file, or a node.json that lists a series, with `mints` or `entry_hash_credit`:
  `series: a key this poon does not know (a series from a later version?): json: unknown field "mints"`.
- node.json with old keys inside list entries: "settings this release does not know ... the next save of node.json drops them". The comment above it in `node.go` says a newer release wrote them.

Every node upgraded across D233 with an old series file or follow will see these messages. They point the operator the wrong way. The later Credit-series steps rename and reshape more fields (batches, scopes), so the same thing will happen again at each step.

The fail-closed refusal of old series JSON is correct and should stay (RED-071). Only the text is wrong.

## How I checked it

The throwaway test from RED-150 also wrote the reserve series with `credits` renamed back to `mints` and `entry_hash_weight` to `entry_hash_credit`, then decoded it. It also put that series in a node.json `series` list and called `Load`. Both were refused with the "later version" text above.

## Suggested fix (Blue's call)

- Keep a short list of names retired by the renames (`mints`, `mints_released`, `entry_hash_credit`, `mint`, the old weight field `credit`) and check unknown keys against it. A retired name gets its own message: "an old name from before D233; the key is now `credits`" (or the right new name). The file stays refused.
- Word the generic message as "a key this poon does not know (from another version?)" so it does not guess the direction.
- Have each later Credit-series step add its retired names to the list.

## Not tested

The GUI's display of these errors (GUI team).

## Resolution

Fixed by BLUE-052 (D234), as suggested. `series.RetiredKey` lists the retired names (`mints`, `mints_released`, `mint`, `entry_hash_credit`). Series and release JSON holding one is still refused, but the error says `"mints" is an old name from before the renames (D233); the key is now "credits"`. A bundle import names it the same way. The node's start warnings and `poon doctor` list retired keys apart, with their new names. Any other unknown key says "from another version?". The old weight field `credit` is left out, since `credit` is now the live name for a credit. Each later Credit-series step adds its retired keys to the list. Tests: `TestBlue052RetiredSeriesKeysNamed`, `TestBlue052RetiredNamesNamed`, `TestBlue052DoctorNamesRetiredKeys`.
