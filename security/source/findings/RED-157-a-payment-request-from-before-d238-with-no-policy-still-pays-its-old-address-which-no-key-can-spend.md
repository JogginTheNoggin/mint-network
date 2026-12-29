# RED-157: A payment request from before D238 with no policy still pays its old address, which no key can spend

| Field | Value |
| --- | --- |
| Severity | Low (pre-release: only testnet and quick testnet units exist today, but the same thing would burn real units at any later label change) |
| Status | fixed |
| Found | Credit-series Round 3 Part B, on `main` @ `47add8c` (D238) |
| Area | `pkg/wallet/request.go` (`Request`, `Request.Check`) |
| Fixed by | `claude/project-thread-ggo8dt` @ dd1d5ef (BLUE-054) |
| For Black | Not a rule. |

## What is wrong

D238 changes every address from `H("PoON-address" ∥ policy)` to `H("PO-address" ∥ policy)`. The built-in series keep their ids, because they have no issuer. A payment request file has no kind or format and names only the series id and an address. The policy is optional.

`Request.Check` catches an old request that carries its policy: `s.Address(p) != r.Address` fails, so the request is refused. A request with no policy passes, because only the series and the amount are checked. `PayRequest` then pays the old address. No policy hashes to it under `PO-address`, so the units are burned.

Old addresses saved elsewhere work the same way. A plain `poon wallet pay -to <address>` with an address copied from before D238 cannot be told apart from a new one.

## How I checked it

Code read of `Request.Check` and `PayRequestWith`. The address change is in D238 and the `TagAddress` value in `pkg/hash`. I did not pay a testnet address.

## Suggested fix (Blue's call)

- Give request files a kind and format, as payment files have (W-23, D195). Make D238's format the first one this release reads, so a request with neither is refused: "made before the address change (D238); ask for a new request".
- Make the policy required in a request, or require that the payer's wallet has seen the address under the new label. Without a policy, nothing can show that an address belongs to anyone.
- For later label changes (G2.4, Q4): keep a record of which label version an address string was made under, if the owner wants addresses typed by people to be checkable.

## Not tested

The GUI's request form (GUI team).

## Resolution

Fixed by BLUE-054 (D239): request files carry `kind` (`poon-request`) and `format` (1). `Request.Check` refuses a file with no format (`ErrOldRequest`: made before the address change, ask for a new request), a later or negative format, another kind, and a request with no policy. A plain `poon wallet pay -to ADDRESS` with an old address still cannot be told apart from a new one; a label version in address strings is left to the owner (G2.4, Q4).
