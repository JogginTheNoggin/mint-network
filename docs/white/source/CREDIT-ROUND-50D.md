# Credit-series Round 50: compatibility review (White, Part D)

## Summary

This is White's on-call review for Part D, alongside Black, of D339 on
`main` @ `82c469a` (#701). D339 brings:

- extension asks (S6-08), types 86 and 87, behind `credit-items` 10;
- three new `node.json` settings: `p2p.parts_pushed_mib`,
  `p2p.parts_memory_mib` and `p2p.parts_min_rate_kib`;
- the fixes for White's W-53 and W-54 from round 49;
- C27.2: the slowest join goes first at the reserve.

| Item | Verdict |
|---|---|
| Types 86/87 extension asks, `credit-items` 10 | **compatible, with one choice before the tag (W-55)** |
| New `node.json` settings | **compatible** |
| W-53 (an item too large for a frame is left out for an older peer) | **done, checked** |
| W-54 (no budget offence for parts) | **done, checked** |
| C27.2 | **compatible** (behaviour only) |

**Older nodes keep working, and nothing blocks the release.** A peer
below `credit-items` 10 is never sent 86 or 87. A node that does not
know them ignores them as unknown types. Every message older peers get
is byte for byte as before.

Checks White ran at `82c469a`: `go build ./...`; `go test ./pkg/wire
./pkg/nodepolicy ./pkg/poolhist`; `go test ./pkg/p2p -run
'S608|S613|Blue087|Extension|W53|W54|Large'`. All pass.

## Extension asks: what White checked

- **Gated on both lists.** Asks go only to a peer listing `credit-items`
  ≥ 10, at the ask pace (W-43), with at most 64 open per peer.
- **The extension travels as the existing types.** Pool entries, credit
  entries and layers go as 15, 16 and 17 (or 85 parts for a big item)
  carrying the ask's request id. That is the D288 chain-answer form with
  a different request id, so no item byte form changes. The reply (87)
  comes last. These pushes only ever go to a v10 peer, which knows the
  request id names its own extension ask.
- **Requested data stays bounded.** At most 4,096 items and 4 MiB per
  ask from the sender. On the receiver, items past that count as pushes.
  Only the first 87 reply to an open ask is free (claim-first-reply, as
  for 81 and 83).
- **Strict and lenient in the right places.** An unknown status in 87 is
  read as "not held" (lenient, as W-40 asks). `more` above 1, a
  non-minimal weight, and trailing bytes are malformed. Weights are
  capped by `maxWeightBytes`. `wire.md` states the growth rule ("a new
  variant, status or field only with a higher `credit-items` version").
- **No depth limit.** Paging from `last` and stepping back to the root
  have no cap. A stated weight only decides whether a peer sends,
  never what is selected.

### W-55: an unknown extension variant is malformed (choice, before the tag)

`DecodeExtensionAsk` refuses a variant above 2 as malformed, which
charges the asker an offence. For batch asks (unknown kind, W-40) and
layers asks (unknown level), this build already answers empty with no
offence. So a later variant 3 sent to a v10 node would be punished,
unless the asker checks the version first. The growth rule in
`wire.md` covers that today. **Suggested fix (choose before the tag):**

- (a) Preferred, for consistency with W-40: decode an unknown variant
  without error and answer status 3 (not held), with no offence.
- (b) Or keep the strict check, and note in D339 that this one is strict
  on purpose.

## New settings: what White checked

- `p2p.parts_pushed_mib` (64 to 1,048,576, default 1,024),
  `p2p.parts_memory_mib` (16 to 65,536, default 256) and
  `p2p.parts_min_rate_kib` (1 to 1,024, default 16). Each has a floor,
  a ceiling and a default (0 means the default), as the project's rule
  for limits asks.
- **Old and new `node.json` files both load.** `node.json` is read with
  `json.Unmarshal`, which skips unknown keys. A file that sets these
  keys still loads on a build without them (the keys are ignored). A
  file without them gets the defaults, which are D338's values. Policy
  bundles don't import settings (`HasSettings`), so their strict reader
  isn't affected.
- The settings bound how many large items come at once and how slowly,
  never an item's size (D117).

## W-53 and W-54: checked

- **W-53.** In `writeLoop`, a partable item whose frame would pass the
  limit is left out for a peer without parts, with one log line per
  connection, and the link stays up
  (`TestW53AnItemTooLargeForAFrameIsLeftOutForAPeerBelowTheVersion`).
- **W-54.** Parts are charged with `Tracker.Charge`, which spends when
  there's room and otherwise spends and flags nothing. The read waits
  and tries again. A flood is still bounded, and an honest sender is
  never flagged.

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`), under `credit-items` 10:

- 86: `U8 variant ∥ Hash pool id ∥ Hash anchor ∥ U16 limit ∥ VarBytes
  weight to beat`;
- 87: `U8 status ∥ U8 more ∥ Hash pool id ∥ Hash anchor ∥ Hash last ∥
  VarBytes stated weight`, after the pushes that carry the ask's
  request id.

## Handed to

Grey: W-55 is a choice before the tag (a or b). W-51 (the floor at the
first tag) is still open. Black: no consensus change.
