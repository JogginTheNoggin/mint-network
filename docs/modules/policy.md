# pkg/policy

## Summary

Scopes: the rules that control an address. A policy is a type number
and params; its address is `H("PO-address" ∥ encode(policy))`. A witness is
the policy plus the data that satisfies it, signing `"PO-witness-v1" ∥ tid`
(decision D9). The package has a registry of policy types and key
algorithms. It ships three types: threshold (K of up to 16 keys, decision
D7), hashlock and k-of-policies (decision D82), and nine key algorithms:
Ed25519, ECDSA over P-256, P-384, P-521 and secp256k1, BIP-340 Schnorr,
and ML-DSA-44, -65 and -87 (decision D81). Every one is listed, with
sizes, in [../cryptography.md](../cryptography.md).

## API

- `Policy{Type, Params}`, `Encode`, `DecodePolicy`, `Address(h, p)`.
- `Witness{Policy, Data}`, `Encode`, `Size`, `DecodeWitness`;
  `Message(tid)`.
- `Rules`: what a series allows (implemented by `*series.Series`).
- `Registry` and `Default`; `Registry.Check(h, rules, w, address, tid)`
  checks in cheap-first order: size, address match, type allowed and known,
  algorithms allowed, then signatures.
- `Registry.CheckPolicy(rules, p)`: the same allowed checks on a policy
  alone, at every depth. `Types`, `Algs`, `TypeByName`, `AlgByName`.
- `Registry.CheckSpendable(rules, p)`, which `CheckPolicy` also runs:
  refuses (`ErrUnspendable`) a policy whose largest witness is over the
  series' `max_witness`, so every set of signers it allows can spend
  (worst case, D170). With no ceiling every policy passes. Under the
  default series' 128 KiB, 16-of-16 ML-DSA-87 and SLH-DSA-SHA2-128s fit,
  and SLH-DSA-SHA2-256s up to 4. It is checked where an address is made or
  paid, never when a witness is checked (RED-077, RED-079, D169, D170).
- `MaxK(alg, ceiling)`: the largest k of a k-of-k policy of one algorithm
  under a ceiling, params included. `poon crypto` prints it as
  `max_signatures_per_witness`.
- No network-wide size limit (D170): `DecodeWitness` needs no series and
  is bounded only by the bytes received; threshold data is read against
  its params, each signature at its key's exact size; the series' ceiling
  is checked first in `Check`.
- Threshold: `ThresholdParams`, `ThresholdData`, `SignThreshold`, and the
  shortcuts `SingleKey` and `SingleKeyWitness`.
- Keys: `Signer`, `NewSigner(alg, seed)` for any algorithm from a 32-byte
  seed, `NewRawSigner(alg, raw)` for a private key made elsewhere in the
  algorithm's own raw form (an Ed25519 seed, or seed and public key; an
  ECDSA or secp256k1 scalar; an ML-DSA seed; an SLH-DSA private key;
  D193), and `Ed25519Signer`.
- Hashlock: `NewHashlock(hash, preimage)`, `HashlockParams`,
  `HashlockData`.
- K-of-policies: `AllOf`, `AnyOf`, `KOfPoliciesParams`, `KOfPoliciesData`
  with `Part`s. `Composite` is the interface of a type made of policies;
  `Check` applies the series' rules to every policy inside one.

## Guarantees

- A valid witness has exactly one form: exactly K signatures in strictly
  increasing key order.
- Signature checks run only after every cheap check passes.
- `CheckCached` with a `Verified` list (each series keeps
  one, 16384 keys) skip the satisfaction function for a witness that
  already passed for the same policy, data and tid. Only passes are
  remembered, and the size, address and allowed checks run every time
  (ORANGE-002, D105).
- Every algorithm refuses the second encoding of a valid signature.
- A k-of-policies witness checks each listed policy at most once, and
  nesting is at most `MaxPolicyDepth` (4).
- `testdata/known.json` pins key derivation for every algorithm and the
  addresses of example policies under every hash.

## Extending

A new policy type or key algorithm implements the `Type` or `KeyAlg`
interface and registers under a new number in `Default`. A key algorithm
also gets a case in `NewSigner`. Declare its cost bound (how many
signature checks at most). Series opt in by listing the number.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `AlgID` | AlgID is a number from the public number list of key algorithms. |
| `Composite` | Composite is a policy type made of other policies. |
| `Ed25519Signer` | Ed25519Signer signs with an Ed25519 private key. |
| `HashlockParams` | HashlockParams are the params of a hashlock: the hash function, by its number in the hash list, and the digest a preimage must hash to. |
| `KOfPoliciesData` | KOfPoliciesData is the witness data of a k-of-policies policy: exactly K parts, with strictly increasing indices, each the witness data for the policy at its index. |
| `KOfPoliciesParams` | KOfPoliciesParams are the params of a k-of-policies policy. |
| `Key` | Key is one (algorithm, public key) pair inside a policy. |
| `KeyAlg` | KeyAlg is one entry of the key algorithm list. |
| `Part` | Part is one satisfied policy in k-of-policies witness data. |
| `Policy` | Policy is the rule an address commits to. |
| `Registry` | Registry holds the policy types and key algorithms this implementation knows. |
| `Rules` | Rules is what a series allows. |
| `Sig` | Sig is one signature in threshold witness data, tied to the index of the key that made it. |
| `Signer` | Signer can sign witness messages for one key. |
| `ThresholdData` | ThresholdData is the witness data of the threshold type: exactly K signatures, with strictly increasing key indices. |
| `ThresholdParams` | ThresholdParams are the params of the threshold type: K signatures from the listed Keys. |
| `Type` | Type is one entry of the policy type list. |
| `TypeID` | TypeID is a number from the public number list of policy types. |
| `Verified` | Verified remembers witnesses whose policy type's satisfaction function has passed, so a node that checks the same transaction again (pending, then in an entry, then in a rival entry or after a switch) does not verify its signatures again. |
| `Witness` | Witness is the proof that a portion may be spent, or, on a claim, that an output's address accepts the claim. |
