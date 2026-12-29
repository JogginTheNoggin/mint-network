# Clean-up Round 85: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`e1dc9f1` (records #1008) for two things: CU-15, White's before-the-tag
rows W-62 to W-66, using Grey's groundwork
(`docs/milestones/source/cu-15-white-rows.md`, #1005); and the
compatibility of CU-11's removals (#1006, D573 and D574).

| Item | Verdict |
|---|---|
| W-62: say why an older node refuses a newer bundle | **do before the tag**, as proposed, plus the freeze-list line |
| W-63: bundle round trip over every bound | **do** (test only; not tied to the tag) |
| W-64: unknown key in a `grind.jobs` entry | **do before the tag**: refuse that job, load the rest, **and keep the refused job on save** (W-72) |
| W-65: the `build` section's size | **do before the tag**: refuse on the write paths; on load, keep and warn rather than stop the node |
| W-66: a later `rivals` value | **do before the tag, lenient**, as proposed, with a bounded name |
| #1006: the nine removed functions | **compatible**: unexported or test-only, nothing outside the release called them |
| #1006: the D515 gates kept to their true branch | **compatible**: the bytes on every link are unchanged. Checked with a live old, new, old chain |
| Bytes, wire types, stored formats, `node.json` form | **no change** this round |

**Nothing blocks the round.** All five rows are confirmed as "do" (W-63
at any time, the other four before the first tag). They make one
nodepolicy item for a later Part A, with White called into that Part D.
One new finding, W-72, is a condition on W-64's fix, not a separate
item.

Checks run at `e1dc9f1`:

- `go vet ./pkg/p2p ./pkg/wire ./pkg/layer ./pkg/sim ./pkg/testutil ./pkg/nodepolicy`
- `go test ./pkg/wire ./pkg/nodepolicy ./pkg/layer`
- `go test -race ./pkg/p2p -run 'CU11|Hello|Floor|Discovery|PeerList|Ping|Follow|Scope5|S923|D516|TopUp|Gap|Arrival|S819|W53|W56'`
- a live mixed chain (not committed): `poon` built at `a25609b` (before
  #1006) as nodes A and C, and at `e1dc9f1` as node B, on one test
  series, C dialing B and B dialing A. Both links connected in their
  direction, stayed up for about three minutes, and passed 36 messages
  each way with no malformed close, refusal or offence in any log.

All of them pass.

## What White checked

### CU-15: W-62 to W-66

Grey's groundwork matches the code at `e1dc9f1` for every row
(`strictJSON` and `retiredErr`, `step7Bounds` against `Bounds()`,
`collectDropped` for list entries, `Build.validate`'s count bounds and
its `ParseRule` refusal, `Build.Rule`'s fallback). None of the five is
consensus, wire or stored-format: each is about how one build reads a
`node.json` or bundle written by another. Because no build is tagged
yet, whatever the first tag does is what every tagged build does, so the
four "before the tag" rows must ship in it.

- **W-62: confirmed, do before the tag.** Add the hint in `retiredErr`'s
  other branch, so it applies to both `strictJSON` callers (the bundle
  and its settings, `bundle.go`). Test an unknown `credit` key. Freeze
  line: "the policy bundle stays format 1 and strict; a new key needs no
  format bump, only this refusal, which names the key and says a newer
  build made it".
- **W-63: confirmed, do.** Test only, so it does not need to be in the
  tag. Walk `nodepolicy.Bounds()` with the same `roundTrip`. Set paired
  bounds (floor and ceiling of the same range, such as the bounty
  lease pair) one at a time if together they are invalid.
- **W-64: confirmed, do before the tag, with W-72.** Refuse **that job**
  with a log line naming the job and the key; load the rest, so the
  other jobs start. Treat an unknown `level` value the same way, with a
  clear message (today `grind.ParseLevel` fails only when the job starts,
  with an unclear error). A later level is the likelier change.
- **W-65: confirmed, do before the tag, refuse where it is written.**
  `poon policy build` and `POST /v1/policy/build` refuse a `build`
  section whose compact encoding is over `MaxKeptBytes` (64 KiB), with a
  message saying an older build would drop it. On `Load` (a hand-edited
  file), do not stop the node (lesson from RED-217): keep the section,
  log a warning, and have `poon doctor` name it. If Grey puts the check
  in `Build.validate`, which `Load` also runs, it needs that split. Test
  at just under and just over the bound, on both paths.
- **W-66: confirmed, do before the tag, lenient.** `validate` takes an
  unknown name when it is well formed: lower-case letters, digits and
  dashes, at most 32 bytes, so it cannot grow `node.json`. `Rule` falls
  back to `transactions` as it does now; the node logs the rule and the
  default at start; `poon doctor` names it. `poon policy build -rivals`
  and the RPC still refuse a name this build does not know. An older
  build's save keeps the string (it is a plain field), so a roll forward
  gets the owner's rule back. Black R66 D: building order only.

### W-72 (new, condition on W-64): a refused job must survive a save

If this build refuses a job and then saves `node.json` (`poon grind
schedule`, `poon policy build`, any `poon` command that writes the
policy), the refused job must still be in the file, byte for byte. If it
is dropped, a rollback and one save deletes the owner's newer job, which
is worse than today's dropped key. The kept-unknown machinery already
does this for top-level keys (`MaxKeptBytes`); job entries need the
same: keep the raw entry beside the parsed jobs and write it back in
place. `poon grind jobs` should list it as "refused: unknown key K (a
newer poon?)". Test: load a file with one good job and one job with an
unknown key, save through `poon grind schedule`, and check the refused
entry is unchanged and the good job runs. Reachable only after W-64's
fix (today the key is dropped and the job runs changed). Backlog row
with W-64.

### #1006: CU-11 removals

- **The nine functions** (`layer.GrindSearch`, `GrindSearchKeep`, p2p
  `peer.askedOf`, sim `Node.WorkBatch`, `Node.Neighbours`, `Sim.Series`,
  `Sim.Now`, `Sim.Rand`, `testutil.Must`). They live in the module's own
  packages; no `poon` or `poon-gui` command, RPC route or Website file
  used them, and the GUI is built from the same tree. No release has
  been published, so no outside importer exists. Compatible.
- **Where the floor sits.** The hellos still go with the plain
  `wire.WriteFrame` and `ReadFrame`, and `wire.BelowFloor` refuses a
  peer before a `peer` value exists, inbound and outbound
  (`pkg/p2p/peer.go`). So no frame after the hello is ever read or
  written for a peer without `scope5` or `discovery5`.
- **The same bytes as before, both ways.** For each changed line, the
  old value was `mine && theirs`. `theirs` is true for every kept peer
  (the floor). `mine` is true under every setting (the new
  `TestCU11OwnHelloListsEveryFloorUnderEverySetting`; `Host.features()`
  only adds `bounty` or drops `entry-weights`). So frames
  (`WriteFrameFor`, `ReadFrameFor`), the stated-item size check in
  `writeLoop`, pongs, peer lists and direct follow replies are what a
  pre-#1006 build at the floors sends and expects. A pre-#1006 build
  sees a post-#1006 hello listing every floor and sets its own gates
  true. Relayed and broadcast follow replies stay four-field on both
  sides, as before.
- **Scope lists.** `ownHello` sends the list whenever there is one; it
  did, since our features always listed `scope-lists`. The handshake
  reads the peer's list with `wire.ScopeListOf` as before, so `scoped`
  is still false with no list or one over `wire.MaxScopeList`.
- **`topUpGaps`** asks exactly what it asked a `layers-by-arrival`
  sender before; types 82 and 83 are unchanged.
- **Taken and answered.** No handler or type switch changed: 11 to 13
  still taken, 20 to 28 still answered (D516, D524), as White's
  handover asked to check.
- **Live check.** The mixed chain above covers both directions on each
  version (old dials new, new dials old). The links stayed up and
  passed pings and pongs (the five-field pong is one of the changed
  paths) with no malformed close.
- **Help text** (`-credit-path`): text only, no output name or RPC field.
  GUI-facing, and the coordinator was told.

C48 term 4 (dropping the four-field codec forms) is a later round with
White called. When it comes: relayed and broadcast follow replies still
use the four-field form on the wire, so `FollowReply.EncodeFor(false)`
and its reader are live bytes, not dead code, unless that rule changes
too (which would need a feature or the floor).

## For the freeze list

- The policy bundle stays format 1 and strict (W-62).
- A new `grind.jobs` key or `level` must be safe to refuse; a refused
  job is kept on save (W-64, W-72).
- Every top-level `node.json` section stays within 64 KiB compact
  (W-65).
- An unknown `rivals` name loads as the default with a warning (W-66).
- Unchanged from R82: at the tag's floor, types 11 to 13, D512's
  exception, `-pool-wide` and `pool_wide`, `GET /v1/layers` and bounty's
  RPC `entry` go.

## Handed to

- Grey: W-62 to W-66 confirmed as "do" (W-63 any time, the rest before
  the tag), with the details above; W-72 as a condition on W-64. Suggest
  one nodepolicy item for a later Part A; call White into that Part D.
  Backlog rows: mark W-62 to W-66 "confirmed R85 D (White)", add W-72.
- Black: no wire, stored-format or consensus change from White's side.
  #1006 sends the same bytes as before on every kept link.
