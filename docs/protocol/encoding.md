# Byte formats (Credit-series byte form, format version 3)

## Summary

This document defines the exact bytes of every object the node hashes or
sends: series definitions, batches and releases, policies and addresses,
witnesses, transactions, entries and layers, and how each id is computed
from them. An independent implementation that follows it must reproduce
the published test vectors in
[`pkg/vectors/testdata/vectors.json`](../../pkg/vectors/testdata/vectors.json)
[`batches.json`](../../pkg/vectors/testdata/batches.json) and
[`entries.json`](../../pkg/vectors/testdata/entries.json). Changing any
form here changes every id in every series, so a change needs a new entry
in [decisions.md](../decisions.md) and regenerated vectors. Every primitive
is listed in [../cryptography.md](../cryptography.md).

The Credit-series design replaces byte form v1 before any release (Black's
Q1, D235). It lands step by step (Grey's order of work in
`docs/proposals/credit-series/grey-to-change.md`): step 2 brings the
series definition, batches, pools and releases below; step 3 brings the
`PO-` tags for addresses, tids and witnesses, credit entries, pool
entries, the head root and leveled layers (D238). Step 4 moved selection
to them. [Entries](#entries-a-record) and [Layers](#plain-layers) are
records of the model from before the Credit series: no node sends,
takes or keeps them (CO-02, D599; CO-12e, D625), and only the test
vectors still read their values. Step 4a makes a transaction
name its credit as `credit_id = pool_id ∥ credit_serial_id` (D241): the
pool id, then the serial, joined and not hashed. Byte form v1 is kept as a record in
[encoding-v1.md](encoding-v1.md), and format version 2 in
[the record at the end of this document](#record-format-version-2-a-variable-supply-series-a-record).

## Stability

- Until the first public tag, a step that changes a form here records a
  decision, regenerates the vectors with `go test ./pkg/vectors -update`
  and sets the digest that `TestByteFormDigest` checks in `pkg/vectors`.
- From the first public tag the form is frozen as v1 was (D76): no form is
  edited, reordered or given a new meaning, a fix is a new format version
  beside this one, and `-update` does not get past the digest test.
- What may change without a new version: limits a node applies before
  decoding (they decide what a node accepts, not what bytes mean), error
  messages, and this document's wording where it does not change a byte.

## Primitives

| Name | Bytes |
| --- | --- |
| `U8`, `U16`, `U32`, `U64` | Unsigned integer, big-endian, fixed width |
| `Bool` | One byte, `0x00` or `0x01`; any other value is refused |
| `Hash` | 32 raw bytes |
| `Bytes` | `U32` length, then that many bytes |
| `List<T>` | `U32` count, then each item |
| `∥` | Concatenation |

`H` is the hash named by the series (1 SHA-256 to 5 BLAKE3, listed in [../cryptography.md](../cryptography.md); all have 32-byte output). `H(a ∥ b ∥ …)` hashes the
concatenation. Tags are ASCII without a terminator. Decoders refuse trailing
bytes and lengths or counts above the documented limits.

## Series definition

```
U8   format version (3)
Raw  alias (32 bytes, zero-padded)
U32  hash number
U64  supply per credit (units)
U64  pool size (P, credits per pool)
U16  minimum layer strength
U16  minimum entry strength
List<U32> allowed policy types
List<U32> allowed key algorithms
U64  max witness size (2^64 − 1 = none)
U64  min pools per batch
U64  max pools per batch (2^64 − 1 = none)
U64  max batches (2^64 − 1 = none)
Bool allow open
Bool allow closed
Bool allow issuer
Bool allow rotation
Hash issuer address (read only when "allow issuer" is 1)
```

- `series_id = H("PO-series" ∥ definition)`. A test series (`"test": true`
  in JSON) has the id `H(series_id ∥ "test")`, with no tag, so it can never
  equal a real series' id; the mark is outside the definition (G3.7).
- A format version other than 3 makes a series unreadable at this node,
  not invalid (B1.8). So does a hash, policy type or key algorithm this
  node does not know.
- Validity rules carried over from v1 and added by the definition: units
  per credit, pool size, min pools per batch and max batches are at least
  1; max pools per batch is at least min pools per batch; at least one of
  allow open and allow closed is set; allow rotation needs allow issuer;
  each minimum strength is at most 256 (the hash's bits); the policy type
  and key algorithm lists are non-empty, sorted and hold no repeats; the
  and the alias is valid UTF-8 with no zero byte, at most 32 bytes,
  written zero-padded.
- The batches' fields **follow** when min and max pools per batch are
  equal, open is allowed, closed is not, and rotation is not. With no
  issuer they must follow and max batches must be a number: every batch is
  then implied (B1.4).
- `max witness size` 0 is a limit no witness meets; none is 2^64 − 1. In
  JSON the three limits are written `"none"` for 2^64 − 1, and a number is
  read too.

## Batches, pools and releases

```
batch fields =
  U64  batch serial (k, from 0)
  Hash previous batch_id (zero for batch 0)
  U64  pool count
  U64  start pool serial
  U64  end pool serial
  U64  start credit serial
  U64  end credit serial
  Hash issuer (the issuer that signs batch k + 1)
  Hash claim address (zero: open claims)

batch    = Hash series_id ∥ batch fields
batch_id = H("PO-batch" ∥ series_id ∥ batch fields)

pool_id(k) = H("PO-pool" ∥ batch_id ∥ U64(k) ∥ U64(k·P) ∥ U64((k+1)·P − 1))

release         = batch ∥ witness
release message = "PO-batch" ∥ batch_id
```

- Pools and credits are numbered across the whole series: batch k's pools
  follow batch k − 1's. Pool k holds credit serials `k·P` to `(k+1)·P − 1`,
  and `pool_id(k)` is the parent of the first entry of pool k.
- An implied batch has the min pool count, the series issuer (or zero),
  and a zero claim address.
- Batch 0 is signed by the series' issuer when it is not implied; batch
  k + 1 by the issuer batch k names. The witness signs the release message
  bytes, whose tag differs from `PO-witness-v1`, so a release is never a
  transaction witness, or the other way round (B1.5).

## Policies and addresses

```
policy  = U32(4) ∥ U32(type) ∥ Bytes(params)
address = H("PO-address" ∥ policy)
```

The type is written as a 4-byte field preceded by its length, 4.

Threshold params (type 1):

```
U16  K
List<{U32 algorithm, Bytes public key}>   1 to 16 keys, no repeats
```

Threshold witness data:

```
List<{U16 key index, Bytes signature}>    exactly K, indices strictly increasing
```

Hashlock params (type 2):

```
U32  hash number            any hash of the hash list, not only the series'
Hash digest                 32 bytes
```

Hashlock witness data: `Bytes(preimage)`, at most 1024 bytes, whose hash is
the digest.

K-of-policies params (type 3):

```
U16  K
List<policy>                1 to 16 policies, no repeats, each in the policy
                            form above, nested at most 4 deep
```

K-of-policies witness data:

```
List<{U16 policy index, Bytes data}>   exactly K, indices strictly increasing
```

Each part's data is the witness data of the policy at its index.

The key algorithms (1 Ed25519 to 11 SLH-DSA-SHA2-256s), their key and
signature forms, and the hash list are in [../cryptography.md](../cryptography.md).
Each public key and signature has its algorithm's exact length, and
threshold data is read against its params, so each signature is read at
its key's exact size (D170). There is no other length limit: `params` and
`data` are bounded by the series' witness ceiling and by the bytes
received.

## Witnesses

```
witness = policy ∥ Bytes(data)
message = "PO-witness-v1" ∥ tid
```

Each signature in the witness data signs `message`. The witness ceiling of a
series limits the size of `witness`.

The issuer witness of a series signs the message for the pseudo-tid
`H("PoON-issuer-v1" ∥ series_id)`.

## Transactions

```
body =
  Hash pool_id                         credit_id = pool_id ∥ serial
  U64  serial
  List<{Hash tid, U32 output index}>   inputs (empty for a claim)
  List<{Hash address, U64 amount}>     outputs

tx = body ∥ List<witness>

tid = H("PO-tx" ∥ body)
```

The pool id must be the id of the pool that holds the serial
(`series.ErrWrongPool`); a node finds the series of a transaction by its
pool. Witnesses are outside the tid. A claim has no inputs, outputs summing to the
supply, and one witness per output proving control of that output's address.
On a closed batch (its claim address is not 0) a claim has exactly one
output, paying the whole supply to the batch's claim address (TE 3,
`tx.ErrClosedClaim`).
A spend has one witness per input, in input order, each proving control of
the address that holds the spent portion.

## Entries (a record)

No node builds, sends or keeps these since CO-12e (D625). The form is
kept because the test vectors' entry 1 and entry 2 hashes are frozen
literals of it (C52.7).

```
entry = Hash parent ∥ U64 nonce ∥ List<tx>
```

Transactions are in canonical order: by serial, then by tid, strictly
increasing.

```
entry hash = H("PoON-entry" ∥ parent ∥ tid₁ ∥ … ∥ tidₙ [∥ U64 nonce])
```

The nonce is part of the hash only when the series' minimum entry strength
is above 0. Otherwise the wire field must be 0.

Every entry hash weighs: an entry's own weight is `2^strength` of its hash
plus its layers' (G3.6), where strength is the hash's leading zero bits.

## Plain layers

No node takes or weighs these: the consensus layer is the leveled layer
below. The grind's search and rate measure, and the test vectors' best
layer on entry 1, use this hash.

```
layer      = Hash entry hash ∥ U64 nonce        (40 bytes)
layer hash = H(entry hash ∥ U64 nonce)
strength   = leading zero bits of the layer hash
weight     = 2^strength
```

A layer whose strength is below the series' minimum layer strength is
invalid.

## Credit entries

```
credit entry =
  Hash  pool_id
  U64   credit_serial_id
  Hash  previous             (the credit's entry before, or its credit_root)
  List<tx>                   (in ascending tid order)
  U64   nonce

credit_root       = H("PO-credit" ∥ pool_id ∥ U64 credit_serial_id)
credit_entry_hash = H("PO-credit-entry" ∥ pool_id ∥ U64 credit_serial_id ∥
                      previous ∥ U32 count ∥ tid₁ ∥ … ∥ tidₙ ∥ U64 nonce)
```

`count` is the number of transactions, a U32 like every list count here
(D238, Black's G31.7). The nonce is always present. A credit entry is
valid (TE 4.1) only if: its pool_id is the pool of its credit, and the
credit is in a batch that exists; every transaction names this credit and
is valid against the credit's state after previous; the tids are strictly
ascending; no transaction spends what another of the same entry creates,
and no two spend the same portion; the first entry (previous is the
credit_root) holds the claim and nothing else, and no later one holds a
claim; and the hash meets the series' minimum entry strength. A later
entry may be empty.

## Pool entries and the head root

```
pool entry =
  Hash  pool_id
  Hash  previous             (the pool entry before, or the pool_root)
  List<Hash credit entry hash>  (ascending credit_serial_id, one per credit)
  Hash  head_root
  U64   nonce

pool_root       = H("PO-pool-root" ∥ pool_id)
pool_entry_hash = H("PO-pool-entry" ∥ pool_id ∥ previous ∥ U32 count ∥
                    hash₁ ∥ … ∥ hashₙ ∥ head_root ∥ U64 nonce)
```

The head tree has one leaf per credit of the pool, in serial order, each
holding the credit's head (its newest credit entry in the pool history,
or its credit_root), padded to 2^d leaves, where d is the smallest whole
number with 2^d ≥ pool_size:

```
leaf  = H("PO-head-leaf" ∥ pool_id ∥ U64 credit_serial_id ∥ head)
empty = H("PO-head-empty" ∥ pool_id)          (every padding leaf)
node  = H("PO-head-node" ∥ left ∥ right)
```

A pool entry is valid (TE 4.2) only if each credit entry it names is of
a credit of its pool and extends that credit's head after previous, at
most one per credit in ascending serial order; its head_root is the root
after those heads are set; and its hash meets the series' minimum entry
strength. An empty pool entry repeats the head root before it. A head
proof is the leaf's d siblings, from the leaf up; it is refused for a
serial outside the pool (padding included) or with any other number of
siblings.

## Leveled layers

```
leveled layer = U8 level ∥ Hash target ∥ U64 nonce      (41 bytes)
layer hash    = H("PO-layer" ∥ U8 level ∥ target ∥ U64 nonce)
```

The level is 0 for a batch_id, 1 a pool entry hash, 2 a credit entry hash
and 3 a tid; any other level is unreadable. The level is inside the hash,
so work for one level never counts at another. Strength and weight are as
for layers, and the series' minimum layer strength applies.

## Test vectors

`go test ./pkg/vectors` recomputes these from the example series
(`poon series example`) and keys whose Ed25519 seeds are
`SHA-256("PoON-test-key:" ∥ label)`:

| Vector | Value |
| --- | --- |
| series_id | `1e2e2c6a748c90b5d426c4d2d91d156aa44d905bea1c2ea4a43e9c3bd3f78ee7` |
| pool 1 id | `dcb7b4bc8b33cc967110d1f123afb6f65a5a995d78406c3bd2e07360ff35cc9a` |
| alice's address | `a359097af1dcfd5f3b7cd54314357825def257f3fd6a5314d9f8625db1357e18` |
| claim of serial 4 to alice | `aca073d08606194d0eefcffdc7ecf5978cc47c1d1cd1d7ac5a453ae3a3952d03` |
| entry 1 (that claim) | `06209328bd2a693c0a1cd45ce35ccbef142b38caefc9d80324294ea7b4df0cc0` |
| best layer on entry 1, nonces 0–3999 | nonce 1138, strength 16 |

`batches.json` holds the multi-batch example (`poon series example
-batches`, the series of SB 9.1, with the three releases `poon series
example -releases` prints; S9-09, D433): its encoding, id and test id,
three batches with their encodings, ids, release messages and releases,
and pool 4's id, and the built-in default
series' encoding, id, batch 0 and 1 ids and pool 0 and 32 ids:

| Vector | Value |
| --- | --- |
| default series id | `f4e267b272073f4d0f277e6760f01b43ac50426b30645b160f4b1898063aa241` |
| its batch 0 id | `0ead680810abc4e4af895df5d50fe81501ff0ece4fc4034321cce0479f5a9097` |
| its pool 0 id | `e3514e15685f1725ad03be2e714ea6347ee6116431a3523e9dd079d38905f623` |

The JSON file also holds the full encodings of the series, alice's policy
and the claim.

`entries.json` holds the step 3 objects over pool 0 of the example series
(4 credits): alice's claim of credit 1 (C1) and her payment of 30 to bob
(C2), carol's claim of credit 2 (D1), pool entries P1 (C1), P2 (C2 and
D1) and the empty P3, with the pool root, credit 1's root, every head
root and a head proof of credit 1 after P2; one leveled layer at each
level; own(m) of C1, C2 and D1, own(p) of P1 to P3 and the weight of that
pool history, with those four layers counted at a floor of 0 (TE 5, step
4b, D245; own(C1) 5, own(P2) 24, the history 32); and a claim on a closed batch of the `batches.json` series, which
pays the whole supply to the claim address X. `head_tree` holds the head
tree's leaves and nodes of pool 0 after P2, which hash up to the head
root after P2, and the empty value, with pool 4 of the multi-batch
example (100 credits padded with 28 empty leaves to 128) and its initial
head root; `witness_message` holds the bytes C1's claim signs,
`"PO-witness-v1" ∥ tid` (S9-11, D434). `TestG26HashesNamed` names, for
every hash in G26.1, the file and key that hold its vector.

| Vector | Value |
| --- | --- |
| credit entry C1 | `811dcea4bf3f6d1f6b02590016971f070c99743e5fd106fda1f2861077947f03` |
| pool entry P2 | `0ced52b5920566f17a331b293d0295fefbf35be8e9da822598c8ae01a0f260c6` |
| head root after P2 | `23c55b0f0994f374ec20dfd7e8f041b7ea43b37a6afd603a2d5acf5846a45d77` |

## Record: format version 2, a variable supply series (a record)

> Superseded before any release by batches in the Credit-series byte
> form, format version 3 (this document, D235). Kept as written, as the
> record of format version 2. It was `encoding-variable.md` until step 9
> folded it in here (S9-17, D482). Its links to `encoding.md` mean the
> forms of byte form v1 ([encoding-v1.md](encoding-v1.md)), and the
> vectors file it names, `pkg/vectors/testdata/variable.json`, was
> removed with D235; the values below are the record.

### Summary

These are the bytes of a variable supply series (PoON section 16.8, decision
D163): its parameters, its part ids and the release of a part. Every form
not listed here is the one in [encoding.md](encoding.md), which stays
frozen (byte form v1, D76). A fixed series is always written in format
version 1, so its bytes and its series_id never change. The vectors are in
`pkg/vectors/testdata/variable.json`.

### Series parameters

```
U8   format version (2)
...  every field of format version 1, in its order, from the hash number
     to the issuer address
U8   supply type (1 = variable; any other value is refused)
U64  part size (M)
U64  largest number of parts (0 = no limit)
```

- `series_id = H("PoON-series" ∥ params)`, as for version 1.
- A variable series must name an issuer. Its part size is at least 1, and
  N and M are whole multiples of the pool size. The serials of its
  largest number of parts fit in 64 bits.
- Version 2 is only ever a variable series. A fixed series under version 2
  is refused, so each series has exactly one byte form.
- A node that does not know version 2 reports the series as unreadable
  (PoON section 16.7).

### Parts

Part 1 holds serials 0 to N − 1. Part k, for k ≥ 2, holds serials
N + (k − 2)·M to N + (k − 1)·M − 1. Pool k holds serials k·P to
(k + 1)·P − 1, and every pool sits inside one part.

```
part_id(1) = H("PoON-part" ∥ series_id ∥ U64(1) ∥ series_id)
part_id(k) = H("PoON-part" ∥ series_id ∥ U64(k) ∥ part_id(k − 1))
```

### Release

```
Hash series_id
U64  part (k ≥ 2)
Hash previous            part_id(k − 1)
Witness                  the issuer's, as in encoding.md
```

- The part's id is computed from the release's own fields:
  `H("PoON-part" ∥ series_id ∥ U64(k) ∥ previous)`. The witness is not
  part of it.
- The witness satisfies the series' issuer address for the message of the
  pseudo-tid `H("PoON-part-v1" ∥ part_id(k))`. That message is
  `"PoON-witness-v1" ∥ pseudo-tid`, as for every witness.
- A release is valid when all three of these hold: its part is within the
  largest number of parts, `previous` is the real `part_id(k − 1)`, and
  its witness checks.

### Transactions

A transaction on a variable series names the credit's part between the
series and the serial (D166). Everything else is as in
[encoding.md](encoding.md):

```
Hash series_id
U64  part                (variable series only; PartOf(serial), from 1)
U64  serial
...                      inputs, outputs and witnesses as in encoding.md
```

- A fixed series' transactions have no part field. Their bytes and tids
  are those of format version 1.
- A reader knows which form it has from the series id: the series is
  followed, so it is known before its transactions are read.
- The part must be the one whose range holds the serial. A transaction
  whose part is not released at the node waits: it is not invalid.

### Test vectors

This table gives the example series of the variable supply document:
N = 50,000, M = 10,000, S = 1 and P = 1,000. Its issuer is the test key
`issuer`, and the hash, types and algorithms are those of
`poon series example`.

| Value | Hex |
| --- | --- |
| series_id | `86314ce1d77609e1b83ea4d342a651051773def0f5598dfcdc656c33dff2daf7` |
| part_id(1) | `e1983895cf59cc332fc0c77e5811388c160581180c480538200575eff2f158ed` |
| part_id(2) | `c576cfc4061560958a67c84cbc3d3e69b605a1dcf808f896f73e122306fb1785` |
| part_id(3) | `52543ff0bb911e8f24e1be69daf1dcc7a85ea4c99dbcbf866b22ce3e625485d1` |
| release message of part 2 | `13a997787bac5d4e64c82c468ab0db9a8b6536bc08347c2bd0c8c3d60cabeb54` |

The JSON file also holds the series' full encoding, the release's encoding
and the issuer witness, and a claim of serial 50,000 (the first credit of part
2) with its body, tid and encoding (D166).
