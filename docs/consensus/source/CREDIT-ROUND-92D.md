# Credit-series only Round 92, Part D: the header's stated weight and the retired hello features (Black)

## Summary

This review covers Source Round 92 of "Credit-series only 1": the lead's
#1056 (D604, White's W-74). Red found nothing and Orange is not due, so
there is no Part C. White reads the byte-form change in parallel.

- `main` at `476f1cb`: the common header no longer carries a stated
  weight (the hop count follows the flags; wire version stays 1); the
  hello features `layers-from`, `many-layers`, `parts`, `release` and
  `layers-by-arrival` are retired; `wire.Floors` drops
  `layers-by-arrival`. CO-04, CO-14 and the rest of CO-05 move to
  milestone 2 (the pool-wide reads they feed go with CO-12).

**Result: 3 clear, 0 blocked. No consensus rule, Credit-series message
type, codec or vector changes. Two new-build nodes with the same data
still agree, and nothing a node used to find or take a heavier history
is lost. Black's `checks.sh -skip-long` on `476f1cb` is all ok.**

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | Header stated weight removed | Clear. After CO-02 no code read `Header.Stated` (the field's removal builds, so there was no reader left; its only reader was the pool-wide chase, removed in R90). The credit path states weights in its own bodies: weight ask replies (`weightask.go`), extension replies (`extension.go`) and the stated item (type 90, `DecodeStatedItem`), all unchanged. The request id (`wire.RequestID` over type, section and body) does not cover the header, so request matching is unchanged. Every new-build node encodes and decodes the same header, so no two of them disagree on a frame. A pre-Credit-series frame no longer decodes and counts as a malformed message, which only an unsupported build sends (D596): policy, not a fork |
| 2 | Five hello features retired, `layers-by-arrival` off the floor | Clear. Each named only types removed in CO-02; no message they gated is sent or taken. `wire.OwnFeatures` and `wire.Floors` change together, so every new-build node lists every floor of every other (`TestCU11OwnHelloListsEveryFloorUnderEverySetting`). A peer still listing a retired name is kept (unknown features are skipped). `entry-weights` keeps version 2 (type 90); only its version 1 meaning (pool-wide hash chain stats) went. Names and type 47 never reused |
| 3 | The re-plan (CO-04, CO-14, rest of CO-05 to milestone 2) | Clear. Milestone 1 now closes every way pool-wide data travels between nodes; the local reads and builds that remain cannot reach a peer (types 11 to 13 and 20 to 28 are unknown since CO-02). Black's R91 asks are in CO-06's done test (C50.1 to C50.3, the step 8 fold) and CO-04's PR will list each moved test's old and new check |

## C50

Open on CO-06 (R93 A), now written into its done test. C50.2 (D186 term
3 on the credit path: a peer whose hello lists only the floors, or lies
above them, still has its heavier credit history taken) now uses the
new floor list of four.

## Checks

`scripts/checks.sh -skip-long` on a fresh worktree of `476f1cb`, started
with `setsid`: every step ok (test 445 s, fuzz 234 s, release build 99 s,
end to end 243 s).

## Holds and watch list

- Holds C5, C7, C9, C12.3 carry; CO-09 rewrites them for the credit path.
- Watch list unchanged.

## Next

Next condition C51. Review: CREDIT-ROUND-93D.
