# pkg/tx

## Summary

Transactions: transfers within one credit that spend whole portions and create
new ones of the same total. The tid is `H("PO-tx" ∥ body)`; witnesses sit
outside it. Validity is split into stateless checks (anything that needs
only the series) and checks against a `View` of pool state, so the cheap
checks can run before any state lookup.

## API

- `Tx{Credit, Inputs, Outputs, Witnesses}`, `Input{TID, Index}`,
  `Output{Address, Amount}`; `Body`, `TID`, `Encode`, `EncodeTo`, `Decode`,
  `DecodeFrom`, `OutputSum`, `IsClaim`. The body names the credit as
  `credit_id = pool_id ∥ credit_serial_id` (step 4a, D241), for every
  kind of series.
- `CheckCredit(s, m)`: the credit's serial against the series
  (`ErrSerialRange` when no batch can ever hold it, `ErrWaiting` when its
  batch does not exist at this node yet: it waits and is never invalid,
  SB 8.2).
- `Portion{Serial, Address, Amount}` and `View` (`Unspent`, `Claimed`).
- `CheckStateless(s, t, tid)`: pool (the transaction's `credit_id = pool_id ∥
  serial` must name the pool that holds the serial, D241), serial in range, at least one output,
  no zero amounts, no repeated output address, no overflow, no repeated
  input; a claim must output exactly the supply with one valid witness per
  output; a spend must have one witness per input.
- On a closed batch a claim has exactly one output, paying the supply to the
  batch's claim address (`ErrClosedClaim`, TE 3, D238).
- `CheckAgainst(s, t, tid, view)`: a claim needs an unclaimed credit; a spend
  needs a claimed credit, every input unspent and of the same credit, inputs
  equal to outputs, and each witness valid for the spent portion's address.
- `Check` runs both. Errors are sentinels (`ErrConservation`,
  `ErrMissingInput` and so on) for `errors.Is`.

## Guarantees

Witnesses are verified last, after every cheaper rule.

## Tests

`tx_test.go` covers every error path and the round trip of the encoding.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Input` | Input names a portion: the tid of the transaction that created it and its position among that transaction's outputs. |
| `Output` | Output is an address and an amount. |
| `Portion` | Portion is an unspent output as a history state holds it. |
| `Tx` | Tx is a transaction. |
| `View` | View is the state a transaction is checked against: the claims made and the portions left unspent in the history that ends at some entry. |
