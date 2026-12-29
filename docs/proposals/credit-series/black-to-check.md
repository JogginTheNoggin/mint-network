# Credit series: what to check (Black's checklist)

**Status:** first full pass, 2026-11-17. Base: `main` at `4ea5ed6`
(Grey's list, PR #458).
**Built on:** [grey-to-change.md](grey-to-change.md). Items cite Grey's
ids (G*n.m*) and Grey's questions (Q*n*). Black's own items are B*n.m*.

## Summary

Black checked Grey's list against the Credit-series documents. These are
now the consensus model. Grey's list follows them closely, and nothing in
it adds a consensus rule the documents don't already hold.

- **No item is blocked.**
- **Eight items need a fix to Grey's text before they are built:**
  - B1.1: count the issuer history per batch chain, not per series.
  - B1.2: when weighing batches, include the later batches' pools.
  - B1.3: never switch batch versions on partial weight.
  - B1.4: only release-free batches are "implied".
  - B1.5: the release message is `"PO-batch" ∥ batch_id`, as the
    design says. Don't add a new tag.
  - B1.6: re-check "extends the head" after a switch.
  - B1.7: provisional layers and stated weights are never counted.
  - B1.8: `format_version` other than 3 makes a series unreadable.
- **One reading needs the owner to confirm (B2.1).** When rival versions
  of later batches exist, does from(batch k) count only the heaviest
  chain on top of k, or every version? Black recommends the heaviest
  chain. Each reading on its own gives every node the same answer, so
  neither is a hard fork. But code must pick one. The default series is
  never affected, because each of its batches has exactly one version.
- **Section 0.** The owner has answered Q3, Q4 and Q6. Black confirms
  the other seven. Q1 and Q10 change standing project rules (D76, "wire
  v2: build nothing unless asked"). Black reads the owner's
  Credit-series request as covering both. The owner should be told in one
  line, but no decision is needed.
- **Section 31.** None of the twelve gaps is a contradiction in the
  consensus rules. G31.3 and G31.7 need written byte forms, and G31.3
  is settled by the design's own wording (B1.5). The rest are cosmetic
  or node policy.
- **Black reviews more steps.** Grey's step order has Black review steps
  2 to 4. Black also asks to review step 6 (forwarding and chasing) and
  step 7 (node policy) before merge. The design puts forwarding in the
  consensus tier (PoO 17.8). Node policy is where a hard fork could slip
  in.

Sources use Grey's short names: SB, TE, PP, PoO, CH, HD, NP, FW, AR, PC,
PD, PT, AE, AH, RT and MAP.

---

## 0. Grey's questions: Black's rulings

| Id | Ruling | Needs the owner? |
| --- | --- | --- |
| Q1 | **Confirmed: replace byte form v1.** D76 itself says byte forms are frozen "from release 0.1.0". No release exists, so replacing v1 before the tag fits D76's own words. AE and AH also say the change must land before bytes freeze. PoO 16.6 says consensus has no version of its own, and a series carries `format_version` 3. Conditions: Grey records a decision that marks D76 superseded for the form before release, and updates the AGENTS.md line on `TestByteFormV1Frozen`. `TestByteFormV1Frozen` is replaced by a frozen-digest test for the new form, not deleted. From the first public tag the new form is frozen under the same rule. | Tell the owner in one line. No decision needed, since the owner asked for the new design "consensus and beyond". |
| Q2 | **No consensus issue.** No migration changes no rule: old data is refused, never misread. Compatibility belongs to White. | No |
| Q3 | **Decided by the owner (2026-11-17):** 32 batches of 32 pools of 32 credits, with batches implied (min and max pools per batch both 32). Black checked it against SB 2 and 4.2. With `max_batches` 32, `min_pools_per_batch` = `max_pools_per_batch` = 32, `allow_open` true, `allow_closed` false, `allow_issuer` false, `allow_rotation` false and `issuer` all zero, the series is valid and **all 32 batches are implied**. Each batch has exactly one version, so batch layers count but never decide anything, and Q8's cost never comes up on the default series. The total stays 32,768 credits. Grey keeps the other values the owner left as they are: supply 10^14, threshold only, the five algorithms, 128 KiB, strengths 24 and 20, hash 2. Two cautions: the alias must be all zero unless the owner names one, because the alias changes the id; and the pinned id is made from a real build (G25.4). | Answered |
| Q4 | **Decided by the owner: rename every tag to `PO-`.** None of these tags is consensus. RT's first tag row renames the `PoON-` prefix as a whole, so this follows the design. Every key made from a seed changes. That is acceptable, since no wallet is released. The snapshot and log magics are file formats, which belong to White. | Answered |
| Q5 | **No consensus issue.** The tool's name is not hashed into anything. | No |
| Q6 | **Decided by the owner (2026-11-17): no hashlock.** This goes further than D228, which kept the type in the code for other series. Conditions: policy type number 2 is **retired, never reused** (PoO 6.2: list entries are never changed or removed). A series that lists type 2, such as an old quick testnet, is unreadable at a node that lacks it, never invalid (PoO 16.7, G3.9). PoO 20.4's lockbox needs no hashlock type: its boxes are 2-of-2 thresholds, and its "secret" is a locked signature form inside a wallet, not an address policy. So G31.9 is not a contradiction, and lockbox swaps stay out of scope (G30). | Answered |
| Q7 | **Confirmed, no new rule.** PoO 10.2 already sets this order: batch versions by from(batch k), then each pool's history inside the selected version, then credits from the selected pool history. The open question in TE 9 and AE is about the order of the work, not the result. Condition: the result must not depend on the order objects arrive or are processed in. Add this to G26.3's property test, including a rival batch version. | No |
| Q8 | **Confirmed with conditions.** Computing batch weight only when a rival version is held changes nothing: with one version there is nothing to choose (SB 7, PoO 16.4). Conditions: (a) the fetch covers the pools of batch k **and of every later batch built on each version** (SB 7.2, 8.1), not only "the batch's other pools"; (b) the node keeps its current version until it has computed, from checked data, that the rival is strictly heavier (B1.3); (c) stated weights only order the fetches, never count (B1.7); (d) a property test shows lazy and eager weighing select the same version. | No |
| Q9 | **Confirmed.** SB 2 and PoO 16.1: `test_series_id = H(series_id ∥ "test")`, with no tag and nothing in the definition. A `test: true` mark beside the definition only tells the node which id to use, which is local setup. Conditions: (a) the test id replaces series_id **everywhere** series_id is hashed or sent (batch_id, the scope header, follow lists), so no batch, pool, credit or tid of a test series can equal a real one's; (b) don't add a tag or length to the formula, since that would be a rule outside the design; (c) mark D221's byte prefix superseded. | No |
| Q10 | **No consensus issue.** Message layouts are protocol, not validity. Black reads the owner's request ("the new design, consensus and beyond") as the ask for the new wire. Condition: nothing a peer states in the new HELLO or stated weights may change a verdict (D186, CH). | Tell the owner in one line, with Q1 |

---

## 1. Fixes to Grey's text before building (Black's critiques)

- [ ] **B1.1 Issuer history per batch chain, not per series (G4.5).**
  SB 6.2 bars "every issuer the series has had", but the barred set
  differs between rival versions of a batch: SB 9.4 has batch 1′ put A
  back in force and remove B. Compute the set by walking the batch chain
  a batch names, back to batch 0, never from a set for the whole series.
  Otherwise a node's verdict on batch k+1 would depend on which rival
  versions it happened to see, and nodes with different information would
  disagree on a batch's validity.
- [ ] **B1.2 Batch weight covers later batches (G10.3, Q8).** from(batch
  k) counts every later batch built on the version, with all their pools'
  selected histories (SB 7.2). Grey's Q8 text names only "the batch's
  other pools". Fetch and weigh both.
- [ ] **B1.3 Never switch on partial weight (G4.6, G10.4).** A node that
  follows some pools only has a lower bound on the current version's
  weight until it fetches the rest. It switches only when the rival's
  checked weight is strictly greater than the current version's full
  weight. Until then the rival waits, which is a lack of information,
  not a fork. A switch based on the current side's partial weight would
  void a batch in error.
- [ ] **B1.4 "Implied" means release-free only (G4.4).** SB 4.2 calls a
  batch implied when "nothing needs to release it", then says that with
  `allow_issuer` true the later batches are "worked out in full" but
  "each needs the issuer's release". Build two states:
  - **implied:** exists as soon as batch k−1 does;
  - **computed, waiting for release:** fields fixed by the series, but
    the batch exists only once signed.

  The series validity rule "`allow_issuer` false while its batches are
  not all implied" (G3.4) must then follow SB exactly. With no issuer,
  the fields must all follow **and** `max_batches` must be below
  2^64 − 1. A series with no issuer and no batch limit is invalid,
  because the design defines "every batch is implied" only for a finite
  `max_batches`. Don't add or drop a condition.
- [ ] **B1.5 The release message is `"PO-batch" ∥ batch_id` (G2.3,
  G31.3).** SB 6.5 says "a release signs under its own domain tag,
  PO-batch". Grey's example, `"PO-batch-v1"`, would be a tag the
  documents don't name. Use the design's tag:
  - the signed message is the 8 bytes `PO-batch` followed by the 32-byte
    batch_id;
  - the release is a Witness (policy, data) whose policy hashes to the
    issuer address in force, checked as in PoO 6.4, with this message in
    place of `"PO-witness-v1" ∥ tid`.

  This can't collide with a batch_id preimage, because that preimage
  always carries a series_id and eight serial fields, so it is longer
  than 40 bytes. It can't be read as a transaction witness either,
  because the tags differ. Record it as a decision and put it in
  encoding.md with vectors (G26.1).
- [ ] **B1.6 Re-check "extends the head" after a switch (G10.6).** A
  credit entry known by hash need not have its transactions checked
  again. Its validity depends only on its credit chain and its batch,
  both inside its hash. But pool entry rule 2 (TE 4.2) is about the pool
  history, so it is checked again for every credit entry the rival's
  pool entries include.
- [ ] **B1.7 Only held, checked objects carry weight (G9.2, G14.4,
  G15.5, G15.6).**
  - G9.2's list (pending credit entries, pending transactions, held batch
    versions) fits TE 4.4 and PoO 9 ("start at once"). But a pending
    object's layers count toward a pool history only once it is included
    (TE 4.4, G7.4).
  - Provisional layers are never kept, counted or forwarded (CH 5).
  - Stated entry weights and their cheap checks (G14.4) only order
    requests and discard bad hints. They never decide a verdict and are
    never added to a weight.
- [ ] **B1.8 `format_version` other than 3 (G3.1, G3.9).** SB 2 says "3
  for every series". Treat any other value as an unknown number that
  makes the series unreadable (PoO 16.7), as `ErrUnreadable` does today.
  Don't call it invalid. Record the reading.

## 2. Readings for the owner to confirm

- [ ] **B2.1 from(batch k) with rival later versions.** SB 7.2 and PoO
  10.1 write from(batch k) as weight(k) plus Σ weight(batch j) over every
  j > k "built on it". If two versions of batch k+1 are both built on
  version k, a literal sum adds both. Black recommends the reading that
  matches how pool histories are compared: from(batch k) = weight(k) +
  the from() of the heaviest version of batch k+1 built on it. That
  counts only the chain that would be selected (TE 5.1: a rival must
  out-weigh "everything the selected history has built"). Counting every
  version would let a cheap pile of rival versions of a later batch
  defend batch k. Either reading is deterministic, so neither is a hard
  fork, but the code must pick one. The default series never meets this,
  because its batches are implied, with one version each. **Ask the owner
  to confirm the heaviest-chain reading before step 4 is built.**

## 3. What Black will check in each step (adherence)

Each check names the document rule the code must match. "Exactly" means:
no condition added, none dropped.

### Series and batches (G3, G4, G5; SB, PoO 16)

- [ ] **B3.1** The 18 fields are in SB 2's order and types, always
  written, and `series_id = H("PO-series" ∥ definition)` (G3.1, G3.3).
- [ ] **B3.2** The invalid-series list is exactly SB 2's (G3.4): the
  zeros, max below min, neither open nor closed, rotation without an
  issuer, no issuer while not all batches are implied (B1.4), and the
  alias rules. In particular, **no rule** requires `issuer` to be zero
  when `allow_issuer` is false: SB says it is "read only when allow_issuer
  is true". Tools write zero there, and that is all.
- [ ] **B3.3** A series that is valid but costly is never called invalid.
  For example, `max_witness_size` with no limit (G3.5, G17.6), or a huge
  `pool_size` whose first head root costs `pool_size` hashes (AH, Cost).
  A node may decline to follow one through node policy, as
  `series_ceiling` does now. That is a choice of what to follow (PoO
  17.1), not a verdict.
- [ ] **B3.4** batch_id covers the ten fields in SB 3.1's order (G4.1).
  Batch checks are exactly SB 3.3 (G4.3), with the issuer rule per batch
  chain (B1.1).
- [ ] **B3.5** Serial rules hold, with an overflow check, before any
  multiplication by `pool_size` (SB 3.2, G4.3).
- [ ] **B3.6** Implied batches are worked out exactly as SB 4.2 lists, and
  still accept layers and travel (G4.4, G9.4, G15.8).
- [ ] **B3.7** pool_id, pool_root, credit_root and the 40-byte credit_id
  are as in SB 3.4 and TE 2 (G5.1 to G5.3). Every pool is full (G5.4).
- [ ] **B3.8** A transaction or entry for an unseen batch waits and is
  never called invalid (SB 8.2, G4.7). Waiting items are not forwarded
  (G15.9).
- [ ] **B3.9** Selecting a version needs strictly more from(batch k), and
  a tie keeps the version held (SB 7.3, G4.6). A switch voids the pools
  of k and of every later batch on the old version. There is no depth
  limit on a batch switch (SB 8.4, PoO 16.4).

### Transactions and entries (G6, G7, G8; TE 2 to 4, AE, AH)

- [ ] **B3.10** tid = `H("PO-tx" ∥ encode(credit_id, inputs, outputs))`,
  with witnesses outside it (TE 2.2, G6.1).
- [ ] **B3.11** Transaction checks are exactly TE 3's (G6.2): claims 5 to
  7, spends 5 to 8. A closed claim has one output of S to the claim
  address and one witness by that address's policy (PoO 6.4).
- [ ] **B3.12** Credit entry rules are exactly TE 4.1 (G7.2). The first
  credit entry holds the claim and nothing that spends it, so it is never
  empty. The nonce is always present (PoO 8: every entry has one). The
  hash includes `count` before the tids, as TE 2.6 and PoO 8.1 write it.
  AE's older formula leaves `count` out, and TE, the newer text, wins
  (G31.7).
- [ ] **B3.13** Pool entry rules are exactly TE 4.2 (G8.2), and the head
  tree is exactly AH: tags, depth, padding, the initial root, an empty
  entry repeating the root, exactly d siblings, and padding refused by
  position (G8.3, G8.6). The head root adds no weight.
- [ ] **B3.14** An invalid transaction voids its credit entry, which voids
  every pool entry that includes it. Nothing about an invalid entry is
  kept (TE 4.3).

### Layers and weight (G9, G10; TE 2.8, 5, PoO 9, 10)

- [ ] **B3.15** layer_hash = `H("PO-layer" ∥ level ∥ target ∥ nonce)`,
  with the level as one byte (0 to 3) and the nonce as u64. A layer is
  counted once by layer hash, and only at its own level (G2.2, G9.1).
  Every grinder, the GPU kernel included, gives the same nonce answer as
  the consensus hash. Black will rerun the Round 41 brute-force
  comparison on the new prefix (G9.5).
- [ ] **B3.16** own(m), own(p), pool history weight, weight(batch k) and
  from(batch k) are exactly TE 5 and SB 7.2, with B2.1's reading (G10.1
  to G10.3). Sums are exact whole numbers, so they can't overflow or
  round (SB 7.2).
- [ ] **B3.17** Every entry hash counts. No `entry_hash_credit` branch is
  left (G3.6).
- [ ] **B3.18** Selection uses only computed weight: no depth, no count of
  entries, no arrival order (PoO 10.2). Arrival order (G9.6) only orders
  requests (CH 6). The randomized model test and the P0 simulator
  scenario keep passing in their new form (G24.1).
- [ ] **B3.19** Switching sorts each transaction into unchanged, carried
  or void exactly as TE 5.4 and PP 6 say (G10.6, G26.3), with B1.6.

### Store, pending pool, wire and peers (G12 to G16)

- [ ] **B3.20** The log replays through the engine, so stored data is
  checked again on load (G12.1). An import is fully checked, batches
  included (G12.4, AH: "every import is fully checked").
- [ ] **B3.21** The pending pool's choices (first seen, not holding a
  spend of a pending output) are node policy. They never call a
  transaction invalid that TE 3 accepts (G13.1).
- [ ] **B3.22** Forwarding follows PoO 17.4 and FW: everything checked, on
  any branch, to every peer whose coverage includes it, and nothing
  unchecked or requested (G15.1, G15.2). PoO 17.8 puts this rule in the
  consensus tier, so Black reviews step 6.
- [ ] **B3.23** The chase's page limit (CH 5.4, G31.11) ends one chase
  with one sender and backs that sender off. It never stops a node from
  taking a heavier history it is given. A deep split stays reachable
  within the chase's max delay, as the owner ruled earlier.
- [ ] **B3.24** Nothing a peer states (HELLO, stated weights, the
  versions reply's per-version weight, peer points) changes a verdict
  (G14.4 to G14.6, G16, D186).

### Node policy, registries and tools (G17 to G22)

- [ ] **B3.25** Every new setting (G17.2) has a floor and a ceiling, and
  none can make a heavier valid history or batch version unacceptable.
  "Batch versions to hold" and K control memory only. A dropped version
  is fetched again when stated heavier (SB 8.3, PoO 10.4). G17.4's tests
  cover a deep batch switch and a deep pool switch.
- [ ] **B3.26** G17.1 makes following a credit hold the whole pool. That
  is stricter than PoO 17.1 allows and is fine as policy. A lighter
  per-credit mode, if built later, is a policy choice. It never changes
  which history is heaviest (AH).
- [ ] **B3.27** A batch from a registry, an issuer site, an import or the
  node's own computation is checked in full like one from a peer (SB
  8.2, G18.1).
- [ ] **B3.28** Wallet thresholds, receiver numbers and settlement levels
  are reads and habits, never rules (G10.8, G19.4).

### Built-in series, vectors and docs (G25 to G27)

- [ ] **B3.29** The default series matches the owner's Q3 answer
  exactly, and the testnet is the same series under H(id ∥ "test")
  (G25.1, G25.2). The quick testnet lists no hashlock type (Q6). Every
  pinned id comes from a real build (G25.4).
- [ ] **B3.30** Vectors cover every hash in G26.1, plus the release
  message (B1.5), and a frozen digest replaces `TestByteFormV1Frozen`
  (Q1).
- [ ] **B3.31** `docs/consensus-audit.md` is rewritten against these
  documents, keeping the owner's rulings: no depth limits, no size cap
  every peer would hit, no deep-fork PoW (G27.1). In `docs/decisions.md`,
  superseded decisions are marked, never deleted: D76 before the tag,
  D221 and D228's "stays in the code" (G27.5).

---

## 4. Section 31: Black's review of the gaps

| Id | Black's view | Action |
| --- | --- | --- |
| G31.1 | **No loss found.** The Batches addendum is superseded by SB (MAP: "Mint Series Fixed and Variable Supply" maps to SB). Black checked each decision MAP lists for the addendum against SB: one structure and the same fields for every series, supply as settings, each batch's pool count, serial ranges, issuer and claim address, a closed batch's single claim output, rotation per batch, batch layers that must be strictly beaten, and credit_id. Each is in SB 1 to 7. | None. If Grey wants it on record, a link to the artifact can go in the README |
| G31.2 | **Doc gap only.** RT's tag table is incomplete, but TE, SB and PoO give every missing tag in full (`PO-layer`, `PO-tx`, `PO-address`, `PO-series`, `PO-witness-v1`), and none contradicts another. | Code follows TE, SB and PoO. Suggest an RT update to the owner, no rush |
| G31.3 | **Settled by SB 6.5's wording:** see B1.5. | Record the decision. No new tag |
| G31.4 | **Not a consensus gap.** The rule is stated (SB 8.1, PoO 17.1: full weight, never cut short). How a node gets the data is ordinary fetching of pool histories, which is protocol and policy. A node lacking it only lacks information. | Q8 with B1.2 and B1.3 |
| G31.5 | **Node policy, open in CH 15.** Any chase for a rival batch version may only order and pace fetches. It must end by selecting on computed from(batch k). | Grey may design it as policy. Black reviews it in step 6 |
| G31.6 | **By design, not a gap.** SB says nothing in the definition marks a test series. | Q9 |
| G31.7 | **Needs a written byte form, not an owner decision.** TE and PoO put `count` in both entry hashes but give no width. Pick one with the other encodings, write it in encoding.md, and freeze it with vectors. Note that AE's credit entry formula has no `count` (B3.12). | Black checks the width in step 3's PR |
| G31.8 | **Agree with Grey.** PoO 16.1 says "one exact byte form" for every series, and SB fixes one `format_version`. The PoO 7 sentence means the protocol's form, as named by the series' format version. | Doc wording only |
| G31.9 | **Not a contradiction** (see Q6). Hash lock is only an illustrative type in PoO 6.2, and PoO 20.4's lockbox uses 2-of-2 thresholds. The owner's "no hashlock" settles the code. | None for consensus |
| G31.10 | Cosmetic. | None |
| G31.11 | **Agree with Grey:** see B3.23. The open "depth limit" in MAP and CH 15 is the chase's page limit, which ends one chase. It may never become a limit on selection. | Keep as today |
| G31.12 | Cosmetic. The meaning is clear and matches SB 4.2. | None |

---

## 5. What Black found nothing to object to

Every other item in Grey's list matches the documents as written:
- the renames (G1);
- the tags (G2.1, G2.4, G2.5);
- the store, pending pool and wire shapes (G12 to G14), apart from B1.7
  and B3.24;
- peers, registries, wallet, grind, bounty, RPC, CLI, GUI and the
  simulator (G16, G18 to G24);
- the unchanged and out-of-scope lists (G29, G30).

These don't decide validity, weight or selection. They are still checked
for the hard-fork rule (no setting refuses a heavier history) when each
step lands.
