# RED-214: a head proof as of an old pool entry rolls the head table across the history under the pools' lock, from the view token

| Field | Value |
| --- | --- |
| Severity | Low-medium. No fork and no wrong answer. `GET /v1/proof/head?…&at=` (the view token reads it) moves the pool's head table from where it stands to any held pool entry and back, so each request costs time linear in the distance. All of it runs under the credit pools lock, while peers' items for that version wait. A peer's next item pays to move it back. Requests are free and can be repeated |
| Label (triage) | **In-round** (proposed): new in this round, reachable with the view token, and cheap to bound. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-097 (`1b590ed`, D376) |
| Found | Credit-series Round 69 Part B, on `main` @ `d8fb7f7` (#795, S8-17 / D375) |
| Area | `pkg/poolhist/proof.go` (`Pool.Proof` → `moveTo`), `pkg/creditpool/settle.go` (`HeadProof`, under `c.mu`), `pkg/rpc/proof.go` |
| For Black | A local read only |
| Tested | Yes. A throwaway `pkg/engine` test (not committed) |

## What is wrong

`Pool.Proof(serial, at)` calls `p.moveTo(n)` for any held pool entry `n`: the selected tip, any older one, or one on a rival branch. That replays the head table's undos and redos along the path from the current position. The next reader (`Heads()`, which `Head`, `AtHead`, the builder and every new pool entry use) moves it back to the tip. So one request with `at` set to the oldest held pool entry costs two full rolls: one under the request, and one paid by whoever reads next. ORANGE-083 measured that a roll step is mostly `Heads.Set`/`Revert` hashing a Merkle path, so the cost grows with depth × log2(pool size) × credits per pool entry.

## Measured

Example series (4 credits per pool, so a 2-level head tree), pool 0. Pool entries were built on top of a claim, then `Engine.HeadProof` was asked as of the claim's pool entry and then as of the tip, 10 pairs at each depth:

| Depth | One pair (old `at`, then the tip) |
| --- | --- |
| 1,000 | 3.1 ms |
| 5,000 | 14.0 ms |
| 20,000 | 72.8 ms |

These are the smallest Merkle paths. A pool of 2^20 credits hashes a 20-level path per step, about ten times this, and a pool entry that names many credits multiplies it again.

## Suggested fix (Red does not implement)

- Bound `at`: allow it only within a set distance of the selected tip (for example the last 64 pool entries, a node policy setting with a floor and a ceiling). Or allow an older `at` only with the full token.
- Or answer older proofs without moving the shared table: keep the head roots and head changes per pool entry, and build the proof on a copy or with a persistent (path-copying) tree, so a read never moves state other readers depend on.
- In any case, rate-bound `/v1/proof/head` per token, as other walks are.

## Test to keep

At depth 20,000, a proof as of the oldest pool entry either is refused (outside the bound) or costs under 1 ms, and a following `Heads()` costs no roll.

## Resolution

Fixed by [BLUE-097](../fixes/BLUE-097.md) (code `1b590ed`, D376), with Black's C41.2 terms.

- `poolhist.Pool.Proof` leaves the head table at the selected tip before it returns, so the next `Heads()` rolls nothing.
- The view token is served only as of the selected tip or one of the last `credit.proof_window` pool entries of the selected history. This is a node policy setting: floor 1, ceiling 1024, default 64. Anything older, or on a rival history, is refused with 403 `forbidden` before the table moves. The full token is served as of any held pool entry, with no depth stop. A served proof is built exactly as before.
- The "Test to keep" is `TestBlue097ProofWindowAndTheTableBackAtTheTip` (poolhist, depth 20,000: the oldest is refused in under 1 ms with no move, the unbounded proof is byte for byte what the table gave there, and the table stands at the tip after each read) and `TestBlue097TheViewTokenIsServedWithinTheProofWindow` (rpc).
- Not done here: a per-token rate bound on `/v1/proof/head`.
