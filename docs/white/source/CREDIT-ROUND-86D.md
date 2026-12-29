# Clean-up Round 86: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`a1aec54` (records #1014), for CU-15 as built (#1013, W-62 to W-66 with
W-72, D582 to D586) and D588's bytes (#1012, the four-field pong and
peer-list forms removed).

| Item | Verdict |
|---|---|
| W-62 (D582): a bundle's unknown key says a newer build made it | **as asked**; message only, bundles stay format 1 and strict |
| W-63 (D583): every bound round-trips through a bundle | **as asked** (test only) |
| W-64 with W-72 (D584): unknown job key or level refuses that job, kept byte for byte | **as asked**; `node.json` keeps its form |
| W-65 (D585): `build` over 64 KiB refused where written, warned on load | **as asked** |
| W-66 (D586): unknown well-formed `rivals` loads as the default | **as asked** |
| Grind jobs: a later `target` keyword or `hours` form | **W-73 (new, before the tag)**: either one still stops the node from starting |
| D588: four-field pong and peer list removed | **compatible**: bytes unchanged on every kept link. Checked with a live old, new, old chain |
| Wire types, stored formats, `node.json` form | **no change** |

**Nothing blocks the round.** CU-15 is done as White asked in R85 D.
One new finding, W-73, is in the same family as W-64 and W-66 and must be
in the first tag. It is a small nodepolicy change, and it can go to the
backlog for the next Part A.

Checks run at `a1aec54`:

- `go vet ./pkg/nodepolicy ./pkg/grind ./pkg/rpc ./pkg/wire ./pkg/p2p ./pkg/cli`
- `go test ./pkg/nodepolicy ./pkg/grind ./pkg/wire`
- `go test ./pkg/cli -run 'W64|W65|W66|TestDocs|Doctor|Grind'`
- `go test -race ./pkg/p2p -run 'Discovery|PeerList|Ping|Pong|RED217|Red217|CU11|Hello'`
- a live mixed chain (not committed): `poon` built at `a25609b` (before
  #1006 and #1012) as nodes A and C, and at `a1aec54` as node B, on one
  test series, C dialing B and B dialing A. Both links passed 36
  messages each way, pings and pongs included, with no malformed close,
  refusal or offence in any log.
- a scratch `node.json` (not committed) on the `a1aec54` build: a job
  with an unknown key, then a job with a later target, then a job with a
  later hours form (W-73 below).

All of them pass, except the two W-73 cases, which show the finding.

## What White checked

### CU-15 as built (#1013)

- **W-62.** `retiredErr`'s other branch adds `NewerKeyHint`, so both
  `strictJSON` callers name the key and say a newer build made it.
  `strictJobs` refuses a bundle holding a refused job, so bundles stay
  strict inside grind jobs too. Format stays 1.
- **W-63.** `TestW63EveryBoundRoundTripsThroughTheBundle` walks
  `nodepolicy.Bounds()`, each bound alone at floor and ceiling.
- **W-64 and W-72.** `GrindJob.UnmarshalJSON` refuses one job for an
  unknown key (the first one the decoder names) or a level outside
  `GrindLevels`, which a test holds equal to `grind.ParseLevel`'s names.
  `Grind.validate` skips refused jobs, so the other jobs load and start.
  `Save` puts each refused entry back through a placeholder with a random
  prefix (`keptMarker`) after indenting, so the bytes are the file's
  own; `clone` and `CheckReplaced` (for `PUT /v1/grind/schedule`) give a
  compacted copy back its held bytes. A write never adds one. On the
  scratch file, `poon doctor` warned "grind.jobs[1]: refused: unknown
  key later_setting (a newer poon?)" and listed the good job. The
  `node.json` form is unchanged: it only writes back bytes the file
  already holds.
- **W-65.** `ChangeBuild` refuses a section over `MaxKeptBytes`
  compacted, on both `poon policy build` paths. The check is outside
  `Build.validate`, so `Load` keeps a hand-edited oversized section, the
  node starts, and it warns at start and in `poon doctor`. Tested at
  65,535, 65,536 and 65,537 bytes.
- **W-66.** `validate` takes `[a-z0-9-]{1,32}`; `Rule` falls back to
  `transactions`; the node logs it and `poon doctor` names it.
  `ChangeBuild` refuses an unknown rule and keeps the loaded name when
  another choice changes. An older build's save keeps the string.
- **GUI-facing.** A refused job is a `poon grind jobs` row with ID 0 and
  state `refused`. The Work view (`gui/web/static/views/work.js`) shows
  the state and reason, and offers Stop only for `running` or `waiting`,
  so it renders without change. Several refused jobs all show ID 0; the
  view keys nothing on it. GUI Grey and GUI White already have the
  names from #1013's body.

### W-73 (new, before the tag): a later grind job target or hours form stops the node

W-64 made an unknown key or level refuse that job only. A grind job has
two more fields a later release may extend: `target` (today `tip`,
`pending`, `tx:TID` or an entry hash) and `hours` (today `FROM-TO`).
`Grind.validate` still refuses the whole `node.json` for either, so
`Load` fails and the node does not start. On the scratch file:

- `"target": "batch:later"` gave `nodepolicy: invalid: grind: job 2:
  target is tip, pending, tx:TID or an entry hash`, and the node
  stopped.
- `"hours": "mon-fri 22-06"` gave `job 2: hours "mon-fri 22-06": give
  FROM-TO in whole hours 0 to 23, such as 22-06`, and the node stopped.

**Reachable** only after a later release adds a target or an hours
form, the owner uses it, and then rolls back. **Before the tag**,
because the first tag's reading decides it for every tagged build. This
is RED-217's lesson again: never refuse to start over a setting.

**Fix.** Treat both like an unknown level, through the same W-64 and
W-72 path:

- A `target` that is not `tip`, `pending`, `tx:` with a valid TID, or a
  hash, but is well formed as a later keyword (lower-case letters,
  digits and dashes, optionally `:` and a value, at most 64 bytes), is
  refused as "unknown target T". The job is kept byte for byte, logged,
  and listed by `poon grind jobs` and `poon doctor`.
- An `hours` value that does not parse is refused the same way, as
  "unknown hours H".
- A malformed value that cannot be a later form (such as a bad hash
  after `tx:`, or `tx:` with no `until_from`) stays a whole-file error,
  as now.
- Writes still refuse both (`GrindEdit`, `CheckReplaced`).

Test: one good job and one job with each of the two later forms; the
node starts, the good job runs, both are listed refused, and a
`poon grind schedule` save keeps them byte for byte. Freeze-list line:
"a new grind job target keyword or hours form must be safe to refuse".

### D588 (#1012): the four-field pong and peer list

- **The same bytes as before.** Since #1006 the node wrote and read
  pongs and peer lists only through `EncodeFor(true)` and
  `DecodePongReplyFor(..., true)` and `DecodePeerListChunkIn(..., true,
  ...)`. Now `Encode`, `DecodePongReply` and `DecodePeerListChunkIn` are
  that same five-field form, so the bytes on a kept link are unchanged.
  A pong and a peer list always go direct, and every kept peer lists
  `discovery5` (the floor, D515).
- **Callers.** `Encode` and the decoders kept their names but changed
  from the four-field to the five-field form. Every caller is in
  `pkg/p2p` and `pkg/wire` and their tests; none is in `cmd`, `pkg/sim`,
  the GUI or a vector file, so no caller silently changed form.
- **What stays.** `FollowReply`'s four-field form and the frame's
  four-field form stay, as R85 D said: a broadcast or relayed follow
  reply is still sent without the form byte at every version (W-46,
  D322).
- **The spec.** `docs/protocol/wire.md` "Five-field discovery replies"
  still says "on a link where both hellos list `discovery5`". With the
  floor that is every kept link, so the text is right. A one-line note
  that the floor makes it every link would help a reader; not needed
  for the round.
- **Live check.** The mixed chain covers both directions, old and new,
  with pongs passing both ways and no malformed close.

## For the freeze list

- From #1013 (W-62, W-64, W-72, W-65, W-66), as listed in its body: the
  bundle stays format 1 and strict; a new `grind.jobs` key or `level`
  is safe to refuse and is kept byte for byte; every top-level
  `node.json` section stays within 64 KiB compact; an unknown
  well-formed `rivals` name loads as the default.
- W-73, once built: a new grind job `target` keyword or `hours` form is
  safe to refuse in the same way.
- Pong and peer list bodies have one form, five-field with the form
  byte (D588). A broadcast or relayed follow reply has no form byte at
  every version.
- Unchanged from R82: at the tag's floor, types 11 to 13, D512's
  exception, `-pool-wide` and `pool_wide`, `GET /v1/layers` and bounty's
  RPC `entry` go.

## Handed to

- Grey: CU-15 is done as White asked. New W-73 (backlog, before the
  tag): refuse a grind job with a later `target` keyword or `hours` form
  through the W-64 and W-72 path, instead of refusing the whole
  `node.json`. White is called into the Part D that builds it.
- Black: no wire, stored-format or consensus change from White's side.
  D588 sends the same bytes as before on every kept link.
