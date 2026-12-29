# BLUE-111: a rival claim's witnesses are verified off the lock again

| Field | Value |
| --- | --- |
| Fixes | RED-233 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `acade76` (Source round 100 Part A, CO-12b, D617) |
| Decisions | D618 |
| Review | Black R100 terms: accept or refuse identical for every transaction at every head (1); nothing changes in the `tx.Check` that credit and pool entries use (2); any "already claimed" read is the head view `CheckAgainst` uses (3); `PreverifyTx` never refuses (4); a refused tid stays off the seen list (5); mutation-check the test. |

## Summary

Red's option 2, the off-lock verify, which keeps every error as it is.

- **`pkg/engine/engine.go` `PreverifyTx`:** for a claim that passes `tx.CheckForm` and that the set does not hold, the owners are the claim's output addresses (`tx.ClaimOwners`), whatever the credit's head says. They were found with `tx.Owners` at the head before, which returns `ErrAlreadyClaimed` for a claim on a claimed credit, so nothing was verified ahead and `TakeTx` verified every witness under `ctMu` and the node's lock before refusing it. A claim's witnesses are stateless (`tx.CheckStateless` checks them before any state rule), so verifying them without the head is what the full check does. Spends still find their owners at the head.
- **`pkg/tx/tx.go`:** `claimOwners` is exported as `ClaimOwners`. No check, order or error changes.

Against Black's terms: nothing refuses earlier and no check moves, so every verdict and every error is the same (1, 6: a rival claim with a bad witness is still refused with `tx.ErrWitness`, so the offence stays and D618 needs no peer-standing change). `tx.Check` and the entry paths are untouched (2). No new state read (3). `PreverifyTx` still only verifies (4). The seen list is untouched (5).

What is left: a peer can still make the node verify a fresh rival claim's witnesses once each, off the locks and on any core, with no offence for a refused but well-signed claim. That is the cost before CO-12b (D107, ORANGE-004), which Red's finding measured as the baseline.

## Tests

- `engine.TestBlue111RivalClaimIsVerifiedOffTheLock` (new): a claim on credit 1 is held, put in a credit entry and a pool entry; a rival claim of 100 outputs with good witnesses costs 100 satisfy calls in `PreverifyTx` and none in `TakeTx`, which refuses it `tx.ErrAlreadyClaimed`. A rival with a bad first witness is checked ahead and still refused `tx.ErrWitness`. With the claim case taken out of `PreverifyTx` it fails ("0 satisfy calls ahead, want 100"), and `TakeTx` verifies the 100 under the lock, as Red measured.
- `engine.TestPreverifyOnlyWhatHandleWouldVerify` and the other preverify tests pass unchanged.
