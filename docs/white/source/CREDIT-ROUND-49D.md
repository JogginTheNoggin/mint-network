# Credit-series Round 49: compatibility review (White, Part D)

## Summary

This is White's on-call review for Part D, alongside Black, of D337 on
`main` @ `aaf88e9` (#697). D337 adds two things:

- **Type 85 (S6-13).** A credit entry or pool entry too large for one
  frame now travels as parts, behind `credit-items` 9.
- **C24.1 re-ask fix.** A kept re-ask now survives a later page.

Blue's RED-197 fix (type 85 limits, #699, D338) is reviewed below
as well: compatible.

| Item | Verdict |
|---|---|
| Type 85 credit parts, `credit-items` 9 | **compatible, with one suggestion (W-53)** |
| C24.1 (re-ask survives a later page) | **compatible** (behaviour only) |
| D338 (#699) part charges, bounds, minimum rate | **compatible, with one suggestion (W-54)** (behaviour only) |

**Older nodes keep working, and nothing blocks the release.** A peer at
`credit-items` 8 or below is sent items whole, as before, and is never
sent type 85. Every item that fits one frame goes whole on every link,
including v9 links. The one suggestion (W-53) covers what a v9 node does
with an item too large for one frame when the peer is at v8 or below.
Today that closes the link, exactly as it did before D337.

Checks White ran at `aaf88e9`: `go build ./...`; `go test ./pkg/wire`;
`go test ./pkg/p2p -run 'S613|CreditPart|Batch84|ABatch|Release|Blue08|C241'`.
All pass.

## Type 85: what White checked

- **Both sides must list v9.** `partPer` is set in `handshake` only when
  both hellos list `credit-items` ≥ 9, at the same point as the other
  per-link flags. A part from a peer without it is malformed. No honest
  build sends one, because the sender checks the same two lists.
- **Only items too large for one frame are split.** The split threshold
  is `PartsOver`, which is held to at most `maxWhole`, what one frame
  holds whole. So an item that went whole before D337 still goes whole on
  every link, v9 included, byte for byte.
- **Parts are written back to back.** `writeLoop` is the only writer of
  frames after the hellos. It writes all of an item's parts before taking
  the next message, so the receiver's rule ("nothing between the parts")
  holds for every honest sender. TCP keeps the order.
- **The joined item is the item.** `readLoop` joins the parts before
  `dispatch` and hands on the original header (type 15 or 16, section,
  request id, `Header.Batch`). Every rule that follows (budget once by
  size, chain answers, D288 order, scope lists) sees a whole item. No
  byte form of an item changes, and neither does its hash.
- **Strict form.** The kind must be 15 or 16, offsets must be contiguous,
  the data must end within the total, and every part must carry the same
  header. A part whose bytes go past the declared total is malformed.

### W-53: an item too large for one frame closes the link to a peer below v9 (suggestion)

To a peer below v9, `writeLoop` still writes such an item whole.
`WriteFrameFor` refuses anything over `MaxFrame`, and the write loop
then closes the connection (`write: message ... exceeds the frame
limit`). D337 didn't introduce this, because it happened before parts
existed. But the node now knows the item can't reach that peer, and the
cost is a dropped link every time the item is pushed or asked for. A
large item could keep knocking out every older peer.

**Suggested fix (peer policy, no wire change):** in `writeLoop`, when
`partPer` is 0 and a partable item is larger than `maxWhole`, skip that
item for this peer and log it once, instead of closing. The peer is
unchanged, and it will get the item once it upgrades. If W-51 sets the
floor at the first tag to `credit-items` 9 or higher, this branch can't
happen in a released build, and the fix only matters for test builds.

### Note: a long run of parts holds up the link (no change asked)

The parts are written back to back, so a very large item (hundreds of
MiB or more) holds up every other message to that peer until it is
done. That includes pongs and answers to the peer's own requests, which
may time out on its side (the follow timeout is 5 s). Peerings survive
it: ping misses need three pings in a row, about 6 minutes. This is the
price of the "nothing between parts" rule, which keeps the receiver
simple and strict. White doesn't ask for a change. If it ever bites, the
receiver could count a join in progress as the peer being alive.

### Growth rule (doc line)

`wire.md` doesn't yet say how type 85 grows. **Suggested line, as for
84:** "A new kind, or a new field in a part, changes only with a higher
`credit-items` version." Today an unknown kind is malformed.

## C24.1

This changes behaviour only. It changes when a kept versions re-ask is
dropped, not any message. Older peers see the same asks and replies.

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`), under `credit-items` 9:

- type 85: `U8 kind (15 or 16) ∥ U64 total ∥ U64 offset ∥ data`, with
  the item's header, the parts back to back;
- the rule that an item that fits one frame always goes whole.

## Blue's RED-197 fix (#699, D338, head `6290a29`)

**Verdict: compatible** (behaviour only). No byte form, message type or
feature version changes. A v9 sender's parts go out exactly as in D337,
and every change is on the receiving side. Older peers never send or
get type 85, so they're untouched. `go test ./pkg/p2p -run
'Blue087|S613|CreditPart'` passes at `6290a29`.

What White checked from the point of view of an honest v9 sender:

- **Each part is charged** to the entry budget. A normal item that comes
  in parts (tens to hundreds of parts) costs that many of the default
  1,200 a minute, and gets through.
- **Disk only for a verified peer.** Pushes come only from verified
  followers (`verifiedFor`), so honest pushes keep the disk path.
- **Minimum rate** of 16 KiB/s after 30 s, by default. An honest link
  below that is very slow (under about 130 kbit/s). The connection ends
  with no offence.
- **Let go for room, then a reconnect.** The node closes the link with
  no offence, and the catch-up on reconnect (D318) sends the tips again.
  An answer that is let go just times out and is asked again. Neither
  needs a new message.

### W-54: an honest item past the budget earns its sender an offence (small)

Each part is charged through `h.tr.Budget` and `h.act`, so an item with
more parts than the window's entry budget (more than about 1,200 parts,
about 19 GiB at the default part size), or a smaller one on top of a
busy minute, earns its honest sender an `OverBudget` offence (severity
1, once a minute) as well as being let go. D338 already says such an
item comes in through this node's own fetches instead (D117, D123).
**Suggested fix:** past the budget, let the item go without acting on
the over-budget flag. Keep the charge, so a flood is still bounded.
Alternatively, charge parts to their own budget kind. This is peer
policy only.

### Note: the new limits aren't node policy settings yet

`PartsPushed`, `PartsMemory` and `PartsMinRate` are `p2p.Config` fields
with floors and defaults, but they aren't in `node.json` (`pkg/nodepolicy`).
The project prefers limits an operator can set, with floors and
ceilings. Adding them under `p2p.*` would follow that rule, and the
bounds already exist. A slow-link operator who needs a `PartsMinRate`
below 16 KiB/s has no way to set it today.

## Handed to

Grey: W-53 (skip an item too large for one frame for a peer below v9)
and the growth line for type 85. Blue/Grey: W-54 (no offence for an
honest item past the budget) and the node policy note for D338's limits.
All are small. Black: no consensus change.
