# Credit-series only Round 100: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black, on `main` at
`acade76` (#1104, D617: CO-12b, the credit path takes every transaction).
For White the change has two parts: `creditpending.log` now keeps every
pending transaction, in the same record form, and the `POST /v1/tx` reply
loses `credit_only`. White also read Blue's fix for RED-233 (#1106).

| Item | Verdict |
|---|---|
| `creditpending.log` keeps every pending transaction (same record form, same compaction) | **compatible**: a new transaction goes to it and not to the pool's log; it is held again after a restart |
| Data directory from the build before (`e3da114`) holding a pending transaction in a pool's log | **compatible**: the new build replays it (`engine.HandleTx`, kept until CO-12c) and holds it; the node starts, doctor shows nothing new |
| `/v1/tx` reply without `credit_only` | **compatible**: no caller reads it (CLI, wallet, GUI static and e2e, Website) |
| Wire, hello, `node.json`, other stored files | **no change** |
| RED-233 fix (Blue, #1106 at `cb33a50`, BLUE-111, D618) | **compatible**: no stored file, wire, RPC or CLI output changes |

**Nothing blocks the round.** No new finding.

## Checks run at `acade76`

- `go vet` on `pkg/node`, `pkg/engine`, `pkg/rpc`; `go test ./pkg/node
  ./pkg/rpc`. All pass.
- Live upgrade:
  - Built `poon` at `e3da114` (the build before) and at `acade76`.
  - With the old build: `poon init -testnet -quick`, `poon keygen`, `poon
    node`, then `poon claim -serial 0` gives a pending claim, written to
    the pool's log (`pools/<series>/0.log`). `creditpending.log` holds
    only its header.
  - Stopped it and started the new build on the same directory. The node
    starts, replays the pool's log (one record), and
    `GET /v1/credit/pool/pending` shows credit 0's claim.
  - With the new build, `poon claim -serial 1`: the reply is `series,
    pool, tid, forward`, with no `credit_only`. The pool's log stays at 279
    bytes, and `creditpending.log` grows.
  - Restarted the new build: both claims (credits 0 and 1) are pending.
    `poon doctor` shows only the usual no-peers warning.
- `git grep -i 'credit_only|CreditOnly'` in `pkg`, `cmd`, `gui` (non-test)
  and the Website repository: only the comment in `pkg/rpc/rpc.go` that
  says it is gone.

## What White checked

### `creditpending.log`

The record form is unchanged, so the meaning changes without a format
bump: before, the file held only the transactions the pool-wide pending
pool refused; now it holds every one. A reader of either build reads the
same records. Compaction (`CompactCreditPendingMin`, rewrite at twice the
live count) bounds its growth, now that every pending transaction goes
there. Under D596 no older-build reader is owed. The file's form freezes
at the first tag with its current header.

### Old pool logs

A transaction an older build wrote to a pool's log is still read back on
start through `engine.HandleTx`. D617 keeps that path only until CO-12c,
and CO-12d stops reading old pool logs. After that, such a transaction is
not read back, which is allowed under D596 with no conversion. White reads
the CO-12d change for the message the node gives (RED-217: start, say what
is ignored, never stop).

## RED-233 fix (Blue, #1106)

Read at `cb33a50`. `engine.PreverifyTx` takes a claim's owners from its
outputs (`tx.ClaimOwners`, newly exported, no other change in `pkg/tx`),
so a rival claim's witnesses are verified off the lock. No refusal, error,
stored record, message or reply changes, so nothing older or later reads
it differently. `go vet ./pkg/engine ./pkg/tx`; `go test ./pkg/engine
-run 'Blue111|CO12b|Preverify'`, `./pkg/tx`, `./pkg/vectors`. All pass.

## Freeze list

No change. `creditpending.log` (every pending transaction) was already on
the list.

## Handed to

Grey (R101 A: #1106 may merge).
