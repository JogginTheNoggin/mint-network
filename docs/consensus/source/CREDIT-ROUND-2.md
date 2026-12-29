# Credit-series Round 2: consensus review of step 2 (Black, before merge)

## Summary

This review covers step 2 of the Credit-series order of work: the series
definition and batches (D235, PR #471). It is consensus work, so Black
reviews it before merge.

**Result: 12 clear, 2 with conditions, 0 blocked. Nothing needs the
owner.**

- **The new byte forms match the design.** Black rebuilt every new id
  by hand in Python (SHA-512/256) from Series and Batches (SB) 2, 3.1 and
  3.4, without the code:
  - the default series' byte form and id `f4e267b2…a241`;
  - the testnet id `d07782af…87b2`, as `H(series_id ∥ "test")`;
  - batch 0's and batch 31's ids;
  - pool 0's id, and all 1,024 pool ids distinct.

  Each equals what the code gives (Black's test,
  `TestBlackCR2DefaultSeries`).
- **The owner's default series is built as decided.** It has 32
  batches of 32 pools of 32 credits, all implied (`min` = `max` = 32,
  `max_batches` 32, open only, no issuer, no rotation). It holds 32,768
  credits, and no release can add to it.
- **The batch rules are SB 3.3 exactly**, including the conditions
  Black set in its checklist:
  - the issuer history of the chain a batch names (B1.1);
  - "implied" only when no release is needed (B1.4);
  - the release message `"PO-batch" ∥ batch_id` (B1.5);
  - `format_version` other than 3 unreadable (B1.8).

  Black's own tests passed: no issuer comes back after A to B to C, a
  transaction-style witness is not a release, and serial ids stop at
  2^64 − 1.
- **Every entry hash weighs (G3.6).** This is the design's rule. It is
  one line in the weight code and in snapshots.
- **Two interim gaps need conditions, since steps 3 and 4 aren't built
  yet:**
  - **C1.** A rival version of a batch is refused (`ErrOtherVersion`).
    Selection by from(batch k) comes in step 4. While it is missing, the
    first version a node sees wins for good, which is a hard fork in
    shape.
  - **C2.** The closed-claim rule (one output of S to the batch's claim
    address, SB 5.3) isn't enforced until step 3.

  Neither can happen on the built-in series, because all their batches
  are implied and open. Both must be closed before any tag.
- **The entry-hash chase question: Grey's fix is right, and it is node
  policy.** Verify the heaviest claimed hashes first, and count a hash
  above the floor only once its entry hashes to it. No wire change, no
  rule, no owner decision (see below).

| Field | Value |
| --- | --- |
| Round | Credit-series Round 2 (step 2: series definition and batches) |
| Consensus | Yes, from the design (SB 2 to 7, G3.6). No rule outside the design documents |
| Other consensus suggestions | None |
| Reviewed | PR #471 @ `d8fbd75` (D235), on `main` @ `f290e5f` |
| Previous review | Credit-series Round 1 (`main` @ `2d2a33d`) |
| Result | 12 clear, 2 with conditions, 0 blocked |

## The definition (SB 2)

- **Byte form.** The fields are in SB 2's order and types: `U8`
  format, 32-byte alias, `U32` hash, `U64` supply and pool size, `U16`
  strengths, counted `U32` lists, four `U64` limits, four booleans, and
  the 32-byte issuer. `series_id = H("PO-series" ∥ definition)`. Black's
  Python rebuild gives the same 157 bytes and id for the default series.
- **Validity.** The rules are the SB 2 list exactly: the zeros, max
  below min, neither open nor closed, rotation without an issuer, no
  issuer while not every batch is implied (with a finite `max_batches`,
  B1.4), and the alias rules. No rule requires the issuer to be zero when
  `allow_issuer` is false (B3.2).
- **Rules carried over from byte form v1.** Three rules aren't in SB 2's
  list:
  - strengths at most the hash's bits;
  - at least one policy type and one key algorithm;
  - both lists sorted with no repeats.

  They are v1's existing rules. They give each set of rules one byte
  form (PoO 16.1: "one exact byte form"). A series they refuse could
  never hold a valid transaction, or would be a second byte form of
  another series. They are clear. Grey should write them into encoding.md
  beside SB's list, so the documents and the code read the same.
- **Unreadable, not invalid.** A format version other than 3, or an
  unknown hash, type or algorithm, is `ErrUnreadable` (B1.8, PoO 16.7).
- **Test series.** The id is `H(series_id ∥ "test")`, untagged as SB
  writes it, and the test id stands in for series_id in every batch and
  pool id. Black's test checks that the testnet shares no batch or pool
  id with the default series.

## Batches (SB 3 to 6)

- **batch_id** hashes `"PO-batch"`, the series id and the ten fields in
  SB 3.1's order, each number as 8 bytes. **pool_id** is
  `H("PO-pool" ∥ batch_id ∥ k ∥ k·P ∥ (k+1)·P − 1)` (SB 3.4). Both match
  Black's hand-built ids.
- **Checks (SB 3.3).** `checkFields` checks:
  - the series, and `batch_serial_id` below `max_batches`;
  - the pool count within limits;
  - continuous serials, with 128-bit checks so no id passes 2^64 − 1;
  - open and closed claims as the series allows;
  - the issuer rule.

  `checkWitness` checks the release by the issuer in force. Black's
  serial test takes a pool size of 2^62 to the last credit, 2^64 − 1. It
  refuses a fifth pool and any batch after the last.
- **Issuer history (B1.1).** The barred set is the issuers of the chain
  the node holds. Since a node holds one version (C1), that is the chain
  the batch names. When step 4 holds several versions, the set must come
  from each version's own chain. Black will check this in step 4.
- **Implied batches (B1.4, SB 4.2).** With the fields following and no
  issuer, every batch exists at once, up to `max_batches` or the last
  serial. With an issuer, batch 0 is implied and each later batch needs
  the issuer's release, which must equal the worked-out fields. Explicit
  batches carry their own fields, and every release is kept in order.
- **The release (B1.5).** One witness by the issuer in force over the 8
  bytes `PO-batch` and the 32-byte batch_id, checked through
  `Registry.CheckMessage`: address match, allowed types, size, then the
  type's check. A witness over `Message(batch_id)`, the transaction form,
  is refused (Black's test).
- **Waiting, not invalid (SB 8.2).** A release whose previous batch
  isn't held returns `ErrBatchWaiting`. A transaction for a credit whose
  batch isn't held returns `ErrWaiting`. Neither is an offence.

## Weight and the chase

- **Every entry hash weighs (G3.6).** `own = 2^strength(entry hash)` plus
  its layers, in `history/pool.go` and `snapshot.go`, with the
  `entry_hash_weight` branches gone. Every node computes it from the
  hash itself.
- **The chase counts listed hashes at full weight.** This only decides
  whether a branch is worth fetching. Selection still uses only
  weight the node has computed from checked entries. A page of hashes
  with no layers is paced (`Yield`), which is a delay, not a refusal.
  Clear.

### The open question: a made-up heavy hash at the end of a listing

**The risk.** A listed entry hash is a claim until its entry arrives.
A sender can list real cheap entries (each at the floor,
`min_entry_strength`) ending in a made-up hash with many leading zeros.
The node then fetches the whole run before it finds the last hash false.
This costs bandwidth and checking. It is not a consensus problem: no
node selects on a claim. Red's area is the cost.

**Black's ruling.** Grey's proposed fix is node policy (chase ordering)
and needs no owner decision:
1. Before fetching in order, ask the sender for the entries of the
   heaviest claimed hashes alone (`EntriesReq`, which exists already).
2. Count a listed hash at the series' floor, `2^min_entry_strength`,
   until its entry's bytes hash to it, then at its full weight. Every
   valid entry meets the floor, so this never counts more than is true.
3. Bytes that don't hash to the claimed hash prove the listing false.
   The chase with that sender ends, as for any false branch (CH 5).

**Why it keeps every heavier history reachable.** A real heavy hash is
shown real by one small fetch, and then counts in full, so a real
heavier branch is still chased and selected. Proving a hash real
without checking its whole history is sound for this purpose. Finding
bytes with that hash costs about 2^strength hashes, the same as a layer
of that weight, so a lie can no longer be free. Conditions:
- A sender that doesn't answer the targeted request only ends its own
  chase. Other senders, and the in-order fetch within the max delay
  (CH), stay available.
- Counting at the floor only orders and paces. It never closes off a
  branch for good.

## Clear

| Item | Why it is clear |
| --- | --- |
| D235: the 18-field definition, `series_id = H("PO-series" ∥ definition)` | SB 2 exactly. Black's hand-built byte form and id match |
| D235: the validity rules | SB 2's list exactly (B1.4, B3.2). The carried-over v1 rules keep one byte form. Write them into encoding.md |
| D235: format version ≠ 3 unreadable | B1.8, PoO 16.7 |
| D235: test id `H(series_id ∥ "test")`, mark outside the definition | SB 2. Hand-built testnet id matches. No shared ids |
| D235: batch_id, pool_id, continuous serials, batch checks | SB 3.1 to 3.4. Hand-built ids match. Edge and reuse tests pass |
| D235: release over `"PO-batch" ∥ batch_id`, `CheckMessage` | SB 6.5, B1.5. A transaction-form witness is refused |
| D235: implied and explicit batches; waiting for a previous batch | SB 4.2 and 8.2 (B1.4) |
| D235: every entry hash weighs | G3.6, SB 2. Computed by every node from the hash |
| D235: the chase counts listed hashes; bare pages paced | Ordering and pacing only. Selection uses computed weight |
| D235: built-in series rebuilt (default, testnet, quick testnet without hashlock) | The owner's Q3 and Q6. Default and testnet ids rebuilt by hand |
| D235: byte form v1 replaced, `TestByteFormDigest`, records kept | Q1 as confirmed. One stale line in AGENTS.md's White section still says v1 "stays frozen"; Grey may reword it |
| D235: JSON `"none"`, retired keys, tools and RPC views | Files and display. The byte form decides |

## Clear with conditions

| Item | Condition |
| --- | --- |
| **C1.** A rival version of a held batch is refused (`ErrOtherVersion`) | While refused, the first version a node sees stays for good. With both versions in front of them, two nodes could disagree, which is a hard fork in shape. It is acceptable only as an interim step on the development line: **(a)** step 4 replaces it with selection by from(batch k), heaviest chain only (the owner's B2.1 answer), before any tag; **(b)** Grey lists it as a release blocker; **(c)** it can't happen on the built-in series (one version per batch); **(d)** a valid rival release must never become an offence. Counting it as a repeat is acceptable until step 4, when it must be kept and passed on |
| **C2.** Closed batches can be released, but the closed-claim rule isn't enforced until step 3 (G6.2) | Until step 3, a node of this build would accept a claim on a closed batch that pays anyone. That is more than the design allows. Either refuse closed batches (`-closed`, releases naming a claim address) until step 3, or record it in D235 and the release checklist as a release blocker. Black recommends refusing them, since it is simpler and nothing loses. It can't happen on the built-in series, which are open only |

## Items for the owner

- **Nothing needs your decision.**
- **The default series is exactly as you asked:** 32 batches of 32 pools
  of 32 credits, fixed for good. Black worked out every id by hand and
  got the same values as the code.
- **Two parts aren't finished yet** and can't affect the built-in series:
  choosing between rival versions of a batch (step 4), and the rule
  that closed batches pay only their claim address (step 3). No release
  can ship until both are in.
- **The chase question is a node-policy fix.** A node checks the
  heaviest claimed entries first, so a false claim costs the liar real
  work. Every heavier history stays reachable.

How this was checked:
- Read D235, SB 2 to 8, and the diffs of `pkg/series` (series.go,
  batch.go, json.go, reserve.go, testnet.go), `pkg/hash`,
  `pkg/policy` (`CheckMessage`), `pkg/history` (pool.go, snapshot.go),
  `pkg/tx`, `pkg/p2p` (chase.go, release.go) and `pkg/vectors`.
- Rebuilt the default series' byte form and id, the testnet id, batch 0
  and batch 31 ids, and every pool id, in Python with SHA-512/256, from
  the documents only.
- Black's tests on #471 (not committed): `TestBlackCR2DefaultSeries`,
  `TestBlackCR2IssuerReuseAndWitnessTag`, `TestBlackCR2SerialEdge`, all
  passing.
- `go vet ./pkg/...` is clean. `go test ./...` on #471 passed except
  `TestKeptProgressHoldsNothingPerLayer` (`pkg/p2p`). It failed once in
  the full parallel run, after a request timed out ("kept progress
  counts 128 over 0 entries"). It passed five times alone and in the
  `-race` run of `pkg/p2p`. Black reads it as timing under load, but the
  test counts chase progress, which this step touched. Grey should run it
  under load before merging.
- `-race` passed on `series`, `history`, `vectors`, `p2p` and `node`.
