# RED-225: CO-02 left eight node.json keys that nothing reads, and the docs still promise what they did, including `no_confirm`

| Field | Value |
| --- | --- |
| Severity | Low. No fork, and nothing taken or selected changes. An operator who sets one of these keys gets no effect and no warning. The docs still describe each one as live, and one of them (`p2p.no_confirm`) describes a check against a lying sender that the node no longer has |
| Label (triage) | **In-round** (proposed): it is CO-02's leftover, and CO-03's done test is the existing rule for it ("a node.json that still holds one loads with a warning, and `poon doctor` names it"). D597 narrowed CO-03 because the map found "no node.json pool-wide key": these keys never say "pool-wide", so the grep missed them. Grey decides |
| Status | fixed |
| Fixed by | [BLUE-103](../fixes/BLUE-103.md) (D601) |
| Found | Source Round 90 Part B, on `main` 5de2e78 (#1044, CO-02, D599) |
| Area | `pkg/nodepolicy/nodepolicy.go` (`P2P.NoNotices`, `GapOrder` and its check, `ArrivalMax`, `NoConfirm`, `ChunkSize`, `EntryLimit`, `HashLimit`, `LayerLimit`), `pkg/nodepolicy/limits.go` (`BoundArrivalMax`), `pkg/p2p/policy.go` (`FromPolicy` sets them), `pkg/p2p/host.go` (`Config` fields with no reader); docs `docs/guide/headless/6-reference-settings.md`, `docs/guide/gui/6-reference-settings.md`, `docs/running-a-node.md`, `docs/FEATURES.md` line 61 |
| For Black | Node policy only. Removing a dead key changes nothing the node does |
| Tested | By reading: `grep` of each field across all non-test code on 5de2e78, and the same grep on the base 646cd55, where each was read only in `chase.go`, `serve.go` or `forward.go`'s removed branches |

## What is wrong

`FromPolicy` still copies these node.json keys into `p2p.Config`, and `poon policy build` still validates them (`gap_order` must be `score` or `gap`, `arrival_max` 16 to 65,536). But no code reads them any more:

| Key | Read before CO-02 by | What the docs still say |
| --- | --- | --- |
| `p2p.no_confirm` | `chase.go:229`: a group whose best sender is not a priority peer is put to one priority peer first | "stops asking a priority peer to confirm a stated weight from another sender" |
| `p2p.no_notices` | `forward.go` notices (13) | "do not send weight notices to peers" |
| `p2p.gap_order` | `chase.go` gap ranking (D213) | "the order to ask about entries a peer says carry more weight" |
| `p2p.arrival_max` | `chase.go`, `serve.go` (types 28 and 54) | "the most layers sent or asked for in one layers-by-arrival request (a limit)", with a bound in `poon policy limits` |
| `p2p.chunk_size`, `entry_limit`, `hash_limit`, `layer_limit` | `h.cfg.Limits`, sent in every pool-wide request (`RequestCommon`) | reply limits on the node's own requests |

Also dead now, but not in node.json: the `Config` fields `ServeEntries`, `ServeHashes`, `RequestTimeout`, `ChaseSlice`, `WeightlessPages`, `ProgressGrace`, `LayersWhole` and `GapBySize` (each only filled in `fill()`), and `wire.Limits`.

`no_confirm` matters most. Its default (off) reads as "this node confirms a stranger's heavier claim with a priority peer". That confirm step existed only in the pool-wide chase. The credit path never had it. So the doc now describes protection that the node does not have, and an operator reading it may trust a single sender's stated weight more than they should. Nothing is accepted on a stated weight alone, so this is about expectations, not acceptance.

Lesson 5 again: a setting can be dead code. The map's grep for "pool-wide" can't find a key whose name doesn't say it.

## Suggested fix (Red does not implement)

1. Add the eight keys to CO-03: remove them from `nodepolicy.P2P`, `BoundArrivalMax` and `FromPolicy`, and give a node.json that still holds one the CO-03 warning and doctor line (W-66's lenient rule), not a silent load.
2. Remove the dead `Config` fields and `wire.Limits` in the same PR.
3. Fix the docs rows in CO-07. For `no_confirm`, say plainly that the node does not confirm a stated weight with a second peer. Black may want to say whether the credit path should have such a check (a design question, not part of this finding).
4. Add a test that walks `nodepolicy.P2P`'s JSON fields and fails if `FromPolicy` sets a `Config` field no non-test code reads. This catches the next removal too.

## Related (for R91's hello change, already deferred by the inventory)

The inventory names `layers-by-arrival` (a floor feature) and `entry-weights` for R91. `wire.OwnFeatures` also still lists `layers-from` (types 27, 53), `many-layers` (52), `parts` (26, 50, 51) and `release` (raw 14). All of them name types this node no longer takes. R91's change should cover all six. `layers-by-arrival` stays in `wire.Floors`, so a build that stops listing it would be refused by this one: the feature and the floor go in the same change.

## Test to keep

- `poon policy build` with each of the eight keys set warns that the key is no longer used, and `poon doctor` names it.
- The reflection test from fix 4.

## Resolution

Fixed in R90 Part C by BLUE-103 (D601). Seven keys are removed (`no_confirm`, `no_notices`, `gap_order`, `arrival_max` with `BoundArrivalMax`, `entry_limit`, `hash_limit`, `layer_limit`). `chunk_size` stays, because peer discovery requests still send it (`discovery.go`), now as `p2p.Config.ChunkSize`. The dead `Config` fields and `wire.Limits` are removed too. A node.json that still holds a removed key loads like any node.json with unknown settings (W-1, D184): every other setting is read, the key is kept on save, and `poon doctor` names it among the settings this release does not know. There is no list of old names (D596, as the lead directed), so the warning Red suggested is the plain unknown-setting note. The docs drop the keys, and they say the node does not confirm a stated weight with a second peer (Black's term 2: the credit path needs no such step). Red's reflection test is `TestBlue103EveryConfigFieldIsRead`. The six hello features stay for R91's wire change with White; they are listed in `co-02-inventory.md`.
