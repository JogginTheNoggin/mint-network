# Decisions

## Summary

This is the record of every design decision the code makes where the design
documents leave a choice open, and every place the code departs from them.
Each entry says what was decided, why, and which tier it belongs to
(consensus, series or node policy). The biggest choices: Go with only the
standard library (D1); a fixed binary byte form instead of the JSON used in
the documents' examples (D2); domain-separated hashes for every object
(D3, D4); arbitrary-precision weights (D10); and provisional node-policy
defaults (D12) that milestone 7's simulator is meant to replace with
measured values. Where the documents disagree with each other, the code
follows the consolidated main document (D18). Milestone 2 adds storage and
the node daemon: a per-pool log that is replayed through the engine so
nothing on disk is trusted (D21), synced writes by default (D22),
compaction that cannot flip a tie (D23), accepting any issuer until a
project issuer exists (D24), the save, archive and delete operations for
node policies (D25), and a local RPC limited to loopback with a token
(D26). Milestone 3 connects nodes: a small framed binary protocol over
plain TCP (D30), SHA-256 request ids (D31), a hello with coverage and a
static peer list until discovery exists (D33), a notice after a switch that
forwarding does not show (D36), hash chains to find a split (D35), and
disconnecting misbehaving peers until ranking exists (D38). Milestone 4
finds peers: a connection is a peer only for what the node verified with
its own follow request (D40), broadcasts are marked in the request body
(D41), registries have a provisional format and no default list yet
(D44), and verification is never carried across a restart (D46).
Milestone 5 ranks and tracks peers and chases heavier ledgers: flags and
measures kept by address (D50), bad data costing flags rather than
connections (D55), deleting that does not ban (D57), priority and backup
slots in place of a peer count (D58), regular checks that ask for stated
weight (D59), points with fair comparisons (D61) and provisional defaults
for all of it (D62). Milestone 6 adds the wallet: keys derived from one
seed with a gap limit (D63), the seed sealed with PBKDF2 and AES-GCM
(D64), coin selection that keeps a payment in one mint or pool (D65), leg
states that tell a dropped payment from a void one (D66), rivals and the
settled rule (D67), payment requests that carry the policy (D68),
co-signing through a file (D69), and light mode as a full node following
less (D70). Milestone 7 adds a simulator of real engines over a modelled
network (D71), fixes a pending-pool bug it found (D72), fuzzes every
decoder for a single encoding per value (D73), and keeps the provisional
defaults on the evidence so far (D74). Milestone 8 hardens for release:
inbound connections cannot take the outbound slots (D75), byte form v1 and
wire version 1 are frozen (D76), releases build with a supported, patched
Go toolchain (D77), and release archives are reproducible and published as
drafts the owner approves (D78). Re-running the simulator at larger sizes
found that pruning could drop a heavier ledger while it was being fetched,
fixed by keeping the newest entry (D79). Milestone 9 lets each mint
choose its own cryptography: five hashes (D80), nine signature algorithms
with one way to derive their keys from a seed (D81), hashlock and nested
k-of-policies address types (D82), and the few maintained dependencies
that needs (D83). Round 7 records the owner's rule that no node policy may
make a heavier ledger unacceptable (D115) and removes every limit the
consensus audit found against it: depth, length and budget limits in the
chase (D116) and size and count caps on items (D117). Round 8 closes the
hard fork Black found, a held branch without its layers, and the narrow
cases around it (D121). Round 9 closes the last two Black found: a long
chase now paces itself and keeps its progress through a timeout, and
paging one entry's layers yields and checks their order (D124).

Add a new entry for every new decision. Never renumber; mark a replaced
entry "Superseded by Dn".

## Entries

Entries D1 to D346 (everything up to the end of Credit-series step 6) are
archived unchanged in
[archive/decisions/up-to-credit-step-6.md](archive/decisions/up-to-credit-step-6.md) (Round 56 Part A),
D347 to D355 (Credit-series step 7) in
[archive/decisions/credit-step-7.md](archive/decisions/credit-step-7.md) (step 7's milestone end,
after R61), and D356 to D424 (Credit-series step 8) in
[archive/decisions/credit-step-8.md](archive/decisions/credit-step-8.md) (step 8's milestone end,
after R74), and the Source entries of D425 to D530 (Credit-series step 9) in
[archive/decisions/credit-step-9.md](archive/decisions/credit-step-9.md) (step 9's milestone end,
after R82, in R84 Part A), the Source entries of D536 to D595 (clean-up) in
[archive/decisions/clean-up.md](archive/decisions/clean-up.md) (after R87),
and D597 to D599 and D601 to D608 (Credit-series only 1) in
[archive/decisions/credit-series-only-1.md](archive/decisions/credit-series-only-1.md)
(after R95; D596, D600 and D609 stay here in full, as rules milestone 2
still works under), and the Source entries of D610 to D629 (Credit-series
only 2) in
[archive/decisions/credit-series-only-2.md](archive/decisions/credit-series-only-2.md)
(after R106; D612, a GUI entry, stays here in full), by AGENTS.md "Milestone end: archive and fresh
threads". One index line per archived entry follows. The GUI team's entries
D454 to D572 (GUI step 9 and clean-up) and D630, D631 (GUI Credit-series
only) are archived in
[archive/decisions/gui-up-to-credit-series-only.md](archive/decisions/gui-up-to-credit-series-only.md)
(GUI R25 A, GO-07; D612 stays here in full, as a rule the GUI still works
under). New entries go after the indexes. `scripts/check-decisions.sh` checks that every
number appears exactly once with unchanged text and that the links resolve.

### Index of archived entries (D1 to D346)

- [D1](archive/decisions/up-to-credit-step-6.md#d1-go-standard-library-only). Go, standard library only
- [D2](archive/decisions/up-to-credit-step-6.md#d2-binary-byte-form-v1). Binary byte form v1
- [D3](archive/decisions/up-to-credit-step-6.md#d3-domain-tags-on-every-hash). Domain tags on every hash
- [D4](archive/decisions/up-to-credit-step-6.md#d4-series_id). series_id
- [D5](archive/decisions/up-to-credit-step-6.md#d5-entry-nonce-only-when-a-minimum-entry-strength-is-set). Entry nonce only when a minimum entry strength is set
- [D6](archive/decisions/up-to-credit-step-6.md#d6-layer-hash). Layer hash
- [D7](archive/decisions/up-to-credit-step-6.md#d7-threshold-policy-rules). Threshold policy rules
- [D8](archive/decisions/up-to-credit-step-6.md#d8-what-the-issuer-witness-signs). What the issuer witness signs
- [D9](archive/decisions/up-to-credit-step-6.md#d9-witness-message). Witness message
- [D10](archive/decisions/up-to-credit-step-6.md#d10-arbitrary-precision-weight). Arbitrary-precision weight
- [D11](archive/decisions/up-to-credit-step-6.md#d11-selection-and-ties). Selection and ties
- [D12](archive/decisions/up-to-credit-step-6.md#d12-pruning-and-provisional-defaults). Pruning and provisional defaults
- [D13](archive/decisions/up-to-credit-step-6.md#d13-pending-transactions-that-depend-on-pending-ones). Pending transactions that depend on pending ones
- [D14](archive/decisions/up-to-credit-step-6.md#d14-sorting-displaced-transactions). Sorting displaced transactions
- [D15](archive/decisions/up-to-credit-step-6.md#d15-requested-data-bypasses-the-seen-list). Requested data bypasses the seen list
- [D16](archive/decisions/up-to-credit-step-6.md#d16-empty-entries-are-valid). Empty entries are valid
- [D17](archive/decisions/up-to-credit-step-6.md#d17-fenwick-tree-and-relative-weights). Fenwick tree and relative weights
- [D18](archive/decisions/up-to-credit-step-6.md#d18-disagreements-between-design-documents). Disagreements between design documents
- [D19](archive/decisions/up-to-credit-step-6.md#d19-witness-size). Witness size
- [D20](archive/decisions/up-to-credit-step-6.md#d20-following-a-mint-follows-its-pool). Following a mint follows its pool
- [D21](archive/decisions/up-to-credit-step-6.md#d21-the-store-is-a-log-replayed-through-the-engine). The store is a log replayed through the engine
- [D22](archive/decisions/up-to-credit-step-6.md#d22-write-durability). Write durability
- [D23](archive/decisions/up-to-credit-step-6.md#d23-compaction-keeps-the-selected-ledger-first). Compaction keeps the selected ledger first
- [D24](archive/decisions/up-to-credit-step-6.md#d24-accept-any-issuer-by-default). Accept any issuer by default
- [D25](archive/decisions/up-to-credit-step-6.md#d25-saving-archiving-and-deleting-node-policies). Saving, archiving and deleting node policies
- [D26](archive/decisions/up-to-credit-step-6.md#d26-local-rpc-loopback-and-a-token). Local RPC: loopback and a token
- [D27](archive/decisions/up-to-credit-step-6.md#d27-the-stored-origin). The Stored origin
- [D28](archive/decisions/up-to-credit-step-6.md#d28-what-is-not-stored). What is not stored
- [D29](archive/decisions/up-to-credit-step-6.md#d29-no-expiry-yet). No expiry yet
- [D30](archive/decisions/up-to-credit-step-6.md#d30-a-framed-binary-protocol-over-plain-tcp). A framed binary protocol over plain TCP
- [D31](archive/decisions/up-to-credit-step-6.md#d31-sha-256-for-request-ids). SHA-256 for request ids
- [D32](archive/decisions/up-to-credit-step-6.md#d32-the-mint-policy-section). The mint policy section
- [D33](archive/decisions/up-to-credit-step-6.md#d33-a-hello-and-listed-peers-only-until-discovery). A hello, and listed peers only, until discovery
- [D34](archive/decisions/up-to-credit-step-6.md#d34-layers-travel-as-nonces-in-replies). Layers travel as nonces in replies
- [D35](archive/decisions/up-to-credit-step-6.md#d35-finding-the-split-with-hash-chains). Finding the split with hash chains
- [D36](archive/decisions/up-to-credit-step-6.md#d36-when-to-send-a-notice). When to send a notice
- [D37](archive/decisions/up-to-credit-step-6.md#d37-provisional-p2p-defaults). Provisional p2p defaults
- [D38](archive/decisions/up-to-credit-step-6.md#d38-disconnecting-misbehaving-peers-until-ranking-exists). Disconnecting misbehaving peers, until ranking exists
- [D39](archive/decisions/up-to-credit-step-6.md#d39-every-reply-is-chunked). Every reply is chunked
- [D40](archive/decisions/up-to-credit-step-6.md#d40-peers-are-verified-by-follow-requests-not-by-the-hello). Peers are verified by follow requests, not by the hello
- [D41](archive/decisions/up-to-credit-step-6.md#d41-broadcast-is-a-flag-in-the-follow-request-body). Broadcast is a flag in the follow request body
- [D42](archive/decisions/up-to-credit-step-6.md#d42-hop-counts-on-replies). Hop counts on replies
- [D43](archive/decisions/up-to-credit-step-6.md#d43-chunks-of-a-follow-reply-with-peers). Chunks of a follow reply with peers
- [D44](archive/decisions/up-to-credit-step-6.md#d44-a-provisional-registry-format-and-no-default-registry-yet). A provisional registry format, and no default registry yet
- [D45](archive/decisions/up-to-credit-step-6.md#d45-network-ranges). Network ranges
- [D46](archive/decisions/up-to-credit-step-6.md#d46-what-the-peer-book-keeps-across-a-restart). What the peer book keeps across a restart
- [D47](archive/decisions/up-to-credit-step-6.md#d47-provisional-discovery-defaults). Provisional discovery defaults
- [D48](archive/decisions/up-to-credit-step-6.md#d48-dropped-policies). Dropped policies
- [D49](archive/decisions/up-to-credit-step-6.md#d49-answering-and-relaying-discovery-requests). Answering and relaying discovery requests
- [D50](archive/decisions/up-to-credit-step-6.md#d50-tracker-keys). Tracker keys
- [D51](archive/decisions/up-to-credit-step-6.md#d51-windows-are-node-wide). Windows are node-wide
- [D52](archive/decisions/up-to-credit-step-6.md#d52-backoff-and-the-known-bad-list-live-in-the-chase-queue). Backoff and the known-bad list live in the chase queue
- [D53](archive/decisions/up-to-credit-step-6.md#d53-too-little-work-is-not-an-offence). Too little work is not an offence
- [D54](archive/decisions/up-to-credit-step-6.md#d54-a-node-holding-nothing-fetches-the-whole-ledger). A node holding nothing fetches the whole ledger
- [D55](archive/decisions/up-to-credit-step-6.md#d55-what-each-kind-of-bad-data-costs). What each kind of bad data costs
- [D56](archive/decisions/up-to-credit-step-6.md#d56-two-limits-on-discovery-requests). Two limits on discovery requests
- [D57](archive/decisions/up-to-credit-step-6.md#d57-deleting-does-not-ban). Deleting does not ban
- [D58](archive/decisions/up-to-credit-step-6.md#d58-slots-replace-the-peer-count). Slots replace the peer count
- [D59](archive/decisions/up-to-credit-step-6.md#d59-regular-checks-ask-for-stated-weight). Regular checks ask for stated weight
- [D60](archive/decisions/up-to-credit-step-6.md#d60-when-a-pushed-item-starts-a-chase). When a pushed item starts a chase
- [D61](archive/decisions/up-to-credit-step-6.md#d61-points-and-fair-comparisons). Points and fair comparisons
- [D62](archive/decisions/up-to-credit-step-6.md#d62-provisional-peer-management-defaults). Provisional peer management defaults
- [D63](archive/decisions/up-to-credit-step-6.md#d63-keys-from-one-seed-with-a-gap-limit). Keys from one seed, with a gap limit
- [D64](archive/decisions/up-to-credit-step-6.md#d64-the-seed-is-sealed-with-pbkdf2-and-aes-gcm). The seed is sealed with PBKDF2 and AES-GCM
- [D65](archive/decisions/up-to-credit-step-6.md#d65-coin-selection-one-mint-else-one-pool-else-fewest-pools). Coin selection: one mint, else one pool, else fewest pools
- [D66](archive/decisions/up-to-credit-step-6.md#d66-leg-states-dropped-and-void). Leg states: dropped and void
- [D67](archive/decisions/up-to-credit-step-6.md#d67-rivals-and-settled). Rivals and settled
- [D68](archive/decisions/up-to-credit-step-6.md#d68-payment-requests-carry-the-policy). Payment requests carry the policy
- [D69](archive/decisions/up-to-credit-step-6.md#d69-co-signing-through-a-file). Co-signing through a file
- [D70](archive/decisions/up-to-credit-step-6.md#d70-light-mode-is-a-full-node-following-less). Light mode is a full node following less
- [D71](archive/decisions/up-to-credit-step-6.md#d71-the-simulator-runs-real-engines-over-a-modelled-network). The simulator runs real engines over a modelled network
- [D72](archive/decisions/up-to-credit-step-6.md#d72-revalidate-releases-chains-whatever-their-order-in-the-pool). Revalidate releases chains whatever their order in the pool
- [D73](archive/decisions/up-to-credit-step-6.md#d73-fuzzing-checks-one-encoding-per-value). Fuzzing checks one encoding per value
- [D74](archive/decisions/up-to-credit-step-6.md#d74-provisional-defaults-kept-on-the-evidence-so-far). Provisional defaults kept on the evidence so far
- [D75](archive/decisions/up-to-credit-step-6.md#d75-inbound-connections-cannot-take-the-outbound-slots). Inbound connections cannot take the outbound slots
- [D76](archive/decisions/up-to-credit-step-6.md#d76-byte-form-v1-and-wire-version-1-are-frozen). Byte form v1 and wire version 1 are frozen
- [D77](archive/decisions/up-to-credit-step-6.md#d77-a-supported-patched-toolchain). A supported, patched toolchain
- [D78](archive/decisions/up-to-credit-step-6.md#d78-reproducible-release-archives-published-as-drafts). Reproducible release archives, published as drafts
- [D79](archive/decisions/up-to-credit-step-6.md#d79-the-newest-entry-is-not-pruned-while-it-is-a-leaf). The newest entry is not pruned while it is a leaf
- [D80](archive/decisions/up-to-credit-step-6.md#d80-five-hashes-all-with-32-byte-output). Five hashes, all with 32-byte output
- [D81](archive/decisions/up-to-credit-step-6.md#d81-nine-signature-algorithms-keys-from-one-seed). Nine signature algorithms, keys from one seed
- [D82](archive/decisions/up-to-credit-step-6.md#d82-hashlock-and-k-of-policies-address-types). Hashlock and k-of-policies address types
- [D83](archive/decisions/up-to-credit-step-6.md#d83-a-few-maintained-cryptographic-dependencies). A few maintained cryptographic dependencies
- [D84](archive/decisions/up-to-credit-step-6.md#d84-the-commands-are-a-library-the-gui-runs-the-same-code). The commands are a library; the GUI runs the same code
- [D85](archive/decisions/up-to-credit-step-6.md#d85-the-gui-is-a-local-web-app-in-go). The GUI is a local web app in Go
- [D86](archive/decisions/up-to-credit-step-6.md#d86-the-gui-is-its-own-module-and-may-import-only-pkgcli). The GUI is its own module and may import only pkg/cli
- [D87](archive/decisions/up-to-credit-step-6.md#d87-every-gui-action-is-a-poon-command-line). Every GUI action is a `poon` command line
- [D88](archive/decisions/up-to-credit-step-6.md#d88-the-gui-server-is-locked-to-this-machine-and-this-browser). The GUI server is locked to this machine and this browser
- [D89](archive/decisions/up-to-credit-step-6.md#d89-the-gui-takes-secrets-and-view-only-mode-from-the-core). The GUI takes secrets and view-only mode from the core
- [D90](archive/decisions/up-to-credit-step-6.md#d90-one-filter-for-every-view-the-stream-and-every-front-end). One filter for every view, the stream and every front end
- [D91](archive/decisions/up-to-credit-step-6.md#d91-a-live-event-stream-that-drops-never-blocks-and-does-not-replay). A live event stream that drops, never blocks, and does not replay
- [D92](archive/decisions/up-to-credit-step-6.md#d92-a-running-node-reloads-its-node-policy-in-place). A running node reloads its node policy in place
- [D93](archive/decisions/up-to-credit-step-6.md#d93-follow-edits-merge-into-the-follow-list). Follow edits merge into the follow list
- [D94](archive/decisions/up-to-credit-step-6.md#d94-views-are-bounded-per-request). Views are bounded per request
- [D95](archive/decisions/up-to-credit-step-6.md#d95-new-wallets-seal-the-seed-with-argon2id). New wallets seal the seed with Argon2id
- [D96](archive/decisions/up-to-credit-step-6.md#d96-addresses-learned-from-others-must-be-public). Addresses learned from others must be public
- [D97](archive/decisions/up-to-credit-step-6.md#d97-tighter-limits-on-a-wallet-files-key-derivation). Tighter limits on a wallet file's key derivation
- [D98](archive/decisions/up-to-credit-step-6.md#d98-a-seed-is-never-a-command-line-argument). A seed is never a command-line argument
- [D99](archive/decisions/up-to-credit-step-6.md#d99-building-an-entry-is-bounded-cancellable-and-lock-free). Building an entry is bounded, cancellable and lock-free
- [D100](archive/decisions/up-to-credit-step-6.md#d100-a-second-read-only-token-for-the-local-interface). A second, read-only token for the local interface
- [D101](archive/decisions/up-to-credit-step-6.md#d101-view-only-mode-and-secrets-read-through-the-caller). View-only mode, and secrets read through the caller
- [D102](archive/decisions/up-to-credit-step-6.md#d102-ipv6-addresses-that-carry-an-ipv4-address-are-not-public). IPv6 addresses that carry an IPv4 address are not public
- [D103](archive/decisions/up-to-credit-step-6.md#d103-the-address-view-is-bounded-per-request). The address view is bounded per request
- [D104](archive/decisions/up-to-credit-step-6.md#d104-node-logs-are-structured-and-a-stopping-interface-always-stops). Node logs are structured, and a stopping interface always stops
- [D105](archive/decisions/up-to-credit-step-6.md#d105-faster-checks-and-stores-that-change-no-result). Faster checks and stores that change no result
- [D106](archive/decisions/up-to-credit-step-6.md#d106-a-reload-onto-a-broken-policy-is-refused-and-seeds-are-read-hidden). A reload onto a broken policy is refused, and seeds are read hidden
- [D107](archive/decisions/up-to-credit-step-6.md#d107-preverifying-runs-the-cheap-checks-first-and-stops-at-a-bad-witness). Preverifying runs the cheap checks first and stops at a bad witness
- [D108](archive/decisions/up-to-credit-step-6.md#d108-a-failed-fsync-stops-the-pools-store). A failed fsync stops the pool's store
- [D109](archive/decisions/up-to-credit-step-6.md#d109-grinders-devices-a-registry-per-hash-plans-and-jobs). Grinders: devices, a registry per hash, plans and jobs
- [D110](archive/decisions/up-to-credit-step-6.md#d110-front-ends-get-secret-output-error-codes-and-doctor-fixes-from-pkgcli). Front ends get secret output, error codes and doctor fixes from pkg/cli
- [D111](archive/decisions/up-to-credit-step-6.md#d111-a-deep-parent-is-checked-once-and-its-revert-is-the-senders-cost). A deep parent is checked once, and its revert is the sender's cost
- [D112](archive/decisions/up-to-credit-step-6.md#d112-grind-jobs-leases-payment-targets-refusals-at-start-steady-events). Grind jobs: leases, payment targets, refusals at start, steady events
- [D113](archive/decisions/up-to-credit-step-6.md#d113-the-grind-schedule-changes-live-without-a-reload). The grind schedule changes live, without a reload
- [D114](archive/decisions/up-to-credit-step-6.md#d114-a-branch-costs-what-its-entries-hold-once-whoever-sent-it). A branch costs what its entries hold, once, whoever sent it
- [D115](archive/decisions/up-to-credit-step-6.md#d115-no-consensus-rule-outside-the-design-documents-node-policy-may-never-refuse-a-heavier-ledger). No consensus rule outside the design documents; node policy may never refuse a heavier ledger
- [D116](archive/decisions/up-to-credit-step-6.md#d116-a-chase-never-refuses-a-heavier-ledger-it-halves-rechecks-and-yields). A chase never refuses a heavier ledger: it halves, rechecks and yields
- [D117](archive/decisions/up-to-credit-step-6.md#d117-no-size-or-count-cap-on-items-large-entries-travel-in-parts). No size or count cap on items; large entries travel in parts
- [D118](archive/decisions/up-to-credit-step-6.md#d118-the-nodes-own-grinder-may-keep-every-layer-above-a-floor-orange-010). The node's own grinder may keep every layer above a floor (ORANGE-010)
- [D119](archive/decisions/up-to-credit-step-6.md#d119-round-7-adoptions-blue-007-green-020-orange-012-orange-013-green-031). Round 7 adoptions: BLUE-007, GREEN-020, ORANGE-012, ORANGE-013, GREEN-031
- [D120](archive/decisions/up-to-credit-step-6.md#d120-work-is-asked-for-and-listings-are-paced-large-parts-go-to-disk). Work is asked for and listings are paced; large parts go to disk
- [D121](archive/decisions/up-to-credit-step-6.md#d121-held-branches-deep-layers-and-many-layers-are-always-reachable-blacks-round-7-review). Held branches, deep layers and many layers are always reachable (Black's Round 7 review)
- [D122](archive/decisions/up-to-credit-step-6.md#d122-round-8-adoptions-green-032-orange-014-orange-015-orange-016). Round 8 adoptions: GREEN-032, ORANGE-014, ORANGE-015, ORANGE-016
- [D123](archive/decisions/up-to-credit-step-6.md#d123-round-8-fixes-red-020-red-021-red-022-blue-009). Round 8 fixes: RED-020, RED-021, RED-022 (BLUE-009)
- [D124](archive/decisions/up-to-credit-step-6.md#d124-long-chases-and-paged-layers-always-go-on-blacks-b2-b3-and-c-5). Long chases and paged layers always go on (Black's B2, B3 and C-5)
- [D125](archive/decisions/up-to-credit-step-6.md#d125-grind-schedule-changes-are-made-on-the-node-gui-014). Grind schedule changes are made on the node (GUI-014)
- [D126](archive/decisions/up-to-credit-step-6.md#d126-round-9-adoptions-orange-017-green-033). Round 9 adoptions: ORANGE-017, GREEN-033
- [D127](archive/decisions/up-to-credit-step-6.md#d127-grindlayer_rate-is-at-most-50-gui-015). `grind.layer_rate` is at most 50 (GUI-015)
- [D128](archive/decisions/up-to-credit-step-6.md#d128-round-9-fixes-red-023-red-024-red-025-blue-010). Round 9 fixes: RED-023, RED-024, RED-025 (BLUE-010)
- [D129](archive/decisions/up-to-credit-step-6.md#d129-kept-progress-outlasts-the-backoff-blacks-c-6). Kept progress outlasts the backoff (Black's C-6)
- [D130](archive/decisions/up-to-credit-step-6.md#d130-round-10-adoptions-orange-019-green-034-the-grind-limits). Round 10 adoptions: ORANGE-019, GREEN-034, the grind limits
- [D131](archive/decisions/up-to-credit-step-6.md#d131-round-10-fixes-red-026-red-027-blue-011). Round 10 fixes: RED-026, RED-027 (BLUE-011)
- [D132](archive/decisions/up-to-credit-step-6.md#d132-blacks-b4-a-trickled-claim-never-holds-the-disk-reserve). Black's B4: a trickled claim never holds the disk reserve
- [D133](archive/decisions/up-to-credit-step-6.md#d133-the-asker-learns-each-senders-request-budget). The asker learns each sender's request budget
- [D134](archive/decisions/up-to-credit-step-6.md#d134-gui-017-offline-schedule-edits-take-the-data-directorys-lock). GUI-017: offline schedule edits take the data directory's lock
- [D135](archive/decisions/up-to-credit-step-6.md#d135-round-11-adoptions-orange-020-green-035). Round 11 adoptions: ORANGE-020, GREEN-035
- [D136](archive/decisions/up-to-credit-step-6.md#d136-round-11-fixes-red-028-red-029-red-030-blue-012). Round 11 fixes: RED-028, RED-029, RED-030 (BLUE-012)
- [D137](archive/decisions/up-to-credit-step-6.md#d137-blacks-b5-a-slow-fetch-waiting-for-disk-gets-its-turn). Black's B5: a slow fetch waiting for disk gets its turn
- [D138](archive/decisions/up-to-credit-step-6.md#d138-round-12-adoptions-orange-021-green-036). Round 12 adoptions: ORANGE-021, GREEN-036
- [D139](archive/decisions/up-to-credit-step-6.md#d139-round-12-fixes-red-031-to-red-034-gui-018-blue-013). Round 12 fixes: RED-031 to RED-034, GUI-018 (BLUE-013)
- [D140](archive/decisions/up-to-credit-step-6.md#d140-blacks-b6-the-disk-reserve-goes-by-rates-over-whole-chases). Black's B6: the disk reserve goes by rates over whole chases
- [D141](archive/decisions/up-to-credit-step-6.md#d141-round-13-adoptions-green-037-orange-022-superseded). Round 13 adoptions: GREEN-037; ORANGE-022 superseded
- [D142](archive/decisions/up-to-credit-step-6.md#d142-round-13-fixes-red-035-red-036-red-037-orange-023-blue-014). Round 13 fixes: RED-035, RED-036, RED-037; ORANGE-023 (BLUE-014)
- [D143](archive/decisions/up-to-credit-step-6.md#d143-round-14-green-038-adopted-three-commands-for-parity-notes-on-d140). Round 14: GREEN-038 adopted; three commands for parity; notes on D140
- [D144](archive/decisions/up-to-credit-step-6.md#d144-round-14-fix-red-038-blue-015). Round 14 fix: RED-038 (BLUE-015)
- [D145](archive/decisions/up-to-credit-step-6.md#d145-round-15-wallet-saves-never-undo-another-change-new-passphrases-confirmed-green-039-adopted). Round 15: wallet saves never undo another change; new passphrases confirmed; GREEN-039 adopted
- [D146](archive/decisions/up-to-credit-step-6.md#d146-round-15-fix-red-039-blue-016). Round 15 fix: RED-039 (BLUE-016)
- [D147](archive/decisions/up-to-credit-step-6.md#d147-round-16-the-entry-bodys-buffer-grows-submit-sends-the-hex-as-read-windows-locks-nodejson-waiting-wallet-commands-keep-other-changes). Round 16: the entry body's buffer grows; submit sends the hex as read; Windows locks node.json; waiting wallet commands keep other changes
- [D148](archive/decisions/up-to-credit-step-6.md#d148-round-16-fixes-red-040-red-041-red-042-blue-017). Round 16 fixes: RED-040, RED-041, RED-042 (BLUE-017)
- [D149](archive/decisions/up-to-credit-step-6.md#d149-round-17-node-policy-export-and-import-gui-022-fixed-green-041-and-orange-026-adopted). Round 17: node policy export and import; GUI-022 fixed; GREEN-041 and ORANGE-026 adopted
- [D150](archive/decisions/up-to-credit-step-6.md#d150-round-17-fixes-red-043-red-044-red-045-blue-018). Round 17 fixes: RED-043, RED-044, RED-045 (BLUE-018)
- [D151](archive/decisions/up-to-credit-step-6.md#d151-round-18-gui-022-closed-for-every-command-imports-tied-to-the-previewed-file-green-042-adopted). Round 18: GUI-022 closed for every command; imports tied to the previewed file; GREEN-042 adopted
- [D152](archive/decisions/up-to-credit-step-6.md#d152-round-18-fixes-red-046-in-part-red-047-red-048-blue-019). Round 18 fixes: RED-046 (in part), RED-047, RED-048 (BLUE-019)
- [D153](archive/decisions/up-to-credit-step-6.md#d153-round-19-the-weight-check-cannot-be-turned-off-green-043-adopted). Round 19: the weight check cannot be turned off; GREEN-043 adopted
- [D154](archive/decisions/up-to-credit-step-6.md#d154-round-19-fixes-red-049-red-050-red-051-blue-020). Round 19 fixes: RED-049, RED-050, RED-051 (BLUE-020)
- [D155](archive/decisions/up-to-credit-step-6.md#d155-round-20-settings-export-and-import-orange-029-and-green-044-adopted). Round 20: settings export and import; ORANGE-029 and GREEN-044 adopted
- [D156](archive/decisions/up-to-credit-step-6.md#d156-round-20-fixes-red-052-to-red-057-blue-021). Round 20 fixes: RED-052 to RED-057 (BLUE-021)
- [D157](archive/decisions/up-to-credit-step-6.md#d157-the-peer-book-by-hand-filters-and-peer-export-and-import). The peer book by hand, filters, and peer export and import
- [D158](archive/decisions/up-to-credit-step-6.md#d158-round-21-fixes-red-058-to-red-062-blue-022). Round 21 fixes: RED-058 to RED-062 (BLUE-022)
- [D159](archive/decisions/up-to-credit-step-6.md#d159-settable-peer-book-tracker-and-discovery-limits). Settable peer book, tracker and discovery limits
- [D160](archive/decisions/up-to-credit-step-6.md#d160-round-22-fixes-red-063-to-red-065-blue-023). Round 22 fixes: RED-063 to RED-065 (BLUE-023)
- [D161](archive/decisions/up-to-credit-step-6.md#d161-rival-claims-building-on-a-chosen-parent-and-setting-limits). Rival claims, building on a chosen parent, and setting limits
- [D162](archive/decisions/up-to-credit-step-6.md#d162-round-23-fixes-red-066-to-red-069-blue-024). Round 23 fixes: RED-066 to RED-069 (BLUE-024)
- [D163](archive/decisions/up-to-credit-step-6.md#d163-variable-supply-series-phase-1-the-definition-parts-and-releases). Variable supply series, phase 1: the definition, parts and releases
- [D164](archive/decisions/up-to-credit-step-6.md#d164-round-24-tooling-fixes-peer-import-on-a-running-node-peer-counts-an-empty--parent). Round 24 tooling fixes: peer import on a running node, peer counts, an empty -parent
- [D165](archive/decisions/up-to-credit-step-6.md#d165-round-24-fixes-red-070-and-red-071-blue-025). Round 24 fixes: RED-070 and RED-071 (BLUE-025)
- [D166](archive/decisions/up-to-credit-step-6.md#d166-variable-supply-phase-2-nodes-follow-variable-series-round-25). Variable supply phase 2: nodes follow variable series (Round 25)
- [D167](archive/decisions/up-to-credit-step-6.md#d167-round-25-fixes-red-072-to-red-076-blue-026). Round 25 fixes: RED-072 to RED-076 (BLUE-026)
- [D168](archive/decisions/up-to-credit-step-6.md#d168-round-26-releases-between-nodes-limits-in-place-slh-dsa-work-tries-from-the-floor). Round 26: releases between nodes, limits in place, SLH-DSA, work tries from the floor
- [D169](archive/decisions/up-to-credit-step-6.md#d169-round-26-fixes-red-077-to-red-081-blue-027). Round 26 fixes: RED-077 to RED-081 (BLUE-027)
- [D170](archive/decisions/up-to-credit-step-6.md#d170-round-27-per-series-size-limits-slh-dsa-sha2-256s-the-default-reserve-series). Round 27: per-series size limits, SLH-DSA-SHA2-256s, the default reserve series
- [D171](archive/decisions/up-to-credit-step-6.md#d171-round-27-fixes-red-082-and-red-083-blue-028). Round 27 fixes: RED-082 and RED-083 (BLUE-028)
- [D172](archive/decisions/up-to-credit-step-6.md#d172-entry-bodies-on-disk-behind-a-bounded-cache-disk-backed-state-step-1). Entry bodies on disk, behind a bounded cache (disk-backed state, step 1)
- [D173](archive/decisions/up-to-credit-step-6.md#d173-round-28-fixes-red-084-with-orange-038-and-its-cache-sizing-blue-029). Round 28 fixes: RED-084, with ORANGE-038 and its cache sizing (BLUE-029)
- [D174](archive/decisions/up-to-credit-step-6.md#d174-a-panic-mid-change-stops-the-node-bodies-served-outside-the-engine-lock). A panic mid-change stops the node; bodies served outside the engine lock
- [D175](archive/decisions/up-to-credit-step-6.md#d175-items-and-undo-outside-a-recent-window-disk-backed-state-step-2). Items and undo outside a recent window (disk-backed state, step 2)
- [D176](archive/decisions/up-to-credit-step-6.md#d176-replace-imports-honour-series_ceiling-gui-030). Replace imports honour series_ceiling (GUI-030)
- [D177](archive/decisions/up-to-credit-step-6.md#d177-round-29-fixes-red-085-and-red-086-and-poon-status--counts-blue-030). Round 29 fixes: RED-085 and RED-086, and `poon status -counts` (BLUE-030)
- [D178](archive/decisions/up-to-credit-step-6.md#d178-pool-snapshots-and-the-sidecar-index-disk-backed-state-step-3). Pool snapshots and the sidecar index (disk-backed state, step 3)
- [D179](archive/decisions/up-to-credit-step-6.md#d179-builtin-in-poon-status--counts-gui-green-056). `builtin` in `poon status -counts` (GUI-GREEN-056)
- [D180](archive/decisions/up-to-credit-step-6.md#d180-no-digest-for-an-import-that-changes-nothing-gui-reds-r29-nit). No digest for an import that changes nothing (GUI Red's R29 nit)
- [D181](archive/decisions/up-to-credit-step-6.md#d181-round-30-fixes-red-087-red-088-and-red-089-blue-031). Round 30 fixes: RED-087, RED-088 and RED-089 (BLUE-031)
- [D182](archive/decisions/up-to-credit-step-6.md#d182-round-31-orange-040-adopted-in-part-and-opt-in-port-mapping). Round 31: ORANGE-040 adopted in part, and opt-in port mapping
- [D183](archive/decisions/up-to-credit-step-6.md#d183-round-31-fixes-red-090-red-091-and-red-092-blue-032). Round 31 fixes: RED-090, RED-091 and RED-092 (BLUE-032)
- [D184](archive/decisions/up-to-credit-step-6.md#d184-round-32-a-count-of-unused-snapshots-unknown-settings-kept-the-release-in-status). Round 32: a count of unused snapshots, unknown settings kept, the release in status
- [D185](archive/decisions/up-to-credit-step-6.md#d185-round-32-fixes-red-093-to-red-096-blue-033-with-orange-042-green-057-and-gui-orange-024). Round 32 fixes: RED-093 to RED-096 (BLUE-033), with ORANGE-042, GREEN-057 and GUI ORANGE-024
- [D186](archive/decisions/up-to-credit-step-6.md#d186-round-33-release-and-features-in-the-hello-extension-lists-on-hello-ping-and-pong-white-002-as-revised). Round 33: release and features in the hello, extension lists on hello, ping and pong (WHITE-002 as revised)
- [D187](archive/decisions/up-to-credit-step-6.md#d187-round-33-default-ports-7336-and-7337-written-by-poon-init-and-the-alpha-version). Round 33: default ports 7336 and 7337, written by `poon init`, and the alpha version
- [D188](archive/decisions/up-to-credit-step-6.md#d188-round-33-ledger-export-and-import-every-import-fully-checked). Round 33: ledger export and import, every import fully checked
- [D189](archive/decisions/up-to-credit-step-6.md#d189-round-33-fixes-red-097-red-098-red-099-and-gui-031-blue-034-with-orange-043-and-green-058). Round 33 fixes: RED-097, RED-098, RED-099 and GUI-031 (BLUE-034), with ORANGE-043 and GREEN-058
- [D190](archive/decisions/up-to-credit-step-6.md#d190-round-34-ports-7732-and-7733-wider-hello-limits-poon-ledger-no-offence-for-bad-extras). Round 34: ports 7732 and 7733, wider hello limits, `poon-ledger`, no offence for bad extras
- [D191](archive/decisions/up-to-credit-step-6.md#d191-round-34-fixes-hello-frames-bounded-and-capped-queues-bounded-in-bytes-import-reads-bounded-blue-035). Round 34 fixes: hello frames bounded and capped, queues bounded in bytes, import reads bounded (BLUE-035)
- [D192](archive/decisions/up-to-credit-step-6.md#d192-round-35-whites-frozen-limits-and-signing-steps-the-empty-token-neutral-default-series-wording-the-poon-name-in-one-place). Round 35: White's frozen limits and signing steps, the empty token, neutral default-series wording, the "poon" name in one place
- [D193](archive/decisions/up-to-credit-step-6.md#d193-round-35-cold-keys-a-key-kept-off-the-node). Round 35: cold keys, a key kept off the node
- [D194](archive/decisions/up-to-credit-step-6.md#d194-round-35-fixes-what-poon-sign-shows-and-checks-raw-keys-self-tested-key-files-never-echoed-no-unrecorded-pay-ledger-files-read-twice-blue-036). Round 35 fixes: what poon sign shows and checks, raw keys self-tested, key files never echoed, no unrecorded pay, ledger files read twice (BLUE-036)
- [D195](archive/decisions/up-to-credit-step-6.md#d195-files-keep-what-a-later-release-adds-the-payment-files-kind-and-format-the-wallets-unknown-keys-w-23-w-24). Files keep what a later release adds: the payment file's kind and format, the wallet's unknown keys (W-23, W-24)
- [D196](archive/decisions/up-to-credit-step-6.md#d196-the-bounty-market-phase-1-offers-leases-claims-and-payment-between-peers-owner). The bounty market, phase 1: offers, leases, claims and payment between peers (owner)
- [D197](archive/decisions/up-to-credit-step-6.md#d197-round-36-fixes-bounty-grinders-start-at-random-claims-need-a-lease-and-a-new-layer-leases-per-address-the-payer-fixed-bounded-records-bountiesjson-checked-blue-037). Round 36 fixes: bounty grinders start at random, claims need a lease and a new layer, leases per address, the payer fixed, bounded records, bounties.json checked (BLUE-037)
- [D198](archive/decisions/up-to-credit-step-6.md#d198-round-37-bounty-offers-named-by-their-bytes-files-that-keep-later-fields-a-done-file-settable-bounty-limits-offer-states-claims-that-meet-the-floor-kept). Round 37: bounty offers named by their bytes, files that keep later fields, a done file, settable bounty limits, offer states, claims that meet the floor kept
- [D199](archive/decisions/up-to-credit-step-6.md#d199-round-37-fixes-bounty-offers-bounded-in-bytes-held-offers-and-leases-per-address-and-64-the-done-file-read-in-bounded-pieces-blue-038). Round 37 fixes: bounty offers bounded in bytes, held offers and leases per address and /64, the done file read in bounded pieces (BLUE-038)
- [D200](archive/decisions/up-to-credit-step-6.md#d200-round-38-the-done-files-format-frozen-and-read-from-where-bountiesjson-left-it-the-offer-size-frozen-wallet-files-checked-once-filled-offers-stay-filled). Round 38: the done file's format frozen and read from where bounties.json left it, the offer size frozen, wallet files checked once, filled offers stay filled
- [D201](archive/decisions/up-to-credit-step-6.md#d201-round-38-fixes-the-done-file-read-from-its-offset-only-when-the-line-there-is-the-one-named-a-cut-line-ended-before-the-next-record-and-bounty-pay-records-the-wallets-payment-instead-of-paying-twice-blue-039). Round 38 fixes: the done file read from its offset only when the line there is the one named, a cut line ended before the next record, and bounty pay records the wallet's payment instead of paying twice (BLUE-039)
- [D202](archive/decisions/up-to-credit-step-6.md#d202-round-39-a-grinder-states-the-strongest-offer-it-works-the-bounty-memo-and-leg-states-frozen-done-always-returned-and-notes-when-posting-cannot-work-the-owner-w-33-to-w-35-gui-green-064). Round 39: a grinder states the strongest offer it works, the bounty memo and leg states frozen, `done` always returned, and notes when posting cannot work (the owner, W-33 to W-35, GUI-GREEN-064)
- [D203](archive/decisions/up-to-credit-step-6.md#d203-round-39-fixes-a-dropped-bounty-payment-sent-again-instead-of-replaced-and-the-bounty-memo-naming-the-offer-by-16-bytes-blue-040). Round 39 fixes: a dropped bounty payment sent again instead of replaced, and the bounty memo naming the offer by 16 bytes (BLUE-040)
- [D204](archive/decisions/up-to-credit-step-6.md#d204-round-40-the-tool-is-renamed-poon-the-memo-id-frozen-at-16-bytes-and-gui-green-065s-notes-the-owner-w-36). Round 40: the tool is renamed poon, the memo id frozen at 16 bytes, and GUI-GREEN-065's notes (the owner, W-36)
- [D205](archive/decisions/up-to-credit-step-6.md#d205-round-40-follow-up-every-use-of-the-old-name-renamed-the-rpc-hello-label-included-owner). Round 40 follow-up: every use of the old name renamed, the RPC hello label included (owner)
- [D206](archive/decisions/up-to-credit-step-6.md#d206-round-40-follow-up-the-protocols-labels-are-poon-a-consensus-label-change-approved-by-the-owner). Round 40 follow-up: the protocol's labels are PoON, a consensus label change approved by the owner
- [D207](archive/decisions/up-to-credit-step-6.md#d207-round-40-fixes-view-only-fails-closed-data-from-earlier-builds-is-a-fresh-start-held-offers-past-16-layers-read-filled-blue-041). Round 40 fixes: view-only fails closed, data from earlier builds is a fresh start, held offers past 16 layers read filled (BLUE-041)
- [D208](archive/decisions/up-to-credit-step-6.md#d208-round-41-a-gpu-grinder-through-opencl-in-every-build-owner). Round 41: a GPU grinder through OpenCL, in every build (owner)
- [D209](archive/decisions/up-to-credit-step-6.md#d209-round-41-fixes-the-gpu-grinders-driver-failure-moves-to-every-cpu-core-and-stops-quickly-opencl-loaded-safely-on-windows-a-reload-keeps-the-node-id-blue-042). Round 41 fixes: the GPU grinder's driver failure moves to every CPU core and stops quickly, OpenCL loaded safely on Windows, a reload keeps the node id (BLUE-042)
- [D210](archive/decisions/up-to-credit-step-6.md#d210-a-read-only-view-of-the-layers-on-one-entry-owner). A read-only view of the layers on one entry (owner)
- [D211](archive/decisions/up-to-credit-step-6.md#d211-round-42-entry-weights-and-layer-arrival-order-in-the-chase-owner). Round 42: entry weights and layer arrival order in the chase (owner)
- [D212](archive/decisions/up-to-credit-step-6.md#d212-round-42-fixes-the-targeted-top-up-cannot-be-kept-paging-the-layers-view-holds-the-lock-only-to-copy-nonces-blue-043). Round 42 fixes: the targeted top-up cannot be kept paging, the layers view holds the lock only to copy nonces (BLUE-043)
- [D213](archive/decisions/up-to-credit-step-6.md#d213-round-43-the-rest-of-the-entry-weights-addendum-and-batched-gaps-owner). Round 43: the rest of the entry weights addendum, and batched gaps (owner)
- [D214](archive/decisions/up-to-credit-step-6.md#d214-round-43-fixes-pushed-entry-stats-are-kept-only-for-held-entries-from-peers-that-list-the-feature-on-nodes-that-use-them-blue-044). Round 43 fixes: pushed entry stats are kept only for held entries, from peers that list the feature, on nodes that use them (BLUE-044)
- [D215](archive/decisions/up-to-credit-step-6.md#d215-the-entry-weights-addendums-open-points-answered-owner). The entry weights addendum's open points, answered (owner)
- [D216](archive/decisions/up-to-credit-step-6.md#d216-round-44-fixes-stated-entry-weights-are-kept-only-for-held-entries-they-state-more-for-and-one-peer-holds-at-most-a-quarter-of-the-hints-blue-045). Round 44 fixes: stated entry weights are kept only for held entries they state more for, and one peer holds at most a quarter of the hints (BLUE-045)
- [D217](archive/decisions/up-to-credit-step-6.md#d217-key-algorithms-by-their-position-in-the-series-key-options-owner). Key algorithms by their position in the series' key options (owner)
- [D218](archive/decisions/up-to-credit-step-6.md#d218-round-45-fixes-a-given-seed-needs--alg-unless-option-0-is-ed25519-a-broken-node-policy-is-an-error-a-name-must-be-one-some-series-allows-blue-046). Round 45 fixes: a given seed needs -alg unless option 0 is Ed25519, a broken node policy is an error, a name must be one some series allows (BLUE-046)
- [D219](archive/decisions/up-to-credit-step-6.md#d219-a-built-in-testnet-series-and-the-alpha-runs-on-it-owner). A built-in testnet series, and the alpha runs on it (owner)
- [D220](archive/decisions/up-to-credit-step-6.md#d220-round-46-fixes-init--testnet-leaves-another-nodes-current-policy-and-never-replaces-a-real-nodes-policy-blue-047). Round 46 fixes: init -testnet leaves another node's current policy, and never replaces a real node's policy (BLUE-047)
- [D221](archive/decisions/up-to-credit-step-6.md#d221-test-series-a-test-mark-in-the-series-id-the-testnet-follows-the-default-series-rules-owner). Test series: a test mark in the series id, the testnet follows the default series' rules (owner)
- [D222](archive/decisions/up-to-credit-step-6.md#d222-round-47-fixes-init--force-keeps-a-copy-and-never-replaces-the-real-nodes-policy-by-accident--testnet-takes-only-test-series-blue-048). Round 47 fixes: init -force keeps a copy and never replaces the real node's policy by accident; -testnet takes only test series (BLUE-048)
- [D223](archive/decisions/up-to-credit-step-6.md#d223-the-simulator-on-real-series-a-churn-scenario-and-a-real-node-stress-test-owner). The simulator on real series, a churn scenario, and a real-node stress test (owner)
- [D224](archive/decisions/up-to-credit-step-6.md#d224-round-48-fixes-the-cluster-runs-on-a-test-copy-stops-on-an-interrupt-and-fails-when-it-tested-nothing-init--force-keeps-every-backup-blue-049). Round 48 fixes: the cluster runs on a test copy, stops on an interrupt and fails when it tested nothing; init -force keeps every backup (BLUE-049)
- [D225](archive/decisions/up-to-credit-step-6.md#d225-round-49-lagging-nodes-after-churn-pending-payments-resent-and-the-simulators-reports-corrected-orange-054). Round 49: lagging nodes after churn, pending payments resent, and the simulator's reports corrected (ORANGE-054)
- [D226](archive/decisions/up-to-credit-step-6.md#d226-round-49-fixes-pending-resent-only-when-stranded-a-tie-that-shows-nothing-led-nowhere-and-poon-sim-stops-on-an-interrupt-blue-050). Round 49 fixes: pending resent only when stranded, a tie that shows nothing led nowhere, and poon sim stops on an interrupt (BLUE-050)
- [D227](archive/decisions/up-to-credit-step-6.md#d227-lag-after-heavy-churn-the-weight-check-rotates-idle-pools-under-its-own-flag-a-lighter-branch-still-tops-up-shared-layers-and-a-held-pace-probes-again-orange-055). Lag after heavy churn: the weight check rotates idle pools under its own flag, a lighter branch still tops up shared layers, and a held pace probes again (ORANGE-055)
- [D228](archive/decisions/up-to-credit-step-6.md#d228-the-default-series-and-the-testnet-allow-threshold-addresses-only-owner). The default series and the testnet allow threshold addresses only (owner)
- [D229](archive/decisions/up-to-credit-step-6.md#d229-poon-policy-export--network-gui-orange-030). `poon policy export -network` (GUI ORANGE-030)
- [D230](archive/decisions/up-to-credit-step-6.md#d230-a-page-of-holdings-in-poon-address-gui-orange-029). A page of holdings in `poon address` (GUI ORANGE-029)
- [D231](archive/decisions/up-to-credit-step-6.md#d231-round-50-fixes-a-stranded-payment-goes-to-three-peers-and-a-held-paces-re-probes-back-off-blue-051). Round 50 fixes: a stranded payment goes to three peers, and a held pace's re-probes back off (BLUE-051)
- [D232](archive/decisions/up-to-credit-step-6.md#d232-poon-sim-sandbox-a-running-test-network-to-join-owner). `poon sim sandbox`: a running test network to join (owner)
- [D233](archive/decisions/up-to-credit-step-6.md#d233-credit-series-step-1-the-renames-owner). Credit series step 1: the renames (owner)
- [D234](archive/decisions/up-to-credit-step-6.md#d234-credit-series-round-1-fixes-old-names-fail-closed-and-say-so-blue-052). Credit series round 1 fixes: old names fail closed and say so (BLUE-052)
- [D235](archive/decisions/up-to-credit-step-6.md#d235-credit-series-step-2-the-series-definition-and-batches-owner). Credit series step 2: the series definition and batches (owner)
- [D236](archive/decisions/up-to-credit-step-6.md#d236-credit-series-round-2-fixes-releases-of-an-explicit-chain-blue-053). Credit series round 2 fixes: releases of an explicit chain (BLUE-053)
- [D237](archive/decisions/up-to-credit-step-6.md#d237-the-claim-check-asks-until-the-work-beats-or-no-claim-is-left-blacks-c3-orange-058). The claim check asks until the work beats or no claim is left (Black's C3; ORANGE-058)
- [D238](archive/decisions/up-to-credit-step-6.md#d238-credit-series-step-3-credit-entries-pool-entries-the-head-root-and-leveled-layers). Credit-series step 3: credit entries, pool entries, the head root and leveled layers
- [D239](archive/decisions/up-to-credit-step-6.md#d239-credit-series-round-3-fixes-the-head-tables-cost-and-old-payment-requests-blue-054). Credit series round 3 fixes: the head table's cost, and old payment requests (BLUE-054)
- [D240](archive/decisions/up-to-credit-step-6.md#d240-orange-059-decided-and-how-step-4-lands). ORANGE-059 decided, and how step 4 lands
- [D241](archive/decisions/up-to-credit-step-6.md#d241-step-4a-a-transaction-names-its-credit-by-pool-id-and-serial). Step 4a: a transaction names its credit by pool id and serial
- [D242](archive/decisions/up-to-credit-step-6.md#d242-credit-series-round-4-fixes-routing-by-pool-id-without-the-walk-under-the-lock-blue-055). Credit series round 4 fixes: routing by pool id without the walk under the lock (BLUE-055)
- [D243](archive/decisions/up-to-credit-step-6.md#d243-the-owners-answers-on-the-head-tables-cost-and-address-label-versions). The owner's answers on the head table's cost and address label versions
- [D244](archive/decisions/up-to-credit-step-6.md#d244-orange-060-merged-with-blue-055-both-caches-bounded). ORANGE-060 merged with BLUE-055, both caches bounded
- [D245](archive/decisions/up-to-credit-step-6.md#d245-step-4b-ownm-ownp-and-a-pool-historys-weight). Step 4b: own(m), own(p) and a pool history's weight
- [D246](archive/decisions/up-to-credit-step-6.md#d246-credit-series-round-5-fixes-the-tally-forgets-what-is-no-longer-held-blue-056). Credit series round 5 fixes: the tally forgets what is no longer held (BLUE-056)
- [D247](archive/decisions/up-to-credit-step-6.md#d247-orange-061-decided-step-4c-lands-in-two-parts). ORANGE-061 decided; step 4c lands in two parts
- [D248](archive/decisions/up-to-credit-step-6.md#d248-step-4c-1-pool-histories-selection-and-switching-holder-counts). Step 4c-1: pool histories, selection and switching, holder counts
- [D249](archive/decisions/up-to-credit-step-6.md#d249-credit-series-round-6-fixes-pool-history-weights-without-the-walk-to-the-root-blue-057). Credit series round 6 fixes: pool history weights without the walk to the root (BLUE-057)
- [D250](archive/decisions/up-to-credit-step-6.md#d250-orange-062-on-top-of-blue-057-prune-keeps-heavier-rivals). ORANGE-062 on top of BLUE-057; Prune keeps heavier rivals
- [D251](archive/decisions/up-to-credit-step-6.md#d251-step-4c-2-lands-in-two-parts-4c-2a-credit-chains). Step 4c-2 lands in two parts; 4c-2a: credit chains
- [D252](archive/decisions/up-to-credit-step-6.md#d252-credit-series-round-7-fixes-a-credit-chains-roll-cost-and-pruning-blue-058). Credit series round 7 fixes: a credit chain's roll cost and pruning (BLUE-058)
- [D253](archive/decisions/up-to-credit-step-6.md#d253-orange-063-decided). ORANGE-063 decided
- [D254](archive/decisions/up-to-credit-step-6.md#d254-step-4c-2b-the-engine-holds-a-credit-series-pools). Step 4c-2b: the engine holds a credit series' pools
- [D255](archive/decisions/up-to-credit-step-6.md#d255-credit-series-round-8-fixes-form-before-fetching-and-pending-shares-blue-059). Credit series round 8 fixes: form before fetching, and pending shares (BLUE-059)
- [D256](archive/decisions/up-to-credit-step-6.md#d256-orange-064-decided-blacks-c8-recorded). ORANGE-064 decided; Black's C8 recorded
- [D257](archive/decisions/up-to-credit-step-6.md#d257-step-4d-lands-in-three-parts-4d-1-batch-versions-selected-by-frombatch-k). Step 4d lands in three parts; 4d-1: batch versions selected by from(batch k)
- [D258](archive/decisions/up-to-credit-step-6.md#d258-credit-series-round-9-fixes-batch-version-sums-blue-060). Credit series round 9 fixes: batch version sums (BLUE-060)
- [D259](archive/decisions/up-to-credit-step-6.md#d259-orange-065-decided-blacks-c9-recorded). ORANGE-065 decided; Black's C9 recorded
- [D260](archive/decisions/up-to-credit-step-6.md#d260-step-4d-2-pool-ids-follow-the-batch-version). Step 4d-2: pool ids follow the batch version
- [D261](archive/decisions/up-to-credit-step-6.md#d261-credit-series-round-10-fixes-only-a-pool-id-of-no-pool-here-is-another-history-blue-061). Credit series round 10 fixes: only a pool id of no pool here is another history (BLUE-061)
- [D262](archive/decisions/up-to-credit-step-6.md#d262-orange-066-decided-blacks-c10-recorded). ORANGE-066 decided; Black's C10 recorded
- [D263](archive/decisions/up-to-credit-step-6.md#d263-step-4d-3-split-step-4d-3a-pkgseriesver-holds-batch-versions-with-their-pools). Step 4d-3 split; step 4d-3a: `pkg/seriesver` holds batch versions with their pools
- [D264](archive/decisions/up-to-credit-step-6.md#d264-credit-series-round-11-fixes-bounded-work-per-release-and-per-unknown-pool-id-blue-062). Credit series round 11 fixes: bounded work per release and per unknown pool id (BLUE-062)
- [D265](archive/decisions/up-to-credit-step-6.md#d265-orange-067-decided-blacks-c11-recorded). ORANGE-067 decided; Black's C11 recorded
- [D266](archive/decisions/up-to-credit-step-6.md#d266-step-4d-3b-split-step-4d-3b-1-rival-releases-are-held-passed-on-and-kept). Step 4d-3b split; step 4d-3b-1: rival releases are held, passed on and kept
- [D267](archive/decisions/up-to-credit-step-6.md#d267-a-chase-that-switches-short-of-a-stated-weight-is-offered-again-fetched-layers-are-announced). A chase that switches short of a stated weight is offered again; fetched layers are announced
- [D268](archive/decisions/up-to-credit-step-6.md#d268-credit-series-round-12-fixes-rivals-are-new-only-once-blue-063). Credit series round 12 fixes: rivals are new only once (BLUE-063)
- [D269](archive/decisions/up-to-credit-step-6.md#d269-orange-068-decided-blacks-c12-recorded). ORANGE-068 decided; Black's C12 recorded
- [D270](archive/decisions/up-to-credit-step-6.md#d270-step-4d-3b-2-the-running-chain-follows-the-batch-versions-selection). Step 4d-3b-2: the running chain follows the batch versions' selection
- [D271](archive/decisions/up-to-credit-step-6.md#d271-credit-series-round-13-fixes-void-entries-are-checked-and-cost-what-is-on-disk-blue-064). Credit series round 13 fixes: void entries are checked, and cost what is on disk (BLUE-064)
- [D272](archive/decisions/up-to-credit-step-6.md#d272-step-5a-one-home-for-each-series-pools-c13-and-batch-layers-in-their-own-log-orange-069). Step 5a: one home for each series' pools (C13), and batch layers in their own log (ORANGE-069)
- [D273](archive/decisions/up-to-credit-step-6.md#d273-credit-series-round-14-fixes-no-switch-the-reload-undoes-and-every-running-pool-routed-blue-065). Credit series round 14 fixes: no switch the reload undoes, and every running pool routed (BLUE-065)
- [D274](archive/decisions/up-to-credit-step-6.md#d274-step-5b-pool-items-survive-a-restart-g121-and-the-switch-acts-on-full-weight-c14). Step 5b: pool items survive a restart (G12.1), and the switch acts on full weight (C14)
- [D275](archive/decisions/up-to-credit-step-6.md#d275-credit-series-round-15-fixes-the-pool-item-logs-hold-what-the-pools-hold-blue-066). Credit series round 15 fixes: the pool item logs hold what the pools hold (BLUE-066)
- [D276](archive/decisions/up-to-credit-step-6.md#d276-step-6a-peers-push-credit-series-pool-items-to-each-other). Step 6a: peers push credit-series pool items to each other
- [D277](archive/decisions/up-to-credit-step-6.md#d277-credit-series-round-16-fixes-a-switch-settles-first-set-asides-are-kept-and-a-failed-switch-is-the-nodes-own-blue-067). Credit series round 16 fixes: a switch settles first, set-asides are kept, and a failed switch is the node's own (BLUE-067)
- [D278](archive/decisions/up-to-credit-step-6.md#d278-step-6b-a-node-asks-the-sender-for-what-a-pushed-pool-item-waits-on-c15). Step 6b: a node asks the sender for what a pushed pool item waits on (C15)
- [D279](archive/decisions/up-to-credit-step-6.md#d279-credit-series-round-17-fixes-an-ask-by-hash-looks-in-one-pool-and-items-not-taken-leave-no-pool-blue-068). Credit series round 17 fixes: an ask by hash looks in one pool, and items not taken leave no pool (BLUE-068)
- [D280](archive/decisions/up-to-credit-step-6.md#d280-step-6c-a-version-forked-deeper-than-an-answer-is-walked-back-c16-and-the-settle-time-is-a-nodejson-setting). Step 6c: a version forked deeper than an answer is walked back (C16), and the settle time is a node.json setting
- [D281](archive/decisions/up-to-credit-step-6.md#d281-credit-series-round-18-fixes-items-waiting-on-an-ask-are-bounded-by-bytes-and-expire-on-a-timer-blue-069). Credit series round 18 fixes: items waiting on an ask are bounded by bytes and expire on a timer (BLUE-069)
- [D282](archive/decisions/up-to-credit-step-6.md#d282-step-6d-requested-data-is-not-passed-on-a-walk-stopped-by-this-nodes-bounds-is-not-charged-and-the-waiting-budgets-are-settings). Step 6d: requested data is not passed on, a walk stopped by this node's bounds is not charged, and the waiting budgets are settings
- [D283](archive/decisions/up-to-credit-step-6.md#d283-credit-series-round-19-fixes-a-peer-gone-keeps-nothing-waiting-blue-070). Credit series round 19 fixes: a peer gone keeps nothing waiting (BLUE-070)
- [D284](archive/decisions/up-to-credit-step-6.md#d284-credit-series-step-6e-only-what-was-asked-for-is-an-answer-c17-orange-075). Credit series step 6e: only what was asked for is an answer (C17, ORANGE-075)
- [D285](archive/decisions/up-to-credit-step-6.md#d285-credit-series-round-20-fixes-a-rival-taken-as-an-answer-is-passed-on-when-another-peer-pushes-it-blue-071). Credit series round 20 fixes: a rival taken as an answer is passed on when another peer pushes it (BLUE-071)
- [D286](archive/decisions/up-to-credit-step-6.md#d286-credit-series-step-6f-running-chain-answers-are-requested-data-fw-8-orange-076). Credit series step 6f: running-chain answers are requested data (FW 8, ORANGE-076)
- [D287](archive/decisions/up-to-credit-step-6.md#d287-credit-series-round-21-fixes-a-running-chain-release-taken-as-an-answer-is-passed-on-when-another-peer-pushes-it-blue-072). Credit series round 21 fixes: a running-chain release taken as an answer is passed on when another peer pushes it (BLUE-072)
- [D288](archive/decisions/up-to-credit-step-6.md#d288-credit-series-step-6g-an-entry-ask-is-answered-with-the-chain-before-it-orange-075-p2-orange-077). Credit series step 6g: an entry ask is answered with the chain before it (ORANGE-075 P2, ORANGE-077)
- [D290](archive/decisions/up-to-credit-step-6.md#d290-credit-series-step-6h-requested-entries-spread-once-pushed-and-a-long-catch-up-never-stalls-at-the-wait-bounds-c18). Credit series step 6h: requested entries spread once pushed, and a long catch-up never stalls at the wait bounds (C18)
- [D289](archive/decisions/up-to-credit-step-6.md#d289-credit-series-round-22-fixes-answers-waiting-for-a-slow-reader-are-bounded-and-a-chain-answer-must-follow-the-chain-blue-073). Credit series round 22 fixes: answers waiting for a slow reader are bounded, and a chain answer must follow the chain (BLUE-073)
- [D292](archive/decisions/up-to-credit-step-6.md#d292-credit-series-step-6i-a-missing-entry-is-asked-of-one-peer-at-a-time-orange-079-p2). Credit series step 6i: a missing entry is asked of one peer at a time (ORANGE-079 P2)
- [D291](archive/decisions/up-to-credit-step-6.md#d291-credit-series-round-23-fixes-a-stalled-walk-exempts-only-its-own-asks-and-an-answer-that-leads-nowhere-is-asked-again-at-most-four-times-blue-074). Credit series round 23 fixes: a stalled walk exempts only its own asks, and an answer that leads nowhere is asked again at most four times (BLUE-074)
- [D293](archive/decisions/up-to-credit-step-6.md#d293-credit-series-round-24-fixes-an-entry-ask-is-held-only-while-its-peer-walks-the-chain-below-it-and-the-peer-walking-the-chain-is-asked-on-blue-075). Credit series round 24 fixes: an entry ask is held only while its peer walks the chain below it, and the peer walking the chain is asked on (BLUE-075)
- [D294](archive/decisions/up-to-credit-step-6.md#d294-credit-series-step-6j-a-held-back-entry-ask-goes-as-soon-as-its-hedge-passes-and-a-walk-still-streaming-is-not-handed-on-orange-080-p2). Credit series step 6j: a held-back entry ask goes as soon as its hedge passes, and a walk still streaming is not handed on (ORANGE-080 P2)
- [D295](archive/decisions/up-to-credit-step-6.md#d295-credit-series-round-25-fixes-one-tick-of-the-hand-on-timer-walks-each-chain-once-blue-076). Credit series round 25 fixes: one tick of the hand-on timer walks each chain once (BLUE-076)
- [D296](archive/decisions/up-to-credit-step-6.md#d296-credit-series-step-6k-an-entry-over-its-senders-roll-budget-is-kept-for-the-chase-and-taken-in-again-uncharged-c6). Credit series step 6k: an entry over its sender's roll budget is kept for the chase and taken in again uncharged (C6)
- [D297](archive/decisions/up-to-credit-step-6.md#d297-credit-series-round-26-fixes-the-chase-pays-its-rolls-from-a-node-wide-budget-of-steps-a-second-blue-077). Credit series round 26 fixes: the chase pays its rolls from a node-wide budget of steps a second (BLUE-077)
- [D298](archive/decisions/up-to-credit-step-6.md#d298-credit-series-round-27-fixes-the-chases-senders-take-turns-and-the-next-turn-after-a-held-roll-is-the-next-senders-blue-078). Credit series round 27 fixes: the chase's senders take turns, and the next turn after a held roll is the next sender's (BLUE-078)
- [D299](archive/decisions/up-to-credit-step-6.md#d299-credit-series-step-6-s6-28-a-node-verified-for-nothing-may-send-a-batch-and-it-is-taken-and-passed-on-g164). Credit series step 6, S6-28: a node verified for nothing may send a batch, and it is taken and passed on (G16.4)
- [D300](archive/decisions/up-to-credit-step-6.md#d300-credit-series-round-28-fixes-whether-an-item-waits-under-an-ask-already-is-a-lookup-not-a-scan-blue-079). Credit series round 28 fixes: whether an item waits under an ask already is a lookup, not a scan (BLUE-079)
- [D301](archive/decisions/up-to-credit-step-6.md#d301-a-log-is-never-closed-under-a-running-sync-store-race-r28-c). A log is never closed under a running sync (store race, R28 C)
- [D302](archive/decisions/up-to-credit-step-6.md#d302-credit-series-step-6-s6-27-the-tracker-counts-and-flags-items-by-kind-g163). Credit series step 6, S6-27: the tracker counts and flags items by kind (G16.3)
- [D303](archive/decisions/up-to-credit-step-6.md#d303-credit-series-step-6-s6-18-and-s6-26-a-batch-pushed-just-before-its-pools-items-is-passed-on-with-them-a-pool-follower-reads-the-series-releases). Credit series step 6, S6-18 and S6-26: a batch pushed just before its pools' items is passed on with them; a pool follower reads the series' releases
- [D304](archive/decisions/up-to-credit-step-6.md#d304-credit-series-step-6-s6-30-and-s6-23-an-implied-series-item-asks-for-the-batch-it-lacks-and-the-answer-is-not-passed-on). Credit series step 6, S6-30 and S6-23: an implied series' item asks for the batch it lacks, and the answer is not passed on
- [D305](archive/decisions/up-to-credit-step-6.md#d305-credit-series-round-31-fixes-a-push-racing-a-marked-implied-answer-is-passed-on-c20). Credit series round 31 fixes: a push racing a marked implied answer is passed on (C20)
- [D306](archive/decisions/up-to-credit-step-6.md#d306-credit-series-step-6-s6-01-first-part-the-five-field-scope-sections-wire-form). Credit series step 6, S6-01 (first part): the five-field scope section's wire form
- [D307](archive/decisions/up-to-credit-step-6.md#d307-credit-series-step-6-s6-01-the-rest-five-field-sections-on-the-wire). Credit series step 6, S6-01 (the rest): five-field sections on the wire
- [D308](archive/decisions/up-to-credit-step-6.md#d308-credit-series-step-6-s6-24-items-waiting-on-a-batch-another-peer-delivers). Credit series step 6, S6-24: items waiting on a batch another peer delivers
- [D309](archive/decisions/up-to-credit-step-6.md#d309-credit-series-step-6-s6-05-batch-requests-by-number-newest-and-versions-of-a-number). Credit series step 6, S6-05: batch requests by number, newest, and versions of a number
- [D310](archive/decisions/up-to-credit-step-6.md#d310-c21-met-batch-ask-paging-ends-on-nothing-new-kept-and-replies-to-own-asks-are-free-red-189-fixed). C21 met: batch-ask paging ends on nothing new kept, and replies to own asks are free; RED-189 fixed
- [D311](archive/decisions/up-to-credit-step-6.md#d311-whites-r35-d-notes-an-unknown-batch-ask-kind-is-answered-empty-how-the-new-forms-grow). White's R35 D notes: an unknown batch-ask kind is answered empty; how the new forms grow
- [D312](archive/decisions/up-to-credit-step-6.md#d312-layers-asks-a-targets-layers-by-level-in-the-answerers-arrival-order-s6-06-s6-07). Layers asks: a target's layers by level, in the answerer's arrival order (S6-06, S6-07)
- [D313](archive/decisions/up-to-credit-step-6.md#d313-w-43-batch-and-layers-asks-are-paced-per-peer-by-the-asker). W-43: batch and layers asks are paced per peer by the asker
- [D314](archive/decisions/up-to-credit-step-6.md#d314-scope-lists-in-the-hello-behind-scope-lists-s6-12). Scope lists in the hello, behind `scope-lists` (S6-12)
- [D315](archive/decisions/up-to-credit-step-6.md#d315-bounties-on-a-target-with-a-level-s6-14-split). Bounties on a target with a level (S6-14, split)
- [D316](archive/decisions/up-to-credit-step-6.md#d316-previous-before-next-on-the-wire-s6-18-asks-keep-a-share-for-the-chase). Previous before next on the wire (S6-18); asks keep a share for the chase
- [D317](archive/decisions/up-to-credit-step-6.md#d317-credit-series-round-39-fixes-a-pool-item-waits-only-behind-its-own-batchs-release-blue-080). Credit series round 39 fixes: a pool item waits only behind its own batch's release (BLUE-080)
- [D318](archive/decisions/up-to-credit-step-6.md#d318-history-catch-up-from-each-pools-tip-s6-20). History catch-up from each pool's tip (S6-20)
- [D319](archive/decisions/up-to-credit-step-6.md#d319-five-field-discovery-replies-behind-discovery5-s6-15). Five-field discovery replies, behind `discovery5` (S6-15)
- [D320](archive/decisions/up-to-credit-step-6.md#d320-whites-round-39-notes-as-doc-rules-w-44-w-45). White's Round 39 notes as doc rules (W-44, W-45)
- [D321](archive/decisions/up-to-credit-step-6.md#d321-credit-series-round-40-fixes-a-discovery-reply-decodes-within-what-the-asker-asked-for-and-a-budget-of-scopes-blue-081). Credit series round 40 fixes: a discovery reply decodes within what the asker asked for and a budget of scopes (BLUE-081)
- [D322](archive/decisions/up-to-credit-step-6.md#d322-whites-round-40-notes-w-46-w-47-w-48). White's Round 40 notes (W-46, W-47, W-48)
- [D323](archive/decisions/up-to-credit-step-6.md#d323-following-a-batch-batch-scopes-on-the-wire-s6-25-s6-26). Following a batch; batch scopes on the wire (S6-25, S6-26)
- [D324](archive/decisions/up-to-credit-step-6.md#d324-credit-series-round-41-fixes-batch-scopes-are-split-within-the-replys-scope-budget-and-the-book-looks-scopes-up-by-set-blue-082). Credit series round 41 fixes: batch scopes are split within the reply's scope budget, and the book looks scopes up by set (BLUE-082)
- [D325](archive/decisions/up-to-credit-step-6.md#d325-credit-series-round-42-batch-scopes-cost-only-the-scopes-kept-a-lagging-node-keeps-a-peer-of-a-batch-it-lacks-and-tips-skip-pools-already-walked-c22-w-49-w-50). Credit series round 42: batch scopes cost only the scopes kept, a lagging node keeps a peer of a batch it lacks, and tips skip pools already walked (C22, W-49, W-50)
- [D326](archive/decisions/up-to-credit-step-6.md#d326-credit-series-round-42-fixes-pendingof-is-linear-and-peerfollows-works-it-out-before-the-peer-lock-blue-083). Credit series round 42 fixes: pendingOf is linear, and peerFollows works it out before the peer lock (BLUE-083)
- [D327](archive/decisions/up-to-credit-step-6.md#d327-credit-series-round-43-a-node-following-batches-keeps-no-series-slots-and-only-a-pool-entry-holds-back-a-tip-s6-29). Credit series round 43: a node following batches keeps no series slots, and only a pool entry holds back a tip (S6-29)
- [D328](archive/decisions/up-to-credit-step-6.md#d328-credit-series-round-43-a-batch-travels-as-its-own-type-84-s6-02-part). Credit series round 43: a batch travels as its own type, 84 (S6-02, part)
- [D329](archive/decisions/up-to-credit-step-6.md#d329-credit-series-round-44-batch-of-answers-name-pools-by-number-and-versions-replies-state-weights-s6-11-the-plan-to-retire-types-11-and-14). Credit series round 44: batch-of answers name pools by number, and versions replies state weights (S6-11); the plan to retire types 11 and 14
- [D330](archive/decisions/up-to-credit-step-6.md#d330-credit-series-round-45-a-dropped-version-stated-heavier-is-taken-again-c121). Credit series round 45: a dropped version stated heavier is taken again (C12.1)
- [D331](archive/decisions/up-to-credit-step-6.md#d331-credit-series-round-46-a-pushed-dropped-version-starts-a-versions-ask-c121b). Credit series round 46: a pushed dropped version starts a versions ask (C12.1b)
- [D332](archive/decisions/up-to-credit-step-6.md#d332-credit-series-round-46-fixes-a-version-taken-again-on-a-stated-weight-is-on-probation-blue-084). Credit series round 46 fixes: a version taken again on a stated weight is on probation (BLUE-084)
- [D333](archive/decisions/up-to-credit-step-6.md#d333-credit-series-round-47-the-walk-trigger-c121c-and-probation-judged-alone-c23). Credit series round 47: the walk trigger (C12.1c) and probation judged alone (C23)
- [D334](archive/decisions/up-to-credit-step-6.md#d334-credit-series-round-47-fixes-what-one-stater-can-hold-on-probation-is-bounded-blue-085). Credit series round 47 fixes: what one stater can hold on probation is bounded (BLUE-085)
- [D335](archive/decisions/up-to-credit-step-6.md#d335-credit-series-round-48-a-retake-refused-by-this-nodes-bounds-is-asked-again-c24-placing-one-peer-at-a-time). Credit series round 48: a retake refused by this node's bounds is asked again (C24); placing one peer at a time
- [D336](archive/decisions/up-to-credit-step-6.md#d336-credit-series-round-48-fixes-the-retake-hold-back-is-per-version-and-address-range-other-staters-layers-are-asked-and-the-share-is-per-range-blue-086-c25). Credit series round 48 fixes: the retake hold-back is per version and address range, other staters' layers are asked, and the share is per range (BLUE-086, C25)
- [D337](archive/decisions/up-to-credit-step-6.md#d337-credit-series-round-49-a-later-page-no-longer-ends-a-kept-re-ask-c241-credit-items-in-parts-s6-13). Credit series round 49: a later page no longer ends a kept re-ask (C24.1); credit items in parts (S6-13)
- [D338](archive/decisions/up-to-credit-step-6.md#d338-credit-series-round-49-fixes-items-in-parts-are-charged-as-they-come-bounded-apart-from-fetches-with-one-large-join-per-range-taking-turns-on-disk-only-from-a-verified-peer-with-a-minimum-rate-that-halves-per-cut-and-a-pushed-one-let-go-for-room-is-sent-again-blue-087-c26-c27-c271). Credit series round 49 fixes: items in parts are charged as they come, bounded apart from fetches with one large join per range taking turns, on disk only from a verified peer, with a minimum rate that halves per cut, and a pushed one let go for room is sent again (BLUE-087, C26, C27, C27.1)
- [D339](archive/decisions/up-to-credit-step-6.md#d339-credit-series-round-50-the-slowest-join-goes-first-at-the-reserve-c272-items-too-large-for-a-frame-left-out-for-older-peers-w-53-parts-never-flagged-for-the-budget-w-54-the-parts-limits-in-nodejson-extension-asks-s6-08). Credit series round 50: the slowest join goes first at the reserve (C27.2); items too large for a frame left out for older peers (W-53); parts never flagged for the budget (W-54); the parts limits in node.json; extension asks (S6-08)
- [D340](archive/decisions/up-to-credit-step-6.md#d340-credit-series-round-51-an-extension-page-always-sends-its-first-pool-entry-c28-an-unknown-extension-variant-is-not-held-w-55-weight-and-top-k-requests-unanswered-extension-asks-asked-again-step-back-doubling-s6-09-stated-entry-weights-on-credit-items-s6-10). Credit series round 51: an extension page always sends its first pool entry (C28); an unknown extension variant is "not held" (W-55); weight and top K requests, unanswered extension asks asked again, step back doubling (S6-09); stated entry weights on credit items (S6-10)
- [D341](archive/decisions/up-to-credit-step-6.md#d341-credit-series-round-51-fixes-a-stated-entry-weight-is-kept-only-past-its-items-gate-and-the-oldest-goes-first-with-no-scan-blue-088). Credit series round 51 fixes: a stated entry weight is kept only past its item's gate, and the oldest goes first with no scan (BLUE-088)
- [D342](archive/decisions/up-to-credit-step-6.md#d342-credit-series-round-52-the-regular-check-of-credit-series-pools-a-chase-per-peer-and-pool-that-nothing-ends-but-catching-up-s6-21-c29-red-199-the-near-fallback-a-stat-that-would-pass-one-frame-goes-plain-w-56-a-slow-peers-late-answer-is-not-a-push). Credit series round 52: the regular check of credit-series pools, a chase per peer and pool that nothing ends but catching up (S6-21, C29); RED-199; the near fallback; a stat that would pass one frame goes plain (W-56); a slow peer's late answer is not a push
- [D343](archive/decisions/up-to-credit-step-6.md#d343-credit-series-round-52-fixes-a-paging-never-asks-from-the-same-anchor-twice-only-new-pool-entries-reset-a-chases-wait-and-the-chase-table-is-shared-by-address-range-blue-089). Credit series round 52 fixes: a paging never asks from the same anchor twice, only new pool entries reset a chase's wait, and the chase table is shared by address range (BLUE-089)
- [D344](archive/decisions/up-to-credit-step-6.md#d344-credit-series-round-53-every-pool-of-rival-versions-is-weighed-and-fetched-held-or-followed-or-not-c132-c3-the-order-independence-test-the-reserve-compares-recent-rates-and-not-a-joins-own-wait-c272-retiring-type-11-waits-on-the-credit-path-builder-s6-02). Credit series round 53: every pool of rival versions is weighed and fetched, held or followed or not (C13.2, C3); the order-independence test; the reserve compares recent rates and not a join's own wait (C27.2); retiring type 11 waits on the credit-path builder (S6-02)
- [D345](archive/decisions/up-to-credit-step-6.md#d345-credit-series-round-53-fixes-the-rival-pools-are-walked-by-a-cursor-per-version-across-rounds-and-followed-pools-keep-their-own-share-of-each-round-blue-090). Credit series round 53 fixes: the rival pools are walked by a cursor per version across rounds, and followed pools keep their own share of each round (BLUE-090)
- [D346](archive/decisions/up-to-credit-step-6.md#d346-credit-series-round-54-step-6s-last-round-step-6s-list-is-final-s6-02s-last-part-moves-to-step-8-and-blacks-two-timing-tests-hold-under-load). Credit series round 54 (step 6's last round): step 6's list is final, S6-02's last part moves to step 8, and Black's two timing tests hold under load

### Index of archived entries (D347 to D355, step 7)

- [D347](archive/decisions/credit-step-7.md#d347-credit-series-round-55-step-7s-first-round-a-page-waits-for-its-items-however-they-come-c32-noted-previous-asks-are-sent-when-their-walk-ends-c33-and-step-7s-list). Credit series round 55 (step 7's first round): a page waits for its items however they come (C32), noted Previous asks are sent when their walk ends (C33), and step 7's list
- [D348](archive/decisions/credit-step-7.md#d348-credit-series-round-55-fixes-the-stated-form-cache-is-bounded-in-bytes-and-age-and-a-limit-0-page-waits-for-a-whole-page-blue-091). Credit series round 55 fixes: the stated-form cache is bounded in bytes and age, and a limit-0 page waits for a whole page (BLUE-091)
- [D349](archive/decisions/credit-step-7.md#d349-credit-series-round-56-decisions-d1-to-d346-archived-a-noted-credit-ask-outlasts-its-walks-expiry-c331-batch-level-follow-s7-01-and-series_ceiling-over-u64-witness-sizes-s7-08). Credit series round 56: decisions D1 to D346 archived, a noted credit ask outlasts its walk's expiry (C33.1), batch-level follow (S7-01), and series_ceiling over u64 witness sizes (S7-08)
- [D350](archive/decisions/credit-step-7.md#d350-credit-series-round-56-fixes-a-batch-follow-is-counted-from-its-range-never-listed-without-a-bound-blue-092). Credit series round 56 fixes: a batch follow is counted from its range, never listed without a bound (BLUE-092)
- [D351](archive/decisions/credit-step-7.md#d351-credit-series-round-57-the-batch-versions-to-hold-s7-03-and-the-pending-credit-entry-bounds-s7-04-are-node-policy-settings-and-pending-entries-have-an-age-bound). Credit series round 57: the batch versions to hold (S7-03) and the pending credit entry bounds (S7-04) are node policy settings, and pending entries have an age bound
- [D352](archive/decisions/credit-step-7.md#d352-credit-series-round-57-fixes-the-pending-age-bound-runs-on-a-timer-and-a-restart-keeps-each-entrys-age-blue-093). Credit series round 57 fixes: the pending age bound runs on a timer, and a restart keeps each entry's age (BLUE-093)
- [D353](archive/decisions/credit-step-7.md#d353-credit-series-round-59-the-registry-batch-file-s7-10-and-the-outside-batch-sources-s7-02). Credit series round 59: the registry batch file (S7-10) and the outside batch sources (S7-02)
- [D354](archive/decisions/credit-step-7.md#d354-credit-series-round-60-outside-batches-are-taken-s7-09-k-and-the-arrival-cap-are-bounded-settings-s7-05-and-a-refused-batch-file-costs-no-address-w-59). Credit series round 60: outside batches are taken (S7-09), K and the arrival cap are bounded settings (S7-05), and a refused batch file costs no address (W-59)
- [D355](archive/decisions/credit-step-7.md#d355-credit-series-round-61-the-step-7-settings-in-the-bundle-and-the-text-view-s7-07-and-the-whole-step-test-step-7s-list-is-final). Credit series round 61: the step 7 settings in the bundle and the text view (S7-07), and the whole-step test; step 7's list is final

### Index of archived entries (D356 to D424, step 8)

- [D356](archive/decisions/credit-step-8.md#d356-credit-series-round-63-step-8s-first-round-orange-085-p1-the-pending-age-sweeps-lower-bound-is-adopted-as-merged). Credit series round 63 (step 8's first round): ORANGE-085 P1, the pending age sweep's lower bound, is adopted as merged
- [D357](archive/decisions/credit-step-8.md#d357-credit-series-round-63-pending-transactions-per-credit-s8-01). Credit series round 63: pending transactions per credit (S8-01)
- [D358](archive/decisions/credit-step-8.md#d358-credit-series-round-63-poon-batch-s8-13). Credit series round 63: `poon batch` (S8-13)
- [D359](archive/decisions/credit-step-8.md#d359-credit-series-round-63-fixes-the-pending-set-per-credit-lets-go-of-what-the-pool-wide-path-is-done-with-and-has-an-age-bound-blue-094). Credit series round 63 fixes: the pending set per credit lets go of what the pool-wide path is done with, and has an age bound (BLUE-094)
- [D360](archive/decisions/credit-step-8.md#d360-credit-series-round-64-the-credit-path-builder-s8-02). Credit series round 64: the credit-path builder (S8-02)
- [D361](archive/decisions/credit-step-8.md#d361-credit-series-round-64-poon-series-new-and-series-info-s8-12). Credit series round 64: `poon series new` and `series info` (S8-12)
- [D362](archive/decisions/credit-step-8.md#d362-credit-series-round-64-orange-086-a-cheaper-per-credit-hold-stays-backlog). Credit series round 64: ORANGE-086 (a cheaper per-credit hold) stays backlog
- [D363](archive/decisions/credit-step-8.md#d363-credit-series-round-64-fixes-the-builder-names-the-credit-entry-carrying-the-most-transactions-on-a-head-blue-095). Credit series round 64 fixes: the builder names the credit entry carrying the most transactions on a head (BLUE-095)
- [D364](archive/decisions/credit-step-8.md#d364-credit-series-round-65-holdings-by-credit_id-on-the-credit-path-s8-04-partly-and-s8-02s-last-tests). Credit series round 65: holdings by credit_id on the credit path (S8-04, partly), and S8-02's last tests
- [D365](archive/decisions/credit-step-8.md#d365-credit-series-round-65-grind-jobs-at-a-level-and-target-s8-08-partly). Credit series round 65: grind jobs at a level and target (S8-08, partly)
- [D366](archive/decisions/credit-step-8.md#d366-credit-series-round-65-fixes-the-builder-ranks-rivals-on-a-head-by-the-held-pending-transactions-each-includes-blue-096). Credit series round 65 fixes: the builder ranks rivals on a head by the held pending transactions each includes (BLUE-096)
- [D367](archive/decisions/credit-step-8.md#d367-credit-series-round-66-the-building-choices-s8-03-np-10). Credit series round 66: the building choices (S8-03, NP 10)
- [D368](archive/decisions/credit-step-8.md#d368-credit-series-round-66-poon-build-creditpool-and-poon-work--level--target-s8-15). Credit series round 66: `poon build credit|pool` and `poon work -level -target` (S8-15)
- [D369](archive/decisions/credit-step-8.md#d369-credit-series-round-67-an-empty-entry-never-beats-a-paying-one-under-any-rival-rule-c40). Credit series round 67: an empty entry never beats a paying one under any rival rule (C40)
- [D370](archive/decisions/credit-step-8.md#d370-credit-series-round-67-claims-open-and-closed-on-the-credit-path-s8-05). Credit series round 67: claims, open and closed, on the credit path (S8-05)
- [D371](archive/decisions/credit-step-8.md#d371-credit-series-round-67-settlement-reads-per-level-s8-06-partly). Credit series round 67: settlement reads per level (S8-06, partly)
- [D372](archive/decisions/credit-step-8.md#d372-credit-series-round-68-settlement-from-branch-sums-red-212). Credit series round 68: settlement from branch sums (RED-212)
- [D373](archive/decisions/credit-step-8.md#d373-credit-series-round-68-credit-path-rpc-reads-and-wallet-s8-10-s8-14-partly). Credit series round 68: credit-path RPC reads and wallet (S8-10, S8-14, partly)
- [D374](archive/decisions/credit-step-8.md#d374-credit-series-round-69-credit-path-watch-kinds-and-the-route-table-walk-s8-11-partly). Credit series round 69: credit-path watch kinds and the route-table walk (S8-11, partly)
- [D375](archive/decisions/credit-step-8.md#d375-credit-series-round-69-head-proofs-s8-17). Credit series round 69: head proofs (S8-17)
- [D376](archive/decisions/credit-step-8.md#d376-credit-series-round-69-fixes-head-proofs-check-what-they-can-offline-and-the-view-tokens-are-bounded-blue-097). Credit series round 69 fixes: head proofs check what they can offline and the view token's are bounded (BLUE-097)
- [D377](archive/decisions/credit-step-8.md#d377-credit-series-round-70-credit-proofs-a-wallet-keeps-and-hands-on-the-credit-chain-read-and-proof-file-formats-s8-07-s8-10s-credit-chain-read-w-67). Credit series round 70: credit proofs a wallet keeps and hands on, the credit chain read, and proof file formats (S8-07, S8-10's credit chain read, W-67)
- [D378](archive/decisions/credit-step-8.md#d378-credit-series-round-70-the-wallets-tags-become-po--and-older-wallet-files-are-refused-s8-07-rk55-q4-g24-in-part). Credit series round 70: the wallet's tags become "PO-", and older wallet files are refused (S8-07, RK5.5, Q4, G2.4 in part)
- [D379](archive/decisions/credit-step-8.md#d379-credit-series-round-70-payment-legs-name-their-credit_id-and-a-signature-for-one-credit-is-refused-on-another-s8-07-rk54-g196). Credit series round 70: payment legs name their credit_id, and a signature for one credit is refused on another (S8-07, RK5.4, G19.6)
- [D380](archive/decisions/credit-step-8.md#d380-credit-series-round-70-the-batch-watch-kind-s8-11-leftover). Credit series round 70: the `batch` watch kind (S8-11, leftover)
- [D381](archive/decisions/credit-step-8.md#d381-credit-series-round-70-carried-and-void-on-the-credit-path-s8-11-leftover). Credit series round 70: carried and void on the credit path (S8-11, leftover)
- [D382](archive/decisions/credit-step-8.md#d382-credit-series-round-70-poon-history-fields-in-credit-series-names-s8-16). Credit series round 70: `poon history` fields in credit-series names (S8-16)
- [D383](archive/decisions/credit-step-8.md#d383-credit-series-round-70-batch-versions-and-chain-reads-and-rival-versions-in-poon-batch-list-s8-10-s8-13-partly). Credit series round 70: batch versions and chain reads, and rival versions in `poon batch list` (S8-10, S8-13, partly)
- [D384](archive/decisions/credit-step-8.md#d384-credit-series-round-70-the-pool-history-read-s8-10-partly). Credit series round 70: the pool history read (S8-10, partly)
- [D385](archive/decisions/credit-step-8.md#d385-credit-series-round-70-the-layers-by-level-read-s8-10-partly). Credit series round 70: the layers-by-level read (S8-10, partly)
- [D386](archive/decisions/credit-step-8.md#d386-credit-series-round-70-bounty-offers-name-a-level-and-target-s8-09). Credit series round 70: bounty offers name a level and target (S8-09)
- [D387](archive/decisions/credit-step-8.md#d387-credit-series-round-70-an-offer-cannot-be-replayed-at-another-level-or-target-rk135). Credit series round 70: an offer cannot be replayed at another level or target (RK13.5)
- [D388](archive/decisions/credit-step-8.md#d388-credit-series-round-71-the-node-takes-a-submitted-payment-on-the-credit-path-when-the-pool-wide-ledger-lacks-its-inputs-s8-04). Credit series round 71: the node takes a submitted payment on the credit path when the pool-wide ledger lacks its inputs (S8-04)
- [D389](archive/decisions/credit-step-8.md#d389-credit-series-round-71-the-wallet-commands-and-poon-pay-read-the-credit-path-by-default-s8-04-s8-14). Credit series round 71: the wallet commands and `poon pay` read the credit path by default (S8-04, S8-14)
- [D390](archive/decisions/credit-step-8.md#d390-credit-series-round-71-poon-address-by-credit-s8-14). Credit series round 71: `poon address` by credit (S8-14)
- [D391](archive/decisions/credit-step-8.md#d391-credit-series-round-71-a-credit-proof-can-start-after-a-kept-credit-entry-since-red-215). Credit series round 71: a credit proof can start after a kept credit entry (`since`, RED-215)
- [D392](archive/decisions/credit-step-8.md#d392-credit-series-round-71-no-credit-proof-the-node-makes-is-refused-unannounced-and-the-credit-chain-read-has-pages-red-215). Credit series round 71: no credit proof the node makes is refused unannounced, and the credit chain read has pages (RED-215)
- [D393](archive/decisions/credit-step-8.md#d393-credit-series-round-71-the-margin-against-a-known-rival-s8-06). Credit series round 71: the margin against a known rival (S8-06)
- [D394](archive/decisions/credit-step-8.md#d394-credit-series-round-71-the-margin-on-get-v1settlement-s8-10). Credit series round 71: the margin on `GET /v1/settlement` (S8-10)
- [D395](archive/decisions/credit-step-8.md#d395-credit-series-round-71--work-nauto-on-poon-build-credit-and-poon-build-pool-s8-08). Credit series round 71: `-work N|auto` on `poon build credit` and `poon build pool` (S8-08)
- [D396](archive/decisions/credit-step-8.md#d396-credit-series-round-71-a-grind-jobs-switch-across-levels-keeps-tries-per-second-o123). Credit series round 71: a grind job's switch across levels keeps tries per second (O12.3)
- [D397](archive/decisions/credit-step-8.md#d397-credit-series-round-71-the-s8-19-test-inventory-step-1). Credit series round 71: the S8-19 test inventory (step 1)
- [D398](archive/decisions/credit-step-8.md#d398-credit-series-round-71-fixes-the-margin-read-in-linear-time-blue-098). Credit series round 71 fixes: the margin read in linear time (BLUE-098)
- [D399](archive/decisions/credit-step-8.md#d399-credit-series-round-72-poon-demo-runs-on-the-credit-path-s8-18). Credit series round 72: `poon demo` runs on the credit path (S8-18)
- [D400](archive/decisions/credit-step-8.md#d400-credit-series-round-72-help-completion-and-doctor-follow-the-step-8-names-s8-18). Credit series round 72: help, completion and doctor follow the step 8 names (S8-18)
- [D401](archive/decisions/credit-step-8.md#d401-credit-series-round-72-s8-19s-done-test-and-the-test-only-setting-step-3). Credit series round 72: S8-19's done test and the test-only setting (step 3)
- [D402](archive/decisions/credit-step-8.md#d402-credit-series-round-72-the-s8-19-credit-path-twins-and-setup-ports-step-2). Credit series round 72: the S8-19 credit-path twins and setup ports (step 2)
- [D403](archive/decisions/credit-step-8.md#d403-credit-series-round-72-the-node-keeps-sending-the-pool-wide-types-by-default-step-3s-last-part-not-done). Credit series round 72: the node keeps sending the pool-wide types by default (step 3's last part not done)
- [D404](archive/decisions/credit-step-8.md#d404-credit-series-round-72-a-payment-taken-on-the-credit-path-alone-is-passed-on-and-peers-take-it-the-same-way-s8-19). Credit series round 72: a payment taken on the credit path alone is passed on, and peers take it the same way (S8-19)
- [D405](archive/decisions/credit-step-8.md#d405-credit-series-round-72-credit-only-pending-payments-are-kept-across-a-restart-in-creditpendinglog-s8-19). Credit series round 72: credit-only pending payments are kept across a restart in `creditpending.log` (S8-19)
- [D406](archive/decisions/credit-step-8.md#d406-credit-series-round-72-the-rpcs-routes-and-fields-in-credit-series-names-s8-10-g211). Credit series round 72: the RPC's routes and fields in credit-series names (S8-10, G21.1)
- [D407](archive/decisions/credit-step-8.md#d407-credit-series-round-72-the-watch-load-measured-s8-10-s8-11-o122). Credit series round 72: the watch load measured (S8-10, S8-11, O12.2)
- [D408](archive/decisions/credit-step-8.md#d408-credit-series-round-73-a-catch-up-walk-stopped-at-the-ask-bound-goes-on-from-the-regular-check-c43). Credit series round 73: a catch-up walk stopped at the ask bound goes on from the regular check (C43)
- [D409](archive/decisions/credit-step-8.md#d409-credit-series-round-73-a-deep-rival-of-a-held-pool-and-when-an-unplaced-pool-is-let-go-c43). Credit series round 73: a deep rival of a held pool, and when an unplaced pool is let go (C43)
- [D410](archive/decisions/credit-step-8.md#d410-credit-series-round-73-c43-recorded-what-still-waits). Credit series round 73: C43 recorded; what still waits
- [D411](archive/decisions/credit-step-8.md#d411-credit-series-round-73-the-whole-step-test-of-step-8-s8-21). Credit series round 73: the whole-step test of step 8 (S8-21)
- [D412](archive/decisions/credit-step-8.md#d412-credit-series-round-73-the-whole-steps-switches-its-bound-list-and-its-place-for-joined-checks-s8-21). Credit series round 73: the whole step's switches, its bound list and its place for joined checks (S8-21)
- [D413](archive/decisions/credit-step-8.md#d413-credit-series-round-73-a-stranded-credit-only-payment-is-resent-to-the-next-peers-verified-the-bad-witness-test-on-a-credit-s8-19). Credit series round 73: a stranded credit-only payment is resent to the next peers verified; the bad-witness test on a credit (S8-19)
- [D414](archive/decisions/credit-step-8.md#d414-credit-series-round-73-pending-transactions-a-batch-switch-lets-go-of-are-told-as-void-s8-11). Credit series round 73: pending transactions a batch switch lets go of are told as void (S8-11)
- [D415](archive/decisions/credit-step-8.md#d415-credit-series-round-73-a-selected-pool-entrys-credit-entries-leave-the-pending-set). Credit series round 73: a selected pool entry's credit entries leave the pending set
- [D416](archive/decisions/credit-step-8.md#d416-credit-series-round-73-a-turned-away-credit-entry-is-only-delayed). Credit series round 73: a turned-away credit entry is only delayed
- [D417](archive/decisions/credit-step-8.md#d417-credit-series-round-74-the-regular-check-sweeps-every-followed-pool-of-the-held-versions-c44). Credit series round 74: the regular check sweeps every followed pool of the held versions (C44)
- [D418](archive/decisions/credit-step-8.md#d418-credit-series-round-74-c44-recorded-and-joined-to-the-whole-step-test). Credit series round 74: C44 recorded and joined to the whole-step test
- [D419](archive/decisions/credit-step-8.md#d419-credit-series-round-74-a-credit-series-pool-wide-requests-go-out-only-where-the-pool-wide-path-carries-something-s8-19-last-step). Credit series round 74: a credit series' pool-wide requests go out only where the pool-wide path carries something (S8-19, last step)
- [D420](archive/decisions/credit-step-8.md#d420-unused-round-74-part-a). Unused (Round 74 Part A)
- [D421](archive/decisions/credit-step-8.md#d421-credit-series-round-74-a-followed-batchs-pools-read-from-the-selected-version-backlog-black-r56-d). Credit series round 74: a followed batch's pools read from the selected version (backlog, Black R56 D)
- [D422](archive/decisions/credit-step-8.md#d422-credit-series-round-74-poolsof-loops-by-count-backlog-blue-r56-c). Credit series round 74: `PoolsOf` loops by count (backlog, Blue R56 C)
- [D423](archive/decisions/credit-step-8.md#d423-credit-series-round-74-w-58-and-a-two-peer-order-test-with-layers). Credit series round 74: W-58 and a two-peer order test with layers
- [D424](archive/decisions/credit-step-8.md#d424-unused-round-74-part-a). Unused (Round 74 Part A)

### Index of archived entries (D425 to D530, step 9)

- [D425](archive/decisions/credit-step-9.md#d425-credit-series-round-76-c43s-walking-test-node-uses-a-10-s-request-pace-window-orange-087-p2-suite-lane). Credit series round 76: C43's walking test node uses a 10 s request pace window (ORANGE-087 P2, suite lane)
- [D426](archive/decisions/credit-step-9.md#d426-credit-series-round-76-the-pkgp2p-tests-that-set-no-package-variable-run-in-parallel-orange-087-p3-suite-lane). Credit series round 76: the `pkg/p2p` tests that set no package variable run in parallel (ORANGE-087 P3, suite lane)
- [D427](archive/decisions/credit-step-9.md#d427-credit-series-round-76-one-budget-for-batch-follows-s9-22-red-217-fix-1-follows-lane). Credit series round 76: one budget for batch follows (S9-22, RED-217 fix 1, follows lane)
- [D428](archive/decisions/credit-step-9.md#d428-credit-series-round-76-p2pnew-trims-coverage-and-never-refuses-to-start-s9-22-red-217-fix-3-follows-lane). Credit series round 76: `p2p.New` trims coverage and never refuses to start (S9-22, RED-217 fix 3, follows lane)
- [D429](archive/decisions/credit-step-9.md#d429-credit-series-round-76-the-simulator-carries-the-credit-path-s9-05). Credit series round 76: the simulator carries the credit path (S9-05)
- [D430](archive/decisions/credit-step-9.md#d430-credit-series-round-76-credit-load-and-a-switch-with-carried-transactions-s9-05). Credit series round 76: credit load and a switch with carried transactions (S9-05)
- [D431](archive/decisions/credit-step-9.md#d431-credit-series-round-76-a-rival-batch-scenario-s9-05). Credit series round 76: a rival-batch scenario (S9-05)
- [D432](archive/decisions/credit-step-9.md#d432-credit-series-round-76-the-built-in-series-pins-come-from-a-real-build-s9-08-pins-lane). Credit series round 76: the built-in series pins come from a real build (S9-08, pins lane)
- [D433](archive/decisions/credit-step-9.md#d433-credit-series-round-76-a-multi-batch-example-series-separate-from-exampleparams-s9-09-pins-lane). Credit series round 76: a multi-batch example series, separate from `ExampleParams` (S9-09, pins lane)
- [D434](archive/decisions/credit-step-9.md#d434-credit-series-round-76-the-vectors-name-every-g261-hash-s9-11-pins-lane). Credit series round 76: the vectors name every G26.1 hash (S9-11, pins lane)
- [D435](archive/decisions/credit-step-9.md#d435-credit-series-round-76-the-batch-follow-walk-is-cached-and-checked-on-read-a-batch-dropped-at-runtime-shows-in-skipped-red-218-blue-099). Credit series round 76: the batch-follow walk is cached and checked on read; a batch dropped at runtime shows in skipped (RED-218, BLUE-099)
- [D436](archive/decisions/credit-step-9.md#d436-credit-series-round-77-s9-13s-property-tests-on-the-credit-path-each-run-on-a-broken-copy-too-suite-lane). Credit series round 77: S9-13's property tests on the credit path, each run on a broken copy too (suite lane)
- [D437](archive/decisions/credit-step-9.md#d437-credit-series-round-77-s9-15s-worked-examples-te-7-and-pp-11-as-tests-suite-lane). Credit series round 77: S9-15's worked examples TE 7 and PP 11 as tests (suite lane)
- [D438](archive/decisions/credit-step-9.md#d438-credit-series-round-77-the-consensus-audit-is-rewritten-for-the-credit-series-s9-16-follows-lane). Credit series round 77: the consensus audit is rewritten for the Credit series (S9-16, follows lane)
- [D439](archive/decisions/credit-step-9.md#d439-credit-series-round-77-the-cluster-and-sandbox-build-the-credit-path-s9-06). Credit series round 77: the cluster and sandbox build the credit path (S9-06)
- [D440](archive/decisions/credit-step-9.md#d440-credit-series-round-77-a-time-limit-on-the-clusters-stop-orange-061-p5). Credit series round 77: a time limit on the cluster's stop (ORANGE-061 P5)
- [D441](archive/decisions/credit-step-9.md#d441-credit-series-round-77-which-path-gives-the-clusters-verdict). Credit series round 77: which path gives the cluster's verdict
- [D442](archive/decisions/credit-step-9.md#d442-credit-series-round-77-a-fuzz-target-for-every-credit-series-decoder-s9-14-pins-lane). Credit series round 77: a fuzz target for every Credit-series decoder (S9-14, pins lane)
- [D443](archive/decisions/credit-step-9.md#d443-credit-series-round-77-a-test-compares-every-printed-id-with-a-build-s9-10-pins-lane). Credit series round 77: a test compares every printed id with a build (S9-10, pins lane)
- [D444](archive/decisions/credit-step-9.md#d444-unused-round-77-part-a). Unused (Round 77 Part A)
- [D445](archive/decisions/credit-step-9.md#d445-credit-series-round-78-one-home-for-the-credit-paths-reads-for-either-kind-of-series-c461-s9-25). Credit series round 78: one home for the credit path's reads, for either kind of series (C46.1, S9-25)
- [D446](archive/decisions/credit-step-9.md#d446-credit-series-round-78-the-c44-sweep-asks-each-pool-of-each-peer-at-most-once-a-round-and-only-with-room). Credit series round 78: the C44 sweep asks each pool of each peer at most once a round, and only with room
- [D447](archive/decisions/credit-step-9.md#d447-credit-series-round-78-layers-a-node-lacks-on-what-it-holds-are-asked-for). Credit series round 78: layers a node lacks on what it holds are asked for
- [D448](archive/decisions/credit-step-9.md#d448-credit-series-round-78-an-implied-series-pool-items-are-kept-over-a-restart-s9-25-c464). Credit series round 78: an implied series' pool items are kept over a restart (S9-25, C46.4)
- [D449](archive/decisions/credit-step-9.md#d449-credit-series-round-78-the-clusters-default-verdict-includes-the-credit-path-undoes-d441s-split). Credit series round 78: the cluster's default verdict includes the credit path (undoes D441's split)
- [D450](archive/decisions/credit-step-9.md#d450-credit-series-round-78-the-cross-version-vectors-are-re-baselined-under-the-step-3-tags-s9-12-suite-lane). Credit series round 78: the cross-version vectors are re-baselined under the step 3 tags (S9-12, suite lane)
- [D451](archive/decisions/credit-step-9.md#d451-credit-series-round-78-a-displaced-or-pending-transaction-of-a-replaced-batch-versions-pool-is-void-in-the-engine-too-s9-13-pp-62s-last-row-suite-lane). Credit series round 78: a displaced or pending transaction of a replaced batch version's pool is void in the engine too (S9-13, PP 6.2's last row, suite lane)
- [D452](archive/decisions/credit-step-9.md#d452-credit-series-round-78-superseded-marks-in-the-step-6-archive-and-the-audit-names-c46-s9-20-pins-lane). Credit series round 78: superseded marks in the step 6 archive, and the audit names C46 (S9-20, pins lane)
- [D453](archive/decisions/credit-step-9.md#d453-credit-series-round-78-every-package-has-a-module-page-naming-its-current-types-s9-18-pins-lane). Credit series round 78: every package has a module page naming its current types (S9-18, pins lane)
- [D474](archive/decisions/credit-step-9.md#d474-credit-series-round-79-c44s-turned-away-case-runs-on-a-small-implied-test-series-suite-lane-black-r78-d-option-a). Credit series round 79: C44's turned-away case runs on a small implied test series (suite lane; Black R78 D option (a))
- [D475](archive/decisions/credit-step-9.md#d475-credit-series-round-79-pushheld-waits-for-the-pool-entry-too-the-tests809-flake-suite-lane). Credit series round 79: `pushHeld` waits for the pool entry too (the TestS809 flake, suite lane)
- [D476](archive/decisions/credit-step-9.md#d476-credit-series-round-79-the-whole-step-test-of-step-9-s9-24). Credit series round 79: the whole-step test of step 9 (S9-24)
- [D477](archive/decisions/credit-step-9.md#d477-credit-series-round-79-s9-22s-case-joins-the-step-8-joins). Credit series round 79: S9-22's case joins the step 8 joins
- [D478](archive/decisions/credit-step-9.md#d478-credit-series-round-79-cli-reads-of-the-pool-history-layers-per-level-settlement-and-credit-chain-s9-03-follows-lane). Credit series round 79: CLI reads of the pool history, layers per level, settlement and credit chain (S9-03, follows lane)
- [D479](archive/decisions/credit-step-9.md#d479-credit-series-round-79-poon-credit-batch-a-credits-batch-and-its-kind). Credit series round 79: poon credit batch, a credit's batch and its kind
- [D480](archive/decisions/credit-step-9.md#d480-credit-series-round-79-poon-policy-build-reads-and-sets-the-building-choices-g9-13). Credit series round 79: poon policy build reads and sets the building choices (G9-13)
- [D481](archive/decisions/credit-step-9.md#d481-credit-series-round-79-s9-03-first-part-old-names-dropped). Credit series round 79: S9-03 first part, old names dropped
- [D482](archive/decisions/credit-step-9.md#d482-credit-series-round-79-overview-pages-in-credit-series-terms-format-2-and-variable-supply-become-records-s9-17-g272). Credit series round 79: overview pages in credit-series terms; format 2 and variable supply become records (S9-17, G27.2)
- [D483](archive/decisions/credit-step-9.md#d483-credit-series-round-79-guides-features-readme-in-the-new-words-s9-19-s9-21-g274-g276-g277). Credit series round 79: guides, FEATURES, README in the new words (S9-19, S9-21; G27.4, G27.6, G27.7)
- [D487](archive/decisions/credit-step-9.md#d487-credit-series-round-79-a-batch-layer-counted-is-told-to-peers-by-its-versions-release-s9-26). Credit series round 79: a batch layer counted is told to peers by its version's release (S9-26)
- [D488](archive/decisions/credit-step-9.md#d488-credit-series-round-79-batch-layers-asked-for-every-version-taken-or-stated-heavier-s9-26). Credit series round 79: batch layers asked for every version taken or stated heavier (S9-26)
- [D495](archive/decisions/credit-step-9.md#d495-credit-series-round-79-the-owners-w-51-answer-pre-tag-compatibility-paths-go-at-the-first-tag). Credit series round 79: the owner's W-51 answer, pre-tag compatibility paths go at the first tag
- [D496](archive/decisions/credit-step-9.md#d496-credit-series-round-80-the-versions-check-a-paced-ask-that-never-ends-c471). Credit series round 80: the versions check, a paced ask that never ends (C47.1)
- [D497](archive/decisions/credit-step-9.md#d497-credit-series-round-80-a-batch-layers-ask-is-never-dropped-c472). Credit series round 80: a batch layers ask is never dropped (C47.2)
- [D498](archive/decisions/credit-step-9.md#d498-credit-series-round-80-the-credit-items-floor-a-peer-below-it-is-refused-at-the-hello-s9-23-suite-lane-w-51--a-d495). Credit series round 80: the credit-items floor; a peer below it is refused at the hello (S9-23, suite lane; W-51 = A, D495)
- [D499](archive/decisions/credit-step-9.md#d499-credit-series-round-80-no-release-is-sent-as-14-or-19-taking-them-stays-s9-23-suite-lane). Credit series round 80: no release is sent as 14 or 19; taking them stays (S9-23, suite lane)
- [D500](archive/decisions/credit-step-9.md#d500-credit-series-round-80-credit-path-forms-of-the-pools-unspent-tx-and-pending-reads-s9-03-gui-r17). Credit series round 80: credit-path forms of the pools, unspent, tx and pending reads (S9-03, GUI R17)
- [D501](archive/decisions/credit-step-9.md#d501-credit-series-round-80-the-address-read-defaults-to-the-credit-path-the-layers-read-drops-its-entry-flag-s9-03). Credit series round 80: the address read defaults to the credit path; the layers read drops its entry flag (S9-03)
- [D502](archive/decisions/credit-step-9.md#d502-credit-series-round-80-poon-tx--credit-path-prints-the-transaction-and-finds-its-credit-s9-03-gui-r17). Credit series round 80: poon tx -credit-path prints the transaction and finds its credit (S9-03, GUI R17)
- [D503](archive/decisions/credit-step-9.md#d503-credit-series-round-80-the-default-build-is-on-the-credit-path-s9-27-sim-lane). Credit series round 80: the default build is on the credit path (S9-27, sim lane)
- [D504](archive/decisions/credit-step-9.md#d504-credit-series-round-80-the-default-work-is-on-the-credit-path-s9-27-sim-lane). Credit series round 80: the default work is on the credit path (S9-27, sim lane)
- [D505](archive/decisions/credit-step-9.md#d505-credit-series-round-80-tip-targets-and-grind-on-the-credit-path-s9-27-sim-lane). Credit series round 80: tip targets, and grind on the credit path (S9-27, sim lane)
- [D509](archive/decisions/credit-step-9.md#d509-credit-series-round-80-a-chases-wait-resets-on-any-gain-of-the-pools-weight). Credit series round 80: a chase's wait resets on any gain of the pool's weight
- [D510](archive/decisions/credit-step-9.md#d510-credit-series-round-80-a-restarted-node-is-weighed-into-its-peers-layers-at-once-not-at-the-regular-check-sim-lane-in-round). Credit series round 80: a restarted node is weighed into its peers' layers at once, not at the regular check (sim lane, in-round)
- [D511](archive/decisions/credit-step-9.md#d511-credit-series-round-80-layered-searches-start-near-the-tip-and-go-back-a-segment-at-a-time-a-finished-one-is-not-repeated-on-a-reconnect-red-221-blue-100). Credit series round 80: layered searches start near the tip and go back a segment at a time; a finished one is not repeated on a reconnect (RED-221, BLUE-100)
- [D512](archive/decisions/credit-step-9.md#d512-credit-series-round-81-the-default-stops-the-pool-wide-pushes-and-finders-except-what-only-that-path-carries-s9-04-sim-lane). Credit series round 81: the default stops the pool-wide pushes and finders, except what only that path carries (S9-04, sim lane)
- [D513](archive/decisions/credit-step-9.md#d513-credit-series-round-81-s9-24s-last-clause-and-the-simulators-workload-sim-lane). Credit series round 81: S9-24's last clause, and the simulator's workload (sim lane)
- [D514](archive/decisions/credit-step-9.md#d514-credit-series-round-81-get-v1layers-and-bounty-posts-rpc-entry-are-kept-past-s9-04-sim-lane). Credit series round 81: GET /v1/layers and bounty post's RPC entry are kept past S9-04 (sim lane)
- [D515](archive/decisions/credit-step-9.md#d515-credit-series-round-81-the-other-feature-floors-w-71-suite-lane). Credit series round 81: the other feature floors (W-71, suite lane)
- [D516](archive/decisions/credit-step-9.md#d516-credit-series-round-81-the-retire-plans-step-3-first-part-suite-lane). Credit series round 81: the retire plan's step 3, first part (suite lane)
- [D517](archive/decisions/credit-step-9.md#d517-credit-series-round-81-a-rival-pushed-during-catch-up-is-kept-and-taken-after-the-chain-follows-lane). Credit series round 81: a rival pushed during catch-up is kept and taken after the chain (follows lane)
- [D518](archive/decisions/credit-step-9.md#d518-credit-series-round-81-the-tip-is-passed-on-again-after-a-catch-up-raised-its-weight-follows-lane). Credit series round 81: the tip is passed on again after a catch-up raised its weight (follows lane)
- [D519](archive/decisions/credit-step-9.md#d519-credit-series-round-81-the-pool-wide-paths-other-single-entry-decisions-marked-superseded-pins-lane). Credit series round 81: the pool-wide path's other single-entry decisions marked superseded (pins lane)
- [D520](archive/decisions/credit-step-9.md#d520-credit-series-round-81-the-docs-for-s9-04-and-s9-27-pins-lane). Credit series round 81: the docs for S9-04 and S9-27 (pins lane)
- [D521](archive/decisions/credit-step-9.md#d521-credit-series-round-81-layered-search-marks-are-keyed-on-what-this-node-holds-never-on-the-weight-a-peer-states-red-222-blue-101). Credit series round 81: layered search marks are keyed on what this node holds, never on the weight a peer states (RED-222, BLUE-101)
- [D522](archive/decisions/credit-step-9.md#d522-credit-series-round-82-a-rival-claim-on-the-credit-path-s9-28-sim-lane). Credit series round 82: a rival claim on the credit path (S9-28, sim lane)
- [D523](archive/decisions/credit-step-9.md#d523-credit-series-round-82-a-credit-path-rival-claim-reaches-every-node-s9-28-sim-lane). Credit series round 82: a credit-path rival claim reaches every node (S9-28, sim lane)
- [D524](archive/decisions/credit-step-9.md#d524-credit-series-round-82-what-stays-until-the-tags-floor-s9-28-term-6-sim-lane). Credit series round 82: what stays until the tag's floor (S9-28 term 6, sim lane)
- [D525](archive/decisions/credit-step-9.md#d525-credit-series-round-82-red-219-is-met-by-blue-100-and-blue-101-follows-lane). Credit series round 82: RED-219 is met by BLUE-100 and BLUE-101 (follows lane)
- [D526](archive/decisions/credit-step-9.md#d526-credit-series-round-82-condition-waits-in-two-timing-sensitive-tests-follows-lane). Credit series round 82: condition waits in two timing-sensitive tests (follows lane)
- [D527](archive/decisions/credit-step-9.md#d527-credit-series-round-82-a-cli-command-and-rpc-form-that-add-a-batch-layer-suite-lane). Credit series round 82: a CLI command and RPC form that add a batch layer (suite lane)
- [D528](archive/decisions/credit-step-9.md#d528-credit-series-round-82-the-whole-step-tests-batch-layers-go-through-the-cli-suite-lane). Credit series round 82: the whole-step test's batch layers go through the CLI (suite lane)
- [D529](archive/decisions/credit-step-9.md#d529-credit-series-round-82-the-docs-for-s9-28-pins-lane). Credit series round 82: the docs for S9-28 (pins lane)
- [D530](archive/decisions/credit-step-9.md#d530-credit-series-round-82-where-each-whole-step-term-is-shown-pins-lane). Credit series round 82: where each whole-step term is shown (pins lane)

### Index of archived entries (D536 to D595, clean-up)

- [D536](archive/decisions/clean-up.md#d536-clean-up-round-84-releases-taken-while-a-peer-is-verified-are-sent-once-it-is-verified-ci-lane-cu-02). Clean-up round 84: releases taken while a peer is verified are sent once it is verified (ci lane, CU-02)
- [D537](archive/decisions/clean-up.md#d537-clean-up-round-84-blue098s-linear-time-check-is-a-ratio-in-the-same-run-ci-lane-cu-12-part). Clean-up round 84: Blue098's linear-time check is a ratio in the same run (ci lane, CU-12 part)
- [D538](archive/decisions/clean-up.md#d538-clean-up-round-84-dropping-a-pool-entry-from-the-target-index-is-o1-order-kept-ci-lane). Clean-up round 84: dropping a pool entry from the target index is O(1), order kept (ci lane)
- [D539](archive/decisions/clean-up.md#d539-clean-up-round-84-scriptscheckssh-the-local-mirror-of-ci-code-lane-cu-05). Clean-up round 84: scripts/checks.sh, the local mirror of CI (code lane, CU-05)
- [D540](archive/decisions/clean-up.md#d540-clean-up-round-84-the-credit-range-on-pools--credit-path-rows-code-lane-cu-17). Clean-up round 84: the credit range on pools -credit-path rows (code lane, CU-17)
- [D541](archive/decisions/clean-up.md#d541-clean-up-round-84-an-offers-level-by-name-in-bounty-list-code-lane-cu-18). Clean-up round 84: an offer's level by name in bounty list (code lane, CU-18)
- [D542](archive/decisions/clean-up.md#d542-unused-source-round-84-part-a). Unused (Source round 84 Part A)
- [D543](archive/decisions/clean-up.md#d543-unused-source-round-84-part-a). Unused (Source round 84 Part A)
- [D544](archive/decisions/clean-up.md#d544-clean-up-round-84-the-docs-sweep-reads-living-pages-not-records-cu-14-docs-lane). Clean-up round 84: the docs sweep reads living pages, not records (CU-14, docs lane)
- [D545](archive/decisions/clean-up.md#d545-clean-up-round-84-the-cu-11-dead-code-report-and-its-tool-docs-lane). Clean-up round 84: the CU-11 dead-code report and its tool (docs lane)
- [D546](archive/decisions/clean-up.md#d546-clean-up-round-84-the-batch-rows-old-range-names-dropped-code-lane-cu-09). Clean-up round 84: the batch rows' old range names dropped (code lane, CU-09)
- [D547](archive/decisions/clean-up.md#d547-clean-up-round-84-the-last-old-names-dropped-the-tables-old-name-map-removed-code-lane-cu-09). Clean-up round 84: the last old names dropped; the table's old-name map removed (code lane, CU-09)
- [D573](archive/decisions/clean-up.md#d573-clean-up-round-85-the-nine-unreachable-functions-removed-code-lane-cu-11). Clean-up round 85: the nine unreachable functions removed (code lane, CU-11)
- [D574](archive/decisions/clean-up.md#d574-clean-up-round-85-the-d515-always-true-gates-removed-on-c48-code-lane-cu-11). Clean-up round 85: the D515 always-true gates removed, on C48 (code lane, CU-11)
- [D575](archive/decisions/clean-up.md#d575-clean-up-round-85-the--credit-path-help-after-s8-19-code-lane). Clean-up round 85: the -credit-path help after S8-19 (code lane)
- [D576](archive/decisions/clean-up.md#d576-clean-up-round-85-a-walk-that-reached-held-history-counts-as-ended-for-flushnoted-ci-lane-cu-12-c331). Clean-up round 85: a walk that reached held history counts as ended for flushNoted (ci lane, CU-12, C33.1)
- [D577](archive/decisions/clean-up.md#d577-clean-up-round-85-the-serving-raw-test-peer-r27-test-kit-row-c44-path-2s-waits-are-the-request-pace-ci-lane-cu-12). Clean-up round 85: the serving raw test peer (R27 test-kit row); C44 path 2's waits are the request pace (ci lane, CU-12)
- [D578](archive/decisions/clean-up.md#d578-unused-source-round-85-part-a). Unused (Source round 85 Part A)
- [D579](archive/decisions/clean-up.md#d579-unused-source-round-85-part-a). Unused (Source round 85 Part A)
- [D580](archive/decisions/clean-up.md#d580-clean-up-round-85-stale-until-code-comments-brought-to-the-present-docs-lane). Clean-up round 85: stale "until" code comments brought to the present (docs lane)
- [D581](archive/decisions/clean-up.md#d581-clean-up-round-85-cu-15s-groundwork-docs-lane). Clean-up round 85: CU-15's groundwork (docs lane)
- [D582](archive/decisions/clean-up.md#d582-clean-up-round-86-a-bundles-unknown-key-says-a-newer-release-made-it-code-lane-cu-15-w-62). Clean-up round 86: a bundle's unknown key says a newer release made it (code lane, CU-15, W-62)
- [D583](archive/decisions/clean-up.md#d583-clean-up-round-86-every-bound-round-trips-through-a-bundle-code-lane-cu-15-w-63). Clean-up round 86: every bound round-trips through a bundle (code lane, CU-15, W-63)
- [D584](archive/decisions/clean-up.md#d584-clean-up-round-86-an-unknown-key-or-level-refuses-that-grind-job-which-is-kept-byte-for-byte-code-lane-cu-15-w-64-w-72). Clean-up round 86: an unknown key or level refuses that grind job, which is kept byte for byte (code lane, CU-15, W-64, W-72)
- [D585](archive/decisions/clean-up.md#d585-clean-up-round-86-the-build-sections-size-is-checked-where-it-is-written-code-lane-cu-15-w-65). Clean-up round 86: the build section's size is checked where it is written (code lane, CU-15, W-65)
- [D586](archive/decisions/clean-up.md#d586-clean-up-round-86-a-later-rivals-rule-loads-as-the-default-code-lane-cu-15-w-66). Clean-up round 86: a later rivals rule loads as the default (code lane, CU-15, W-66)
- [D587](archive/decisions/clean-up.md#d587-clean-up-round-86-tests804chooseat10kportionss-bound-is-relative-and-in-cpu-time-ci-lane-cu-12). Clean-up round 86: TestS804ChooseAt10kPortions's bound is relative and in CPU time (ci lane, CU-12)
- [D588](archive/decisions/clean-up.md#d588-clean-up-round-86-c48-term-4-the-four-field-pong-and-peer-list-forms-removed-follow-replies-and-frames-keep-theirs-ci-lane-cu-11). Clean-up round 86: C48 term 4, the four-field pong and peer-list forms removed; follow replies and frames keep theirs (ci lane, CU-11)
- [D589](archive/decisions/clean-up.md#d589-clean-up-round-87-a-later-grind-job-target-or-hours-form-refuses-that-job-code-lane-w-73). Clean-up round 87: a later grind job target or hours form refuses that job (code lane, W-73)
- [D590](archive/decisions/clean-up.md#d590-clean-up-round-87-a-write-typing-a-refused-job-is-invalid-code-lane-w-73). Clean-up round 87: a write typing a refused job is invalid (code lane, W-73)
- [D591](archive/decisions/clean-up.md#d591-clean-up-round-87-check-times-on-the-local-4-core-container-every-timeout-keeps-a-third-of-margin-cu-04-r87-a). Clean-up round 87: check times on the local 4-core container; every timeout keeps a third of margin (CU-04, R87 A)
- [D592](archive/decisions/clean-up.md#d592-clean-up-round-87-maxtips-maxunplaced-the-release-pace-and-a-layers-asks-wait-as-host-settings-only-tests-set-cu-13-r87-a). Clean-up round 87: maxTips, maxUnplaced, the release pace and a layers ask's wait as host settings only tests set (CU-13, R87 A)
- [D593](archive/decisions/clean-up.md#d593-clean-up-round-87-faster-tests-that-check-the-same-things-cu-13-r87-a). Clean-up round 87: faster tests that check the same things (CU-13, R87 A)
- [D594](archive/decisions/clean-up.md#d594-clean-up-round-87-the-rival-cursor-picks-no-more-than-the-peers-have-room-for-s9-22-join-timeout-r87-a-black-part-d-item). Clean-up round 87: the rival cursor picks no more than the peers have room for (S9-22 join timeout, R87 A). Black Part D item
- [D595](archive/decisions/clean-up.md#d595-clean-up-round-87-s9-04-tests-wait-for-each-link-to-be-verified-before-pushing-r87-a-tests-only). Clean-up round 87: S9-04 tests wait for each link to be verified before pushing (R87 A, tests only)

### Index of archived entries (D597 to D608, Credit-series only 1)

- [D597](archive/decisions/credit-series-only-1.md#d597-credit-series-only-co-01s-map-the-split-into-two-milestones-and-r89-a-triage). Credit-series only: CO-01's map, the split into two milestones, and R89 A triage
- [D598](archive/decisions/credit-series-only-1.md#d598-credit-series-only-the-co-01-map-keeps-types-14-and-19-as-a-batchs-in-memory-forms-and-the-credit-paths-chase-and-serve-helpers-red-223-blue-102). Credit-series only: the CO-01 map keeps types 14 and 19 as a batch's in-memory forms, and the credit path's chase and serve helpers (RED-223, BLUE-102)
- [D599](archive/decisions/credit-series-only-1.md#d599-co-02-the-pool-wide-wire-and-network-path-is-removed). CO-02: the pool-wide wire and network path is removed
- [D601](archive/decisions/credit-series-only-1.md#d601-credit-series-only-the-p2p-keys-and-config-fields-only-the-pool-wide-path-read-are-removed-red-225-blue-103). Credit-series only: the p2p keys and Config fields only the pool-wide path read are removed (RED-225, BLUE-103)
- [D602](archive/decisions/credit-series-only-1.md#d602-co-03-co-11-and-co-05s-get-v1layers-the-grind-jobs-pool_wide-the-clusters--pool-wide-and-the-pool-wide-layers-read-are-removed). CO-03, CO-11 and CO-05's `GET /v1/layers`: the grind job's `pool_wide`, the cluster's `-pool-wide` and the pool-wide layers read are removed
- [D603](archive/decisions/credit-series-only-1.md#d603-credit-series-only-a-grind-job-with-a-txtid-target-or-a-hash-with-no-level-is-refused-red-226-blue-104). Credit-series only: a grind job with a `tx:TID` target, or a hash with no level, is refused (RED-226, BLUE-104)
- [D604](archive/decisions/credit-series-only-1.md#d604-credit-series-only-the-headers-stated-weight-and-five-hello-features-are-retired-w-74-co-04-co-14-and-the-rest-of-co-05-move-to-milestone-2). Credit-series only: the header's stated weight and five hello features are retired (W-74); CO-04, CO-14 and the rest of CO-05 move to milestone 2
- [D605](archive/decisions/credit-series-only-1.md#d605-credit-series-only-co-06s-last-part-and-co-07s-milestone-1-part). Credit-series only: CO-06's last part and CO-07's milestone 1 part
- [D606](archive/decisions/credit-series-only-1.md#d606-credit-series-only-c501-runs-every-bound-on-bs-host-a-guard-checks-every-bound-reaches-the-node-red-227-blue-105). Credit-series only: C50.1 runs every bound on b's host; a guard checks every bound reaches the node (RED-227, BLUE-105)
- [D607](archive/decisions/credit-series-only-1.md#d607-credit-series-only-milestone-1-the-final-check-starts-co-09). Credit-series only, milestone 1: the final check starts (CO-09)
- [D608](archive/decisions/credit-series-only-1.md#d608-credit-series-only-a-kind-1-bounty-offer-does-not-travel-the--pool-wide-help-says-it-stays-on-this-node-red-228-blue-106). Credit-series only: a kind 1 bounty offer does not travel; the -pool-wide help says it stays on this node (RED-228, BLUE-106)

### Index of archived entries (D610 to D629, Credit-series only 2)

- [D610](archive/decisions/credit-series-only-2.md#d610-co-12a-the-pool-wide-historys-readers-go-every-read-is-on-the-credit-path). CO-12a: the pool-wide history's readers go; every read is on the credit path
- [D611](archive/decisions/credit-series-only-2.md#d611-co-12as-leftovers-the-views-take-only-the-flags-they-read-the-removed-routes-leave-the-docs-and-the-wallet-drops-its-rival-and-ahead-fields-blue-107-blue-108). CO-12a's leftovers: the views take only the flags they read, the removed routes leave the docs, and the wallet drops its rival and ahead fields (BLUE-107, BLUE-108)
- [D613](archive/decisions/credit-series-only-2.md#d613-co-04-with-co-14-s1-s2-and-s20-no-command-builds-submits-exports-or-imports-pool-wide-items). CO-04 with CO-14, S1, S2 and S20: no command builds, submits, exports or imports pool-wide items
- [D614](archive/decisions/credit-series-only-2.md#d614-co-04s-leftovers-build-takes-no-grind-options-of-its-own-and-the-pool-wide-entry-item-codec-goes-blue-109). CO-04's leftovers: build takes no grind options of its own, and the pool-wide entry item codec goes (BLUE-109)
- [D615](archive/decisions/credit-series-only-2.md#d615-co-05b-bounty-kind-1-goes-every-offer-is-a-layer-at-a-level-on-a-target). CO-05b: bounty kind 1 goes; every offer is a layer at a level on a target
- [D616](archive/decisions/credit-series-only-2.md#d616-co-05bs-leftover-no-bounty-offer-carries-a-pool-number-the-list-shows-the-pool-from-its-id-blue-110). CO-05b's leftover: no bounty offer carries a pool number; the list shows the pool from its id (BLUE-110)
- [D617](archive/decisions/credit-series-only-2.md#d617-co-12b-the-credit-path-takes-every-transaction-on-its-own). CO-12b: the credit path takes every transaction on its own
- [D618](archive/decisions/credit-series-only-2.md#d618-a-rival-claims-witnesses-are-verified-off-the-lock-again-red-233-blue-111). A rival claim's witnesses are verified off the lock again (RED-233, BLUE-111)
- [D619](archive/decisions/credit-series-only-2.md#d619-co-12c-the-nodes-pool-wide-intake-goes-the-switch-mirror-goes-c525). CO-12c: the node's pool-wide intake goes; the switch mirror goes (C52.5)
- [D620](archive/decisions/credit-series-only-2.md#d620-the-removed-watch-kinds-leave-the-help-and-docs-the-grind-keep-fields-and-layerkeep-go-red-234-blue-112). The removed watch kinds leave the help and docs; the grind keep fields and layer.Keep go (RED-234, BLUE-112)
- [D621](archive/decisions/credit-series-only-2.md#d621-co-12d-the-nodes-pool-logs-snapshots-and-bodies-go-dropped-comes-from-the-credit-set-c526). CO-12d: the node's pool logs, snapshots and bodies go; dropped comes from the credit set (C52.6)
- [D622](archive/decisions/credit-series-only-2.md#d622-doctor-counts-the-batch-versions-logs-the-void-switch-and-versionsjsons-void-list-go-an-old-pools-is-named-red-235-w-79-blue-113). Doctor counts the batch versions' logs; the void switch and versions.json's void list go; an old pools/ is named (RED-235, W-79, BLUE-113)
- [D623](archive/decisions/credit-series-only-2.md#d623-co-10-the-simulator-runs-the-credit-path-alone-the-engines-pool-wide-core-goes-c51). CO-10: the simulator runs the credit path alone; the engine's pool-wide core goes (C51)
- [D624](archive/decisions/credit-series-only-2.md#d624-a-large-series-followed-whole-lists-its-pools-in-use-from-the-credit-path-the-entry-grinding-threads-go-red-236-blue-114). A large series followed whole lists its pools in use from the credit path; the entry-grinding threads go (RED-236, BLUE-114)
- [D625](archive/decisions/credit-series-only-2.md#d625-co-12e-pkghistory-pkgentry-pkgchase-and-the-pool-wide-mempool-go-sim-load-counts-ties-apart-c527-c528). CO-12e: pkg/history, pkg/entry, pkg/chase and the pool-wide mempool go; sim load counts ties apart (C52.7, C52.8)
- [D626](archive/decisions/credit-series-only-2.md#d626-grind-auto-picks-by-what-the-engine-runs-a-gpu-plan-runs-the-cpus-hasher-on-the-cpus-cores-bench-measures-that-path-red-237-blue-115). Grind auto picks by what the engine runs; a GPU plan runs the CPU's hasher on the CPU's cores; bench measures that path (RED-237, BLUE-115)
- [D627](archive/decisions/credit-series-only-2.md#d627-co-07b-and-co-15-close-nodeclose-stops-the-aging-timer-before-it-takes-the-nodes-lock-blacks-r104-d-note). CO-07b and CO-15 close; node.Close stops the aging timer before it takes the node's lock (Black's R104 D note)
- [D628](archive/decisions/credit-series-only-2.md#d628-credit-series-only-milestone-2-the-final-check-starts-co-13). Credit-series only, milestone 2: the final check starts (CO-13)
- [D629](archive/decisions/credit-series-only-2.md#d629-fixed-findings-read-fixed-in-their-files-and-the-index-and-a-test-keeps-them-so-red-238-blue-116). Fixed findings read fixed in their files and the index, and a test keeps them so (RED-238, BLUE-116)

### Index of archived entries (GUI: D454 to D572, D630, D631)

- [D454](archive/decisions/gui-up-to-credit-series-only.md#d454-gui-round-8-the-views-read-only-the-credit-series-json-names-and-the-checks-strip-the-old-ones-g9-01). GUI round 8: the views read only the credit-series JSON names, and the checks strip the old ones (G9-01)
- [D455](archive/decisions/gui-up-to-credit-series-only.md#d455-gui-round-8-screens-in-the-credit-series-words-g9-03). GUI round 8: screens in the credit-series words (G9-03)
- [D456](archive/decisions/gui-up-to-credit-series-only.md#d456-gui-round-8-watch-shows-the-credit-paths-kinds-g9-02). GUI round 8: Watch shows the credit path's kinds (G9-02)
- [D457](archive/decisions/gui-up-to-credit-series-only.md#d457-unused-gui-round-8-part-a). Unused (GUI Round 8 Part A)
- [D458](archive/decisions/gui-up-to-credit-series-only.md#d458-unused-gui-round-8-part-a). Unused (GUI Round 8 Part A)
- [D459](archive/decisions/gui-up-to-credit-series-only.md#d459-gui-round-9-the-batch-forms-run-poon-batch-g9-09). GUI round 9: the batch forms run `poon batch` (G9-09)
- [D460](archive/decisions/gui-up-to-credit-series-only.md#d460-gui-round-9-the-batch-chain-and-rival-versions-g9-04). GUI round 9: the batch chain and rival versions (G9-04)
- [D461](archive/decisions/gui-up-to-credit-series-only.md#d461-unused-gui-round-9-part-a). Unused (GUI Round 9 Part A)
- [D462](archive/decisions/gui-up-to-credit-series-only.md#d462-gui-round-10-new-series-parameters-takes-every-field-g9-10-gb-01). GUI round 10: New series parameters takes every field (G9-10, GB-01)
- [D463](archive/decisions/gui-up-to-credit-series-only.md#d463-gui-round-10-follow-and-unfollow-by-batch-g9-12). GUI round 10: follow and unfollow by batch (G9-12)
- [D464](archive/decisions/gui-up-to-credit-series-only.md#d464-gui-round-10-release-a-batch-holds-the-batch-id-and-takes-a-path-only-guired-r9-notes). GUI round 10: Release a batch holds the batch id and takes a path only (GUI/Red R9 notes)
- [D465](archive/decisions/gui-up-to-credit-series-only.md#d465-gui-round-11-the-credits-view-a-credits-chain-head-and-proofs-g9-05). GUI round 11: the Credits view, a credit's chain, head and proofs (G9-05)
- [D466](archive/decisions/gui-up-to-credit-series-only.md#d466-gui-round-11-the-pool-view-waits-on-a-poon-read-of-the-pool-history-g9-06). GUI round 11: the pool view waits on a `poon` read of the pool history (G9-06)
- [D467](archive/decisions/gui-up-to-credit-series-only.md#d467-unused-gui-round-11-part-a). Unused (GUI Round 11 Part A)
- [D468](archive/decisions/gui-up-to-credit-series-only.md#d468-gui-round-12-claim-a-credit-says-whether-the-batch-is-open-or-closed-g9-08). GUI round 12: Claim a credit says whether the batch is open or closed (G9-08)
- [D469](archive/decisions/gui-up-to-credit-series-only.md#d469-gui-round-12-layers-and-settlement-per-level-wait-on-poon-reads-g9-07). GUI round 12: layers and settlement per level wait on `poon` reads (G9-07)
- [D470](archive/decisions/gui-up-to-credit-series-only.md#d470-unused-gui-round-12-part-a). Unused (GUI Round 12 Part A)
- [D471](archive/decisions/gui-up-to-credit-series-only.md#d471-gui-round-13-build-grind-work-and-bounty-at-a-level-g9-11). GUI round 13: build, grind, work and bounty at a level (G9-11)
- [D472](archive/decisions/gui-up-to-credit-series-only.md#d472-gui-round-13-step-8-node-policy-settings-g9-13-partly). GUI round 13: step 8 node policy settings (G9-13, partly)
- [D473](archive/decisions/gui-up-to-credit-series-only.md#d473-gui-round-13-an-onresult-that-throws-is-reported-gb-10). GUI round 13: an `onResult` that throws is reported (GB-10)
- [D484](archive/decisions/gui-up-to-credit-series-only.md#d484-gui-round-14-the-gui-guide-in-the-credit-series-words-g9-16). GUI round 14: the GUI guide in the credit-series words (G9-16)
- [D485](archive/decisions/gui-up-to-credit-series-only.md#d485-gui-round-14-parity-fails-on-a-stale-terminal-only-entry-g9-15). GUI round 14: parity fails on a stale terminal-only entry (G9-15)
- [D486](archive/decisions/gui-up-to-credit-series-only.md#d486-gui-round-14-add-a-layer-keeps-the-builds-series-red-r13-b-note-2). GUI round 14: Add a layer keeps the build's series (Red R13 B note 2)
- [D489](archive/decisions/gui-up-to-credit-series-only.md#d489-gui-round-15-the-credit-paths-reads-in-the-credits-view-g9-06-g9-07). GUI round 15: the credit path's reads in the Credits view (G9-06, G9-07)
- [D490](archive/decisions/gui-up-to-credit-series-only.md#d490-gui-round-15-claim-a-credit-reads-poon-credit-batch-the-building-choices-g9-08-g9-13). GUI round 15: Claim a credit reads `poon credit batch`; the building choices (G9-08, G9-13)
- [D491](archive/decisions/gui-up-to-credit-series-only.md#d491-gui-round-15-the-guide-follows-red-r14-b-notes). GUI round 15: the guide follows (Red R14 B notes)
- [D492](archive/decisions/gui-up-to-credit-series-only.md#d492-gui-round-16-the-history-view-reads-the-credit-path-g9-14-in-part). GUI round 16: the History view reads the credit path (G9-14, in part)
- [D493](archive/decisions/gui-up-to-credit-series-only.md#d493-gui-round-16-g9-15-stays-open-and-r16-is-not-the-milestones-last-gui-round). GUI round 16: G9-15 stays open, and R16 is not the milestone's last GUI round
- [D494](archive/decisions/gui-up-to-credit-series-only.md#d494-gui-round-16-the-credits-view-takes-a-credit-from-the-address-bar). GUI round 16: the Credits view takes a credit from the address bar
- [D506](archive/decisions/gui-up-to-credit-series-only.md#d506-gui-round-17-the-guis-last-pool-wide-reads-move-to-the-credit-path-g9-14-done). GUI round 17: the GUI's last pool-wide reads move to the credit path (G9-14 done)
- [D507](archive/decisions/gui-up-to-credit-series-only.md#d507-gui-round-17-the-work-and-pools-defaults-work-on-the-credit-path-s9-27). GUI round 17: the Work and Pools defaults work on the credit path (S9-27)
- [D508](archive/decisions/gui-up-to-credit-series-only.md#d508-gui-round-17-g9-15-closes-the-address-screen-leaves-the-adding-up-to-poon-gui-044). GUI round 17: G9-15 closes; the address screen leaves the adding up to poon (GUI-044)
- [D531](archive/decisions/gui-up-to-credit-series-only.md#d531-gui-round-19-the-batches-table-reads-the-credit-series-names-c-g1-gc-02). GUI round 19: the Batches table reads the credit-series names (C-G1, GC-02)
- [D532](archive/decisions/gui-up-to-credit-series-only.md#d532-gui-round-19-the-watch-check-clicks-a-rows-number-not-its-middle-gc-05). GUI round 19: the watch check clicks a row's number, not its middle (GC-05)
- [D533](archive/decisions/gui-up-to-credit-series-only.md#d533-gui-round-19-gui-records-say-actions-run-gc-06). GUI round 19: GUI records say Actions run (GC-06)
- [D534](archive/decisions/gui-up-to-credit-series-only.md#d534-gui-round-19-no-claim-it-when-the-pending-read-failed-gb-18-gc-16). GUI round 19: no Claim it when the pending read failed (GB-18, GC-16)
- [D535](archive/decisions/gui-up-to-credit-series-only.md#d535-gui-round-19-add-a-layer-offers-the-batch-level-gc-08). GUI round 19: Add a layer offers the batch level (GC-08)
- [D548](archive/decisions/gui-up-to-credit-series-only.md#d548-gui-round-20-the-pools-screen-reads-the-followed-series-then-the-credit-path-a-page-at-a-time-gc-04-gc-12). GUI round 20: the Pools screen reads the followed series, then the credit path a page at a time (GC-04, GC-12)
- [D549](archive/decisions/gui-up-to-credit-series-only.md#d549-gui-round-20-the-bounty-view-shows-each-offers-level-by-poons-name-gc-13-gb-11-gb-09). GUI round 20: the Bounty view shows each offer's level by poon's name (GC-13, GB-11, GB-09)
- [D550](archive/decisions/gui-up-to-credit-series-only.md#d550-gui-round-20-add-a-layer-at-level-batch-hides-pool-and-serial-gc-17-red-r19-b-note-1). GUI round 20: Add a layer at level batch hides Pool and serial (GC-17, Red R19 B note 1)
- [D551](archive/decisions/gui-up-to-credit-series-only.md#d551-gui-round-20-a-batch-version-id-copies-whole-gc-18-red-r19-b-note-2). GUI round 20: a batch version id copies whole (GC-18, Red R19 B note 2)
- [D552](archive/decisions/gui-up-to-credit-series-only.md#d552-gui-round-20-the-network-badge-reads-poon-policy-export--network-gc-10-gb-16). GUI round 20: the network badge reads `poon policy export -network` (GC-10, GB-16)
- [D553](archive/decisions/gui-up-to-credit-series-only.md#d553-gui-round-21-the-pools-screen-stops-after-four-pages-with-no-followed-pool-gc-19-red-r20-b-note). GUI round 21: the Pools screen stops after four pages with no followed pool (GC-19, Red R20 B note)
- [D554](archive/decisions/gui-up-to-credit-series-only.md#d554-gui-round-21-the-e2e-old-name-strip-skips-no-reply-gc-03-gb-03). GUI round 21: the e2e old-name strip skips no reply (GC-03, GB-03)
- [D555](archive/decisions/gui-up-to-credit-series-only.md#d555-gui-round-21-build-a-rival-claim-on-the-credit-path-gc-07). GUI round 21: Build a rival claim on the credit path (GC-07)
- [D556](archive/decisions/gui-up-to-credit-series-only.md#d556-gui-round-21-gb-17-is-closed-gc-11). GUI round 21: GB-17 is closed (GC-11)
- [D557](archive/decisions/gui-up-to-credit-series-only.md#d557-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D558](archive/decisions/gui-up-to-credit-series-only.md#d558-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D559](archive/decisions/gui-up-to-credit-series-only.md#d559-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D560](archive/decisions/gui-up-to-credit-series-only.md#d560-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D561](archive/decisions/gui-up-to-credit-series-only.md#d561-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D562](archive/decisions/gui-up-to-credit-series-only.md#d562-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D563](archive/decisions/gui-up-to-credit-series-only.md#d563-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D564](archive/decisions/gui-up-to-credit-series-only.md#d564-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D565](archive/decisions/gui-up-to-credit-series-only.md#d565-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D566](archive/decisions/gui-up-to-credit-series-only.md#d566-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D567](archive/decisions/gui-up-to-credit-series-only.md#d567-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D568](archive/decisions/gui-up-to-credit-series-only.md#d568-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D569](archive/decisions/gui-up-to-credit-series-only.md#d569-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D570](archive/decisions/gui-up-to-credit-series-only.md#d570-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D571](archive/decisions/gui-up-to-credit-series-only.md#d571-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D572](archive/decisions/gui-up-to-credit-series-only.md#d572-unused-reserved-for-gui-clean-up-rounds-released-at-the-clean-up-end). Unused (reserved for GUI clean-up rounds; released at the clean-up end)
- [D630](archive/decisions/gui-up-to-credit-series-only.md#d630-gui-round-24-the-work-view-shows-a-refused-grind-job-go-04-gb-23). GUI round 24: the Work view shows a refused grind job (GO-04, GB-23)
- [D631](archive/decisions/gui-up-to-credit-series-only.md#d631-gui-round-24-gb-22-closes-as-not-needed-go-05). GUI round 24: GB-22 closes as not needed (GO-05)

### D596. The owner's rule: Credit-series only; nothing built before an agreed release is kept

- **Decision (owner, 2026-12-02):** the design from before the Credit-series update was a prototype. It is not supported and not compatible with the Credit-series node in any way, and nothing built before a release the owner has agreed is kept for compatibility. The node is Credit-series only.
- **What it replaces:** the "until the tag's floor" timing of D524 (what stays while nodes take types 11 to 13) and of W-51 (D495: drop pre-tag compatibility paths at the first tag). Those paths go now, in the "Credit-series only" milestone (`docs/milestones/source/credit-series-only.md`), not at the tag: the pool-wide path (types 11 to 13, D512's exception, `-pool-wide` builds, `-parent`'s pool-wide form, `GET /v1/layers`, bounty's RPC `entry`, the D419 finders, `poolWideAsk`, `notePoolWide`, `carried`, the pool-wide policy switches) and every other pre-Credit-series compatibility form.
- **What it does not change:** no consensus rule of the Credit-series design changes. Two nodes of the new build with the same data must still agree on the valid ledger, and no node policy may make a heavier ledger unacceptable. Black checks each removal for that (hard-fork review), and White is called for the wire and hello-floor changes.
- **Process (owner, 2026-12-02):** lanes are paused; the Grey lead does all of Part A itself and does everything in a milestone, including notifying Rainbow. No part runs over 30 minutes without the lead's own explanation to the owner.

### D600. No part time limit; working rounds use the shorter checks

- **Decision (owner, 2026-12-02):** D596's process line "no part runs over 30 minutes without the lead's own explanation" is withdrawn. It was asked for one long round only and is not a rule. The rest of D596's process line (lanes paused, the lead does all of Part A and everything in a milestone) stands.
- **Checks (owner, "split with check as well"):** a large step is split across rounds, and working rounds run `scripts/checks.sh -skip-long`; full runs are for the milestone's final check (CO-09).
- **Records:** the milestone list and the colour handovers no longer carry the 30-minute line (R90 A).
- **Consensus:** none. Process only.

### D609. Credit-series only, milestone 1's line: no pool-wide data travels between nodes; export and import are the owner's exception

- **Decision (Grey lead, R95 A, with Black, R94 D):** milestone 1 is done when no pool-wide data travels between nodes by the nodes' own messages: no pool-wide type is sent, taken or answered (CO-02, D599), and no kind 1 bounty offer, take or claim moves (BLUE-106, D608). This states D604's line exactly. The one exception is `poon history export` and `POST /v1/history/import`: they move a pool-wide history by file, only when the owner runs them, and every item is fully checked on import. They go with the engine core in milestone 2 (CO-12), with the local `-pool-wide` builds (CO-04, CO-14) and the local kind 1 posting (CO-05b). Kind 1 stopped in milestone 1, not milestone 2 (Red's option 2 declined), under D596's "remove old paths now".
- **Records:** R95 A merges RED-228 (#1064), ORANGE-091 (#1065, no slowdown against the milestone start), Black's R94 D (#1067) and BLUE-106 (#1066, through the lead's PR because #1064 changed the same finding rows). CO-09 restarts on R95 A's final `main`: the lead's full run there, Black's full run on the same commit in R95 D, then Black confirms milestone 1. The R94 runs on `e4d6c80` (the lead's, and Black's dry run) were all ok and stand as dry runs.
- **Consensus:** none.

### D612. The GUI drops its old-version forms first; one shared list with Source

- **Decision (GUI/Grey, 2026-12-03, from the owner's choice on Source Grey's card at 07:06 UTC and the owner's 07:07 message that nothing may be left of the old version):** the GUI removes every form, field, read, test line and word that exists only for the pre-Credit-series version, ahead of Source's removals, so no Source removal ever breaks a GUI screen or check. Source and GUI keep one list of every leftover in both layers, `docs/milestones/shared/old-version-leftovers.md` (order rows X1 to X10, Source rows S1 to S20, GUI rows G1 to G23).
- **What this change removes (X1 to X8):** the Pools view's Export a pool's history and Import a history, and Submit an entry or layer; `-credit-path` on every read (CO-08); the Work view's `tx:TID` and entry-hash targets and Until from reaches; the Watch view's pool-wide kinds (`entry`, `layer`, `selected`, `reverted`, `switch`); the "Also print the hex" boxes (`-bytes`, which only fed `poon submit`); the old `#/explore` link redirect; the e2e old-name strip (Source prints no old name since CU-09, so GB-03 to GB-05 close); old wording in the Bounty, Pools and Watch views. `watch.mjs` builds on the credit path, and the stdin tests use `peers import -`.
- **How the flag check stays green:** each flag or command `poon` still lists that no form sends now has a `LEFT_OUT` (or `LEFT_OUT_CHOICES`, `LEFT_OUT_SUBS`, `TERMINAL_ONLY`) entry naming the S row that removes it. Source does not edit `gui/`; GUI/Grey deletes each entry after that removal (G22).
- **Left for later:** the Simulate form follows CO-10 (G16) and the settings reference follows CO-12d (G17).
- **Consensus:** none. The GUI computes nothing and sends no new flag.
