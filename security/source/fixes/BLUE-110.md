# BLUE-110: no bounty offer carries a pool number; the list shows the pool from its id

| Field | Value |
| --- | --- |
| Fixes | RED-232 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `176a5dd` (Source round 99 Part A, CO-05b, D615) |
| Code | `c58c210` |
| Decisions | D616 |
| Review | White R99 (the bytes are White's call): drop the `U64` pool from every kind (T1), pin size and an id; no hello bump (T2); an old-form offer in `bounties.json` is dropped and reported, no conversion (T3); no special case for a peer's (T4); a reply-only `pool` from the pool id (T5); wire.md, bounty.md, the Offer comment (T6). Black R99: a claim's layer is found and weighed by Level, Entry and PoolID alone; target-not-held still refused at post; a failing peer offer dropped with no offence; no consensus vector changes; mutation-check. |

## Summary

- **`pkg/bounty/bounty.go`:** `encode` and `decodeOffer` drop the `U64` pool after the series, for every kind. `Offer.Pool` is now `*uint64` (`json:"pool,omitempty"`), set only on a reply's copy, never encoded. The `Offer` comment gives the form.
- **`pkg/bounty/book.go`:** `FileFormat` goes from 1 to 2 (White's W-78). A format 1 `bounties.json` loads with all its offers left out and reported in `dropped` in one line, with no conversion; the next save writes format 2. Trailing bytes a later release appends to an offer are still allowed and kept (W-27). (A first version refused any offer not exactly in this release's form; White's W-78 replaced it, since it would drop a later release's offers on a step back.)
- **`pkg/rpc/bounty.go`:** the post builds the offer with its pool id only. `shown(o)` sets `LevelName` and the pool number `Engine.PoolIndexOf` gives the pool id in the node's series (nothing for a batch layer or an unplaced pool), for `GET /v1/bounty` (`mine`, `held`, `done`) and the post reply.
- **Docs:** `docs/protocol/wire.md` row 70 (kind 2's fields, 121 bytes; kind 1 unknown; no pool number), `docs/modules/bounty.md` (step 1, the `Offer` row).
- **GUI:** unchanged. The Bounty view reads `pool`, which the reply still carries, now read from the pool id.

## Tests

- `bounty.TestKindOneIsUnknown`: kind 2 is 121 bytes, a fixed offer's id is pinned (`ba347cb2…19db`), and a shown pool does not change the bytes. With the `U64` put back it fails ("a kind 2 offer is 129 bytes").
- `bounty.TestBlue110FormatOneOffersAreDroppedAtLoad` (new): a format 2 offer with two appended bytes loads and keeps them; the same file marked format 1 loads with its offer left out and reported, a new offer posts, and the saved file is format 2. With the format 1 drop off it fails.
- `bounty.TestW28FileKeepsLaterFields`: its "later format" is `FileFormat + 1` (was 2).
- `cli.TestS809BountyAtALevelIsPostedWorkedAndPaid`: the post reply's `pool` and the grinder's held offers' `pool` are pool 1, read from the pool id, and `bounties.json` holds no `pool`. With `shown` not setting the pool it fails.
- `book_test.go`, `rpc/blue106_test.go`: their offers no longer set `Pool`.
