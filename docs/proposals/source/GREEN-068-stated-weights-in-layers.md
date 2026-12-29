# GREEN-068: what peers state for an entry, in `poon layers`

| Field | Value |
| --- | --- |
| Status | proposed (prototyped) |
| Based on | `main` @ `4827400` |
| Area | `pkg/p2p` (`Host.Stated`, `StatedHint`), `pkg/watch` (`stated` in `EntryLayers`), `pkg/rpc` (`/v1/layers` fills it), docs (running-a-node, the browse guide, modules/poon, FEATURES) |
| Effort | small |
| Consensus | none: a read-only view of the hints table D213 already keeps. Nothing is counted, sent or ordered differently |
| Decided by | Grey; nothing for Black (no Black this round); White may note the reply field below |

## Summary

BASE.md asked Green to read the D213 docs (wire.md, the settings guide,
`p2p.gap_order`) as a node operator. Green ran two nodes on the worked
example and checked the setting four ways:

- **Setting it.** `p2p.gap_order: "gap"` and `"score"` both load.
- **A bad value.** `"Score"` is refused by `poon node` and by `poon
  doctor`, with the error "it takes score or gap" and the fix line.
- **Settings export.** `poon settings export` carries the setting.
- **`poon policy limits`.** The setting is not listed there, which is
  right, because it is not a number.

The node caught up on a peer's heavier layers with either order. The
docs are clear on what each order does.

**What was missing: the hints are invisible.** D213 keeps, for each
entry, what up to 8 peers stated last, and `score` ranks gaps by them.
But an operator could not see any of it. There was no way to answer
"which peers say this entry carries more than I hold?" or "why did my
node ask that peer first?". So the setting could be chosen but not
observed.

## The change

- **`poon layers -entry HASH` (and `GET /v1/layers`) gains `stated`.**
  It lists, for each peer that named the entry lately, the peer's
  address, its stated `weight` and its `layers` count. It is left out
  when no peer did, or when p2p is off. Read it against `own`: a stated
  weight above `own` means that peer says it has layers this node lacks.
  The value is copied from the hints table (`Host.Stated`) under its own
  lock, never the engine lock. Example `-o table`:

      own         5620367360
      count       10
      ...
      stated:
      PEER             WEIGHT      LAYERS
      127.0.0.1:17902  5620367360  10

- **Docs.**
  - running-a-node.md: a sentence on `p2p.gap_order` in plain terms, and
    on `stated`.
  - The browse guide: how to read `stated`.
  - modules/poon.md.
  - FEATURES.md: the entry weights row now cites D213, and lists
    `hints.go`. It cited only D211 and D212, although its text
    describes D213.

## How it was tested

- **`TestStatedHintsReadable` (pkg/p2p).** Node b catches up on node a's
  heavier layers, then holds a's stated weight and layer count for the
  tip. An entry no peer named returns nothing. The test does not build
  on main, because `Host.Stated` does not exist there.
- **By hand.** With two nodes, a layer added on one shows up under
  `stated` on the other, with the same weight as its `own` once synced.
- **The usual checks.** gofmt, go vet, staticcheck,
  `go test -race ./...` and GUI parity (82 commands) all pass.

## For White

`/v1/layers` and `poon layers` gain an optional `stated` list. No file
or wire format changes.

## Not done (ideas for later)

- **`first_seen` after a restart.** When an entry is replayed from the
  pool log, not from a snapshot, it takes the replay's time as its first
  seen time. Green saw `poon layers` show the restart time on both nodes
  for an entry built hours earlier. A later restart from a snapshot kept
  the time. This affects only views and the local "seen first"
  tie-break, so Green leaves it to Grey or Red to judge.
- **The score itself.** `stated` shows who said what. The rank it gives
  (the gap times the points) could be shown too, but points change by
  the second, so a snapshot of the rank may mislead more than it helps.
- **`p2p.gap_order` is case sensitive.** `"Score"` is refused. The error
  is clear, so this is left as is, matching `announce_version` and
  `port_map`.
