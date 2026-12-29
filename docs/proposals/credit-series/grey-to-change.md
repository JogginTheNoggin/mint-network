# Credit series: what the code must change (Grey's checklist)

**Status:** first full pass, 2026-11-17. Base: `main` at `1c0ff7c`.
The owner decided Q3, Q4 and Q6 the same day (section 0).
**Used by:** Red, Blue, Orange and Black, who build their own
checklists from this one. Nothing here is built yet. Implementation
starts only after every team has finished its checklists.

## Summary

The Credit-series design replaces the protocol's core objects, so almost
every package changes. In short:

- **A mint series becomes a credit series.** A series is defined once.
  It then grows as a chain of batches. Each batch holds pools, and each
  pool holds credits.
- **Fixed and variable supply become settings.** Parts and releases are
  replaced by batches.
- **The single entry splits in two.** Each credit has its own chain of
  credit entries. Each pool has one chain of pool entries, and every
  pool entry commits to the credits' heads through a head root.
- **Layers sit at four levels with one format:** batch, pool entry,
  credit entry and transaction. The old layer "credit" is now weight.
- **"Ledger" becomes "history".** Batches now travel over the network.
  The four-field mint policy section becomes a five-field scope.

Every byte form and every id changes: series ids, transaction ids,
entries, layers, the wire header and the store. The design itself says
this must land before any public network freezes its bytes.

Each item below has an id (G*n.m*) so other teams can cite it. Each
names what changes, where it lives today, and the design section that
asks for it. **[Q]** marks an item that needs a decision before it can
be built; section 0 collects those questions. Items in section 31 are
gaps or contradictions in the design documents, for Black to check.

Sources are the documents in the knowledge folder:

- **SB:** Series and Batches
- **TE:** Transactions and Entries
- **PP:** Pools and Portions
- **PoO:** Proof of Ownership
- **CH:** Chasing Heavier Histories
- **HD:** History Data
- **NP:** Node Policy
- **NA:** Node Actions
- **FW:** Forwarding
- **AR:** Address Registries
- **PC:** Peer Categories and Ranking
- **PD:** Peer Discovery and Management
- **PT:** Peer Tracking and Telemetry
- **AE:** the Credit Entries, Pool Entries and Layers addendum
- **AH:** the Head Root addendum
- **RT:** the Rename Tracker
- **MAP:** the Major Change Map

---

## 0. Decisions needed before building

Black should confirm or block each one, and pass the owner the ones
that need the owner. Until then, each one below has a proposed answer.

| Id | Question | Proposed answer |
| --- | --- | --- |
| Q1 | Replace byte form v1, or keep it beside the new one (D76: "a new form is a new version beside it")? | Replace. No public network exists, and AE and AH say the change must land before bytes freeze. Keeping v1 would double every code path. |
| Q2 | Migrate existing data folders, node.json files and wallets? | No migration, as for the poo→poon rename. Old folders and series are refused with a clear message, and the user re-runs `init`. |
| Q3 | The default series in the new format: the batch values (max_batches, pools per batch, issuer settings) and an alias. | **Decided (owner, 2026-11-17):** 32 batches of 32 pools of 32 credits, so the same 32,768 credits of 10^14 units. min_pools_per_batch = max_pools_per_batch = 32 and max_batches = 32. Every batch is implied: allow_open only, no issuer, no rotation. Everything else stays as today: threshold only, the same five algorithms, 128 KiB. |
| Q4 | Rename the non-consensus tags too (`PoON-key-v1`, `PoON-verified-v1`, `PoON-wallet-`, `PoON-log`, `PoON-known-preimage`)? RT lists only consensus tags. | **Decided (owner, 2026-11-17):** rename them all to `PO-`, including the key-derivation tag, so every key made from a seed changes. |
| Q5 | The tool and brand name: PoO documents still name the tool `poon`. | Keep the `poon` binary and `.poon` folders. Keep the network, product and default series names out of code (existing rule). |
| Q6 | Hashlock: PoO 6.2 and the lockbox swaps (PoO 20.4) still use a secret, but the owner said swaps and hashlocks are dropped. | **Decided (owner, 2026-11-17):** no hashlock. Remove the type from the code (G6.7), including from the quick testnet. Lockbox swaps are not built. |
| Q7 | Selection order across levels is an open question (AE, TE 9). Code needs some order. | Select the batch version first (from(batch k)), then each pool's history inside the selected version, then credits from the selected pool history. This matches PoO 10.2. Black to confirm it adds no rule. |
| Q8 | Choosing a batch version needs the full weight of every pool of that batch and of later batches, including pools the node does not follow (SB 8.1, NP 5). | Count batch weight only when rival versions exist. A node that holds a rival version then fetches the pool histories (pool entries and layers) of batch k **and of every later batch built on each version** to weigh them (B1.2). It keeps its current version until the rival's checked weight is strictly greater than the current version's full weight (B1.3). Stated weights only order the fetches. A property test shows lazy and eager weighing select the same version. See G31.4. |
| Q9 | Test series: test_series_id = H(series_id ∥ "test"), and "nothing in the definition marks it" (SB 2). How does a node know to use the test id? | Mark it outside the definition: a `test: true` field beside the definition in series files and node.json, and the built-in testnet constants. The id is derived from it. Black to confirm. |
| Q10 | The wire protocol: the owner's rule is "v2: build nothing unless asked". The new design changes every message. | Treat the Credit-series design as the ask. Bump `wire.Version` and the HELLO feature list, and do not keep v1 alongside it (as Q1). |

---

## 1. Renames (RT)

Do these first and on their own, so later diffs show real changes only.

- [ ] **G1.1 Order matters.** Rename the old layer "credit" to
  "weight" first, then "mint" to "credit". Otherwise the two collide.
  - Today: `weight.Credit`, `layer.Credit`, `credit(L)`, and "credit" in
    docs (about 95 Go hits). Then "mint" (about 1,860 Go hits, 470 in
    docs, 110 in the GUI).
- [ ] **G1.2 mint → credit everywhere**, in identifiers, JSON fields,
  RPC paths, CLI flags and words, GUI text, docs and errors.
  - This includes `mint_serial_id` → `credit_serial_id`,
    `supply_per_mint` → `supply_per_credit`, and "mint entry",
    "mint root" and "mint layer" → credit entry, credit root and credit
    layer.
  - The CLI flag `-serial` keeps its name but means the credit serial.
- [ ] **G1.3 ledger → history:** "selected history", "inactive
  histories", "pool history".
  - Covers package `pkg/ledger` (rename to `pkg/history`), `poon ledger`,
    `FullLedgerReq`, ledger export/import, `ledgerport.go`, the watch
    events and the GUI's ledger views.
- [ ] **G1.4 part → batch, release → batch release.**
  - Covers `series/parts.go`, `poon series release|parts|add-release`,
    `TypeRelease`, `TypePartsReq` and `rpc/release.go`.
  - Batches count from 0 (old part 1 is batch 0).
- [ ] **G1.5 mint policy → scope**, in node.json, `nodepolicy`, the
  wire `Section`, and peers and tracking keys.
- [ ] **G1.6 "credited" → "weighed"**, "entry hash credit" → "entry hash
  weight". `entry_hash_credit` is removed (see G3.6).
- [ ] **G1.7 Keep "min_" and "work"** (RT, Not renamed).
- [ ] **G1.8 Glossary:** add batch chain, credit entry, pool entry, head,
  head table, head root, scope, portion graph, stated entry weight,
  provisional layer and implied batch.

## 2. Hashing and domain tags

- [ ] **G2.1 Replace every `PoON-` consensus tag with `PO-`**:
  `PO-series`, `PO-batch`, `PO-pool`, `PO-pool-root`, `PO-credit`,
  `PO-credit-entry`, `PO-pool-entry`, `PO-head-leaf`, `PO-head-node`,
  `PO-head-empty`, `PO-layer`, `PO-tx`, `PO-address` and
  `PO-witness-v1`.
  - Today: `pkg/hash` (TagAddress, TagTx), `series`, `entry`, `policy`.
  - RT omits `PO-layer`, `PO-tx`, `PO-address`, `PO-series` and
    `PO-witness-v1`, which PoO uses; see G31.2.
- [ ] **G2.2 The layer hash gains a tag and a level:**
  `H("PO-layer" ∥ level ∥ target ∥ nonce)`. Today it is `H(entry ∥ nonce)`
  with no tag (`pkg/layer`).
- [ ] **G2.3 The batch release signs under its own tag** (SB 6.5,
  B1.5). The signed message is the 8 bytes `PO-batch` followed by the
  32-byte batch_id. The release is a Witness (policy, data) whose policy
  hashes to the issuer address in force, checked as in PoO 6.4 with this
  message in place of `"PO-witness-v1" ∥ tid`. Write it in encoding.md
  with vectors (G26.1).
- [ ] **G2.4 Non-consensus tags per Q4**: key derivation, the verified
  cache, wallet files, logs and known preimages.
- [ ] **G2.6 A label version in typed address strings** (owner, D243):
  wallet and display format only, so an address in a transaction stays
  the 32 bytes `H("PO-address" ∥ policy)`. A wallet refuses, with a clear
  message, an address string whose label version it does not know or that
  was made under an older label (RED-157's last case). Written in
  encoding.md with vectors. Built with G2.4, before step 8.
- [ ] **G2.5 One exact byte form per object.** Write it down in
  `docs/protocol/encoding.md`, including the "count" prefixes in the
  credit entry and pool entry hashes and the width of
  `credit_serial_id` (u64).

## 3. Series definition (`pkg/series`, SB 2, PoO 16.1)

- [ ] **G3.1 New `Params`** with the 18 fields in order:
  - format_version 3, alias, hash, supply_per_credit, pool_size
  - min_layer_strength u16, min_entry_strength u16
  - policy_types, key_algorithms
  - max_witness_size u64, min_pools_per_batch, max_pools_per_batch,
    max_batches
  - allow_open, allow_closed, allow_issuer, allow_rotation, issuer
    (always 32 bytes)
- [ ] **G3.2 Remove** `Mints`, `SupplyType`, `PartSize`, `MaxParts`,
  `EntryHashCredit`, the `Test` byte prefix and format versions 1 and 2.
- [ ] **G3.3 `series_id = H("PO-series" ∥ definition)`.** Every field is
  always written; none is optional.
- [ ] **G3.4 Validity rules:**
  - supply, pool_size, min pools and max_batches are each at least 1;
  - max pools is at least min pools;
  - at least one of allow_open and allow_closed is set;
  - allow_rotation requires allow_issuer;
  - with no issuer (`allow_issuer` false), every batch must be
    implied: the fields all follow **and** max_batches is below
    2^64 − 1. A series with no issuer and no batch limit is invalid
    (B1.4). No other condition is added or dropped.
  - The alias is valid UTF-8, zero-padded, with nothing after the first
    zero byte.
- [ ] **G3.5 No limit is 2^64 − 1** (u64 max) for max_witness_size,
  max_pools_per_batch and max_batches. Today `MaxWitness` is a u32
  where 0 means unset, and tools refuse no ceiling or one above 4 MiB
  (D170, D171). Keep that tool and `series_ceiling` behaviour, reading
  u64 max as "none".
- [ ] **G3.6 Every entry hash adds weight.** Remove `EntryHashCredit` and
  its branches in `weight`, `ledger` and `engine`.
- [ ] **G3.7 Test series id = H(series_id ∥ "test")**, marked outside the
  definition (Q9). This replaces D221's byte prefix.
- [ ] **G3.8 Supply ceiling helper:** max_batches × max_pools_per_batch ×
  pool_size × supply, reported as unbounded when a limit is u64 max.
  Used by `series info`, doctor and the GUI.
- [ ] **G3.9 Unknown numbers make a series unreadable, never invalid**
  (PoO 16.7). This exists today as `ErrUnreadable`; keep it for the new
  lists. A `format_version` other than 3 is such an unknown number: the
  series is unreadable, not invalid (B1.8).
- [ ] **G3.10 JSON form for people.** Show the alias beside the issuer
  and series_id, never alone (SB 2).

## 4. Batches and the batch chain (new; replaces `series/parts.go`; SB 3–7)

- [ ] **G4.1 `Batch` record** with its 10 fields, and `batch_id =
  H("PO-batch" ∥ …)`.
- [ ] **G4.2 Release** = a signature over batch_id by the issuer in
  force, held outside the id. Each batch may carry several valid
  releases.
- [ ] **G4.3 Batch checks (SB 3.3):**
  - the issuer in force signed it, or it is implied;
  - batch_serial_id < max_batches;
  - pool_count is within the series' range;
  - the continuous serial rules hold, with no overflow past 2^64 − 1;
  - the claim address is allowed by allow_open and allow_closed;
  - the issuer rule holds: no change without allow_rotation, and no
    issuer reused.
- [ ] **G4.4 Implied batches (SB 4.2):**
  - detect when every field follows;
  - compute batch k from batch k − 1;
  - every batch is implied when allow_issuer is false and max_batches
    is finite;
  - batch 0 is implied whenever its fields follow;
  - two states, kept apart (B1.4): **implied** (needs no release, exists
    as soon as batch k − 1 does) and **computed, waiting for release**
    (with an issuer: fields fixed by the series, but the batch exists
    only once signed). "Implied" means release-free only.
- [ ] **G4.5 Issuer history per batch chain** (B1.1): the set of every
  issuer so far, for the no-reuse rule, and issuer 0, which closes the
  series. Compute it by walking the chain the batch names back to batch
  0, never from one set for the whole series, because rival versions of
  a batch can differ in their issuers (SB 9.4).
- [ ] **G4.6 Batch versions.**
  - Hold several versions per batch number, with their batch layers.
  - Select by from(batch k), strictly greater; on a tie, keep the one
    held. Never switch on partial weight: the rival must beat the current
    version's full, checked weight (B1.3).
  - On a switch, replace that batch's pools and those of every later
    batch built on it. Their transactions are void (SB 7).
- [ ] **G4.7 Waiting, not invalid.** A transaction or entry for a batch
  the node has not seen waits (SB 8.2). Port today's `ErrWaiting` and
  part-waiting logic in `tx`, `engine`, `rpc` (409) and the CLI exit
  code to batches.
- [ ] **G4.8 Pre-grinding note** in docs only (SB 8.5).
- [ ] **G4.9 Storage of the batch chain per followed series.** Include
  inactive versions (how many is node policy) and the releases.

## 5. Pools, credits and credit_id (SB 3.4, PP 2)

- [ ] **G5.1 New pool_id:** `H("PO-pool" ∥ batch_id ∥ pool_serial_id ∥
  start_credit_serial_id ∥ end_credit_serial_id)`.
  - Today it is `H("PoON-pool" ∥ series_id ∥ k)`.
  - Pools are worked out from each batch, not from the series.
- [ ] **G5.2 `pool_root = H("PO-pool-root" ∥ pool_id)`** and
  `credit_root = H("PO-credit" ∥ pool_id ∥ credit_serial_id)`. Both are
  computed, never stored.
- [ ] **G5.3 `credit_id = pool_id ∥ credit_serial_id`**, 40 bytes and not
  a hash.
  - Today a transaction names `(series_id, serial)` or `(series_id,
    part, serial)` (D166).
  - Every API that takes a serial must also resolve its pool_id, which
    depends on the selected batch version.
- [ ] **G5.4 Every pool is full**, with pool_count × pool_size credits
  per batch. Remove today's "last pool may be short" handling, if any.
- [ ] **G5.5 Pool lookups by serial:** pool = s ÷ P, then the batch that
  holds that pool.

## 6. Transactions (`pkg/tx`, TE 2–3, PoO 7, 11)

- [ ] **G6.1 `Tx.credit_id`** replaces `Mint`. The tid is
  `H("PO-tx" ∥ encode(credit_id, inputs, outputs))`.
- [ ] **G6.2 Checks per TE 3:**
  - the credit is in the pool's range, in a valid batch;
  - a claim must sit in the credit's first credit entry;
  - on a closed batch, a claim has exactly one output of S to the claim
    address;
  - on an open batch, a claim's outputs add up to S.
  - Witness order stays as today.
- [ ] **G6.3 Conflicts and the double-spend proof** stay as today, but
  per credit chain.
- [ ] **G6.4 "Valid after a credit entry".** The `tx.View` becomes the
  credit state after a given credit entry, not a pool-wide state.
- [ ] **G6.5 Witness message** = `"PO-witness-v1" ∥ tid` (PoO 6.3).
- [ ] **G6.6 max_witness_size** read as u64 (G3.5).
- [ ] **G6.7 Remove the hashlock policy type** (Q6). This covers:
  - `policy.TypeHashlock`, its preimage bound and its use inside
    k-of-policies;
  - the known-preimage store (`PoON-known-preimage`);
  - the wallet, CLI flags, RPC, GUI forms and docs that offer it;
  - the quick testnet's type list and its pinned id.
  - Its type number stays retired and is never reused (PoO 6.2's
    number lists).

## 7. Credit entries (new; `pkg/entry` splits; TE 2.6, 4.1, AE)

- [ ] **G7.1 `CreditEntry`** = {pool_id, credit_serial_id, previous,
  transactions sorted by tid, nonce u64}, with hash `H("PO-credit-entry"
  ∥ pool_id ∥ credit_serial_id ∥ previous ∥ count ∥ tids ∥ nonce)`.
  - The nonce is always present. Today the entry has no nonce when the
    minimum strength is 0 ("[∥ nonce]").
- [ ] **G7.2 Rules:**
  - one credit only;
  - no transaction depends on another in the same entry;
  - transactions in ascending tid order;
  - the claim is only in the first entry, which holds nothing that
    spends it;
  - empty entries are allowed after the first;
  - the hash meets min_entry_strength.
- [ ] **G7.3 Builder (TE 4.4):**
  - take pending transactions valid at the credit's head;
  - on a conflict, keep the first seen;
  - leave dependent transactions for the next entry;
  - grind the nonce;
  - send the entry with its hash.
  - Port the parallel nonce search from `entry.BuildWith`.
- [ ] **G7.4 Pending credit entries.** An entry may exist and carry
  layers before any pool entry includes it. Its weight counts once it
  is included.
- [ ] **G7.5 Encode and decode, size bounds** in the wire and the store.

## 8. Pool entries and the head root (new; TE 2.7, 4.2, AH)

- [ ] **G8.1 `PoolEntry`** = {pool_id, previous, credit_entry_hashes in
  ascending serial order, head_root, nonce u64}, with hash
  `H("PO-pool-entry" ∥ pool_id ∥ previous ∥ count ∥ hashes ∥ head_root ∥
  nonce)`.
- [ ] **G8.2 Rules:**
  - each credit entry extends its credit's head after the previous pool
    entry;
  - at most one credit entry per credit, in ascending order;
  - head_root matches;
  - empty pool entries are allowed (and repeat the head root);
  - the hash meets min_entry_strength.
- [ ] **G8.3 Head tree (AH):**
  - leaf, node and empty tags;
  - depth d = the smallest d with 2^d ≥ pool_size;
  - padding with `empty`;
  - the initial head root computed from the pool alone;
  - incremental updates of d hashes per changed credit.
  - Proofs have exactly d siblings, and checking rejects padding
    positions.
- [ ] **G8.4 Head table per pool history**, with an undo record per
  pool entry (or replay from a snapshot) for switching.
- [ ] **G8.5 Pool entry builder (TE 4.5):**
  - take pending credit entries that extend the heads at the tip, at
    most one per credit;
  - compute the head root;
  - grind;
  - send.
- [ ] **G8.6 Head proofs:**
  - produce one for any credit at any pool entry, rebuilding older trees
    from the head table at that point;
  - check one.
  - An RPC and CLI to export and verify a proof (see G22.7). Light
    clients are out of scope; the proof format is in scope.

## 9. Layers (`pkg/layer`, TE 2.8, PoO 9)

- [ ] **G9.1 `Layer` = {level u8, target hash, nonce u64}.** Levels are
  0 batch, 1 pool entry, 2 credit entry and 3 transaction.
  - Today it is `{Entry, Nonce}`.
- [ ] **G9.2 Count a layer only when its target is held at that level**,
  in the selected history, an inactive history, a pending credit entry,
  a pending transaction or a held batch version. Count it once by layer
  hash. A pending object's layers count toward a pool history only once
  it is included (TE 4.4, G7.4). Provisional layers are never kept,
  counted or forwarded (CH 5), and stated weights never count (B1.7).
- [ ] **G9.3 Transaction layers** follow the tid into whichever credit
  entry includes it, including after a switch. Pending transactions keep
  their layers.
- [ ] **G9.4 Batch layers** go on any batch, including implied ones.
- [ ] **G9.5 Every grinder** gains a level: all four `layer.Grind*`
  paths, the lane and OpenCL kernels (`grind/sha256_lanes*.go`,
  `blake3_lanes.go`, `opencl_kernel.cl`), and the bench. The prefix
  grows by the tag and level byte, so recheck the lane layouts and the
  GPU midstate.
- [ ] **G9.6 Arrival order per (level, target)** (CH 6). It exists today
  per entry (`ledger/arrival`); extend it to every level.

## 10. Weight and selection (`pkg/weight`, `ledger`, `engine`; TE 5, PoO 10, SB 7)

- [ ] **G10.1 own(m)** = layers on m + weight(hash(m)) + layers on each
  tid in m.
- [ ] **G10.2 own(p)** = layers on p + weight(hash(p)) + own(m) of each
  included m. A pool history's weight is the sum of own(p).
- [ ] **G10.3 Batch weight** = batch layers + the weights of its pools'
  selected histories, and from(batch k) = weight(k) + every later batch
  built on it, with all their pools' selected histories (Q8, B1.2).
  **Decided (owner, 2026-11-17, B2.1):** only the heaviest chain counts:
  from(batch k) = weight(k) + from() of the heaviest version of batch
  k + 1 built on it.
- [ ] **G10.4 Selection** per level, in the order of Q7. A switch needs
  strictly more weight after the fork; on a tie, the history held stays.
  No depth limit.
- [ ] **G10.5 Inactive histories:** keep the top K per pool, sharing
  stored entries in one tree.
- [ ] **G10.6 Switching (TE 5.4, PP 6):**
  - find the fork pool entry;
  - roll back the head table;
  - apply the rival's pool entries;
  - credit entries already checked are known by hash.
  - Sort each displaced transaction into unchanged, carried or void, in
    old order.
  - A credit entry that still extends its head can come back unchanged
    with its layers.
  - A credit entry known by hash needs no transaction re-check, but
    pool entry rule 2, "extends the head" (TE 4.2), is checked again for
    every credit entry the rival's pool entries include (B1.6).
- [ ] **G10.7 The weight structures** (`ledger/fenwick.go`, branch sums,
  cold weights) must sum two levels plus transaction layers. Today they
  sum entry and layer credits per pool.
- [ ] **G10.8 Receiver numbers (PP 7.2):** from(p), bar_X(p) per credit,
  and the margin against a known rival. Expose them as wallet and RPC
  reads, to replace today's per-entry depth and weight reads.

## 11. State (`pkg/state`, PP 3.5, 5.7)

- [ ] **G11.1 Credit state** = the unspent portions per credit, found by
  replaying that credit's chain. The pool state is every credit at its
  head.
- [ ] **G11.2 Undo per pool entry:** portions spent and created, and
  heads changed.
- [ ] **G11.3 Overlay and preverify paths** (`state.Overlay`,
  `engine/preverify*`) work per credit.

## 12. Store, snapshots and export (`pkg/store`, `ledger/bodies.go`, `cold.go`, `snapshot.go`)

- [ ] **G12.1 New per-pool log records:**
  - pool entries, credit entries, transactions (or tids plus bodies);
  - layers by level with their arrival index;
  - batch records and releases (per series);
  - pending credit entries if kept.
  - The CRC-32C framing stays. The log replays through the engine as
    today (D21).
- [ ] **G12.2 Snapshots** hold the head table, credit states and weights
  at a pool entry. The version must change so old snapshots are refused.
- [ ] **G12.3 Cold and bodies caches:** what is evicted and re-read
  changes, since entries are now two kinds.
- [ ] **G12.4 History export and import** (renamed from ledger
  export/import). Every import is fully checked; covers batches too.
- [ ] **G12.5 Old data folders are refused clearly** (Q2).

## 13. Pending pool and building (`pkg/mempool`, `node`, FW 4–5)

- [ ] **G13.1 Pending transactions per credit**, checked at the credit's
  head. First seen wins on a conflict. A transaction that spends another
  pending transaction's output is not held.
- [ ] **G13.2 Pending credit entries:** kept while they extend the head
  in the selected history, dropped when included or invalid. The limits
  are node policy (NP 8).
- [ ] **G13.3 Drop pending copies** when a credit entry is included, and
  recheck everything after a switch.
- [ ] **G13.4 `poon build`** becomes "build a credit entry" and "build a
  pool entry" (G22.4). `poon work -tries/-work auto` keeps working at
  each level.

## 14. Wire (`pkg/wire`, HD 4–5, PD 3, FW 2)

- [ ] **G14.1 Header scope section:** five fields (issuer, series_id,
  batch_id, pool_id, credit serial), wildcards from the right.
  - Today `Section` has four (issuer, series, pool, serial).
  - Batch requests name a series and a batch number or batch_id
    (HD 4).
- [ ] **G14.2 Pushed types:**
  - transaction, credit entry, pool entry, layer (with level), batch
    (with releases), notice.
  - Retire `TypeEntry` and `TypeRelease`.
- [ ] **G14.3 Requests:**
  - extension (3 variants: pool entries only, with credit entries, with
    credit entries and layers);
  - step back; hash chain;
  - pool entries by hash; credit entries by hash (new);
  - full history; layers (targets with level);
  - layers by arrival (level + target);
  - batch request in 3 forms (by number or newest, by batch_id, versions
    of a number); top K; weight check.
  - Retire `TypePartsReq` and `TypeEntriesReq`, or reshape them.
- [ ] **G14.4 Stated entry weight and Total** go on pool entries and
  credit entries in every reply and pushed item, when the receiver lists
  the feature.
  - Cheap checks: a pool entry's figure is at least the sum of its
    credit entries' figures, and no figure is below Total × the minimum
    layer weight (CH 4.2).
  - These figures only order requests and discard bad hints. They never
    decide a verdict and are never added to a weight (B1.7).
- [ ] **G14.5 Batch replies** carry the pool_ids of the batch's pools.
  The versions form carries a stated weight per version.
- [ ] **G14.6 HELLO:** new wire version, features (entry weights, layers
  by arrival, top K, weight check), and scope lists (Q10).
- [ ] **G14.7 Size bounds and chunking:** chunks cut only between whole
  items, and a pool entry is followed by its credit entries (HD 4.2).
  Recheck `MaxFrame`, `MaxHelloFrame` and RED-100.
- [ ] **G14.8 Bounty messages (70–76)** name a target with a level.
- [ ] **G14.9 Discovery messages** (follow, peer list, ping, dropped
  policy) use the five-field scope.

## 15. P2P behaviour (`pkg/p2p`, `pkg/chase`; FW, HD, CH)

- [ ] **G15.1 Forwarding rules per kind (FW 4–8):**
  - only after checking and keeping;
  - only for what the node follows;
  - only to peers whose coverage includes it;
  - never back to the sender.
  - Entries and layers on any branch are forwarded if the node can
    check them. A batch goes to every peer of the series, including
    partial ones.
- [ ] **G15.2 Requested data is never forwarded.** This exists today;
  extend it to credit entries and batches. Requested batches are not
  forwarded, but batches from outside sources are (FW 8).
- [ ] **G15.3 Previous before next** ordering of pushes (FW 9.5): a
  batch before its pools, a credit entry before the pool entry that
  lists it, a target before its layers.
- [ ] **G15.4 Pool entry arrival:**
  - fetch missing credit entries from the sender by hash, without
    forwarding them;
  - check the heads and head root;
  - recompute and switch.
- [ ] **G15.5 History catch-up (HD 6–8):**
  - pool entries first;
  - check provisional layers;
  - then credit entries;
  - check in chain order, stopping at the first invalid entry.
  - Rebuild the head table after a switch.
- [ ] **G15.6 Chasing per level (CH):**
  - stated entry weights for credit entries;
  - gaps on credit entries inside pool entries;
  - layers by arrival per level;
  - provisional layers on unheld targets at every level.
  - An unknown previous on a credit entry starts a chase.
  - Rival batch versions are an open question in CH 15; see G31.5.
- [ ] **G15.7 Seen list** keyed by tid, entry hash (both kinds), layer
  hash and batch_id.
- [ ] **G15.8 Implied batches over the network:** a node may compute
  one and push it like a batch it made (FW 8).
- [ ] **G15.9 Waiting transactions** for unseen batches are not
  forwarded (FW 4, "batch held").

## 16. Peers, discovery, categories and tracking (`pkg/peers`, `tracking`, `p2p`)

- [ ] **G16.1 Scopes in five fields** in peer lists, archives,
  categories, slots and points. "Follows a batch" becomes askable
  (PD 3.2).
- [ ] **G16.2 Matching** of full or partial coverage with the batch
  level. A node that follows a pool still reads batch messages for its
  series (PD).
- [ ] **G16.3 Tracking item kinds:** transaction, credit entry, pool
  entry, layer and batch, in flags, counters and first-delivery points
  (PT, PC). Budgets by item kind are open (PT 11).
- [ ] **G16.4 Unlisted nodes may send batches** (PC 4).
- [ ] **G16.5 Slots for batches** are open (PC 11). Today's slot code
  must not assume pool-only scopes.

## 17. Node policy (`pkg/nodepolicy`, NP)

- [ ] **G17.1 `follow` becomes scopes** at any of the four levels below
  the issuer (series, batch, pool, credit), plus an issuer.
  - Following a credit or pool holds the whole pool history and the
    batch chain.
  - Today it follows series and pools.
- [ ] **G17.2 New settings, each with a floor and ceiling** (owner rule):
  - outside batch sources (registry, issuer site, import, computing
    implied batches; the network is always on);
  - batch versions to hold;
  - pending credit entries (count and age);
  - pending transactions per credit;
  - K per pool;
  - the layers-by-arrival cap.
- [ ] **G17.3 Building choices:** which credits and pools to build for,
  when, and the rule for choosing among rival credit entries for one
  head (NP 10).
- [ ] **G17.4 What policy may never do,** restated in code comments and
  tests: refuse a heavier checked history or batch version, or limit by
  depth (NP 3, 12.1).
- [ ] **G17.5 Bundle, export and import, and `policy limits`:** add the
  new settings. The text views and the GUI's Set limits follow.
- [ ] **G17.6 `series_ceiling`** now reads u64 witness sizes (G3.5).

## 18. Registries (`pkg/registry`, AR)

- [ ] **G18.1 A registry may publish batches.** Read, check and forward
  them like a batch from a peer, when the outside-source setting allows.
- [ ] **G18.2 The registry format is open** (AR 8). Until it is decided,
  keep today's address format and put batches in a separate optional
  file.

## 19. Wallet (`pkg/wallet`)

- [ ] **G19.1 Holdings** by credit_id; balances per credit and per
  series.
- [ ] **G19.2 Payments:**
  - one transaction per credit;
  - multi-credit payments are several transactions, not atomic;
  - prefer few credits (PP 7.6);
  - change goes to a fresh address.
- [ ] **G19.3 Claims:** open (any outputs) and closed (one output to the
  claim address, signed by its policy).
- [ ] **G19.4 Settlement reads** per level (transaction, credit entry,
  pool entry, batch), with bar and margin (G10.8). Thresholds are local
  policy.
- [ ] **G19.5 Proofs:** keep credit chains and head proofs (PoO 17.6).
- [ ] **G19.6 Cold keys and `poon sign`:** the signed payload now holds
  credit_id.

## 20. Grinding and the bounty market (`pkg/grind`, `pkg/bounty`)

- [ ] **G20.1 Grind jobs and schedules** target (level, hash). Their
  RPC, CLI, GUI and schedule file formats gain a level.
- [ ] **G20.2 Bounty offers** name a level and target. `poon bounty post
  -entry` becomes `-target` with `-level`. Workers state their maximum
  strength (still required).
- [ ] **G20.3 `-work auto`** sizes against min_layer_strength, which is
  the same at every level.

## 21. RPC, watch and metrics (`pkg/rpc`, `pkg/watch`)

- [ ] **G21.1 Rename the endpoints and JSON fields** (G1). Old names are
  not kept (Q2).
- [ ] **G21.2 New reads:**
  - batches (chain, versions, releases, weights);
  - pool history (pool entries, heads);
  - credit chain (credit entries);
  - head proof;
  - pending credit entries;
  - layers by level;
  - bar and margin per payment.
- [ ] **G21.3 New writes:**
  - submit a batch or release;
  - build a credit entry or pool entry;
  - add layers at a level.
- [ ] **G21.4 Watch event kinds:** credit entry, pool entry, batch,
  batch switch, history switch, and carried and void transactions.
- [ ] **G21.5 The view-only token** rules carry over.

## 22. CLI (`pkg/cli`)

- [ ] **G22.1 `poon series new`:** flags for every new field (alias,
  supply, pool size, min and max pools, max batches, allow flags,
  issuer).
  - Remove `-mints` and the variable-supply flags.
  - `series info` shows the supply ceiling and whether batches are
    implied.
- [ ] **G22.2 `poon batch …`** replaces `series release|parts|add-release`:
  new, sign (release), info, check, list (chain and versions), add.
- [ ] **G22.3 `poon claim`, `pay` and `address`** take credits, with
  closed-batch claims.
- [ ] **G22.4 `poon build`** splits into credit entry and pool entry
  builds (`build credit -serial N`, `build pool -pool K`, or flags).
  `poon work -level L -target H`.
- [ ] **G22.5 `poon ledger` → `poon history`.** Rename `pools`,
  `pending`, `tx`, `unspent` and `watch` fields. `-kind` values gain the
  new event kinds.
- [ ] **G22.6 `poon init`:**
  - the default, testnet and quick testnet series in the new form;
  - `-series FILE` takes the new definitions plus a test mark;
  - scopes in node.json.
- [ ] **G22.7 `poon proof head -serial N [-at POOL_ENTRY]`** and `poon
  proof check FILE`.
- [ ] **G22.8 `poon demo`, doctor, completion and help.** The docs test
  (`TestDocsNameRealCommands`) and the GUI parity list follow every
  rename.

## 23. GUI (`gui/`)

The GUI is a visual layer only, so it follows the CLI and RPC.

- [ ] **G23.1 Words:** credit, history, batch, scope, weight.
- [ ] **G23.2 Screens:**
  - series and batches (chain, versions, releases, implied);
  - credit view (credit chain, head, proof);
  - pool view (pool entries, head root);
  - layers per level;
  - claim on open and closed batches.
- [ ] **G23.3 Forms:**
  - New series with every field;
  - Make batch / release;
  - Grind and bounty with a level;
  - follow by scope;
  - the new node policy limits.
- [ ] **G23.4 The e2e suites and parity list** (`gui/e2e/*.mjs`).

## 24. Simulator and sandbox (`pkg/sim`, `cli/cluster.go`, `cli/sandbox.go`)

- [ ] **G24.1 Simulator scenarios** model two entry levels, credit
  layers, transaction layers and switching with carried transactions.
  Add a rival-batch scenario.
- [ ] **G24.2 Cluster and sandbox** use the new commands, and build both
  credit entries and pool entries.
- [ ] **G24.3 Sizing sweep:** pool size against throughput, given one
  credit entry per credit per pool entry (PP 8), and the head table's
  memory and build time per followed pool, which PP 8 now counts in the
  cost to follow (D243).

## 25. Built-in series and pins (`series/reserve.go`, `testnet.go`, `testutil`)

- [ ] **G25.1 Redefine the default series** in the new form (Q3: 32 batches ×
  32 pools × 32 credits, all implied) and pin
  its new id.
- [ ] **G25.2 Testnet and quick testnet:** new ids from the default
  series and H(id ∥ "test") (Q9).
- [ ] **G25.3 Example series** (`testutil.ExampleSeries`, `poon series
  example`) in the new form, with batches.
- [ ] **G25.4 Every pinned id in tests, docs and the GUI** is updated
  from a real build, never by hand.
- [ ] **G25.5 Website ids** (other team): tell the coordinator when the
  new ids exist.

## 26. Tests, vectors and fuzzing

- [ ] **G26.1 Test vectors** (`pkg/vectors`) for every hash:
  - series_id, test id, batch_id, pool_id, roots;
  - credit entry, pool entry and head tree (leaf, node, empty);
  - layer hashes at all four levels;
  - tid, address and witness message.
- [ ] **G26.2 Cross-version test** (`policy/testdata/crossversion.json`):
  re-baseline from a real build under the new tags. Old verdicts are not
  hand-edited.
- [ ] **G26.3 Property tests:**
  - every node reaches the same selection from the same objects, in any
    arrival order;
  - the head root is order independent;
  - an empty pool entry repeats the head root;
  - a switch yields unchanged, carried or void exactly as PP 6.2 says.
- [ ] **G26.4 Fuzz targets** for every new decoder: batch, credit entry,
  pool entry, layer, head proof and the wire messages.
- [ ] **G26.5 Worked examples as tests:**
  - TE 6 (one credit, pool size 1) and TE 7 (two credits);
  - PP 11 (pool of 4 with a rival);
  - SB 9 (three batches, rival batch 1′).

## 27. Docs

- [ ] **G27.1 Rewrite `docs/consensus-audit.md`** against the
  Credit-series documents. Record the owner's earlier rulings that still
  apply: no depth limits, no size cap for every peer, and no deep-fork
  PoW.
- [ ] **G27.2 Rewrite:**
  - `docs/protocol/encoding.md` (and fold in
    `encoding-variable.md`);
  - `docs/protocol/wire.md`, `architecture.md`, `cryptography.md`,
    `glossary.md`;
  - `variable-supply.md` and `gui-variable-supply-plan.md`, replaced by
    a batches page;
  - `simulation.md`, `running-a-node.md`, `security.md`, `roadmap.md`.
- [ ] **G27.3 `docs/modules/*.md`** for every renamed, new or reshaped
  package.
- [ ] **G27.4 Guides** (`docs/guide/headless`, `docs/guide/gui`): every
  page that says mint, ledger or part. For example, "how to claim a
  mint" becomes "how to claim a credit", and "follow mints" becomes
  "follow".
- [ ] **G27.5 `docs/decisions.md`:** new decisions from D233 on, one per
  design area. Mark superseded ones without deleting them: D163–D166
  (variable supply), D170–D171 where the witness width changes, D221
  (test prefix), D228 ids, and every decision about the single entry.
- [ ] **G27.6 `docs/FEATURES.md`** rows rewritten as each part lands.
  Keep the `security/source/UNREVIEWED.md` rows.
- [ ] **G27.7 README, AGENTS.md and CONTRIBUTING:** terms only. Keep the
  privacy rule vague, as now.

## 28. Order of work (proposed, for the implementation rounds)

1. Renames only (G1), with no behaviour change, so later diffs are
   readable.
2. Series definition and batches (G3, G4, G5), with vectors.
3. Transactions, credit entries, pool entries, head root and layers
   (G6–G9), with vectors and the worked examples as tests.
4. Weight, selection, state and switching (G10, G11), with property
   tests.
5. Store, pending pool and building (G12, G13).
6. Wire and P2P, including chasing (G14–G16).
7. Node policy and registries (G17, G18).
8. Wallet, grind, bounty, RPC and CLI (G19–G22).
9. GUI, simulator, built-in series and docs (G23–G27).

Each step leaves `main` building and its checks passing. Steps 2 to 4
are consensus work, which Black reviews before merge.

## 29. Unchanged by the design (check, do not rebuild)

- Hash ids and the strength measure; policy types and key algorithms,
  as lists (only their tags change).
- Chasing's evidence queue, budgets, backoff, the known-bad list and
  max delays (CH 5): these extend to the new levels but keep their shape.
- Peer categories, points, flags and tracking templates.
- No fees, no clock, no depth limits; the GUI as a visual layer only.

## 30. Out of scope for now

- Derivative and light nodes (NP 1, HD 12), apart from the proof format
  in G8.6.
- Announce first (FW 12).
- Layers in a compact form (HD 12).
- Lockbox swaps (PoO 20.4): not built (Q6).
- The website (separate team).

## 31. Gaps and contradictions in the documents (for Black)

- **G31.1 The Batches addendum is not in the knowledge folder.** MAP
  cites it as the basis for batches. Series and Batches seems to carry
  its rules, but Black should confirm nothing was lost.
- **G31.2 The Rename Tracker's tag list is incomplete.** It has no
  `PO-layer`, `PO-tx`, `PO-address`, `PO-series` or `PO-witness-v1`,
  although AE and PoO use them.
- **G31.3 The release message is not defined.** SB 6.5 says a release
  signs under the domain tag `PO-batch`, which is also the batch_id
  tag. **Settled by SB 6.5 (Black, B1.5):** the signed bytes are
  `"PO-batch" ∥ batch_id`. No new tag. It cannot collide with a batch_id
  preimage, which is always longer than 40 bytes. See G2.3.
- **G31.4 Batch weight needs pools a node does not follow** (SB 8.1,
  NP 5). The documents also say a node follows "some pools" freely. How
  a node learns the weight of pools it does not follow, without
  counting stated weights, is not set out. See Q8.
- **G31.5 Chasing a rival batch version** is open (CH 15). The batch
  request's versions form gives a stated weight per version, but no
  chase rule says how to act on it.
- **G31.6 The test series has no marker** in the definition (SB 2), so
  the "test" flag must live outside the hashed bytes. Today's D221
  marker is inside them. See Q9.
- **G31.7 "Count" encodings** in the credit entry and pool entry hashes
  are not given a width. The encoding spec must fix them (G2.5).
- **G31.8 "The series fixes the exact byte form"** (PoO 7) reads as
  though each series could choose its encoding. Every series uses one
  format (SB 1), so the protocol fixes the form, not the series.
- **G31.9 Hashlock and lockboxes** (decided, Q6: removed) are still described as possible
  (PoO 6.2, 20.4), against the owner's earlier ruling. See Q6.
- **G31.10 Several "Changes on Nov 17, 2026" sections are empty**
  (SB, TE, PP, CH). This is cosmetic.
- **G31.11 Depth limit in chasing.** CH 5.4 keeps a page limit for
  finding the common entry, and MAP lists the depth limit as open. The
  owner's rule bans depth limits on selection. The page limit only ends
  one chase with one sender, as today (owner, G3), and must stay that
  way.
- **G31.12 SB 4.2 has a broken sentence** in PoO 16.2 ("batch is still
  must be computed and passed"). The meaning is clear: an implied batch
  must still be computed and passed on before claims can begin.

## 32. Answers to Orange's questions (orange-to-check.md)

1. **Head trees of inactive histories (O2.3).** Only the selected
   history keeps a full head tree (AH, what a node stores). An inactive
   history keeps its head table changes from the fork point, and its
   tree is rebuilt from them when it is needed: for a switch, a head
   root check on a new pool entry, or a proof.
2. **A tid's layer sum (O3.2).** Yes. Keep a running weight sum per
   tid, per credit entry and per pool entry, updated as each layer is
   taken in, so own(m) and own(p) never walk every layer. It is a cache
   and changes no rule.
3. **Several levels in one layers-by-arrival request (O8.3).** No. HD
   5.8 defines that request on one target and level, and adding more
   would be a new message shape outside the design. A node that needs
   several sends several requests, which can share a connection.
4. **Pools fetched only to weigh a rival batch version (O11.2).** They
   cannot skip credit entries. own(p) includes own(m) of every credit
   entry, and a layer or entry counts only when the node holds the
   valid object (TE 2.8, 4.3), so those credit entries must be fetched
   and checked to be counted. They may be dropped once the version is
   decided, as node policy on storage. Black still rules on Q8.
5. **A credit entry copied into rival pool entries (O5.1).** Yes. It
   is stored once by its hash, as PP 5.4 says, and every pool entry
   that lists it refers to that copy.

## 33. Black's fixes and answers to Blue (blue-to-change.md)

Black's fixes B1.1 to B1.8 are applied in the items they name (G2.3,
G3.4, G3.9, G4.4, G4.5, G4.6, G9.2, G10.3, G10.6, G14.4, G31.3 and Q8).
B2.1 is decided (owner): from(batch k) counts only the heaviest chain
of later versions built on it (G10.3).

1. **Where the shared test kit lives (BC1.1).** Agreed:
   `pkg/p2p/rawpeer`, a package only tests import. No product package
   may import it; a test checks that.
2. **G31.3 (BC1.8, RK3.2).** Settled: the release signs
   `"PO-batch" ∥ batch_id` (G2.3, B1.5).
3. **G31.4 (BC3.17).** Not a consensus gap (Black). Q8 with B1.2 and
   B1.3: fetch the pools of batch k and of every later batch on each
   version, and never switch on partial weight.
4. **G31.5 and G31.11 (BC3.16).** Chasing a rival batch version is node
   policy that only orders and paces fetches, and ends by selecting on
   computed from(batch k). Grey designs it in step 6 and Black reviews
   it. The page limit ends one chase with one sender and is never a
   limit on selection.
5. **G31.6 (BC1.13, BC3.7).** Q9 as written: a `test: true` field
   beside the definition in series files and node.json, plus the
   built-in testnet constants. The id is H(series_id ∥ "test").
6. **The RED count.** BC4.1's table, built from the code, is the
   record. Red fills its action column during step 1.
