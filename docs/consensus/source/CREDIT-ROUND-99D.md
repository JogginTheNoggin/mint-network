# Credit-series only Round 99, Part D (Black)

## Summary

This review covers Source Round 99 of "Credit-series only 2": the lead's
#1099 (D615, CO-05b: bounty kind 1 goes), Red's #1100 (RED-232) and
Blue's fix for it (#1101, BLUE-110, D616, head `4763c6b`). White reviews the offer bytes beside
Black.

- `main` at `176a5dd`. In `pkg/` the change touches only `bounty`,
  `p2p/bounty.go`, `rpc/bounty.go` and `cli` outside tests: the bounty
  market, which is node policy (D196). No consensus package changed.

**Result: 3 clear, 0 blocked.** C51 stays open on CO-10; C52's terms wait on
CO-12b to CO-12e. Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D615, CO-05b (#1099) | Clear. `KindLayer` goes and kind 1 is an unknown kind: `Check` refuses it on post, on receive (offer and list) and on load, and `ReceiveFrom` drops it with no offence; a take or claim naming one is answered `closed`, no offence (D516); kind 1's number is not reused. Kind 2's bytes and id are unchanged (`TestKindOneIsUnknown`: 129 bytes). A leveled offer is still posted only when its target is held at its level in `PoolID`, so a claim is paid only for a layer the credit path counts. `/v1/bounty/post`'s `entry` and `find_pool` are plain unknown fields. The moved tests are listed with old and new checks; none of the C5, C7, C9, C12.3 or P0 tests is among them |
| 2 | RED-232 (#1100) | Clear: findings only. The kind 2 offer's unread `pool` number changes only what the list shows; no layer's weight or holding reads it |
| 3 | BLUE-110 (#1101, D616; code `c58c210`, W-78 file format `a189fbd`, records `f8ce0eb` and `4763c6b`) | Clear, on the four terms Black sent before the push. White chose to drop kind 1's `U64 pool` from the offer bytes: a kind 2 offer is 121 bytes and its id changes once (pinned in `TestKindOneIsUnknown`). `Offer.Pool` is a reply-only value read from `pool_id` through the node's own series; nothing that holds, weighs or pays reads it, and a claim's layer is still found by Level, Entry and PoolID alone. The post-time held check is unchanged; a peer offer failing `Check` is dropped with no offence; `bounties.json` moves to format 2 and a format 1 file's offers are left out and reported, with no conversion (D596, W-78). Offers are not in `pkg/vectors`, which is untouched. **Note for the list:** CO-05b's done test said "kind 2 offers' bytes are unchanged"; D616 changes them, by White's call before any release. That is a market byte form, not a consensus one, so Black has no objection; Grey amends the row's wording. Mutation reproduced by Black: writing the `U64` back fails `TestKindOneIsUnknown` ("129 bytes"), restored passes; `pkg/bounty`, `pkg/vectors` and the bounty tests in `pkg/rpc` and `pkg/p2p` pass on `c58c210` |

## Checks

`scripts/checks.sh -skip-long` (D600) on a fresh worktree of `176a5dd`, started with `setsid`, 4 cores. The container restarted twice in this part. The second run finished gofmt, vet, build, cross-build (ok), test ok 451 s, gui ok, demo ok and fuzz ok 241 s before the restart. The remaining steps were then run on their own from the same script, the steps before them cut out: release build ok 122 s, browser ok, end to end ok 246 s (`gui watch e2e: ok`). Every step passed.

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path (no test of theirs moved).
  C51 open on CO-10. C52.1 to C52.8 wait on their parts.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R100 A: CO-12b (the credit path takes every
transaction on its own), under C52.1 to C52.4; White reads the pending
file's changed meaning.
