# Credit-series Round 71: compatibility review (White, Part D)

## Summary

Grey called White into Part D, overlapping Part C, on `main` at
`d7ed13d`. What matters for compatibility:

- **RED-215, D391 and D392 (#811, triaged in #810):** credit proof
  format 1 gains an optional `since`. A proof made with `since` carries
  only the credit chain after a credit entry the receiver already trusts,
  and it checks only against a full proof the receiver kept. `poon proof
  check -wallet` joins the two into a full proof and keeps that. `GET
  /v1/credit/chain` gains `from`, `limit`, `length` and `more`.
  `poon proof check` takes `-max-mib`.
- **D388 to D390 (#814):** `-credit-path` now defaults to true on
  `poon pay` and on the wallet commands. `-credit-path=false` keeps the
  pool-wide ledger until S8-19. A payment of portions that only the
  credit path holds is taken there alone (`credit_only`). `poon address`
  gains `-credit-path` and `-from`.
- **BLUE-098:** not pushed at review time (Red's #816 is open). White
  appends a note to this file and PR if Blue's fix touches a file, wire
  or stored form.

| Item | Verdict |
|---|---|
| `since` in credit proof format 1 | **compatible**, as White suggested in R70: `omitempty`, so a full proof has the same bytes as before and R70 checkers still read it |
| A `since` proof read by an R70 build | refused with `unknown field "since"`. That build was never tagged, so it doesn't matter. From the tag on, every checker reads both |
| Credit chain read pages | **compatible**: the fields are only added. An older node returns the whole chain with no `more`, which a newer client reads as the last page, and that is true |
| `-credit-path` default | **compatible**: a CLI default only. No file, wire or stored form changes. A newer CLI against a node from before R68 gets a bare 404 on the credit reads (the W-62 note) |
| `credit_only` payments | **compatible**: in memory and on the credit path (types 15 and 16) only. The pool-wide pending log is not written, so there is no new stored form |
| Wallet file, payment file | **no change** in form |
| Wire and stored node formats | **no change** |

**Nothing blocks the round, and there is no new finding.** RED-215's
format question is settled as White preferred.

Checks run at `d7ed13d`:

- `go vet ./pkg/rpc ./pkg/cli ./pkg/creditchain ./pkg/creditpool ./pkg/engine ./pkg/node`
- `go test ./pkg/creditchain ./pkg/creditpool`
- `go test ./pkg/rpc -run 'Red215|S807|S814|Proof'`
- `go test ./pkg/cli -run 'Red215|S807|S814|Proof|Wallet|Pay'`
- `go test ./pkg/engine -run 'S804|S814'`

All of them pass.

## What White checked

- **`since` keeps format 1 readable both ways.** `CreditProof.Since` is a
  pointer with `omitempty`, so a proof from the credit root writes the
  same keys as in R70. `DecodeProof` still peeks the kind and format,
  then decodes strictly. `CheckCreditProof` refuses a `since` proof on its
  own (`ErrProofSince`), so a checker never takes a trimmed proof as if
  it started at the root. `CheckCreditProofKept` needs a full kept proof
  of the same credit that holds `since`. A kept proof that is itself
  trimmed is refused, which is why `-wallet` always keeps the joined, full
  proof.
- **What a receiver stores still grows.** The proof handed on is
  bounded, but the full proof a receiver keeps beside its wallet grows
  with the credit, and `-max-mib` caps what `poon proof check` will load
  (up to `maxProofMiB`). The kept proof is a local file that only the
  wallet's own release reads. A later release can keep a smaller form,
  for example the holdings at a credit entry, while still reading the old
  full ones, so this needs no decision before the tag. It is noted for
  Grey's backlog.
- **The credit chain read.** `from` and `limit` are optional query
  parameters, with a default page of 256 and a maximum of 4,096.
  `length` and `more` are new reply fields. The client decodes replies
  leniently, so mixed versions read each other's replies.
- **`-credit-path` by default.** The flag default changes and nothing
  else does. The GUI parity list now says the GUI reads the credit path
  and that turning it off is terminal-only. The credit reads it uses
  (`/v1/credit/...`, S8-10) have existed since R68.
- **`credit_only`.** A payment that only the credit path can take gets an
  event, and it is not written to the pool-wide pending log
  (`durable` is a no-op). So it adds no stored record, and an older binary
  reading the log finds nothing new. After a restart it is gone from
  memory, as any credit-path pending item is (C7: it can be fetched or
  resent). Whether that is acceptable is a question for Red and Black,
  not a format question.

## Still open

W-62 to W-66 are still backlog.

## For the freeze list

- Credit proof format 1 now includes the optional `since`. A trimmed
  proof checks only against a full kept proof that holds `since`.
- `GET /v1/credit/chain` takes `from` and `limit`, and replies with
  `length` and `more`. This is a local JSON form.

## Handed to

- Grey: no finding. Backlog idea: a smaller kept-proof form (holdings at
  a credit entry) once full kept proofs get large. It is local and needs
  no tag decision.
- Black: no wire or stored change.
- The coordinator: White will add a BLUE-098 note here if Blue's fix
  touches a form.
