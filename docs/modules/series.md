# pkg/series

## Summary

A series: the published rules every credit in it follows. `Params` is the
human-editable form (also JSON); `New` validates it into a `*Series`. The
definition has 18 fields in format version 3, the Credit-series byte form
that replaced v1 before any release (D235, Black's Q1), and its id is
`series_id = H("PO-series" ∥ definition)`. A test series has the id
`H(series_id ∥ "test")`, with the mark kept outside the definition (G3.7).
The series answers every series-tier question the other packages ask:
which hash, which batch and pool a serial is in, batch and pool ids,
minimum strengths, which policies are allowed, and the issuer in force.

Credits come in **batches** of pools (Credit-series: Series and Batches).
Batch k holds from `min_pools_per_batch` to `max_pools_per_batch` pools of
`pool_size` credits, and at most `max_batches` batches exist. Each
`batch_id` names the series and the batch before it, so the batches form
one chain from batch 0:

- When every batch's fields follow from the definition
  (`FieldsFollow`: equal pool limits, open claims only, no rotation),
  batch k is worked out from the chain alone. With no issuer and a finite
  `max_batches` every batch is **implied** (`AllImplied`): the series is
  fixed and its batches exist as soon as it does. With no issuer, every
  batch must be implied (B1.4).
- With an issuer, batch 0 is implied when the fields follow, and every
  later batch needs the issuer's **release**: the batch with one witness
  over `"PO-batch" ∥ batch_id`, never valid as a transaction witness.
- When the fields do not follow (**explicit** batches), each release
  carries the batch's pool count, next issuer and claim address, and the
  node keeps every release in order.

A series that can gain batches after it is built `Grows`. A credit in a
batch that does not exist here yet waits (`ErrWaiting`), never invalid.

## API

- `Params`, `Encode`, `DecodeParams`, `FieldsFollow`, `AllImplied`,
  `Ceiling` (the most credits, or false when unbounded); `New(params)` and
  `NewWithRegistry(params, reg)`; `NoLimit` (2^64 − 1, written `none` in
  JSON); errors `ErrInvalid`, `ErrUnreadable`.
- `ID`, `Hash`, `PoolSize`, `Supply` (units per credit), `PoolCount`,
  `Credits` (those that exist here), `PoolOf(serial)`, `PoolRange(k)`,
  `PoolID(k)`, `PoolIDIn`, `Credit(serial)`, `CanHold(serial)`,
  `EntriesHaveNonce`, `MinEntryStrength`, `MinLayerStrength`,
  `AllowsPolicyType`, `AllowsKeyAlg`, `MaxWitnessSize` (0 for none; a
  `max_witness_size` of 0 is a real limit no witness meets),
  `CheckWitness`, `CheckWitnesses`, `Address`, `IssuerMessageTID`,
  `CheckIssuer`.
- `CreditID{Pool, Serial}` is the design's `credit_id = pool_id ∥
  credit_serial_id` (G5.3, step 4a, D241); `Credit(serial)` builds it and
  `CheckCredit` refuses a pool that does not hold the serial (`ErrWrongPool`).
- Batches (batch.go):
  - `Batch{Series, Serial, Previous, PoolCount, StartPool, EndPool,
    StartCredit, EndCredit, Issuer, ClaimAddress}` with `ID`, `Encode`,
    `DecodeBatch`, `Open` and `Credits`.
  - `Batches()`, `Batch(k)`, `BatchID(k)`, `BatchOfPool(k)`, `Newest()`,
    `Grows()`, `NeedsRelease(k)`.
  - `Unsigned(k)` and `UnsignedContext` build batch k when the fields
    follow; `NextBatch(pools, issuer, claim)` builds the next explicit
    batch.
  - `ReleaseMessage(batch_id)`; `Release{Batch, Witness}` with `Encode`,
    `DecodeRelease`, JSON and `Serial`; `CheckRelease`,
    `CheckReleaseContext` and `CheckReleaseSigned`.
  - `AddRelease(r)` (a batch already held is answered with no hashing; a
    rival version of a held batch is `ErrOtherVersion` here, and is
    weighed against the held one in `pkg/batchver` and `pkg/seriesver`
    (G4.6), and
    the next batch of an explicit chain whose previous is not the batch
    held is `ErrOtherChain`, never `ErrRelease`, since it may check on
    the other version's chain: RED-152, D236),
    `Releases()`, `NewestRelease()`, `Holds(r)`; `TrustRelease` and
    `ReleaseChecked` seed one batch id the node checked in an earlier
    process (RED-075, D167).
  - `CheckCredit(m)`: `ErrNoSerial` past every batch the series can hold,
    `ErrWaiting` for a batch that does not exist here yet (checked before
    any hashing).
  - Errors `ErrNoBatch`, `ErrRelease`, `ErrBatchWaiting`,
    `ErrOtherVersion`, `ErrOtherChain`, `ErrNoSerial` and `ErrWaiting`.
  - `WitnessChecks()` counts the release witnesses the process checked,
    so a test sees that taking a release costs a constant number
    (RED-154).
- `MaxWitnessSize()` keeps every `max_witness_size` below 2^63 exactly;
  only `NoLimit`, or a limit past `math.MaxInt` that no witness's size
  can reach, means none (RED-155, D236).
- Built-in series: `Reserve()` and `ReserveID`, the built-in default
  series (32 batches of 32 pools of 32 credits, all implied); `Testnet()`,
  `QuickTestnet()`, `TestnetID`; `IsReserve`, `IsTestnet` and
  `IsQuickTestnet` match the full id only (D170, D221).
- JSON (json.go): limits (`max_witness_size`, `max_pools_per_batch`,
  `max_batches`) are written `"none"` for `NoLimit`, and a number is read
  too, since a reader that parses numbers as doubles cannot hold 2^64 − 1.
  `UnmarshalJSON` refuses an unknown key (`ErrUnknownKey`, RED-071, D165).
- Retired keys (retired.go): `RetiredKey` and `RetiredNote` map a JSON key
  a rename retired to its new name (D233, D235: `mints`, `mints_released`,
  `credits_released`, `mint`, `credits`, `supply`, `entry_hash_credit`,
  `entry_hash_weight`, `part_size`, `max_parts`, `variable_hash` and
  others). Series and release JSON holding one is still refused, with the
  old and new names in the error; any other unknown key says "from
  another version" (RED-151, D234).
- `Version(rs)`: the series under one explicit batch chain, from the
  releases of batches 0 to n − 1, each checked as `AddRelease` checks it;
  same series id and policy, its own batch state, so its pool ids,
  `CheckCredit`, credit count and pool id cache follow that chain alone
  (Black's C4, step 4d-2, D260). `ErrOneVersion` for a series whose batch
  fields follow. `NewestID()`: the id of the newest batch a value holds.

## Guarantees

A `*Series` is immutable in its definition and valid: supply and pool size
are above zero, the pool limits are ordered, the hash is known, and every
listed type and algorithm is known to the registry. A series naming an
unknown hash or type, or a format version other than 3, is unreadable, not
invalid: another node may support it.

The id of an implied batch follows from the series and the batch number
alone, so there is one batch k. `CheckRelease` checks the issuer's witness
first, so only the issuer can make a node compute a long chain of batch
ids. That chain costs time, not memory: the id chain keeps at most 65,536
ids and holds its lock for 16,384 hashes at a time (RED-070, D165), and it
stops when its context is done (GUI-028). Series built from the same
params share one id chain (ORANGE-035). It also keeps the ids of up to
16,384 recent batches worked out from a mark, so transactions and entries
spread over pools of many far batches walk from a mark once per batch,
not once each (RED-158, D242). A batch is never refused for being far
out.

A series' batches only grow, and two nodes holding the same series and the
same releases have the same batches. A credit past them waits
(`ErrWaiting`): never invalid.

## Extending

A new series field changes the definition's byte form and so every
series id. Until the first public tag such a change records a decision,
regenerates the vectors and sets the digest in `TestByteFormDigest`; from
the tag the form is frozen (D76's rule, applied to format version 3).

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Batch` | Batch is one batch of a series: the ten fields of SB 3.1. |
| `CreditID` | CreditID is the design's credit_id = pool_id ∥ credit_serial_id (SB 3.4, TE 2.1): the two fields joined, not a hash, so a transaction is locked to one pool and so to one version of its batch (step 4a, D241). |
| `Params` | Params are the settings a series fixes: the 18 fields of SB 2, less the format version, which is always 3, plus the test marker, which sits outside the definition. |
| `Release` | Release is a batch with one witness by the issuer in force over ReleaseMessage(batch_id). |
| `Series` | Series is a validated, readable series with its id and hash function. |
