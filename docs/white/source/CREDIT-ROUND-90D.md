# Credit-series only Round 90: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`5de2e78` (#1044, CO-02, D599), for the wire change (types 11 to 13, 20
to 28 and 40 to 54 removed; 14 and 19 kept as 84's in-memory forms), the
new `disk_wait_since` field in `GET /v1/chases` with its `poon doctor`
line, and Blue's coming fix for RED-225 (eight `node.json` keys nothing
reads).

Under D596 no build before an agreed release is supported, so White does
not ask for any older-peer path. White checks that one build has no
caller of a removed path, that no byte changes on a link between two
builds of the same tree, and what the first tag must settle.

| Item | Verdict |
|---|---|
| CO-02 wire: removed types take the unknown-type path | **compatible**: bytes unchanged on every kept link. Live old, new, old chain: 72 messages each way on both links, the same hello features, no malformed close, refusal or offence |
| Hello features and `wire.Floors` | **no change in this round** (deferred to R91 by the inventory). R91 must drop six features together with the floor (see W-74's note below and RED-225's "Related") |
| Header stated weight | **W-74 (new, R91)**: every message header still carries the sender's stated weight, and since CO-02 nothing reads it |
| `GET /v1/chases` `disk_wait_since` | **compatible**: added with `omitempty`; `poon chases` prints it through the generic table, so the GUI's Chases panel shows it too |
| `chases_waiting_disk` metric | **compatible**; its meaning widens (plus 1 while an item sent in parts waits). For the freeze list |
| `GET /v1/layers` `stated` | **compatible until CO-05**: always empty now, so the key is left out (`omitempty`); the route goes in CO-05 |
| RED-225 (Blue, Part C) | **W-75 (wording, revised)**: no list of removed keys; the generic unknown-key text must not tell the operator to upgrade |
| Stored formats, `node.json` form | **no change** in #1044 |

**Nothing blocks the round.** W-74 belongs with R91's hello change.
W-75 is a condition on Blue's RED-225 fix; White checks the fix when it
lands and adds a note to this PR.

Checks run at `5de2e78`:

- `go vet ./pkg/wire ./pkg/rpc ./pkg/p2p ./pkg/cli`
- `go test ./pkg/wire ./pkg/rpc`
- `go test ./pkg/cli -run 'TestDocs|Doctor|Chases'`
- `go test -race ./pkg/p2p -run 'CO02|Co02|Hello|Unknown|Batch|Discovery|Ping|Pong|Blue087|Parts'`
- a live mixed chain (not committed): `poon` built at `e23449b` (before
  #1044) as nodes A and C, and at `5de2e78` as node B, on the quick test
  series, C dialing B and B dialing A. Both links passed 72 messages each
  way, and all three hellos listed the same ten features. No log line
  said malformed, refused, offence, unknown or closed.

All of them pass.

## What White checked

### CO-02: the removed types

- `dispatch` treats 11 to 13, 20 to 28 and 40 to 54 as unknown: no
  reply, no offence, link kept (D516). Their names are gone from
  `typeNames`, so a log or `poon peers` telemetry line shows
  `type(N)`. Numbers are never reused (comment in `pkg/wire/wire.go`).
- 14 and 19 are still refused from the wire and taken only through 84
  (`FromBatch`), as before. `IsRequest` and `IsReply` are removed; no
  caller is left in `pkg/`.
- A default build at `e23449b` sent no pool-wide type (the path was
  test-only, D401), so a link between that build and `5de2e78` carries
  the same bytes. The live chain shows it.
- Callers: no GUI static file, CLI command or Website exporter file names
  a removed type. `pkg/rpc/view.go` no longer fills `stated` in
  `GET /v1/layers` (below).

### W-74: the header's stated weight is sent and never read

Every message header still carries `stated weight` (`docs/protocol/wire.md`
line 58; `pkg/wire/wire.go` writes it, `pkg/p2p/discovery.go` and
`forward.go` fill it with `h.stated` or the pool's weight). Before CO-02
the receiver passed it to `checkStated` (a pool-wide chase). #1044
removed those calls in `handlePing` and `ping`, and no other code reads a
received header's `Stated`. The credit path states weights in its own
bodies (87, 89, 90).

- Reachable today: yes, on every message. It costs up to 64 bytes a
  header and a weight lookup per send, and it tells peers the node's
  pool weight for nothing.
- Fix (R91, with the hello change, one wire change): remove the field
  from the header form and from `wire.md`, or, if Black prefers to keep
  the header form, send it empty (one byte) and mark it unused in
  `wire.md`. White prefers removing it: under D596 nothing is kept for a
  build before the tag, and a field that stays in the form at the tag is
  frozen there.
- Black reads it: the header is part of every message's byte form, but
  the field takes part in no consensus rule.

### Hello features for R91

The inventory (`co-02-inventory.md`) gives the hello and `wire.Floors`
to R91 with White. RED-225's "Related" lists what `wire.OwnFeatures`
still names: `layers-by-arrival` (28, 54), `layers-from` (27, 53),
`many-layers` (52), `parts` (26, 50, 51) and `release` (raw 14), plus
`entry-weights`, whose version 1 meaning (stated weights in hash chain
replies) went with the pool-wide path. White's view for R91:

- Drop the five that name only removed types, and drop
  `layers-by-arrival` from `wire.Floors` in the same change. A build
  that stops listing it while another still floors it would refuse that
  build at the hello. Under D596 every node moves at once, so this needs
  no step between.
- Keep `entry-weights` at version 2 (it gates type 90, `p.stats2`), and
  rewrite its comment and `wire.md` line to say only that.
- Feature names are never reused: keep the dropped names listed as
  retired in `wire.md`.
- White checks R91's bytes with a live chain of R91 builds only.

### `GET /v1/chases` and `poon doctor`

- `ChasesReply.DiskWaitSince` is a pointer with `omitempty`, written as
  RFC 3339. A reply without a disk wait is byte for byte as before.
- `poon chases` writes the reply through the generic JSON and table
  writer, so the new key shows in both forms and in the GUI's Chases
  panel (it runs `poon chases`). No GUI change is needed.
- `poon doctor` warns with `p2p.WaitDisk` and the time; the old group
  warning stays. `chases_waiting_disk` now also counts this wait; the
  help text says so.

### `GET /v1/layers` `stated`

`watch.Layers.Stated` is `omitempty`, so the key is now left out of
every reply. No GUI or Website file reads it. CO-05 removes the route.

### W-75: the unknown-key text must not send the operator to upgrade

Blue is fixing RED-225 in Part C (eight `p2p` keys nothing reads:
`no_confirm`, `no_notices`, `gap_order`, `arrival_max`, `chunk_size`,
`entry_limit`, `hash_limit`, `layer_limit`). CO-03's done test says a
`node.json` that still holds one loads with a warning, and `poon doctor`
names it. Today, once a key leaves `nodepolicy.P2P`:

- `Load` keeps it as an unknown setting, and `poon doctor` reports it as
  a **note** (`checkOK`): "this release does not know ... another release
  wrote it, or it is misspelt". That is not a warning, and it points the
  operator at a newer release.
- `poon policy build` and a bundle refuse it with `NewerKeyHint` ("made
  by a newer poon: upgrade this node"), which is wrong for a removed key.
- `nodepolicy.Retired` and `series.RetiredKey` know only renamed keys
  (D233), match the last path segment, and say "it is now X".

Condition for the fix (revised 22:10 UTC, after Blue's answer: the
lead's kickoff follows D596 and Green's rule, plain unknown handling and
no list of old names). White agrees no list is kept: a removed-key list
would itself be a pre-tag artefact. What stays:

1. The generic unknown-key wording must not tell the operator to
   upgrade. `NewerKeyHint` and doctor's "another release wrote it" line
   should say "a setting this build does not use: removed, misspelt, or
   from another release", with the fix "remove it from node.json, or run
   the release that wrote it". One wording change, no list, and it is
   right for removed and later keys alike.
2. The node still starts (RED-217): met on Blue's branch.
3. Note level: CO-03's done test says "loads with a warning", and
   doctor gives a kept unknown key a note (`checkOK`). Whether that note
   meets the done test is the lead's and Black's call; White does not
   ask for a warning level.

Keeping the key on save (Blue's choice) is fine.

## For the freeze list

- `GET /v1/chases` gains `disk_wait_since` (RFC 3339, left out when
  there is no wait). `chases_waiting_disk` counts chase groups waiting on
  disk plus 1 while an item sent in parts waits.
- After R91 (pending): the header form (W-74) and the hello's feature
  list and `wire.Floors`.
- Unchanged: as in the R87 D list (`CREDIT-ROUND-87D.md`).

## Handed to

- Grey: W-74 for R91 with the hello change. W-75 is a condition on
  Blue's RED-225 fix.
- Blue and the lead: W-75's wording (no list) for the RED-225 PR.
- Black: W-74 touches every message's byte form (no consensus rule).
  No other wire, stored-format or consensus change from White's side.
