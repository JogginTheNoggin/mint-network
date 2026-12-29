# BLUE-054: the head table's cost, and payment requests from before the address change

| Field | Value |
| --- | --- |
| Fixes | RED-156 (low, medium once wired), RED-157 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `47add8c` (Credit series round 3 Part C) |
| Code | `dd1d5ef` |
| Decisions | D239 |
| Review | No consensus rule added or changed; the head root bytes are unchanged (vectors pass). The new setting `pool_ceiling` has a floor and a ceiling, only declines to follow a series, and never refuses a heavier history. For Black and the owner: the head table cost is inherent in the head root addendum and is not counted in Pools and Portions section 8 or G24.3 (a design document change, not made). |

## Summary

- **RED-156.**
  - `poolentry.NewHeads` and `HeadsOf` return `ErrTooLarge` for a pool of 0 credits, more than 2^40 (`MaxDepth`), or too large for `int`, instead of panicking.
  - The table no longer stores leaves: a leaf is worked out from its head (or the empty value) when `Set` or `Proof` needs it, so a credit costs about 64 bytes instead of 96.
  - `pool_ceiling` (node policy, 1,024 to 2^30, default 1,048,576): `Accepted` refuses and `DeclinesSeries` declines a series whose `pool_size` is above it, with `ErrPoolCeiling` ("not followed here").
  - Fuzz targets for `credit.Decode` and `poolentry.Decode` (G26.4).
- **RED-157.** Request files carry `kind` (`poon-request`) and `format` (1). `Request.Check` refuses another kind, no format (`ErrOldRequest`), a later or negative format, and a request with no policy.

## Consensus

None. See D239.

## Tests

- `pkg/poolentry/blue054_test.go`: `TestBlue054HeadsTooLarge` (0, 2^40 + 1, 2^62, 2^63 + 1 and the largest u64 all give `ErrTooLarge`; the old code panicked or did not compile), `TestBlue054HeadsMatchTheAddendum` (root and proofs against a naive full tree, over a run of `Set`s)
- `pkg/nodepolicy/blue054_test.go`: `TestBlue054PoolCeiling` (fails with the ceiling check off)
- `pkg/wallet/blue054_test.go`: `TestBlue054OldRequestsRefused` (fails with the format and policy checks off)
- `pkg/credit/fuzz_test.go`, `pkg/poolentry/fuzz_test.go`: `FuzzDecode` (15 s each, clean)
- Not done: a label version for plain addresses (`pay -to`), and counting the head table in the design's cost-to-follow table and G24.3.
