# Credit-series Round 39: compatibility review (White, Part D)

## Summary

White's on-call review for Part D, alongside Black, of the wire changes
on `main` @ `ac504c2` (#663) and of Blue's #665 (head `375b865`, open):

| Decision | What it changes | Verdict |
|---|---|---|
| D314 | hello extension tag 1: a scope list, behind `scope-lists` 1 | **compatible** |
| D315 | bounty offer kind 2 (a layer on a target with a level), bounty version 1 | **compatible** |
| D316 | send order (batch before its items), ask share for the chase | **compatible** (behaviour only) |
| D317 (#665) | an item waits only behind its own batch's release | **compatible** (behaviour only) |

**Older nodes keep working, and nothing blocks the release.** A node
without `scope-lists` skips tag 1 and keeps no extension value. A node
that doesn't know offer kind 2 ignores the offer, with no offence. No
byte form, header form, message type or stored format changes. There
are two rule lines to settle before the first tag (W-44, W-45). Neither
needs code.

Checks White ran: `go build ./...`; `go test ./pkg/wire ./pkg/bounty`;
`go test ./pkg/p2p -run 'Scope|Bounty|Leveled|Order|Previous|Layers'` at
`ac504c2`; `go test ./pkg/p2p -run 'Blue080|Order|Previous|Scope'` at
`375b865`. All pass.

## D314: scope lists in the hello

What White checked:

- **Old peers.** The hello is sent before the peer's hello is read, so
  every peer gets the list, old or new. It costs at most about 11 KB
  (64 scopes in the five-field form). That is far under the hello
  limits (32 extensions, 64 KiB each, `pkg/wire/hello.go`). A node
  that doesn't know tag 1 skips it (D190), so an older peer sees only
  a longer hello.
- **Feature order.** `OwnFeatures` must be sorted, since the decoder
  refuses an unsorted list. `scope-lists` sorts before `scope5` (`-` is
  below `5`), and the build lists it in that order.
- **Both sides must list it.** The list narrows what is sent only when
  the sender lists `scope-lists` 1 and the receiver does too
  (`handshake`, `ScopeListOf`). A list that doesn't decode is ignored,
  with no offence. A later build that drops the feature also stops the
  narrowing.
- **Follow requests are unchanged.** A node that sends a list still
  sends its direct follow requests after the hello. A peer without the
  feature therefore still learns what it follows, exactly as before.
- **Only pushed pool items are narrowed** (`passCreditItem`).
  Releases, answers to the peer's own asks and everything else go as
  before. The list never changes a verdict or a peer's standing.
- **Strict form.** Count 1 to 64, depth 0 to 5, and trailing bytes are
  malformed. A new field therefore needs `scope-lists` 2, which is the
  same rule as W-42, already written in `wire.md`.

### W-45: a change in what a list means needs a higher `scope-lists` version (rule, before the tag)

A v1 list carries a promise both ways. The sender still gets every
release of each series in its list, since a pool follower needs all
the batches to check its own (G16.2). It also keeps the same list for
the whole connection. S6-25 plans batch scopes and following a single
batch. If a later build narrowed releases by a peer's batch scopes, a
v1 peer that put a batch in its list would stop getting releases it
needs.

**Suggested rule for D314 and `wire.md`:** "A server narrows releases,
or reads a list in any other way than v1 does, only for a peer that
lists `scope-lists` 2 or more. A list that changes during a connection
is a new message type, sent behind a higher version." No code.

## D315: bounty offer kind 2

What White checked:

- **Old nodes ignore it.** `ReceiveFrom` drops an offer that fails
  `Check`, and an unknown kind fails `Check`. That means no offence and
  no relaying, as W-29 requires for staying at bounty version 1. The
  offer id is still the hash of the bytes as received, so every node
  names a kind 2 offer alike.
- **Kind 1 is byte for byte the same.** The two new fields are read
  and written only for kind 2.
- **Size.** Kind 2 adds 33 bytes, well within the 1,024-byte offer
  limit (W-32).
- **Unknown levels.** A level above 3 fails `Check`, so a later level
  is ignored the same way (no offence).

### W-44: where later bounty fields go (rule, before the tag)

W-29 lets a later release add a trailing field after `Salt` that older
nodes ignore. Kind 2 now puts its own fields right after `Salt`. So
"after `Salt`" no longer names one place for every kind. **Suggested
rule for `wire.md` (next to W-29):** "Each kind's own fields come right
after `Salt`. A later trailing field shared by all kinds goes after
them, and a reader skips by kind before reading it." No code.

## D316 and D317 (#665): send order

Behaviour only. Neither changes a form, and both send the same messages
in a different order.

- D316 holds an item until its batch's run is announced, and queues it
  behind a peer's paced releases. An older peer gets the same messages,
  and in an order it already handles: it keeps an item waiting on what
  it needs and asks.
- D317 makes an item wait only behind a release of its own batch. It
  finds that batch from `Message.Batch`, which `releaseMsg` sets from
  the computed batch id for every peer, not only `scope5` peers. So the
  batch-before-items order also holds toward an older peer, whose header
  never carries the batch on the wire.

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`):

- hello extension tag 1 under `scope-lists` 1:
  `U8 count (1 to 64) ∥ count × section5`. Tag 1 is never reused.
- bounty offer kind 2: after `Salt`, `U8 level ∥ Hash pool id`, with
  `Entry` as the target.

## Handed to

Grey: W-44 and W-45 are doc lines to add before the tag. Nothing else is
asked. Black: no consensus change.
