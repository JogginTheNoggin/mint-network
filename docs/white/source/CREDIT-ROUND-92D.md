# Credit-series only Round 92: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`476f1cb` (#1056, D604): the common header loses its stated weight (W-74),
five hello features are retired (`layers-from`, `many-layers`, `parts`,
`release`, `layers-by-arrival`), and `wire.Floors` drops
`layers-by-arrival`. Red left one backlog note: a hello between a build
before and after #1056 fails with a confusing error, because the wire
version stays 1.

Under D596 no build before an agreed release is kept compatible, so a
link between builds on either side of #1056 is not owed. White checks the
new form on its own, the docs, and what the first tag freezes.

| Item | Verdict |
|---|---|
| Header without stated weight | **as asked (W-74 closed)**: encode and decode match `wire.md`; a live chain of three `476f1cb` nodes passed 36 messages each way on both links with no error |
| Retired hello features | **as asked**: the build lists `credit-items` 11, `discovery5`, `entry-weights` 2, `scope-lists`, `scope5`; the floor drops `layers-by-arrival`; a hello that still lists a retired name is skipped, not refused |
| Mixed-build hello (Red's backlog note) | **no change needed before the tag**; an optional log hint (below). White advises keeping wire version 1 |
| `docs/protocol/wire.md` | **compatible**; four stale lines about the header's weight remain, for CO-07 (below) |
| Stored formats, `node.json`, RPC | **no change** |

**Nothing blocks the round.** No new White finding.

Checks run at `476f1cb`:

- `go vet ./pkg/wire ./pkg/p2p`
- `go test ./pkg/wire`
- `go test -race ./pkg/p2p -run 'CU11|Bounty|Hello|Floor|Discovery|Ping|Pong|Scope5|Batch'`
- `go test ./pkg/cli -run 'TestDocs|TestPeers'`
- a live chain (not committed): three `476f1cb` nodes on the quick test
  series, C dialing B and B dialing A; and a fourth node built at
  `65c5483` (before #1056) dialing B.

All of them pass.

## What White checked

### The header

- `EncodeFor` writes flags, then the hop count (`U16`), then the body;
  `DecodeFor` reads the same. The `Stated` field is gone from
  `wire.Header`, and no caller in `pkg/`, `cmd/` or the GUI is left.
- `wire.md`'s header table matches. Type 47 is marked retired, its
  number never reused.
- Frame room: no constant reserved space for the stated weight (the
  header only got shorter), so nothing that splits items into frames
  changes.

### The hello

- `wire.OwnFeatures` and `wire.Floors` as D604 says. Live, all three
  nodes listed the same five features.
- A peer whose hello still lists a retired name is kept: unknown
  features are skipped (`wire.md`, "A node skips a feature or tag it does
  not know").
- The GUI's Peers view counts whatever features peers claim; it names
  none of the retired ones.
- A stale comment remains at `pkg/p2p/peer.go:810` ("without scope5,
  discovery5, scope-lists or layers-by-arrival"). Comment only, for any
  Part A.

### Mixed-build hello (Red's backlog note)

Live: the `65c5483` node dialing a `476f1cb` node logs, every ten seconds
or so, `dial failed ... wire: malformed message: hello: encoding: length
1869573632 above limit 256`. The new node logs nothing and marks nothing:
the old frame's empty stated weight (one byte) shifts every later field,
so the hello body misreads.

White's view:

- **Keep wire version 1.** Under D596 every node moves to the same build
  at once until the first tag, and the freeze rules (W-17, D190: the
  release's characters, the header) are written for version 1 at the
  first tag. Bumping the version for a pre-tag change would set a habit
  every later pre-tag form change would have to follow, for builds no
  one runs.
- **Optional:** when a hello fails to decode, the log line could add
  "the peer may run a build with another wire form; nodes must run the
  same build until the first tag". A wording change in `p2p`, no byte
  change. It goes to the backlog with Red's note.

### `docs/protocol/wire.md`

Still about the header's stated weight, now gone:

- line 66, "Stated weight is never weight. It is only a reason to ask
  (see Catching up)", which now follows the "no stated weight" note;
- line 386, an entry stat's weight is "minimal big-endian, like the
  header's weight";
- line 611, "Weight check | Weight, with the stated weight in the
  header", in the pool-wide requests table;
- the "Catching up" steps around line 652, which describe the pool-wide
  chase.

All four are in sections CO-07 rewrites (docs describe the Credit-series
node only). None is a byte form a reader could follow today.

## For the freeze list

- The common header after the first tag: version, type, section (with
  the batch on a `scope5` link), request id, chunk, flags, hop count. No
  stated weight.
- The hello features a tagged build lists: `credit-items` 11,
  `discovery5` 1, `entry-weights` 2, `scope-lists` 1, `scope5` 1 (and
  `bounty` when on). Floors: `credit-items` 11, `discovery5`,
  `scope-lists`, `scope5` at 1. Retired names and type 47 are never
  reused.
- Unchanged: as in R87 D, R90 D and R91 D.

## Handed to

- Grey: W-74 closed. The optional hello log hint goes with Red's backlog
  note. The `peer.go:810` comment and the four `wire.md` lines go to
  CO-07.
- Black: the header change carries no consensus rule; no other wire,
  stored-format or consensus change from White's side.
