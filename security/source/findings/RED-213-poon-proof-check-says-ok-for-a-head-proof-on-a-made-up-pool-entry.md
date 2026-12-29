# RED-213: poon proof check says ok for a head proof on a made-up pool entry

| Field | Value |
| --- | --- |
| Severity | Low-medium. No fork; the node itself is not fooled. But `poon proof check` and `rpc.CheckHeadProof`, which S8-17 calls the offline check (and S8-07 plans to hand to light verifiers with a payment), print `"ok": true` for a proof of any head, for any credit, on a pool entry anyone can make in one try. Nothing in the output says that the pool entry's place in a history, its weight and its strength were not checked |
| Label (triage) | **In-round** (proposed): the round's new check accepts a forgery at no cost, and the fix is small (check what can be checked offline, and say what was not). Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-097 (`1b590ed`, D376) |
| Found | Credit-series Round 69 Part B, on `main` @ `d8fb7f7` (#795, S8-17 / D375) |
| Area | `pkg/rpc/proof.go` (`CheckHeadProof`), `pkg/cli/proof.go` (`proofCheck`) |
| For Black | A local check only: it decides nothing the node takes or selects |
| Tested | Yes. A throwaway `pkg/rpc` test (not committed) |

## What is wrong

`CheckHeadProof` checks that the series matches, the serial is in the named pool, the pool entry bytes decode and hash to `PoolEntry`, `e.Pool` is the pool, and the siblings lead from the leaf to `e.HeadRoot`. That proves only that the head is consistent with **that pool entry's** `head_root`. It does not check:

- the pool entry's strength against the series' minimum entry strength (it doesn't even read it);
- that the pool entry is on any history: its `previous`, its credit entries, or any weight above it (from(p)).

Anyone can therefore set any head in a fresh head table, put its root in a pool entry with any `previous` and no credit entries, and get `ok`. RK6.6 and RK13.4 list forged siblings, depth, tag and padding, and those all fail. A forged pool entry wasn't in the list.

## Measured

Example series, pool 1. A fresh head table had the last credit's head set to `deadbeef…` (no such credit entry), and a pool entry was made with `previous = 01…`, no credit entries, `head_root` = that table's root and nonce 0. The proof was built from `Heads.Proof`. `rpc.CheckHeadProof` returned the entry and **no error**: `poon proof check` on that file prints `"ok": true`, with the forged head.

## Suggested fix (Red does not implement)

- Check offline what can be checked: the pool entry's hash strength reaches `s.MinEntryStrength()` (as `poolentry.CheckForm` does).
- Say what was not checked: rename or extend the output, for example `"head_matches_pool_entry": true` plus `"pool_entry_in_history": "not checked"`. Print a line saying the proof binds the head to that pool entry only, and that a verifier must learn separately that the pool entry is selected (from a node it trusts, or from the pool entries and weight above it).
- For S8-07 (proofs a wallet hands on): ship the head proof together with what places the pool entry. That means its pool-entry chain back to an anchor the verifier trusts, with layers, or a settlement read from the verifier's own node. A light verifier must never treat `CheckHeadProof` alone as proof of ownership.

## Test to keep

The forgery above fails `CheckHeadProof` when the series' minimum entry strength is above the pool entry's strength. `poon proof check` on any proof prints that the pool entry's place in a history was not checked.

## Resolution

Fixed by [BLUE-097](../fixes/BLUE-097.md) (code `1b590ed`, D376), with Black's C41.1 terms.

- `rpc.CheckHeadProof` now also runs `poolentry.CheckForm` on the pool entry, the same check a peer's pool entry gets on its own. So a pool entry under the series' minimum entry strength fails with `ErrWeak`.
- `poon proof check` still prints `"ok": true` for a proof that checks, but never on its own. Beside it, it prints `"head_matches_pool_entry": true`, a `"not_checked"` list (the pool entry's place in a history, its weight, and whether it is selected) and a `"note"` that the proof binds the head to that pool entry only. `docs/modules/poon.md` and `rpc.md` say the same.
- The "Test to keep" is `TestBlue097AForgedPoolEntryUnderTheMinimumStrengthFails` (rpc) and `TestBlue097ProofCheckNamesWhatItDidNotCheck` (cli).
- Not done here: S8-07 must ship what places the pool entry with a proof handed on, as suggested.
