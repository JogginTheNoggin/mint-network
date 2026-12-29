# BLUE-097: head proofs check what they can offline and the view token's are bounded

| Field | Value |
| --- | --- |
| Fixes | RED-213, RED-214 |
| Branch | `claude/project-thread-h0luti` (PR against `main`) |
| Base | `main` @ `d8fb7f7` (Credit series round 69 Part A) |
| Code | `1b590ed` |
| Decisions | D376 |
| Review | No wire, byte-form or consensus change; no depth limit on what is taken. One new node.json setting, `credit.proof_window` (omitempty), so White is called. Black C41.1 and C41.2: early read at `1b590ed4` meets both. |

## Summary

- **RED-213:** `rpc.CheckHeadProof` runs `poolentry.CheckForm` (a peer pool entry's own checks, including strength against `MinEntryStrength`). `poon proof check` prints `head_matches_pool_entry`, `not_checked` (place in a history, weight, whether selected) and a `note` beside `ok`.
- **RED-214:** `poolhist.Pool.Proof(serial, at, window)` defers `moveTo(tip)`, and with `window >= 0` serves only the tip or the last `window` pool entries of the selected history (`ErrProofTooOld` before anything moves). The window is `credit.proof_window` (floor 1, ceiling 1024, default 64) through `creditpool.Config.ProofWindow`. The full token passes `anyHeld` (marked in the request context by `ServeHTTP`) and is served as of any held pool entry; the view token past the window gets 403 `forbidden`.

## Paths (Black C41)

- C41.1 (a) the same rule as a peer's pool entry (`CheckForm`); (b) the output names what was not checked, in `poon.md` and `rpc.md` too; (c) tests below, S817 forgery tests unchanged.
- C41.2 (a) the table stands at the tip on every return path (defer); (b) the bound is the view token's only, a policy setting with floor and ceiling, refused with a clear error; the full token has no depth stop; (c) a served proof is built as before; (d) tests below at depth 20,000.

## Tests

- `TestBlue097AForgedPoolEntryUnderTheMinimumStrengthFails` (rpc)
- `TestBlue097ProofCheckNamesWhatItDidNotCheck` (cli)
- `TestBlue097ProofWindowAndTheTableBackAtTheTip` (poolhist, depth 20,000)
- `TestBlue097TheViewTokenIsServedWithinTheProofWindow` (rpc)
- `TestS817*` pass unchanged.

Each of these mutations makes a test fail: no `CheckForm`; no move back to the tip; no window; the window off by one; the view token treated as full; the full token treated as view; the policy setting not wired; `anyHeld` ignored; the CLI not naming what it did not check.

## Not done here

- A per-token rate bound on `/v1/proof/head` (optional in C41).
- S8-07: ship what places the pool entry with a proof handed on.
