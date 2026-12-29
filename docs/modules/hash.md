# pkg/hash

## Summary

32-byte hashes, the series' hash number list (1 SHA-256, 2 SHA-512/256, 3
SHA3-256, 4 BLAKE2b-256, 5 BLAKE3; decision D80), the domain tags
of every hashed object (decision D3), and strength, the number of leading
zero bits. Hash functions are values of type `Func`, chosen by a series, so
no other package hard-codes SHA-256.

## API

- `Hash`: `String` (hex), `Short` (8 hex digits), `Compare`, `Less`,
  `Strength`, text marshalling for JSON; `Parse`, `MustParse`.
- `ID` and `Lookup(id) (Func, error)`; `ErrUnknown` for a number this node
  does not implement, which makes a series unreadable here. `IDs()` lists
  the known numbers, `ID.Name` and `ByName` map to and from names.
- `Func(parts ...[]byte) Hash` hashes the concatenation of its parts. A
  `Func` reuses its digests through a pool, which matters when grinding
  (ORANGE-003).
- Grinding (M11, ORANGE-006): `Grinder(id, prefix)` keeps a digest's
  state after a fixed prefix, so each try hashes only the nonce. A
  `Hasher` is anything with `Hash(suffix) Hash` after its prefix, and a
  `NewHasher` makes one per search worker; `GrinderFor(id)` is the
  default maker. [pkg/grind](grind.md) registers others per device.
- Tags: `TagAddress` (`PO-address`), `TagTx` (`PO-tx`), `TagEntry`,
  `TagPool`, `TagBatch`, `TagSeries`, `TagWitness` (`PO-witness-v1`),
  `TagIssuer`, and step 3's `TagCredit`, `TagCreditEntry`, `TagPoolRoot`,
  `TagPoolEntry`, `TagHeadLeaf`, `TagHeadNode`, `TagHeadEmpty` and
  `TagLayer` (D238).

## Extending

To add a hash function, give it the next unused number, a name and a
constructor in the `known` table, with a known-answer test, and document
it in [../cryptography.md](../cryptography.md). Its output must be 32
bytes. Never reuse or renumber.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Func` | Func hashes the concatenation of its arguments. |
| `Grinder` | Grinder hashes a fixed prefix followed by a varying suffix, many times over: the inner loop of building an entry (the prefix is the tag, the parent and the tids, the suffix the nonce) and of grinding a layer (the entry hash, then the nonce). |
| `Hash` | Hash is a 32-byte hash value. |
| `Hasher` | Hasher hashes the prefix it was made with followed by a suffix, as a Grinder does. |
| `ID` | ID is a number from the public number list of hash functions. |
| `NewHasher` | NewHasher makes a Hasher for a prefix. |
