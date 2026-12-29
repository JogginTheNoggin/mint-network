# Glossary

## Summary

The terms used in the code and documents, with their meaning in this
implementation. They follow the design documents; contributors should use
them rather than inventing synonyms. Where a term needed a precise reading
the design left open, the matching decision is linked.

| Term | Meaning |
| --- | --- |
| **Series** | A published, fixed set of rules: number of credits, supply, pool size, hash, minimum strengths, allowed policy types and key algorithms, witness ceiling, optional issuer. Named by its series_id ([D4](archive/decisions/up-to-credit-step-6.md#d4-series_id)). |
| **Credit** | One unit of a series, named by (series_id, serial). Its supply S is split into portions. |
| **Serial** | A credit's number within its series, 0 to N−1. |
| **Pool** | P consecutive credits that share one history. Pool k holds serials kP to (k+1)P−1. |
| **pool_id** | `H("PoON-pool" ∥ series_id ∥ k)`, the root that the first entry of a pool points to. |
| **Portion** | One unspent output: an amount of one credit held by one address. Spent whole. |
| **Claim** | The first transaction of a credit: no inputs, outputs summing to the supply. |
| **Transaction / tid** | A transfer within one credit, spending whole portions and creating new ones of the same total. The tid is the hash of its body, without witnesses. |
| **Policy** | The rule that controls an address, such as "2 of these 3 keys". |
| **Address** | The hash of a policy. |
| **Witness** | The policy plus the data that satisfies it (signatures). Outside the tid. |
| **Entry** | A credit entry (transactions of one credit plus the hash of that credit's entry before) or a pool entry (the new credit entries of one pool plus the head root and the hash of the pool entry before). |
| **Entry hash** | A credit entry hash or a pool entry hash ([cryptography.md](cryptography.md#in-consensus-every-node-computes-these-the-same-way)). |
| **Layer** | Unsigned work attached to a target: a leveled layer names a level (batch, pool entry, credit entry or transaction), the target's hash and a nonce. |
| **Strength** | Leading zero bits of a hash. Always computed, never declared. |
| **Weight** | 2^strength, what one layer (or a counted entry hash) adds; and the total of those over a history: every layer on every entry in it. |
| **History** | A pool history: a chain of pool entries from the pool root to a tip, with the credit entries they name. |
| **Selected history** | The heaviest valid history a node holds for a pool ([D11](archive/decisions/up-to-credit-step-6.md#d11-selection-and-ties)). |
| **Switch** | Changing the selected history to a strictly heavier one. |
| **Fork point** | The last entry shared by two histories. |
| **Displaced** | Transactions of the old segment after a switch: unchanged, carried or void ([D14](archive/decisions/up-to-credit-step-6.md#d14-sorting-displaced-transactions)). |
| **Carried** | A displaced transaction that is still valid and goes back to pending. |
| **Void** | A displaced transaction that conflicts with the new history. |
| **Transfer layer** | A layer added to an entry already buried under other entries, adding weight to every history containing it. |
| **Top K** | The K heaviest rival histories besides the selected history a node keeps ([D12](archive/decisions/up-to-credit-step-6.md#d12-pruning-and-provisional-defaults)). |
| **Pending pool (mempool)** | Valid transactions not yet in the selected history; first come, first served. |
| **Seen list** | Hashes of valid items already handled, so they are not processed or forwarded twice. |
| **Pushed / Requested** | Whether an item arrived unasked (forwarded on if valid) or because the node asked for it (never forwarded) ([D15](archive/decisions/up-to-credit-step-6.md#d15-requested-data-bypasses-the-seen-list)). |
| **Stated weight** | The weight a peer says its history has; a hint for what to request, never trusted for selection. |
| **Consensus / series / node policy** | The three tiers of rules. See [architecture](architecture.md#the-three-tiers). |
| **Issuer** | An optional address named by a series; its witness proves who published the series. |
| **Following** | Which series, pools and credits a node keeps histories for. Node policy. |
| **Wallet seed** | The 32 bytes every key of a wallet is derived from; sealed in the wallet file with the passphrase ([D63](archive/decisions/up-to-credit-step-6.md#d63-keys-from-one-seed-with-a-gap-limit), [D64](archive/decisions/up-to-credit-step-6.md#d64-the-seed-is-sealed-with-pbkdf2-and-aes-gcm)). |
| **Gap limit** | How many unused derived addresses a wallet watches past the last one it gave out, so a restored wallet finds its payments. |
| **Leg** | One transaction of a payment: the part paid from one credit. A payment across credits has one leg per credit, each settling under its own pool's weight. |
| **Leg state** | `unsigned`, `pending`, `selected`, `dropped` (not held, inputs unspent: can be resent) or `void` (another transaction spent an input) ([D66](archive/decisions/up-to-credit-step-6.md#d66-leg-states-dropped-and-void)). |
| **Rival** | An entry in an inactive rival history holding a transaction that spends an input of a payment. That history's weight after the fork is what from(e) must stay ahead of ([D67](archive/decisions/up-to-credit-step-6.md#d67-rivals-and-settled)). |
| **Payment request** | What a receiver hands a payer: series, fresh address, amount, memo and the policy behind the address, so the payer can check it ([D68](archive/decisions/up-to-credit-step-6.md#d68-payment-requests-carry-the-policy)). |
| **Simulator** | `pkg/sim`: real engines over a simulated network in virtual time, driven by one seed ([D71](archive/decisions/up-to-credit-step-6.md#d71-the-simulator-runs-real-engines-over-a-modelled-network)). |
| **Sibling share** | The share of layer weight made on entries that end outside the selected history: work lost to competing entries. |
| **Light mode** | A full node whose node policy follows only the pools of a wallet's watched credits ([D70](archive/decisions/up-to-credit-step-6.md#d70-light-mode-is-a-full-node-following-less)). |
| **Peer category** | How a node treats a connection for one scope: **priority** (relied on: asked, forwarded to, pinged often), **backup** (kept ready), **candidate** (not yet verified, or no slot free) or **unlisted** (none of these, such as a wallet). Messages are handled in that order ([D58](archive/decisions/up-to-credit-step-6.md#d58-slots-replace-the-peer-count)). |
| **Slot** | A place for a priority or backup peer of one scope; node policy sets how many. |
| **Review** | The regular comparison of peers' points that moves them between categories. |
| **Points** | A peer's score for one scope from what it was seen to do ([D61](archive/decisions/up-to-credit-step-6.md#d61-points-and-fair-comparisons)). **Fair points** use only the measures both categories being compared have. |
| **Flag** | A record of an offence by an address, with a severity and an expiry. The live total decides loss of priority, timeouts and blocks. |
| **Timeout / block** | Refusing an address for a while: a timeout keeps its categories for its return; a block does not, and can cover a network range. |
| **Tracking template** | What a node records about a peer: basic, standard, detailed or custom. |
| **Chase** | Following up a stated weight above the node's own: confirm, find the common entry, check the work, fetch the entries. |
| **Evidence** | How far a chase group has shown its rival history is real: word-only, corroborated or work-checked. The chase queue orders by evidence, never by stated weight. |
| **Provisional layers** | Layers fetched during a chase to check a rival history's work before any entry; never kept or counted. |
| **Known-bad list** | Entry hashes shown to be false, ignored for a while. |

## Credit-series terms (being built)

These come from the Credit-series design and are being built in rounds
(docs/proposals/credit-series/grey-to-change.md). Until a term's step
lands, the code may still use the older shape above. The batch terms, the
series definition and entry hash weight landed in step 2 (D235).

| Term | Meaning |
| --- | --- |
| **Batch** | A numbered group of pools in a series; batches count from 0. Replaces the old "part". |
| **Batch chain** | The batches of a series, each naming the one before it, back to batch 0. |
| **Batch release** | The issuer's signature over `"PO-batch" ∥ batch_id`, kept outside the batch id. |
| **Implied batch** | A batch whose fields all follow from the series and the batch before it, so nothing needs to release it. With no issuer every batch is implied. |
| **Explicit batch** | A batch whose pool count, next issuer and claim address its release names, because the series' fields do not follow. |
| **Series definition** | The 18 fields a series id hashes (format version 3): alias, hash, units per credit, pool size, strengths, policy types, key algorithms, witness ceiling, pool and batch limits, the four allow settings and the issuer. |
| **Series that grows** | A series with an issuer, whose later batches come into being by its releases. One whose batches are all implied is fixed. |
| **Entry hash weight** | Every entry hash weighs 2^strength, added to its layers' weight, so a new entry is selected over an empty history at once. |
| **Credit entry** | An entry of one credit: its pool, serial, previous credit entry, transactions in tid order and a nonce. |
| **Pool entry** | An entry of one pool: its previous pool entry, the hashes of the credit entries it includes, the head root and a nonce. |
| **Head** | The latest credit entry of one credit in a pool history. |
| **Head table** | The head of every credit of a pool, as a pool history stands. |
| **Head root** | The Merkle root over the head table, carried in each pool entry. |
| **Scope** | What a node follows and asks peers about: issuer, series, batch, pool and credit. Replaces "mint policy". |
| **Portion graph** | The transactions of one credit, each spending portions made by earlier ones; a DAG, not an entry. |
| **Stated entry weight** | The weight a peer says it holds on one entry; a hint that orders requests, never counted. |
| **Provisional layer** | A layer on a target the node does not hold yet; never kept, counted or forwarded. |
