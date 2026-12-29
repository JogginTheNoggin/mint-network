# Credit-series Round 44: compatibility review (White, Part D)

## Summary

This is White's on-call review for Part D, alongside Black. It covers
D329 on `main` @ `ed1c81d` (#683), which adds three things behind
`credit-items` 8:

- a batch-of answer that names pools by number (type 84, mark 2);
- a weighted form of the versions reply (type 81), which states each
  version's weight;
- a written plan to retire types 11 and 14
  (`docs/proposals/credit-series/retire-types-11-14.md`).

| Item | Verdict |
|---|---|
| 84 mark 2 (pools by number) | **compatible** |
| 81 weighted versions reply | **compatible** |
| `credit-items` 8 | **compatible** |
| Retire plan for 11 and 14 | **sound, with one suggestion (W-52)** |

**Older nodes keep working, and nothing blocks the release.** A peer at
`credit-items` 7 gets mark 1 and the plain 81 reply, byte for byte as
before. A peer at 6 or below gets 14 and 19 as before. W-51 (the floor
at the first tag) is still open, and the retire plan now depends on it.

Checks White ran at `ed1c81d`: `go build ./...`; `go test ./pkg/wire
./pkg/seriesver`; `go test ./pkg/p2p -run
'S611|Batch|Pool|Versions|Weighted|C21|Answer'`. All pass.

## 84 mark 2: what White checked

- **Sent only on a v8 link.** `handleCreditAsk` writes mark 2 only for
  a kind 1 ask, when `batch84` is set and the peer lists `credit-items`
  8. Otherwise the answer is mark 1 (v7) or 19 (below), as before.
- **Read as an answer.** `FromBatch` turns mark 2 into type 19 at the
  top of `dispatch`, so the answer credit and the marked-answer rules
  apply unchanged. The pool refs are kept aside (at most 256 per peer).
- **A wrong ref costs nothing.** A pair whose id doesn't match the pool
  at that number in a held version indexes nothing, with no offence. A
  replier with an older or partial index can't harm the asker. It only
  loses the shortcut.
- **Strict form.** n is 1 to 64, a release must follow, and a mark
  above 2 is malformed. That matches the W-40/W-42 rule already in
  `wire.md` (a new mark or field needs a higher version).
- **The receiver is lenient.** It takes mark 2 from any peer, as it
  takes 14 and 19.

## 81 weighted reply: what White checked

- **Both sides pick the form by the same test.** `weightedReply(kind,
  mine, theirs)` is true for a kind 3 ask when both feature lists show
  `credit-items` ≥ 8. The replier and the asker evaluate the same three
  facts, so they never disagree on the form. A v7 peer gets the plain
  form, with the same bytes as before (`TestWeightedBatchReply` checks
  this).
- **Empty replies** (a series not followed, or an unknown kind under
  W-40) are `U16 0` in both forms, so there's no ambiguity.
- **The weight only orders fetching.** It never selects (B1.7). A
  non-minimal weight is malformed. The 64-byte cap matches the header's
  stated weight. A real weight is far below 2^512, so an honest replier
  never reaches the cap. The replier doesn't clamp, but that has no
  practical effect.
- **Paging is unchanged.** `byStated` reorders a page, but the next
  `From` still counts the releases received, so C21 and D310 still hold.

## The retire plan (11 and 14)

The plan keeps Black's rule: no path is removed before another carries
the same data, and there is no consensus change. White agrees with the
order. Step 2 (14 and 19) waits on W-51. Step 3 (11, 12, 13, 20 to 28)
waits until the credit path covers the pool-wide path, and comes with a
test inventory.

### W-52: a peer below the floor should be told, not quietly ignored (suggestion, with W-51)

In step 2, after the floor is set, a node "takes [14 and 19] as unknown
types (ignored)". No released build sits below the floor. But test nodes
running older development builds (testnet, the owner's own machines)
would connect and look healthy while getting no releases. That is a
hard fault to spot. **Suggested addition to step 2:** a peer whose hello
lists `credit-items` below the floor is closed at the handshake, with a
clear reason in the log ("peer runs credit-items N, this node needs at
least F: upgrade it"). Its address is not marked bad. This is peer
policy, needs no wire change, and changes no rule of validity.

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`), under `credit-items` 8:

- 84 mark 2: `U8 2 ∥ U16 n (1 to 64) ∥ n × (Hash pool id ∥ U64 number)
  ∥ release`;
- 81 weighted reply to kind 3: `U16 count ∥ count × (Bytes release ∥
  Bytes weight)`, with a minimal big-endian weight of at most 64 bytes.

## Handed to

Grey: W-52 is a line for the retire plan's step 2. W-51 (the floor at
the first tag) is still yours to put in front of the owner. Black: no
consensus change.
