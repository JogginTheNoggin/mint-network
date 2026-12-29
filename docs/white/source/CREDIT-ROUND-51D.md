# Credit-series Round 51: compatibility review (White, Part D)

## Summary

This is White's on-call review for Part D, alongside Black, of D340 on
`main` @ `7820535` (#704). D340 brings:

- weight and top K asks (S6-09), types 88 and 89, behind `credit-items` 11;
- stated entry weights on credit items (S6-10), type 90, behind
  `entry-weights` 2;
- a new `node.json` setting, `p2p.top_k` (off by default);
- W-55 from round 50: an unknown extension variant is now answered
  "not held", with no offence;
- C28 (extension pages never skip their first pool entry) and the
  extension ask retry and doubling step back (behaviour only).

| Item | Verdict |
|---|---|
| Types 88/89 weight and top K asks, `credit-items` 11 | **compatible** |
| Type 90 stated item, `entry-weights` 2 | **compatible, one small order fix (W-56, backlog)** |
| `p2p.top_k` | **compatible** |
| W-55 (unknown extension variant answered "not held") | **done, checked** |
| C28, extension retry, step back | **compatible** (behaviour only) |

**Older nodes keep working, and nothing blocks the release.** A peer
below `credit-items` 11 is never sent 88 or 89. A peer below
`entry-weights` 2, or one that does not list `entry-weights` at all
(`p2p.no_entry_weights`), gets credit and pool entries as plain 15 and
16, byte for byte as before. A node that does not know 88, 89 or 90
ignores them as unknown types.

Checks White ran at `7820535`: `go vet ./pkg/wire ./pkg/p2p
./pkg/nodepolicy`; `go test ./pkg/wire ./pkg/nodepolicy`; `go test
./pkg/p2p -run 'S609|S610|C28|W55|Extension|Weight|Stated|Hello|Feature'`.
All pass.

## Weight and top K asks (88/89): what White checked

- **Gated on both lists.** `Weigh` sends only when the peer lists
  `credit-items` ≥ 11 (`canWeigh`), at the ask pace (`askRoom`), with at
  most 16 open per peer and the ask TTL clearing old ones.
- **Strict and lenient in the right places.** An unknown status in 89 is
  read as "not held" (as W-40 asks). More than 64 tips, a weight with a
  leading zero, and trailing bytes are malformed. Weights are capped by
  `maxWeightBytes`. Tips that contradict themselves, or more tips than
  were asked for, are dropped with no offence, so a later replier that
  lists more is not punished.
- **Only the first reply is free.** `claimWeightAsk` follows the same
  claim-first-reply rule as 81, 83 and 87. A reply to no open ask is
  ignored.
- **A stated weight only orders what is fetched.** Tips heavier than this
  node's own weight are asked for as pool entries; what is selected is
  still decided by the entries themselves. No depth limit.
- **Growth.** 88 carries no flags byte, so any new ask option or reply
  field needs `credit-items` 12. That matches W-41 and the trailing-bytes
  rule (W-42), and `wire.md` says so for the extension pair. White
  suggests one line in the 88/89 section of `wire.md` saying the same,
  so the rule is next to the form it covers (doc only, backlog).

## Stated items (90): what White checked

- **Gated on both lists, set at handshake.** `stats2` is fixed per link,
  like `scope5`, and needs both hellos at `entry-weights` ≥ 2.
- **Ignored when not agreed.** A 90 from a peer the link did not agree
  it with is dropped like an unknown type, with no offence.
- **Taken as the item it carries.** `dispatch` unwraps 90 at the top, so
  the item keeps its own type, section and request id. Budgets, the
  claim-first-reply rule, chain answers and the extension paging all see
  15 or 16, as before. The stat is never hashed or counted.
- **Malformed only where the form is broken.** An item type other than
  15 or 16, or a bad weight, is malformed. A stat that fails the cheap
  checks (below Total layers at the minimum strength, or a pool entry
  below its credit entries) is dropped and counted, never an offence.
- **Parts.** An item sent in parts (85) goes with no stat, as `wire.md`
  says. The frame room left by `maxWhole` (512 bytes of header room,
  less a five-field header of about 245 bytes) covers the at most 70
  bytes a stat adds, so an item at the parts limit still fits in one
  frame as a 90.
- **`p2p.no_entry_weights`.** Such a node stops listing `entry-weights`
  at all, so it is never sent 90.

### W-56: the stat is added after the frame size check (backlog, small)

In `writeLoop`, the W-53 check ("an item too large for one frame is left
out for a peer below the parts version") measures the plain item, and
the 90 wrap happens after it. An item that fits by fewer than about 70
bytes would then become a 90 over `MaxFrame`, the write would fail, and
the link would close, which is what W-53 was meant to stop.

This can only happen with a peer that lists `entry-weights` 2 but
`credit-items` below 9. No build in this repo lists that pair, so it is
not reachable today. **Suggested fix:** wrap first and size-check the
message that is actually written, or send the plain item when the 90
would not fit. One test with a frame limit set just above the plain
item would cover it.

## `p2p.top_k`

- `node.json` is read with `json.Unmarshal`, so an older build ignores
  `top_k`, and a file without it gives 0, which is off.
- The bound is 1 to 64 with 0 meaning off, listed in `Bounds()` and in
  `zeroMeans`, so the CLI and GUI pick it up without a change. A node
  with it off still answers the weight (status 0 with no tips).

## W-55: done

`DecodeExtensionAsk` no longer refuses a variant above 2. The ask is
answered status 3, "not held", with no offence, which matches batch asks
(unknown kind) and layers asks (unknown level). `wire.md` and the test
say the same. Nothing was released at `credit-items` 10, so no older node
treats the variant as malformed.

## Test gaps (backlog)

- No test checks that `Weigh` refuses a peer at `credit-items` 10.
- No test checks that a 90 from a peer the link did not agree it with is
  ignored with no offence. The S6-10 test covers a peer with no
  `entry-weights`, but not one at `entry-weights` 1.

## For the freeze list

- `credit-items` is now at 11 and `entry-weights` at 2. W-51 (the first
  tag sets each feature's floor and drops pre-tag paths) should name
  both floors. W-52 (closing a peer below the floor at handshake with an
  upgrade reason) is still open.
- The 89 tip form (`Hash tip ∥ VarBytes weight`) carries no layer count,
  unlike the 90 stat (weight and Total). If the asker should ever run
  the Total-based cheap check on tips, the field must be added before
  the tag, or later behind `credit-items` 12. This is Grey's call, and
  White has no preference.
- Type numbers 88, 89 and 90 are taken and must never be reused.

## Handed to

- Source Grey: W-56, the `wire.md` growth line for 88/89, the two test
  gaps, and the freeze-list notes.
- Black: nothing here changes a verdict; 90 stats and 89 tips are hints
  only (B1.7).

## Blue's RED-198 fix (#706, BLUE-088, D341): compatible

White checked Blue's PR, based on `7820535`. **It changes no byte form,
feature version or setting, so older nodes see nothing new.**

- A malformed 90 is still malformed before any gate, as in D340. A good
  90 is unwrapped at the top of `dispatch` as before. Its stat is now
  kept only after the item passes its own budget, and only from a peer
  verified for the section, for a pool this node holds. Before, it was
  kept on arrival. This is behaviour only: a stat is a hint and never
  decides a verdict (B1.7).
- Stats are evicted oldest first in O(1). When the table is full and
  the oldest stat is still fresh, the new one is not kept, which matches
  D340. The order queue is compacted at twice `maxStats`, so memory per
  peer stays bounded.
- W-56 (the 90 wrap after the W-53 size check, in `writeLoop`) is not
  touched by #706 and stays in the backlog.

Checks: `go vet ./pkg/p2p`; `go test ./pkg/p2p -run
'Blue088|S610|S609|Stated'` at #706's head. All pass.
