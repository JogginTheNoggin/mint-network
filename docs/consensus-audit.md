# Consensus audit

## Summary

This is a read-only audit of every rule in the code that decides whether a
Credit-series object is valid, how much it weighs, and which history or
batch version a node selects. It also covers the node policy that decides
what a node holds and how soon it learns of a heavier history. It replaces
the 2026-10-30 audit of the single-ledger design (step 9, S9-16, G27.1;
decision D438). The earlier audit's items C1, C2 and G1 to G6 were all
decided and closed by D115 to D121. Its ruling text and its P0 test are
kept here.

The audit reads `main` at `34e8c2f` against the Credit-series design
documents in `knowledge/`:

- *Credit-series: Proof of Ownership*, the main document (PO)
- *Series and Batches* (SB)
- *Transactions and Entries* (TE)
- *Pools and Portions* (PP)
- the head root and entries-and-layers addenda
- *Chasing Heavier Histories* (CH)
- *History Data*
- *Forwarding*
- *Node Policy* (NP)

Each rule is put in one class:

- **(a) From the documents.** The rule is written in them.
- **(b) A necessary concretization.** The documents leave a detail open,
  such as a byte form, a hash label or a number width, and the code fills
  it in without a new idea. The decision that chose it is cited.
- **(c) New.** Nothing in the documents asks for it.

Node policy is kept apart from these three. A **grey zone** item is node
policy that could change which history a node ends up selecting, or a
place where two documents differ.

**Result.**

- Every validity, weight and selection rule in the code is class (a) or
  (b). **No class (c) rule was found.**
- No size cap remains that every peer would hit, no depth limit, and no
  extra work asked of deep forks.
- Every node policy setting delays, paces or narrows what a node follows.
  None can make a heavier valid history unacceptable, and each bounded
  setting has a floor and a ceiling.
- Four grey-zone notes are listed for Black. None needs a code change:
  - CH's depth limit, which the owner overruled and the code does not
    build.
  - The tie order among several new rivals.
  - The model from before the Credit series: gone under the owner's
    "Credit-series only" rule (D596), between nodes since CO-02 (D599)
    and inside a node since CO-12e (D625). A rival claim is built on the
    credit path (S9-28, D522).
  - PO 17.8's forwarding tier, carried from the first audit's G5.
- The P0 scenario still passes under its test names. Conditions C5, C7,
  C9 and C12.3 still hold. C37 to C45 and C47 are met. Where each is tested is
  listed below.
- **C46 (Black, R77 D) is fixed in R78 A (D445 to D449); Black
  confirms it in R78 D.** For an *implied* series, the built-in default,
  testnet and quick testnet series included, the credit path had no pull
  or answer: only pushes carried it, so a node that missed the pushes
  never took a heavier credit-path history its peers held (S9-25). The
  credit path's pulls and answers now read one home over both kinds of
  series (D445), and an implied series' pool items are kept over a
  restart (D448). "The chase and catch-up" below now holds for both.
- **C47 (Black, R79 D) is met (D496, D497; Black R80 D).** A paced
  versions check asks every peer of a series with batch versions about
  each forked batch number in rotation, and a stale or refused batch
  layers ask is asked again, so a lost push is found. A restarted peer is
  weighed at once when it pushes a tip this node holds (D510).
- **No pool-wide data travels between nodes (CO-02, D599).** S9-04
  (D512) first narrowed the pool-wide pushes; CO-02 stopped sending,
  taking and answering every pool-wide type. The chase and catch-up of a
  credit series run on the credit path, and a rival claim is built there
  (S9-28), so C9 holds on the credit path alone (Black, C49).
- **A rival claim is built on the credit path (S9-28, D522 to D524).**
  `poon claim -parent` builds a credit entry holding the claim on the
  credit's root and a pool entry naming it on an earlier pool entry. Both
  are pushed and passed on as types 15 and 16, and a node that connects
  later asks for them, so C5, C7 and C9 hold for it on the credit path
  alone. It adds no rule: the items are checked as any peer's, selected
  once heavier, kept while lighter, and ties follow D248 and D257. Grey
  zone 3 below.

The audit changed no code.

Decisions are cited by number. Entries up to D530 are archived (except
the GUI team's step 9 entries), and you reach them through the indexes in
`docs/decisions.md`:
[D1 to D346](decisions.md#index-of-archived-entries-d1-to-d346),
[D347 to D355](decisions.md#index-of-archived-entries-d347-to-d355-step-7),
[D356 to D424](decisions.md#index-of-archived-entries-d356-to-d424-step-8)
and [D425 to D530](decisions.md#index-of-archived-entries-d425-to-d530-step-9).
The GUI team's step 9 entries and D531 onwards are full entries in
[decisions.md](decisions.md).

## The owner's standing rulings

These come from the owner's decisions of 2026-10-31 on the first audit and
are recorded as D115 to D117 and in [AGENTS.md](../AGENTS.md#rules). They
bind every rule and setting below.

| Ruling | What it means here | Where it is recorded |
|---|---|---|
| No consensus rule outside the design documents | A rule that decides validity, weight or selection must come from a design document or be a concretization of one. A new one needs the owner's approval first | D115, AGENTS.md |
| Node policy may never make a heavier valid history unacceptable | See the test below | D115; NP's summary says the same |
| No depth limits, not even as node policy | No switch, chase, walk, sweep or prune may stop at a depth. The main document wins over CH's depth limit (grey zone 1) | D116; first audit G3; SB 8.4; NP 3 ("switching is never limited by depth") |
| No size cap every peer would hit | No count or byte cap on an item every node would refuse. Large items travel in parts, and node policy may only pace how many bytes are put together at once | D117 (items in parts), D337 and D338 (credit items in parts) |
| No proof of work asked of deep forks | A deep rival is weighed like any other. Nothing asks it for extra work beyond the design's own weight rule | D111 left it to the owner, D115 refused it, and the first audit records that it is not built |
| Hard fork | Nodes with the same information disagree on which history (or batch version) is valid or heavier. A lack of information, or slowness, is not a hard fork | First audit; Black R76 D, amendment 6 |

**What "unacceptable" means, so every setting can be tested against it:**
if a valid history heavier than a node's selected history, or a batch
version heavier after its fork than the selected one, is served by any
peer the node can reach, the node takes it in and selects it in the end,
whatever its settings. Node policy may decide when, how fast, from whom and
in what order. It may never refuse such a history for good, and no limit
may be one that every peer would hit.

## Rules by area

### Series and the definition

| Rule | Class | Where | Note |
|---|---|---|---|
| The definition has 18 fields, format version 3: alias, hash, `supply_per_credit`, pool size, the two minimum strengths, policy types, key algorithms, `max_witness_size`, pool limits per batch, `max_batches`, the four `allow_` flags and the issuer | (a) | `pkg/series`, D235 | SB 2 |
| `series_id = H("PO-series" ∥ definition)`. A test series' id is `H(series_id ∥ "test")` | (b) | D235, D221 | SB leaves the byte form and labels open. The test mark lies outside the definition |
| A format version, hash or algorithm number this node lacks makes the series unreadable, not invalid | (a) | `series.ErrUnreadable`, D235 | SB 2 (B1.8) |
| With no issuer, every batch is implied and `max_batches` is finite, so the series is fixed | (a) | D235 | SB 4.2 (B1.4) |
| The series' settings (pool limits, minimum strengths, witness ceiling) apply to every node that follows it | (a) | `pkg/series`, D170 | NP 3. There is no network-wide size limit beyond the series' own (D170) |

### Batches, releases and versions

| Rule | Class | Where | Note |
|---|---|---|---|
| `batch_id = H("PO-batch" ∥ series_id ∥ fields)`: serial from 0, previous batch_id, pool count, pool and credit ranges, next issuer, claim address | (b) | D235 | SB 3.1. The byte form and label are concretizations |
| A release is the batch with one witness by the issuer in force over `"PO-batch" ∥ batch_id`, never valid as a transaction witness | (a) | `series.ErrRelease`, D235 | SB 3.3 (B1.5), SB 6 for rotation |
| Implied batches follow from the chain. With an issuer, batch 0 is implied and every later batch needs a release | (a) | D235, D236 | SB 4.2 |
| A batch whose previous is not held waits, never invalid | (a) | `series.ErrBatchWaiting`, `batchver.ErrOrphan`, D280 | SB 8.2 |
| A rival version of a held batch is checked against its own chain and held, never refused as another version | (a) | `Series.Version`, `seriesver`, D260, D263, D266 | SB 7.3, 8.3. Lifted Black's C1 |
| Pool ids and every pool-id check follow the batch version of the history judged. An item of a version not selected is another history, never invalid | (a) | `creditpool.OtherHistory`, D260 | SB 3.4, Black's C4 |
| `TestExplicitChainSB9` is SB 9's worked example | (a) | `pkg/series` | |

### Pools and credits

| Rule | Class | Where | Note |
|---|---|---|---|
| `pool_id = H("PO-pool" ∥ batch_id ∥ k ∥ k·P ∥ (k+1)·P − 1)` | (b) | D235 | SB 3.4, PP 2.3. The label and widths are concretizations |
| A pool whose fields break the rules, or whose range falls outside its batch's, is invalid | (a) | `pkg/series` | SB 3.4 |
| `credit_id = pool_id ∥ serial`, joined and not hashed, starts a transaction body. The pool must be the one that holds the serial | (a) | `series.CheckCredit`, `ErrWrongPool`, D241 | TE 2.1, PP 2.2 |
| A serial whose batch this node lacks waits (`ErrWaiting`), never invalid | (a) | `pkg/series`, D241 | SB 8.2 |

### Transactions

| Rule | Class | Where | Note |
|---|---|---|---|
| tid = `H("PO-tx" ∥ body)`, witnesses outside the body | (b) | D238, D3 | TE 3. The label is a concretization |
| At least one output; amounts of at least 1 unit; no two outputs to one address; no input listed twice | (a) | `tx.CheckForm` (`ErrNoOutputs`, `ErrZeroAmount`, `ErrRepeatedAddress`, `ErrRepeatedInput`) | TE 3 |
| A claim has no inputs, and its outputs add up to the credit's supply | (a) | `tx.ErrClaimSupply` | TE 3 |
| A claim on a closed batch has exactly one output paying the whole supply to the batch's claim address | (a) | `tx.ErrClosedClaim`, D238 | TE 3, SB 5.3 |
| A claim only on an unclaimed credit; a spend only on a claimed one, of unspent portions of the same credit | (a) | `ErrAlreadyClaimed`, `ErrNotClaimed`, `ErrMissingInput`, `ErrWrongCredit` | TE 3, PP 3.1. Spent and unspent are properties of a history (PP 3.1) |
| Outputs add up to the inputs | (a) | `tx.ErrConservation` | TE 3 |
| Amounts are 64-bit, and a sum that overflows is refused | (b) | `tx.ErrOverflow` | No valid transaction overflows, since the supply fits |
| No cap on the number of inputs, outputs or witnesses beyond what the bytes received can hold | (a) | D117 | TE sets none. The first audit's C2 was refused |

### Witnesses and address policies

| Rule | Class | Where | Note |
|---|---|---|---|
| An address is `H("PO-address" ∥ policy)`. A witness signs `"PO-witness-v1" ∥ tid` | (b) | D238 | Proof of Ownership 6. The labels are concretizations |
| The policy must hash to the address, use a type and algorithms the series allows, then be satisfied | (a) | `policy.Registry.Check` | Proof of Ownership 6.4, cheap check first |
| One witness per input in order, each satisfying its portion's address | (a) | `tx.ErrWitnessCount`, `ErrWitness` | TE 3 |
| A witness is at most the series' `max_witness_size`. Each algorithm's exact sizes and each type's bounds hold, with no network-wide limit | (b) | D170 (replaced D81's limits) | Proof of Ownership 6.2 asks every type to declare its bounds |
| Threshold: 1 to 16 distinct keys, exactly K signatures, increasing indices. ECDSA signatures with low s only | (b) | D7, D81 | Type bounds and one encoding per signature (6.3) |
| The default series and its testnet allow threshold addresses only | (a) | D228 | A series choice (owner). The hashlock type stays in code for other series |

### Credit entries

| Rule | Class | Where | Note |
|---|---|---|---|
| `credit_root = H("PO-credit" ∥ pool_id ∥ credit_serial_id)`. `credit_entry_hash = H("PO-credit-entry" ∥ pool_id ∥ credit_serial_id ∥ previous ∥ count ∥ tids ∥ nonce)`, count a u32 | (b) | `pkg/credit`, D238 | TE 2.6. Labels and widths are concretizations |
| Every transaction names this credit, in ascending tid order. None spends a portion another of the entry creates, and no two spend the same portion | (a) | `credit.ErrOtherCredit`, `ErrOrder`, `ErrDependent`, `ErrConflict` | TE 4.1 |
| The first entry of a credit holds its claim and nothing else. No claim after it | (a) | `credit.ErrFirst`, `ErrLateClaim` | TE 4.1 |
| The entry hash meets the series' minimum entry strength | (a) | `credit.ErrWeak` | TE 4.1 |
| A credit entry's validity depends only on its credit's chain before it. It is checked once and is valid in any pool history where it extends its credit's head | (a) | `creditchain`, D248, D251 | TE 4.1, TE 5.1 (credit entries can be copied) |
| A previous not held is missing data, fetched and never invalid | (a) | `creditpool` `Missing`, D254 | Black's C7 |
| `TestWorkedHistoryOneCredit` is TE 6's worked history | (a) | `pkg/credit` | |

### Pool entries and the head root

| Rule | Class | Where | Note |
|---|---|---|---|
| `pool_root = H("PO-pool-root" ∥ pool_id)`. `pool_entry_hash = H("PO-pool-entry" ∥ pool_id ∥ previous ∥ count ∥ hashes ∥ head_root ∥ nonce)` | (b) | `pkg/poolentry`, D238 | TE 2.7. Labels and widths are concretizations |
| The pool entry is for this pool, and previous is the pool entry it extends | (a) | `poolentry.ErrWrongPool`, `ErrPrevious` | TE 4.2 |
| Credit entries of this pool's credits only, one per credit, ascending by `credit_serial_id`, each extending its credit's head | (a) | `ErrNotInPool`, `ErrOrder`, `ErrNotHead`, `ErrCreditCount` | TE 4.2. At most one per credit, so no more than the pool's credits (`ErrCreditCount` follows from the rule) |
| `head_root` is the head root after its credit entries. The tree has fixed depth d, with leaves `H("PO-head-leaf" ∥ pool_id ∥ credit_serial_id ∥ head)`, padding `H("PO-head-empty" ∥ pool_id)` and nodes `H("PO-head-node" ∥ left ∥ right)` | (a) and (b) | `poolentry.ErrHeadRoot`, `heads.go`, D238 | Head root addendum, PP 4.4. The labels are concretizations |
| A head proof holds exactly d siblings and leads to the head root | (a) | `poolentry.ErrSiblings`, `ErrProof`, D375 | PP 4.4 (one fixed shape) |
| The entry hash meets the series' minimum entry strength | (a) | `poolentry.ErrWeak` | TE 4.2 |
| A pool entry naming a credit entry not held is missing data, never invalid | (a) | `poolentry.ErrMissing` → `creditpool` `Missing`, D254 | Black's C7 |

### Layers at four levels

| Rule | Class | Where | Note |
|---|---|---|---|
| `H("PO-layer" ∥ level ∥ target ∥ nonce)`, level 0 batch, 1 pool entry, 2 credit entry, 3 tid. Any other level is unreadable | (b) | `layer.Leveled`, D238 | TE 2.8, entries-and-layers addendum. The form, label and 8-byte nonce are concretizations |
| A layer below the series' minimum layer strength is not counted | (a) | `pkg/tally`, D245 | TE 5 |
| A layer counts once by its hash, at its own level, and only while its target is held at that level | (a) | `pkg/tally`, D245, D254, D257 | TE 5, G9.2 |
| A tid's layers are found by tid, so they follow the transaction into any credit entry that includes it | (a) | D245 | TE 5.1, G9.3 |
| A target held several ways keeps its layers until the last holder lets go | (a) | `Tally.Hold`, `Release`, D246, D248 | Black's C5 |
| An uncounted layer, a `Missing` item or a `Deferred` item never goes on a seen or known-bad list | (a) | D256 | Black's C8. Otherwise arrival order could make two nodes weigh the same history differently |

### Weight

| Rule | Class | Where | Note |
|---|---|---|---|
| A layer or entry hash of strength s weighs 2^s, in exact big integers | (a) and (b) | `pkg/weight`, D10 | TE 5. Arbitrary precision is a concretization |
| Every entry hash weighs: own weight is 2^strength of its hash plus its layers | (a) | D235 (G3.6) | TE 5 |
| own(m) = layers on m + m's hash weight + layers on each tid in m. own(p) = layers on p + p's hash weight + own(m) of each credit entry p includes. A pool history weighs the sum of own(p) | (a) | `pkg/tally`, D245 | TE 5. Term for term (Black R5 D) |
| A pending credit entry adds to a pool history only once a pool entry includes it | (a) | D245 (G7.4) | TE 5 |
| A batch version weighs its batch layers plus the selected history of every one of its pools, followed or not | (a) | `batchver.SetPools`, `seriesver`, D257, D263 | SB 7.2, SB 8.1. Black's C9 |

### Selection and switching

| Rule | Class | Where | Note |
|---|---|---|---|
| A pool's selected history changes only to one with strictly more weight after the fork. On a tie the held history stays. No depth limit | (a) | `pkg/poolhist`, D248 | TE 5.1, PP 5.3 |
| Among several rivals that each beat the selected one, the heaviest in total, then the lower tip hash | (b) | D248 | See grey zone 2 |
| A batch version is selected by from(batch k): a held chain only when strictly heavier after its fork, a tie keeping the held chain, then the heaviest total and the lower tip id. No depth limit: a rival of batch 0 is weighed like any other | (a) and (b) | `pkg/batchver`, D257 | SB 7.3. The tip-id order is the same reading as D248 |
| A pool switch rolls the head table back to the fork and forward along the rival, rechecking each included credit entry against its credit's head | (a) | `poolhist`, D248 | TE 5.4, PP 5.2 (B1.6) |
| A switch sorts the displaced transactions, in old order, into unchanged, carried or void | (a) | `Sort`, D248, D381, D414 | TE 5.4, PP 6.1, 6.2 |
| A batch switch replaces the pools of the batches moved out and voids their transactions. Stores are set aside, never deleted | (a) | `node.switchVersions`, D270, D271 | SB 7.4 |
| The running chain is the one the versions select (`Holder.Tip`, full weight). The switch is never decided on batch layers alone, and no switch, switch-back or fork-depth limit applies | (a) | D270, D274 | SB 7.3, Black's C13 and C14 |
| A version's pool items survive a restart, so a restart weighs what the process before it did | (a) | D274 | G12.1. `TestC14PoolWeightSwitchSurvivesRestart` |
| The same items in any order give the same selection | (a) | D344, D423 | CH 6.1. `TestStep6OrderIndependence` |

## The chase and catch-up

None of this decides validity or weight. It decides whether a node can
always reach a heavier history. Every piece is node policy that must
delay and never refuse. Each line names the condition that holds it to
that.

| Mechanism | What keeps a heavier history reachable | Where |
|---|---|---|
| Missing data | A previous, a named credit entry or a batch not held is fetched, never invalid. Its layers are asked again (C7) | D254, D278, D280 |
| Roll costs | The revert budget only delays. Over it an item is `Deferred` and kept for the chase. A spend larger than the whole budget passes in an empty window. Work-checked fetches are uncharged (C6) | D254, D296, D297 |
| Dropped and waiting versions | A dropped version stated heavier is taken again. A waiting rival asks for its previous batch. No repeat count silences a heavier chain's peers. Prune keeps any version heavier after its fork (C12) | D330 to D336 |
| Unknown and indexing items | An item `Unknown` only because a held version's pools aren't indexed yet is never junk. It is indexed on demand (C10, C11) | D264, D273 |
| Extension pages | Paged with no cap, each page asked again while the chase lasts, a page waiting for its items however they come | D339, D342, D347 |
| The regular check | A chase per peer and pool that nothing ends but catching up, or the peer going (C29). Every pool of rival versions is weighed, held or followed or not (C13.2, C3) | D342, D344, D345 |
| Walks past the ask bound | A walk stopped at `maxAsked` goes on from the regular check until placed or shown lighter, on every path (C43) | D408, D409 |
| The sweep | Every followed pool of the held versions is weighed each round from a wrapping cursor, past `maxTips` and `maxUnplaced` (C44) | D417, D418 |
| Paces | Request and ask paces, and the retake hold-backs, delay only. Each wait ends within one window | D313, D335, D336 |
| The versions check | Every peer following a series with batch versions is asked, paced and in rotation, about each forked batch number while it is forked; a stale or refused batch layers ask is asked again, doubling to a fixed wait, never dropped (C47) | D496, D497 |
| A restarted peer | A peer that pushes a pool entry this node holds is weighed for that pool at once, once per connection; a heavier answer starts the chase and the layered refetch, and a same-tip different-weight answer brings the history with layers. Layered searches go back a segment at a time and a clean one is not repeated on a reconnect for the same stated weight | D510, D511 |
| The credit path alone | The chase and catch-up of a credit series and a rival claim run on the credit path (D522, D523); the types of the model from before the Credit series are ignored like unknown types since CO-02 (D599), and nothing of that model is left in a node since CO-12e (D625) | D503 to D505, D522 to D524, D599, D625 |
| Large items | Credit items too large for a frame travel in parts, charged as they come. Parts past memory go to disk, never refused for size | D337, D338 |
| Implied series | Yes, from R78 A: every credit-path pull and answer (connect tips, weight, extension, credit and layer asks, the regular check, the C44 sweep, the C43 unplaced walk) reads one home over implied series and batch versions (`engine.PoolHome`, D445); an implied series' pool items are kept over a restart and replayed fully checked (D448); a held tip's missing layers are asked again (D447). Before R78 A an implied series took the credit path only from pushes | Black R77 D, C46; S9-25; `TestC46*`, `TestS925*`, C43, C44 and S8-19 joins on both kinds |

## Node policy

What a node follows, holds and builds. Each bounded setting has a floor and
a ceiling, and the whole-step test runs at both ends
(`TestStep8WholeStepAtEveryFloorAndCeiling`). The right-hand column says
why the setting cannot make a heavier history unacceptable.

| Setting or choice | What it changes | Why it can't refuse a heavier history | Where |
|---|---|---|---|
| Follows: issuer, series, `except`, batches by number, pools, credits | Which pools the node holds and announces | Every version is still weighed through every one of its pools (C9, C13.2). A batch is read from the selected version each time | D323, D349, D350, D421; NP 5, SB 8.1, PP 9.1 |
| One budget for batch follows | Batches named by number share 4,096 sections less the other sections, in the order named. A batch past it isn't followed and is named | Only what is followed changes. Rivals of an unfollowed batch are still weighed, and there is no depth limit. The fixed wire limit stands in for a floor and ceiling | D427, D435 (C45) |
| Coverage trimmed at 4,096 | The node announces the first 4,096 sections | Cut pools stay followed, indexed and swept (C44). The node never refuses to start | D428 |
| `credit.keep_versions` (floor 2) and `p2p.top_k` | How many inactive versions and histories are kept | Prune always keeps the selected chain and any history or version heavier after its fork. A dropped one is fetched again when stated heavier | D351, D354; Black's C9.3, C12.4 |
| `credit.max_pending`, pending per credit, `credit.pending_age_seconds` | How many pending credit entries are kept, and for how long | Pending entries count for nothing in selection. One let go is taken again as new, or fetched when a pool entry names it. The age bound runs on a timer, never Prune (C35, C12.3) | D351, D352 |
| `credit.pending_tx_per_credit` | Pending transactions held per credit | Nothing that checks or selects reads it. A peer's credit entry holding a refused transaction is still taken (B3.21). Included, dropped and carried-back transactions are mirrored (C37) | D357, D359 |
| Building (`build` section, rival rule) | Which credit entry the node's own builder includes on a head | Owner-blind: held pending payments first, then transaction count, then first seen. An empty entry never beats a paying one. Own items get no advantage, and a heavier peer history still wins (C38, C39, C40) | D360, D363, D366, D367, D369 |
| `credit.proof_window` (1 to 1024) | How far back the view token reaches for head proofs | It bounds a read only. Proofs check what they can offline and name what they don't check (C41) | D375, D376 |
| Settle time | How long a switch waits before it acts | It delays a switch, never prevents one | D280 |
| Outside batch sources and the registry batch file | Where batches come from besides the network | Each batch is checked as if from a peer. A refused file costs no address | D353, D354 |
| Accepted series | Which series the node knows | Not a ledger rule. It decides which series a node takes part in | NP 6 |
| Layer floor on the node's own grinder | Which of its own layers it keeps | Only its own layers. Peers' layers are counted by the series' minimum | D118 |

## Grey zone and document differences

1. **CH still describes a depth limit.** *Chasing Heavier Histories* 5.4
   stops a chase after a set number of pages without the common entry, and
   its tables list "depth limit" with the other defaults. NP 3 and SB 8.4
   say switching is never limited by depth, and the owner ruled that there
   are no depth limits, not even as node policy (first audit G3, D116).
   The code builds no depth limit: a walk stopped at `maxAsked` goes on
   until placed or shown lighter (C43, D408). This is a
   difference between documents, not code against a design document.
   Changing CH is the owner's call.
2. **The order among several new rivals.** TE 5.1, SB 7.3 and PO 10.3
   keep the held history on a tie, and PO 17.8 puts "how exact ties are
   treated" in the consensus tier. The code keeps the held history on
   every tie. When several rivals each beat the held history and tie with
   each other, none of them was selected first, and PO 10.3 says the
   protocol does not choose between equal histories. There `poolhist` and
   `batchver` take the lower tip hash (D248, D257), and NP 9 lists how a
   node settles such ties as node policy ("Expected: first come, first
   served"). The choice applies only among rivals that are all strictly
   heavier than the held one, never keeps a lighter history, and changes
   no weight. Nodes that hear of equal histories in different orders may
   hold different sides, as PO 10.3 and NP 12 already allow, until work
   breaks the tie. So it cannot make a heavier history unacceptable or
   split nodes on which history is heavier. It is recorded as a reading
   of an open choice, for Black to confirm, not as a new rule.
3. **The credit path alone (closed).** The node builds, works and
   selects on the credit path only. A rival claim is a credit entry and a
   pool entry (S9-28, D522), pushed, passed on and asked for like any
   credit-path item (D523,
   `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`,
   `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers`). The retired
   types 11 to 13, 20 to 28 and 40 to 54 are ignored like unknown types
   (CO-02, D599), and the last of the older model inside a node went with
   CO-12e (D625). C5 and C7 hold on the credit path; the P0 tests'
   credit-path forms are in Black's CREDIT-ROUND-90D table and below.
4. **PO 17.8 puts forwarding in the consensus tier.** The main
   document's table of where each rule belongs still lists "forwarding
   every transaction, entry, batch and layer a node has checked, whatever
   branch it is on" with the protocol rules. *Forwarding* and *History
   Data* make requested data never passed on, and let budgets, the seen
   list and paces drop data unchecked. The code follows those later
   documents (D282, D284, D286). This is the first audit's G5, still a
   difference between documents. Forwarding decides how soon a node
   learns of something, never what it selects, so it cannot make a
   heavier history unacceptable.

## No class (c) rules

These were looked for and not found:

- A count or byte cap on a transaction, credit entry or pool entry beyond
  what the design and the series set. `ErrCreditCount` follows from one
  entry per credit.
- A depth, length or fork-age stop on a switch, walk, chase, sweep or
  prune.
- Extra work asked of a deep rival.
- A known-bad or seen listing of a valid object.
- A check whose result depends on arrival order.

## The P0 scenario and the conditions that still apply

The rule behind this audit had one guard test from the first audit,
`TestHeavierHistoryAlwaysReached` with `TestHeavierHistoryHuge` (once
`TestHeavierLedgerAlwaysReached` and `TestHeavierLedgerHuge`, D233): a
node must end up on a heavier valid history that forks deeper than the
revert budget, splits deep, holds a long run without layers and holds
items sent in parts, at the default settings and the tightest. They ran
the pool-wide path and went with it in CO-02 (D599). Their credit-path
forms now guard the rule:

- `TestC43EmptyNodeTakesAHundredThousandBareRun`
- `TestC43HeavierRivalFromThePoolRootIsSelected`
- `TestC16DeepRivalIsWalkedBack` and `TestOrange074DeepRival` (a rival
  forked deeper than one answer, and a deep split, walked back and taken)
- `TestS613ItemsTooLargeForAFrameCrossInParts`
- `TestStep8WholeStepAtEveryFloorAndCeiling` (every bounded step 8 setting
  at its floor and its ceiling, with C43 and C44 joined)
- `TestC50BundleSettingsCannotRefuseAHeavierCreditHistory` (every bounded
  setting at its floor and its ceiling, RED-043 on the credit path) and
  `TestC50HeavierWhateverTheHelloClaims` (D186 term 3)
- `TestRivalBatchScenario` (`pkg/sim`: an issuer's rival batch, every node
  ends on the heavier version)

In `pkg/sim`, which AGENTS.md names as the place of the P0 scenario, the
same rule is guarded on the credit path by
`TestC51PartitionEndsOnTheHeavierSide` (two sides grow apart and rejoin,
and every node ends on the heavier side, at the default node policy and
at the tightest, `nodepolicy.Tightest`; C51, CO-10, D623), which replaced
the pool-wide `TestPartitionScenario` and `TestLongPartitionLargerNetwork`,
and by `TestRivalBatchScenario`.

| Condition | What it holds | Status | Tested by |
|---|---|---|---|
| C5 | A target is forgotten only when nothing held includes it | holds | `TestPendingTidKeepsLayersWhileIncluded`, `TestCopiedCreditEntryKeepsLayersWhenRivalPruned` (`pkg/poolhist`), `TestReleaseForgetsAtTheLastHolder` (`pkg/tally`) |
| C7 | Anything pruned is fetched again, with its layers. Missing data is never invalid | holds | `TestC7MissingDataIsFetchedNotRefused`, `TestC7PrunedRivalIsFetchedAgainWithItsLayers` (`pkg/creditpool`); a rival claim on the credit path, `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers` (`pkg/p2p`, S9-28, D523) |
| C9 | A version weighs every one of its pools, and every version stays reachable | holds | `TestC9RivalOfBatch0HeavierThroughLaterPoolsIsSelected`, `TestC9PrunedVersionShownHeavierIsFetchedAgain` (`pkg/seriesver`), `TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain` (`pkg/batchver`), `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected` (`pkg/p2p`) |
| C12.3 | No repeat count silences a heavier chain's peers. A dropped pending entry sent again is not charged as a repeat | holds | `TestBlue093AgedPendingEntriesGoOnTheTimerAlone` (`pkg/creditpool`, `pkg/node`), `TestC121cAWalkAnswerOfADroppedVersionStartsAVersionsAsk` (`pkg/p2p`) |
| C37 | The pending set per credit mirrors included, dropped and carried-back transactions. The age bound runs on the timer, never Prune | met (BLUE-094, D359) | `TestBlue094ASwitchCarriesATransactionBackToTheSet` (`pkg/engine`), `TestBlue094TheTimerLetsAgedPendingTransactionsGo` (`pkg/node`) |
| C38 | The builder ranks by transaction count, then first seen. Owner-blind | met (BLUE-095, D363) | `TestBlue095WhatAnEntryCarriesDecidesNotWhoseItIs`, `TestBlue095AHeavierHistoryNamingTheEmptyEntryStillWins` (`pkg/engine`) |
| C39 | Held pending payments first, then count, then first seen | met (BLUE-096, D366) | `TestBlue096HeldPaymentsDecideNotWhoseEntryItIs`, `TestBlue096AHeavierHistoryNamingTheSelfTransferStillWins` (`pkg/engine`) |
| C40 | An empty entry never beats a paying one under any rule | met (D369) | `TestC40AnEmptyEntryNeverBeatsAPayingOneUnderAnyRule` (`pkg/engine`) |
| C41 | A head proof check says what it did not check, and the proof window bounds only the view token | met (BLUE-097, D376) | `TestBlue097ProofCheckNamesWhatItDidNotCheck` (`pkg/cli`), `TestBlue097TheViewTokenIsServedWithinTheProofWindow` (`pkg/rpc`) |
| C42 | The margin read gives the same rival and count in linear time, with no cap or depth stop | met (BLUE-098, D398) | `TestBlue098ManySiblingRivalsReadInLinearTime` (`pkg/poolhist`) |
| C43 | A walk stopped at the ask bound goes on until placed or shown lighter, on every path (with the pool-wide types on and off until CO-02; on the credit path alone since, D605) | met (D408, D409) | `TestC43EmptyNodeTakesAHundredThousandBareRun`, `TestC43HeavierRivalFromThePoolRootIsSelected`, `TestC43PushedTipOfAnUnheldPoolIsTaken`, `TestC43PushedTipPastTheAskBoundIsTaken`, `TestC43PoolShownLighterIsDropped` (`pkg/p2p`) |
| C44 | The regular check weighs every followed pool of the held versions | met (D417, D418) | `TestC44EveryPoolPastTheConnectTipsIsTaken`, `TestC44PoolTurnedAwayAtMaxUnplacedIsTaken`, `TestRED217HostTrimsCoverageAndSweepsTheCut` (`pkg/p2p`) |
| C45 | The batch-follow cache answers as D427's walk at every input change | met (BLUE-099, D435) | `TestBlue099BatchCacheAnswersAsTheWalkAfterEachChange` (`pkg/engine`), `TestBlue099ASwitchAtRuntimeShowsInSkipped` (`pkg/node`), `TestRED217BatchFollowsShareOneBudget` (`pkg/engine`) |
| C46 | Every credit-path pull and answer covers an implied series as a versioned one (C46.1), each with its implied-series test, and the C43, C44 and S8-19 catch-up tests also run on an implied series (C46.2) | fixed R78 A (D445 to D449); Black confirms in R78 D | `TestC46*` (`pkg/p2p`, `pkg/engine`), `TestS925*` (`pkg/p2p`, `pkg/node`), the C43, C44 and S8-19 joins on both kinds (`creditKinds`), #868's repro, `TestSimCluster` |
| C47 | A lost batch-version push is found: a paced versions check that never stops (C47.1), a stale or refused batch layers ask retried, never dropped (C47.2), with a lost-push test (C47.3), asks only (C47.4) | met (D496, D497; Black R80 D) | `TestC47ALostPushIsFoundByTheVersionsCheck`, `TestC47ALostLayersReplyIsAskedAgain` (`pkg/p2p`) |

## What this audit settles (D438)

- The audit's subject is now the Credit-series rules. The single-ledger
  audit's items were all decided by D115 to D121 and are closed. Its
  ruling text, the "unacceptable" test and the P0 test names are carried
  over unchanged.
- The hard-fork definition is written down: nodes with the same
  information disagree on the valid or heavier history; a lack of
  information or slowness is not one.
- No class (c) rule exists on `main` at `34e8c2f`. Grey-zone notes 1 to
  4 need no code change. Notes 1 and 4 wait on the owner only if CH or
  PO 17.8 is to change.

## How this was checked

- **Documents.** The Credit-series documents were read as they are in
  `knowledge/`, without changing them: PO, SB, TE, PP, the head root and
  entries-and-layers addenda, CH and NP in full where they state rules,
  and History Data and Forwarding where they touch what a node refuses.
- **Code.** The code read was `pkg/series`, `pkg/tx`, `pkg/policy`,
  `pkg/credit`, `pkg/creditchain`, `pkg/poolentry`, `pkg/poolhist`,
  `pkg/creditpool`, `pkg/layer`, `pkg/tally`, `pkg/weight`,
  `pkg/batchver`, `pkg/seriesver` and `pkg/engine`'s follow and pending
  paths. From `pkg/node`, `pkg/p2p` and `pkg/nodepolicy` only the parts
  that switch, chase, prune, pace or follow.
- **Decisions.** Every decision from D233 (the Credit-series renames) to
  D435 was read through the indexes, and the earlier ones the rulings rest
  on (D115 to D121, D170).
- **Black's reviews.** Black's step reviews under
  `docs/consensus/source/` give the conditions, from C1 to C45.
- **Tests.** Every test named here exists on `main` at `34e8c2f`. Tests
  are named, not re-run, by this audit: they run in the suite.
