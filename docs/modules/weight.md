# pkg/weight

## Summary

Weight as immutable arbitrary-precision integers (decision D10).
A layer of strength s adds 2^s; a history's weight is the sum of the weight
on it. Weights never go negative and are compared exactly.

## API

`OfStrength(strength)`, `Zero`, `Add`, `Sub` (panics if the result would be
negative, which would be a bug), `Cmp`, `Greater`, `IsZero`, `Uint64`,
`Bytes`/`FromBytes` (minimal big-endian, refusing leading zeros), text
marshalling as a decimal string.

## Guarantees

Values are never mutated after creation, so they can be shared freely
between the history, the engine and callers.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Sum` | Sum adds up weights in one value that grows in place, so adding n weights allocates once instead of n times (ORANGE-008). |
| `Weight` | Weight is a non-negative amount of weight. |
