# RED-232: a kind 2 bounty offer still carries kind 1's pool number, which no node reads or checks, so a peer sets the pool `bounty list` shows

| Field | Value |
| --- | --- |
| Severity | Low. No fork, and no payment or claim goes wrong: work and claims use `PoolID` and the target. But the field is a leftover of the removed kind 1, against D596. A peer can put any number there, and `poon bounty list` and the GUI's Bounty view show it as the offer's pool. `docs/protocol/wire.md` still describes type 70 as kind 1 only |
| Label (triage) | **In-round** (proposed) for the docs and the display or receive check. Dropping the field from kind 2's bytes changes the offer's byte form, so it is White's call (and allowed before a release under D596). Grey decides |
| Status | fixed |
| Fixed by | BLUE-110 (D616) |
| Found | Source Round 99 Part B, on `main` 176a5dd (#1099, D615) |
| Area | `pkg/bounty/bounty.go` (`Offer.Pool`, `encode`, `decodeOffer`, `Check`); `pkg/rpc/bounty.go` `bountyPostLeveled` (sets `Pool`); `docs/protocol/wire.md` type 70 row; `docs/modules/bounty.md` step 1 ("instead"); GUI `gui/web/static/views/bounty.js` lines 95 and 111 (`f.pool`) |
| For Black | Nothing: the bounty market adds no consensus rule (D196) |
| Tested | By reading. `git grep` finds no read of `Offer.Pool` outside `encode` and `decodeOffer`. `Check` and `ReceiveFrom` do not compare it with `PoolID`. `claimLeveled` (`Leveled`, `AddLayer`, `PassCreditItem`) and `bountyWork` (`GrindLeveled`) use `PoolID` and `Entry` only |

## What is wrong

- **Kind 1 needed the number.** A kind 2 offer is kind 1's fields with `level` and `pool id` added after the salt: `U8 kind ∥ Hash series ∥ U64 pool ∥ Hash entry ∥ … ∥ U64 salt ∥ U8 level ∥ Hash pool id`. The `U64 pool` was kind 1's pool number, since the pool-wide path named a pool by index. Kind 2 names it by `pool id`.
- **Now nothing reads it.** Since D615 removed kind 1, no node reads `Pool`, beyond decoding and re-encoding it, and nothing checks it:
  - `bountyPostLeveled` fills it from the request (and leaves it 0 for a batch layer).
  - A peer's offer passes `Check` and `ReceiveFrom` whatever `Pool` says, even when it is not `PoolOf(PoolID)`, or is past the series' pool count.
- **So a peer chooses the pool that is shown.** `poon bounty list` prints the offer's `pool` field, and the GUI's Bounty view shows `f.pool` in its held-offers table. A worker reading the list sees the number the peer chose, while the work goes on `pool_id`'s pool. The payment is not affected, but the offer is shown on a pool it is not of.
- **The docs still describe kind 1.** `docs/protocol/wire.md`'s type 70 row still reads "`U8` kind (1 layer) ∥ … `U64` pool ∥ `Hash` entry …", with no kind 2 level and pool id. That describes only the removed kind. `docs/modules/bounty.md` step 1 still says the credit-path offer names a level and target "instead", against a kind that no longer exists.

## Suggested fix (Red does not implement)

1. **Docs, now.** Make `wire.md`'s type 70 row kind 2: kind 2 ∥ series ∥ pool (unused, see below) ∥ target ∥ strength ∥ amount ∥ count ∥ open seconds ∥ salt ∥ level ∥ pool id. Say kind 1 is unknown (D615). Drop "instead" from `bounty.md`.
2. **Without a byte change.** Treat `Pool` as unread:
   - Show the pool by `pool_id` in `bounty list`: the pool number the node's series gives that id, with nothing for a batch layer.
   - Either ignore an offer whose `Pool` is not `PoolOf(PoolID)` (no offence, like an unknown kind), or make the list's `pool` come from `PoolID`.
   - Tell the coordinator, since the GUI reads `pool`.
3. **Or drop it from kind 2's bytes** (White, before the first tag; D596 keeps nothing for older builds). Kind 2's id and size change once, and the `U64` goes from the form.

## Test to keep

- A peer's kind 2 offer with `pool` 7 and `pool_id` of pool 2. `poon bounty list` shows pool 2, or the offer is not kept.
- `wire.md`'s type 70 row names kind 2's fields and no kind 1.

## Resolution

Fixed in R99 Part C by BLUE-110 (D616), by suggestions 1 and 3, with White's call on the bytes and on Black's and White's terms. The `U64` pool leaves every offer kind's bytes (kind 2 is 121 bytes; its id changes once). `Offer.Pool` is reply-only, read from the pool id by the node's series, so `poon bounty list` and the GUI show the pool the work goes on and a peer cannot choose it. `bounties.json` goes to format 2: a format 1 file's offers are dropped at load and reported, with no conversion (White's W-78). `wire.md` row 70 and `bounty.md` describe kind 2. Tests: `bounty.TestKindOneIsUnknown` (size and pinned id), `bounty.TestBlue110FormatOneOffersAreDroppedAtLoad` and `cli.TestS809BountyAtALevelIsPostedWorkedAndPaid` (pool from the pool id), each failing with its fix reverted.
