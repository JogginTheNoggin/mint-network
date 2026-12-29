# pkg/vectors and pkg/testutil

## Summary

`pkg/testutil` gives tests and the demo deterministic keys, the example
series and short builders for signed claims and spends. `pkg/vectors`
computes the published test vectors from them and a golden test keeps them
fixed, so any change to a byte form or hash fails loudly.

## testutil

- `ExampleParams` / `ExampleSeries`: 8 credits, supply 100, pool size 4,
  SHA-256, threshold policy, Ed25519, no minimum strengths.
- `NewKey(label)`: Ed25519 seed `SHA-256("PoON-test-key:" + label)`. These
  keys are public by construction; never use them for real value.
- `NewKeys(s)` with `Get`, `Addr`, `Claim(serial, outs...)`,
  `Spend(serial, ins, outs...)`, `Out(tx, index, owner)`, `Pay`; `P(to,
  amount)`.

## vectors

`go test ./pkg/vectors` compares `Compute()` with
`testdata/vectors.json`. After an intended change, record a decision and run
`go test ./pkg/vectors -update`. The values are listed in
[../protocol/encoding.md](../protocol/encoding.md#test-vectors).
Since CO-12e (D625) `entry_1_hash` and `entry_2_hash`, the pool-wide
entry form no path builds any more, are frozen literals, so the file and
`TestByteFormDigest` stay byte for byte; the layer values are still
computed by `layer.Grind` over the frozen `entry_1_hash` (Black's C52.7).

The Credit-series vectors are in two more files, kept apart from
`vectors.json`: `testdata/batches.json` (the definition and batch chain,
D235), computed by `ComputeBatches` and checked by `TestGoldenBatches`, and
`testdata/entries.json` (credit entries, pool entries, the head root and
leveled layers, D238), computed by `ComputeEntries` and checked by
`TestGoldenEntries`. The variable supply vectors (`variable.json`, format
version 2) were removed with D235.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

`pkg/vectors`:

| Type | What it is |
| --- | --- |
| `BatchVector` | BatchVector is one batch: its byte form, its id, the bytes its release signs and the release's byte form. |
| `Batches` | Batches are the vectors of the Credit-series definition and batch chain (SB 2 to 6, D235), in testdata/batches.json: the multi-batch example (testutil.MultiBatchParams, the series of SB 9.1) with its three batches of SB 9.2 (batch 2 rotates to issuer B), and the default series with its implied batch 0. |
| `Entries` | Entries are the vectors of credit entries, pool entries, the head root and leveled layers (TE 2.6 to 2.8, the head root addendum; step 3, D238), in testdata/entries.json, over pool 0 of the example series (4 credits of 100): Alice claims credit 1 (C1), then pays Bob 30 and keeps 70 (C2), and Carol claims credit 2 (D1). |
| `EntryVector` | EntryVector is one entry: its byte form and its hash. |
| `LeveledVector` | LeveledVector is one leveled layer: its byte form and its hash. |
| `Vectors` | Vectors are the values every implementation must reproduce. |

`pkg/testutil`:

| Type | What it is |
| --- | --- |
| `In` | In names an input and the label of the key that owns it. |
| `Key` | Key is a labelled single-key owner: its signer, policy and address. |
| `Keys` | Keys holds labelled keys, creating each on first use. |
| `MultiBatchStep` | MultiBatchStep is one batch of SB 9.2: its pool count, the issuer it names (the issuer in force after it) and its claim address (zero for open claims). |
| `Pay` | Pay is one output written with a key label. |
