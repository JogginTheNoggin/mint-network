# Credit-series Round 81: compatibility review (White, Part D)

## Summary

Black's Part D called White in on `main` at `8031813` (records #951).
The round has one wire change, #950 (W-71's feature floors, D515, and
the retire plan's step 3 first part, D516), and S9-04 (#948, D512 to
D514), read here for anything release-facing.

| Item | Verdict |
|---|---|
| W-71: peers missing `discovery5`, `layers-by-arrival`, `scope-lists` or `scope5` refused at the hello (D515) | **compatible**: every build at `credit-items` 11 lists all four, so no build that S9-23 kept is newly refused. **W-71 closed** |
| `entry-weights` kept optional | **as White asked**: it is a node setting, and its plain forms stay |
| Types 14 and 19 no longer taken (D516) | **compatible**: no build at the floor sends them (R79 and R80 write every release as 84 to a peer at 7 or above). A stray one is ignored like an unknown type, with no offence |
| Dead credit-items version checks removed | **compatible**: each was always true for a kept peer. The answers a node now expects (marked, walked, weighted, in parts, chained) are what every build at 11 sends |
| S9-04: pool-wide pushes and finders stopped by default (D512) | **compatible**: send-side only. Taking 11 to 13 and answering 20 to 28 stay, so an older peer that asks gets the same replies |
| S9-04: `GET /v1/layers` and bounty `entry` kept (D514) | **compatible**; on the freeze list if still there at the tag |
| Bytes of any kept message, stored formats, `node.json` | **no change** |

**Nothing blocks the round.** No new finding. W-71 is closed, and the
R81 release-note lines are in WHITE-001.

Checks run at `8031813`:

- `go vet ./pkg/wire ./pkg/p2p ./pkg/rpc ./pkg/cli`
- `go test ./pkg/wire`
- `go test ./pkg/p2p -run 'S923|D516|AnswersAsk|Hello|Extras|Scope5|Discovery|S819|S904|BatchAsk|S613'`
- `go test ./pkg/cli -run 'TestDocs|S903'`

All of them pass.

## What White checked

**The floors (D515).**

- `wire.Floors` is sorted by name like a hello's features, and
  `BelowFloor` names the first one missing, so the log reason names a
  real feature. The check sits where S9-23's did: after both hellos,
  before the tracker and scope verification, inbound and outbound.
- **Nothing kept by S9-23 is newly refused.** `wire.OwnFeatures` at R80
  (`d63b3c8`) already lists `discovery5`, `layers-by-arrival`,
  `scope-lists` and `scope5`, and every build that reached
  `credit-items` 11 listed them earlier. So the four floors only close
  "not listed" paths that no build at the floor can reach.
- **Refuse, not drop the gate,** is the right choice for compatibility:
  dropping a gate would have this node write the five-field section,
  scope-list or discovery form 5 to a peer that never said it reads it.
  Closing the link with a log line is clearer.
- **Gates left in place** (`peer.scope5`, `peer.disc5`, the scope-list
  check, `layers-by-arrival` in `topUpGaps`) still read both hellos and
  are now always true for a kept peer. Removing them later is
  behaviour-neutral; no objection.
- **`entry-weights`** stays out of the floors, and a peer without it
  gets the plain forms. `wire.md` now says so.

**14 and 19 no longer taken (D516).**

- **Who could still send them?** A build at `credit-items` 11 from before
  R80 wrote a release through `wire.AsBatch` whenever both hellos listed
  version 7 (`batch84`), which every kept peer does. R80 writes 84 for
  every peer. So no kept peer's build sends 14 or 19, and ignoring them
  loses nothing.
- **How they are ignored.** Like an unknown type: no offence, no mark,
  the link stays (`TestD516AReleaseAs14Or19IsNotTaken`). The numbers
  stay registered. Inside the node, 14 and 19 remain the in-memory forms
  of 84 mark 0 and mark 1, so the take path is unchanged.
- **Answers.** The inference for unmarked answers (below version 3) is
  gone, so an unmarked release is a push. Every build at 11 marks its
  answers (84 mark 1). Versions replies are always weighted, parts always
  allowed, chain answers always used: all from versions 4 to 9.
- **W-53's** left-out path is removed with the parts check. That is
  right: no kept peer is below the parts version.

**S9-04 (release-facing).**

- **Send side only.** A default node stops pool-wide notices, plain
  pool-wide extensions and both D419 finders. It keeps pushing what only
  the pool-wide path carries (its own older-style builds, rival claims,
  a pool's first pool-wide entry, and their layers), and keeps taking 11
  to 13 and answering 20 to 28. An R80 node still finds pool-wide data
  through its own paced asks. Whether every history stays reachable is
  Black's C9.
- **No new setting or flag.** `SetPoolWideAlways` is test-only. Help text
  changed to say the older-style items are still pushed.
- **Outside callers.** D514 keeps `GET /v1/layers` and bounty post's RPC
  `entry`. The Website exporter does not call `/v1/layers` (checked in
  #948 and again here), so W-68 and W-70 are unchanged.

## For the freeze list

- `wire.Floors` (five features) and the log reason form. Adding to it
  or raising a version is a wire change.
- Types 14 and 19: registered, not taken, never reused.
- `GET /v1/layers`, bounty post's RPC `entry` and `pool_wide`: if they
  are still in the build at the tag, they freeze as public RPC. Drop
  them with S9-28 before the tag, or list them in the release notes.

## Handed to

- Grey: close W-71 (D515). No new finding. WHITE-001 has the R81
  release-note lines.
- Black: no stored or consensus change from White's side. C9 for S9-04's
  exception is yours.
