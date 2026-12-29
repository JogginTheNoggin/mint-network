# Decisions archive: D1 to D346 (up to the end of Credit-series step 6)

## Summary

This file holds decisions D1 to D346, moved unchanged from
[`docs/decisions.md`](../../decisions.md) in Round 56 Part A, when Black
had confirmed Credit-series step 6 (CREDIT-ROUND-54D). It covers every
decision from the first milestone (Go with the standard library only, D1)
through the end of step 6 (D346). Entries are moved whole: no entry is cut,
reworded or renumbered, and their order is the order they had in
`docs/decisions.md`. The one change: relative link targets inside
entries now start with `../../`, so they still reach the same files from
this folder; no visible text changed. In step 9 (S9-20, D452; S9-04, D519), a note line was added under some headings,
saying which later decision supersedes the entry; the entries themselves
are unchanged. `docs/decisions.md` keeps its Summary and one index
line per entry here, linking to it, and new entries still go at the end of
`docs/decisions.md`. The rule is AGENTS.md "Milestone end: archive and
fresh threads" (P5).

## Entries

### D1. Go, standard library only

- **Decision:** The node is written in Go (1.24 at first, see D77 for the
  current version) and imports nothing outside the standard library.
  Superseded in part by D83, which allows a few cryptographic modules.
- **Why:** Go builds a single static binary for every platform, has
  first-class concurrency and networking for later milestones, and ships
  SHA-256 and Ed25519. No third-party code means nothing to audit or pin in
  a consensus implementation.
- **Tier:** Implementation.

### D2. Binary byte form v1

- **Decision:** Every hashed or transmitted object has one canonical binary
  form: big-endian fixed-width integers, variable-length bytes as a U32
  length then the bytes, lists as a U32 count then the items, booleans as
  one byte 0 or 1. Decoders refuse trailing bytes and non-canonical values.
  The exact forms are in [protocol/encoding.md](../../protocol/encoding.md).
- **Why:** The documents show objects as JSON for readability, but hashing
  needs exactly one byte string per object. JSON has many encodings of the
  same value.
- **Tier:** Consensus.

### D3. Domain tags on every hash

- **Decision:** Each kind of hash starts with an ASCII tag: `PoON-address`,
  `PoON-tx`, `PoON-entry`, `PoON-pool`, `PoON-series`, `PoON-witness-v1`,
  `PoON-issuer-v1`. The tid is `H("PoON-tx" ∥ body)`. Layers have no tag
  (D6).
- **Why:** The documents tag addresses, entries and pools. Tagging the tid
  and series_id too means no byte string can be read as two kinds of
  object.
- **Tier:** Consensus.

### D4. series_id

- **Decision:** `series_id = H("PoON-series" ∥ encode(series params))`, with
  the hash named in the params. The issuer witness is not part of it.
- **Why:** The id must commit to every rule. Leaving the issuer witness out
  lets the issuer sign the id itself.
- **Tier:** Consensus.

### D5. Entry nonce only when a minimum entry strength is set

> **Superseded by D238** (note added in step 9, S9-20, D452; the entry below is unchanged): a credit entry and a pool entry hash always end with their nonce (TE 2.6, 2.7). This rule governs the single entry of the pool-wide path, which still runs beside the credit path until a GUI round retires it (S9-03, S9-04).

- **Decision:** The entry hash includes an 8-byte nonce only when the
  series' minimum entry strength is above 0. The wire form always carries a
  nonce field, which must be 0 when the series has none.
- **Why:** This is the main document's rule. A fixed wire form keeps
  decoding independent of the series.
- **Tier:** Consensus.

### D6. Layer hash

> **Superseded by D238** (note added in step 9, S9-20, D452; the entry below is unchanged): a layer is a leveled layer, `H("PO-layer" ∥ level ∥ target ∥ nonce)` at one of four levels. The untagged single-entry layer stays only on the pool-wide path until it is retired (S9-03, S9-04).

- **Decision:** `layer hash = H(entry hash ∥ nonce)` with an 8-byte
  big-endian nonce and no tag.
- **Why:** A layer is the smallest object in the system and the one hashed
  most often. The entry hash inside it is already tagged.
- **Tier:** Consensus.

### D7. Threshold policy rules

- **Decision:** Policy type 1 (threshold) lists 1 to 16 distinct keys and a
  K with 1 ≤ K ≤ n. Its witness data carries exactly K signatures with
  strictly increasing key indices. Key algorithm 1 is Ed25519. Type and
  algorithm numbers are never reused.
- **Why:** Exactly K and increasing indices give each valid witness one
  form, so witnesses cannot be padded or reordered. The key bound declares
  the type's verification cost, as the design requires of every type.
- **Tier:** Consensus (the numbers); series (which ones are allowed).

### D8. What the issuer witness signs

- **Decision:** The issuer's witness signs the message for
  `H("PoON-issuer-v1" ∥ series_id)`, built the same way as a transaction's
  witness message.
- **Why:** Reusing the witness machinery means any policy type can be an
  issuer, and the tag keeps an issuer signature from being reusable as a
  payment signature.
- **Tier:** Series.

### D9. Witness message

- **Decision:** A witness signs `"PoON-witness-v1" ∥ tid`.
- **Why:** The tag stops a signature over a tid from being valid in any
  other context, and the version lets a later witness form coexist.
- **Tier:** Consensus.

### D10. Arbitrary-precision weight

- **Decision:** Credit and weight use `math/big`. A layer of strength s
  credits 2^s, and strength can reach 256.
- **Why:** Lucky layers count in full, so a uint64 could overflow. Weights
  are compared exactly; floating point is never used.
- **Tier:** Consensus.

### D11. Selection and ties

- **Decision:** A node switches only to a strictly heavier valid ledger. At
  equal weight it keeps the one selected first; among new candidates of
  equal weight, the one seen first wins. There is no depth limit on
  switching.
- **Why:** These are the design's rules. "Seen first" is decided by an
  arrival counter, not a clock, so tests are deterministic.
- **Tier:** Consensus (strictly heavier); node policy (which equal ledger).

### D12. Pruning and provisional defaults

- **Decision:** Each pool keeps the selected ledger, the top K other
  branches by weight (ties broken by arrival), and up to Ties branches whose
  weight equals the selected weight. Defaults: K = 8, Ties = 64, at most
  10,000 pending transactions per pool, a seen list of 65,536 items.
- **Why:** The design leaves K to node policy. The Ties slots fix a problem
  found in testing: with K = 0, a fresh entry on the tip with no credit yet
  would be pruned at once and could never gain the layers to be selected.
  All numbers are provisional until the simulator (M7) measures them.
- **Tier:** Node policy.

### D13. Pending transactions that depend on pending ones

- **Decision:** Normally a transaction spending an output that is only
  pending is refused. Transactions carried back after a switch may depend
  on each other; they wait in the pool and become ready once what they
  spend is in the selected ledger. A carried transaction evicts pending
  transactions that conflict with it.
- **Why:** The forwarding document refuses dependents; the main document
  says carried transactions come back one entry per link. Both hold this
  way: no new dependency chains, but the history that was already agreed is
  not lost. Carried transactions were selected before, so they take
  precedence over newer pending ones.
- **Tier:** Node policy.

### D14. Sorting displaced transactions

- **Decision:** After a switch, each transaction of the old segment is
  checked, in its old order, against the new state plus the carried ones
  before it. It is unchanged if the new segment contains it, carried if it
  is still valid, and void otherwise.
- **Why:** This reproduces the design's worked example exactly (Appendix
  A), including chains of carried payments.
- **Tier:** Consensus (void); node policy (carrying is a choice to retry).

### D15. Requested data bypasses the seen list

- **Decision:** Items a node asked for are processed even if their hash is
  in the seen list, and are never forwarded.
- **Why:** A node may have pruned an entry it saw and later need it back to
  follow a heavier ledger.
- **Tier:** Node policy.

### D16. Empty entries are valid

> **Superseded by D238** (note added in step 9, S9-20, D452; the entry below is unchanged): entries are credit entries and pool entries. A pool entry with no credit entries is valid and repeats the head root (TE 4.2; the empty P3 in `pkg/vectors`). This rule governs the single entry of the pool-wide path until it is retired (S9-03, S9-04).

- **Decision:** An entry may hold no transactions.
- **Why:** The design does not forbid it, and an empty entry on the tip
  gives builders something to add layers to when nothing is pending.
- **Tier:** Consensus.

### D17. Fenwick tree and relative weights

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, `pkg/poolhist` keeps a Fenwick tree per branch of pool entries (D249).

- **Decision:** The ledger keeps prefix weights of the selected chain in a
  Fenwick tree and stores off-chain weights relative to their fork point.
- **Why:** A layer on an old entry adds weight to every ledger above it.
  Doing that naively costs O(chain length) per layer.
- **Tier:** Implementation.

### D18. Disagreements between design documents

- **Decision:** Where the documents disagree, the code follows the
  consolidated main document. Instances: the entry nonce (D5), the order of
  hashes inside an entry (by serial, then tid), and one claim witness per
  output.
- **Why:** The main document is the latest and most complete statement of
  the design.
- **Tier:** Consensus.

### D19. Witness size

- **Decision:** The series' witness ceiling limits the encoded size of each
  witness (policy plus data, with length prefixes).
- **Why:** That is what a node stores and sends, so it is the cost the
  ceiling is meant to bound.
- **Tier:** Series.

### D20. Following a mint follows its pool

- **Decision:** Asking the engine to follow one mint makes it follow the
  whole pool of that mint.
- **Why:** All mints of a pool share one ledger. Checking an entry needs
  every transaction in it, whichever mint it belongs to.
- **Tier:** Node policy.

### D21. The store is a log replayed through the engine

- **Decision:** Each followed pool has an append-only log of the entries,
  layers and pending transactions the engine kept, in their canonical byte
  forms, framed with a length and a CRC-32C. On start-up the node replays
  the log through the engine as `Stored` items, so every rule is checked
  again. A torn or corrupt tail is cut off and reported.
- **Why:** Nothing read from disk is trusted, so a damaged or edited file
  can lose data but never make the node accept something invalid. Replaying
  in the original order rebuilds the same tree, selected ledger and pruning
  as before the restart. One file per pool matches the design: a pool is
  the unit a node follows, holds and asks for.
- **Tier:** Node policy (storage is local).

### D22. Write durability

- **Decision:** By default every append is synced to disk before the call
  returns. `no_sync` in the node policy skips that.
- **Why:** Safe by default. What a power loss can lose with `no_sync` is
  only what peers can send again, except a wallet's own pending
  transactions, which the wallet still has. Milestone 7 benchmarks will show
  whether the default costs too much.
- **Tier:** Node policy.

### D23. Compaction keeps the selected ledger first

- **Decision:** A log is rewritten, through a temporary file and a rename,
  when it holds at least 1024 records and more than twice what the node
  still needs. The rewrite lists the selected ledger from the pool_id up,
  then every other held entry by first sighting, each followed by its
  layers, then the ready pending transactions.
- **Why:** Pruned branches and transactions now in entries would otherwise
  grow the log without bound. Writing the selected ledger first means a
  branch of exactly equal weight cannot take its place on replay, so a
  restart never changes which side of a tie the node holds.
- **Tier:** Node policy.

### D24. Accept any issuer by default

- **Decision:** A new node policy accepts every series it lists
  (`issuers.any`), including series that name no issuer. A listed issuer
  witness must still be valid. `issuers.accept` restricts acceptance to
  named issuers, each with a valid witness.
- **Why:** The design expects the project's own issuer to be the default.
  There is no project issuer yet, and a node only knows the series written
  into its node policy, so accepting those is the useful default. Revisit
  when a project issuer exists.
- **Tier:** Node policy.

### D25. Saving, archiving and deleting node policies

- **Decision:** Node policies live under one root directory
  (`$POON_HOME`, default `~/.poon`). A saved policy is
  `policies/<name>/node.json` with its data beside it, so using it again
  picks up where it left off. Archiving moves the directory, data included,
  to `archive/<name>`. `poon policy use` on an archived policy starts from
  scratch (its data is deleted and its settings are saved again).
  `poon policy unarchive` takes it out by hand and picks up where it left
  off (`-fresh` drops the data). Delete removes it for good. A running node
  holds a lock on its directory, so it cannot be archived or deleted.
- **Why:** These are the design's expected meanings. What archiving is for
  is still open in the design; keeping the data costs disk but keeps both
  choices available.
- **Tier:** Node policy.

### D26. Local RPC: loopback and a token

- **Decision:** The node's control interface is JSON over HTTP, listening on
  `127.0.0.1:8645` by default. A non-loopback address is refused unless the
  node policy sets `allow_remote`. Every request needs the bearer token in
  `rpc.token` (32 random bytes, file mode 0600). Bodies are capped at 8 MiB
  and a work request at 2^24 nonces.
- **Why:** The interface controls the node (it submits, builds and works),
  so it should be reachable only by the node's owner. HTTP and JSON need
  nothing outside the standard library and are easy to use from any
  language. It is not the peer protocol, which is milestone 3.
- **Tier:** Node policy.

### D27. The Stored origin

- **Decision:** The engine has a fourth origin, `Stored`, for items read
  back from the node's own store. Like `Requested`, they skip the seen list
  and are never forwarded.
- **Why:** On start-up the seen list is empty anyway, but a stored entry may
  have been pruned and pushed again later; it must be taken in. Forwarding
  everything on every restart would flood peers with old data.
- **Tier:** Node policy.

### D28. What is not stored

- **Decision:** The seen list and first-seen times are not stored; after a
  restart, first-seen times are the replay time. Compaction keeps the ready
  pending transactions but not carried transactions still waiting on
  another. (Without compaction, replay reproduces them, since it repeats
  the switch that carried them.)
- **Why:** None of them changes which ledger is selected. First-seen times
  are local and selection never reads them. Waiting transactions are rare
  (a switch that displaced a chain of payments) and can be sent again.
- **Tier:** Node policy.

### D29. No expiry yet

- **Decision:** Entries and layers are kept while they are in the selected
  ledger or a top K branch; nothing expires by age.
- **Why:** The design makes expiry node policy and leaves defaults open.
  K already bounds what a node holds per pool. Expiry needs the entry-age
  questions the design lists as open; it can be added as a node policy
  setting once they are settled.
- **Tier:** Node policy.

### D30. A framed binary protocol over plain TCP

- **Decision:** Nodes talk over TCP in frames (a `U32` length, at most 16
  MiB) holding a versioned header and a body, using the primitives of the
  byte form (D2). Items inside messages use their byte forms unchanged. The
  connection is not encrypted or authenticated. See
  [protocol/wire.md](../../protocol/wire.md).
- **Why:** The design fixes what a message carries, not its encoding. A
  binary form like the item forms is compact, exact and easy to
  reimplement. Everything sent is public and every item is checked on
  arrival, so encryption protects only privacy; it can be added under the
  frames later (milestone 8) without changing any message.
- **Tier:** Node policy (the protocol nodes agree on to talk; not
  consensus: it never changes which ledger is selected).

### D31. SHA-256 for request ids

- **Decision:** A request id is SHA-256 of a tag, the type, the section
  and the body, for every series. The hop count is left out.
- **Why:** The id is checked before the node knows whether it follows the
  series, and it only needs to be unique, not to match the series' hash.
  The hop count changes at each relay (milestone 4).
- **Tier:** Node policy.

### D32. The mint policy section

- **Decision:** The section is a depth (0–4) and the issuer, series id,
  pool_id and serial up to that depth, wildcards from the right; a series
  with no issuer uses the zero hash as issuer. Pushed items, notices and
  ledger messages carry their pool section. A node advertises a whole
  series as a series section and otherwise each followed pool, at most 4096
  sections.
- **Why:** This is the design's path written as bytes. A pool is the unit
  that has a ledger, so pool sections are the finest messages need until
  mint-level following is used for filtering.
- **Tier:** Node policy.

### D33. A hello, and listed peers only, until discovery

*Partly superseded by D40: the hello no longer carries an address or
coverage, and peers also come from discovery.*

- **Decision:** Each side sends a hello (protocol, a random node id per
  run, an advertised address, an agent string, its coverage) and nothing
  else until it has the other's, within 10 seconds. A node drops
  connections to itself, to a node it is already connected to (both keep
  the connection dialled by the lower id), with no coverage in common, or
  above its peer limit. Peers come only from the node policy's list and
  from inbound connections; listed peers are redialled with backoff from 2
  seconds to 5 minutes.
- **Why:** The hello is what both sides need before any other message
  makes sense. Discovery, relaying and registries are milestone 4; a static
  list is enough to run and test a network until then.
- **Tier:** Node policy.

### D34. Layers travel as nonces in replies

- **Decision:** A reply with layers sends, for each entry, only the nonces
  of its layers. Pushed layers keep their full byte form.
- **Why:** A layer is an entry hash and a nonce, and in a reply the entry
  hash is already known, so the hash would repeat for every layer. The
  receiver rebuilds each layer and checks it as usual.
- **Tier:** Node policy.

### D35. Finding the split with hash chains

- **Decision:** After "heavier, not from this entry", the node asks for
  the latest hashes, then pages back with the oldest one as anchor, until
  it finds the newest hash it holds (on any branch); if the chain reaches
  the pool's first entry, the split is the pool_id. It does not step back
  one entry at a time. An extension that brings no entries while the peer
  still states more weight means more layers on shared entries, so the node
  then asks for the layers on its latest entries.
- **Why:** The design makes the choice node policy. Hash chains take a few
  requests for a split of any depth and cost little for a shallow one. The
  layers case is not spelled out in the design but follows from it: the
  extension request answers only with entries.
- **Tier:** Node policy.

### D36. When to send a notice

- **Decision:** After a switch, a node sends a notice (its new tip, with
  its new stated weight) to covering peers other than the sender when the
  item that caused the switch is not forwarded (requested data) or the
  switch displaced entries. Notices can be turned off.
- **Why:** Requested data is never forwarded, so without a notice peers
  would learn of the switch only at their next check. A forwarded item
  that extends the ledger already tells them.
- **Tier:** Node policy.

### D37. Provisional p2p defaults

- **Decision:** 32 peers; asker limits 1 MiB chunks, 512 entries, 256
  hashes, 65536 layers per reply; a server sends at most 1024 entries or
  4096 hashes per reply; a regular check every minute; 30 seconds for each
  reply chunk; request ids kept 10 minutes, 2 minutes of clock skew allowed;
  4096 messages queued per peer; port 8646 on every interface. A zero limit
  in a request means the asker sets none and the server applies its cap.
- **Why:** The design leaves all of them to node policy. They keep one
  reply well under the frame limit and keep a slow peer from holding
  memory. Milestone 7's simulator should replace them with measured
  values.
- **Tier:** Node policy.

### D38. Disconnecting misbehaving peers, until ranking exists

Superseded in part by D55 (invalid entries and weak layers are flags).

- **Decision:** A peer is disconnected for a malformed message, a request
  id that does not match, an invalid entry, a layer below the minimum
  strength, a reply that does not fit its request or is out of chain
  order, or a send queue that stays full. A refused transaction is not a
  reason.
- **Why:** The design leaves what to do about bad peers to node policy and
  milestone 5 brings ranking and tracking. Until then, disconnecting is the
  simplest response that keeps a node safe. Transactions can be refused for
  honest reasons (a race between two spends).
- **Tier:** Node policy.

### D39. Every reply is chunked

- **Decision:** Every reply, even one without a body, is sent as chunks
  numbered from 1 with the last flag on the final one. An item larger than
  the chunk size is sent alone in its chunk. Positions must arrive in
  order; a node continues after a more marker with a new request from the
  last whole item, never by position.
- **Why:** One shape for every reply keeps the receiver simple. The design
  cuts chunks only between whole items; an item that does not fit any
  chunk must still be sendable.
- **Tier:** Node policy.

### D40. Peers are verified by follow requests, not by the hello

- **Decision:** The hello carries only the protocol, a node id and an
  agent string. After it, each side sends the other a direct follow
  request for each mint policy it follows; the policies answered with a
  yes or partial yes make the connection a peer for them. A connection
  verified for nothing within the follow timeout is closed. Forwarding,
  ledger requests and catching up use only verified policies.
- **Why:** The design defines a peer as a node this node verified with its
  own follow request or ping, and treats anything a node says about itself
  as a hint. The M3 hello carried coverage that was trusted; that was a
  shortcut until discovery existed. It supersedes the coverage part of
  D33.
- **Tier:** Node policy.

### D41. Broadcast is a flag in the follow request body

- **Decision:** A follow request carries a broadcast flag in its body. Only
  broadcast requests are relayed; a direct one is answered only by the node
  it was sent to. Replies to a broadcast only add candidates; verification
  always comes from a direct request.
- **Why:** The design has broadcast and direct follow requests but does not
  say how a receiver tells them apart. In the body the flag is covered by
  the request id, so no relay can turn a direct request into a broadcast.
  A reply to a broadcast may come from a node the asker has never
  connected to, so it cannot verify it.
- **Tier:** Node policy.

### D42. Hop counts on replies

- **Decision:** A relaying node adds 1 to the hop count of a reply it
  passes back, so a reply's hop count tells the asker how far it came. A
  replier sends a single message without peers whenever the request's hop
  count is above 0.
- **Why:** The design gives replies to relayed requests a different shape
  but puts the hop count only on requests. Counting on the way back costs
  nothing and lets both ends tell a relayed exchange from a direct one.
- **Tier:** Node policy.

### D43. Chunks of a follow reply with peers

- **Decision:** A direct follow reply whose peers do not fit one chunk
  sends the reply (contact, list, more marker, first peers) in chunk 1 and
  only more peers in later chunks. Peer list replies are kept 2 minutes for
  missing chunk requests; follow replies are not kept.
- **Why:** The design says such replies come in chunks but not how they
  split. Keeping peer list replies, the larger ones, is enough for the
  missing chunk request to be useful; how long to keep them is node
  policy.
- **Tier:** Node policy.

### D44. A provisional registry format, and no default registry yet

- **Decision:** A registry is a JSON document (`format`, then `nodes` with
  `addr` and `follows` in the text form of a section), fetched over http or
  https or read from a file, at most 1 MiB. A node has no default registry
  list until a project registry exists.
- **Why:** The design leaves the format, signing and how the default list
  is updated open, and the project has no public site yet (the repository
  stays private until the owner decides). JSON is easy to publish by hand
  or from a script. A signed format can replace it with a new `format`
  number.
- **Tier:** Node policy.

### D45. Network ranges

- **Decision:** A network range is the /16 of an IPv4 address, the /32 of
  an IPv6 address, or the host name of an unresolved address. The book
  keeps at most 16 records and the host at most 4 verified peers per mint
  policy from one range. Each loopback address is its own range.
- **Why:** The design asks for spreading by network range and leaves the
  size to node policy. These are the usual sizes of one provider's block.
  Loopback cannot be an outside attacker's range, and local test networks
  need many nodes on one machine.
- **Tier:** Node policy.

### D46. What the peer book keeps across a restart

- **Decision:** The peer book (`peers.json`) keeps candidates, archived
  nodes, attempt times and the deleted list. A verified policy is a
  candidate again after a restart. An inbound peer's offered contact is
  only ever a candidate; only an address this node dialled itself is
  marked verified in the book.
- **Why:** Verification is this node's own check of a live node; after a
  restart it must be done again. An inbound peer can claim any address,
  including a victim's, so trusting it would let one node point others at
  an address it does not own.
- **Tier:** Node policy.

### D47. Provisional discovery defaults

- **Decision:** 4 verified peers per mint policy, 8 outbound connections,
  the connection manager every 30 seconds, a broadcast and peer list
  request at most every 5 minutes per policy, registries reloaded at most
  hourly, 5 seconds to wait for a follow reply, a hop limit of 8, 120
  discovery requests per peer per minute, a ping every 2 minutes with 3
  silences ending a peering, return paths kept 30 seconds.
- **Why:** The design leaves all of them to node policy. Milestone 7's
  simulator should replace them with measured values.
- **Tier:** Node policy.

### D48. Dropped policies

- **Decision:** A dropped policy update ends the peering for every
  verified policy inside the one named; a wider verified policy that holds
  it stays (a section cannot say "all but this part"), and the next ping
  shows what the peer still follows. A node sends updates through
  `Host.DropPolicy`; since following changes only with a new node policy,
  which needs a restart, a running node does not send them yet.
- **Why:** The design makes the update optional and leaves what peers do
  with it to node policy. Pings already catch a node that stopped
  following something.
- **Tier:** Node policy.

### D49. Answering and relaying discovery requests

- **Decision:** A node answers a follow request or ping for a mint policy
  it follows all of with a yes or pong, one it follows part of with a
  partial yes or partial pong listing its policies inside it, and stays
  silent otherwise. It drops a discovery request whose id does not match,
  that it has seen, that is outside the time window, or over the peer's
  rate. It relays only as a follower of the policy, only to its peers for
  it, and only below its hop limit. Contact details in a follow request or
  reply make the sender a candidate, never a connection.
- **Why:** These are the design's rules, in the cheap-checks-first order it
  gives. Turning contact details into candidates only, dialled later by
  the connection manager with backoff and range limits, is the design's
  protection against aiming nodes at a victim.
- **Tier:** Node policy.

### D50. Tracker keys

- **Decision:** The tracker keeps flags and measures by IP address, so
  one machine is one record whatever port it connects from. A host name
  is its own key, lowercased. Loopback keeps the full address and port,
  unless `LoopbackAsOne` is set.
- **Why:** The design tracks offences by address so a peer cannot shed
  its flags by reconnecting. Ports are free to change; addresses are not.
  Loopback cannot be an outside attacker, and local test networks run
  many nodes on one machine.
- **Tier:** Node policy.

### D51. Windows are node-wide

- **Decision:** The windows for budgets, repeats, activity, chases and
  connections are set once for the node, not per template. A template
  says only what is recorded.
- **Why:** The design lets templates choose what to record. Counting the
  same measure over different windows for different peers would make
  their points incomparable, and ranking compares points.
- **Tier:** Node policy.

### D52. Backoff and the known-bad list live in the chase queue

- **Decision:** A sender's chase backoff and the list of entry hashes
  shown to be false are kept by the chase queue (`pkg/chase`), whatever
  template the sender is tracked with, and are not saved across a
  restart.
- **Why:** They are safety rules, not telemetry: a template that records
  little must not let a sender be chased again at once or a false branch
  be fetched twice. Losing them on restart costs at most one more cheap
  check per sender.
- **Tier:** Node policy.

### D53. Too little work is not an offence

- **Decision:** A chase whose provisional layers do not beat the weight to
  beat ends with the sender backed off and a "nowhere" chase outcome, not
  a flag. Flags are kept for branches that are provably false: a hash
  listed twice, an entry that does not match its listed hash or does not
  link, an invalid entry, a layer below the minimum strength.
- **Why:** Honest peers can be wrong about weight: a ledger may have
  changed between the stated weight and the chase, or layers may be
  pruned. Only rule-breaking proves bad faith. The backoff and the
  points already make a peer that is often wrong cost it.
- **Tier:** Node policy.

### D54. A node holding nothing fetches the whole ledger

- **Decision:** When a node holds no entry of a pool, a chase fetches the
  sender's whole ledger with a full ledger request, without finding a
  common entry or checking work first. When the common entry is beyond
  the depth limit (16 hash chain pages), the chase stops, unless
  `FastCatchUp` is set and the sender is a priority peer, in which case
  its whole ledger is fetched.
- **Why:** With nothing held there is nothing to beat, so any valid
  ledger is progress and the engine still checks every entry. A split
  deeper than the limit is rare and costly to check; fetching a whole
  ledger is the design's fast catch-up, which it leaves to node policy and
  which is only reasonable from a peer already relied on.
- **Tier:** Node policy.

### D55. What each kind of bad data costs

- **Decision:** An invalid pushed entry or layer is an `invalid-item` flag
  (severity 5), and the connection stays. A message that cannot be
  decoded or whose request id does not match is an `invalid-message` flag
  and also closes the connection. The flag limits then time out and block
  the address. A refused transaction is still not a reason. This
  supersedes D38's disconnect for invalid entries and weak layers.
- **Why:** The design moves from disconnecting to flags with limits, so
  one mistake does not cost a peering and repeated ones do. A connection
  that sends undecodable frames cannot be resynchronised, so it closes.
- **Tier:** Node policy.

### D56. Two limits on discovery requests

- **Decision:** Milestone 4's token bucket on follow, peer list and ping
  requests (`RequestRate`) stays, alongside the tracker's discovery
  budget. The bucket drops quietly; the budget flags.
- **Why:** The bucket protects relaying at once, before any tracking, and
  works with tracking turned down to nothing. The budget is what makes
  persistent excess cost the sender.
- **Tier:** Node policy.

### D57. Deleting does not ban

- **Decision:** `Delete` takes a node out of the peer book with no list of
  deleted addresses; it may return as a new candidate. Keeping an address
  out is a block in the tracker, which the book honours (`SetRefuse`): a
  blocked address is not added, dialled or accepted.
- **Why:** The design separates deleting (forgetting) from blocking
  (refusing, with an expiry). One mechanism for refusal, with expiries
  and ranges, is simpler than two.
- **Tier:** Node policy.

### D58. Slots replace the peer count

- **Decision:** `peers_per_policy` is replaced by priority and backup
  slots per mint policy (4 and 4). The connection manager dials while a
  policy has fewer listed peers than its slots. An outbound connection
  verified with no slot free is closed and retried later with backoff; an
  inbound one stays a candidate. An inbound connection verified for none
  of the node's policies stays unlisted, within `unlisted_conns` (8). A
  peer that loses its last policy is closed.
- **Why:** The design's categories are what a node relies on; the count
  of connections follows from them. Dialling a peer and keeping it with
  no use wastes a slot of the remote node's, while inbound connections
  cost this node nothing to keep as candidates. Wallets and light nodes
  are unlisted by nature and must be served.
- **Tier:** Node policy.

### D59. Regular checks ask for stated weight

- **Decision:** The regular check (`check_seconds`) sends a weight request
  to each priority peer of each pool, instead of milestone 3's extension
  request. A heavier stated weight goes to the chase queue.
- **Why:** The design's chasing rules start every catch-up from a stated
  weight and check work before data. A weight request is the cheapest
  way to learn one; the chase decides whether anything is fetched.
- **Tier:** Node policy.

### D60. When a pushed item starts a chase

- **Decision:** A pushed entry or layer whose parent or entry is unknown,
  and a notice, start a chase only through their stated weight, and only
  if it is above this node's own; the item's hash is the group's hash.
  Items naming a hash on the known-bad list are dropped.
- **Why:** An unknown parent is the usual sign of a branch this node does
  not hold, but on its own it is not evidence of weight. Following the
  stated weight through the queue keeps one path for every chase.
- **Tier:** Node policy.

### D61. Points and fair comparisons

- **Decision:** Points are a weighted sum of the recorded measures over
  the activity window (one hour): answered pings, round trip, first
  deliveries, answered requests, reply timing, chase outcomes, minus
  denials and cost (weights in `tracking.DefaultConfig`). A backup and a
  priority peer are compared only on pings, round trip and first
  deliveries, which both categories have. A peer that follows only part
  of a policy loses one point.
- **Why:** The design asks for points from observed behaviour and for
  fair comparisons between categories that are measured differently
  (backups are not asked for data). The weights are a starting point for
  milestone 7's simulator to tune.
- **Tier:** Node policy.

### D62. Provisional peer management defaults

- **Decision:** 4 priority and 4 backup slots per policy, at most 1
  priority and 4 listed peers per network range, at most 2 inbound
  priority peers, a swap margin of 1 point, a review every 10 minutes,
  archiving after 30 minutes unheard, priority barred after 3 wrong
  denials in an hour, backups pinged every 6 minutes. Flags: priority lost
  at 5, a 10-minute timeout at 10, a 24-hour block at 30 or on a fourth
  timeout within 7 days. Budgets per minute: 1200 transactions, 1200
  entries, 6000 layers, 600 requests, 120 discovery messages; 600 repeats;
  30 new stated weights per 10 minutes. Inbox shares 8/4/2/1, 1024 queued
  per category. The chase queue: 4 chases, 2 per pool, 1 with an unlisted
  sender, 64 groups per pool, maximum delays 5 s / 30 s / 1 min / 5 min,
  backoff 30 s doubling to 1 h, known-bad hashes kept 24 h, 16 hash chain
  pages, 65536 provisional layers. Default template basic, escalating to
  standard at 5 flags.
- **Why:** The design leaves every one of these to node policy. They are
  sized so a single misbehaving peer is noticed within minutes and a
  burst from honest peers is not punished. Milestone 7's simulator should
  replace them with measured values.
- **Tier:** Node policy.

### D63. Keys from one seed, with a gap limit

- **Decision:** A wallet holds one random 32-byte seed. Key *i* is the
  Ed25519 key with seed HMAC-SHA256(seed, `PoON-wallet-ed25519-v1` ∥
  U32(i)), and its address is the 1-of-1 threshold policy of that key.
  Each payment, request and change output takes the next unused key. The
  wallet derives and watches 20 unused keys past the last one used (the
  gap), so a wallet restored from the seed finds payments to every address
  it gave out unless more than 20 in a row went unused.
- **Why:** The design's section 17.6 asks for one address per payment so
  payments are not linked by address, and for a backup that does not
  change as addresses are made. One seed and a deterministic derivation
  give both. HMAC-SHA256 with a domain label is a standard KDF from the
  standard library; a hierarchical scheme (BIP32-style) adds public
  derivation the wallet does not need yet. The derivation is a wallet
  convention, not a protocol rule; another wallet may derive differently.
- **Tier:** Wallet (none of the three tiers: invisible to the network).

### D64. The seed is sealed with PBKDF2 and AES-GCM

- **Decision:** The wallet file holds the seed encrypted with AES-256-GCM
  under a key from PBKDF2-HMAC-SHA256 of the passphrase with a random
  16-byte salt and 600,000 iterations, with the additional data
  `PoON-wallet-seed-v1`. The work factor and salt are stored in the file.
  Public keys, labels, watched mints and payments are kept in the clear,
  so a locked wallet lists addresses and follows payments. The file is
  written atomically with mode 0600.
- **Why:** Standard library only (decision D1) rules out scrypt and
  Argon2; PBKDF2-SHA256 at 600,000 iterations is the current OWASP
  guidance for it. GCM authenticates, so a wrong passphrase or a damaged
  file is detected rather than producing a wrong seed. Keeping the public
  parts clear lets watching run without the passphrase in memory.
- **Tier:** Wallet.

### D65. Coin selection: one mint, else one pool, else fewest pools

- **Decision:** A payment is paid from one mint when one mint can cover
  it, choosing the mint needing the fewest inputs, then the least change.
  Otherwise from the one pool needing the fewest mints. Otherwise across
  pools, largest totals first. Within a mint, the smallest single portion
  that covers the amount, else portions largest first. Each mint used is
  one transaction (a leg) with change to a fresh address.
- **Why:** A transaction spends only one mint (the design's transaction rules), so a
  payment across mints must be several transactions. Legs in one pool
  settle under one ledger's weight; legs across pools settle separately
  (section 7.6), so fewer pools means fewer things to wait for. The design
  also advises keeping value in few mints; preferring one mint and the
  least change does that.
- **Tier:** Wallet.

### D66. Leg states: dropped and void

- **Decision:** Each leg is `unsigned`, `pending`, `selected`, `dropped`
  or `void`. When the node holds neither the leg nor an entry with it, the
  wallet reads the inputs' mint: if every input is still unspent the leg
  is `dropped` and can be sent again (`Resend`); otherwise another
  transaction spent an input and the leg is `void`. For a claim, a mint
  that already has portions means void. The wallet reserves the inputs of
  its own unsigned and pending legs so it does not spend them twice.
- **Why:** The design's section 6.6 distinguishes a carried transaction
  (still valid after a switch) from a void one (it conflicts). A node may
  also simply drop a pending transaction (the pending limits of decision D12).
  The holder needs to know which, because only a dropped one can be
  resent. The node reports holdings at its selected tip only, so the
  wallet must remember what it already spent.
- **Tier:** Wallet.

### D67. Rivals and settled

- **Decision:** The ledger reports, for a transaction, every inactive
  branch with an entry holding another transaction that spends one of its
  inputs, with that branch's weight after its fork (`Ledger.Rivals`); the
  engine and the RPC return it with the payment. A leg is ahead when its
  from(e) is greater than the heaviest rival's weight after its fork. A
  payment is settled when every leg is selected, ahead, and has from(e)
  at least the receiver's threshold (default 0).
- **Why:** The design's section 7.3 measures a payment's safety by the
  margin a rival must overcome, and 7.4 leaves the threshold to the
  receiver by the payment's value. A node that keeps the top K branches
  (decision D12) already knows the rivals that matter; showing them turns
  "how much weight is behind it" into "how far ahead is it". A rival the
  node does not hold cannot be shown, so the threshold still matters.
- **Tier:** Node policy (what is reported); the rule itself is the
  receiver's.

### D68. Payment requests carry the policy

- **Decision:** A payment request is JSON: series, a fresh address, the
  amount, a memo and the encoded policy behind the address. The payer's
  wallet checks the policy hashes to the address, that the series allows
  its type and key algorithms, and declines unknown policy types, before
  paying. The receiver records the request and the tids the payer names,
  and finds legs both by those tids and by portions at the address.
- **Why:** The design's section 17.6 asks that a payer can check an
  address is spendable under the series' rules before paying, which needs
  the policy, not just its hash. Only the payer learns it; the network
  sees the policy only when the receiver spends.
- **Tier:** Wallet.

### D69. Co-signing through a file

- **Decision:** A payment from a shared policy that this wallet cannot
  complete is written as an `Unsigned` JSON file: each leg's transaction
  and, per input, the policy and the signatures gathered. Co-signers add
  theirs (`poon wallet cosign`) and the payer submits it (`poon wallet
  submit`); submission only accepts a payment the wallet recorded, so its
  inputs stay reserved and followed.
- **Why:** The tid leaves out witnesses (the design's transaction id), so every
  co-signer signs the same tid independently and signatures can be
  gathered in any order and by any channel. A plain file keeps the wallet
  free of a network protocol of its own; an external or hardware signer
  can use the same hand-off.
- **Tier:** Wallet.

### D70. Light mode is a full node following less

- **Decision:** Light mode is not a separate client: it is a full node
  whose node policy follows only the pools of the mints the wallet
  watches (`poon wallet follow`). It checks every rule for those pools.
  Verifying only some mints of a pool, or trusting another node's
  answers, is not done.
- **Why:** The design's following model already lets a node keep less,
  and a node that follows a pool verifies it without trusting anyone. A
  pool's entries carry every mint of the pool, so a pool is the smallest
  unit a node can check on its own; anything lighter means trusting a
  peer's word, which the design avoids.
- **Tier:** Node policy.

### D71. The simulator runs real engines over a modelled network

- **Decision:** `pkg/sim` runs one real `engine.Engine` per node and
  models only the network: fixed link latencies, partitions, flooding of
  what the engine says to forward, fetching missing parents and entries,
  a notice and a layer request after a switch on requested data, and
  stated weights after requested work. Time is virtual, and every random
  choice comes from the run's seed, including each builder's starting
  nonce. Peer ranking, chasing and the byte form are not modelled.
- **Why:** The design's tests are about the rules (selection, switching,
  displaced transactions, weight) under network conditions. Running the
  real engine means a simulated result is a result about this code. A
  model of `pkg/p2p` on top would be slower and would test the model.
  `pkg/p2p` is tested over real connections instead. Seeding the nonces
  matters: with fixed nonce ranges every seed drew the same layers, and
  the attack results did not vary.
- **Tier:** Tooling.

### D72. Revalidate releases chains whatever their order in the pool

- **Decision:** `mempool.Revalidate` first drops every transaction the
  selected ledger now holds, then rechecks the rest oldest first, again
  and again until nothing changes. A waiting transaction becomes pending
  as soon as nothing it spends is still pending.
- **Why:** The simulator found a payment lost after a partition healed.
  It was pending, spending a parent that the switch displaced and carried
  back, so it waited on the parent. When the parent was bundled and
  selected again, Revalidate checked the child first (it was older in the
  pool) while the parent was still held, then removed the parent. No
  later call came, so the child waited forever and was never bundled. The
  design asks that chains of displaced payments come back one entry per
  link. `TestOlderChildOfCarriedParent` pins the fix.
- **Tier:** Node policy (what a node keeps pending). No validity rule
  changed.

### D73. Fuzzing checks one encoding per value

- **Decision:** Every decoder has a fuzz target: transactions, entries,
  layers, series params, witnesses, threshold params and data, store
  logs, registry documents, wire messages and bodies. Each checks that
  decoding never panics and that whatever decodes re-encodes to exactly
  the same bytes. Entries are also checked, witnesses verified, and store
  logs reopened after their cut. CI runs each target for 5 seconds;
  `scripts/fuzz.sh` runs them for longer.
- **Why:** Hashes are taken over the byte form (D2). Two encodings of one
  value would let two nodes hash the same transaction differently, and a
  panic on hostile input would let any peer stop a node.
- **Tier:** Tooling (it guards consensus byte forms).

### D74. Provisional defaults kept on the evidence so far

- **Decision:** K stays 8 and the other defaults of D12 and D62 stay as
  they are.
- **Why:** In 20 simulated partitions with payments on both sides, K = 8
  kept every node in agreement and lost no uncontested payment. K = 1 or
  2 left 3 of 20 networks split ([simulation.md](../../simulation.md)). No run
  hit the pending limit or the seen list size. The peer management
  defaults of D62 are not exercised, since the simulator does not model
  ranking. They stay provisional until a ranking model or a test network
  measures them.
- **Revised by D79:** the splits with K = 1 or 2 were D79's pruning bug,
  not a property of small K. With it fixed, K = 1, 2 and 8 each kept all
  20 networks in agreement. K stays 8: the measurements no longer argue
  for it, but nothing argues against it, and it costs little.
- **Tier:** Node policy.

### D75. Inbound connections cannot take the outbound slots

- **Decision:** A new `MaxInbound` caps connections other nodes open. By
  default it is `MaxPeers` less `MaxOutbound` (24 of 32), so the slots for
  peers the node dials itself are always free. Node policy
  `p2p.max_inbound` sets it; -1 leaves only `MaxPeers`.
- **Why:** Before this, anyone could open `MaxPeers` connections to a
  node, answer its follow request, and leave no room for the peers it
  chose: an eclipse. The security review (docs/security.md) found it.
  Outbound peers come from the node's own discovery and ranking, which an
  attacker cannot fill by connecting.
- **Tier:** Node policy.

### D76. Byte form v1 and wire version 1 are frozen

- **Decision:** From release 0.1.0 the byte forms of
  [protocol/encoding.md](../../protocol/encoding.md) never change in place. A
  change is a new format version, chosen by a series through its
  parameters' format version byte. `TestByteFormV1Frozen` checks the
  digest of the published vectors, which `-update` cannot get past. Wire
  version 1 keeps its message types and bodies; new behaviour comes as
  new types (ignored by older nodes) or a new wire version in the hello.
- **Why:** Every id in a series is a hash over these bytes. An in-place
  change would split every network running the old code, and independent
  implementations need a fixed target.
- **Tier:** Consensus (byte form) and protocol (wire).

### D77. A supported, patched toolchain

- **Decision:** `go.mod` says `go 1.26.0` (the oldest supported Go
  release) and `toolchain go1.27.3` (the newest patch), and CI and release
  builds use the toolchain line. Since milestone 9 it says `go 1.27.0`,
  the first release with ML-DSA (D81). The security review runs `govulncheck`
  and `staticcheck` before each release.
- **Why:** On Go 1.24.7, `govulncheck` reported 37 reachable standard
  library vulnerabilities (in `net/http`, `crypto/tls`, `crypto/x509` and
  others), and Go 1.24 no longer gets fixes. With 1.27.3 it reports none.
  The code needed no change.
- **Tier:** Implementation.

### D78. Reproducible release archives, published as drafts

- **Decision:** `scripts/release.sh VERSION` builds `poon` for Linux,
  macOS, Windows (amd64 and arm64) and FreeBSD (amd64) with
  `CGO_ENABLED=0 -trimpath -buildvcs=false -buildid=`, packs each with
  fixed times and owners, and writes `SHA256SUMS`. Pushing a tag `vX.Y.Z`
  runs it in CI and opens a draft release. Only the owner tags and
  publishes.
- **Why:** Anyone can rebuild an archive from the tag and compare the
  digest, so a published binary need not be trusted. A draft keeps
  publishing, like the license and the repository's visibility, the
  owner's call.
- **Tier:** Tooling.

### D79. The newest entry is not pruned while it is a leaf

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, pool histories are pruned by `pkg/poolhist`'s Prune, which keeps heavier rivals (D250).

- **Decision:** Pruning (D12) never drops the entry added last while it has
  no children. It is ranked again, and dropped if it is still beyond the
  limits, as soon as another entry arrives. This keeps at most one branch
  beyond K and Ties.
- **Why:** A node catching up takes a rival ledger one entry at a time, from
  the fork, each followed by its layers. Its first entries alone are light,
  and once a node had K stale siblings heavier than that (more builders, longer
  partitions), each one was pruned the moment it arrived, before its layers
  could count. The next entry then had no parent, and the node stayed on
  the lighter ledger for good. The simulator found it at milestone 8: 24
  nodes split for 60 seconds left half the network on the losing side
  after the heal, with every node asking for the same entry forever.
  `pkg/p2p`'s chase adds entries the same way, so real nodes had the bug
  too. `TestRivalFetchedEntryByEntryIsKept` and
  `TestLongPartitionLargerNetwork` pin the fix, and
  `TestHeavierRivalBeyondKSiblings` shows it over real connections: before
  the fix, two nodes never agreed.
- **Tier:** Node policy (what a node keeps). Selection and validity are
  unchanged.

### D80. Five hashes, all with 32-byte output

- **Decision:** A series may name hash 1 SHA-256, 2 SHA-512/256, 3
  SHA3-256, 4 BLAKE2b-256 or 5 BLAKE3 (32-byte output). Every hash the
  node offers has a 32-byte output. `pkg/hash` keeps one table of number,
  name and constructor, with a known-answer test for each.
- **Why:** The owner asked that mints be able to pick their own. These are
  the standard, widely reviewed 256-bit hashes of three unrelated designs
  (SHA-2, Keccak, BLAKE), so a series can avoid any one family. Keeping
  the output at 32 bytes leaves ids, strength (at most 256) and the byte
  form unchanged, so no other package needs to know which hash a series
  chose.
- **Tier:** Consensus (a series' hash fixes all its ids). Existing series
  are unchanged.

### D81. Nine signature algorithms, keys from one seed

- **Decision:** Key algorithms 2 to 9 are ECDSA over P-256, P-384 and
  P-521 (with SHA-256, SHA-384, SHA-512), ECDSA over secp256k1
  (SHA-256), BIP-340 Schnorr over secp256k1 (over SHA-256 of the message),
  and ML-DSA-44, -65 and -87 (FIPS 204, empty context), beside Ed25519.
  ECDSA keys are SEC 1 points (uncompressed for NIST curves, compressed
  for secp256k1) and signatures r ∥ s with s in the lower half; the upper
  half is refused. `policy.NewSigner(alg, seed)` derives any algorithm's
  key from a 32-byte seed: Ed25519 and ML-DSA use it as their standard
  seed, the others take the first valid scalar from HKDF-SHA512 with info
  `"PoON-key-v1 <name> <attempt>"`. A wallet's keys all use one algorithm,
  fixed at creation; key *i* comes from `HMAC-SHA256(seed,
  "PoON-wallet-<name>-v1" ∥ U32 i)`, which for Ed25519 is D63's derivation
  unchanged. Public keys are at most 4096 bytes and signatures 8192.
  *(Replaced by D170, 2026-11-04: there is no network-wide size limit;
  each key and signature is read at its algorithm's exact size, and the
  series' witness ceiling is the only overall limit.)*
- **Why:** These cover the keys holders already have: hardware tokens and
  cloud key services (P-256), Bitcoin tooling (secp256k1), and resistance
  to quantum computers (ML-DSA, the NIST standard). One encoding per
  signature keeps witnesses from being re-encoded. Deriving every
  algorithm from a seed keeps backup to one secret. Fixing one algorithm
  per wallet keeps the wallet's gap of addresses one list. The size
  limits fit ML-DSA-87 with room.
- **Tier:** Consensus (verification). Wallet derivation is implementation.

### D82. Hashlock and k-of-policies address types

- **Decision:** Policy type 2, hashlock: params are a hash number (U32)
  and a 32-byte digest; data is a preimage of at most 1024 bytes. Type 3,
  k-of-policies: params are K (U16) and 1 to 16 distinct policies; data
  is exactly K parts, each an index (strictly increasing) and that
  policy's witness data. Nesting is at most 4 deep, counting the outermost
  as 1. A series must allow every type and key algorithm inside, at every
  depth. Timelocks are not added.
- **Why:** With these a series can allow "key and preimage" (the claim side
  of an atomic swap), "either of two keys of different algorithms" (a
  post-quantum key beside a classical one), and groups of signers. A
  hashlock names its own hash so it can match a lock made elsewhere. The
  bounds keep a witness's cost proportional to its params. A timelock
  needs a clock, and nothing in this design's consensus has one: validity
  depends only on the transaction and the pool state, and each pool grows
  on its own. That is a design question for later, not a policy type.
- **Tier:** Consensus. Series that do not list the new types are
  unaffected.

### D83. A few maintained cryptographic dependencies

- **Decision:** Beside the standard library, the module may import
  `golang.org/x/crypto` (for BLAKE2b), `github.com/zeebo/blake3`,
  `github.com/decred/dcrd/dcrec/secp256k1/v4` and
  `github.com/btcsuite/btcd/btcec/v2` (for BIP-340), and what they
  require. Each is pinned in `go.sum`. The project still implements no
  primitive itself. Advised against, and not offered: RSA, SLH-DSA,
  Ed448, Falcon, and hashes of other sizes ([cryptography.md](../../cryptography.md)).
- **Why:** The standard library has no BLAKE2b, BLAKE3 or secp256k1.
  `x/crypto` is the Go team's own. The secp256k1 packages run in
  production in the `dcrd` and `btcd` full nodes. `zeebo/blake3` is the
  most used Go BLAKE3. Writing any of these ourselves would be far riskier
  than depending on them. `govulncheck` covers them at every release.
- **Tier:** Implementation. Supersedes D1 in part.

### D84. The commands are a library; the GUI runs the same code

- **Decision:** Every `poon` command lives in package `pkg/cli`, behind
  `cli.Main(ctx, args, Stdio{In, Out, Err})`. `cmd/poon` is only the process
  around it: arguments, the standard streams, and an interrupt or SIGTERM
  that cancels the context. Commands get input and cancellation from the
  invocation, never from process globals, so one process can run several
  invocations at once. The GUI (docs/gui.md) runs commands only through
  `cli.Main`.
- **Why:** The owner's hard requirement is that the headless tool and the
  GUI always share the same code, the GUI being only a way to interact
  with it. A `main` package cannot be imported; a library can, and then
  the GUI's terminal and its buttons run the very code the headless
  binary runs, with no second implementation that could drift.
- **Tier:** Implementation.

### D85. The GUI is a local web app in Go

- **Decision:** The GUI is the program `poon-gui`. It serves a page on a
  loopback address and opens it in the system browser, or in a browser
  app window with `-app`. The page is plain HTML, CSS and JavaScript,
  embedded in the binary, with no framework, npm or CDN. A native webview
  shell may wrap the same server later.
- **Why:** It is cross-platform wherever Go builds, needs no CGO or native
  toolkit, keeps release builds reproducible with only the Go toolchain
  (D78), and can be tested end to end in a headless browser. Fyne and
  Wails need CGO and native libraries. Electron and Tauri add a second
  toolchain. A TUI is not the visual layer that was asked for. The
  options are compared in [gui.md](../../gui.md).
- **Tier:** Implementation.

### D86. The GUI is its own module and may import only pkg/cli

- **Decision:** The GUI is the Go module `.../crypto-mint-net/gui` in
  `gui/`. It requires the core module through `replace ../`. Its packages
  may import only the standard library, their own packages and
  `pkg/cli`. `gui/imports_test.go` enforces this and checks that nothing
  in the core imports the GUI.
- **Why:** The headless tool is the source, and the GUI is a layer on
  top. A module boundary means the headless binary can never contain GUI
  code. Allowing only `pkg/cli` means the GUI cannot compute, sign or
  read node state except by running the commands. To move the GUI to its
  own repository, the `replace` line becomes a version requirement, and
  the GUI still builds on the same source.
- **Tier:** Implementation.

### D87. Every GUI action is a `poon` command line

- **Decision:** The GUI does everything by running a command line through
  `cli.Main` as a job, with its own context, input and output. A view
  runs a command and renders what it prints. A form builds an argv, and
  the command validates it. The terminal splits a typed line as a shell
  would and runs it unchanged. Each view and job shows its command line.
  Data that no command prints is added to `pkg/cli`, never computed in
  the GUI.
- **Why:** This makes it true by construction that the GUI and the
  headless tool behave the same. Tests compare the GUI's output with
  `cli.Main`'s byte for byte. Showing the command teaches the headless
  tool, and anything the views do not cover is one line away in the
  terminal.
- **Tier:** Implementation.

### D88. The GUI server is locked to this machine and this browser

- **Decision:** `poon-gui` listens only on loopback and refuses any other
  address. A random secret, made at each launch, is in the address it
  opens. The first visit trades the secret for an HttpOnly, SameSite=Strict
  cookie, which every API call needs. Requests with a different Host are
  refused. Changes must be POSTs with the `X-Poon-GUI` header and no
  foreign Origin. A strict Content-Security-Policy is sent. Job input is
  dropped when the job ends, and the terminal masks a passphrase prompt.
  Release archives ship `poon` alone and `poon-gui` separately (G5).
- **Why:** Whoever can reach the GUI can run any command, including
  spending from a wallet. Loopback stops other machines. The secret and
  cookie stop other local users and other pages. The Host check stops DNS
  rebinding. The header and Origin checks stop cross-site requests. The
  CSP stops injected script.
- **Tier:** Implementation.

### D89. The GUI takes secrets and view-only mode from the core

- **Decision:** Every job's `cli.Stdio` carries a `Secret` reader. It
  writes the prompt to standard error, reads one line that is never
  written to the output, and marks the job's state `secret` while it
  waits; the page masks that line and only that line. `poon-gui
  -view-only` sets `cli.Stdio.ViewOnly` on every job and shows a "view
  only" badge; `GET /api/info` reports it.
- **Why:** The core now says when it reads a secret and decides what a
  view-only invocation may run (D101). Taking both from it keeps the GUI
  free of its own rules, as D86 and D87 require: what the GUI masks and
  refuses is exactly what headless `poon` hides and refuses. It replaces
  masking every input line (GUI-003), which hid ordinary answers too.
- **Tier:** Implementation.

### D90. One filter for every view, the stream and every front end

- **Decision:** Package `pkg/filter` defines the only way to select
  items: by series, pool, mint serial, address, address policy,
  transaction id and event kind. Fields are joined with "and" and values
  within a field with "or"; an empty field matches everything. The same
  value is used by the views, the watch stream, the RPC (as query
  parameters) and the command line (as flags). An address policy matches
  through the address it makes under each series' own hash.
- **Why:** The owner asked for comprehensive filtering per series or
  policy, and for the GUI to reuse the headless code exactly. One value,
  with one meaning, keeps the command line, the RPC and the GUI from
  each growing their own slightly different selection. "And" across
  fields and "or" within them is the rule people expect from search
  filters, and it covers every combination asked for without a query
  language.
- **Tier:** Implementation. Changes nothing on the wire or in consensus.

### D91. A live event stream that drops, never blocks, and does not replay

- **Decision:** `pkg/watch`'s hub turns every item the node keeps into
  typed events (`tx`, `entry`, `layer`, `switch`, `selected`,
  `reverted`, `dropped`) and delivers each to the subscribers whose
  filter matches it. Each subscriber has a bounded buffer (1024 events);
  when it is full, events for that subscriber are dropped and counted,
  and the stream says so with a `missed` notice. Over the RPC the stream
  is newline-delimited JSON on `GET /v1/watch`, with `hello`, `ping`
  (every 15 seconds of quiet), `missed` and `end` notices. Events are
  not stored: a client that reconnects, after a reload for instance,
  reads the views for where things stand.
- **Why:** The hub runs under the node's lock, so a slow or stuck
  watcher must never hold up the node; dropping with a count is the only
  choice that keeps the node's pace independent of its viewers. Storing
  events for replay would add a second history beside the store, which
  is already the record and which the views read. NDJSON over plain HTTP
  needs nothing but the existing interface and its token, and every
  language reads it.
- **Tier:** Implementation.

### D92. A running node reloads its node policy in place

- **Decision:** `pkg/daemon` is the one place that runs a node. On a
  reload (`POST /v1/reload`, `POST /v1/follow`, SIGHUP to `poon node`)
  it ends the watch streams, stops the host and the interface, closes
  the node, and opens it again with the node policy on disk, in the same
  process. Stores of pools no longer followed stay on disk.
- **Why:** The owner asked that following be set and forget. Before,
  changing what a node follows needed a restart by hand. Reopening is
  the same path as a start-up, which is already tested and checks every
  record, so a reload cannot leave the node in a state a restart would
  not. Changing the engine's pools while it runs would be faster but
  would need new locking in every package that holds a pool. Keeping the
  stores means following a pool again replays it rather than fetching
  it from peers.
- **Tier:** Implementation.

### D93. Follow edits merge into the follow list

- **Decision:** `nodepolicy.AddFollow` and `RemoveFollow` change the
  follow list by merging: an issuer once, a whole series in place of its
  parts, pools and mints of a series in one entry. Removing pools from a
  series followed whole lists the rest. A mint followed only through its
  pool cannot be removed alone. Both validate the series and ranges, and
  the policy is validated before it is saved. Every front end (`poon
  follow`, `poon unfollow`, `poon wallet follow`, `POST /v1/follow`) goes
  through them.
- **Why:** Edits from several tools must leave one clean list, not a
  growing pile of overlapping entries, and must never save a policy the
  node would refuse at start-up. A mint is checked with its whole pool
  (the pool is the unit of verification), so taking one mint off a
  followed pool would promise something the node cannot do.
- **Tier:** Node policy.

### D94. Views are bounded per request

- **Decision:** Every view walks only the pools its filter's scope can
  match (`MatchScope`), and a ledger view walks only as far as its page
  needs: at most `limit` entries (default 50, at most 1000), newest
  first, with `next` to continue. A filtered page looks at no more than
  50 × `limit` entries, stepping over those that do not match, so `next`
  always moves back and a filter that matches nothing costs a bounded
  walk.
- **Why:** The interface is local and trusted, but a GUI polling a large
  ledger should cost each request the same, not the whole ledger's
  length. Pages that always move keep paging simple and stop a filter
  that matches nothing from being an unbounded walk.
- **Tier:** Implementation.

### D95. New wallets seal the seed with Argon2id

- **Decision:** A new wallet's passphrase key is Argon2id (RFC 9106) with
  3 passes over 64 MiB in 4 lanes, a random 16-byte salt and a 32-byte
  key, from `golang.org/x/crypto/argon2`. The wallet file names the
  derivation and its settings (`name`, `iterations`, `memory`,
  `threads`), so wallets sealed with PBKDF2 under D64 still open.
  `Rekey` (`poon wallet passwd`) moves a PBKDF2 wallet to Argon2id
  with the defaults and keeps an Argon2id wallet's own settings. Opening
  refuses settings outside fixed limits (at most 4 GiB and 100 passes for
  Argon2id, 100,000,000 iterations for PBKDF2, at least 8 KiB per lane)
  before deriving anything, so a damaged or crafted wallet file cannot
  make an unlock exhaust memory or run for hours.
- **Why:** PBKDF2 costs an attacker who has stolen the wallet file only
  computation, which GPUs and ASICs make cheap; Argon2id also costs
  memory per guess. D1 kept the standard library only, but D83 already
  depends on `x/crypto` (the Go team's), so Argon2id adds no new module.
  64 MiB and 3 passes is RFC 9106's recommendation for memory-constrained
  machines and takes a fraction of a second to unlock. This closes the
  "Key derivation" open item of the M8 security review.
- **Tier:** Wallet. Amends D64 for new wallets.

### D96. Addresses learned from others must be public

- **Decision:** An address another node gives (a follow request's or
  reply's contact, a peer list entry) or a registry lists goes into the
  peer book only if it is a host name or a public unicast IP: not
  loopback, unspecified, private (RFC 1918, fc00::/7), link-local,
  multicast, shared (100.64/10), documentation, benchmarking, 0/8, 240/4
  or broadcast. When the connection manager dials a book candidate, the
  dialer checks the resolved IP of each attempt the same way before
  connecting, so a host name resolving to a local address, or a record
  from an older peer file, is refused too. Addresses in the policy's
  `peers` and `Host.Connect` from the owner are not checked. Policy
  `p2p.allow_local_peers` (off by default) turns the checks off, for
  networks on one machine or one LAN; the `pkg/p2p` tests turn it on.
  `peers.Range` still gives each loopback address its own range.
- **Why:** Red finding RED-001: any peer that had only sent a hello could
  name an address in a follow request, and the node would later connect
  to it, letting a remote party probe the node's own machine and network
  (`127.0.0.1:N`, `169.254.169.254`, RFC 1918 hosts) through it. Checking
  the resolved address at dial time closes the DNS route as well as the
  literal one. The per-address loopback range (D45) assumed loopback
  could not be an outside attacker's; with this check that holds again,
  and collapsing it would cap local test networks for no gain. Asking a
  second peer to corroborate a contact was not added: a public address
  one peer names is an ordinary candidate, verified when dialled, and
  dialling is paced by the manager.
- **Tier:** Node policy.

### D97. Tighter limits on a wallet file's key derivation

- **Decision:** A wallet file's Argon2id settings may name at most 1 GiB
  of memory and at most 8 GiB in passes times memory (so 8 passes at
  1 GiB, or 100 at the default 64 MiB); PBKDF2 at most 10,000,000
  iterations. `wallet.CheckKDF` checks settings without deriving. This
  replaces the 4 GiB and 100,000,000 limits of D95.
- **Why:** Red finding RED-004: with D95's limits a crafted or imported
  wallet file could still make opening it allocate 4 GiB, or run 100
  passes over it, before the passphrase is checked, which can exhaust a
  modest node host. The defaults (192 MiB-passes) sit far inside the new
  limits, and so does any setting a person would choose on purpose.
- **Tier:** Wallet. Amends D95.

### D98. A seed is never a command-line argument

- **Decision:** `poon claim` and `poon pay` read the key's seed from
  `POON_SEED` or `-seed-file FILE` (`-` for standard input). `-seed` is
  refused with an error that names the alternatives. `poon keygen` takes
  `-seed-file` too and keeps `-seed HEX` for reproducible test vectors,
  documented as visible to other users; with neither it makes a random
  seed, and it does not read `POON_SEED`, so an exported seed is never
  reused for a new key by accident.
- **Why:** Red finding RED-005: a seed in an argument is readable by every
  user of the machine through the process list and `/proc/<pid>/cmdline`,
  and stays in the shell's history and the GUI terminal's. `poon wallet`
  already reads its passphrase this way. `keygen -seed` stays because the
  GUI's tests and the design's vectors use fixed seeds, and a seed made
  for a vector holds nothing.
- **Tier:** Implementation.

### D99. Building an entry is bounded, cancellable and lock-free

- **Decision:** `/v1/build` accepts `max_tries` up to `MaxBuildTries`
  (2^24, the same as `MaxWorkTries`); 0 or no value means that limit, and
  more is a bad request. The engine splits `Build` into `BuildEntry`
  (choose the ready transactions and the tip under the engine's lock,
  then search for the nonce without it) and `HandleEntry`, and `Work`
  into `GrindLayer` and `HandleLayer`. `Node.Build` and `Node.Work` hold
  the node's lock only to take the result in and store it, never while
  searching. `entry.BuildContext` and `Node.BuildContext` stop the search
  with the context's error; the RPC passes the request's context, so a
  client that goes away, or a shutdown, ends the search. `entry.Build`
  and `engine.Build` keep their signatures, with no limit, for callers in
  process. `poon build -max-tries 0` now means the node's limit.
- **Why:** Red finding RED-006: a build with no limit on a series with a
  high minimum entry strength searched for up to 2^64 nonces holding both
  the node's and the engine's locks, so one request froze the RPC and all
  peer processing until the process was killed. If the tip moves during
  a search, the entry is still valid on its old parent and is kept as a
  branch, the same as one received from a peer.

### D100. A second, read-only token for the local interface

- **Decision:** Beside `rpc.token`, the node creates `rpc.view-token`
  (32 random bytes in hex, mode 0600) in its data directory. A request
  carrying it is served for `GET` and `HEAD` only; any other method is
  refused with `403 forbidden`. `rpc.token` keeps full control.
  `rpc.DialView` dials with it. (GREEN-007, part 1.)
- **Why:** A monitor, a metrics scraper (`GET /v1/metrics`) or a viewer
  needs to read the node but should never be able to pay, build, change
  follows or block peers. Every endpoint that changes something is a
  `POST`, so the method is the scope, with no per-endpoint table to keep
  in step. A second file means the full token never has to leave the
  owner's account.
- **Tier:** Implementation.

### D101. View-only mode, and secrets read through the caller

- **Decision:** An invocation of `pkg/cli` is **view-only** when
  `Stdio.ViewOnly` is set, when `$POON_VIEW_ONLY` is `1`, or when its
  arguments start with `-view-only`. Then every command that talks to the
  node dials with `rpc.view-token` (D100), and a fixed table in
  `pkg/cli/scope.go` lets only the commands that read run: anything not
  listed, a new command included, is refused with `view-only: poon X
  changes things` before it runs. A test fails until every command is
  classified. Separately, `Stdio.Secret`, when set, reads every
  passphrase and seed in place of `In`; `cmd/poon` sets it when standard
  input is a terminal, reading with echo off through `golang.org/x/term`
  and prompting on standard error.
- **Why:** The owner wants a GUI view mode that is the headless code,
  not a second implementation: `poon-gui -view-only` only sets the
  variable. Two layers keep it honest: the node refuses writes from the
  view token whatever the client does, and the table stops local writes
  (node policy, wallet file) that the node never sees. Refusing by default
  means a forgotten command is safe. The secret callback lets the GUI
  mask exactly the input that is a secret instead of guessing, and lets
  the terminal hide typed passphrases, which `bufio` on standard input
  could not. `x/term` is the Go team's, beside `x/crypto` (D83).
- **Tier:** Implementation. Supersedes nothing; GREEN-007 part 2.

### D102. IPv6 addresses that carry an IPv4 address are not public

- **Decision:** The public-address check of D96 also refuses NAT64
  (`64:ff9b::/96` and the local-use `64:ff9b:1::/48`), 6to4 (`2002::/16`),
  Teredo (`2001::/32`), IPv4-compatible (`::/96`) and IPv4-translated
  (`::ffff:0:0:0/96`) addresses, whatever IPv4 address they carry. Listed
  `peers` and `allow_local_peers` work as before.
- **Why:** Red finding RED-007: on a host with NAT64, `64:ff9b::7f00:1`
  reaches 127.0.0.1, so a peer could name loopback or a private host in
  IPv6 form and get past D96. Refusing the ranges outright is simpler and
  safer than decoding each form (Teredo obfuscates its address, and a
  network may use its own NAT64 prefix, which no check can know): a peer
  reachable through one of them has a native IPv4 address to give.
- **Tier:** Node policy. Amends D96.

### D103. The address view is bounded per request

- **Decision:** `watch.AddressPage` (behind `GET /v1/address` and `poon
  address`) looks at no more than 50×`limit` entries per request in all
  followed pools, at most `limit` matching items per pool, from height
  `below` down (0: the tips). The reply's `next` lists each pool it did
  not finish with the `below` to ask for the rest. It checks the
  request's context before each pool and while walking. `AddressOf` keeps
  its signature, from the tips.
- **Why:** Red finding RED-008: the view walked every followed pool's
  ledger to height 1 under the engine's lock, and the read-only view
  token (D100) could ask for it, so a reader could stall the node on a
  tall ledger. `LedgerPage` already had this bound (D94).
- **Tier:** Implementation.

### D104. Node logs are structured, and a stopping interface always stops

- **Decision:** The node logs through `log/slog` (`pkg/logging`, formats
  `plain`, `text` and `json`, levels from the node policy's `log` section
  or `poon node -log-level` and `-log-format`). Text from a peer goes only
  into attributes, which are quoted, never into the message, and the
  debug line for each received message is capped at 200 a second per
  host, with the number dropped logged after. When the local interface
  stops, the event hub refuses new subscribers once closed (a late one
  gets a closed stream at once), and a request still running after
  `rpc.ShutdownTimeout` (5 seconds) is cut off; neither makes the stop
  fail.
- **Why:** GREEN-006, with Red's review of the debug level: a peer must
  not be able to forge log lines or fill a disk. The stop: GUI GREEN-015
  item 3 saw `poon node` exit 1 with "context deadline exceeded"; a watch
  that subscribed after the hub closed during a stop or reload waited
  forever and held the shutdown past its deadline.
- **Tier:** Implementation.

### D105. Faster checks and stores that change no result

- **Decision:** Four of Orange's Round 3 proposals are adopted, none of
  them a rule change. Each series remembers up to 16384 witnesses that
  satisfied their policy for a tid, under a key covering the policy, the
  witness data and the tid, and skips only the satisfaction function for
  them. A node verifies an item's signatures before taking its own lock
  (`Engine.PreverifyTx`, `PreverifyEntry`), meant to be only for what
  `Handle*` would verify too: not for an item seen or held, and not for an
  entry that fails `entry.CheckShape` (series, pool, order, nonce,
  strength). That fell short, and D107 corrects it.
  The store's group commit lets items wait for one shared fsync after the
  node's lock is released; a node event now fires after the write and
  before the fsync, while the `Handle` call returns only after it. The
  ledger keeps its off-chain set, and hash functions reuse digests.
- **Why:** Orange measured each (ORANGE-001 to 005): a 64-node simulation
  from 41 s to 16.7 s, a no-sync node from 12.9k to 35k transactions a
  second on 4 cores, and a syncing node from 2.9k to 17.4k. The guard on
  entries keeps `entry.CheckStructure`'s order, strength before signatures, so a
  peer cannot make a node verify signatures without doing an entry's
  work. An event before the fsync can show or forward an item that a
  power loss then takes from this node's disk; peers still hold it and
  the node fetches it again, as it would any item it missed, so nothing
  depends on the event coming after the fsync.
- **Tier:** Implementation.

### D106. A reload onto a broken policy is refused, and seeds are read hidden

- **Decision:** `POST /v1/reload` (and `poon reload`, and `poon follow`
  through it) loads the node policy first, and answers 422 with the
  reason if it does not load; SIGHUP does the same check, logs "reload
  refused" and keeps running on the policy it started with. `poon wallet
  create -restore -` reads the seed like a passphrase, through
  `Stdio.Secret` when a front end gives one, and `cli.SecretFlags()` names
  the flags whose values can be secrets (`seed`, `restore`) for front ends
  that keep command lines.
- **Why:** GREEN-011: a mistake in `node.json` followed by a reload
  stopped the node for good while `poon reload` printed "reloaded". GUI-006:
  a seed on the command line can be read by other users (as with D98),
  and the GUI's terminal masks secrets in its history. The hex form of
  `-restore` still works, for scripts.
- **Tier:** Implementation.

### D107. Preverifying runs the cheap checks first and stops at a bad witness

- **Decision:** `Engine.PreverifyTx` and `PreverifyEntry` hold the engine's
  lock for every check `HandleTx` or `HandleEntry` runs before a
  signature, and find the address each witness must satisfy:
  `mempool.Pool.Owners` (not seen, pending or selected, no conflict or
  pending dependency, room, `tx.CheckForm`, then `tx.Owners`: mint
  claimed, inputs unspent at the tip and of the mint, amounts) and
  `ledger.Pool.EntryOwners` (shape and strength, not held, parent held,
  then `entry.Owners` against the state after the parent). Outside the
  lock `tx.Preverify` checks witness *i* against its owner with
  `CheckCached`, the same call `Check` makes, in order, and stops at the
  first failure; an entry stops at its first bad transaction. An item
  that fails a cheap check costs no signature check, and one with a bad
  witness costs one ahead and one under the lock. `ledger.Pool.AddEntry`
  now checks the parent before any claim's witness. The mempool wraps a
  check's error with `%w`, so a bad witness shows as `tx.ErrWitness`, and
  `pkg/p2p` charges a pushed transaction with one as an invalid item.
  `policy.Registry.Preverify` and `series.Series.Preverify`, which ran a
  witness without its address or any state, are removed.
- **Why:** Red finding RED-009: D105's preverify verified every witness of
  a peer's frame before the cheap checks, did not stop at a failure,
  remembered passes for inputs that do not exist, and a refused
  transaction was never an offence. A peer could make a node spend about
  390 times the CPU of the old path per byte, repeatedly, and fill the
  witness list with its own keys. With the order restored, a peer must
  own real unspent portions to get a signature checked, and a bad one
  costs it standing. No honest node forwards a transaction with a bad
  witness, since it checks before forwarding.
- **Tier:** Implementation. Corrects D105.

### D108. A failed fsync stops the pool's store

- **Decision:** A `store.Log` latches its first failed write or fsync
  (`ErrFailed`). After it the log takes no appends, `Durable` returns the
  error for every record not already synced and never runs the sync
  again, and `Rewrite` and `Close` return it. The node logs one error per
  pool and every later item of that pool fails with the error and is
  neither stored nor forwarded; a restart replays what is on disk.
- **Why:** Red finding RED-010: after a failed `fsync` Linux may drop the
  unwritten pages and report success on the next one, so the group commit
  (D105) let a waiter behind the failed sync retry it and report the same
  records durable. Others (PostgreSQL among them) learned to treat a
  failed fsync as fatal. Stopping the pool's store, rather than the whole
  node, keeps the other pools running; the lost tail is held by peers and
  fetched again.
- **Tier:** Implementation.

### D109. Grinders: devices, a registry per hash, plans and jobs

- **Decision:** Hash work goes through `pkg/grind` (M11). A `Registry`
  holds device probes and grinders keyed by kind of device and hash ID; a
  grinder for hash 0 is generic and grinds any hash. `Choose` makes a
  `Plan` for a hash on a named device, or on `auto`, which prefers a
  device other than the CPU with a fast grinder for the hash, then the
  CPU's fast grinder, then a generic one (`fallback`), and says why.
  Threads default to every logical core but one and are capped at the
  device's. The search loops of `pkg/entry` and `pkg/layer` take any
  `hash.NewHasher`, a ctx and a tries counter through `engine.Grind`, and
  find what the one-goroutine search finds. A `Manager` in the daemon runs
  jobs on a target (`tip`, `pending` or an entry hash), never a hash: the
  target's series gives the hash. `tip` uses the selected tip, or the
  best branch while none is selected. Jobs work in 2-second slices from a
  random nonce and may be limited by `for`, `hours` and `until_from`;
  at most 16 run at once and the last 32 ended are kept. Jobs come from
  `poon grind`, `/v1/grind` or `node.json`'s `grind` section. A build or
  work request may grind for at most 4 minutes (`MaxGrindFor`, under the
  client's timeout); longer work is a job. Starting and stopping jobs are
  writes, which the view token cannot do.
- **Why:** The owner asked (2026-10-28) for fast grinding that detects the
  hardware, lets the user pick or leave it on auto, assigns work by hand,
  on a schedule or automatically to specific pools and entries, picks up
  the series' hash by itself, and has one modular grinder per hash type.
  A registry keyed by kind and hash makes a GPU or a new hash one
  `Register` call; the generic grinder means a hash added to `pkg/hash`
  can be ground at once. Leaving one core free keeps the node responsive
  to peers and the RPC. GREEN-016, ORANGE-006, ORANGE-007.
- **Tier:** Implementation. No consensus change: a grinder only finds
  nonces faster.

### D110. Front ends get secret output, error codes and doctor fixes from pkg/cli

- **Decision:** `cli.SecretOutput(args)` says whether a command line
  prints a secret (`keygen`, `wallet seed`), beside `SecretFlags`.
  `cli.ErrorCode(err)` maps an error to a stable code: the node's own
  `rpc.Code*`, or `no_node` (wrapped `rpc.ErrNotRunning`, which `Dial` now
  returns, or a refused dial), `view_only` (`cli.ErrViewOnly`), `no_input`
  or `error`. `poon doctor` takes `-o json|table` (`-json` stays), and a
  failed check carries `fix_args`, the `poon` arguments that fix it. An
  interrupted `poon grind run` stops its job, prints an `end` line and
  exits 0.
- **Why:** The GUI must treat secrets and errors exactly as `poon` does
  without copying lists or matching messages (GUI-009, GREEN-021,
  GREEN-022, the owner's rule that the two never diverge).
- **Tier:** Implementation.

### D111. A deep parent is checked once, and its revert is the sender's cost

Partly superseded by D116: an entry pushed over the revert budget goes to
the chase queue instead of being dropped.

- **Decision:** `ledger.Pool.EntryOwners` (the engine's preverify) refuses
  with `ErrDeepParent` when building the state after an entry's parent
  would revert and apply more than `MaxPreviewCost` (64) entries;
  `AddEntry` still takes the entry, under the lock, with its signatures
  verified there as before ORANGE-004. `Engine.EntryCost` reports that
  number of entries, and `pkg/p2p` draws it for every pushed entry from
  the sender's new `revert` budget in `tracking` (`Spend`, 200,000 entries
  a minute per address by default; requested entries are not charged).
  Over it the entry is dropped and the address flagged once per window.
  `POST /v1/grind` takes only the source `user` (or none), so
  `DELETE /v1/grind?source=user` stops every job made over the RPC.
- **Why:** RED-011: an entry on the pool id costs a revert of the whole
  selected chain (about 60 ms at 40,000 entries with transactions), and
  BLUE-005 had made the node pay it twice under the engine lock, for an
  entry that needs no work or valid signature. An honest entry builds on
  the tip or near it, so the bound costs it nothing; an honest deep reorg
  arrives through the chase, as requested entries. At the default budget
  one address may make the node revert about 0.3 s of chain a minute at
  40,000 entries. A cached view and a work gate on the fork depth (Red's
  other options) are left open: the cache costs memory as large as the
  chain, and the gate is a consensus change for the owner.
- **Tier:** Implementation. No consensus change: what is valid and what is
  selected are unchanged.

### D112. Grind jobs: leases, payment targets, refusals at start, steady events

- **Decision:** A `grind.Spec` may carry a `lease` (1s to 10m). The job
  stops, with that reason, unless it is renewed (`Manager.Renew`,
  `POST /v1/grind/{id}/renew`) within it. `poon grind run` asks for a
  15-second lease and renews it every 5 seconds, and `poon` (but not
  `poon node`, which reloads) stops on SIGHUP as on an interrupt,
  unless SIGHUP is ignored already, as under `nohup` (GUI-011). A target
  `tx:TID`, with `until_from`, follows one payment through
  `Engine.Payment`, the call `poon tx` reads: entries while it is pending,
  then layers on its entry until from(e) reaches the goal; it fails if
  the payment was held and is gone. A job that would work now is refused
  at `Start` if a device cannot grind one of its hashes; one with `hours`
  is not. Events: one job-wide `start` with the spec, a per-pool `plan`,
  `progress` at most once a second with the rate over that second, and a
  `hint` on `waiting`. Job-wide events pass a watch filter on series or
  pools when the job's spec can work on one of them. A job's own context
  and its `for` timer are both cancelled when it ends. `cpu-blake3-cv`
  becomes BLAKE3's CPU grinder; the SIMD lanes grinder stays a prototype
  behind `GOEXPERIMENT=simd` until Go's `simd` package is stable.
- **Why:** GUI-010: a followed job outlived a dead follower and ground on
  for nobody. The `for` timeout replaced the job's cancel, so each such
  job left a context on the manager's until the node closed. GREEN-017:
  a start that succeeded on a missing device failed only later; a
  series watcher never saw a job end; `run` printed two starts. GREEN-019:
  people grind to make a payment safe and hold a TID, not an entry hash.
  GUI/Orange: thousands of progress lines a second on easy targets, with
  a rate measured over a few milliseconds. GREEN-027: a waiting job gave
  no next step. ORANGE-009 and ORANGE-011 measured the grinders.
- **Tier:** Implementation. No consensus change.

### D113. The grind schedule changes live, without a reload

- **Decision:** `GET /v1/grind/schedule` returns `node.json`'s `grind`
  section, and `PUT /v1/grind/schedule` replaces it: the node validates
  and saves it, then `Manager.Schedule` stops the jobs the policy started,
  takes the new defaults and starts the new jobs, reporting any that did
  not start. `poon grind schedule` lists, adds (the job flags without
  `-for`, which a job that runs within its hours has no use for), removes
  (by number from 1, or `-all`) and sets the defaults, through the node
  when it runs and in `node.json` when it does not. Without `add`,
  `remove` or `set` it only reads, so it runs in view-only mode.
- **Why:** GREEN-026: the GUI may not write `node.json`, and editing the
  schedule by hand needs a reload, which would stop every user job.
  Applying the section in the manager keeps user jobs running.
- **Tier:** Implementation.

### D114. A branch costs what its entries hold, once, whoever sent it

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, a rival costs its pool entries' and credit entries' roll steps (D249, D252).

Partly superseded by D116: the `MaxBareRun` limit is removed, and entries
a chase takes in after checking their work are not charged.

- **Decision:** `ledger.Pool.AddEntry` keeps the state after the entry it
  added (unless that entry switched the ledger) and starts the next entry
  on it from there; a switch or the prune of that entry drops it.
  Off-chain nodes keep their anchor height and the pool its set of
  off-chain leaves, so ranking and weighing a branch no longer walk it.
  View cost (`ViewCost`, `EntryCost`, the `revert` budget, D111) is one
  unit per entry reverted or applied plus one per transaction in it;
  `MaxPreviewCost` is 256 units. `pkg/p2p` charges entries a chase takes in
  to the sender's `revert` budget as it does pushed ones, and ends a fetch
  at more than `MaxBareRun` (4,096) entries in a row without layers in a
  series without entry hash credit. `nodepolicy.Save` writes a temporary
  file of its own, syncs it and renames it; the RPC serialises its edits of
  `node.json` (follow, unfollow, the grind schedule, which it applies under
  the same lock), `grind.Manager.Schedule` runs one call at a time, and
  `Manager.Start` holds its slot from the `MaxJobs` count to the insert.
- **Why:** RED-012: a branch of L entries without layers cost O(L^2)
  (32,000 entries took 32.5 s) in re-applied state, anchor walks and leaf
  scans, and a chase took them in uncharged and without a work check; now
  the cost per entry is flat (1.5 us at 16,000 and 64,000 entries). Entries
  with transactions cost up to 45 times more to revert than empty ones, so
  counting entries alone let a busy chain cost far more lock per budget.
  An honest catch-up or switch taken in order costs only its first revert.
  RED-013 and RED-014: concurrent writers of `node.json` tore the file
  and lost updates, and concurrent starts passed `MaxJobs`.
- **Tier:** Implementation. No consensus change: what is valid and what is
  selected are unchanged.

### D115. No consensus rule outside the design documents; node policy may never refuse a heavier ledger

- **Decision:** The owner's rule, recorded in `AGENTS.md`: no consensus
  rule is added outside the design documents without the owner's
  approval, and every suggested consensus change goes to Black first.
  Work targets node policy, on one condition: no node policy, alone or
  with others, may make a heavier valid ledger unacceptable for good, so
  a hard fork is impossible whatever the settings. Node policy may decide
  when, how fast, from whom and in what order, and may ask for work before
  it spends anything; it may not set a depth limit, nor a size or count
  limit that every peer would hit. The consensus audit
  (`docs/consensus-audit.md`) lists what the code did that broke this; its
  plan is D116 and D117, its test P0 is
  `pkg/p2p/heavier_test.go`, run in CI with the default and the tightest
  settings and, for items over 16 MiB, in a step of its own.
- **Why:** The owner, 2026-10-30 and 2026-10-31, after the audit found
  two caps that acted as consensus (C1, C2) and four node limits that
  could stop a node reaching a heavier ledger (G1 to G4).
- **Tier:** Process. It decides how every later change is judged.

### D116. A chase never refuses a heavier ledger: it halves, rechecks and yields

- **Decision:** For audit items P2 to P5. `pkg/p2p` drops `DepthLimit`,
  `ProvisionalLayers`, `MaxBareRun` and `FastCatchUp` (the node policy's
  `depth_limit` and `fast_catch_up` still load and are ignored). The
  common entry is found by halving over the node's own selected ledger,
  anchored only on entries it holds, about log₂(height) requests at any
  depth. The work check pages the sender's hashes forward with no cap on
  layers. Entries fetched after the work check are not charged to the
  revert budget; a whole-ledger fetch and pushed entries still are, and
  `tracking.Spend` lets one spend larger than the whole budget pass in an
  empty window. Over the budget, or past `ChaseSlice` (2 minutes), a chase
  yields (`chase.Yield`): its sender waits `YieldWait` (5 s) with no
  backoff, and what it learned is kept (`progress`, up to 256 chases) so
  the next one goes on from there; every slice makes at least one
  request. A pushed entry over the budget is offered to the chase queue.
  Before each extension request the chase checks that no ledger off the
  branch and heavier than its work was selected meanwhile. Only hashes
  shown false go on the known-bad list: an entry hash below the minimum,
  an invalid entry, a listed hash another entry was sent for; a sender
  that repeats a hash, sends entries out of order or weak layers is
  flagged and backed off, and the hashes it named are not listed (G4).
- **Why:** G1 (the revert budget ended a fetch), G2 (4,096 bare entries
  ended a fetch), G3 (16 hash chain pages ended the search) and G4 (a valid
  entry could be bad-listed for a day) each let node policy stop a node
  reaching a heavier valid ledger, which D115 forbids. Halving keeps the
  search cheap without a limit, and yielding with kept progress keeps any
  one chase from holding the queue.
- **Tier:** Implementation (node policy). What is valid and what is
  selected are unchanged.

### D117. No size or count cap on items; large entries travel in parts

- **Decision:** For audit item P1. `entry.MaxTxs`, `tx.MaxInputs`,
  `tx.MaxOutputs`, the witness count cap and the per-item layer cap in
  `pkg/wire` are removed; `encoding.Reader.Count` already refuses a count
  the bytes left could not hold. Wire version 1 gains three types (D76
  allows new types): parts request (26), large (50) and part (51). An
  entry item larger than `p2p.Config.PartsOver` (by default what one frame
  holds) ends an entries reply before it, or is named by a large reply
  when it comes first; the asker fetches it with parts requests, at most
  64 MiB per reply, checks each part starts where the last ended and names
  the stated size, and decodes and checks the hash once whole. Large
  entries are announced with a notice, never pushed; a pending
  transaction too large to push travels only inside an entry. The store
  writes a record over `MaxRecordSize` as `KindPart` records and a last
  record of its kind.
- **Why:** C1 and C2: the owner refused both caps. A valid entry larger
  than a frame, or a transaction with more than 65,536 outputs, could not
  be decoded or sent at all, so every node would refuse a ledger holding
  one: a hard fork.
- **Tier:** Implementation and wire (new message types; byte forms of
  entries and transactions unchanged, so no test vector changes).
  A layers reply for one entry with more layers than a chunk holds
  (about two million) sends the strongest that fit; the extension that
  follows carries them all, in parts.
- **Not yet:** an entry is put together in memory, not on disk, and the
  RPC body limit (8 MiB) applies to items submitted locally. Both are
  noted for Round 8.

### D118. The node's own grinder may keep every layer above a floor (ORANGE-010)

- **Decision:** Node policy `grind.layer_floor`, 0 (off) by default. Above
  0, each search also hands the node the strongest layer of every range of
  4,096 nonces that reaches the floor, raised to the series' minimum layer
  strength; the node takes each in as its own layer and forwards it. The
  strongest layer of the search is still taken in first.
- **Why:** ORANGE-010 measured 3 to 7 times the credit for the same work.
  Black's condition: the grinder only submits more layers and drops
  nothing counted, so what any node accepts and selects is unchanged.
- **Tier:** Implementation (node policy). Red checks the higher honest
  layer rate against the flood limits in Round 7 Part B.

### D119. Round 7 adoptions: BLUE-007, GREEN-020, ORANGE-012, ORANGE-013, GREEN-031

- **Decision:** BLUE-007 (RED-012 to RED-014, D114) is merged, with its
  per-peer budget reworked by D116. GREEN-020 (the start state outside a
  job's hours, shorter tables), ORANGE-012 (SIMD lane grinders behind
  `GOEXPERIMENT=simd`, `layer.Search`) and ORANGE-013 (the ended channel
  and progress ticker) are merged. GREEN-031 and GUI-013: `poon grind
  schedule remove N -target T` removes nothing unless each numbered job
  grinds T.
- **Why:** Each was reviewed in Round 6 and measured or tested; the guard
  stops a stale row number from removing another job.
- **Tier:** Implementation.

### D120. Work is asked for and listings are paced; large parts go to disk

- **Decision:**
  - **RED-015.** A chase's progress holds only what work backs: the page of
    hashes being checked, the listed hashes that carried layers (by index,
    so step 5 still checks that each is the entry sent there), and the
    entries fetched. A hash with no layers is let go once its layers are
    counted. After `p2p.Config.WeightlessPages` (64) pages in a row that
    bring no work, the chase yields and goes on later from its progress.
    The first page after the pool_id is the sender's first hashes.
  - **RED-016.** A node that holds nothing checks the work from the
    pool_id before a whole-ledger fetch. Every part of a large entry must
    hold at least a byte and stay within the stated size, and the first
    must start with the expected parent. Parts go to a temporary file
    (`p2p.Config.PartsDir`). A fetch past its slice yields, keeping the
    file and its offset, and the file is removed when the fetch ends, its
    progress is forgotten, or the host stops.
  - **RED-017.** A parts reply copies the item under the engine lock and
    encodes it outside, in a cache of items (one minute after last use,
    256 MiB in all).
  - **RED-018.** A layer floor sends at most 16 extra layers per search,
    the strongest first, and 50 a second across searches.
  - **RED-019.** `poon grind run` retries a failed renewal while the lease
    may still hold, and stops renewing only for a job the node does not
    know or that is done.
- **Why:** Red's Round 7 findings. Under D115, nothing here refuses a
  heavier ledger for good. A real heavier ledger has work, and the node
  waits for it. A listing with no work costs the node a page of memory
  and a paced share of its time, not 948 MB in 15 s. A claimed size costs
  disk only as the sender sends the bytes, and no size is refused. Work
  on a heavier ledger may sit on any of its entries, so weightless pages
  are paced, not ended. The extra layers a floor keeps add credit and
  remove none, so dropping some changes only how much of its own work a
  node sends (D118's condition holds).
- **Tier:** Implementation (node policy and the CLI). No consensus change:
  what is valid and what is selected are unchanged.
- **For Black:** the RED-015 and RED-016 changes touch G3. Pacing is by
  pages in a row without work and by the time slice. The only new gate is
  the work check before a whole-ledger fetch, which any heavier ledger
  passes. Decoding a large entry still needs it whole in memory (D117's
  "not yet").

### D121. Held branches, deep layers and many layers are always reachable (Black's Round 7 review)

- **Decision:** Fixes for Black's B1 and conditions C-1 to C-3 in
  `docs/consensus/source/ROUND-7.md`, all node policy.
  - **B1.** When the sender's newest held hash is off the selected
    ledger, `findCommon` walks back through entries held locally (no
    request, no limit) to where that branch leaves the selected ledger;
    the walked hashes go first in the listing, and steps 4 and 5 run as
    for any branch. When the newest held hash is on the selected ledger,
    `topUpLayers` asks for the layers on the sender's own hashes, page by
    page back from its tip, until the node is as heavy as the sender
    stated or the sender's chain ends; it yields past its slice and goes
    on from saved progress. It used to ask about this node's latest
    entries, which a sender on another branch does not hold.
  - **C-1.** When the node's own ledger outgrows the work counted so far,
    `fetchBranch` hands back to step 4 to count more of the listing; only
    a branch counted to its end ends as not heavier.
  - **C-2.** Past 256 remembered chases the one with the least shown is
    forgotten: not worked before worked, then less work, then oldest. A
    worked chase is never forgotten for one that is not.
  - **C-3.** Wire types 27 (layers-from request), 52 (many layers) and 53
    (layers from), as D76 allows. A layers reply ends before an entry with
    more than `p2p.Config.LayersWhole` layers (by default what one frame
    holds) and names it in a many-layers reply when it comes first; the
    asker pages its nonces strongest first from any index until all have
    come (`askLayers`, `layersFrom`). The strongest-first order means
    layers that arrive meanwhile can only move ones already read later,
    so paging misses none. The old truncation to the strongest that fit
    is gone.
  - **G4 note.** A sender that sends another entry where it listed hash W
    is flagged; W is no longer bad-listed, since it may be a valid
    entry's hash the sender copied.
  - **Budgets.** `tracking.Spend` counts only what it lets through, so a
    message dropped over a budget adds nothing and a steady sender gets
    the budget's rate (ORANGE-016's point; Black's B1 note).
  - **C-4** (ORANGE-014): the set key's coverage is recorded at `setKey`.
  - `encoding.Reader.Count` refuses a count past `int` on a 32-bit build.
- **Why:** B1 was a reproduced hard fork: a node holding a heavier
  branch's entries without their layers never switched (D115). C-1 to C-3
  could, by reading, keep a heavier ledger out of reach in narrow cases.
- **Tier:** Implementation and wire (new message types; no byte form of
  an entry, transaction or layer changes, and no rule of validity or
  selection).

### D122. Round 8 adoptions: GREEN-032, ORANGE-014, ORANGE-015, ORANGE-016

- **Decision:** GREEN-032 (`nodepolicy.Grind.IsZero` counts every field,
  so a section of only `layer_floor` or `layer_rate` is saved and
  checked; the `-layer-floor` flag of the schedule's `set`, and `-layer-rate`
  added here; `poon CMD -h` exits 0). ORANGE-014 (`policy.Registry.CheckAll`
  checks many witnesses on every core and remembers the set as one key,
  on Black's conditions C-4). ORANGE-015 (`Engine.Tip` for events and
  stated weight, no branch walk). ORANGE-016 (`grind.layer_rate`, 10 a
  second by default, strongest first), combined with BLUE-008's per-search
  and per-second caps (D120): the stricter of the two applies.
- **Why:** Measured in Round 7 Part B and cleared by Black.
- **Tier:** Implementation (node policy).

### D123. Round 8 fixes: RED-020, RED-021, RED-022 (BLUE-009)

- **Decision:**
  - **RED-021.** `askLayers` gives each answer, and each page of an
    entry's many layers, to the caller as it arrives. `checkWork` counts
    every layer as it comes and stops paging once the work counted beats
    the node's; `topUpLayers` takes each page in as it comes. Only the
    count of nonces read is kept between pages. Nothing caps the layers:
    an entry whose work needs every page gets every page (D115, D121).
  - **RED-020.** Under the engine's lock a layers-from or parts reply
    only counts the entry's layers (`Pool.LayerCount`) or copies its
    nonces unsorted (`Pool.LayerNonces`). The hashing and the
    strongest-first sort run in the reply closure, outside the lock, and
    the order is cached for one minute under the entry and its layer
    count, so the pages of one fetch sort once and a new layer makes a
    new order. A layers reply counts before it copies.
  - **RED-022.** Before each part of a large entry is asked for, the free
    space of the parts directory's disk is read. When the part would go
    into the reserve, the larger of `p2p.Config.PartsReserve` (1 GiB by
    default) and 2% of the disk, the chase yields with the parts it has
    and goes on from their offset once there is room. It is never
    refused, and no size is capped. When the space cannot be read, the
    fetch goes on as before.
- **Why:** RED-021: a sender's claimed layer count could make a node hold
  every nonce of one entry before it counted any. RED-020: sorting
  millions of layers under the engine's lock stalled every peer. RED-022:
  a claimed size could fill the disk the store needs.
- **Tier:** Implementation (node policy). No consensus change: no rule
  of validity or selection, and no byte form, changes. For Black: every
  change paces or stops reading once the answer is known; none refuses a
  heavier ledger, and a fetch at the disk reserve waits rather than fails.

### D124. Long chases and paged layers always go on (Black's B2, B3 and C-5)

- **Decision:**
  - **B2.** ORANGE-018 is adopted: a chase counts the requests it sent
    each sender over `p2p.Config.RequestPaceWindow` (a minute) and
    yields, with its progress kept, at `RequestPace` (480, under the 600
    a minute peers serve by default). A request that times out ends the
    chase as the new outcome `chase.Stalled`: the sender is backed off
    as after Nowhere, but it stays in the group and the chase's progress
    is kept, so the next chase with it goes on from where this one
    stopped. A sender with a budget below the pace, or a slow link, only
    delays the chase.
  - **B3.** Paging one entry's many layers (`layersFrom`) checks the time
    slice and the pace before each page after the first, and yields with
    the entry and its offset kept in the chase's progress. The order is
    checked across pages in constant memory: within a page each layer
    comes after the one before it (stronger first, the lower nonce first
    among equals); a page may start with layers read already, as layers
    that arrive meanwhile push read ones later, but no more of them than
    the stated total grew by, and the run must reach the furthest layer
    read before any layer past it. A total that shrinks, a page past the
    total, or any other order is false (the sender is flagged, nothing is
    bad-listed).
  - **C-5.** `askLayers` reports how many hashes, from the first, it
    counted whole. Step 4 moves on only past those: an entry it stopped
    in the middle of keeps its offset, and the entries after it are asked
    for again when the chase comes back to step 4 (C-1). The early stop of
    RED-021 stays.
  - **RED-022's condition.** A chase that waits for disk space logs a
    warning, its group's new `waiting` and `waiting_since` fields show it
    in `poon chases`, `poon doctor` warns about it, and the metric
    `poon_chases_waiting_disk` counts it. Every yield or stall records its
    reason in `waiting`.
- **Why:** Black's Round 8 review (docs/consensus/source/ROUND-8.md).
  Under the default budgets a long heavier branch overran the sender's
  budget, timed out and started again for ever (B2, measured by Orange),
  and a sender could hold a chase slot by paging one entry for ever (B3).
  The early stop could skip uncounted entries of a one-page branch, which
  brought back Round 7's C-1 (C-5). All three break D115.
- **Tier:** Implementation (node policy). No rule of validity or
  selection, and no byte form, changes. Tests:
  `TestChaseBelowSenderBudgetIsReached`, `TestHeavierLedgerLongBareRun`
  (100,000 bare entries with the default budgets, in CI's long step),
  `TestManyLayersPagingYieldsAndGoesOn`, `TestManyLayersRepeatedAreFalse`
  and `TestEarlyStopCountsTheRestLater` (the last three fail on the Round
  8 code), and `TestStalledKeepsTheSender`.

### D125. Grind schedule changes are made on the node (GUI-014)

- **Decision:** `POST /v1/grind/schedule/edit` takes a
  `nodepolicy.GrindEdit` (remove, remove all, add, set) and applies it to
  node.json's grind section under the interface's policy lock, so two
  changes made at once both take effect. A numbered removal names the
  whole job, which must still be at that number, so a stale number never
  removes another job, even one with the same target. `GET` and the
  replies carry the section's `version`; a `PUT` with `If-Match` replaces
  only that version, and an edit may name one too. A stale change fails
  with code `conflict`. `poon grind schedule add|remove|set` sends edits;
  without a running node it applies the same edit to node.json.
  `rpc.Client` gains `GrindEditSchedule` and `GrindReplaceSchedule`.
- **Why:** GUI-014 (GUI Red, PR #39): a client read the section and wrote
  it back whole, and RED-013's lock only ordered the writes, so a removal
  and an addition made at once (the GUI and a shell) lost one of them.
- **Tier:** Implementation (node policy, the RPC). Grinding schedule only.

### D126. Round 9 adoptions: ORANGE-017, GREEN-033

- **Decision:** ORANGE-017 (a counting writer gives `Entry.Size` and
  `Tx.Size`, encodings are presized, and a kept entry's size is checked
  before it is encoded, so a large item is encoded once). GREEN-033 (the
  daemon puts large-entry parts in `<data dir>/parts`, mode 0700, and
  removes `poon-parts-*` leftovers when it starts; `layer_rate` documented
  in nodepolicy.md).
- **Why:** Measured or found in Round 8 Part B and cleared by Black.
- **Tier:** Implementation (node policy). The bytes are unchanged
  (`pkg/vectors` and the round-trip tests pass).

### D127. `grind.layer_rate` is at most 50 (GUI-015)

- **Decision:** `nodepolicy.MaxLayerRate` is 50 layers a second, down
  from 1,000. A section asking for more does not validate, so `poon grind
  schedule set -layer-rate`, the RPC and the GUI's form refuse it.
- **Why:** GUI-015 (GUI Red, PR #42): peers take 6,000 layers a minute
  from one node by default (100 a second) and flag a node that keeps
  sending more once a minute, which times it out after about 10 minutes
  and blocks it for 24 hours after about 30. Half the budget leaves room
  for the node's other layers and the ones it forwards.
- **Tier:** Implementation (node policy). It bounds only what this node's
  own grinding adds with `layer_floor`; nothing it accepts or fetches
  changes, and the chase still fetches any layers it needs.

### D128. Round 9 fixes: RED-023, RED-024, RED-025 (BLUE-010)

- **Decision:**
  - **RED-023.** A yielded chase's progress, its parts file included, is
    forgotten once its sender has been disconnected for
    `p2p.Config.ProgressGrace` (2 minutes) or no chase has taken it up for
    `ProgressTTL` (an hour). The sweep runs at each save, at each
    disconnect and every `CheckEvery`. A sender back within the grace goes
    on from what it left. A fetch that would wait for disk space first
    removes the parts files of senders that are not connected, whatever
    their grace, and checks again.
  - **RED-024.** `fetchParts` keeps its parts whenever the chase keeps its
    progress (`Outcome.Keeps`: a yield, or a stall such as a timeout), so
    the next chase goes on from the offset it reached. A false entry, a
    finished one, or a chase that ends otherwise lets them go.
  - **RED-025.** `nodepolicy.Load` brings a `grind.layer_rate` over
    `MaxLayerRate` down to it and notes it in `Policy.Lowered`; the node
    logs a warning and `poon doctor` shows one. Writes stay strict. A bound
    is only ever lowered this way.
- **Why:** RED-023: a sender that left kept disk and memory until the
  node restarted, and with D123's disk reserve could keep honest
  large-entry fetches waiting for ever. RED-024: one timeout threw away a
  large entry's parts. RED-025: lowering a bound made older valid files
  stop the node from starting.
- **Tier:** Implementation (node policy). No consensus change: no rule of
  validity or selection, and no byte form, changes. For Black: the grace
  and the time to live forget only kept progress, which a later chase
  rebuilds from the sender; nothing refuses a heavier ledger, and no
  limit is added to what a ledger may hold.

### D129. Kept progress outlasts the backoff (Black's C-6)

- **Decision:**
  - `ProgressTTL` is counted from when the progress was saved or, if
    later, from when its sender's backoff ends, so a stalled chase's
    progress is never forgotten while it waits for its next turn,
    however long the backoff has grown.
  - A stall after the chase took something in (entries, layers, part
    bytes or counted work, compared by a snapshot of the progress) is the
    new outcome `chase.Slowed`. The sender waits the first backoff step,
    its doubling starts again, it stays in the group, and the progress
    is kept. A stall that took nothing in still doubles the backoff.
  - `ProgressGrace` now removes only a departed sender's parts file. The
    rest of its progress, which costs little memory and is capped at 256
    chases, goes at the time to live.
- **Why:** Black's Round 9 review (docs/consensus/source/ROUND-9.md): with
  BLUE-010's time to live of an hour against a backoff doubling to an
  hour, a sender that stalls every time lost its progress just as its
  next chase came due, so a branch needing more than one chase's worth of
  transfer was never reached from it (B2 again, for slow senders).
- **Tier:** Implementation (node policy). It changes only when progress is
  forgotten and how long a sender waits. Tests:
  `TestSlowSenderIsReachedOverManyChases` (fails on the BLUE-010 code),
  `TestProgressOutlastsTheBackoff`, and `TestDepartedSenderLeavesNothing`
  (now: the parts file goes at the grace, the progress stays).

### D130. Round 10 adoptions: ORANGE-019, GREEN-034, the grind limits

- **Decision:** ORANGE-019: the default `p2p` `HashLimit` is 4,096, what
  peers already serve, so a long listing takes 16 times fewer requests
  under the pace (a 100,000-entry bare run in about a second instead of
  two minutes); `WeightlessPages` stays at 64 pages, as Black prefers.
  GREEN-034: `poon grind schedule` prints the section's version, and
  `add`, `remove` and `set` take `-if-version V`. The schedule replies
  carry `limits` (`nodepolicy.Limits()`: the most jobs, threads,
  `layer_floor` and `layer_rate`, and the default rate), so the GUI
  offers exactly what validates (GUI/Blue's ask). `remove -target` is
  now described as a check on what was meant, since the removal names
  the whole job (D125).
- **Why:** Measured or found in Round 9 Part B and cleared by Black.
- **Tier:** Implementation (node policy, the RPC and the CLI).

### D131. Round 10 fixes: RED-026, RED-027 (BLUE-011)

- **Decision:**
  - **RED-026.** `progress.counted` holds the entries whose layers were
    counted, not a hash for each layer. An entry listed again is not
    counted again. Within one reply an entry's layers are told apart by
    nonce, and `layersFrom` passes on only layers not read before, since
    D124's order check already tells which ones in a page repeat. So kept
    progress holds nothing for each layer.
  - At `ProgressGrace` a departed sender's progress loses its parts file
    and is cut down to its common entry (a topping-up progress, which
    holds a page at most, keeps the rest). It is kept to `ProgressTTL` as
    D129 says, so C-6 holds. A sender that comes back lists and counts
    again from the common entry.
  - **RED-027.** A fetch about to wait for disk space removes, one at a
    time and lowest first, the parts files of kept chases that rank below
    it, connected or not, until there is room. The order is:
    - a departed sender's;
    - then one whose last chase asked for parts and took none;
    - then less shown (C-2's order);
    - then fewer bytes held.
    A chase that ranks at or above the waiting one keeps its parts, so the
    first large entry to fetch always gets its room, and two fetches never
    take turns throwing each other's away.
- **Why:** RED-026: a sender could leave behind about 53 bytes of kept
  progress for each 8-byte layer it sent, for an hour. RED-027: a
  connected sender that stopped sending held the disk reserve, so no
  other large entry was fetched.
- **Tier:** Implementation (node policy). No consensus change: no rule of
  validity or selection, and no byte form, changes. No new limit.
- **For Black:**
  - Nothing here refuses a heavier ledger. What is forgotten is asked
    for again from the sender.
  - The host-wide byte budget Red suggested is not added. It would let
    cheap worked progress make an honest chase that is still counting
    forget its count over and over (D115).

### D132. Black's B4: a trickled claim never holds the disk reserve

- **Decision:** `reclaimParts`' last tie-break (after a departed sender,
  an idle one, and less shown) is now *more bytes still to come ranks
  below*, not *fewer bytes held*. A sender that lists the heavier ledger
  (so it has shown as much as an honest one), claims a huge size for one
  of its large entries and trickles the bytes always has more to come
  than an entry being fetched whole, so its parts give way to the honest
  fetch at the reserve, and its own chase can no longer reclaim the
  honest file. To rank higher it must claim a size no larger than the
  honest one's remainder, and then send all of it, after which the hash
  check decides. Between two honest fetches the one nearer its end keeps
  the room, and it only gets nearer, so they never take turns.
- **Why:** Black's Round 10 review: with the old order the trickler held
  the reserve against every honest fetch of that entry for as long as
  the trickle lasted, so the heavier ledger was never taken (D115). Of
  Black's three shapes, this is the smallest: one parts file per entry
  needs shared state across senders, and turns let the trickler keep
  half the room.
- **Tier:** Implementation (node policy). No rule of validity or
  selection, no byte form and no limit changes. Test (P0):
  `TestTricklerCannotHoldTheReserve` (fails on `31bdf06`, the code
  before it).

### D133. The asker learns each sender's request budget

- **Decision:** When a second request in a row to a peer goes
  unanswered, with no reply from that peer since either was sent, the
  pace to that peer becomes three quarters of what was sent to it in the
  last `RequestPaceWindow`, for 30 windows from the last such drop
  (`reqWindow.dropped`, `paced`). A lower learned pace replaces a higher
  one, and it never rises while it lasts; it applies even when
  `RequestPace` is off. One unanswered request alone, or one sent before
  a later reply, teaches nothing, since it is as likely lost or slow.
- **Why:** Black's Round 10 condition on
  `TestSlowSenderIsReachedOverManyChases`, which guards C-6 and flaked
  under `-race` and load. The cause was real node behaviour, not the
  test: a sender whose request budget is below the asker's pace drops
  the excess and flags the asker once per budget window; ten flags time
  the asker out, the sender then refuses it for the time-out's length,
  and a branch longer than ten windows was not reached from it (D115).
  With the learned pace the asker stays under the budget after two
  drops, so the flags stop at one or two per 30 windows, well below the
  time-out. The test now matches b's pace window to a's budget window,
  counts chases that went on later (slowed or paced), and checks that a
  never timed b out; 30 of 30 runs passed ten at a time under `-race`.
- **Tier:** Implementation (node policy, the asker only). It only slows
  this node's requests. Tests: `TestReqWindowLearnsThePace`,
  `TestSlowSenderIsReachedOverManyChases`,
  `TestChaseBelowSenderBudgetIsReached`.

### D134. GUI-017: offline schedule edits take the data directory's lock

- **Decision:** With no node answering, `poon grind schedule add`,
  `remove` and `set` change `node.json` under `nodepolicy.Lock(dir)`,
  taken without waiting. A running node holds that lock, so an edit is
  refused, and `node.json` left as it was, when a node answered the dial
  but its schedule could not be read, or when a node is starting or
  another command is writing. A leftover `rpc.addr` from a crash holds no
  lock, so the edit goes on. Viewing takes no lock.
- **Why:** GUI/Red's GUI-017: the CLI fell back to writing `node.json`
  whenever reading the schedule from the node failed, which could write
  behind a running node (its next write undoes the change, or the change
  undoes one of its own), and two offline writers raced.
- **Tier:** Implementation (the CLI). Test:
  `TestOfflineScheduleEditTakesTheLock`.

### D135. Round 11 adoptions: ORANGE-020, GREEN-035

- **Decision:**
  - ORANGE-020 as written: a catch-up reply's signatures are checked on
    every core before the entries are applied in order.
  - GREEN-035:
    - A node runs `grind.UserJobs` (4) jobs past a full schedule
      (`grind.MaxJobs` is 20, the schedule still at most 16), so a
      schedule of 16 jobs, even all waiting, never blocks a job a user or
      follower starts. Green's option (b), a schedule cap of 12, was not
      taken: it would have refused files that hold 13 to 16 jobs.
    - A schedule edit that changes only the jobs applies the difference:
      a running policy job still scheduled keeps its ID, tries and rate,
      and only jobs taken out stop, with the reason "the schedule
      changed". A changed default restarts them all. The schedule
      reply's `started` lists the running job of each scheduled job,
      kept or new, in the schedule's order.
    - `Policy.Lowered` is a list of `nodepolicy.Lowered` (the field, the
      value written, the value used and `FixArgs`), and `poon doctor`
      offers `grind schedule set -layer-rate 50` as the fix_args of a
      lowered `layer_rate` (GUI/Grey's ask).
    - The prototyped bench reason and the `node` log component, as
      written.
- **Why:** Measured or found in Round 10 Part B and cleared by Black.
- **Tier:** Implementation (node policy, the grinder and the CLI).

### D136. Round 11 fixes: RED-028, RED-029, RED-030 (BLUE-012)

- **Decision:**
  - **RED-028.** The first pace learned from a sender is a probe. It
    doubles once in each `RequestPaceWindow` in which the sender replies,
    and ends when it reaches `RequestPace`. The pace holds as D133 says,
    and is remembered as the sender's known budget, when either:
    - two more requests in a row are dropped while it is still probing; or
    - after a pace lapses, a drop comes with as much sent as the known
      budget.
    A held pace is lowered only by drops that came with at least half of
    it sent. So a sender that was only slow, or lost two requests, is soon
    served at the pace it allows, and a sender with a smaller budget
    costs at most one more round of drops when it is first learned.
  - **RED-029.** At the disk reserve, a kept parts file ranks as slow, just
    above a departed sender's, when the last chase that asked it for parts
    took in less than `partsMoving` (1 MiB, a sixty-fourth of a parts
    reply) or a parts request timed out. This is kept on the progress, so
    a waiting chase is ranked by its own last chase too. A sender that
    trickles a part a chase gives way to a fetch that is moving, whatever
    size it claims. Among fetches that are moving, D132's order stands.
  - **RED-030.** `poon follow`, `poon unfollow` and `poon init -force` write
    `node.json` only under `nodepolicy.Lock`, through the helper
    `lockPolicy` that D134's schedule edit now uses too. When a node is
    holding the lock, the write is refused and nothing is changed.
    `poon wallet follow` changes the follow list through the node when it
    answers (the series' rule is removed, then the wallet's pools are
    added and applied), and otherwise writes under the same lock.
- **Why:**
  - RED-028: two lost requests pinned an asker to one request a window
    for 30 windows.
  - RED-029: claiming just under the honest size defeated D132's
    tie-break.
  - RED-030: these commands could write `node.json` behind a running
    node.
- **Tier:** Implementation (node policy and the CLI). No consensus
  change: no rule of validity or selection, and no byte form, changes.
  No limit is added: `partsMoving` only ranks, and the pace only spaces
  requests.
- **Tests:**
  - `TestLearnedPaceRisesUnlessShown`;
  - `TestReqWindowLearnsThePace`, `TestSlowSenderIsReachedOverManyChases`
    and `TestChaseBelowSenderBudgetIsReached`, all still passing;
  - `TestTricklerJustUnderCannotHoldTheReserve`;
  - `TestPolicyWritesTakeTheLock`.

### D137. Black's B5: a slow fetch waiting for disk gets its turn

- **Decision:**
  - A slow chase (`progress.partsSlow`) that has waited `partsTurn` (two
    of its sender's first backoff steps) for room on the parts' disk has
    its turn in `reclaimParts`. It ranks as moving against a moving file,
    and above a slow file unless that file's last chase took in more than
    its own last chase did (`progress.partsLast`). A chase whose only
    parts request was lost (it took in nothing yet) has its turn against
    any slow file.
  - With its turn it asks for parts. If it takes in `partsMoving` (1 MiB)
    it is moving and keeps the room against slow files. If it is slow
    again, the next slow chase's turn may take the room back. So two slow
    fetches take turns, and between them the one that takes in more each
    turn keeps the room.
  - A parts request that timed out after `partsMoving` had arrived no
    longer makes the chase slow. The bytes came, so an honest link too
    slow for a whole 64 MiB parts reply within `RequestTimeout` (under
    about 2 MB/s) is moving (Black's third shape).
  - `partial.timedOut` is gone. `progress.partsWait` is set when a chase
    first waits for room, and cleared once it asks.
- **Why:** Black's Round 11 review (B5, reproduced): a waiting chase
  cannot ask for parts, so a slow flag set by one lost request never
  cleared. A slow trickler with less still to come then held the reserve
  for good, and the heavier ledger's large entry was never fetched
  (D115). Black's appendix test, `TestBlackSlowHonestCannotReclaimFromTrickler`,
  failed on the merged code before this change (the honest sender was
  asked for 1 part and the trickler for 22) and passes now.
- **What is left:** the turns compare what each fetch took in per chase.
  A trickler can take the room from an honest fetch slower than 1 MiB a
  chase only by sending as much each chase as the honest sender does,
  and a fresh sender gets one turn before it has a measure. Each turn
  costs it real bandwidth and a wait of two backoff steps. No case is
  left in which a fetch waits for good. For Red in Part B: an honest
  sender under about 35 KB/s against a trickler, and a stream of fresh
  senders.
- **Tier:** Implementation (node policy). It changes only which kept
  parts file gives way at the disk reserve. No rule of validity or
  selection, no byte form and no limit changes. Tests (P0):
  `TestBlackSlowHonestCannotReclaimFromTrickler`, `TestPartsRankTurns`,
  `TestTricklerCannotHoldTheReserve` and
  `TestTricklerJustUnderCannotHoldTheReserve`.

### D138. Round 12 adoptions: ORANGE-021, GREEN-036

- **Decision:**
  - ORANGE-021 as written: on restart, `node.load` decodes the store
    1,024 records at a time, and `Engine.WarmStored` checks their
    witnesses' signatures on every core before the window is replayed
    in order. It is used only for the node's own store. The address and
    every other check still run during the replay, so a tampered store
    is refused as before.
  - GREEN-036 as written: when `-root`, `-policy` or `-dir` chose the
    policy, `poon doctor` adds `-dir DIR` to every `fix_args`, so a fix
    changes the policy that was checked. A schedule change to
    `layer_floor` or `layer_rate` restarts no job, since the grinder
    reads both at each search. Only `device` and `threads` restart jobs
    (this refines D135).
- **Why:** Measured or found in Round 11 Part B and cleared by Black.
  ORANGE-021: restart with 20,000 entries went from 1.7–2.2 s to
  0.86–0.95 s on 4 cores.
- **Tier:** Implementation (the node's start-up, `poon doctor` and the
  grinder).

### D139. Round 12 fixes: RED-031 to RED-034, GUI-018 (BLUE-013)

- **Decision:**
  - **The disk reserve is shared by paid cuts, not by ranks.** This
    replaces the reclaim order of D131, D132, D136 and D137
    (`reclaimParts`, `partsRank`, `partsSlow`, `partsTurn`,
    `partsMoving` and ORANGE-022's `finishesFirst` are gone).
    - A chase that finds no room for parts asks anyway if another kept
      parts file may give way (`mayTake`). Room is then taken only for
      bytes that have arrived: each part that comes in cuts that many
      bytes off the end of another kept file (`takeRoom`,
      `partial.cut`). The cut file asks for them again on its next
      chase. A part that arrives with no file to cut is dropped and
      asked for again later.
    - Which file gives way (`takeFrom`): first one whose sender has
      left; then one whose last chase took in nothing or that has not
      been chased for two backoff steps (`partsStale`); then one that
      would finish later than the waiting fetch. "Finish" is bytes still
      to come over a rate in bytes a second: the file's from its last
      chase (`progress.partsRate`, measured at each save), the waiting
      fetch's from what it is receiving now. Between equal times, the
      file nearer its end keeps the room.
  - **RED-034.** Drops while a learned pace is probing show the budget
    only when at least seven eighths of what was sent at the first drops
    (`reqWindow.peak`) was sent again. With less, the probe was holding
    the asker low: the probe halves, not below where it began
    (`reqWindow.start`), and goes on rising.
  - **GUI-018.** `POST /v1/follow` takes `replace`, which puts the given
    pools and mints in place of the series' rule in one change under
    `policyMu` (`nodepolicy.ReplaceFollow`). `poon wallet follow` sends one
    such request; with no node it uses the same function under the lock.
- **Why:** Red's Round 12 findings showed that each rank of D137 had a
  shape an attacker could hold: a trickler that takes 1 MiB a chase and
  claims just under the honest size (RED-031), a stream of fresh senders
  each ranked as moving (RED-032), a trickler one part faster a chase
  than a slow honest link (RED-033). ORANGE-022 showed two honest slow
  fetches throwing each other's files away. With paid cuts a sender
  takes only as much room as it delivers, and keeps it only by
  delivering faster than the fetch it holds back would finish. A claimed
  size never decides. The fetch that would finish first keeps the room,
  as ORANGE-022 asked, and the others resume where they were cut.
- **What is left:** a sender that delivers as fast as the honest fetch
  can hold it back; that is a bandwidth contest, which costs the
  attacker the honest sender's bandwidth for as long as it lasts. A
  short burst takes only the bytes it sends. Two outages at the same low
  load still hold the pace at about three quarters of that load, as
  D133 says of a real budget. No case is left in which a fetch waits for
  good, and nothing is refused for its size (D115). For Black in Part D:
  the takeRoom redesign replaces B4's and B5's ranks.
- **Tier:** Implementation (node policy). It changes only which kept
  parts file gives way at the disk reserve, the learned pace and how
  the follow list is edited. No rule of validity or selection, no byte
  form and no limit changes. Tests (P0): `TestTakeFrom`,
  `TestMovingTricklerJustUnderCannotHoldTheReserve`,
  `TestSecondOutageWhileProbingKeepsProbing`, `TestReplaceFollow`, the
  replace case in `pkg/rpc`'s view test, and the existing B4, B5,
  ORANGE-022, trickler and slow-sender tests.

### D140. Black's B6: the disk reserve goes by rates over whole chases

- **Decision:** BLUE-013's paid cuts (D139) stay: room is taken only for
  bytes that arrive, cut from the end of another file, so a cut file
  resumes rather than starting over. What decides a cut changes, as
  Black's Round 12 review set out:
  - **Rates, not times to finish.** A waiting fetch may cut a file whose
    sender delivers at least `partsMargin` (1.5) times more slowly than
    it does. Within that margin, the file with more still to come gives
    way. So a claim, and how much is still to come, never decide against
    a much faster sender. Departed, idle and stale files give way first,
    as in D139.
  - **Whole chases, never bursts.** A rate is the bytes of parts
    received, kept or not, over the time the requests took, lost ones
    included. It counts, is saved and decides a cut only once a request
    was lost, a full parts reply (64 MiB, or the rest of the entry)
    arrived, or the chase's slice ended. Until then a waiting fetch with
    no measure keeps asking for the part at its offset and throws it
    away. A waiting fetch whose measure is older than `partsStale` asks
    again to measure afresh, so a slow flag from one lost request never
    lasts (B5).
  - **One byte of room is not room.** A chase asks without a measure
    that could take room only when a whole part fits.
  - The measure is kept on the progress by `fetchParts` itself.
    `partial.tried`, `seen` and `dur` and `finishIn` are gone.
  - Black's appendix test is added as
    `TestBlackColludingTricklersHoldTheReserve`. Only its teardown
    changed: the raw senders now stop before their connections close, so
    the test no longer fails while it closes down.
- **Why:** Black's B6, reproduced: two colluding senders at about
  4 KB/s each claimed a little more than they held and cut each other in
  bursts. Each burst's instant rate "finished first", so no file ever
  completed, and an honest fetch was locked out. That broke D115.
- **What is left:** a holder keeps the room against an honest fetch
  only by delivering at least two thirds as fast, for as long as it
  holds it. That is the bandwidth contest D139 names. A fresh fetch
  spends up to one parts reply, or one slice, of the sender's bandwidth
  measuring before it can cut. For Red in Part B: three or more
  colluders, and a fresh sender at every chase.
- **Tier:** Implementation (node policy). It changes only which kept
  parts file gives way at the disk reserve. No rule of validity or
  selection, no byte form and no limit changes. Tests (P0):
  `TestBlackColludingTricklersHoldTheReserve`,
  `TestBlackSlowHonestCannotReclaimFromTrickler`,
  `TestTwoSlowFetchesBothFinish`, `TestTricklerCannotHoldTheReserve`,
  `TestTricklerJustUnderCannotHoldTheReserve`,
  `TestMovingTricklerJustUnderCannotHoldTheReserve` and `TestTakeFrom`.

### D141. Round 13 adoptions: GREEN-037; ORANGE-022 superseded

- **Decision:**
  - GREEN-037 as written: `/v1/status` reports `policy_changed` when
    `node.json` differs from the policy the node runs, ignoring the
    grind section (it applies live; `nodepolicy.Policy.SameApplied`).
    `poon doctor` warns with the fix `poon reload`.
  - ORANGE-022 is superseded, as Black ruled. Its finding (two slow
    fetches taking turns deleting each other's files) is closed by
    D139's cuts by bytes and D140's margin. Its test,
    `TestTwoSlowFetchesBothFinish`, is kept, and it runs in CI's long
    step.
- **Why:** Found in Round 12 Part B and cleared by Black.
- **Tier:** Implementation (status, `poon doctor` and node policy).

### D142. Round 13 fixes: RED-035, RED-036, RED-037; ORANGE-023 (BLUE-014)

- **Decision:**
  - **RED-035, with ORANGE-023 as written.** A probe at the disk
    reserve (D140) throws away the whole reply it is in, not one
    chunk. Each parts request checks every part against the offset it
    expects next (`want`), which moves with every part received, kept
    or not, so the chunks after one thrown away are never taken for
    parts out of order and an honest sender is never flagged false.
  - **RED-036.** Drops count toward a held pace only if the sender
    answered something sent in the window before the drops began (more
    requests in the window than misses in a row). A sender over its
    budget has served the budget first; one that answered nothing in the
    window is out. Such drops never hold, lower or confirm a known pace:
    a probe steps back and goes on rising.
  - **RED-037.** A waiting chase whose measured chase wrote nothing asks
    again only once its measure lapses: `partsStale` at first, doubled
    for each such chase in a row (`progress.partsMiss`), up to eight
    times (`measureLasts`). A chase that writes resets it.
- **Why:** Red's Round 13 findings and Orange's ORANGE-023. RED-035 was
  high: at the reserve every honest sender of a large entry whose reply
  held more than one chunk was flagged false and in a few chases blocked
  for a day, so the heavier ledger's large entry could not be fetched
  (D115). Not taken from RED-036: a hold only above `RequestPace/4`,
  since a sender whose budget is below that would then be overshot every
  few windows and time this node out (D133). Not taken from RED-037: a
  record of a cut file's old offset. A cut file already resumes where it
  was cut, and the bytes cut are gone.
- **What is left:** a sender that answers one request in a window and
  then loses two still looks like a budget of about that load, as D133
  says of a real budget. A waiting sender that has sped up waits up to
  eight times `partsStale` (32 minutes at the defaults) to show it,
  unless the holder slows, stalls or leaves. A fast fresh sender still
  cuts a slow file at its own rate: the bandwidth contest D140 names. No
  case is left in which a fetch waits for good, and nothing is refused
  for its size.
- **Tier:** Implementation (node policy). It changes only how parts are
  checked while probing, the learned pace and when a waiting chase asks.
  No rule of validity or selection, no byte form and no limit changes.
  Tests (P0): `TestProbeNeverFlagsAMultiChunkSender` (fails on 97456c1),
  `TestProbeKeepsAnHonestSender` (ORANGE-023), `TestOutageAtLowLoadNeverHolds`,
  `TestMeasureLastsLongerAfterMisses`, and the B5, B6, ORANGE-022,
  trickler and slow-sender tests.

### D143. Round 14: GREEN-038 adopted; three commands for parity; notes on D140

- **Decision:**
  - **GREEN-038 as written.** `poon follow -series S ... -replace`
    follows exactly the given pools and mints in place of the series'
    rule, in one change, through the node or under the lock offline,
    as the GUI's `POST /v1/follow` with `replace` does (GUI-018, D139).
    `TestEveryClientCallHasACommand` fails when an `rpc.Client` method
    has no `poon` command and is not listed with a reason.
  - **Its three proposals, built.** `poon submit entry` and
    `poon submit layer` hand the node an entry or a layer made elsewhere,
    in the hex its API prints. Each is decoded before the node is asked
    and then checked as one from a peer is: the command adds no rule and
    skips none. `poon grind jobs ID` prints one job, as the GUI's job view
    reads it. `submit` is a write command, refused under a view-only
    token. Three calls remain listed in `noCommandYet`, each with its
    reason.
  - **The accepted residual of D140, stated in `docs/modules/p2p.md`.**
    A holder that delivers at two thirds of the honest rate is inside
    the 1.5 margin. It keeps the room only by sending at that rate for
    as long as it holds it. That is a bandwidth contest it pays for, not
    a hold. The honest node pays for probing: at most one parts reply
    (64 MiB) or one slice per measure, once per lapse of that measure.
  - **Black's note on Round 13.** `RequestTimeout` (30 seconds) stays
    below `ChaseSlice` (2 minutes), so one lost request never outlasts
    the slice that its chase's measure is taken in. The rule is stated
    on both fields and checked by `TestRequestTimeoutBelowChaseSlice`.
    It must hold if either one ever becomes a setting.
- **Why:** the owner's hard rule is that the headless node and the GUI never
  diverge. Green's Round 13 sweep found the GUI-only calls, and Black
  cleared GREEN-038 and asked for the timeout note.
- **Tier:** Implementation (the command line and docs). No rule of
  validity or selection, no byte form and no limit changes. Tests:
  `TestSubmitEntryAndLayer` (an entry and a layer from one node selected
  on another through `poon submit`), `TestGrindCommands` (`grind jobs
  ID`), the view-only scope test, `TestFollowReplace` and
  `TestEveryClientCallHasACommand`.

### D144. Round 14 fix: RED-038 (BLUE-015)

- **Decision:**
  - `poon submit entry|layer` takes the hex as its one argument, as
    before, or from a file (`-f FILE`) or standard input (`-`, or
    `-f -`), whole and trimmed (`submitHex`).
  - The RPC's `MaxBody` (8 MiB) no longer bounds `POST /v1/entry` with
    the full token. Every other request, and every request with the view
    token, is bounded as before; the view token is refused before the
    body is read.
- **Why:** Red's Round 14 finding. Linux limits one argument to 128 KiB,
  so an entry over 64 KiB could not be submitted with `poon`, while the
  GUI could. Testing a large body through the real RPC, as the
  coordinator asked, showed a second bound: `MaxBody` refused any entry
  over about 4 MiB from both `poon submit` and the GUI. The node takes an
  entry of any size from a peer, in parts (D117), so its owner must be
  able to hand it one too (the owner's headless-and-GUI rule; D115's spirit:
  no size cap on what the node can take). Consistent with GREEN-039's
  `-bytes`, whose output is what `poon submit` reads.
- **What is left:** the node decodes a submitted entry whole in memory,
  as it does one from a peer (D117), and only the full token can send
  one. Not run with a valid entry over 64 KiB: the tests use the real
  path with built entries through a file and standard input, 300 KB of
  hex on standard input, and an entry body over `MaxBody` through the
  real RPC.
- **Tier:** Implementation (the CLI and the local RPC). No rule of
  validity or selection, no byte form and no consensus change. Tests:
  `TestSubmitEntryAndLayer` (file, standard input, 300 KB, `-f` with an
  argument), `TestSubmitEntryBodySize` (full token over `MaxBody`
  decoded; view token 403; a layer over `MaxBody` refused; no token 401).

### D145. Round 15: wallet saves never undo another change; new passphrases confirmed; GREEN-039 adopted

- **Decision:**
  - **GUI-019.** `wallet.Save` is a compare-and-write under a short
    lock. It locks `wallet.json.lock` beside the file (flock on Unix,
    LockFileEx on Windows, and no lock elsewhere), reads the file again,
    and writes only if the bytes are those `Open` read or the last
    `Save` wrote. Otherwise it writes nothing and returns `ErrChanged`,
    which tells the user to run the command again. A new wallet whose
    file appeared meanwhile gets `ErrExists`. So a `poon wallet` command
    left waiting at its prompt can no longer undo another command's
    change, a new passphrase included. Refusing was chosen over merging:
    the wallet file has no merge rule, and a merge that guessed could
    bring back the old sealed seed.
  - **GUI-020.** `poon wallet create` and `poon wallet passwd` ask for a
    new passphrase twice when it is typed through `Stdio.Secret` (a
    hidden terminal, or the GUI's masked field), and change nothing if
    the two differ. A passphrase piped on standard input, or given by an
    environment variable or a file, is read once, so scripts work as
    before.
  - **GREEN-039 as written,** merged with BLUE-015 (D144). `build` and
    `work` take `-bytes`, which keeps the hex that `poon submit` reads. A
    missing parent is named in the error, with what to do. `grind jobs
    ID` reads its flags after the id.
  - **Black's Round 14 note on memory.** `POST /v1/entry` decodes the hex
    straight from the body into bytes (`hexBytes`), so a large entry is
    no longer also held as a string twice its size. The JSON is
    unchanged.
  - **Not taken: Black's optional note that a waiting file's staleness
    should follow `measureLasts`.** A file whose chase writes nothing
    would then keep its measure up to eight times longer against a fetch
    that pays for every byte. Black and ORANGE-024 showed the current
    rule is a delay paid for in bytes, never a hold. Lengthening it would
    favour the file that is not moving, so the two clocks stay apart.
- **Why:** GUI-019 (medium) and GUI-020 (low) came from GUI/Red, PR #63,
  routed by GUI/Blue. GREEN-039 and the memory note came from Round 14,
  and Black cleared both.
- **Tier:** Implementation (the wallet file, the CLI and the local RPC).
  No rule of validity or selection, no byte form and no limit changes.
  Tests: `TestSaveNeverUndoesAnotherChange` and
  `TestConcurrentSavesOneWins` (pkg/wallet), `TestNewPassphraseIsConfirmed`
  (pkg/cli), and the hex cases in `TestSubmitEntryBodySize` (pkg/rpc).

### D146. Round 15 fix: RED-039 (BLUE-016)

- **Decision:**
  - `Wallet.Hold` takes the lock beside the wallet file until it is
    released and reads the file again, keeping the open seed. While a
    wallet is held, its `Save` does not take the lock again. A file that
    is no longer this seed's (its first key differs) or that changed its
    format or key algorithm is `ErrChanged`.
  - `poon wallet pay`, `claim`, `submit` and `resend` hold the wallet,
    after the passphrase prompt, from before they act on the node until
    after they save. Other commands' saves wait for the release; one that
    read the file before the hold is refused (D145), having sent nothing.
  - If the save after a send still fails, the command prints the record
    and says the payment or claim was sent and must not be sent again,
    in place of `ErrChanged`'s "run the command again".
- **Why:** Red's Round 15 finding. D145's compare-and-write refused the
  save of a payment that was already on the node when another command
  (the GUI, a second terminal) had saved in between. The record and the
  change address were lost, and the message said to run the command
  again, which paid a second time.
- **Not taken:** a merge of the new records into the changed file after
  the fact. With the hold there is nothing to merge, and a merge would
  have to decide between two commands that took the same key for
  different uses. A refusal to pay a request already paid was not taken
  either: the hold removes the cause, and with a record lost it would
  not fire.
- **What is left:** the lock is held while the node answers, so another
  command's save waits that long (seconds at most; never at a prompt).
  `lock_other.go` (systems with neither flock nor LockFileEx) has no
  lock, as before.
- **Tier:** Implementation (the wallet and the CLI). No consensus change.
  Tests: `TestPaymentHoldsTheWallet`, `TestSaveSentSaysDoNotRepeat`.

### D147. Round 16: the entry body's buffer grows; submit sends the hex as read; Windows locks node.json; waiting wallet commands keep other changes

- **Decision:**
  - **GREEN-040 as written.** `poon submit` reads a `-bytes` reply as it
    was printed (`entry`; `layer` or `layer.layer`), and bare hex as
    before. A missing wallet says how to make one.
  - **ORANGE-025, with the size hint changed.** `POST /v1/entry` reads
    the body once into one buffer and decodes it there (`readEntryBody`,
    with the same JSON rules as `decodeBody`). The buffer starts with
    room for the stated `Content-Length` up to 64 MiB (`entryHint`). It
    doubles as bytes arrive, and never grows past the stated length.
    ORANGE-025 reserved up to 1 GiB from the stated length. Blue asked
    for growth toward it and Black for a 64 MiB ceiling, and this does
    both. A false length now sets aside at most 64 MiB, or twice what was
    sent. An honest large entry costs a copy or two on the way in. There
    is still no bound on the size read.
  - **GUI ORANGE-012, taken into Source.** `poon submit entry` checks that
    the entry decodes, lets the decoded form go, and sends the hex as it
    was read (`rpc.Client.SubmitEntryHex`). It no longer encodes the
    entry again. The node gets the same JSON. GUI/Orange measured a 128
    MiB entry: 12 s became 5 to 7 s, and the client's peak heap went from
    1 GB to 625 MB.
  - **GUI-017's Windows residual.** `nodepolicy.Lock` takes a
    LockFileEx lock on Windows. It is refused at once when the lock is
    held, as on Unix, so an offline `node.json` edit is never written
    behind a running node there either. It is built and vetted for
    Windows. CI builds Windows but runs no tests there.
  - **Key-only wallet commands hold the wallet after their prompts.**
    This was the coordinator's question: retry once on `ErrChanged`.
    `passwd`, `address`, `watch`, `request`, `receive`, `status` and
    `policy` call `Wallet.Hold` (D146) just before they change the
    wallet, so the file is read again under the lock. A change saved
    while they waited at a prompt is kept, and nothing needs to be run
    again. A retry would have redone the command's work on a fresh read.
    Hold gives the same result with no second pass, and it is the path
    payments already use.
  - **Black's Round 15 review is merged** (7 clear, 0 blocked).
- **What is left:** GUI/Red measured the node's peak at about 1.3 GB on a
  128 MiB entry, before this round. The body (twice the entry, as hex),
  its decoded bytes and the decoded entry are each still held once.
  Orange can measure what remains after D147.
- **Why:** the Round 16 queue: BLUE-016, GREEN-040, ORANGE-025 with its
  open hint question, GUI/Orange's ORANGE-012 and GUI/Red's Windows
  residual (PR #67).
- **Tier:** Implementation (the wallet file, the CLI, the local RPC and
  the data-directory lock). No rule of validity or selection, no byte
  form and no limit changes. Tests: `TestReadSized` (pkg/rpc),
  `TestWaitingCommandKeepsAnotherChange` (pkg/cli, fails without the
  hold), `TestSubmitFromReply`, `TestEntryBodyReadOnce`, and the
  existing submit, wallet and lock tests.

### D148. Round 16 fixes: RED-040, RED-041, RED-042 (BLUE-017)

- **Decision:**
  - **RED-041.** One durable writer, `fsutil.WriteFile`: a temporary
    file of its own, the mode, `Sync`, `Close`, `Rename`, then the
    directory synced (skipped where it cannot be, as on Windows). The
    wallet, the peer book, the tracker, the policy manager and
    `nodepolicy.Save` (whose own code it was, D114) all use it.
  - **RED-040.** `rpc.Client.SubmitEntryHex` sets the body's
    `Content-Length`, so the node sizes its buffer by it (ORANGE-025,
    D147). ORANGE-026's change to `readSized` is on the node's side and
    independent of this.
  - **RED-042.**
    - `status` and `receive` ask the node without the wallet held.
      `status` holds it only to save the legs whose state changed, each
      only where the file still has the state it read, so a change made
      meanwhile (a resend) stands. `receive` holds it only to note what
      `-tid` names.
    - The lock is tried first without waiting. A command that must wait
      says so on its error output (`Wallet.OnBusy`, `holdWallet`), then
      waits.
- **Why:** Red's Round 16 findings. RED-041: the wallet file is the one
  record of sent payments (D146), and without syncs a crash could empty
  it after `Save` had returned. RED-040: a chunked body made the node's
  buffer double past the entry's need (748 against 492 MiB for a 100 MiB
  entry, Red's measure). RED-042: a read-only `status` waited silently
  behind a command waiting for the node.
- **Not taken:** a time limit on the wait (RED-042's second point). The
  holder is sending a payment and saving its record, and each of its
  node requests is bounded by the client's timeout. Giving up would
  leave the waiter's change unsaved, so the waiter says why it waits and
  goes on waiting. The send-then-save commands (`pay`, `claim`, `submit`,
  `resend`) still hold across their node calls. Their select-then-spend
  order needs it (D146).
- **What is left:** a `status` that has a leg to update still waits for
  a holder to save it, and says so. Not tested: a real crash or power
  loss, and Windows (built and vetted only).
- **Tier:** Implementation (storage, the wallet, the CLI and the local
  RPC client). No consensus change and no limit. Tests: `TestWriteFile`,
  `TestSubmitEntryHexSendsItsLength` (fails on b502960),
  `TestHoldSaysWhenBusy`, `TestHeldWalletWaitersSayWhy`.

### D149. Round 17: node policy export and import; GUI-022 fixed; GREEN-041 and ORANGE-026 adopted

- **Decision:**
  - **Bundles.** One JSON file, a bundle (`nodepolicy.Bundle`, kind
    `poon-node-policies`, format 1), carries node policies between nodes.
    Its scope is a series (one series, how it is followed, its issuer),
    a policy (one node policy) or a node (every saved node policy, each
    by name, with the current one marked). A `settings` member is
    reserved for the node's settings, which a later format adds. The
    owner asked for this on 2026-11-02, for sharing, several machines and
    backups.
  - **Export** (`poon policy export`) leaves out the machine-local
    settings (`nodepolicy.MachineLocal`: `rpc`, `no_sync`, `p2p.listen`,
    `p2p.advertise`, the grind device and threads) unless `-full`, and
    always the unused `fast_catch_up` and `depth_limit`. No secret is in
    a bundle, since none is in node.json.
  - **Import** (`poon policy import FILE`) prints a plan and changes
    nothing without `-apply`. FILE `-` reads standard input, so the GUI
    can hand over a file picked in the browser. The default merge only adds: new series,
    follows merged as `AddFollow` does, accepted issuers, peers,
    registries and grind jobs as sets, and every single setting the
    node leaves unset. Where both set a value and they differ, the node
    keeps its own and the plan lists the conflict. `-prefer-file` takes
    the file's, `-replace` takes the file's node policy whole, and
    `-full` takes machine-local settings too. A series bundle touches
    only series, follows and accepted issuers. A node bundle goes into
    each saved node policy by name, creating the missing ones, and is
    refused before any change if one of those names is archived. The
    result must validate, or nothing is written.
  - **Reading** refuses unknown fields rather than dropping them, a
    newer format, more than 16 MiB or 256 node policies, an invalid
    node policy or series, and bad or repeated names. A plain node.json
    imports as a bundle of one.
  - **A running node** takes an import through `POST /v1/policy/import`
    under the lock its follow edits use, and reloads. It never takes an
    `rpc` section, even with `-full`. Where the interface listens and
    who may reach it changes only in node.json with the node stopped,
    so a token holder cannot open the interface to the network. With no
    node running, the CLI edits node.json under the data directory's
    lock.
  - **GUI-022 (GUI/Red, medium).** `Wallet.Hold` no longer adopts a
    file whose seal changed since the command was unlocked: it returns
    `ErrPassphraseChanged` and the command does nothing. A passphrase
    rotation then revokes commands already waiting at a prompt, and a
    stale `passwd` never re-seals over the owner's change, as under
    D145. Other changes saved meanwhile are still taken in (D146).
  - **A feature list, docs/FEATURES.md (owner, 2026-11-02).** One plain
    file of what the project offers, one feature per row, with its
    command, its package and its decision. It has a Source part, which
    Source/Grey updates each Part A, and a GUI part, which GUI/Grey
    updates. It feeds the later docs site. Each feature stays in its own
    package behind a small API, with thin CLI and RPC layers over it, so
    it can be extended. Orange may challenge that for one piece where
    measurements show it really hurts performance, in a Part B proposal
    (AGENTS.md, Orange proposals; the owner, 2026-11-02).
  - **Merged with this round:** BLUE-017 (D148), GREEN-041 (help lists
    only the flags a command takes), ORANGE-026 (the entry body's buffer
    ends at its stated size) and Black's Round 16 review (10 clear, 0
    blocked).
- **Why:** the owner's feature request, and the Round 16 queue.
- **Consensus:** none. A bundle holds only node policy and is checked as
  node.json is. No import can add a depth limit (node.json has none) or
  make a heavier ledger unacceptable. Black reviews this in Part D.
- **What is left:** the GUI form (GUI Part A, after this merges); the
  settings export, when the owner asks; signing a bundle, so that a
  shared file can be checked against its publisher (not done: there is
  no key to sign with yet, and the plan already shows every series,
  peer and registry a file adds).
- **Tier:** Implementation (node policy, the wallet, the CLI and the
  local RPC). Tests: `TestExportStripsMachineLocal`, `TestBundleRoundTrip`,
  `TestReadBundleRefuses`, `TestMergeAddsAndKeepsLocal`,
  `TestMergeReplace`, `TestMergeSeriesOnly`,
  `TestMergeWitnessConflictAndRefused`,
  `TestMergeRefusesWhatWouldNotValidate` (pkg/nodepolicy);
  `TestPolicyExportImport`, `TestPolicyExportAllImportsEachByName`,
  `TestPolicyImportIntoRunningNode`, `TestPolicyImportKeepsRunningRPC`
  (pkg/cli); `TestHoldRefusesAStaleSeal` (pkg/wallet, GUI-022).

### D150. Round 17 fixes: RED-043, RED-044, RED-045 (BLUE-018)

- **Decision:**
  - **RED-043. An import takes what to follow, and node settings only
    when asked.**
    - `nodepolicy.Merge` takes from a file, by default, only `Followed`:
      series, follows and accepted issuers.
    - Every other setting is a node setting. That covers peers,
      registries, grind jobs, tracking, the p2p switches and limits, `k`
      and `issuers.any`. The plan lists them in `skipped_settings` and
      leaves them alone, whether merging or replacing.
    - `MergeOptions.Settings` (`poon policy import -settings`, the
      endpoint's `settings`, implied by `full`) takes them. The plan's
      `defences` then names each changed line that touches `Defences`,
      and the CLI prints those first.
    - A registry that is a local file comes in only with `full`.
    - This is an allow-list, so a setting added to node.json later stays
      out of a default import unless it is added to `Followed`.
    - The node's registry fetch refuses, after name resolution and on
      redirects, an address that is not public unless
      `allow_local_peers`, as a book candidate's dial does (D96). Through
      an environment proxy, a literal address is checked.
    - Export is unchanged.
  - **RED-044.** The file's follow entries are merged in one pass
    (`addFollows`) against the series built once. The result is the same
    as `AddFollow` one by one.
  - **RED-045.**
    - `poon policy import` plans every node policy first and applies only
      if all plans succeeded. A later failure names what was saved.
    - A full-token `POST /v1/policy/import` takes up to `MaxImportBody`,
      so any bundle the CLI reads fits.
    - New node policy names may not be Windows device names or end in
      `.` (`checkNewName`). Existing ones still load.
- **Why:** Red's Round 17 findings on D149. A shared file could turn off
  peer-steering protection (D96) or punishment, make the node fetch an
  internal address on every start, or start grind jobs. The only guard
  was a person reading a long plan in which those lines looked like any
  other. Taking only what to follow by default keeps the feature's main
  use (sharing what to follow, backups with `-full`) and makes every
  other change something the operator asks for.
- **Consensus:** none. Only node policy changes. No limit is added, and
  no import can make a heavier ledger unacceptable. Fewer settings come
  in from a file by default than before.
- **Tier:** Implementation (node policy, the CLI, the local RPC and the
  registry fetch). Tests are listed in BLUE-018.

### D151. Round 18: GUI-022 closed for every command; imports tied to the previewed file; GREEN-042 adopted

- **Decision:**
  - **GUI-022, the rest (GUI/Red, PR #86).** `Wallet.Unlock` reads the
    file again before it checks the passphrase. If the seal changed
    since `Open` read it, Unlock returns `ErrPassphraseChanged`, and the
    old passphrase opens nothing. This covers the commands that never
    hold the wallet: `wallet seed` and `wallet cosign`. A stale "Show
    seed" no longer prints the seed after a rotation. `Hold` keeps its
    own check (D149) for a rotation made between the unlock and the
    hold.
  - **The previewed file (GUI-023's Source half).** `ReadBundle` sets
    the file's SHA-256 as `Bundle.Digest`. `poon policy import` prints
    it, and with `-json` gives it as `digest` on every row. The new flag
    `-if-digest D` refuses, before any change, a file whose digest is
    not D. The GUI passes the digest it previewed with Apply, and the
    terminal can do the same. The GUI half, Apply sending the previewed
    text, is GUI/Blue's.
  - **Black's extreme-settings test is adopted** as
    `pkg/p2p/settings_extremes_test.go` (Black, Round 17 appendix). It
    sets `k`, `ties`, `max_pending`, `seen_size` and the four reply
    limits to their smallest, then their largest, values. In both cases
    a node still reaches a heavier ledger.
  - **Merged with this round:**
    - BLUE-018 (D150: RED-043 to RED-045), with Red's findings (PR #83).
    - GREEN-042 (grind `-series` help, plans that show values).
    - ORANGE-027 (the modular seams measured; no exception needed).
    - Black's Round 17 review (9 clear, 0 blocked).
  - **FEATURES.md:** imports gain `-settings`, `-if-digest` and `-`.
    `holdings` and `payment` are listed. The wallet row lists `seed`
    and `cosign`.
- **Why:** the Round 18 queue.
- **Consensus:** none. This round touches the wallet, the CLI and a
  test.
- **What is left:** the GUI form's half of GUI-023 (GUI/Blue). Two
  points from GREEN-020 are still open: errors name `until_from` where
  `-until-from` was typed, and no command renews a lease.
- **Tier:** Implementation. Tests: `TestUnlockRefusesAStaleSeal`
  (pkg/wallet; `TestSaveNeverUndoesAnotherChange` now expects the
  refusal at unlock), `TestPolicyImportIfDigest` (pkg/cli), and the
  extreme-settings test (pkg/p2p).

### D152. Round 18 fixes: RED-046 (in part), RED-047, RED-048 (BLUE-019)

- **Decision:**
  - **RED-046. A huge whole-series follow costs what is in use.**
    - The node finds its stores by reading `pools/`.
    - Status, metrics, queries and grind targets go through
      `Engine.ListedPools`. That lists every pool of a whole series under
      `ListAll` (65,536), and of a larger one only the pools with state.
    - The p2p host builds its pool index without a list of keys first,
      with maps sized once and no per-pool section text.
    - The plan states each touched series' pool count. A whole-series
      follow of `LargeFollow` (65,536) pools or more goes in `defences`.
    - No series parameter is capped and no follow is refused.
  - **RED-047.** `-if-digest`, when given, must be 64 hex digits and
    needs `-apply`.
  - **RED-048.** `Defences` is gone. Under `Settings` every node-setting
    line is named first except `Cosmetic` (`log.format`), the same
    inversion as `Followed` (D150).
- **Why:** Red's Round 18 findings. A default import could bring in a
  series of 2^32 or more pools followed whole, and the node then paid per
  pool at every start and every status call. An empty variable turned the
  digest check off. Settings nobody had thought of went unnamed.
- **Consensus:** none. Every pool stays followed, and a pool's state is
  still made when its first item or request arrives. No limit is added.
  Nothing changes what a node accepts.
- **What is left:** the p2p host's index is still one entry per followed
  pool. The wire names a pool only by its id hash, which cannot be turned
  back into an index. A pool index carried next to the id (a protocol
  change) is put to Black. It is not built.
- **Tier:** Implementation (node start-up, engine listings, the p2p index,
  node policy import, the CLI). Tests are listed in BLUE-019.

### D153. Round 19: the weight check cannot be turned off; GREEN-043 adopted

- **Decision:**
  - **The weight check is never off (Black's B7, as node policy).**
    - The problem: `check_seconds: -1` turned off the regular check of
      priority peers' stated weight. With peers that send no notices, a
      node in a quiet pool never learned of a heavier ledger they held.
    - Under the owner's definition (2026-11-03) this is a lack of
      information, not a hard fork. The node takes the heavier ledger as
      soon as it hears of it. The change is an improvement, not a rule.
    - Now `nodepolicy.MaxCheckSeconds` is 3600. A negative value, or one
      over that, is read as one hour. `Load` notes it in `Lowered`, as it
      does for `grind.layer_rate`, so `poon doctor` shows it. `p2p.FromPolicy`
      reads it the same way.
    - `ping_seconds: -1` stays as it is. No consensus rule changes.
  - **Merged with this round:**
    - BLUE-019 (D152: RED-046 in part, RED-047, RED-048), with Red's
      findings (PR #94).
    - GREEN-043: plan notes read like the plan's lines, and help names
      `-settings` and `-if-digest`.
    - ORANGE-028: imports are linear, and Unlock's check costs nothing.
      No cap is needed.
    - Black's Round 18 review: 8 clear, and B7 cleared as an information
      gap. It also writes the owner's hard-fork definition into
      AGENTS.md.
  - **FEATURES.md:**
    - It now says a node bundle is planned whole before anything is
      saved. A failed save names what was already saved, which is weaker
      than "all or nothing" (Green's note).
    - The weight check has its own row.
- **Why:** the Round 19 queue, and Black's optional B7 improvement.
- **Not taken:** Black's B7 test as written. With `-1` the first check
  now comes after an hour, so a 60 s test cannot wait for it. Instead:
  - `TestCheckSecondsNeverOff` checks that -1 and every value over the
    most give the hour, through both `FromPolicy` and `Load`.
  - Black's `TestBlackCheckFindsLaterHeavier` shows that the check finds
    a heavier ledger a no-notices peer holds.
  - `TestBlackNoCheckCaughtByNextEntry` shows that a new entry is
    enough.
  Wire protocol v2 is not built: the owner has not decided on it.
- **Tier:** Node policy and p2p configuration. Tests are in
  `pkg/p2p/check_never_off_test.go`.

### D154. Round 19 fixes: RED-049, RED-050, RED-051 (BLUE-020)

- **Decision:**
  - **RED-049.**
    - A pool's state is kept only once an item leaves something in it.
      Reads use a fresh state that is not kept.
    - The p2p host announces a series of `engine.ListAll` (65,536) pools
      or more followed whole as one section. It indexes that series'
      pools as they come into use: with state at start, an item kept, a
      branch offered. A pushed transaction or entry finds its pool by its
      first mint serial, checked against the section's pool id.
    - The sorted pool list is built only when the index changes.
  - **RED-050.**
    - `Follow.Except` means a whole series but those pools.
      `RemoveFollow` on a whole series writes `except`, or the pools left
      when they are fewer.
    - Joining follows follows what either follows.
    - The engine follows such a rule with `FollowSeriesExcept`, and p2p
      announces it as the whole series.
    - A follow change needing more than `MaxSections` (4096, the wire's
      coverage limit) separate sections is refused when made.
  - **RED-051.** The import digest is the SHA-256 of the file's digest,
    the merge options and the plans. `-apply -if-digest` recomputes it
    from a fresh plan before any change.
- **Why:** Red's Round 19 findings, on top of D152:
  - p2p still kept and sorted every pool.
  - A refused item left a pool's state behind.
  - All but one pool of a large series made the node refuse to start.
  - The digest did not bind the options.
- **Consensus:** none.
  - A fresh pool state is decided by its series and index alone, so every
    item meets the same state as before.
  - Messages for a pool of a huge whole series that is not in use yet go
    unanswered. Under the owner's definition that is lack of information,
    not a hard fork.
  - `MaxSections` limits how a follow list is written, not what can be
    followed.
  - No series is capped.
- **With ORANGE-029 (PR #104):** it changes how a peer's weights are
  asked. This changes which pools: the indexed ones. They touch the same
  loops and compose; whichever merges second takes a small merge.
- **What is left:** a pool index on the wire, for messages other than a
  pushed transaction or entry. Black ruled it a protocol change under
  D76, which is the owner's call as a feature, so it is not built.
- **Tier:** Implementation (engine pool state, the p2p index, node policy
  follows, the CLI). Tests are listed in BLUE-020.

### D155. Round 20: settings export and import; ORANGE-029 and GREEN-044 adopted

- **Decision:**
  - **Settings export and import (the owner's feature, 2026-11-03).**
    - The ask: a way to save a node's settings and carry them to another
      machine, as node policies can be exported and imported. Nothing
      personal goes in.
    - A node's settings are everything in its node policy except what it
      follows (`nodepolicy.Followed`: series, follows, accepted issuers):
      peers, registries, limits, the p2p switches, tracking, logs, the
      grind defaults and jobs, and `issuers.any`. node.json holds no key,
      seed, passphrase or RPC token, and the wallet is a separate file,
      so none of those can be in the file.
    - `poon settings export [-full] [-out FILE]` writes a bundle of scope
      `settings` (`nodepolicy.ScopeSettings`, made by `ExportSettings`).
      It uses the same file format as a policy bundle, format 1.
      Machine-local settings (`MachineLocal`) are left out unless
      `-full`.
    - `poon settings import FILE|- [-apply] [-prefer-file] [-replace]
      [-full] [-map-path OLD=NEW]... [-if-digest D]` is `poon policy
      import` with `MergeOptions.SettingsOnly`. It reuses the same
      reading, plan, conflicts, defences-first lines, digest, apply,
      running-node path (`POST /v1/policy/import`) and view-only refusal.
      It never takes what to follow, even from a whole node.json. With
      `-replace`, the file's settings replace the node's, and what the
      node follows stays its own.
    - The two commands refuse each other's files with a hint:
      - `poon policy import` refuses a settings file.
      - `poon settings import` refuses a series file or an `-all` file.
      - `poon settings import` takes the settings part of a policy file
        or a node.json.
  - **Moving to another machine.**
    - `-map-path OLD=NEW` (repeatable, on both imports) rewrites a
      registry file path that starts with OLD, at a path boundary. Those
      files are the only local paths in node.json. It is part of
      `MergeOptions`, so the digest covers it.
    - `Plan.Fit` lists what the import brings in that may not fit this
      machine (`nodepolicy.Fit`, with `grind.ThisMachine`):
      - a grind device it lacks, or more threads than it has;
      - a registry file that is not there;
      - an RPC or p2p listen address that is none of its interfaces';
      - an advertised address that came from another machine;
      - a grind job for a series this node policy does not list.
      Only lines the import adds are listed. The preview prints them as
      "may not fit this machine". They refuse nothing. Both imports fill
      them, offline and through a running node.
  - **Merged with this round:**
    - BLUE-020 (D154: RED-049, RED-050, RED-051), with Red's findings
      (PR #103).
    - ORANGE-029: the weight check asks within the peer's request budget
      (`sweepWeights`). Black cleared it as an information gap.
    - GREEN-044: help names `grind schedule`, completion reads grind's
      usage, and doctor gives a fix for a lowered value with no command.
      Its text point is taken too: a whole follow now prints "follows
      every pool (N)".
    - Black's Round 19 review: 8 clear, 0 blocked.
- **Why:** the owner asked for it: "so it would allow them to carry it
  over to another machine". Reusing the bundle and `Merge` keeps one
  import path, so `-settings` on a policy import and a settings import
  plan the same lines the same way.
- **Consensus:** none. It writes node policy through the same `Merge` and
  `Validate` as any import. No setting can make a heavier ledger
  unacceptable, and the check that cannot be turned off (D153) stays
  clamped.
- **Not built:** settings kept outside node.json. The `settings` field of
  the bundle stays reserved for them. The GUI form comes next, from
  GUI/Grey.
- **Tier:** Node policy and the CLI. The tests are `TestExportSettings`,
  `TestMergeSettingsOnly`, `TestMapPaths` and `TestFit` in
  `pkg/nodepolicy`, and `TestSettingsExportImport` and
  `TestSettingsImportIntoRunningNode` in `pkg/cli`.

### D156. Round 20 fixes: RED-052 to RED-057 (BLUE-021)

- **Decision:**
  - **RED-052.** A plain export (settings or node policy) leaves out what
    is personal (`nodepolicy.Personal`): a registry that is a local
    file, a registry URL with a user, password, query or fragment, and a
    grind job on one payment or entry (`tx:TID` or an entry hash). `-full`
    keeps them. Peers and `tracking.peers` stay in, as a setup is made of
    them. The export prints what the file holds and left out
    (`ExportNotes`): after the "exported" line, or on stderr when the
    bundle is printed. The docs no longer say "nothing personal", and the
    `-full` help lists what it keeps.
  - **RED-053.**
    - `Validate` refuses a control character, a bidirectional override or
      bytes that are not UTF-8 in any text of a node policy (`checkText`).
      Its error quotes the value escaped.
    - The CLI prints every value from a file through `termSafe`.
    - `Fit` never opens a network or device path (`\\host\share`,
      `//host/share`, `\\?\`). It names it as not checked.
  - **RED-054.** `Plan.Empty` counts a conflict that took the file's
    value. A plan made of such conflicts alone is saved.
  - **RED-055.**
    - `-map-path` joins the rest of a path with one separator, `To`'s own.
    - A `From` written the Windows way matches in any case and with either
      separator.
    - A registry file a map rewrote is taken without `-full`.
  - **RED-056.** A series local lists but refuses that the result uses is
    named in `Plan.NowUsed` and under "read first".
  - **RED-057.** A branch offered in a pool of a large whole series that
    is not indexed no longer indexes it. The record is held in `chasing`
    for the chase alone. `sweepChasing` drops it at the next check once the
    chase queue (`Queue.Pools`) holds no group for it. A pool is indexed
    when something is kept in it.
- **Why:** Red's Round 20 findings, on D155 and D154:
  - A shared setup file carried user names, passwords and home
    addresses.
  - A file could erase the preview's warnings with escape sequences.
  - `-prefer-file` could report a change and save nothing.
  - `-map-path` glued names and needed `-full`.
  - A settings import could start using refused series unnamed.
  - A message with a stated weight added a pool to the index for good.
- **Consensus:** none.
  - Leaving a record out of the p2p index until something is kept limits
    no ledger and no follow. A pool offered again gets its record again,
    and the chase runs as before.
  - The text check refuses only text that no valid setting holds.
  - Nothing here touches which ledger a node selects.
- **Tier:** Node policy, the CLI and p2p.
  - `pkg/nodepolicy/blue021_test.go`: `TestExportLeavesOutPersonal`,
    `TestControlCharactersRefused`, `TestFitDoesNotOpenNetworkPaths`,
    `TestPreferFileConflictAloneIsAChange`, `TestMapPathJoins`,
    `TestMapPathWithoutFull`, `TestSettingsImportNamesSeriesNowUsed`.
  - `pkg/cli/blue021_test.go`: `TestImportRefusesTerminalEscapes`,
    `TestTermSafe`, `TestPreferFileAppliesALoneConflict`.
  - `pkg/p2p/blue021_test.go`: `TestStatedWeightIndexesNoPool`.

### D157. The peer book by hand, filters, and peer export and import

- **Decision:** the owner's Round 21 request.
  - **State `unlisted`** (`peers.Unlisted`): an address the book knows for a
    mint policy but has not picked. Imports land there. `Record.Label` is
    the owner's name for an address (at most 128 bytes of UTF-8, no
    control characters, `peers.CheckLabel`). Sources `hand` and `import`.
  - **By hand:** `poon peer add|remove|label|connect` (`POST /v1/peer`
    actions `add`, `remove`, `label`, `connect`). `add` puts the address in
    as a candidate for every mint policy the node covers, refusing a local
    one unless `p2p.allow_local_peers` or `-keep`. `-keep` and `remove`
    edit `p2p.peers` in node.json. With the node stopped they work on the
    files.
  - **Filters:** `poon peers -category -mint-policy -label -addr` and
    `poon tracking -blocked -timed-out`.
  - **Export and import** (`pkg/peerport`, kind `poon-peers`, format 1):
    the whole book or chosen categories (the book states, `blocked`,
    `timed-out`) with labels and blocks. An import:
    - adds every address unlisted, for the file's mint policies; sets a
      label only where the book has none;
    - takes blocks only with `-blocks`, adding or lengthening, never on an
      address the node policy lists or the node's own; ranges only with
      `-ranges`;
    - never removes, unblocks or shortens; refuses addresses blocked here,
      local ones (unless allowed) and anything past the book's limits;
    - shows a plan with a digest first, as policy import (D151, D154).
    A running node imports through `POST /v1/peers/import`.
  - **Dialling imported addresses:** when a mint policy is short of
    candidates after the archive step, the manager promotes imported
    addresses to candidates, oldest first (`Book.PromoteImported`), before
    peer lists and registries. `p2p.no_dial_imported` turns it off;
    `poon peer connect -imported` promotes them all and runs the manager.
- **Why:** The owner asked for filters, adding peers by hand, and exporting
  and importing the peer book (all or by category), with imports landing
  unlisted unless a blocked list is shared, and for a way to start
  dialling them.
- **Consensus:** none. The peer book, labels, blocks and dialling are node
  policy, local to one node. An import can only add addresses and lengthen
  blocks the user chose to take; it never blocks a listed address, so a
  node can always reach the peers its policy names. A node that blocks
  or never dials a peer lacks information, which is not a hard fork; any
  heavier ledger is still taken from any peer that offers it.
- **Tier:** Peers, p2p, RPC and the CLI.
  - `pkg/peers/unlisted_test.go`, `pkg/peerport/peerport_test.go`
    (`TestExportCategories`, `TestReadRefuses`, `TestImportRules`,
    `TestImportGuards`), `pkg/p2p/imported_test.go`
    (`TestManagerDialsImported`, `TestAddPeerByHand`),
    `pkg/cli/peersport_test.go` (`TestPeersExportImport`,
    `TestPeerActionsOffline`, `TestPeersRunning`).
  - Also adopts GREEN-045 and ORANGE-030 as merged this round.

### D158. Round 21 fixes: RED-058 to RED-062 (BLUE-022)

- **Decision:**
  - **RED-058.**
    - The peer book keeps at most `MaxUnlisted` records known only from
      an imported file: a quarter of `MaxRecords` (1024) by default. An
      import is refused past it, and the plan says so.
    - An address learned any other way takes the place of the oldest
      such record when the book or its range is full, so a file never
      blocks discovery.
    - `poon peer remove -imported` (`POST /v1/peers/forget-imported`,
      `Book.ForgetImported`) takes them all out. A record the node learned, promoted or verified
      stays, and so do blocks.
  - **RED-059.**
    - The plan's notes total the blocks and ranges, and say how much of
      IPv4 the ranges cover.
    - The trim that made 65,536 blocks take a minute is ORANGE-031's (PR
      #126), and is not repeated here.
  - **RED-060.** `peers.Range` of a host name is the name in lower case
    without the root's trailing dot, as the tracker keys it. A listed name
    in capitals meets a file's `host:` range block. The plan says a
    listed host name is protected by name only.
  - **RED-061.**
    - A new package, `plain`, is the one text check: no control, format
      (direction marks, zero-width characters) or separator character,
      and valid UTF-8.
    - `peers.CheckLabel`, `nodepolicy`'s `checkText` and the CLI's
      `termSafe` use it.
    - Table cells and keys are escaped (`termSafe`).
  - **RED-062.**
    - `peerport.ImportIf` plans and applies in one call, only when the plan
      has the given digest. `poon peers import -apply -if-digest` and the
      node's `if_digest` use it.
    - The preview says the addresses will be tried when the node is short
      of peers, and how `p2p.no_dial_imported` stops that.
    - Points 1 and 2, offline `peer add -keep -label`, are GREEN-046's (PR
      #124).
- **Why:** Red's Round 21 findings on D157:
  - One shared file could fill the peer book for good.
  - A large block list took a minute and its effect was not shown.
  - A listed name in capitals was not protected.
  - Labels could hold invisible and direction characters.
  - The peer import applied a plan other than the one checked.
- **Consensus:** none. The peer book and the tracker are node policy,
  local to one node.
  - `MaxUnlisted` limits what one file puts in the book, not what the node
    can learn or follow. Every limit of the book gives way to an address
    the node learns.
  - Nothing here touches which ledger a node selects.
- **Tier:** peers, peerport, plain, the CLI and RPC.
  - `pkg/peers/blue022_test.go`: `TestImportedAddressesGiveWay`,
    `TestRangeOfAHostName`, `TestLabelRefusesInvisibleText`.
  - `pkg/peerport/blue022_test.go`: `TestImportTakesAShareOfTheBook`,
    `TestListedHostNameInCapitalsIsProtected`,
    `TestPlanCountsRangeBlocks`,
    `TestImportIfAppliesOnlyThePreviewedPlan`.
  - `pkg/plain`: `TestTextAndSafe`.
  - `pkg/cli/blue022_test.go`: `TestPeersForgetImported`,
    `TestTableEscapesText`.

### D159. Settable peer book, tracker and discovery limits

- **Decision:** the owner's Round 22 request: the limits of the peer book and
  the tracker are node policy, each with a floor and a ceiling
  (`nodepolicy.Bounds`, `pkg/nodepolicy/limits.go`). Left out or 0, a
  setting is its default; any other value outside its range is refused by
  `Validate`, which names the setting and its range.
  - `p2p.max_book` (4096; 256 to 65536), `p2p.book_per_range` (16; 1 to
    4096 and at most `max_book`), `p2p.verified_per_range` (4; 1 to 64),
    `p2p.retry_seconds` (60; 1 to 86400), `p2p.registry_seconds` (3600; 60
    to 86400).
  - `tracking.max_addresses` (8192; 1024 to 131072),
    `tracking.flag_history_seconds` (7 days; 1 hour to 365 days),
    `tracking.log_seconds` (3600; 60 to 86400), `tracking.log_size` (256;
    16 to 4096).
  - The places for imported addresses stay a quarter of `max_book` (D158).
  - `Policy.BookLimits` gives the book's limits; the node and the CLI's
    offline import open the book with them. `TrackingConfig` carries the
    retention.
  - A book over a lowered `max_book` keeps its records and takes no new
    address until it is under the bound.
  - Also merges GREEN-046 (offline `peer add` checks before it writes;
    zero times read `-`), ORANGE-031 (tracker trim backoff, the book's
    range cache) and adds a `poon tracking` pointer to `poon peers -h`.
- **Left fixed, on purpose:** the chase queue and its pacing
  (`QueueLimit`, `ChaseSlice`, `WeightlessPages`, `RequestPace`), the
  manager's interval, and the peer file's own caps. A user setting on
  the chase could slow or starve the fetch of a heavier ledger, and no
  node policy may make a heavier ledger unacceptable (AGENTS.md). The
  weight check is already bounded by D153. The peer file caps (65536
  addresses, 16 MiB) hold any book the bounds allow.
- **Why:** The owner: "the whole point of node policy is to allow people to
  tailor their settings to their needs".
- **Consensus:** none. These bound how many peers a node knows and how long
  it remembers their offences. A smaller book or memory means the node
  has less information, which is not a hard fork; the floors keep a node
  able to find and keep peers, and nothing here touches selection,
  chasing or the weight check.
- **Tier:** Node policy.
  - `pkg/nodepolicy/limits_test.go`: `TestLimitsDefaults`,
    `TestLimitsSet`, `TestLimitsBounds`, `TestValidateRefusesOutOfBounds`.
  - `pkg/cli/limits_test.go`: `TestPeerImportUsesPolicyLimits`.

### D160. Round 22 fixes: RED-063 to RED-065 (BLUE-023)

- **Decision:**
  - **Engine memory limits are bounded (RED-063).** `seen_size` (65,536;
    1,024 to 4,194,304), `max_pending` (10,000; 16 to 1,048,576) and
    `ties` (64; 1 to 4,096) are D159 `Bound`s: listed in
    `nodepolicy.Bounds`, checked in `Validate`, so `poon doctor`, the
    settings import's "does not fit" check and the GUI form take them with
    the rest. The seen list's ring and set grow with the items it holds,
    not with the setting, so a large `seen_size` costs nothing at start.
    `seen_size` at 10^15 used to panic the node at start, and 3×10^8 took
    11 GB before one item arrived.
  - **Learned candidates give way (RED-064).** A record learned from the
    network (a peer list, a reply, a registry, an inbound connection)
    with no label that the node has never reached (`Record.Reached`, set
    by a connection that worked or a verification) gives way to a new
    address when the book or its range is full. The order is: records
    known only from an import, then learned ones whose last try failed,
    then learned ones older than `p2p.candidate_seconds` (new; one day;
    60 s to 365 days), then, for an address the owner gave (`hand`,
    `config`), any learned one; oldest first in each. A record the owner
    added, configured or labelled, and one the node reached, never gives
    way. The owner's own `poon peer add` therefore always finds a place
    unless the book is all such records.
  - **A lowered `max_book` is applied (RED-064).** `Book.Fit` trims a book
    over its limits in the same order; the node calls it on start and
    logs `peer book over its limits: policy value lowered`. `Open` does
    not, because a command run offline opens the book with the default
    limits. A book saved before D160 counts its listed records as
    reached.
  - **A refused add changes nothing (RED-065).** `Book.add` works out
    whether the book and the range are full and which record gives way,
    and deletes only when the add will succeed; when the range is full the
    record must be from that range.
  - The give-way classes are kept on heaps checked when read, so an add
    into a full book at the 65,536 ceiling costs about 3.5 µs, keeping
    ORANGE-032's speed-up (the first cut scanned the book: 7.9 ms).
  - Includes ORANGE-032 (#136), which this builds on.
- **Not done, on purpose:** a share of the book per source (Red's third
  point). The book does not record which peer sent an address, the range
  limit already bounds one sender's addresses per range, and the owner's
  add can always take a learned place. Left for a later round if Red
  shows a flood the order above does not drain.
- **Consensus:** none. The peer book is node policy and the three engine
  limits only bound memory: an entry or transaction dropped or forgotten
  can be sent again, and none of them bounds the weight, depth or length
  of a ledger a node takes. A node with a smaller book, seen list or tie
  set has less information, which is not a hard fork (AGENTS.md). `ties`
  existed and was already a cap; the new ceiling only stops a value that
  turned the cap off.
- **Tier:** Node policy.
  - `pkg/peers/blue023_test.go`: `TestRefusedAddChangesNothing`,
    `TestLearnedCandidatesGiveWay`, `TestFitLoweredBook`,
    `BenchmarkAddFullBookLearned`; `blue023_internal_test.go`:
    `TestGiveWayQueuesStayBounded`.
  - `pkg/node/blue023_test.go`: `TestEveryIntegerSettingAtItsMaximum`
    (every integer setting at its type's maximum is refused, or the node,
    its book and its tracker open without a panic).
  - `pkg/engine/blue023_test.go`: `TestSeenGrowsWithItems`.
  - `pkg/nodepolicy/limits_test.go`: the four new bounds;
    `pkg/p2p/settings_extremes_test.go` now runs Black's heavier-ledger
    check with the three engine limits at their floors and ceilings.

### D161. Rival claims, building on a chosen parent, and setting limits

- **Decision:** the owner's Round 23 request: a user can claim a mint the
  selected ledger has already claimed, and choose where the node builds.
  - `engine.BuildOn{Parent, Txs}` and `Engine.BuildEntryOn` build an entry
    on any held entry of the pool, or on the pool_id, from chosen
    transactions or the pending ones. `ledger.Pool.CheckOn` checks them
    against the state after the parent, as `AddEntry` will, and leaves
    out the ones that do not fit (one claim of a mint, no input twice, no
    output of the same entry spent), returning each with its error.
  - `Pool.ClaimEntry` and `Engine.ClaimParent` find the selected entry
    that holds a mint's claim and its parent: the place to build a rival
    claim. `Engine.PoolID` gives the pool_id.
  - `POST /v1/build` takes `parent` (an entry hash, `root` or
    `before-claim:N`) and `txs`, and replies with `parent` and `refused`.
  - `poon claim -parent HASH|root|before-claim [-max-tries N] [-work N]`
    builds the claim into an entry on that parent instead of submitting it
    as pending, and prints the command that adds weight to it. `poon build
    -parent` builds the pending transactions that fit there.
  - `poon policy limits -set NAME=VALUE` (repeatable) and `POST
    /v1/policy/limits` set the bounded settings (`Policy.SetLimits`),
    checked whole first: through the running node, which saves node.json
    under its lock and reloads, or in node.json with the node stopped.
    `Policy.Limits` is now built from `Bounds` and `limitField`, so a new
    bound is listed, checked and settable from one place.
  - Merges GREEN-047 (`poon policy limits`), ORANGE-032 (the book's kept
    counts, the tracker log re-slice; its ceiling costs are in
    nodepolicy.md), BLUE-023 (D160) and Black's Round 22 review.
- **Left out:** a grind target that names a mint's rival claim: a rival
  claim is an entry, and `poon grind start ENTRY` already grinds it, with
  `-until-from` for a goal. A pin that keeps a lighter local branch from
  pruning: `k: -1` keeps every branch.
- **Why:** The owner: "go back to an existing claim and work on making our
  own", "lets include that and anything else related that is missing".
  The GUI needs a command to set limits, since it only runs poon.
- **Consensus:** none. A rival entry is checked by `AddEntry` like any
  entry from a peer, and selection is by weight as before. Building on a
  parent other than the tip was always valid (a rival branch,
  `TestDoubleSpendResolvedByWeight`); this only lets the node build one.
  No rule, check or selection changes, and the bounds `-set` writes are
  D159's and D160's.
- **Tier:** Engine, ledger, RPC and the CLI.
  - `pkg/engine/rivalclaim_test.go`: `TestRivalClaimOnBranch` (a second
    claim refused as pending, built before the first claim, kept by every
    node, selected once heavier, the mint then the rival's),
    `TestBuildOnRefusals`.
  - `pkg/cli/rivalclaim_test.go`: `TestRivalClaimCLI`,
    `TestPolicyLimitsSet`.
  - `pkg/nodepolicy/limits_test.go`: `TestSetLimits`.

### D162. Round 23 fixes: RED-066 to RED-069 (BLUE-024)

- **Decision:**
  - **The node proves itself before a command sends the token
    (RED-066).** `rpc.Dial` and `DialView` first ask `GET /v1/hello` with
    a random nonce and send the token only if the reply holds
    HMAC-SHA256(token, `poon-rpc-hello`, the address in `rpc.addr`, the
    nonce). A process on a stale `rpc.addr`'s port knows neither token, and
    the node at another address signs that address, so neither gets the
    token. The failure wraps `ErrNotRunning`, so commands fall back as when
    no node runs. `poon doctor` names both cases. I chose the proof rather
    than Red's lock check: probing the data directory lock could make a
    node that is starting at the same moment fail to take it, and the lock
    does nothing on platforms without one.
  - **The owner's add always finds a place (RED-067).** After every class
    of D160, an address the owner gives (`hand`, `config`) takes the place
    of the oldest record from the network (no label) that the node
    reached, unless that record is a priority or backup peer now. A learned
    address still never takes a reached record's place. `p2p.New` now logs
    a configured peer the book refuses instead of dropping the error.
  - **Host names count by where they lead (RED-067).** When the node
    reaches a host name, `Book.Resolved` records the range of the address
    it led to (`Record.Via`, saved in the book). The name counts in that
    range too, for `book_per_range`, `verified_per_range` and `Pick`'s
    spread. If the range is then over `book_per_range`, a record of it
    gives way as to a learned address, or else the name does, unless the
    owner gave or labelled it. One server behind any number of names holds
    at most `book_per_range` places.
  - **A build on a chosen parent is linear and checks the pool
    (RED-068, RED-069).** ORANGE-033 (#143, merged into this branch) makes
    the conflicts set lookups. `ledger.Pool.CheckPendingOn` does not check
    shape or witnesses again for the pending pool's transactions: they were
    checked when the pool took them, and an input's owner is the address
    of the output it spends after any parent. 20,000 pending take about
    30 ms (1.3 s with the witnesses). `CheckOn` and `CheckPendingOn` leave
    out a transaction on another pool's mint with `entry.ErrWrongPool`,
    so the grind never starts.
- **Not done, on purpose:** Red's cap on the share of host-name records.
  Names the node has not reached are learned and give way (D160), and the
  ones it reached share their machine's range, so a cap would add a limit
  with nothing left to stop. Also not done: Red's "bound the pending path
  to a count". It would change which transactions an entry on a chosen
  parent holds, against a plain build, and with the witnesses gone the
  check is linear.
- **Consensus:** none. The RPC proof and the peer book are local. A build
  on a parent picks what this node puts in its own entry; `AddEntry`
  checks that entry in full as before, and `ErrWrongPool` is the refusal
  `AddEntry` would give, earlier. Nothing changes which ledger a node
  takes.
- **Tier:** Node policy.
  - `pkg/rpc/blue024_test.go`: `TestDialSendsNoTokenToAStranger`,
    `TestDialProvesTheNode`.
  - `pkg/peers/blue024_test.go`: `TestNamesForOneMachineShareARange`,
    `TestOwnerAddTakesAReachedPlace`; `blue023_test.go` updated for the
    owner's place.
  - `pkg/ledger/blue024_test.go`: `TestCheckPendingOnIsLinear`,
    `TestCheckPendingOnMatchesCheckOn`.
  - `pkg/engine/blue024_test.go`: `TestBuildOnRefusesAnotherPool`.

### D163. Variable supply series, phase 1: the definition, parts and releases

> **Superseded by D235** (note added in step 9, S9-20, D452; the entry below is unchanged): the Credit-series definition and batches replace variable supply's parts and releases. The old form is kept as a record in `docs/protocol/encoding-variable.md`.

- **Decision:** The owner approved variable supply series as a consensus
  change. They are specified in *Mint Series: Fixed and Variable Supply*
  and Proof of Ownership section 16.8. They are built over several rounds,
  as [variable-supply.md](../../variable-supply.md) plans. Phase 1 builds what a
  series and its parts are:
  - **Params.** `series.Params` gains `SupplyType` (left out for a fixed
    series), `PartSize` (M) and `MaxParts` (0: no limit).
  - **Byte form.** A variable series is written in format version 2:
    version 1's fields, then supply type, part size and largest number of
    parts ([protocol/encoding-variable.md](../../protocol/encoding-variable.md)).
    A fixed series stays version 1, byte for byte.
  - **Validation.** A variable series names an issuer, has M ≥ 1, has N
    and M as multiples of P, and has a cap whose serials fit in 64 bits.
    A fixed series may not set M or a cap.
  - **Parts.** `PartRange`, `PartOf`, `MintsThrough` and `PartID`
    (`H("PoON-part" ∥ series_id ∥ U64(k) ∥ part_id(k − 1))`).
  - **Releases.** `Release` has a byte form and a JSON form.
    `CheckRelease` checks the issuer's witness over `H("PoON-part-v1" ∥
    part_id)` first, then the previous part id.
  - **Not followed yet.** `nodepolicy.ErrVariableNotFollowed` wraps
    `series.ErrUnreadable`. A node refuses to follow a variable series
    until phase 2 builds its transactions.
  - **Tools.** `poon series new -variable -part-size -max-parts -issuer`,
    `poon series sign`, `poon series release -part | -check` and
    `poon series parts`.
  - **Vectors.** `pkg/vectors/testdata/variable.json`.
- **Choices made here, within the documents:**
  - Format version 2 for the new fields, as encoding.md's stability rule
    asks for any extension. A node from before this change reads a
    variable series as unreadable, never as invalid.
  - The part number is written as U64, like a pool index.
  - The release message tag is "PoON-part-v1", from the documents. It is
    used the way the issuer message "PoON-issuer-v1" is, as a pseudo-tid
    under the witness message.
  - `MaxParts` counts part 1.
  - A serial whose part would hold serials past 64 bits is in no part.
- **Why:** The owner: "the next couple of rounds should include implementing
  this new concept", with "due diligence to ensure nothing gets broken".
- **Consensus:** this is the consensus change the owner approved. Phase 1
  changes nothing a node decides about any ledger:
  - A fixed series keeps its bytes, series_id, JSON, pools, tids and
    entries.
  - A variable series is refused as unreadable, so no transaction of it
    is checked, kept or selected.
  - The new checks decide only what a variable series and a release are.
    Nodes that hold the same series and releases reach the same answers,
    because nothing in a part can be chosen. Black reviews the change in
    Part D.
- **Tier:** Series, node policy, CLI and vectors.
  - `pkg/series/variable_test.go`:
    - `TestFixedSeriesUnchanged`: 2,000 random fixed series against a
      frozen copy of the version 1 encoder, their ids, and JSON with no
      new keys.
    - `TestFixedSeriesIDPinned`.
    - `TestVariableByteForm`, `TestVariableRules`.
    - `TestPartRanges`, which uses the document's table.
    - `TestPartIDs`.
    - `TestRelease`: a wrong previous id, another signer, a tid or the
      issuer message signed instead, part 1, part 0, past the cap, and a
      fixed series.
  - `pkg/nodepolicy`: `TestVariableNotFollowedYet`.
  - `pkg/cli/seriesparts_test.go`: `TestSeriesReleaseCLI`.
  - `pkg/vectors`: `TestGoldenVariable`. `TestByteFormV1Frozen` still
    passes, unchanged.

### D164. Round 24 tooling fixes: peer import on a running node, peer counts, an empty -parent

> **Not superseded** (note added in step 9, S9-20, D452; the entry below is unchanged): G27.5 lists D163 to D166 together, but this entry holds no variable supply rule. Its peer import, peer counts and empty `-parent` items still stand.

- **Decision:**
  - **Peer import (GUI/Orange's report).** `rpc.PeersImportRequest` carries
    `file_digest`. `peerport.File.Digest` is left out of JSON, so a running
    node computed the import digest with an empty file digest, and every
    `poon peers import -apply -if-digest` against it was refused as not
    previewed. The node now uses the caller's file digest, which is the one
    its preview covered.
  - **Peer counts (GUI ORANGE-017).** `poon peers -counts` and
    `GET /v1/peers?counts=1` reply with the connections and
    `counts{addresses, connected, states}`, without the book's records. A
    full book of 16,384 addresses is about 12.8 MB of JSON for each
    refresh.
  - **An empty -parent (GUI/Blue).** `poon claim` and `poon build` refuse an
    explicitly empty `-parent`. Before, it read as if `-parent` had been
    left out, so the claim was submitted.
- **Left out, for a later Part A:** the `-set` that arrives while the node
  is still reloading from an earlier one (a bare EOF), and ORANGE-033's
  in-place `-set`. Both need the reload path changed, and Black should
  see the in-place one.
- **Consensus:** none. These are local tools and the local RPC.
- **Tier:** CLI and RPC.
  - `pkg/cli/peersport_test.go`: `TestPeersRunning` applies a previewed
    non-empty plan with `-if-digest` to a running node, which failed
    before this change, and checks `-counts`.
  - `pkg/cli/rivalclaim_test.go`: `TestEmptyParentRefused`.

### D165. Round 24 fixes: RED-070 and RED-071 (BLUE-025)

> **Superseded by D235** (note added in step 9, S9-20, D452; the entry below is unchanged): parts became batches, and the bounded-memory part id chain is now the batch id chain (`TestIDChainBoundedAndExact`). `variable_hash` is among D235's retired keys. Its rule that no node policy may cap how far out a release is still stands (D115).

- **Decision:**
  - **Part ids in bounded memory, with a short lock (RED-070).** This
    builds on ORANGE-034 (#157, merged into this branch), whose marks every
    1,024 parts gave the same ids in k/1,024 of the memory. That is still
    2 GiB at part 2³⁶. Now:
    - When the marks would pass 65,536, every other one is dropped and the
      stride doubles. The chain then holds at most 2 MiB whatever part is
      asked for.
    - Part k up to the newest costs at most one stride of hashes from its
      mark, and parts asked for in order cost one each (the last answer is
      kept).
    - Working far out runs 16,384 hashes at a time under the lock and lets
      other calls in between.
    - A release of part k still costs k hashes once. That is time, not
      memory.
  - **No cap on parts.** As Red and the owner's definition say, refusing a
    valid release because it is far out would make nodes with the same
    information disagree, which is a hard fork. No node policy may do it.
    A later limit may only make a node slower, never make it say "invalid".
  - **Phase 2 note (Red's point 4).** When phase 2 checks a transaction
    on a part, it must first check that a known release reaches that part,
    and answer "not released yet" with no hashing otherwise. Only then may
    it ask for `PartID`. This is for the phase 2 design and is not built
    here.
  - **A variable series' JSON is unreadable to an older poon (RED-071).**
    - `Params.MarshalJSON` writes a variable series' hash as
      `variable_hash` and leaves `hash` out. A node built before D163
      ignores unknown keys, so it finds hash 0, which names no hash, and
      calls the series unreadable instead of following a look-alike fixed
      series. I checked this with the 215d428 binary: `series info` fails,
      and `doctor` lists the series as not accepted.
    - A fixed series' JSON is unchanged.
    - `UnmarshalJSON` reads both forms and refuses a key it does not know
      (`ErrUnknownKey`), so the next extension is unreadable here instead
      of misread.
- **Consensus:** none. Part ids are the same ids, worked out with less
  memory. The JSON change affects how a series is written in files, not
  its byte form or its id.
- **Tier:** Node policy (memory), and the series' file form.
  - `pkg/series/blue025_internal_test.go`: `TestPartChainBoundedAndExact`
    (small strides; the marks thin out; every id matches the naive chain in
    any order and from 8 callers at once),
    `TestPartIDFarOutInBoundedMemory` (part 8 million under 16 MiB of heap
    growth; a known part is answered while a long call runs).
  - `pkg/series/blue025_test.go`: `TestVariableJSONIsUnreadableToOlderReaders`.

### D166. Variable supply phase 2: nodes follow variable series (Round 25)

> **Superseded by D235 and D241** (note added in step 9, S9-20, D452; the entry below is unchanged): a node follows batches and keeps every release in order (D235), and a transaction names its credit by pool id and serial instead of series, part and serial (D241).

- **Decision:** a node follows a variable series and its released parts,
  built to the six requirements in Black's Round 24 review
  ([ROUND-24.md](../../consensus/source/ROUND-24.md)) and to PoON 16.8. Fixed
  series are unchanged.
  - **A mint names its part.** `series.MintID` gains `Part`, set only for a
    variable series (0, left out, for a fixed one). A transaction's body is
    `series ∥ part ∥ serial ∥ …` for a variable mint and stays `series ∥
    serial ∥ …` for a fixed one, so the tid covers the part and a fixed
    transaction keeps its bytes and tid (Black's requirement 5). The
    decoder knows which form to read from the series id: `series.New`
    registers each variable series id in a process-wide set
    (`series.IsVariableID`). Only a followed series' pools are taken, and a
    followed series is always built before its transactions are read. A
    transaction of a variable series this process never built reads as a
    fixed one and then fails its checks against that series, so nothing is
    taken from it. The other choice in variable-supply.md, a marker byte,
    was not taken: it would add a form a fixed transaction never needs.
  - **One name per mint (requirement 4).** `Series.CheckMint` refuses a
    part that is not `PartOf(serial)` (`ErrWrongPart`), a serial past the
    largest number of parts (`ErrNoSerial`, shown as the serial out of
    range), and a fixed mint that names a part.
  - **Waiting (requirements 1 and 2).** A mint on a part past the newest
    release this node knows returns `series.ErrWaiting` before any hashing:
    the check compares the part with the released count, an atomic counter.
    The engine adds a transaction to its seen list only on success, so a
    waiting one is never cached and is taken when given again after the
    release. Pools of unreleased parts are not counted in `PoolCount`, so
    an entry for one is "not followed", the same as a pool this node does
    not follow: p2p ignores it with no penalty. The RPC answers a waiting
    transaction with 409 `waiting`. Nothing about a waiting transaction or entry is invalid.
  - **Keeping releases (requirement 6).** A node keeps the newest release
    of each variable series in node.json (`series[].release`). It proves
    every part before it, so nothing else is kept. `Series.AddRelease`
    answers a part it already has at once (no hashing), checks a newer one
    with `CheckRelease` (witness first), and only then moves the count up.
    The count only grows. Validity never depends on when a release arrived:
    with the same series and release, every node has the same parts.
  - **No size rules (requirement 3).** Nothing limits a release's part
    number or a part's size beyond the series' own cap. Working out a far
    part id costs time, in bounded memory (D165).
  - **Part 1 needs the issuer witness.** A variable series listed without
    its `issuer_witness` is kept and not followed (`nodepolicy.ErrNoPartOne`,
    unreadable, never invalid). `poon init -series` and `poon doctor` say so.
    `poon series sign` now prints `{series_id, params, issuer_witness}`, a
    file `poon init -series` and `poon series info` read, checking the id
    and the witness.
  - **Giving a node a release.** `poon series add-release RELEASE` and
    `POST /v1/series/release` check the release, save it in node.json and
    reload the node. With the node stopped, the command changes node.json
    under the policy lock. `GET /v1/series` adds `variable{released,
    next_part, mints, units, release}` for a variable series, which
    `poon series followed` prints. A client applies the node's release to
    its own copy of the series, so a claim it builds on a released part is
    checked against the same parts.
  - **Round 25 tooling.**
    - `poon policy limits -set` (and `add-release`) sent while the node is
      still reloading from an earlier change used to fail with a bare EOF.
      The client now dials again for up to 20 seconds while the connection
      is dropped. Both calls are idempotent, so a retry is safe.
    - `poon series info` reads a signed series file, prints the supply type,
      part size and largest number of parts (left out when uncapped), and
      `-h` prints its usage instead of opening a file named "-h"
      (GUI-GREEN-051).
    - `poon peers -counts` prints `node_id`, `listen`, the connections
      (`peers`, which the GUI's Peers panel shows) and `counts`, without
      the empty `book` list (GREEN-049's idea). `GET /v1/peers?counts=1` is unchanged.
    - `poon series parts -o table` lists one row per part (GREEN-049's idea).
    - `poon series release FILE -check -` reads the release from standard
      input, so the GUI can check one it has just signed (GUI-027).
  - **Left out:** ORANGE-033's in-place `-set` (a limit applied without a
    reload). The reload path is what makes a change take effect everywhere
    at once, and Black should see a design first. Passing releases between
    nodes is phase 3.
- **Consensus:** this is the consensus change the owner approved on
  2026-11-04 (PoON 16.8 and the variable supply document), phase 2 of 3.
  Nothing outside those documents is added. For fixed series nothing
  changes: `TestFixedTxUnchanged` checks 2,000 random fixed transactions
  against a frozen copy of the version 1 body, and the v1 vectors are
  untouched.
- **Tier:** Consensus (variable series only), node policy, RPC and CLI.
  - `pkg/tx/variable_test.go`: `TestFixedTxUnchanged`, `TestVariableMints`.
  - `pkg/engine/variable_test.go`: `TestVariableSeriesWaitsForRelease`.
  - `pkg/nodepolicy`: `TestVariableFollowed`.
  - `pkg/cli/seriesparts_test.go`: `TestVariableSeriesOnANode` (a claim on
    part 2 waits, `add-release`, the reload, the claim, `series followed`,
    node.json keeps the release), `TestSeriesPartsTable`.
  - `pkg/vectors/testdata/variable.json` gains a claim of the first mint of
    part 2 (body, tid, encoding).

### D167. Round 25 fixes: RED-072 to RED-076 (BLUE-026)

- **Decision:**
  - **One way to build a listed series (RED-072).** `SeriesInfo.Build`
    builds the series and adds the release node.json keeps. `follow`,
    `unfollow`, `wallet follow`, `ExportSeries`, the import merge and its
    plan counts, and `policySeries` in the CLI all use it, so they see the
    same parts as the running node. A pool or mint of a part this node
    does not know released yet is still refused by `follow`, and the
    message now says it is waiting for a release.
  - **A variable series stays whole on `unfollow` (RED-072).** A whole
    follow of a variable series takes the pools of later releases too, so
    `unfollow -pool` keeps it whole with exceptions and never rewrites it
    as a list of the pools left (the "shorter form" is kept for fixed
    series only).
  - **A bad kept release is left out, not the series (RED-073).** A
    release is information the node was given. One that does not check
    is left out: the series is followed with the parts proven without it
    (part 1 at least), the node logs a warning, `poon doctor` shows a
    `releases` warning, and `add-release` of a valid one replaces it. An
    import drops a release that does not check, and names it in the plan
    (`dropped_releases`).
  - **`add-release` checks every release (RED-074).** A release of a part
    already known is checked in full on the CLI and RPC path too, so a
    forged one is refused instead of answered with `added: false`. Only
    the peer path (phase 3) may take a known part without hashing. Release
    JSON refuses a key it does not know (`ErrUnknownKey`). The keys `poon
    series release` adds for people (`part_id`, the serial and pool
    ranges, `mints`, `units`) are read and ignored.
  - **The chain is not worked out again on each load (RED-075).**
    - ORANGE-035 (#167, merged into this branch) shares part ids within a
      process, so a reload no longer hashes the chain again.
    - Across processes, the node keeps its own cache,
      `releases-checked.json` beside node.json, holding the series, part
      and previous id of each kept release it checked in full. `Load` uses
      an entry only when it matches the kept release exactly, and seeds
      the one id `part_id(k − 1)`. The release's witness is still checked
      each time, which needs no chain. A missing, damaged or stale cache
      only costs time. The cache is never part of an export, so a release
      another node wrote is always checked in full.
    - The RPC's `add-release` checks the release before it takes the
      policy lock, so other policy commands are not held for the hashing.
      The add after it finds the ids already worked out.
    - Still no cap on part numbers (D165).
  - **The series_id text is quoted (RED-076).** The id-mismatch error
    prints the file's `series_id` with `%q`, so terminal codes in it are
    escaped.
- **Consensus:** none. What is valid is unchanged. The cache only seeds
  an id this node itself worked out and checked. A cache that does not
  match is not used, so it can make a node slower, never change a result.
  Leaving out a bad kept release means the node knows fewer parts
  (missing information, never a hard fork).
- **Tier:** Node policy, RPC and CLI.
  - `pkg/nodepolicy/blue026_test.go`: `TestFollowSeesReleasedParts`,
    `TestUnfollowKeepsAVariableSeriesWhole`, `TestBadKeptReleaseIsReplaced`,
    `TestAddReleaseChecksAKnownPart`, `TestCheckedReleasesCache`.
  - `pkg/nodepolicy`: `TestVariableFollowed` (a bad release and a fixed
    series' release are now left out, not the series).
  - `pkg/series/blue025_internal_test.go`: `TestTrustReleaseSeedsOnlyThatPart`.
  - `pkg/cli/blue026_test.go`: `TestSeriesIDTextIsQuoted`,
    `TestReleaseFileKeys`.

### D168. Round 26: releases between nodes, limits in place, SLH-DSA, work tries from the floor

- **Decision:** four pieces of Source Round 26 Part A, and Green's daemon
  change from Round 25 (GREEN-050, #168), which is accepted as merged: a
  node reloading onto a changed node.json waits up to 10 s for its own
  directory lock, held for a moment by a command, instead of stopping.
  - **Variable supply phase 3: releases pass between nodes.**
    - A new wire v1 message, `release` (type 14), carries a release's byte
      form in its series' section. A node that does not know it ignores
      it, as every unknown type is ignored, so the protocol version stays
      1 (wire protocol v2 is not built).
    - A node sends a peer the newest release of each variable series it
      follows when they connect, and passes each release it takes on to
      its connected peers that follow the series.
    - The receiver drops a release of a series it does not follow, or of
      a part it already knows, with no hashing (D165's point 4), and
      counts it as a repeat. A later one is checked in full, witness
      first, so only the issuer can make a node work out a long chain. It
      is then kept in node.json and added to the running series
      (`node.AddRelease`). A release that does not check is an offence:
      its validity depends only on the series, so no honest node passes
      one on.
    - The node's edits of node.json now share one lock, the node's own
      (`node.PolicyMu`), which the RPC and the p2p host both take, so a
      release from a peer and a command's edit never lose each other's
      change.
    - **In place, as a reload would (ORANGE-035's design, accepted by
      Black in Round 25).** The host indexes the part's pools as it does
      on start (`Host.AddPools`). Where it cannot promise what a start
      gives, the node reloads onto the saved node.json instead: a series
      followed by a list of pools (its coverage can change) and a series
      followed whole that the release makes large enough to be indexed by
      the pools in use (D154). `poon series add-release` and `POST
      /v1/series/release` take the same path and reply `in_place`, or
      `reloading`.
    - A series is built before its transactions are read (Black, Round
      25): a release only names a series the node built at start, and a
      release changes nothing about how a transaction is decoded.
  - **In-place `poon policy limits -set` (ORANGE-033, on Black's Round 25
    terms).**
    - `nodepolicy.InPlace` names the limits a running node applies with no
      reload: `p2p.max_book`, `p2p.book_per_range`, `p2p.retry_seconds`,
      `p2p.candidate_seconds`, the four `tracking.*` limits and
      `seen_size`. Each part ends as a reload onto the same node.json
      would leave it. The book takes the limits and runs the same `Fit` as
      on start (`Book.SetLimits`); the tracker takes its retention and
      trims nothing until its next record, as `New` does
      (`Tracker.SetRetention`); the engine gets a new, empty seen list, as
      a reload has (`Engine.SetSeenSize`).
    - The change is taken against the policy the node runs with
      (`node.Running`), not the node.json read before it. When node.json
      holds anything else the node does not run yet, such as a hand edit
      waiting for `poon reload`, the reload is used, so that edit is never
      left out (`nodepolicy.SameButInPlace`). `GET /v1/status`'s
      `policy_changed` compares with the running policy too.
    - `p2p.verified_per_range`, `p2p.registry_seconds`, `max_pending` and
      `ties` stay on the reload. A reload makes every verified peer a
      candidate again, so a lowered `verified_per_range` would hold after
      a reload but not in place; the other three need their own in-place
      path and test first. `k`, `check_seconds` and chase pacing are not
      settable limits and are untouched.
    - The tracker now trims records of the same age in address order, so
      the same records and bounds always trim alike: in place, after a
      reload, and between two reloads. The order before was the map's.
  - **SLH-DSA-SHA2-128s, key algorithm 10** (the owner, 2026-11-04 08:09). FIPS
    205, pure form, empty context, randomised signing, through
    `github.com/cloudflare/circl/sign/slhdsa` (v1.6.3). A 32-byte key and
    a 7,856-byte signature, under `MaxSigSize` (8,192). Keys come from a
    seed as every algorithm's do (HKDF-SHA512, info `"PoON-key-v1
    slh-dsa-sha2-128s 0"`, three 16-byte seeds). The larger sets (192s,
    256s and the "f" sets) do not fit `MaxSigSize`, a decode limit every
    node shares; adding them means raising it, which is for the owner and
    Black, so they are not added. A series allows the algorithm only by
    listing it in `key_algs`, so no existing series changes. *(D170
    removed `MaxSigSize` and added SLH-DSA-SHA2-256s as algorithm 11.)*
  - **Work tries follow the series' floor** (Orange's condition for the
    raised floors in the reserve series advice, the owner 08:16).
    `rpc.WorkTriesFor(series)` is the node's cap on one work call: 2^24,
    or 2^(floor + 4) when the layer floor (`min_layer_strength`) makes that
    larger, at most 2^40. `rpc.DefaultWorkTries(series)` is `poon work`'s
    default with no `-tries` or `-for`: 2^16, or 2^(floor + 2) when that
    is larger, within the cap. `poon build -work N` is capped the same way
    by the node.
  - **GUI Grey's asks (GUI-GREEN-052):** a command refused only because
    its part is not released yet exits 3 (`cli.ExitWaiting`, `cli.ExitCode`),
    as the RPC answers 409 `waiting`; `poon series parts` adds
    `mints_released` to each part, the mints that exist once it is
    released.
- **Consensus:** none new. Passing releases is information: a node that
  has not seen a release only waits for it (D166), so how soon it hears
  changes nothing it accepts. In-place limits are an optimisation of the
  reload and end in the same state, checked by comparison tests at the
  floors and ceilings, lowered and raised. SLH-DSA is the key type the owner
  asked for in this round; it is a new algorithm number that a series must
  list, and a series a node cannot build is unreadable there, never
  misread. The work cap and default are tooling.
- **Tier:** P2P, node, node policy, RPC and CLI.
  - `pkg/p2p/release_test.go`: `TestReleasesPassBetweenPeers`,
    `TestReleaseInPlaceMatchesReopen`.
  - `pkg/peers/inplace_test.go`: `TestSetLimitsMatchesReopen`.
  - `pkg/tracking/inplace_test.go`: `TestSetRetentionMatchesReopen`.
  - `pkg/rpc/inplace_test.go`: `TestLimitsSetInPlace` (floors, ceilings,
    back to the defaults, the selected tips and followed pools unchanged,
    the limits that reload, a waiting hand edit reloads).
  - `pkg/rpc/worktries_test.go`: `TestWorkTriesFollowTheFloor`.
  - `pkg/policy`: `TestEveryAlgorithm` and the known answers gain
    `slh-dsa-sha2-128s`.
  - `pkg/cli`: `TestRivalClaimCLI` (in place and reload),
    `TestVariableSeriesOnANode` (`add-release` in place, exit code 3),
    `TestExitCodeWaiting`, the parts test (`mints_released`).

### D169. Round 26 fixes: RED-077 to RED-081 (BLUE-027)

- **Decision:**
  - **No tool offers an address that can never be spent (RED-077,
    RED-079).**
    - `Registry.CheckSpendable` works out the least witness data a policy
      can be satisfied with:
      - a threshold needs K signatures of the smallest sizes among its
        keys;
      - k-of-policies needs its K cheapest parts;
      - a hashlock needs an empty preimage.
    - It refuses (`ErrUnspendable`) a policy for which even that data is
      over `MaxDataSize`, whose params are over `MaxParamsSize`, or whose
      witness is over the series' `max_witness`.
    - The error says how many of the keys' signatures fit: at most 14
      ML-DSA-87, or 8 SLH-DSA-SHA2-128s.
    - `CheckPolicy` runs it, so `poon wallet policy`, a payment request,
      and a payer's check before paying an address with its policy all
      refuse such a policy.
    - `poon crypto` prints `max_signatures_per_witness` for each algorithm.
      *(D170: the decode limits are gone. The check now uses the worst
      case and the series' ceiling only, and `poon crypto` counts against
      a ceiling, the reserve series' by default.)*
    - The decode limits stay as they are. The check is never part of
      checking a witness. Every witness that decodes and fits already
      passes it, since the sizes it adds up are the least a witness of
      the policy can have.
  - **Releases from peers are coalesced (RED-078).** This builds on
    ORANGE-036 (#178, merged into this branch), which credits and passes
    on only the copy that was taken.
    - A release has its witness checked on arrival
      (`Series.CheckReleaseSigned`: one signature, no chain). A forged one
      is an offence at once, so a forger cannot hold a place in the queue.
    - The first release of a series is taken at once. Any that arrive in
      the next 2 seconds (`releaseWindow`) wait, and only the highest is
      taken when the window ends; its sender is the one credited. A release
      proves every part before it, so nothing is lost.
    - A replay of parts 2 to 200, oldest first, now makes a node take
      about two of them, not 199. Each take is a save, a relay, a reload
      where one is needed, and a first-delivery credit.
    - A copy of the part the node holds is not counted as a repeat,
      because honest links cross. Older parts still are.
  - **Hand edits of grind jobs and manual peers wait for the reload
    (RED-080).** `SameButInPlace` no longer strips `grind` and `p2p.peers`.
    The RPC edits that apply them at once write them into the running
    policy (`node.UpdateRunning`): a peer kept with `peer add -keep`, and a
    grind schedule the grind manager started. Any other difference is a
    hand edit, so `limits -set` reloads.
  - **A large work request is bounded in time (RED-081).** A work request
    with more than `MaxWorkTries` (2^24) tries and no `for` stops at
    `MaxGrindFor` (4 minutes), as a `for` request does. The reply says
    `stopped_on_time`, or the error says where it stopped. `poon work -h`
    says so.
- **Consensus:** none.
  - `CheckSpendable` refuses only policies that no valid witness could
    satisfy, and only where addresses are made or paid.
  - Coalescing changes when a node takes a release, never whether it is
    valid. A release waiting in the window leaves its part waiting, which
    is missing information, and the highest one is still checked in full.
  - The in-place and work changes are local.
- **Tier:** Wallet and CLI checks, p2p, RPC.
  - `pkg/policy/blue027_test.go`: `TestCheckSpendable` (14 and 15 of 16
    ML-DSA-87, 16 of 16 ML-DSA-65, 8 and 9 of 10 SLH-DSA, mixes, nested
    policies, `max_witness`).
  - `pkg/p2p/blue027_test.go`: `TestReleaseReplayIsCoalesced`. With no
    window, the same replay takes 199 releases.
  - `pkg/rpc/inplace_test.go`: `TestInPlaceLeavesHandEditsToTheReload`.
  - `pkg/rpc/blue027_test.go`: `TestLargeWorkStopsOnTime`.

### D170. Round 27: per-series size limits, SLH-DSA-SHA2-256s, the default reserve series

> **Superseded in part by D235 and D228** (note added in step 9, S9-20, D452; the entry below is unchanged): the series' witness ceiling is the definition's u64 `max_witness_size` (none is 2^64 − 1, and 0 is a real limit), replacing byte form v1's U32 with 0 for none. The reserve series became the default series: its id changed under D228 and again under D235 (`f4e267b2…a241`). The removal of network-wide witness limits and the per-series ceiling stand.

The owner approved all three on 2026-11-04: the per-series limits ("Yes I'd
like this to be worked in and refactored"), Red's revised key list for the
default series, and Black's approach to Red's first condition ("Blacks
approach"). The plan is Black's `consensus/size-caps-trace.md`, with Red's
conditions from `consensus/red-size-caps-review.md` and the doc list from
`consensus/size-caps-doc-changes.md`.

- **Decision:**
  - **No network-wide witness size limit.** `MaxKeySize` (4,096),
    `MaxSigSize` (8,192), `MaxParamsSize` and `MaxDataSize` (64 KiB each)
    are removed. No design document named them (Black's trace): Proof of
    Ownership 6.2, 6.3 and 6.5 ask each type and algorithm to declare its
    bounds and each series to set its ceiling, and that is now all there
    is.
    - A witness is bounded by its **type's declared bounds** (16 keys,
      16 parts nested 4 deep, a 1,024-byte preimage; unchanged), by its
      **algorithms' exact key and signature sizes**, and by its
      **series' witness ceiling** (`max_witness`, D19), which `Check`
      applies first, before any hash or signature.
    - Decoding reads params and data bounded only by the bytes received
      (`Reader.Raw` refuses a length the input cannot hold), so what a
      node allocates stays in proportion to what it was sent (as D117).
      Decoding needs no series, so a node that has not built a series
      still frames its transactions and never judges them: an unknown
      series is unreadable, never invalid (Red's condition 3, PoON 16.7).
      `tx.DecodeFrom`, a series part's issuer witness, a node policy's
      issuer witness, the wallet and the fuzz targets all go through the
      same `policy.DecodeWitness`.
    - **Each signature is read at its key's exact size** (Red's condition
      2). Threshold data is decoded against its params: exactly K
      signatures, key indices increasing and in range, and each signature
      read with its algorithm's `SignatureSize` as the limit, all before
      a signature's bytes are copied. A known algorithm's public key is
      read at its exact size too. The verdict is the one the exact checks
      at verify time gave before; it only comes sooner.
    - Series with a ceiling at or below 64 KiB decide exactly as before.
      Series with no ceiling ("Not set", still valid under PoON 16.1) or a
      larger one become looser: ML-DSA-87 16-of-16 and SLH-DSA-128s
      16-of-16 now fit the reserve series' 128 KiB.
  - **The cross-version test** (Black's condition 2, Red's condition 4).
    `pkg/policy/testdata/crossversion.json` holds nine witnesses, each
    judged under ceilings 0, 64 KiB and 128 KiB. Its `old` verdicts were
    made once by a real build of main @ `439b369`, before this change
    (`testdata/crossversion-old/main.go`), and are pinned.
    `TestCrossVersion` checks that every witness the old build took this
    build takes, that the two decide the same under a ceiling at or below
    64 KiB, and that the witnesses over the old caps (16-of-16 ML-DSA-87,
    9-of-9 SLH-DSA-128s, params over 64 KiB) are refused by the old build
    and taken by this one under no ceiling or 128 KiB. The SLH-DSA-256s
    vector is marked unreadable to the old build: it cannot build a series
    that lists algorithm 11. The change is safe only because no build has
    been released (no v0.1.0, private repo). After a release, the same
    kind of change would need new algorithm or type numbers.
  - **Red's condition 1 as tool and node policy, not a rule** (the owner chose
    Black's approach). No design document changes, and `max_witness` 0
    stays a valid series.
    - `poon series new` writes a 128 KiB ceiling by default and refuses
      `-max-witness 0` or one above `CeilingLimit` (4 MiB) without
      `-any-ceiling`. `poon init -series FILE` refuses such a file the same
      way. `poon init -example` is exempt: it is the documents' worked
      example.
    - Node policy `series_ceiling` (0, the default: off): when set, a
      policy import declines a series it would add whose ceiling is not
      set or above it, with its follow rules, and the plan lists it under
      `declined`. It never drops a series the policy already lists.
      Declining is a lack of information, not a verdict on a ledger, so it
      cannot be a hard fork. Nodes are not required to set it; Orange and
      Red may recommend a default.
  - **Spendability per series, worst case** (Red's condition 5).
    `CheckSpendable` (D169) now refuses a policy whose largest witness
    does not fit the series' ceiling, so every set of signers the policy
    allows can spend: K of its largest signatures for a threshold, the K
    dearest parts for k-of-policies, a 1,024-byte preimage for a
    hashlock. With no ceiling every policy passes. The error says whether
    even the smallest witness is over, and how many of the keys'
    signatures surely fit. `policy.MaxK(alg, ceiling)` gives the largest
    k of a k-of-k policy of one algorithm under a ceiling, params
    included. `poon crypto [-max-witness N]` shows it for every algorithm,
    against the reserve ceiling by default.
  - **SLH-DSA-SHA2-256s, key algorithm 11** (Red's revised list, the owner
    20:21). FIPS 205 category 5: 64-byte keys, 29,792-byte signatures,
    through circl's `SHA2_256s`, derived from a seed as algorithm 10 is
    (HKDF-SHA512, info `"PoON-key-v1 slh-dsa-sha2-256s 0"`, three 32-byte
    seeds). A series allows it only by listing it. The 192-bit set is left
    out on purpose. The known-answer vectors gained its entry.
  - **The default reserve series** (adopted 2026-11-04).
    `series.Reserve()` returns it: fixed, 32,768 mints of 10^14 units,
    pools of 32 (1,024 pools), SHA-512/256, entry floor 20 and layer
    floor 24 with no entry credit, threshold and hashlock, Ed25519,
    ML-DSA-65, ML-DSA-87, SLH-DSA-SHA2-128s and SLH-DSA-SHA2-256s, a
    131,072-byte ceiling, no issuer.
    - Its id is pinned: `45772e75a4670fd7c37dd66898550c2e657fb2c35b547335be2ce7a64466f4c5`
      (`series.ReserveID`). `pkg/series/testdata/reserve.json` holds its
      params, their canonical byte form and the id;
      `TestReserveSeriesPinned` checks all three.
    - `poon init` with no `-series`, `-example` or `-reserve` follows it
      and prints "the built-in reserve series" with its full id.
      `-reserve` adds it beside others and `-no-series` follows none.
    - `poon series info`, `poon series followed` and the RPC's series list
      add `"builtin": "reserve"` only when the full id matches, never on a
      prefix, so a look-alike id is not named the reserve (Red's earlier
      advice).
    - It is node policy, not a rule: any node may follow any series.
  - **`in_place` on every limit** (GUI-GREEN-053). `poon policy limits`
    and the RPC's limits reply say, for each bounded setting, whether a
    running node applies a change without a reload, from the same
    `nodepolicy.InPlace` list the node uses.
  - **A far part id can be cancelled** (GUI-028). `Series.PartIDContext`,
    `UnsignedContext` and `CheckReleaseContext` stop when their context
    is done, between two chunks of hashes, and keep what they worked out.
    `poon series release`, `poon series release -check`, `poon series parts`,
    `poon series info` and `poon series add-release` with the node stopped
    (`nodepolicy.Policy.CheckReleaseContext`) use the command's context, so a GUI job's
    Cancel (or Ctrl-C) stops a part far out instead of hashing for hours.
    Stopping says nothing about validity. The plain methods are unchanged.
- **Why:** The documents ask for declared per-type and per-algorithm
  bounds and a per-series ceiling, and never for a network-wide number. A
  network-wide cap stopped custody the documents allow (RED-077, RED-079)
  and kept SLH-DSA-256s out, while a limit that lives in the series id and
  the algorithm list is the same on every node that reads the series, so
  two nodes with the same information cannot disagree. The reserve series
  is the one place where the ceiling and the key list are fixed for ever,
  so it had to be built with both.
- **Consensus:** The owner-approved consensus change, made before v0.1.0 as
  Black and Red required. It only loosens: no witness valid before
  becomes invalid (the cross-version test). New algorithm 11 is
  unreadable to older builds, never a disagreement. The tool refusals,
  `series_ceiling`, the reserve default and `in_place` are tools and node
  policy.
- **Tier:** Consensus (decoding and verification), CLI, node policy, RPC.
  - `pkg/policy/crossversion_test.go`: `TestCrossVersion`.
  - `pkg/policy/d170_test.go`: `TestDecodeWitnessNeedsNoSeries`,
    `TestThresholdSignatureAtExactSize`.
  - `pkg/policy/blue027_test.go`: `TestCheckSpendable` (now worst case
    and per series), `TestMaxK`.
  - `pkg/series/reserve_test.go`: `TestReserveSeriesPinned`,
    `TestReserveSeriesValues`.
  - `pkg/cli/d170_test.go`: `TestInitWritesTheReserveSeries`,
    `TestToolsRefuseAMissingOrHugeCeiling`, `TestCryptoMaxK`,
    `TestSeriesInfoNamesTheReserve`.
  - `pkg/nodepolicy/bundle_test.go`: `TestSeriesCeilingDeclinesNewSeries`,
    `TestLimitsSayInPlace`.
  - `pkg/series/gui028_internal_test.go`: `TestPartIDContextCancels`;
    `pkg/cli/d170_test.go`: `TestFarPartIsCancellable`;
    `pkg/nodepolicy/bundle_test.go`: `TestCheckReleaseContextCancels`.

### D171. Round 27 fixes: RED-082 and RED-083 (BLUE-028)

> **Superseded in part by D235** (note added in step 9, S9-20, D452; the entry below is unchanged): the part releases it checks are batch releases, and the ceiling it warns about is the u64 `max_witness_size` (D235). The node policy setting `series_ceiling` and the release worker stand.

- **Decision:**
  - **RED-082.** A release from a peer is checked in full in one worker
    per series, never in the peer's read loop. The witness is still
    checked on arrival (one signature) and bursts still coalesce (D169):
    the worker takes the first release at once and, after it, the highest
    one held. The walk runs under the host's context
    (`node.AddReleaseContext`, `nodepolicy.CheckReleaseContext`), so
    stopping the node cancels it, and a cancelled check is not an offence.
    `POST /v1/series/release` and the RPC policy check use the request's
    context. A part above 2^20 is logged when its check starts.
  - **RED-083.** `series_ceiling` is now a bounded setting (0, or 1,024
    bytes to 1 GiB), settable with `poon policy limits -set`. An import
    plan lists in `unbounded` each series it adds, or whose follow it
    changes, that sets no witness ceiling or one above 4 MiB
    (`nodepolicy.CeilingWarning`, `CeilingLimit`). The text plan prints
    declined and unbounded series, each declined one with the number of
    follow rules left out, and says `nothing else to change` rather than
    `nothing to change` when it declined one. `poon series info`,
    `poon series followed`, `GET /v1/series` and `poon doctor` (`ceiling`)
    show the warning for followed series.
  - **Not done here.** A 4 MiB `series_ceiling` default for new nodes
    (Orange #188, proposal 1): it would decline the documents' example
    series (no ceiling) on import, so it is left to Grey and the owner. The
    open-file-limit warning (#188, proposal 2) and keygen addresses per
    series (Green #189) are separate PRs.
- **Why:** A far part is a long walk by design (D165: no cap on parts), so
  the fix is to keep it from blocking anything else and to let it stop,
  not to refuse it. A ceiling-less series is valid and may be wanted, so
  it gets a warning, not a refusal.
- **Consensus:** None. Where and when a release is checked changes, never
  whether it is valid. A cancelled check leaves the part waiting, which is
  missing information. Warnings change nothing a node accepts.
- **Tier:** Node, p2p, node policy, CLI, RPC.
  - `pkg/p2p/blue027_test.go`: `TestFarReleaseDoesNotHoldTheNode`.
  - `pkg/nodepolicy/blue028_test.go`: `TestImportWarnsOfUnboundedSeries`,
    `TestDeclinedSeriesCountsItsFollows`, `TestSeriesCeilingIsBounded`.
  - `pkg/cli/blue028_test.go`: `TestPlanTextNamesDeclinedAndUnbounded`.

### D172. Entry bodies on disk, behind a bounded cache (disk-backed state, step 1)

- **Decision:**
  - **Store locations.** Every log record has a location (`store.Loc`:
    the file's generation, offset and framed length). `Log.ReadAt` reads
    one record back, checking every frame's checksum; bytes that are not
    one whole record give `ErrBadRecord`, and a location from before a
    compaction gives `ErrStaleLoc`, so nothing is ever read at the wrong
    place. `OpenFunc` streams the records with their locations instead
    of returning them all, `AppendLaterAt` returns the new record's
    location, and `RewriteFunc` asks for the records one at a time and
    returns their new locations.
  - **Entry skeleton.** A pool keeps, for every held entry, what
    selection, switching and checking read: hash, parent, height, own and
    ledger weight, layers, items and undo. With a `ledger.BodySource`,
    an entry's body (transactions and witnesses) is dropped from memory
    once the source can give it back, and read through one
    `ledger.BodyCache` per node, a byte-bounded LRU, when something asks
    for it: serving a peer or a query, a rival search, a compaction. **No
    verdict reads a body that is not in memory**, so the cache's size
    changes what a node costs, never what it decides. A failed read is
    counted and hides the body from that query only.
  - **Node.** Each pool's locations are built while its log is replayed
    at start (one window of 1,024 records at a time, never the whole
    log) and as records are appended, and rebuilt by each compaction,
    which copies entry records from the old file by location rather than
    reading every body into memory. A read back is used only when the
    record is an entry whose hash is the one asked for.
  - **`entry_cache_mib`** (node policy, bounded 1 to 1,048,576, default
    512) bounds the cache across all pools, and is applied in place.
    `GET /v1/status` (`poon status`) shows `bodies` (bound, use, hits,
    loads, errors, held, in memory, located) and `/v1/metrics` the
    `poon_entry_cache_*` and `poon_entry_body_*` series.
  - **Open-file warning (ORANGE-037, proposal 2).** A node logs one
    warning at start, and `poon doctor` an `open-files` check, when the
    soft open file limit is below the followed pools plus 256.
    `GET /v1/status` shows `file_limit`.
  - **Deferred.** The sidecar index file of the plan moves to R30, beside
    snapshots: start-up reads the whole log anyway, so locations cost
    nothing to build then. Items and undo outside a recent window, and
    peer sync served from disk, are R29.
- **Why:** the owner's priority (2026-11-04): a node held every entry body in
  memory for its whole history, tens of GB a year for a busy series.
  Bodies are the largest part and are read only to serve, so they move
  first.
- **Consensus:** None. No rule, encoding or wire message changes. No
  depth limit: every entry is still held and checked as before; only where
  its bytes live changes. A node with a tiny cache selects, holds and
  serves exactly what a node with every body in memory does (the
  differential tests below). A body that cannot be read back is a lack of
  information for one query, never a verdict.
- **Tier:** Store, ledger, node, node policy, RPC, CLI.
  - `pkg/store/readat_test.go`: `TestReadAtLocations`.
  - `pkg/ledger/bodies_test.go`: `TestBodyCacheBound`; `runRandom`
    (`property_test.go`) now runs a twin pool with a 1 KiB cache beside
    every random history and compares tip, weight, state and bodies.
  - `pkg/node/bodies_test.go`: `TestBodiesFromDisk` (no cache, through a
    compaction and a restart), `TestEntryCacheLimit`;
    `bodies_internal_test.go`: `TestPoolBodiesChecks`.
  - `pkg/nodepolicy/filelimit_test.go`: `TestCheckFileLimit`,
    `TestFollowedPools`.

### D173. Round 28 fixes: RED-084, with ORANGE-038 and its cache sizing (BLUE-029)

The owner approved Orange's cache sizing on 2026-11-04 ("That's fine"):
count `entry_cache_mib` in real bytes, with a 256 MiB default.

- **Decision:**
  - **An unreadable body is not held, for the caller.** `Pool.Entry(h)`
    returns `(*entry.Entry, error)`: `ErrNoEntry` or `ErrUnreadable`, and
    never a nil entry without an error, so `e, _ :=` no longer hands a
    caller a nil it can use. Every caller was checked:
    - p2p serving: `entries` lists such an entry as not held, `parts`
      replies `not held`, and an extension ends before it (`not held`
      when it would be first). Nothing is encoded, and the asker fetches
      the entry from another peer.
    - `Rivals` searches each entry's skeleton items, which keep every
      input, so it reads no body, costs no disk read under the engine
      lock, and cannot miss a rival.
    - `Engine.Payment` and `GET /payment` say `unreadable` (no `tx`); the
      rivals are found from the skeleton (`Pool.Tx`).
    - `watch.LedgerPage` and `AddressPage` count `unreadable` entries, and
      a ledger page lists each with `unreadable: true`.
    - The watch hub leaves such an entry's transactions out of its
      events; compaction already stops with an error (D172).
  - **Defence in depth.** A panic while handling one peer message closes
    that peer, is logged with its stack, and is not counted against the
    peer. The process runs on.
  - **`poon doctor` warns** (`bodies`) when the running node counted
    failed body reads, and says to check the disk and restart: on start
    the node cuts a pool log at its first damaged record and fetches the
    rest again from peers. Refetching in place, with no restart, is left
    for later; it needs the log to take a second record of an entry.
  - **ORANGE-038 (#201) is carried:** bodies are released with their
    items' witnesses, and the chase walks parents from the skeleton.
  - **Cache sizing (Orange's proposal 2, the owner):** a body counts as its
    byte form plus 1 KiB, as measured, and `entry_cache_mib` defaults to
    256. Orange's proposal 1 (reading bodies outside the engine lock when
    serving) is left for Grey.
  - **GUI-029** needs nothing more from the source: D171 already lists a
    ceiling-less series in the plan's `unbounded`, as a warning only, and
    `series_ceiling` stays off by default. The GUI shows it.
- **Why:** A body read can fail since D172, so "held" no longer means
  "readable". Treating an unreadable body as missing information is what
  a node does with any entry it lacks: it is fetched again, and nothing is
  decided from it.
- **Consensus:** None. No verdict reads a body that is not in memory
  (D172). The cache's size changes cost only. A node that cannot serve an
  entry leaves its peers short of information, never in disagreement.
- **Tier:** Ledger, p2p, engine, watch, RPC, CLI, node policy.
  - `pkg/p2p/blue029_test.go`: `TestDamagedLogDoesNotCrashServing`.
  - `pkg/node/blue029_test.go`: `TestDamagedLogQueriesSayIncomplete`.
  - `pkg/ledger/bodies_test.go`: `TestBodyCacheBound` (a failed read
    returns `ErrUnreadable`).

### D174. A panic mid-change stops the node; bodies served outside the engine lock

- **Decision:**
  - **Black's Round 28 condition.** D173's per-peer recover stays, but a
    panic while the engine changes a pool (`HandleTx`, `HandleEntry`,
    `HandleLayer`, through their one `handling` guard) now fails the
    engine first: `engine.ErrFailed`, `Failed()` closed, `Err()` set. The
    engine then takes nothing more; reads still answer. The daemon stops
    the node on `Failed()`, logging why, and `Node.Close` and `Compact`
    leave the stores as written, never rewriting them from a possibly
    half-changed pool. A restart rebuilds from the stores, as before D173.
  - **Orange's proposal 1 (ORANGE-038).** A ledger reply takes, under
    the engine's lock, only each entry's `ledger.BodyRef` (the body if
    still in memory, or what to read it through) and its layer nonces;
    bodies are read back and encoded after the lock is released
    (`BodyRef.Get` needs no lock). Extension, whole-ledger, by-hash and
    parts replies all do this.
- **Why:** A pool left half changed by a panic and kept running could
  select on a state no full replay gives; stopping is what a crash did.
  A cold reply of many bodies read from disk held the engine's lock for
  tens of milliseconds (ORANGE-038).
- **Consensus:** None. What a reply holds is unchanged; only when bodies
  are read changes. Stopping on an internal fault is a lack of
  information until the restart.
- **Tier:** Engine, node, daemon, p2p.
  - `pkg/engine/failed_test.go`: `TestPanicMidChangeFailsTheEngine`.
  - The p2p serving tests run with bodies released (D172).

### D175. Items and undo outside a recent window (disk-backed state, step 2)

- **Decision:**
  - An entry of the selected ledger more than `recent_window` entries
    below the tip, whose body the store holds, is **cold**: its items
    (its transactions, without witnesses since D173) and its undo record
    are dropped from memory. It keeps its skeleton: hash, parent, height,
    weights, layers, its tids in the index, the count of its transactions
    and the mints it claims.
  - **No undo file.** Items come back from the body (`BodySource`). The
    undo record is recomputed: each input an entry spends is an output of
    the transaction that made it, which is on the selected ledger below
    it (an entry never spends what its own transactions make) and found
    through the tids index. So the plan's per-pool undo log is not
    needed, and a pool still keeps one open file.
  - **Switches.** A switch whose fork is below the window reads back the
    items and undo of every entry it reverts **before it changes
    anything**, and keeps them (those entries are now off the selected
    ledger, where items stay in memory). A view at an old anchor (an
    entry on a deep parent, a check of a branch) reverts cold entries on
    an overlay without keeping them. Nothing is refused for depth: a deep
    switch only reads the disk and is slower.
  - **A failed read** while the pool needs it panics with
    `ledger.ReadFault`; that fails the engine (D174), so the node stops
    and rebuilds from its stores. The panic can come after the pool
    already changed part way (Black, R29: `AddLayer` may have counted a
    layer, `AddEntry` may have inserted the entry), so the pool is not
    left untouched; what keeps the node safe is that a failed engine
    takes no more input, skips compaction and is rebuilt from the logs on
    restart (D174). A fault is never read as an invalid entry and the
    node never serves a selection made on partial data. In a read path
    (a query), the panic ends that query only. (Reworded in R30.)
  - **Node policy `recent_window`** (16 to 2^30, default 10,000), applied
    on reload. `bodies.cold` in `/v1/status` counts cold entries.
  - **Peer sync from disk** is D172 plus D174: replies read bodies back
    outside the engine's lock.
- **Why:** After D172 and ORANGE-038 the skeleton, about 0.9 KiB per
  transaction, was what still grew with history (ORANGE-038 proposal 3).
  Items and undo are most of it.
- **Consensus:** None. The same entries give the same selected ledger
  and state with any window: the recomputed undo is the record Apply
  made, and items are the body's transactions in its order. No depth
  limit. Checked by the random-history twin pool, now with a window of 2,
  where every seed exercises cold entries.
- **Tier:** Ledger, node policy, node.
  - `pkg/ledger/cold_test.go`: `TestDeepSwitchReadsBack`,
    `TestDeepSwitchReadFault`; `property_test.go` `runRandom`'s twin
    (window 2, required to go cold).
  - `pkg/node/bodies_test.go`: `TestColdEntries` (restart, compaction,
    an old payment from a cold entry).

### D176. Replace imports honour series_ceiling (GUI-030)

- **Decision:** A `-replace` import (`nodepolicy.Merge` with `Replace`)
  now keeps each series once, by id, and leaves out a series the node does
  not list yet, with its follow rules, when the node's own
  `series_ceiling` declines it, listing it in `declined` as a merge does.
  The ceiling is the node's, so a file cannot lift it by replacing it.
  (GUI Red's nit, leaving out `digest` from `-json` when nothing
  changes, is left for a round where the GUI changes with it: the GUI
  views e2e applies a no-op plan today.) A comment that said `poon init` writes
  `series_ceiling` is corrected: nothing writes it; the default stays off
  (the owner, 2026-11-04). GUI-029's ask is already met by the plan's
  `unbounded` list (D171), which the GUI shows; `defences` stays the list
  of setting lines.
- **Why:** Only the merge path checked the ceiling (GUI Red, GUI-030).
- **Consensus:** None. Which series a node adds is information.
- **Tier:** Node policy, CLI. `pkg/nodepolicy/replaceceiling_test.go`:
  `TestReplaceHonoursSeriesCeiling`.

### D177. Round 29 fixes: RED-085 and RED-086, and `poon status -counts` (BLUE-030)

- **Decision:**
  - **RED-085.** `PreverifyTx`, `PreverifyEntry`, `PreverifyPage` and
    `BuildEntryOn` took the engine lock with a bare `Lock`/`Unlock`. They
    now take it through `Engine.under`, which always releases it and, on a
    panic (a `ledger.ReadFault` on a cold entry), fails the engine as
    `handling` does (D174): `e.failed` is set, `Failed()` is closed, and
    the panic goes on to whoever recovers it (the p2p work loop closes
    that peer, D173; the HTTP server answers 500). The node then stops on
    `Failed()` without compacting, and `Node.Close` no longer hangs on
    `Err()`. Once the engine has failed they do nothing, and
    `BuildEntryOn` returns `ErrFailed`. A read fault on a path that changes
    nothing still means the log cannot be trusted, so stopping is right.
    These were every `e.mu.Lock()` in `engine.go` without a deferred
    unlock that reaches the ledger; the others read only the skeleton.
  - **RED-086.** An entry's view cost (`unitsOf`) now counts one unit for
    each distinct transaction its inputs spend from, besides one for the
    entry and one per transaction. A cold revert reads at most one body
    for each, so a merge of many inputs from many older entries costs what
    it reads. Nothing is refused: the revert budget only paces a sender
    and the entry still comes (D111, D116). An ordinary chain of one-input
    spends costs 3 units an entry where it cost 2, so the 200,000 a minute
    default paces such reverts about a third sooner; it is a setting, and
    a new default is for Grey and Orange to measure.
  - **`poon status -counts`** (GUI ORANGE-021): one row of totals per
    followed series (pools, entries, branches, pending, waiting, stored
    records) with the same notes (replay, bodies, file limit, policy
    changed), so a view that refreshes often does not print a row for
    every pool. The CLI adds the rows up, so the GUI does not (D84).
  - **Not carried:** Orange #212 (mempool only, no overlap) and Green
    #209 (no overlap).
- **Why:** D174 made a panic mid-change fail the engine, but only on the
  paths through `handling`; a panic on a read path left the lock held,
  which is worse than a crash. The view cost exists to charge what a
  revert costs, and D175 made a cold revert read maker bodies the cost
  did not count.
- **Consensus:** None. Failing the engine stops the node; it decides
  nothing. The view cost decides only when a peer's entry is checked,
  never whether it is valid.
- **Tier:** Engine, ledger, CLI.
  - `pkg/engine/blue030_test.go`: `TestColdReadFaultReleasesTheLock`
    (BuildEntryOn, PreverifyEntry, PreverifyPage; it hangs without the fix).
  - `pkg/ledger/blue030_test.go`: `TestColdRevertCostCountsMakers`.
  - `pkg/cli/blue030_test.go`: `TestStatusBySeries`.
  - `pkg/p2p/serve_test.go`: `TestDeepForkSpendsRevertBudget` counts three
    units a spend.

### D178. Pool snapshots and the sidecar index (disk-backed state, step 3)

- **Decision:**
  - **What a snapshot is.** Beside each pool log, `<index>.log.snap`
    holds the pool as the node runs it: every held entry's hash, parent,
    first-sighting order, counts, claimed mints, layers (hash and nonce)
    and, for the selected ledger, its tids; the unspent portions at the
    tip; the pending transactions; and the **sidecar index**, where in the
    log each held entry's record is. It holds no entry body. It ends with
    a SHA-256 of everything before it and is written to a temporary file,
    synced and renamed, so it is whole or absent.
  - **Start.** A node uses a snapshot only if all of these hold: the
    checksum (a torn or damaged file), the pool (a file swapped from
    another pool), the build that wrote it (an upgrade replays once, so
    it never trusts a pool an older build computed), and the log's tag
    (`store.Tag`: the offset it covers and the first and last 4 KiB
    before it, so a log compacted, cut short or replaced gives another
    tag). It then restores the skeleton (`ledger.Restore`), gives the
    pending transactions again through the normal checks, and replays
    only the records after the snapshot. Entries more than
    `recent_window` below the tip start cold (D175); the rest read their
    items back and recompute their undo. Every held entry is restored, at
    any depth. Anything else means a full replay, as before, and the
    reason is in `replay.snapshots_unused` and the log.
  - **Writing.** A clean stop writes one when the log grew since the
    last; each compaction removes the snapshot before it rewrites the log
    and writes a new one after, so a snapshot never outlives the log it
    describes; a running node writes one every `snapshot_every` records
    (node policy, 1,000 to 2^30, default 50,000, in place), gathered under
    the node's lock and written to disk outside it. `no_snapshots` turns
    them off. A pool whose newest body is not written yet is skipped
    until the next one.
  - **Trust and `-reverify`** (the owner, 2026-11-05: trust the node's own
    snapshot, with a flag to check everything).
    `poon node -reverify` ignores the snapshots on that start, replays
    every log whole, and where a snapshot covered the whole log compares
    the pool the replay built with the snapshot's fingerprint
    (`ledger.Pool.Fingerprint`), reporting `reverified` and
    `reverify_differed` in `/v1/status` and `poon doctor`. A difference
    would be a bug; the node runs on the replay.
  - **Disk errors.** A body that fails to read back marks its pool
    damaged: its snapshot is removed and none is written. An engine that
    failed (D174) removes every snapshot at Close. So the next start
    replays the logs whole and cuts a damaged log at its first bad record,
    which peers then refill, rather than skipping the damage inside a
    snapshot's span. A body that fails to read during a restore makes the
    snapshot unusable, not the node.
  - **Compaction renumbers first sightings.** After a compaction the
    running pool takes the first-sighting order a replay of the new log
    gives it (`Pool.Renumber`: the selected ledger first, then the rest as
    they were, which is the order the compaction writes). Before this, a
    restart after a compaction could break a later tie between an
    off-chain entry and a formerly selected one the other way from the
    running node. Ties are broken by first sighting, which is local
    information, so this changes no rule; it makes restart and running
    agree, and the snapshot differential found it.
  - **The sidecar index** is the snapshot's index section, so it is built
    now rather than deferred: a start from a snapshot reads no record the
    snapshot covers. The plan's separate index file is not needed.
  - **Status and doctor.** `/v1/status` and `poon status -counts` carry
    `snapshots` (pools, missing, the oldest's age, the most records a
    start would replay, bytes, `snapshot_every`); `replay` gains
    `snapshots`, `snapshot_records`, `snapshots_unused`. `poon doctor` adds
    a `snapshots` check.
- **Why:** the owner's priority (2026-11-04): disk-backed state, thinking
  long term. A start replayed and re-checked every record. Measured on 4
  cores, 20,000 entries with one transaction each (Ed25519): 0.60 s
  replaying, 0.10 s from the snapshot (about half of that reads back the
  10,000 recent bodies). With post-quantum witnesses, which cost more to
  check, the gap grows, since a snapshot start checks no witness the
  snapshot covers.
- **Consensus:** None. A snapshot is the node's own data, never sent or
  taken from a peer, and restores the pool the node had: the same
  entries, weights, selected ledger and state. Nothing is refused and no
  depth is limited. Checked by:
  - the random-history twin (window 2, bodies on disk), now restored from
    its snapshot every 37 steps and then run on against the in-memory
    pool, comparing switches, tips, weights and state after every step,
    with fingerprints equal at each restore;
  - node tests where a start from the snapshot, and from an older
    snapshot plus the records after it, build exactly the pool a full
    replay builds (fingerprint, status, holdings, pending), before and
    after a compaction.
- **Tier:** Ledger, engine, store, node, node policy, RPC, CLI.
  - `pkg/ledger/snapshot.go`; `snapshot_test.go`: `TestRestoreRefuses`,
    `TestRestoreAnyWindow`; `property_test.go` restores the twin.
  - `pkg/node/snapshot.go`; `snapshot_test.go`: `TestSnapshotStart`,
    `TestSnapshotAfterCompaction`, `TestSnapshotFaults` (torn, damaged,
    trailing bytes, another node's, not a snapshot),
    `TestSnapshotEvery`, `TestSnapshotOtherBuild`,
    `TestSnapshotDroppedOnDamage`.
  - `pkg/store`: `OpenFuncAt`, `Tag`, `Log.Size`; `snapshot_test.go`:
    `TestOpenFuncAtAndTag`.
- **Not built:** repairing a damaged body in place, by fetching it again
  from peers while the node runs. Today the node stops on a fault during
  a change, and serves without it on a read path, and the restart repairs
  it. In-place repair needs a fetch-by-hash path into the log and its own
  fault tests; it is proposed for a later round.

### D179. `builtin` in `poon status -counts` (GUI-GREEN-056)

- **Decision:** Each row of `poon status -counts` carries `builtin`, as
  `poon series followed` does (`"reserve"` for the default series), so the
  GUI can name the series rather than show only its hash.
- **Why:** GUI Green, R30B (PR #217).
- **Consensus:** None. Display only.
- **Tier:** CLI. `pkg/cli/blue030_test.go`: `TestStatusBySeriesBuiltin`.

### D180. No digest for an import that changes nothing (GUI Red's R29 nit)

- **Decision:** `poon policy import -json` and `poon settings import -json`
  leave out `digest` when no plan changes anything, as the text preview
  already did (GREEN-043). The GUI, since GUI R30 (#220), says "Nothing to
  apply" for such a preview and offers no Apply.
- **Why:** A digest pins an apply to what was previewed; with nothing to
  apply it only invited one. Held from D176 until the GUI changed with it.
- **Consensus:** None. Output only.
- **Tier:** CLI. `pkg/cli/policyport_test.go`:
  `TestPolicyImportNoOpHasNoDigest`.

### D181. Round 30 fixes: RED-087, RED-088 and RED-089 (BLUE-031)

- **Decision:**
  - **RED-087.** A snapshot's build id now names the release:
    the program name, `snap<N>`, the version and the commit, then the
    module version and VCS
    revision when the binary records them. The cli package hands its
    `Version` and `Commit` (set by `-X` in `scripts/release.sh`, which
    builds with `-buildvcs=false`) to the node with `node.SetRelease` at
    init. A dirty tree adds a hash of the executable, so two dirty builds
    of one commit differ. `snapshotSemantics` (now 1) is bumped by hand in
    the same commit as any change to what a pool is or what a snapshot
    holds, even one that leaves the file format alone, as a second guard.
  - **RED-088.** After `Engine.Restore` every start compares the restored
    pool's fingerprint with the header's. On a difference the snapshot is
    not used (`snapshots_unused` says why), and the log is replayed whole.
    So every start is a differential of `Restore` against `Snapshot`.
    With `-reverify` comparing a full replay with the same fingerprint,
    the two together compare a replay with what the snapshot restores.
    Under `-reverify`, a pool whose snapshot does not reach the end of the
    log is listed in `reverify_not_compared`, and `poon doctor` warns,
    never "ok". Red's other option, replaying up to the snapshot's offset,
    is not built.
  - **RED-089.** `<index>.log.snap.tmp` is removed when its log is
    opened, whatever the policy, and counted in `snapshot_tmp_removed`;
    `poon doctor`'s `snapshots` check names it.
  - **GREEN-055 (#224) is carried:** it changes the same `-reverify` code.
- **Why:** D178's guard against a pool an older build computed relied on
  a build id that every release build shared, and its full check compared
  against the writer, never the reader. A pool the new code would not
  build from the log is nodes with the same information disagreeing, so
  the guard has to hold for real.
- **Consensus:** None. A snapshot is a cache of what the log builds; not
  using one only costs a replay.
- **Tier:** Node, CLI.
  - `pkg/node/blue031_test.go`: `TestBuildIDNamesTheRelease`,
    `TestSnapshotRestoreIsChecked` (fails without the check),
    `TestReverifyBehindTheLogIsReported`, `TestSnapshotTmpRemoved`.
  - `pkg/cli/blue031_test.go`: `TestSnapshotsCheckNotComparedAndTmp`.

### D182. Round 31: ORANGE-040 adopted in part, and opt-in port mapping

- **Merged first:** Blue's #226 (D181, carrying Green's #224), Red's #223,
  Orange's #225 (ORANGE-040, measurements) and Black's #227 (Round 30
  review: everything clear).
- **Decision (ORANGE-040):**
  - **Proposal 1, in part.** Gathering a snapshot now walks the ledger
    nodes' transactions once (`Ledger.SnapshotPrint`) and computes the
    header fingerprint from that same pass, rather than two `tidsByNode`
    passes (Orange measured each at about 42% of the lock hold). The
    header fingerprint is kept: Blue's per-start check (RED-088, D181)
    compares a restored pool with it, and Black cleared keeping that
    check. Dropping the fingerprint, as the proposal asked, would have
    lost it.
  - **Proposal 2.** A pool's snapshot is due after
    `max(snapshot_every, records in its log / 10)` new records
    (`snapshotDue`), so a large pool is gathered less often while a small
    one keeps `snapshot_every`. `poon status` shows `snapshots.due`, and
    `poon doctor` measures "behind" against the larger of the two.
  - **Proposal 3** (gather outside the node lock) is not built yet.
- **Decision (port mapping, Source Red's recommendation, approved by
  the owner for Round 31):**
  - `p2p.port_map` is **off by default**. `auto` tries PCP (RFC 6887),
    then NAT-PMP (RFC 6886), then UPnP IGD. `pcp`, `natpmp` or `upnp`
    names one. `p2p.port_map_gateway` names the router's IP address. When
    it is empty, the default route's gateway is found on Linux only.
    `p2p.port_map_seconds` is the lease asked for, from 120 to 86,400
    seconds, 3,600 by default, applied on reload. `poon init -port-map`
    sets the mode.
  - **Only the gateway is spoken to.**
    - PCP and NAT-PMP use a UDP socket connected to the gateway's
      port 5351, so nothing else can answer. A PCP reply must carry the
      request's nonce.
    - A UPnP search answer must come from the gateway's address. Its
      description URL, `URLBase` and control URL must be plain `http`
      on the gateway's own IP; a host name is refused.
    - HTTP uses no proxy and follows no redirect.
    - Every reply is capped at 64 KiB. Each method waits at most
      3 seconds, resending at 250 ms, 500 ms and 1 s.
  - **Lease and renewal.** A mapping is renewed at half the lifetime the
    router granted, and removed at a clean stop.
    - A UPnP router that grants only permanent leases (error 725) gets
      a lease of 0. That mapping is removed at a clean stop and lasts
      past a crash.
  - **The advertised address comes from the router, never from peers.**
    1. The external address the router reports must be public, unless
       `allow_local_peers` is on. A carrier-grade NAT address is refused.
    2. The node then dials it and must get its own hello back (its own
       node id) before it offers the address to peers.
    3. If the dial does not come back, the mapping is removed and nothing
       is advertised. Many routers cannot loop a connection back;
       `poon doctor` then names the address to set by hand.
    4. A new external address on renewal is confirmed again before use.
    5. A `p2p.advertise` set by hand always wins, and then no mapping is
       asked for.
  - **Limits stay as they are.** Inbound connections keep every cap they
    had: `max_inbound`, the per-range book and verified limits, and the
    tracker.
  - **Machine-local.** `p2p.port_map` and `p2p.port_map_gateway` are
    machine-local (`MachineLocal`). A shared policy or settings file
    therefore never opens a port on another machine. `-full` carries
    them.
  - **Reporting.** `GET /v1/status` and `poon status` show `port_map`:
    its mode, state, method, the router's address, the advertised
    address, the lease and any error. `poon doctor` adds a `port-map`
    check when the policy asks for one.
- **Why:** Before this, a node behind a home router could make only
  outbound connections unless its owner forwarded a port by hand. Red's
  review found the risks: a router or LAN host lying about the address,
  UPnP URLs pointing elsewhere (SSRF), and peers steering what a node
  advertises. Mapping is opt-in because it has a privacy cost: peers
  learn the network's public address and that a node runs there, and the
  open port can be scanned.
- **Consensus:** None. Port mapping is node policy. It changes only
  whether other nodes can dial this one, which is information reaching
  a node, never which ledger is valid.
- **Tier:** p2p, node policy, CLI.
  - `pkg/portmap/portmap_test.go`: PCP map, renew and unmap, foreign
    nonce, refusal, NAT-PMP fallback, silent gateway, cancel, short
    replies, UPnP map and unmap, permanent-only leases, eleven ways off
    the gateway, oversized and redirected, the route table.
  - `pkg/p2p/portmap_test.go`: confirmed, advertised, renewed and removed;
    another node's address unconfirmed; not public; retry; a manual
    advertise wins; off by default.
  - `pkg/nodepolicy/portmap_test.go`; `pkg/cli/portmap_doctor_test.go`.

### D183. Round 31 fixes: RED-090, RED-091 and RED-092 (BLUE-032)

- **Decision:**
  - **RED-090.** The dial-back now proves it reached this node's own
    listener. `confirmSelf` puts a fresh random 128-bit token in the
    hello it sends (`Agent` is `poon-self-check/` and the token in hex, so
    the wire format is unchanged). The listener's handshake, on an
    inbound hello with this node's own id, records a token `confirmSelf`
    is waiting on (`sawSelfProbe`). Only that record confirms the
    address. The far end's answer is not trusted: it can only end the
    wait early with a failure (another node's hello, or a closed
    connection). An echo server or a copy of the node's hello therefore
    confirms nothing. This replaces D182's "must get its own hello back".
    One case stays: a host that relays the connection to this node's real
    listener passes. Connections to that address do reach this node, so
    the address works for peers, and a relay sees no more than the router
    already can.
  - **RED-091.** A failed request leaves nothing at the router:
    - UPnP asks for the external address before `AddPortMapping`, so that
      failing makes nothing.
    - A PCP reply that grants an address the node cannot use (not IPv4,
      or port 0) is removed with the same nonce.
    - A request whose answer was not read gets a short best-effort
      removal with its own context, at most 1 s. That covers the caller's
      context ending, and a UPnP call whose connection failed.
    - A renewal's mapping stays the caller's to remove, as before. Since
      each method cleans up after itself, `auto` moves to the next method
      with nothing left behind.
    - `exchange` now reports the caller's deadline as
      `context.DeadlineExceeded` rather than "no answer", so a cut-short
      wait is told apart from a silent router.
  - **RED-092.**
    - The renewal comes at half of the granted lifetime or of
      `p2p.port_map_seconds`, whichever is shorter (`renewAfter`), and
      never sooner than 30 s. A lifetime of 0 (until removed) counts as
      the lease.
    - A granted lifetime of 30 s or less is refused (`failed`, removed,
      not advertised), since it would lapse before the renewal.
    - A PCP reply with lifetime 0 is refused: in PCP that means no
      mapping.
    - The dial-back's dial, write and wait all end with the run's
      context, so a stop no longer waits up to 10 s.
  - **GREEN-056 (#234) is carried:** it changes the same `portmap.go`.
- **Why:** D182 relies on the dial-back to keep a router's claim from
  becoming the address peers are told. The old check compared the answer
  with a value the node had just sent, so a lying router or a forged
  NAT-PMP reply could steer peers to an address it controls. A mapping
  left after a failure is an open port the owner did not agree to. With
  a permanent UPnP lease, it stays until someone removes it.
- **Consensus:** None. Port mapping is node policy. It decides what a
  node tells peers about itself, never which ledger is valid.
- **Tier:** p2p, portmap.
  - `pkg/p2p/blue032_test.go`:
    - `TestBlue032DialBackNeedsOwnListener`, against an echo server and
      a copied hello.
    - `TestBlue032StopDoesNotWaitOnSilentDialBack`.
    - `TestBlue032ShortLifetimeRefused`.
    - `TestBlue032RenewalCappedByLease`.
  - `pkg/portmap/blue032_test.go`:
    - `TestBlue032UPnPExternalFailsLeavesNoMapping`, Red's router.
    - `TestBlue032UPnPCancelRemoves`.
    - `TestBlue032PCPUnusableRemoved`, Red's IPv6 answer.
    - `TestBlue032PCPLifetimeZeroRefused`.
    - `TestBlue032CancelSendsRemoval`, for PCP and NAT-PMP.
  - Each test fails on the code before the fix.

### D184. Round 32: a count of unused snapshots, unknown settings kept, the release in status

- **Merged first:** Blue's #238 (D183, carrying Green's #234), Red's #233,
  Orange's #235 (ORANGE-041, measurements), Black's #239 (Round 31
  review: all clear) and White's charter #241, which adds White to Part D
  beside Black (AGENTS.md "White reviews (Part D)") and lists WHITE-001
  (first public release plan) and WHITE-002 (version and features
  between peers) as proposed. Neither proposal is decided here.
- **Decision:**
  - **GUI ORANGE-023.** `replay.snapshots_unused` and
    `replay.reverify_not_compared` in `GET /v1/status` and `poon status`
    carry at most `node.MaxReasons` (8) reasons. New
    `snapshots_unused_count` and `reverify_not_compared_count` give the
    whole number. The node's start log names every pool with its reason,
    as before, and `poon doctor` counts all of them and says the rest are
    in the start log. Black's condition (doctor or the start log still
    lists each pool) holds.
  - **W-1.** `nodepolicy.Load` keeps the settings in `node.json` that
    this release has no field for, and `Save` writes them back. That
    covers the top level and inside objects at any depth, but not inside
    list entries (a series, a follow, a grind job). So going back a
    release and changing a setting no longer drops what the newer release
    set. The node warns once at start, naming them. Exports and bundles
    carry only what this release knows. A file holding unknown settings
    is written with its keys in sorted order.
  - **W-10.** `GET /v1/status` and `poon status` (with `-counts`) carry
    `release`: the `version` and `commit` that `node.SetRelease`
    records, the same ones `poon version` prints. GUI/White decides what
    the GUI does on a mismatch.
  - **Not taken this round:**
    - ORANGE-041 proposal 1 (a parallel fingerprint by sections). If it
      is taken later, it follows Black's terms in ROUND-31.md.
    - Proposal 2 (PCP and NAT-PMP sent together under `auto`).
    - WHITE-002 step 1 (`poon/VERSION` in the hello Agent). It tells every
      peer the exact release, so it waits for White's and Black's review
      of the whole proposal.
    - Green's idea of a command to set `p2p.port_map` or `p2p.advertise`
      on an existing node.
- **Why:**
  - After an upgrade, every pool's snapshot is unused once. Listing them
    all made a 5 s status answer 1.3 MB at 8,192 pools.
  - A rollback that saves should lose nothing. White's rule is that going
    back one release loses nothing that cannot be fetched again.
  - A front end needs to know which release it talks to.
- **Consensus:** None.
- **Tier:** Node, node policy, RPC, CLI.
  - `pkg/node/reasons_internal_test.go`: `TestReplayedCapsReasons`,
    `TestRunningRelease`.
  - `pkg/nodepolicy/unknown_test.go`: `TestUnknownSettingsSurviveSave`.
  - `pkg/cli/blue031_test.go`: `TestSnapshotsCheckCountsCutReasons`.
  - `pkg/rpc/rpc_test.go`: the status reply names the release.

### D185. Round 32 fixes: RED-093 to RED-096 (BLUE-033), with ORANGE-042, GREEN-057 and GUI ORANGE-024

- **Decision:**
  - **RED-093.** A key in node.json is known when `encoding/json` would
    fill a field from it: the exact name, or else a name equal under
    Unicode case folding (`strings.EqualFold`, the decoder's own rule;
    `fieldFor`). Such a key is never kept as unknown. `Load` applies it,
    as the decoder always did. `Save` writes the setting under its own
    name and drops the other spelling, so a setting the owner turned off
    stays off, and a lookalike key cannot override the real one.
    - `FoldedSettings` names these keys, and the node and `poon doctor`
      warn.
    - When kept settings go back in, none is written beside a key that
      folds to its name (`holdsFolded`).
    - Red's other option, refusing such a file, is not taken: it would
      stop a node from starting over a spelling.
  - **RED-094.** Limits on what `Load` keeps:
    - at most 256 settings (`MaxKeptSettings`);
    - each value at most 64 KiB compacted (`MaxKeptBytes`);
    - each value at most 64 levels deep (`MaxKeptDepth`).

    A setting over a limit is not kept. `UnknownDropped` names it with the
    limit, and the start warning and doctor say the next save drops it.
    `Save` writes kept values compacted on one line: it puts in marker
    strings with a random part, indents, then replaces the markers in one
    pass. Red's 9,990-deep file now stays its size. `GET /v1/status`
    caches node.json and loads it again only when the file is replaced or
    its size or modification time changes. A cap on node.json's size is
    not taken: variable series releases are kept in node.json, so a
    legitimate file can be large.
  - **RED-095.** ORANGE-042 (#249, merged in) already inserts every kept
    setting in one pass. Start warnings name the first ten settings with
    a count (`NameSome`); doctor names the first twenty.
  - **RED-096.** `Merge` keeps the local node's kept settings, so an
    import that saves loses none. `clone` copies the dropped and folded
    lists too.
  - **GUI ORANGE-024.** The set of variable series ids in `pkg/series` is
    a `sync.Map` grown in place, with an atomic flag for the empty fast
    path, in place of a map copied whole on each add. It holds the same
    ids, and reads still take no lock.
  - **GREEN-057 (#247) is carried:** it changes the same `unknown.go`.
    The folded keys are added to its doctor checks.
- **Why:** W-1 (D184) keeps what a newer release wrote, but deciding
  "unknown" by exact name made a key the decoder applied also count as
  unknown. A routine save then wrote it back and revived a setting the
  owner had turned off, `rpc.allow_remote` included. Keeping values
  without limits let a small crafted file grow without bound on save.
- **For White:** a newer release's settings over the limits are lost on
  a save by this release. The limits are far above what one release adds
  (W-1's case is a handful of settings), and the start warning names
  what will be dropped. A folded key is saved under the setting's own
  name, which every release reads the same way.
- **Consensus:** None. node.json is node policy.
- **Tier:** Node policy, RPC, series.
  - `pkg/nodepolicy/blue033_test.go`:
    - `TestBlue033FoldedKeyIsTheSetting`, Red's `ALLOW_REMOTE`.
    - `TestBlue033UnicodeFoldedKey`, Red's `liſten`.
    - `TestBlue033KeptCompacted`.
    - `TestBlue033KeptLimits`, Red's 9,990-deep value, 64 KiB and 266
      settings.
    - `TestBlue033ImportKeepsUnknown`.
  - `pkg/rpc/blue033_internal_test.go`: `TestBlue033StatusCachesPolicy`.
  - `pkg/series/blue033_internal_test.go`:
    `TestBlue033VariableSetGrowsInPlace` and a benchmark.
  - The nodepolicy tests fail on the code before the fix.

### D186. Round 33: release and features in the hello, extension lists on hello, ping and pong (WHITE-002 as revised)

- **Merged first:** Blue's #251 (D185, carrying Green's #247 and
  Orange's #249), Red's #246, White's #252 (WHITE-002 revised) and
  Black's #253 (Round 32 review).
- **Decision (the owner, 2026-11-05: "hello only, both extensible"):** since
  nothing is released, the wire layout changes now, and is frozen as wire
  version 1 from the first public tag.
  - The hello is now `U16 version ∥ NodeID ∥ VarBytes agent ∥ VarBytes
    release ∥ U8 n ∥ n features ∥ U8 m ∥ m extensions`. A feature is
    `VarBytes name ∥ U16 ver`, sorted by name with no repeats; an
    extension is `U16 tag ∥ VarBytes value`, tags strictly increasing.
    Ping and pong end with the same extension list. It is sent once per
    connection, in the hello, never in every ping.
  - Limits: release at most 64 printable bytes; at most 64 features, of
    names at most 32 bytes (`a-z`, `0-9`, `-`); at most 32 extensions of
    at most 1 KiB each. Trailing bytes after the lists are refused.
  - Feature names and extension tags are registered in `pkg/wire`
    (`hello.go`) and never reused. Registered now: `layers-from`,
    `many-layers`, `parts`, `release`. No extension tag is registered.
  - `p2p.announce_version` (machine-local): `""` or `release` sends the
    running release; `none` sends an empty release. The features list is
    always sent.
  - `poon peers` shows each connected peer's `release` and
    `claimed_features`; `poon peers -counts` counts peers by release.
- **Black's terms (#253), all kept:**
  1. Only the wire half of D76 is amended. Byte form v1,
     `TestByteFormV1Frozen` and the Round 24 and 25 cross-version vectors
     are untouched.
  2. Release, features and extensions are for display and optional
     extras only. They never affect validity, weight, selection, scoring,
     refusal, the peer book's or tracker's standing, or chasing.
  3. The protocol 1 baseline stays forever, and nothing is gated by a
     feature (`TestHeavierWhateverTheHelloClaims`).
  4. An unknown feature or tag is skipped. A malformed hello, ping or
     pong closes only that connection, with no lasting offence.
  5. Builds before this change cannot talk to builds after it. That is
     acceptable only because nothing is released.
  6. Names and tags are registered and never reused, and the decoders
     are fuzzed (`FuzzBodies` seeds).
  7. No peer is refused or ranked by its release or features.
- **Why:** a node should be able to tell which release a peer runs and
  what it supports, without a consensus change, and a later release must
  be able to add fields that older ones skip.
- **Consensus:** None. Wire layout only; byte forms and every verdict
  are unchanged.
- **Tier:** Protocol (wire), P2P, node policy, RPC.
  - `pkg/wire/hello_test.go`: `TestHelloReleaseFeaturesExt`,
    `TestHelloMalformed` (the old layout and trailing bytes refused).
  - `pkg/p2p/hello_features_test.go`: `TestHeavierWhateverTheHelloClaims`.
  - `pkg/nodepolicy/announce_test.go`: `TestAnnounceVersion`.

### D187. Round 33: default ports 7336 and 7337, written by `poon init`, and the alpha version

- **Decision (the owner, 2026-11-05):**
  - The local command port is `127.0.0.1:7336` and the peer port `:7337`,
    in place of 8645 and 8646 (which other applications use).
  - `poon init` writes both into a new `node.json` when `-listen` and
    `-p2p` are not given (White's W-7), so a later change of default
    never moves an existing node.
  - `poon version` says `0.1.0-alpha.1-dev` until the first tag,
    `v0.1.0-alpha.1`.
  - `release.yml` marks a tag with a `-` (alpha, beta, rc) as a
    pre-release.
  - White's W-12 (a total cap on kept unknown settings) is not taken
    now. D185's per-setting limits (256 settings of 64 KiB) already bound
    a saved file; it is listed for a later round.
  - White's W-11 is a rule in AGENTS.md: a new setting goes in an object,
    never as a new field in a list entry, because list entries lose
    unknown fields on a rollback save.
  - The registry URL default waits for the owner's website.
- **Consensus:** None.
- **Tier:** Node policy, CLI, release.
  - `pkg/cli/initports_test.go`: `TestInitWritesPorts`.

### D188. Round 33: ledger export and import, every import fully checked

- **Decision (the owner, 2026-11-05: "Yes"; "All imports should still be
  verified"):**
  - `poon ledger export -pool K [-series ID] [-from H] [-to H] [-out
    FILE]` writes a stretch of the pool's selected ledger, oldest first,
    as a JSON ledger file (`"kind": "poon ledger"`, format 1). The header
    gives the series, pool, range, height, tip and weight. Each entry
    has its height, hash, parent, transaction and layer counts, and
    `item`: the entry's byte form with its layer nonces, base64, exactly
    as a peer sends it. It is read page by page (`GET
    /v1/ledger/export`, at most 256 entries or 8 MiB a page), and the
    export stops if the node switches ledgers part way.
  - `poon ledger import FILE|-` sends the items in batches (`POST
    /v1/ledger/import`). The node puts every entry and layer through the
    same checks as an entry a peer sent when asked
    (`engine.Requested`): nothing in the file is trusted and there is no
    path that skips a check. An entry whose parent the node lacks is
    refused, so a range imports only where the node's ledger already
    reaches. Imported data is not forwarded, as for requested data. The
    reply counts entries and layers kept and already held, and lists each
    refused item with why.
  - Both are refused in view-only mode. The GUI form comes in GUI Round
    33.
- **Why:** to carry a ledger, or part of one, to another node, keep a
  checkable copy, or seed a node without the network. Requested origin
  is the full check with no forwarding.
- **Consensus:** None. The import runs the existing checks.
- **Tier:** Watch, node, RPC, CLI.
  - `pkg/watch/export_test.go`: `TestExportPagesAndImports` (paging,
    ranges, refused items, a whole import).
  - `pkg/cli/ledgerport_test.go`: `TestLedgerExportImport` (two nodes,
    import twice, a changed item, a range whose parent is missing,
    view-only).

### D189. Round 33 fixes: RED-097, RED-098, RED-099 and GUI-031 (BLUE-034), with ORANGE-043 and GREEN-058

- **Decision:**
  - **RED-097.** `poon ledger export` asks for every page after the first
    only up to the header's `to`.
    - Each later page must start at the next height and carry on from
      the last entry written. An empty page after one that promised more
      is a switch.
    - At the end, the last entry must be at the header's `to`, and when
      the export runs to the tip, its hash must be the header's tip.
    - Otherwise the export fails with "the node switched ledgers during
      the export; run it again", and `-out` writes nothing.
    - A ledger that only grows during the export is not a switch, since
      the file holds what its header says.
  - **RED-098.**
    - ORANGE-043 (#265, merged in) streams the file in the command, which
      also covers GUI ORANGE-027. Batches are 256 items, or 8 MiB
      (`rpc.MaxImportBatchBytes`) past the first item.
    - The node reads `POST /v1/ledger/import` item by item
      (`decodeImport`). It refuses a call once it passes 256 items, or
      once the items after the first pass 8 MiB.
    - The first item keeps no size bound, as an entry has none (D144). So
      a call holds at most one batch plus one item, and an entry of any
      size can still be imported alone. Unknown fields and trailing
      values are refused, as before.
    - `poon ledger import -dry-run` sends nothing and needs no node. It
      checks that each item decodes and matches its summary (parent,
      transaction count, and hash when node.json knows the series), that
      the items chain at consecutive heights, and that the last one is
      the header's `to` and tip. It lists at most 20 problems with a
      count and exits non-zero on any.
  - **RED-099.** D186's terms stand: builds from before D186 cannot
    connect, and nothing is released. Red's option of a decoder that
    takes the old short hello is not taken, because D186 and
    `TestHelloMalformed` refuse the old layout on purpose. What changes:
    - `DecodeHello` names the old layout with `wire.ErrOldHello`, which
      says the other build must be upgraded. A tester's log then explains
      the closed connection.
    - The release notes (CHANGELOG) say these builds do not connect.
  - **GUI-031.**
    - `importLedger` checks the command's context before each batch, so
      a stop ends an import at the next batch.
    - On an error or a stop after a batch was kept, `poon ledger import`
      prints its reply (`LedgerImportReply`: the totals so far, `sent`
      and `stopped`) and exits non-zero. The GUI can draw the partial
      summary from it.
    - GREEN-058's message no longer claims a total, since the file is
      read as it streams.
  - **GREEN-058 (#259) is carried:** it changes the same `ledgerport.go`.
- **Why:**
  - A quietly short backup is worse than a failed one.
  - A call or a file of any size should not be held whole.
  - An import that changed the selected ledger must say so, even when it
    fails later.
- **Consensus:** None. These are tools and RPC limits. No entry is
  refused by size, and every imported entry is checked as from a peer.
- **Tier:** CLI, RPC, wire.
  - `pkg/cli/blue034_test.go`:
    - `TestBlue034ExportEndsWhereItsHeaderSays`
    - `TestBlue034ImportReportsWhatWasKept`
    - `TestBlue034ImportPrintsPartialTotals`
    - `TestBlue034DryRun`
  - `pkg/rpc/blue034_internal_test.go`: `TestBlue034ImportCallBounded`.
  - `pkg/wire/blue034_test.go`: `TestBlue034OldHelloNamed`.

### D190. Round 34: ports 7732 and 7733, wider hello limits, `poon-ledger`, no offence for bad extras

- **Merged first:** Blue's #266 (BLUE-034, D189, carrying Green's #259
  and Orange's #265, ORANGE-043), Red's #257 (RED-097 to RED-099),
  White's #267 (Round 33 review: all compatible) and Black's #268 (Round
  33 review: nine clear, one clear with a condition).
- **Decision:**
  - **Ports (the owner, 2026-11-05 21:36; W-16).** The default local command
    port is `127.0.0.1:7732` and the peer port `:7733`, in place of 7336
    and 7337 (D187). `poon init` still writes them into a new node.json.
    Nothing is released, so no node moves.
  - **W-14.** `wire.MaxExtValue` is 64 KiB (was 1 KiB) and
    `wire.MaxFeatures` 255 (was 64, the most a `U8` count says), so a
    post-quantum key or signature (ML-DSA-65 signature 3,309 B,
    SLH-DSA signatures tens of KiB) can ride in a later extension.
    The hello is already read under `MaxFrame`, so this adds no new
    exposure. These limits and the release's characters are frozen with
    wire version 1 at the first tag (W-17).
  - **Orange's proposal (ORANGE-043).** No extension tag is registered,
    so the node keeps none of a peer's hello extensions for the life of
    the connection (`theirs.Ext = nil`). With W-14, keeping them could
    have held 2 MiB a connection.
  - **W-15.** A ledger file's kind is `poon-ledger` (was `poon ledger`),
    like `poon-peers` and `poon-node-policies`. Nothing is released, so no
    old name is read.
  - **Black's condition on D186 term 4.** A failure inside the release,
    features or extensions list of a hello, ping or pong is
    `wire.ErrBadExtras` (which also wraps `ErrMalformed`). It ends that
    connection only, with no lasting offence. Any other malformation of
    a ping or pong (a short body, trailing bytes, a bad contact) is still
    an `InvalidMessage` offence, as for every message. D186 term 4 reads
    that way from now on.
  - `gui/e2e/parity.mjs` lists `poon ledger import -dry-run` as left out
    until GUI Round 34 adds it.
  - W-12 (a total cap on kept settings) stays deferred.
- **Why:** the owner's ports; limits frozen at the tag must leave room for
  post-quantum fields; a later release may fill the lists in a way an
  older one refuses, which must not count against the peer.
- **Consensus:** None. Wire limits, node policy defaults and file names.
- **Tier:** Wire, P2P, node policy, CLI.
  - `pkg/wire/hello_test.go`: `TestBadExtrasMarked`.
  - `pkg/p2p/extras_test.go`: `TestExtrasAtTheLimitsNoOffence` (a hello
    with the longest release, 255 unknown features and 32 unknown 64 KiB
    extensions, and a ping at the same limit, are answered with no
    offence; a ping with its tags out of order ends the connection with
    no offence).

### D191. Round 34 fixes: hello frames bounded and capped, queues bounded in bytes, import reads bounded (BLUE-035)

- **Merged first:** Green's #277 (GREEN-059: the release line names a dev
  build's commit, `-dry-run` notes an unfollowed pool, help text).
  Orange's #276 (ORANGE-044, measurements and proposals) is docs only and
  is not merged here.
- **Decision:**
  - **RED-100.** `wire.ReadFrame` grows its buffer as the bytes arrive
    (64 KiB, doubling), so a declared size costs nothing until it is
    sent. The hello is read under `wire.MaxHelloFrame` (3 MiB; D190's
    longest hello is about 2.1 MiB), in `handshake` and in the self
    check. Accepted connections still saying hello are counted
    (`Host.helloing`), and while `MaxInbound` of them are, a new one is
    closed at once. That is ORANGE-044 P1's count; the per-address
    handshake cap is left for Grey, Black and White.
  - **RED-103, in part.** Each inbox queue is bounded in bytes too
    (`Config.QueueBytes`, default 32 MiB, so 128 MiB across the four),
    besides 1024 messages; over either a new message is dropped, but an
    empty queue always takes one, so no message is too large to handle
    (ORANGE-044 P2's byte cap). A separate discovery frame limit is not
    taken: D190 tests that a 2 MiB ping at the limits is answered with no
    offence (`TestExtrasAtTheLimitsNoOffence`), so that is for Black and
    White. ORANGE-044 P3 and P4 are left for Grey.
  - **RED-101.** `decodeImport` reads through a counting reader that,
    once the first item is read, stops at the batch bound's base64 length
    plus 64 KiB, so a later item over 8 MiB is refused as it is read.
  - **RED-102.** `readLedgerFile` takes only format 1's header keys, each
    read under 4 KiB (`MaxLedgerHeaderValue`) and each once; `entries`
    also once. Entries before the naming fields are spooled to a
    temporary file one at a time and given after the header, so a file
    whose keys a tool sorted still imports and is never held whole.
- **Why:** memory a peer or a file can make the node hold must follow
  what it sends and be bounded before it is read.
- **Consensus:** None. Frame and queue limits and tool input checks. No
  entry is refused by size; a message dropped from a full queue is asked
  for again as before; every ledger is still accepted.
- **Tier:** Wire, P2P, RPC, CLI.
  - `pkg/wire/blue035_test.go`: `TestBlue035FrameMemoryFollowsBytes`.
  - `pkg/p2p/blue035_test.go`: `TestBlue035HelloBoundAndCap`.
  - `pkg/p2p/blue035_internal_test.go`: `TestBlue035InboxBoundInBytes`.
  - `pkg/rpc/blue035_internal_test.go`: `TestBlue035ImportReadStops`.
  - `pkg/cli/blue035_test.go`: `TestBlue035LedgerHeaderBounded`.

### D192. Round 35: White's frozen limits and signing steps, the empty token, neutral default-series wording, the "poon" name in one place

- **Merged first:** Blue's #280 (BLUE-035, D191, with Green's #277),
  Red's #275, Orange's #276 (ORANGE-044, docs), White's #281 and Black's
  #282 (Round 34 Part D reviews).
- **Decision:**
  - **W-18.** The extensions that end a ping, pong or partial pong may
    hold 64 KiB in all (`wire.MaxSmallExt`), each value read under what
    is left of that total. The hello keeps its 32 x 64 KiB. Frozen with
    wire version 1 from the first public tag.
  - **W-19.** `wire.MaxHelloFrame` (3 MiB) is written into
    [protocol/wire.md](../../protocol/wire.md) as frozen with wire version 1.
  - **W-20.** `poon ledger import` reads a header key it does not know
    under the same 4 KiB bound as a known one (the key itself too) and
    drops it, so a file from a later release still imports; at most
    `MaxLedgerUnknownKeys` (64) of them, and none twice.
  - **W-21.** [releasing.md](../../releasing.md) says how a release is signed
    and checked: maintainers' SSH keys in
    [allowed_signers](../../allowed_signers) under one name, `poon-release`;
    any one of them signs `SHA256SUMS` (`ssh-keygen -Y sign -n file`);
    a retired key gets `valid-before`. No key is tied to one person, and
    the file holds no key until a maintainer adds theirs.
  - **README** says the project is in alpha, ahead of `v0.1.0-alpha.1`.
  - **RED-W-021.** The RPC client refuses to prove an empty token
    (`rpc.ErrEmptyToken`): with an empty token anyone could compute the
    hello proof, so a client would trust any server.
  - **Neutral wording.** The built-in series is "the built-in default
    series" in help and output, `poon init -default-series` names it (was
    `-reserve`), and `builtin` is `"default"` in `poon series info`,
    `poon series followed` and keygen's `series_addresses`. The series
    itself, its id and its file are unchanged.
  - **The "poon" name in one place.** `pkg/brand` holds the program name,
    the data folder, the user agent and the prefixes of metric names,
    file kinds and temporary files; the code takes them from there, so a
    rename is one edit plus the strings brand.go lists as frozen (the
    wallet key label `PoON-wallet-` and the RPC label `poon-rpc-hello`,
    which old keys and tokens depend on). The name is not changed.
  - **Registry URL.** There is no built-in registry URL yet. When one is
    added it is a single default in the code that `poon init` does not
    write into node.json, so a new name or domain changes one line.
- **Why:** White's freeze list must be settled before the first tag;
  the placeholder names will change (the owner, 2026-11-06).
- **Consensus:** None. Wire limits on optional fields, a tool's file
  reader, client checks and names.
- **Tier:** Wire, CLI, RPC.
  - `pkg/wire/hello_test.go`, `pkg/p2p/extras_test.go`: pings over and
    at the 64 KiB total.
  - `pkg/cli/blue035_test.go`: `TestLedgerHeaderSkipsUnknownKeys` and
    the large key case.
  - `pkg/rpc/emptytoken_internal_test.go`: `TestEmptyTokenNeverProved`.

### D193. Round 35: cold keys, a key kept off the node

- **Decision:** The owner asked for an option to use keys the node never
  holds, as with a cold wallet. All of it is optional and node-side:
  - **Your own key.** `poon keygen -raw -seed-file F` takes a private key
    made elsewhere, in the algorithm's own raw form
    (`policy.NewRawSigner`: an Ed25519 seed or seed and public key, an
    ECDSA or secp256k1 scalar, an ML-DSA seed, an SLH-DSA key), and
    prints its public key and addresses, never the key.
  - **A watch-only wallet.** `poon wallet create -watch-only` makes a
    wallet file with no seed (`"watch_only": true`). It follows
    addresses made from public keys (`poon wallet policy -key ALG:PUB`),
    follows mints (`poon wallet watch`), shows balances and prepares
    payments (`poon wallet pay -out`), but refuses anything that needs a
    private key, a claim included (`wallet.ErrWatchOnly`); a claim is
    made where the key is, with `poon claim -seed-file`. Its change goes back to the first input's
    address, or to `-change ADDR`.
  - **Sign elsewhere.** `poon sign FILE -key-file K` adds the signatures
    one key gives to an unsigned payment, on any machine, even
    one that never runs a node, and writes the file back (0600) or to
    `-out`; `-show` prints what each leg spends and pays first. It
    refuses a key that signs none of the inputs. The unsigned file now
    names its series' hash (`hash`), so `poon sign` needs no node; `-hash`
    is for an older file. The signed file is sent with `poon wallet
    submit`, as before.
- **Why:** someone who does not trust the software, or wants no private
  key on a networked machine, can still use the coin.
- **Consensus:** None. Transactions and signatures are the same bytes;
  only where they are made changes.
- **Left out:** the GUI keeps these in the terminal for now (parity
  LEFT_OUT and TERMINAL_ONLY say why); hardware signers and PSBT-like
  formats are not taken.
- **Tier:** Policy, Wallet, CLI.
  - `pkg/policy/raw_test.go`: `TestRawSignerIsTheSameKey`.
  - `pkg/cli/coldkeys_test.go`: `TestColdKeyPayment` (keygen and
    keygen -raw agree, a watch-only wallet claims and pays through a cold
    key, the wrong key is refused, the payment is submitted and kept).
- **For Black (Part D):** please confirm no rule changed: a payment
  signed by `poon sign` is the same transaction the wallet would sign,
  and the watch-only change default spends nothing new.

### D194. Round 35 fixes: what poon sign shows and checks, raw keys self-tested, key files never echoed, no unrecorded pay, ledger files read twice (BLUE-036)

- **Merged first:** Green's #289 (GREEN-060: the cold-key steps with the
  key never on the node, `poon wallet claim -to-policy -out`, `poon keygen
  -out`) and Orange's #286 (ORANGE-045: one signature per key per
  transaction).
- **Decision:**
  - **RED-104.** `poon sign` prints the payment's `series`, the `hash`
    each tid uses, and each leg's `spends` (`tid:index`).
    `Unsigned.DecodeLeg` refuses a leg whose series is not the file's.
    `SignWith` checks each signature it adds under the key's verifier.
    The optional `-series` and `-expect-*` flags are not added.
  - **RED-105.** `Unsigned.Variable` (`"variable": true`, written by
    `poon wallet pay` and `wallet claim -to-policy`) marks a
    variable-supply series. `tx.DecodeVariable` reads the part for a
    series the process has not built. A file without the mark that fails
    to decode gets an error that names the mark.
  - **RED-106.** `NewRawSigner` self-tests every key: it signs a fixed
    message, which must verify under the public key it gives.
  - **RED-107.** The temporary spool is gone. When the entries come
    before the naming fields, the first read skips them, and the file is
    read again from where it started (any `io.Seeker`). A pipe is refused
    with a message to give the file's path.
  - **RED-108.** `readLedgerFile` returns the whole header. The dry run
    checks the first height, the last height and the tip against it at
    the end, so keys after the entries count.
  - **GUI-032.** `seedFlags.read` never returns the path or the OS
    error's text. It says only that the key or seed file does not exist,
    cannot be read, or could not be read. The hidden prompt and the
    errors say "key" for `poon sign` and `keygen -raw`.
  - **GUI-GREEN-061.** `poon wallet pay` refuses up front on a watch-only
    wallet with no `-out`. For a payment that needs other signatures and
    has no `-out`, it refuses before the wallet is saved, so nothing is
    recorded or held. `wallet passwd` refuses a watch-only wallet before
    it asks for a passphrase. The watch-only claim error already points
    at `claim -to-policy` and `poon sign` (GREEN-060).
- **Why:** an offline signer must see and check what it signs; a key
  must give an address it can spend; a GUI field must not print a pasted
  key back; and a payment nobody can finish must not hold units.
- **Consensus:** None. The transaction byte form is unchanged; the
  `variable` mark is a file field for tools.
- **Tier:** CLI, wallet, policy, tx.
  - `pkg/cli/blue036_test.go`: `TestBlue036ColdKeySteps`,
    `TestBlue036LedgerFileOrder`.
  - `pkg/wallet/blue036_test.go`: `TestBlue036VariableLegRead`.
  - `pkg/policy/blue036_test.go`: `TestBlue036RawKeySelfTested`.

### D195. Files keep what a later release adds: the payment file's kind and format, the wallet's unknown keys (W-23, W-24)

- **Decision:**
  - **W-23.** A payment file (`wallet.Unsigned`, written by `poon wallet
    pay -out` and read by `poon sign`, `poon wallet sign` and `poon
    submit`) carries `"kind": "poon-payment"` (`brand.KindPrefix` +
    `payment`) and `"format": 1`. A file of another kind is refused as
    not a payment, a format above 1 is refused with a message to use a
    later release, and a file with neither (written before this round)
    is still read. Unknown top-level and leg keys are kept and written
    back, so `poon sign` passes on what a later release added.
  - **W-24.** A wallet file keeps unknown top-level keys and writes them
    back on every save.
  - New `pkg/keepjson`: `Split` reads the fields a struct does not know
    (at most 256 keys, 64 KiB and depth 64, or the file is refused) and
    `Join` writes them back after the known ones, in sorted order.
  - W-25 and W-26 are White's rules for later file changes; they need
    no code this round.
- **Why:** a file written by a later release must not lose what it
  holds when an older tool signs or saves it, and a tool must say so
  when a file is newer than it understands.
- **Consensus:** None. Files only.
- **Tier:** wallet, files.
  - `pkg/keepjson/keepjson_test.go`.
  - `pkg/wallet/white_w23_test.go`: `TestWalletKeepsUnknownFields`,
    `TestPaymentFileKindFormatAndUnknownFields`.

### D196. The bounty market, phase 1: offers, leases, claims and payment between peers (owner)

- **Decision:** a node may pay peers to grind layers on its entries,
  following the owner's plan (https://claude.ai/artifact/7LPNtYLPh4Gez7cAcqAxdQ)
  and his answers: fixed price, no auto-pay, direct peers only, one
  grinder per lease, more leases when the stated rate covers them, and
  the payout address fixed when the lease is taken.
  - **Off by default.** node.json's `bounty` section turns it on:
    `post`, `take`, `max_open` (16, at most 256), `max_amount`,
    `budget` (posting needs both), `max_leases_per_grinder` (4, at most
    64), `lease_floor_seconds` and `lease_ceiling_seconds` (60 and
    3600; 10 to 86400), `held_offers` (256, at most 4096) and
    `min_price`. Only then does the hello list the feature `bounty`, and
    only to a peer that lists it does the node send bounty messages.
  - **Wire messages 70 to 76** (offer, list request, list, take, grant,
    claim, ack), counted with discovery in the per-peer budget. A node
    with the market off ignores them; a node that does not know them
    ignores them as before.
  - **An offer** names a series, pool, entry, least strength (at least
    the series' layer floor), amount per layer, count and how long it is
    open; its id is the SHA-256 of its bytes (with a random salt).
  - **A lease** goes to one grinder at a time: about three times the
    expected time at the grinder's stated rate, inside the floor and
    ceiling, with one extension. A grinder starts with one lease and
    earns one more for each layer it hands in, up to
    `max_leases_per_grinder`, while its stated rates cover all its
    leases inside the ceiling.
  - **A claim** names the nonce and the payout address, which must be
    the one the lease named. The payer checks the layer's strength with
    the series' hash; an accepted layer goes to the payer's own engine
    as a layer from that peer, and a claim below the target counts as an
    invalid item against the peer. Outcomes: accepted, paid, too weak,
    filled, closed, reserved, mismatch, repeat.
  - **Payment is an ordinary wallet payment** made by `poon bounty pay`;
    the node then tells the grinder the payment's tids (outcome paid).
  - `poon bounty post | list [-ask] | work ID -to ADDR | pay ID [-claim
    NONCE] | cancel ID`; RPC `/v1/bounty` and `/v1/bounty/{post,
    cancel, ask, work, paid}`. Posted offers are kept in
    `bounties.json`; offers from peers are kept in memory.
- **Phase 1 limits:** a watch-only wallet cannot pay a bounty yet; no
  auto-pay; offers are not passed on (phase 3); offers are not signed
  (phase 2); the GUI runs it from the terminal for now.
- **Why:** the owner's major change before the first release: grinders are
  paid for layers with no consensus change.
- **Consensus:** None. A bounty layer is an ordinary layer, checked by
  the same rules as any other; the payment is an ordinary transaction.
  The market only changes what a node offers, takes and pays.
- **Tier:** bounty, wire, p2p, node policy, RPC, CLI.
  - `pkg/bounty/book_test.go`: codec round trips, leases and claims,
    leases that follow the rate, held offers.
  - `pkg/p2p/bounty_internal_test.go`: `TestBountyFeatureOnlyWhenOn`.
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` (two nodes: post,
    ask, work, pay, told, settle, cancel).
- **For Black (Part D):** please confirm no rule changed: a claimed layer
  is accepted only through the ordinary layer path, and nothing in the
  market changes which ledger any node accepts.
- **For White (Part D):** please check the new feature name, message
  numbers 70 to 76 and the `bounties.json` kind and format against
  WHITE-001.

### D197. Round 36 fixes: bounty grinders start at random, claims need a lease and a new layer, leases per address, the payer fixed, bounded records, bounties.json checked (BLUE-037)

- **Merged first:** Green's #299 (GREEN-061: a bounty offer goes to the
  pool that holds its entry). Orange's #301 (ORANGE-046, measurements
  and proposals) is docs only and is not merged here; its proposals 1 to
  3 (pruning paid offers, saving off the inbox worker, a cheaper
  `Receive`) are for Grey.
- **Decision:**
  - **RED-109.** `poon bounty work` starts at a random nonce.
  - **RED-110.** `Book.Claim` takes `known` (the pool holds that layer,
    from `ledger.Pool.HasLayer`). A claim with no lease is `no lease`
    (outcome 10), and a known layer is `known` (outcome 9) and not owed.
    A known layer is neither recorded nor counted as filled.
  - **RED-112.** `Book.TakeFrom(peer, addr, take)` limits the leases from
    one host to `max_leases_per_grinder` in all. The lease keeps `addr`.
    Listing leased offers and ending unused leases early are not taken.
  - **RED-111.** (b) `Receive` keeps the first sender as `From`. (c) A
    grant or ack reaches the waiting call only from `From`
    (`Book.HeldFrom`). (a), the node id itself, waits for phase 2, and
    the docs say so.
  - **RED-113.** Each held offer keeps its newest `MaxAcks` (16) acks.
    Payers and grinders are capped at 4,096 records each; a grinder
    with a lease is never the one dropped.
  - **RED-114.** `Open` re-runs `Offer.Check` and checks the claims (no
    more than the count, each at least the offer's strength, no repeated
    nonce). What fails is left out and listed by `Dropped`, which the
    daemon logs. `Owed` saturates instead of wrapping. A preview with
    `-yes` for `poon bounty pay` is not added (a new flag needs a GUI
    form); `pay` pays only claims that passed these checks.
- **Why:** a grinder must be able to fill a multi-layer offer, a payer
  must not owe for a layer it holds, and the limits must hold against
  free node ids.
- **Consensus:** None. The market is outside the ledger (D196). A known
  layer is not passed to the engine again, since the pool holds it
  (wording corrected in D198, after Black's Round 36 review).
- **Tier:** Bounty, P2P, RPC, ledger (a read), daemon.
  - `pkg/bounty/blue037_test.go`:
    - `TestBlue037ClaimNeedsLeaseAndNewLayer`
    - `TestBlue037LeasesPerAddress`
    - `TestBlue037HeldOfferKeepsPayerAndBoundsAcks`
    - `TestBlue037FileChecked`
  - `pkg/p2p/blue037_internal_test.go`:
    `TestBlue037AnswersOnlyFromThePayer`.
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` now fills a two-layer
    offer with two work calls.

### D198. Round 37: bounty offers named by their bytes, files that keep later fields, a done file, settable bounty limits, offer states, claims that meet the floor kept

- **Merged first:** Blue's #304 (BLUE-037, D197, with Green's #299),
  Red's #300, Orange's #301 (ORANGE-046), White's #306 (ROUND-36), Black's
  #309 (Round 36, all clear).
- **Decision:**
  - **W-27.** An offer keeps its bytes as received (`Offer.Raw`, hex in
    JSON). Its id is the SHA-256 of those bytes, and they are what a list
    passes on, so a field a later release adds after `salt` changes
    nothing for an older node. A posted offer keeps its bytes too, and
    `bounties.json` keeps them beside the fields; on load the bytes are
    the offer.
  - **W-28.** `bounties.json` keeps fields a later release wrote, at the
    top, in each offer and in each claim (`pkg/keepjson`). A format above
    1 is refused with a message to run that release or move the file
    aside.
  - **W-29.** The rule for later bounty changes is in
    docs/protocol/wire.md: a trailing field older nodes may ignore stays
    at bounty version 1; a change they must not ignore is bounty version
    2, sent only to peers listing 2 or more; a new outcome must read
    safely as not paid; relaying passes on the bytes received.
  - **W-30.** `poon status` (`GET /v1/status`) always has `bounty:
    {"post", "take"}` from the running policy.
  - **ORANGE-046 P1.** An offer that needs nothing more (cancelled,
    expired or filled, every claim paid, no lease) moves to
    `bounties-done.jsonl` beside `bounties.json`: a first line naming it
    (`poon-bounties-done`, format 1), then one offer a line, appended and
    synced before the offer leaves `bounties.json`. An offer found in
    both after a crash is left out of the book. Done offers are no longer
    listed.
  - **ORANGE-046 P2.** A lease (a take or its extension) is saved on a
    200 ms timer, so a burst is one write and none waits in the inbox
    worker. Post, cancel, an accepted claim and a payment are still
    written before they answer: an accepted ack is sent only once the
    claim is on disk. The daemon writes a waiting save at stop.
  - **ORANGE-046 P3.** Held offers are counted per peer, and checked for
    their time at most once a second.
  - **ORANGE-046 P4.** `keepjson.Split` and `Join` scan the top level of
    the object once and copy only unknown values; keys match without
    regard to case as before, the last of a repeated key counts, the
    limits are the same, and a test checks the output is byte for byte
    the old one's.
  - **Black's Round 36 recommendations.** Every claimed layer at or above
    the series' floor goes to the engine whatever the market's answer
    (too weak, filled, closed, no lease), unless the pool holds it. Only a
    claim under the series' floor is an invalid item; one under the
    offer's target but at the floor is answered "too weak" with no
    offence.
  - **GUI-GREEN-062's asks.**
    1. The bounty settings are settable limits (`bounty.post`,
       `bounty.take`, `bounty.max_open`, `bounty.max_amount`,
       `bounty.budget`, `bounty.max_leases_per_grinder`,
       `bounty.lease_floor_seconds`, `bounty.lease_ceiling_seconds`,
       `bounty.held_offers`, `bounty.min_price`), listed and set by
       `poon policy limits`, applied on reload. The on-off settings take
       1 or 0; amounts are at most 2^53 - 1, so a node.json with a larger
       amount is now refused.
    2. Every ack prints `outcome_name` beside `outcome`.
    3. Offers print `state` (open, filled, closed, expired; a peer's
       offer: open, leased, taken, filled, closed) and `closes`.
    4. `poon bounty pay` short of units, with earlier payments, says the
       change of an earlier payment is spendable once an entry holds it.
- **Why:** older and newer nodes must name an offer alike; files must
  survive a later release; the market's file and inbox costs must not
  grow with its history; valid weight is never thrown away; and a front
  end must read the market without poon's tables.
- **Consensus:** None. A layer handed to the engine from a claim is an
  ordinary pushed layer, checked like any other; the rest is files, node
  policy and output.
- **Tier:** Bounty, P2P, RPC, node policy, files.
  - `pkg/bounty/white037_test.go`: `TestW27OfferIDIsTheBytesReceived`,
    `TestW28FileKeepsLaterFields`, `TestOrange046DoneFileAndLaterSaves`,
    `TestGUIGreen062StateAndNames`.
  - `pkg/keepjson/orange046_test.go`: `TestOrange046ScanMatchesTheMap`.
  - `pkg/nodepolicy/limits_test.go`: the bounty limits in
    `TestLimitsBounds` and `TestLimitsDefaults`.
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` checks the done file,
    states, cancel and the status field.
- **For Black (Part D):** please confirm that handing claimed layers to
  the engine whatever the outcome adds no rule, and that the claim path
  can carry no more layers than the ordinary push path's budget allows.
- **For White (Part D):** please check `Offer.Raw` in `bounties.json`,
  the done file's kind and format, the W-29 text in wire.md, and that a
  node.json amount over 2^53 - 1 being refused is acceptable before the
  tag.

### D199. Round 37 fixes: bounty offers bounded in bytes, held offers and leases per address and /64, the done file read in bounded pieces (BLUE-038)

- **Merged first:** Green's #314 (GREEN-062: turning the bounty market
  on with `poon policy limits -set`). Orange's #313 (ORANGE-047,
  re-measurements and three proposals) is docs only and is not merged
  here; its proposals are for Grey, and proposal 3 also needs White.
- **Decision:**
  - **RED-115.** `MaxOfferBytes` is 1,024. `DecodeOffer` refuses a
    longer body, and a list item has the same bound, so a held offer's
    `raw` is at most 1 KiB (2 KiB as hex). `raw` stays in the JSON,
    because `bounties.json` names an offer by its bytes (W-27) and
    `HeldOffer` hashes them for the id.
  - **RED-116.**
    - `Book.ReceiveFrom(peer, addr, offer)` bounds the offers held from
      one address by the per-peer bound (64).
    - When the held list is full, the oldest offer without a live
      lease goes.
    - p2p's address key is the IPv4 address, or the IPv6 /64.
    - `forgetGrinder` drops the unleased record with the smallest
      `filled`.
    - Ending unused leases early is not taken.
  - **RED-117.** `doneIDs` reads the first bytes of each line (the id
    comes first) and skips the rest as it streams. Lines with no id are
    counted. An offer found in both files is left out as before (the
    done copy records its payment, so keeping it would owe it again),
    but it is now reported in `Dropped` and logged. Orange's proposal 1
    (read only the end of the file) is left for Grey.
- **Why:** memory a peer can make a node hold must follow a small bound,
  free node ids and addresses in one /64 must not multiply a limit, and a
  start must not cost a line's length.
- **Consensus:** None. The market is outside the ledger (D196).
- **Tier:** Bounty, P2P.
  - `pkg/bounty/blue038_test.go`:
    - `TestBlue038OfferBytesBounded`
    - `TestBlue038HeldPerAddress`
    - `TestBlue038DoneFileBounded`
  - `pkg/p2p/blue038_internal_test.go`: `TestBlue038AddressKey`.

### D200. Round 38: the done file's format frozen and read from where bounties.json left it, the offer size frozen, wallet files checked once, filled offers stay filled

- **Merged first:** Blue's #317 (BLUE-038, D199, with Green's #314), Red's
  #312, Orange's #313 (ORANGE-047), White's #319 (ROUND-37), Black's #321
  (Round 37: nine clear, one condition).
- **Decision:**
  - **W-31.** The done file refuses a format above 1 with the W-28
    message. Format 1 is frozen: the first line names the file, and every
    later line begins `{"id":"<hex>"`; a reader takes the id from that
    prefix, so later fields after it are read past.
  - **W-32 and Black's condition.** docs/protocol/wire.md freezes the
    1,024-byte offer bound (D199) with bounty version 1, in rows 70 and
    72 and in the W-29 rule: trailing fields must fit, a larger offer is
    bounty version 2, and a phase 2 signature, key or proof travels
    beside the offer's bytes (a new type or a version 2 list entry), sent
    only to bounty version 2 peers, so the id never changes. Docs only;
    `TestBlue038OfferBytesBounded` covers the bound.
  - **ORANGE-047 P1.** `bounties.json` records the done file's size when
    written (`done_size`); a start reads the done file's first line and
    then only what lies past that size. A missing or impossible size
    reads the whole file.
  - **ORANGE-047 P2.** `keepjson.SplitValid` and `JoinValid` skip the
    validity check for bytes encoding/json already checked or wrote; every
    `UnmarshalJSON` and `MarshalJSON` in the tree uses them.
  - **ORANGE-047 P3.** `wallet.Open` and `Save` decode and encode the file
    directly (`decodeFile`, `encodeFile`), checking its bytes once; a test
    compares both paths byte for byte, kept keys with HTML characters and
    U+2028 included (White's condition).
  - **GUI-GREEN-063.** (1) A filled offer stays filled after its time
    runs out. (2) An offer that finishes by the clock moves to the done
    file (the clock closed it without a save before), and a start moves
    any that finished while the node was stopped. (3) `poon policy limits`
    marks `bounty.post` and `bounty.take` with `"switch": true`.
  - **GUI Orange R37B.** `poon status -counts` carries `bounty` too.
  - Black's optional idea (spend a layer budget unit on a claimed layer)
    is not taken: Black measured the claim lane at about 2% of the layer
    budget, every layer in it checked in full.
- **Why:** before the tag, later releases must not be able to make a
  finished offer owed twice or time out older peers; starts and wallet
  files must not grow slower with history; and a front end must read the
  market's state as it is.
- **Consensus:** None. Files, output and docs.
- **Tier:** Bounty, wallet, files, node policy, CLI.
  - `pkg/bounty/white037_test.go`: `TestW31DoneFileFormatAndStartMove`,
    `TestGUIGreen062StateAndNames` (filled stays filled),
    `TestOrange046DoneFileAndLaterSaves` (now through `done_size`).
  - `pkg/keepjson/orange046_test.go`: the `SplitValid` and `JoinValid`
    cases.
  - `pkg/wallet/orange047_internal_test.go`:
    `TestOrange047FileBytesUnchanged`.
  - `pkg/nodepolicy/limits_test.go`: the switch marker.
- **For Black (Part D):** please confirm the wire.md text meets your
  Round 37 condition.
- **For White (Part D):** please check W-31's freeze text, `done_size` in
  `bounties.json`, and that the wallet bytes are unchanged.

### D201. Round 38 fixes: the done file read from its offset only when the line there is the one named, a cut line ended before the next record, and bounty pay records the wallet's payment instead of paying twice (BLUE-039)

- **Merged first:** Green's #328 (GREEN-063: `poon wallet watch -tid` and
  `poon bounty list -done N`). Orange's #329 (ORANGE-048) is measurements
  only and is not merged here; it asks nothing of Blue.
- **Decision:**
  - **RED-118.**
    - `bounties.json` records `done_last`, the id on the done line that
      ends at `done_size`. A start reads from `done_size` only when the
      byte before it is a newline and that line begins with `done_last`
      (found by reading that one line backwards). Otherwise it reads the
      whole done file and logs that the file changed. A file with no
      `done_last` (D200) is read in full.
    - A start reports a done file whose last line has no newline.
      `archive` writes a newline first when the file does not end in
      one, and truncates back a write that failed part way.
    - A cut last line's id still counts: only offers that need nothing
      more are written there.
  - **RED-119.**
    - `Book.Paid` puts the claim back to unpaid when its save fails, so
      memory and file agree. If the offer reached the done file before
      the failure, the payment stands and `bounties.json` is saved again
      on the timer.
    - `poon bounty pay` looks in the wallet's `Sent` list before it sends:
      memo `bounty <short id>`, the claim's address, amount and series,
      every leg pending or selected, no tid recorded on another claim.
      Found, it is recorded with the node and nothing is sent
      (`recorded` in the output). A payment sent only in part is refused.
    - Not taken: a "paying" mark in `bounties.json` and a new `poon bounty
      paid` command. The wallet's record is the mark, and a new command
      or flag needs a GUI form.
- **Why:** a payer must never pay one layer twice, and a grinder's owed
  payment must never vanish, whatever happened to the files between two
  writes.
- **Consensus:** None. The market is outside the ledger (D196).
- **Tier:** Bounty, CLI, files.
  - `pkg/bounty/blue039_test.go`:
    - `TestBlue039TrimmedDoneFile`
    - `TestBlue039TornDoneFile`
    - `TestBlue039PaidSaveFails`
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` (a failed record, then
    pay again).

### D202. Round 39: a grinder states the strongest offer it works, the bounty memo and leg states frozen, `done` always returned, and notes when posting cannot work (the owner, W-33 to W-35, GUI-GREEN-064)
- **Decision.** Merged first: Blue's #332 (BLUE-039, D201, with Green's
  #328 GREEN-063), Red's #326 (RED-118, RED-119), Orange's #329
  (ORANGE-048, measured), White's #334, Black's #335 (all clear, Round 37
  condition met).
  - **Max strength (owner).** A payer with offers of many strengths
    cannot tell which grinder can finish which, and expected time
    depends on the grinder's hardware. So the grinder says it:
    - `bounty.max_strength` (0 to 255; 0, unset, sends 255: any) and
      `-max-strength S` on `poon bounty list -ask` and `poon bounty work`
      (over 255 refused). The flag wins over the limit.
    - Message 71 (list request) and 73 (take) carry a `U8` max strength.
      It is a required field of bounty version 1, not a trailing extra:
      nothing has been released, so there is no older peer to serve. A
      decoder refuses a message without it, and 0 is malformed.
    - A payer lists only its offers at or under the asker's max strength,
      and refuses a lease on a stronger one ("the offer asks strength S,
      over the M this grinder works"). A grinder refuses locally before
      asking, and drops received offers above its own setting.
    - Node policy only; no consensus change.
  - **W-34.** The memo start `bounty ` (`cli.BountyMemo`) and the leg
    state names in `pkg/wallet/pay.go` are frozen with the first release.
    `sentFor` treats a leg state it does not know as sent: only no state,
    `unsigned`, `dropped` and `void` count as unsent, so a later release's
    state can never make a paid claim look unpaid and be paid twice.
  - **W-35.** `?done=N` (and `poon bounty list -done N`) always returns
    `done`, `[]` when nothing is finished; without it `done` is left out.
  - **W-33 (rule only).** A kept field that describes other data (such as
    `done_size` or `done_last`) is a hint: it is checked against that
    data before use, and a wrong hint costs time, never correctness.
  - **GUI-GREEN-064.**
    - `poon bounty list` and `poon status` (`bounty.notes`) carry the
      limits notes when `bounty.post` is on but `bounty.max_amount` or
      `bounty.budget` is not set, so `post: true` is not read as "posting
      works".
    - The amount limits (`max_amount`, `budget`, `min_price`) and the
      on-off switches have Min 0, so their default 0 (not set, off) is
      inside the listed range.
    - The market-off and take-off errors say `=on`, not `=1`.
- **Why:** a payer must hand each offer to a grinder that says it can do
  it, and a grinder's statement must reach every payer it asks; frozen
  names must never turn a payment into an unpaid claim.
- **Consensus:** None. The market is outside the ledger (D196); the new
  byte is in bounty messages 71 and 73 only.
- **Tier:** Bounty, P2P, RPC, CLI, node policy.
  - `pkg/bounty/white037_test.go`: `TestMaxStrengthChoosesOffers`
  - `pkg/bounty/book_test.go`: `TestCodecRoundTrip` (max strength)
  - `pkg/cli/white034_test.go`: `TestW34UnknownLegStateIsSent`
  - `pkg/cli/green062_test.go` (the `=on` text)
  - `gui/e2e/parity.mjs`: `-max-strength` left out until GUI Grey adds
    its field (`bounty.max_strength` in Set limits applies meanwhile).

### D203. Round 39 fixes: a dropped bounty payment sent again instead of replaced, and the bounty memo naming the offer by 16 bytes (BLUE-040)

- **Merged first:** Green's #343 (GREEN-064: max-strength rough edges
  and `grind bench` `minute_strength`). Orange's #340 (ORANGE-049) is
  docs only and asks nothing of Blue.
- **Decision:**
  - **RED-120.** `sentFor` now returns a payment of the claim whose legs
    are each sent or dropped, and says when some are dropped. `poon
    bounty pay` then refreshes that payment from the node and resends its
    dropped legs (the wallet's own `Refresh` and `Resend`), saves the
    wallet, and looks again. When every leg is sent, it records the
    payment; when a leg is still dropped, or a leg is void beside a live
    or dropped one, it stops for the payer to settle by hand. A payment
    whose legs are all void or unsigned is still replaced. No new leg
    state: Red's "abandoned" idea is not needed when a dropped payment
    is never replaced.
  - **RED-121.** `BountyMemoID` is the first 16 bytes of the offer's id
    in hex. The memo is `bounty ` + that (the frozen start, W-34, is
    unchanged), and `sentFor` matches on it. A memo with only 4 bytes
    (written before this, never in a release) no longer matches. The
    done file's tids are not read by `sentFor`: with 16 bytes a chance
    match needs about 2^64 offers.
- **Why:** a payer must never pay one claim twice, whether a payment was
  dropped and resent later or two offers' ids begin alike.
- **Consensus:** None. The market is outside the ledger (D196).
- **Tier:** Bounty, CLI, wallet use.
  - `pkg/cli/blue040_test.go`: `TestBlue040MemoID`,
    `TestBlue040DroppedIsResent`.
  - `pkg/cli/white034_test.go`: `dropped` is now found, to be resent;
    a 4-byte memo is not found.
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` marks the payment's leg
    dropped; pay asks the node, finds it held, records it, and the
    grinder holds one amount.

### D204. Round 40: the tool is renamed poon, the memo id frozen at 16 bytes, and GUI-GREEN-065's notes (the owner, W-36)
- **Decision.** Merged first: Blue's #346 (BLUE-040, D203, with Green's
  #343 GREEN-064), Red's #342 (RED-120, RED-121), Orange's #340
  (ORANGE-049, measured), White's #347, Black's #351 (all clear).
  - **The tool is now poon (owner):** proof of ownership network, or node.
    D205 then renamed it in every earlier record too.
    - The command and binary: `poon` (`cmd/poon`); the GUI: `poon-gui`
      (`gui/cmd/poon-gui`). Error lines start `poon:`.
    - The data folder: `~/.poon`. Environment variables start `POON_`
      (`POON_HOME`, `POON_PASSPHRASE`, `POON_NEW_PASSPHRASE`, `POON_SEED`,
      `POON_VIEW_ONLY`), read through `brand.EnvPrefix`.
    - Shared files' kinds start `poon-` (`poon-ledger`, `poon-payment`,
      `poon-peers`, `poon-node-policies`, `poon-bounties`,
      `poon-bounties-done`); temporary files start `poon-`; metrics start
      `poon_`; the hello's agent is `poon`; the release signers' principal
      is `poon-release`.
    - Unchanged, as `pkg/brand` lists: the wallet key label `PoON-wallet-`,
      the RPC hello label, every byte form and hash label. D205 then
      renamed the RPC hello label too, and D206 the protocol's labels.
      No consensus byte, id or hash changes in D204 itself.
    - Nothing is released, so nothing reads the old names.
    - A later rename changes `brand.Name` and `brand.EnvPrefix` and then
      replaces the whole word in the living code and docs; `pkg/brand`
      says how.
  - **W-36.** The memo id is frozen at 16 bytes; a later release may
    write more of the id, never less, so prefix matching keeps working.
  - **GUI-GREEN-065.**
    - `-ask -max-strength` above `bounty.max_strength` is refused
      (already in GREEN-064).
    - `poon bounty list -ask` gives `asked`, the peers asked, with a note
      when there were none.
    - A grinder's held offer reads `filled` once the payer has accepted as
      many of its layers as the offer asks for.
    - `poon policy limits` gives each limit's `zero`: what 0 means.
- **Why:** the owner's name; the rest so a user reads what a setting or a
  held offer means without guessing.
- **Consensus:** None.
- **Tier:** CLI, GUI, node policy, bounty, docs.
  - `pkg/bounty/green065_test.go`: `TestGUIGreen065HeldFilledByAccepts`
  - `pkg/nodepolicy/limits_test.go`: `TestLimitsSayWhatZeroMeans`
  - `pkg/cli/bounty_test.go`: `TestBountyMarket` (`asked`)

### D205. Round 40 follow-up: every use of the old name renamed, the RPC hello label included (owner)
- **Decision.** The owner asked for "everything", since nothing is released:
  - The RPC hello proof label is `poon-rpc-hello`. A client and node
    built before this change no longer prove each other; nothing released
    has the old label.
  - Every record in the repository uses `poon`: earlier decisions,
    findings, proposals, reviews, the changelog and the file names that
    carried the old name (renamed with `git mv`, so their history
    follows). Only the name changed; no record lost any other text.
  - Kept here: the protocol's own labels, in the consensus hash labels,
    the wallet key labels and the snapshot magic, as a consensus change
    needs the owner's approval. He gave it, and D206 renamed them.
- **Why:** the owner's call: one name everywhere before the first release.
- **Consensus:** None. The RPC label is local between `poon` and its own
  node.
- **Tier:** RPC, docs.

### D206. Round 40 follow-up: the protocol's labels are PoON, a consensus label change approved by the owner
- **Decision.** The owner ("i said everything", 2026-11-06) approved renaming
  the protocol's own labels to match `poon`, knowing every id and key
  changes. Nothing is released, so there is no migration and no fallback:
  files, ids, wallets and data folders made before this change are not
  read as before, and a node is set up fresh.
  - Every label that started `PoO-` now starts `PoON-`:
    - consensus hash labels: `PoON-address`, `PoON-tx`, `PoON-entry`,
      `PoON-pool`, `PoON-series`, `PoON-witness-v1`, `PoON-issuer-v1`,
      `PoON-part`, `PoON-part-v1`, `PoON-request-v1`, `PoON-verified-v1`,
      `PoON-verified-set-v1`;
    - key labels: `PoON-key-v1`, `PoON-wallet-<name>-v1`,
      `PoON-wallet-seed-v1`, `PoON-test-key:`;
    - files: the snapshot magic `PoON-snap`, the store's `PoON-log` tag.
  - "PoON" also replaces the protocol's short name in the docs and in
    citations of the design document (`PoON 16.7` is section 16.7 of
    Proof of Ownership).
  - Every fixed value made again from the code, never by hand:
    `testdata/vectors.json` and its frozen digest, `variable.json`,
    `known.json`, `reserve.json`, the pinned base series id
    (`9d7f095d…e3f1`), and the default reserve series id, now
    `45772e75a4670fd7c37dd66898550c2e657fb2c35b547335be2ce7a64466f4c5`
    (`series.ReserveID`). The cross-version vectors were rewritten and the
    old build's verdicts made again from 439b369 with the same label change:
    every verdict is as before.
- **Byte form v1 (D76).** The layouts, field orders and rules are
  unchanged; only the label bytes inside the hashed messages changed, once,
  before the first release. Byte form v1 is frozen from the tag with
  these labels.
- **Consensus:** A label change, approved by the owner. No rule is added,
  removed or changed: two nodes of this build with the same information
  agree on the same ledger. A build from before this change shares no
  series id or address with one after it, which is a separate network,
  not a fork.
- **Tier:** Hash, series, policy, wallet, store, vectors, docs.

### D207. Round 40 fixes: view-only fails closed, data from earlier builds is a fresh start, held offers past 16 layers read filled (BLUE-041)

- **Merged first:** Green's #356 (GREEN-065: the usage text's spacing and
  the zsh completion's `_poon` name) and Orange's #360 (ORANGE-050: no
  regression from the rename, and a test-only fix so
  `BenchmarkHandleTxParallel` runs again).
- **Decision:**
  - **RED-122.** No old name is read (the owner: nothing is released, no
    fallback, no old names), so the old variables stay unread and no
    warning names them. What could fail open is `POON_VIEW_ONLY` itself:
    it now turns view-only mode on for any value but empty, `0`, `false`,
    `no` or `off`, where before only `1`, `true`, `yes` and `on` did.
    `docs/running-a-node.md` gains "Data from earlier builds: start
    fresh": nothing of the earlier builds is read, a node pointed at
    their files refuses to start (GUI Green #359), and the way on is a
    new data folder, wallet and `POON_VIEW_ONLY`.
  - **RED-123.**
    - (1) A held offer counts the payer's accepts (`accepted`, each nonce
      once while its ack is kept), so an offer of more than `MaxAcks`
      (16) layers reads filled once every layer is accepted. Display
      only; the payer's answer is unchanged.
    - (2) Payments with Round 39's 8-character memo, and (3) temp files
      under the old prefix, are not handled: both exist only from builds
      before the rename, whose data is a fresh start.
- **Why:** a safety switch must never turn off because of a spelling,
  and a grinder must see an offer it filled as filled.
- **Consensus:** None.
- **Tier:** CLI, bounty, docs.
  - `pkg/cli/blue041_test.go`: `TestBlue041ViewOnlyFailsClosed`.
  - `pkg/bounty/blue041_test.go`: `TestBlue041HeldFilledPastMaxAcks`.

### D208. Round 41: a GPU grinder through OpenCL, in every build (owner)
- **Decision.** The owner (2026-11-06) asked for the GPU grinder. Grinding is
  node work outside consensus (M11, D109), so this is node code only.
  - **OpenCL**, so one kernel runs on NVIDIA, AMD and Intel GPUs, whose
    drivers all ship it. CUDA would serve NVIDIA alone and needs a
    toolkit to build.
  - **No cgo.** The OpenCL library is opened at run time with
    `github.com/ebitengine/purego` v0.11.2 (a pure-Go `dlopen`), so the
    pure-Go cross-compiled release builds have the grinder: Linux, macOS
    and Windows, amd64 and arm64. FreeBSD's pure-Go build cannot use
    purego, so it has no GPU grinder. A machine without the library or
    a driver lists its GPUs with a note saying why.
  - **Layers only, SHA-256 and SHA-512/256** (the example and the default
    series): a layer is one padded block. Entries are ground on the CPU
    with every core but one (`engine.Grind.EntryWorkers`). Other hashes
    keep the CPU.
  - **Same result as the CPU:** the strongest layer of the nonces tried,
    the lowest nonce among equals; tested against the CPU search for both
    hashes with PoCL (OpenCL on the CPU), and on the owner's GPU.
  - **Chunks:** a search takes about 50 ms of the device's work at a
    time (`Grinder.Chunk`, `layer.GrindSearchChunk`), so a stop is seen
    within that. `grind.layer_floor` then sees the strongest layer of each
    chunk, not of each 4,096 nonces.
  - **Devices:** an OpenCL device is matched to the system's GPU by PCI
    address, else by vendor in order; `Grinder.Has` says per device
    whether a grinder runs, so `auto` never picks a GPU without a driver.
  - **A driver failing mid-search** moves that search to the CPU, with the
    same result; nothing panics.
  - `POON_OPENCL=off` turns it off; `POON_OPENCL_ALL=1` takes non-GPU
    OpenCL devices too, for tests.
  - the owner's findings 11 and 12: `poon doctor` names the devices that grind
    and those found with no grinder; a device with no grinder for a hash
    is `grind.ErrNoGrinder` ("gpu:1 has no grinder for sha3-256", with the
    device's note), not "no such device"; `poon grind bench -device ID`
    with no series measures the hashes the device grinds.
  - **Measured on the owner's RTX 2070 SUPER:** SHA-256 layers at about
    4.55 G/s and SHA-512/256 at about 1.55 G/s, against 37.1 M/s and
    13.3 M/s on its CPU; a 10-second `poon work` tried 45.2 G nonces and
    kept a strength-35 layer. The run also gave fixes made here:
    `poon build -work` checks its tries before building (finding 18) and
    names the entry if the layer fails; `poon grind devices` says when the
    list comes from the node (`from_node`); the bench names why a device
    measured nothing; CLI tests turn the GPU off so they pass the same on
    a GPU machine.
- **Why:** GPUs grind layers many times faster than CPUs, and the owner wants
  them used.
- **Consensus:** None. A grinder only finds nonces; every result is
  checked by the same rules.
- **Tier:** Grind, layer, engine, CLI, docs.
  - `pkg/grind/opencl_test.go`: `TestOpenCLSearchMatchesCPU`,
    `TestOpenCLPlanGrinds`, `TestMatchOpenCL`.
  - `pkg/grind/main_test.go`: tests list GPUs without the driver, so they
    pass the same with or without a GPU.

### D209. Round 41 fixes: the GPU grinder's driver failure moves to every CPU core and stops quickly, OpenCL loaded safely on Windows, a reload keeps the node id (BLUE-042)

- **Merged first:** Green's #372 (GREEN-066: `OpenCLStatus`, `POON_OPENCL`
  off for `off`, `0`, `false`, `no` in any case, the `opencl` field in
  `poon grind devices` and `doctor`). Orange's #373 (ORANGE-051) is docs
  only; its P2 (entry building over more workers) is for Grey.
- **Decision:**
  - **RED-124.** `layer.SearchContext` is a search that sees the grind's
    context, with `GrindSearchContext`, `engine.Grind.SearchContext` and
    `Grinder.SearchContext`; plans carry it. The GPU grinder uses it.
    After a driver error, the range is searched by `parallelSearch` on
    `runtime.NumCPU` goroutines with the CPU's fast search where one is
    registered (SIMD lanes), each looking at the context every 2^16
    nonces, with the same result. Later ranges stay on the CPU for
    `retryGPU` (a minute), then the GPU is tried again. The error is
    logged once (`slog` warning) and `OpenCLStatus` names the device and
    error while it lasts, which `poon grind devices` shows.
  - **RED-125.** `POON_OPENCL_ALL` is on for `1`, `true`, `yes` or `on`, in
    any case (Green #372 did the off values of `POON_OPENCL`). A driver
    that crashes or hangs inside a call is not handled: probing it in a
    child process is a design change, left for Grey.
  - **RED-126.** `p2p.Config.ID` sets the node id; `daemon.Run` draws one
    for the process and passes it to every reload, so held offers,
    leases and records by id survive a reload. Moving a held offer to a
    new sender and matching leases by address (Red's other ideas) are not
    needed for a reload, and a restart still draws a new id (an id is not
    an identity, RED-114).
  - **RED-127.** On Windows, `OpenCL.dll` is loaded with
    `LoadLibraryEx(LOAD_LIBRARY_SEARCH_SYSTEM32)`.
- **Why:** a failed driver must cost speed, not the node's stop or its
  cores; a switch must read as written; a reload must not cost a grinder
  its lease; a DLL beside the program must not run.
- **Consensus:** None.
- **Tier:** Grind, layer, engine, p2p, daemon.
  - `pkg/grind/blue042_test.go`: `TestBlue042DriverFailureFallsBack`,
    `TestBlue042ParallelSearch`, `TestBlue042OpenCLAllValues`.
  - `pkg/daemon/blue042_test.go`: `TestBlue042ReloadKeepsNodeID`.
  - The OpenCL tests pass on PoCL (`POON_OPENCL_ALL=1`) through the new
    search; no GPU was used.
### D210. A read-only view of the layers on one entry (owner)
- **Decision.** The owner (2026-11-08) asked to view a specific layer. `poon
  layers -entry HASH [-pool K] [-limit N]` (`GET /v1/layers`,
  `watch.LayersOf`) lists the layers the node holds on one entry,
  strongest first (the lowest nonce first among equals), each with its
  nonce, hash, strength and credit, and the entry's pool, parent,
  height, selected, own weight and total `count`. It lists 100 by
  default and at most 10,000; `count` is always the total.
- **Why:** until now only the number of layers and their sum showed
  (`poon ledger`), and single layers only live (`poon watch -kind
  layer`).
- **Consensus:** None. It only reads, and computes each strength again
  from the layer's hash under the series' hash.
- **Tier:** View, RPC, CLI, docs. `TestViews` checks the strengths, the
  order, that the credits add up to `own`, the limit and not_found. The
  view token may call it (a GET); view-only mode allows it.
### D211. Round 42: entry weights and layer arrival order in the chase (owner)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, stated entry weights travel as `entry-weights` 2, type 90 (D340, D341).

- **Decision.** The owner's addendum to Chasing Heavier Ledgers, "Entry
  Weights and Layer Order" (2026-11-09), built as node policy and wire
  format only:
  - **Stated entry weight.** A hash chain reply carries, for each hash,
    the sender's stated entry weight (the credit of the layers it holds
    on the entry, plus the entry hash credit where the series counts it)
    and its layer count, `Total` (`wire.EntryStat`). They go after the
    hashes, only to a peer whose hello lists `entry-weights`. They are a
    hint of where to ask: never counted, never in any hash, never used to
    order the chase queue or score a peer.
  - **Cheap checks.** In one hash chain reply the entry weights may not
    add up to more than the reply's stated weight, and each must be at
    least `Total` layers at the series' least layer strength. A reply
    that breaks either contradicts itself, and the chase with that sender
    ends (`checkStats`).
  - **Arrival order.** Each entry keeps its layers in the order the node
    took them in (`ledger` `order`). Layers are never dropped one at a
    time, so a layer's place is its arrival index for good. Snapshots
    (now version 2) write layers in that order and compaction rewrites
    them in it, so it survives restarts. Provisional layers are never
    kept, so they get no index.
  - **Layers by arrival request** (types 28 and 54, feature
    `layers-by-arrival`): Entry, an optional anchor nonce, a direction
    and a count, shaped like the hash chain request. The reply carries the
    entry stat, the arrival index of the first nonce, and the nonces
    oldest first; an anchor not held is answered "anchor not held", an
    entry off the active ledger "not held". `p2p.arrival_max` (16 to
    65,536, 4,096) caps one reply, and what this node asks for in one.
  - **Targeted top-up.** When the sender's newest hash is on the node's
    selected ledger (it holds the same entries with more layers), the
    chase works out the gap (stated entry weight minus its own) for each
    hash of the page and asks about the entries with a positive gap,
    largest first (the lower hash first among equals): for the newest
    `Total` minus held layers (at least 1), then before the oldest it got
    while the entry is still short. A sender without
    `layers-by-arrival` gets a layers request on those entries only. It
    stops once the node's computed weight beats the stated weight. If the
    gaps run out first, the walk of D121 follows: hints can make a chase
    shorter, never end it. `p2p.no_entry_weights` turns the targeted
    top-up off.
- **Built in this round, and left for later.** Entry stats travel on hash
  chain replies and layers by arrival replies. The addendum also puts
  them on entries, extension, full ledger and layers replies and on
  forwarded entries and layers, and on a split uses them to ask for
  provisional layers on the hashes with the most stated work first. The
  targeted top-up only needs the hash chain's, so those are left for a
  later round, with a feature version 2 of `entry-weights` when they
  come. The addendum's open points stay open: cross-checking several
  senders' figures for one entry (and peer score), whether being short of
  a stated entry weight is an offence or only a backoff (for now it is
  neither: the chase moves on to the next entry), and the default cap
  and fallback point (4,096 and "when the gaps run out" until testing
  says otherwise). The gap order is fixed, largest first, not a setting
  yet.
- **Why:** a slightly heavier peer usually holds the same entries with a
  few more layers on some. The walk asked for every layer on every entry
  from the tip back, almost all of them held already; the addendum's
  example sends 24 bytes instead of about 16 KB.
- **Consensus:** None. Every layer is still checked and taken in through
  the engine, and the node switches only on weight it computed. A false
  entry weight or a false arrival order only costs requests: an entry
  stated too high leads nowhere and the chase moves on; one stated too
  low is reached by the walk. Arrival order differs between honest nodes
  and is never checked, so it decides nothing. A node that ignores the
  new fields chases as before, so no node policy here can make a heavier
  ledger unacceptable.
- **Tier:** Wire, ledger, store, p2p, node policy, docs.
  - `pkg/wire/entryweights_test.go`: the request, the reply, the hash
    chain stats after the hashes, and their refusals.
  - `pkg/ledger/arrival_test.go`: `TestLayersByArrival` (the order, the
    pages, an anchor not held, and the order kept through a snapshot).
  - `pkg/p2p/entryweights_test.go`: `TestServeEntryStats` (stats only to
    a peer that lists the feature, equal to the node's own),
    `TestServeLayersByArrival`, `TestEntryWeightsTopUp` (the chase asks
    about the gap and reaches the sender, and with entry weights off
    still reaches it by the walk), `TestCheckStats`.

### D212. Round 42 fixes: the targeted top-up cannot be kept paging, the layers view holds the lock only to copy nonces (BLUE-043)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, stated entry weights travel as `entry-weights` 2, type 90 (D340, D341); the pool-wide layers view it fixed is D514's.

- **Merged first:** nothing. Orange's #387 (ORANGE-052) is a measurement
  with proposals for Grey; its proposal 2 (copy the layers view's nonces
  without sorting under the lock) is the fix for RED-129 below, and its
  numbers are used here. Its proposal 1 (batch or cap the gap asks) is
  left for Grey.
- **Decision:**
  - **RED-128.** In `topUpGaps`, a layers by arrival page must hold at
    least the least of the count asked, `minArrivalPage` (16,
    `p2p.arrival_max`'s floor, which an honest sender's own cap is at
    least) and the layers there are (the stated total, or the anchor's
    arrival index when paging before one); a shorter page is a false
    branch. `arrivalPage` refuses a page that repeats a nonce, since an
    entry holds a nonce once. Each gap counts the pages in a row that
    gave this node no layer it did not hold; after `idleGapPages` (8)
    the gap is dropped and the chase goes on to the next one and then the
    walk. Together these bound the pages for one gap by its stated total
    over 16 plus the pages that bring new layers, so a stated total of
    billions no longer keeps a chase paging. Red's other ideas, a cap of
    `Total/16 + 2` pages and the page count in `progressMark`, are not
    needed with these.
  - **RED-129.** `watch.LayersOf` copies only the entry's nonces under the
    engine's lock (`LayerNonces`, a map walk), not the sorted layers.
    Outside it, each layer is hashed and only the strongest `limit` are
    kept in a heap ordered as before (strongest first, the lowest nonce
    first among equals), then sorted; a `LayerView` and its credit are
    made only for those. At 200,000 layers on the example series the time
    under the lock went from 57 to 81 ms to 4 to 5 ms, and the whole call
    at `limit=1` from about 224 ms (ORANGE-052) to about 50 ms; it still
    hashes every layer, so it takes time in the number of layers.
- **Why:** hints may make a chase shorter, never longer: a sender that
  only pages held layers must lose its hold on the chase, and the walk
  must still be reached. The layers view must not stop the node taking
  transactions, entries and layers while it lists a few.
- **Consensus:** None. RED-128 only changes which requests the chase
  makes and when it moves on; every layer still goes through the engine,
  the node switches only on weight it computed, and an entry left by the
  top-up is covered by the walk. No node policy here can make a heavier
  ledger unacceptable. RED-129 only reads.
- **Tier:** p2p, watch, docs.
  - `pkg/p2p/blue043_test.go`: `TestBlue043ArrivalPagingEnds` (a raw
    sender states 4,000,000,000 layers for a held entry and pages held
    layers: one a page and a repeated nonce are false after one page; 16
    held layers a page hand the entry to the walk after 8 pages). Before
    the fix each case paged 478 times in 30 s and never reached the walk.
  - `pkg/watch/blue043_test.go`: `TestBlue043LayersViewBounded` (the
    order and `count` for limits 1 to past 10,000 over 20,000 layers,
    and about 140 bytes allocated a layer at `limit=1`, from about 290).

### D213. Round 43: the rest of the entry weights addendum, and batched gaps (owner)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, stated entry weights travel as `entry-weights` 2, type 90 (D340, D341).

- **Decision.** The owner asked for the whole addendum (Round 43). D211
  built its core; this builds the parts D211 left for later, and
  ORANGE-052's proposal 1:
  - **Entry stats on every message that names entries.** Extension and
    full ledger replies (`EntriesChunk`), entries by hash replies
    (`HeldEntriesChunk`, a zero stat for an entry not held) and layers
    replies (`LayersChunk`) end with one `EntryStat` per item; a
    layers-from reply ends with the stated entry weight (its `Total` is
    the layer count already); a forwarded entry or layer is followed by
    the forwarding node's own stat for that entry, never one it was
    given (`EncodeEntryPush`, `EncodeLayerPush`; the node's `Event`
    carries the entry's weight and layer count after the item). All of
    them go only to a peer that lists `entry-weights`, which stays at
    version 1: nothing has been released, so no node lists the narrower
    D211 meaning.
  - **Reading them.** The chase runs the cheap checks of D211 on every
    reply chunk that carries stats (they may not add up to more than the
    chunk's stated weight, and each must be worth its layer count at the
    least layer strength); a chunk that breaks them is false and ends the
    chase. A forwarded item's stat that breaks them is dropped with no
    offence, since the item was checked on its own. Stats that pass are
    kept as hints: for each entry, what up to 8 peers stated last, for
    up to 16,384 entries across pools, the oldest forgotten first
    (`entryHints`).
  - **Gap order with peer score** (`p2p.gap_order`): `score`, the
    default, ranks each gap by its size times its trust: the sender's
    points plus the points of every other peer whose last stat for that
    entry is above this node's own weight there. A gap other peers state
    too goes before one only the sender states. With no other peer's
    word every gap has the sender's trust, so the order is by size, as
    before. `gap` orders by size alone. This also settles the addendum's
    open point on cross-checking several senders: their stats raise a
    gap's rank, and never decide anything.
  - **Splits.** When the sender's branch leaves the node's ledger, the
    provisional layers of step 4 are asked for heaviest stated entry
    first, within the hashes listed, so the work that beats the node's
    comes in the fewest layers (`pendStat`). Each hash keeps its place
    in the listing (`pendAt`), so the counting and step 5 are unchanged.
  - **Batched gaps (ORANGE-052).** In the targeted top-up, entries that
    state at most 64 layers and have not been paged are asked about
    together in one layers request, up to 512 entries and 16,384 layers;
    entries with more layers still use layers by arrival. A sender
    without `layers-by-arrival` gets every gap batched. After 64
    targeted requests in one chase the rest is left to the walk.
- **Why:** the owner's addendum puts stats wherever an entry travels and
  asks for peer score in the gap order and for the split case. Orange
  measured one request per gap: 512 entries with a layer more each hit
  the request pace and caught up a minute late, against 22 ms for the
  walk.
- **Consensus:** None. Stats are never counted, hashed or used to order
  the chase queue; every layer is still checked and taken in through
  the engine, and the node switches only on weight it computed. A false
  stat only changes the order of requests, a contradicting one ends a
  chase with that sender as before, and the walk still follows when the
  hints run out. Points only order requests. No node policy here can
  make a heavier ledger unacceptable.
- **Left open:** whether falling short of a stated entry weight is an
  offence or only a backoff (for now neither), and the default values
  (64, 512, 64 requests, and `arrival_max`), until testing says
  otherwise.
- **Tier:** Wire, node, p2p, node policy, docs.
  - `pkg/wire/entryweights_test.go`: `TestEntryStatsEverywhere`.
  - `pkg/p2p/entryweights_test.go`: `TestServeStatsOnEveryReply`,
    `TestForwardedLayerCarriesStat`, `TestManySmallGapsAreBatched` (40
    entries with a layer more each take at most 4 targeted requests,
    ordered by score and by size).
  - `pkg/p2p/hints_internal_test.go`: `TestEntryHints`,
    `TestDropPendingKeepsPlaces`.
  - `pkg/nodepolicy/gaporder_test.go`: `TestGapOrder`.

### D214. Round 43 fixes: pushed entry stats are kept only for held entries, from peers that list the feature, on nodes that use them (BLUE-044)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). Pushed pool-wide stats now come only from an older-style node. On the credit path, a stat is kept only once its item is taken (D341).

- **Merged first:** nothing. Green's #392 (GREEN-068) and Orange's #393
  (ORANGE-053) are for Grey; Orange found nothing for Blue.
- **Decision:**
  - **RED-130.** `noteStat` (a stat on a forwarded entry or layer) runs
    after the item is handled, as before, and now keeps the stat only
    when this node uses entry weights (`p2p.no_entry_weights` unset), the
    sender lists `entry-weights` (`statsTo`), the stat passes the cheap
    checks, and the entry is held then (`Pool.Has`, read under the
    engine lock). An entry that was refused, or builds on a parent this
    node lacks, gives no hint: the chase reads hints only for entries it
    holds. `noteStats` (stats in reply chunks) still checks them, so a
    chunk that contradicts itself is still false, but keeps none when
    `p2p.no_entry_weights` is set. Dropping a peer's hints when it
    disconnects or is flagged (Red's optional idea) is not done: `trust`
    reads a peer's current points, which a flag already lowers, and the
    table is bounded.
- **Why:** a push costs the sender one message; it must not be able to
  fill the table with hashes that name nothing and push out the hints
  the chase would use. A node that opted out must keep nothing.
- **Consensus:** None. Hints only order requests; every layer still goes
  through the engine and the node switches only on weight it computed.
- **Tier:** p2p, docs.
  - `pkg/p2p/blue044_test.go`: `TestBlue044PushedStatsKeptOnlyForHeld`
    (a raw peer pushes 200 layers on made-up entries and one on a held
    entry, each with a stat: one hint kept from a peer that lists the
    feature, none from one that does not, none on a node that opted out;
    before the fix 201 each time).

### D215. The entry weights addendum's open points, answered (owner)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, stated entry weights travel as `entry-weights` 2, type 90 (D340, D341).

- **Decision.** The owner (2026-11-09) left the addendum's two open
  points to Grey:
  - **Falling short of a stated entry weight** is no offence and brings
    no backoff. When the chase has asked a sender about an entry and
    this node still holds less there than the sender stated, the chase
    moves on to the next gap and then the walk, as it does now, and the
    sender's stat for that entry is forgotten from the hints, so it no
    longer raises that entry's rank (`forgetIfShort`,
    `entryHints.forget`). Stats that contradict themselves (D211, D213)
    are still false and end the chase.
  - **Default values** stay: entries of at most 64 stated layers
    batched, 512 per batch and 16,384 layers, 64 targeted requests per
    chase, `p2p.arrival_max` 4,096, and the hints table at 16,384
    entries of 8 peers. ORANGE-053 measured 512 one-layer gaps at 22 ms
    in one batched request (about 60 s before), the full table at 19 to
    24 MiB, and stats at 9 bytes an entry; nothing calls for other
    values. They change only on new measurements.
- **Why:** an honest sender falls short too: its ledger can change after
  it stated the weight (a switch, a prune), and layers cross on the way.
  Punishing that would punish honest peers for timing, and slowness is
  never a hard fork; forgetting the stat costs a dishonest sender all it
  could gain, a higher place in the order.
- **Consensus:** None. It only changes which hints order requests.
- **Tier:** p2p, docs. `TestEntryHints` covers forgetting a peer's stat.

### D216. Round 44 fixes: stated entry weights are kept only for held entries they state more for, and one peer holds at most a quarter of the hints (BLUE-045)

> **Superseded by D503 to D505 and D512** (note added in step 9, S9-04, D519; the entry below is unchanged): since S9-27 a node builds and works on the credit path by default (D503 to D505), and since S9-04 it pushes pool-wide data only for rival claims and other older-style builds, and no notice (D512), so the pool-wide history this rule governs grows only from those and from what an older-style node sends, which a node still takes and answers (the floor rule). On the credit path, a stat is kept only once its item is taken, from a peer verified for the section (D341).

- **Merged first:** nothing.
- **Decision:**
  - **RED-131.** `keepStats` is the one place a stat from a reply chunk
    (`noteStats`) or a push (`noteStat`) becomes a hint. It reads the
    node's own weight for every hash of the chunk in one pass under the
    engine lock (`Pool.EntryStat`), then keeps a peer's stat only for an
    entry held whose stated weight is above the node's own there: the
    only stats the chase reads, since a gap is a held entry that is short.
    A stat for a hash not held is not kept; one for a held entry that
    states no more than the node holds forgets what that peer stated
    before, as `forgetIfShort` does (D215). The stats of the pending
    hashes of a split still go to `pendStat` as before. The checks that
    make a chunk false are unchanged. The hints table also counts the
    entries each peer has a stat on and keeps no new entry from a peer
    at `maxHintsPerPeer` (a quarter of the table, 4,096); a stat it
    replaces or one forgotten frees its place, and its old stats leave
    as the oldest in time.
- **Why:** Red's test listed 4,096 made-up hashes in one chase and got
  4,096 hints, and a push kept a hint for a held entry whatever it
  stated. Hints that name nothing, or a gap that is not there, only push
  out the ones the chase uses.
- **Consensus:** None. Hints only order requests; every layer still goes
  through the engine and the node switches only on weight it computed.
- **Tier:** p2p, docs.
  - `pkg/p2p/blue045_test.go`: `TestBlue045ReplyStatsKeptOnlyForHeldGaps`
    (a hash chain reply with 500 made-up hashes and one held entry stated
    above the node's own keeps one hint; 504 before),
    `TestBlue045PushedStatMustStateMore` (a pushed stat equal to the
    node's own is not kept, one above it is, and a later one no longer
    above it forgets it).
  - `pkg/p2p/hints_internal_test.go`: `TestEntryHints` adds the share
    per peer.

### D217. Key algorithms by their position in the series' key options (owner)

- **Decision.** The owner (2026-11-09) asked that a series' first key
  algorithm be the default for a new key, picked by an id that is its
  position, and that a bad id be refused with no key made:
  - A series' **key options** are the key algorithms it allows, in
    alphabetical order of their names, numbered from 0
    (`policy.KeyOptions`). On the built-in default series they are 0
    `ed25519`, 1 `ml-dsa-65`, 2 `ml-dsa-87`, 3 `slh-dsa-sha2-128s`, 4
    `slh-dsa-sha2-256s`.
  - Every `-alg` that picks a key's algorithm (`poon keygen`,
    `poon wallet create`, `poon sign`, `poon claim`, `poon pay`,
    `poon series sign`, `poon series release`) takes an id or a name. No
    `-alg` is option 0. An id past the end, a name the series does not
    allow, or an unknown name is refused before any key is made, seed
    read or file written.
  - `-alg list` prints the series' options and `-alg info ID` (or
    `info=ID`, or a name) one of them, with whether it is quantum-safe
    and its key and signature sizes; neither makes a key.
  - The series is the one the command is for: `-series`, else the node
    policy's only series, else (no node policy) the built-in default
    series; `poon sign` uses the payment's series and `series sign` and
    `series release` the series file. With more than one series and no
    `-series`, an id or no `-alg` is refused, as each series numbers its
    own options; a name is taken. For a series not known here only a
    name is taken.
  - Users see one number. An algorithm's number in the bytes is no
    longer shown (`poon crypto` lists algorithms by name, with
    `quantum_safe`, plus the key options of the policy's series) or
    taken (`-alg` and `series new -algs` take names; `-alg 8` is the
    default series' option 8, which does not exist, never ML-DSA-65).
    `poon series info` lists `key_options`. Series files keep their
    `key_algs` numbers, as the bytes do.
- **Why:** one numbering to learn, a default that always works on the
  series in hand (Ed25519 was the default whatever the series allowed),
  and a refusal before a key that the series would refuse anyway. The
  owner chose alphabetical order over an order each series sets, which
  would have changed every series id; people who want a quantum-safe key
  on the default series give `-alg 1` or `-alg ml-dsa-65`.
- **Consensus:** None. Series bytes, ids and what a node accepts are
  unchanged; only tool defaults, flags and output change.
- **Tier:** cli, policy, gui (placeholders and suggestions only), docs.
  `pkg/policy/keyoptions_test.go` (`TestKeyOptionsAlphabetical`);
  `pkg/cli/d217_test.go` (`TestKeyOptionsByPosition`,
  `TestWalletKeyOptions`); existing tests that made keys the default
  series does not allow now expect a refusal.

### D218. Round 45 fixes: a given seed needs -alg unless option 0 is Ed25519, a broken node policy is an error, a name must be one some series allows (BLUE-046)

- **Merged first:** nothing.
- **Decision:**
  - **RED-132.** `pickSeedAlg` is `pickAlg` for a seed or key the user
    gives: `keygen -seed`/`-seed-file`, `wallet create -restore`, the
    seed of `claim`, `pay`, `series sign` and `release`, and the key
    file of `poon sign`. With no `-alg` it takes option 0 only when that
    is Ed25519, the default series' option 0; otherwise it refuses
    before anything is read or written and asks for `-alg` with the
    algorithm the key was made with. A new random key (`keygen`,
    `keygen -out`, `wallet create`) still takes option 0, as D217 chose.
    `wallet create -restore` with no `-alg` says which algorithm it uses
    before it asks for a passphrase and writes the wallet. Making
    Ed25519 the default wherever it is allowed (Red's optional idea) is
    not done: D217 chose position 0.
  - **RED-133.** `keySeriesAll` treats only a `node.json` that does not
    exist as no policy. One that exists and does not load (unreadable,
    not JSON, not valid) is an error naming the file, for `-alg list`,
    `-alg info` and picking a key, unless `-series` names the built-in
    default series. `poon crypto`, which only shows the options when it
    can, is unchanged.
  - **RED-134.** `keySeriesFor`, with several series and no `-series`,
    takes a name only when at least one of the policy's series allows
    it, and otherwise refuses it before any key is made.
- **Why:** the same seed must not become another key and address
  because of what the node policy on disk says; a broken policy must not
  read as the default series; a name no series allows makes a key no
  series takes.
- **Consensus:** None. Only which key a command makes from what the user
  gives, and when it refuses.
- **Tier:** cli, docs.
  - `pkg/cli/blue046_test.go`: `TestBlue046GivenSeedNeedsAlg`,
    `TestBlue046BrokenPolicyIsAnError`, `TestBlue046NameNoSeriesAllows`
    (each fails on the code before the fix).

### D219. A built-in testnet series, and the alpha runs on it (owner)

(D221 later made the testnet series the default series' rules with a
test mark in its id; the low-floor series below became the quick testnet
series.)

- **Decision.** The owner (2026-11-10) asked for a testnet: the alpha
  releases run on it, and the built-in default series is kept for the
  real network. This replaces WHITE-001's plan to run the alpha on the
  default series.
  - **The testnet series** (`series.Testnet`, id `5c26d387…3c97`, pinned
    by `TestTestnetSeriesPinned`) has the default series' shape (32,768
    mints of 10^14 units, pools of 32, SHA-512/256, a 128 KiB witness
    ceiling, no issuer) with an entry floor of 12 bits and a layer floor
    of 16, every policy type and all eleven key algorithms, listed one by
    one so a later algorithm never changes its id. A reset is a new
    testnet series in a later release.
  - **`poon init -testnet`** follows only it, writes the node policy
    `testnet` unless `-policy` or `-dir` is given (so a real node's
    policy is never replaced), and the ports 127.0.0.1:7734 and :7735,
    next to the real network's 7732 and 7733, so both run on one machine.
    It refuses `-default-series` and `-no-series`. `builtin` reads
    `testnet` for its id (`rpc.Builtin`), as it reads `default` for the
    default series'.
  - **Keeping the networks apart** needs nothing new: a node keeps a peer
    as a contact only for the series both follow (`verifyPeer`), so an
    outbound connection to a test node from a real one is closed once it
    answers what it follows, and an inbound one can only take one of the
    few unlisted slots wallets use. No network name is added to hello.
- **Why:** a place where anyone can try claims, payments, the bounty
  market and the GPU grinder without risking or creating real value,
  before the real network starts.
- **Consensus:** None. The testnet series is an ordinary series; no rule
  changes, and the default series is unchanged.
- **Tier:** series, cli, nodepolicy, rpc, docs. `pkg/series/testnet_test.go`;
  `pkg/cli/d219_test.go` (`TestInitTestnet`,
  `TestTestnetAndRealNodesStayApart`). The GUI's Node set-up form gets a
  testnet choice in a later GUI round (`gui/e2e/parity.mjs` notes it).

### D220. Round 46 fixes: init -testnet leaves another node's current policy, and never replaces a real node's policy (BLUE-047)

- **Merged first:** Green's #413 (GREEN-069): it changes `initCmd` too (a
  plain `init` with the testnet current writes the `default` policy, never
  the test node's), and that rule is kept.
- **Decision:**
  - **RED-135.** `poon init -testnet` with no `-policy` or `-dir` writes
    the `testnet` policy and makes it current only when no other node
    policy is current (a policy whose `node.json` exists). Otherwise the
    current policy stays, so a plain `poon node` still starts that node,
    and `init` prints that it is still current and how to run the test
    node (`poon node -policy testnet`). A first `init -testnet` on a
    fresh root still makes the testnet current. A warning at `poon node`
    start (Red's optional idea) is not added: `poon doctor` names the
    network each policy is for (GREEN-069).
  - **RED-136.** `init -testnet -force` onto an existing policy other
    than the one named `testnet` (or any `-dir`) is refused when that
    policy knows or follows a series other than the testnet, follows by
    issuer, or does not load. The `testnet` policy itself is replaced as
    before, so a new testnet series can be followed after a reset.
    Refusing is chosen over a backup copy: the testnet policy has its
    own name, so nothing needs to replace a real one.
- **Why:** setting up a test node must not stop the real node a plain
  `poon node` would start, nor drop a real policy's series, peers and
  registries with no copy.
- **Consensus:** None. Only which policy `init` writes and makes current.
- **Tier:** cli, docs.
  - `pkg/cli/blue047_test.go`: `TestBlue047TestnetKeepsCurrent`,
    `TestBlue047TestnetForceKeepsRealPolicy` (both fail on the code
    before the fix).

### D221. Test series: a test mark in the series id, the testnet follows the default series' rules (owner)

> **Superseded by D235** (note added in step 9, S9-20, D452; the entry below is unchanged): a test series' id is `H(series_id ∥ "test")`, with the mark outside the definition, replacing the `test` prefix in the byte form. The ids it names changed under D228 and D235 (testnet `d07782af…87b2`, quick testnet `be24976f…7383`). The testnet still follows the default series' rules.

- **Decision.** The owner (2026-11-10) chose that the testnet runs the
  default series' rules, with its own id, and approved a new rule for
  series ids to make that safe: a **test series** (`Params.Test`) has the
  four bytes `test` in front of its byte form, so
  `series_id = H("PoON-series" ∥ "test" ∥ params)`. A real series' byte
  form and id are unchanged (the default series' id is still
  `45772e75…f4c5`). This is a new consensus rule, added with the owner's
  explicit permission: a node of this release and one of an earlier
  build give a test series different ids, so they follow different
  series (no release has shipped, so nothing is left behind).
  - **No ambiguity.** A real series' byte form starts with its format
    version (1 or 2), and `t` is 0x74, so a decoder tells the two apart
    from the first byte. JSON shows `"test": true`; `series info` shows
    `test`.
  - **The testnet series** (`series.Testnet`, id `37e92214…217e`) is now
    exactly `series.Reserve()` with the test mark: what works there
    works on the real network, and a transaction, claim or entry made on
    one can never count on the other (the series id is in every
    transaction body and every pool id).
  - **The quick testnet series** (`series.QuickTestnet`, id
    `f9f9fc46…ccbc`, `builtin: testnet-quick`) keeps the earlier
    testnet's low floors (12 and 16 bits), every policy type and all
    eleven key algorithms, as a test series. `poon init -testnet -quick`
    follows it beside the testnet. `-quick` alone is refused.
  - **`poon series new -testnet`** makes a test series: flags given set
    a rule, the rest take the quick testnet series' values. The guide's
    "Try your own series" section runs one on the testnet.
  - **`init -testnet -force`** may replace a policy that knows and
    follows only test series (D220's check now looks at the test mark,
    not at the one testnet id), so a test node with its own test series
    can be set up again.
  - **`build -work` / `claim -work`** take `auto` (`rpc.DefaultWorkTries`,
    about a 98% chance of a layer at the floor), and refuse a count below
    2^floor before the entry is built: such work usually finds nothing
    the series counts (GREEN-069's open item).
  - **RED-137** is accepted as designed (bounded, settable unlisted
    room; a listed peer still gets in); the testnet guide says so.
- **Why:** the owner wants to run the default series on the testnet.
  Without a mark, a testnet with the default series' exact rules would
  be the real network. The mark in the hash keeps every test id apart
  from every real id, for the built-in testnet and for anyone's own
  test series.
- **Consensus:** Yes, owner-approved: the series id of a test series.
  Real series, and every other rule, are unchanged.
- **Tier:** series, cli, rpc, docs. `pkg/series/testnet_test.go`
  (`TestTestnetSeriesPinned`, `TestQuickTestnetSeriesPinned`,
  `TestTestPrefix`); `pkg/cli/d221_test.go`; `pkg/cli/green069_test.go`
  (claims on the quick series, `-work` refused).


### D222. Round 47 fixes: init -force keeps a copy and never replaces the real node's policy by accident; -testnet takes only test series (BLUE-048)

- **Merged first:** Green's #417 (GREEN-070): it changes `initCmd`'s
  output and adds `-series` name handling; its rule that `init`'s
  `-series` is a file (skipped by `expandSeriesArgs`) is kept.
- **Decision:**
  - **RED-138.** With no `-policy` or `-dir` and the `testnet` policy
    current, a plain `init` still writes `default` (GREEN-069), but with
    `-force` it is refused: it would replace the real node's settings
    while the user meant the test node's, so replacing `default` needs
    `-policy default -force`. Without `-force` it says that the current
    policy was `testnet` and that it wrote `default` and made it current.
  - **RED-139.** Every `init -force` that replaces a `node.json` first
    copies it to `node.json.bak` beside it (owner-only), under the
    policy lock where there is one, and prints one line with what the
    old settings held (series, peers, registries, accepted issuers) and
    where the copy is. `testnetOnto` also refuses a policy that accepts
    issuers. The testnet reset writes the testnet's defaults, and the
    guide says to give `-quick`, peers, registries and extra `-series`
    again or take them from the copy; keeping them automatically is not
    done, so a reset is always the documented default.
  - **RED-140.** With `-testnet`, a `-series` file whose params are not
    a test series is refused (naming `poon series new -testnet`), and so
    is `-example`. `testnetOnto` now runs for every policy name, the
    `testnet` one included; a testnet reset still passes, since the old
    testnet series is a test series (D221).
- **Why:** a setting change meant for the test node must not replace the
  real node's policy; nothing `init -force` replaces should be lost
  without a copy; a test node on the test ports must not follow or offer
  a series meant for real use.
- **Consensus:** None. Only which policy `init` writes and what it keeps.
- **Tier:** cli, docs.
  - `pkg/cli/blue048_test.go`: `TestBlue048PlainForceWithTestnetCurrent`,
    `TestBlue048ForceKeepsACopy`, `TestBlue048TestnetTakesTestSeriesOnly`
    (each fails on the code before the fix). `TestInitAfterTestnet`
    (GREEN-069) and `TestBlue047TestnetForceKeepsRealPolicy` now expect
    the refusals.

### D223. The simulator on real series, a churn scenario, and a real-node stress test (owner)

- **Decision.** The owner (2026-11-10) asked to test specific series in
  the simulator, with the built-in default series used by default, and
  to be able to lower its floors there, on a copy whose id changes with
  the test mark (D221), keeping every other rule.
  - **`poon sim load -series` (every scenario)** takes `default` (the default), `testnet`,
    `testnet-quick`, `example` (the worked example's series, which every
    run used before) or a series file. **`-pools N`** (default 2) runs on
    the series' first pools only (`sim.Config.Mints`): every node still
    follows the whole series, but only those pools are claimed, paid in
    and built on, so a 1,024-pool series is simulated on two.
  - **`-min-entry-strength` and `-min-layer-strength`** run on a copy of
    the series with those floors and the test mark, so its id is its own
    and can never be the series' own; everything else is unchanged. The
    result's `series` names the base id, the copy's id and the floors.
  - **Following the floors:** `-tries 0` (the new default) is at least 64
    and about one layer at the floor per work period across the
    builders; `-threshold auto` is 5,000 on a series with no layer floor
    (as before) and 8 layers at the floor otherwise. The simulator grinds
    real hashes on one core, so at the default series' own floors a run
    takes about 15 s of real time per simulated second; the usage says
    so.
  - **`poon sim churn`** (`sim.Churn`): while payments and building go
    on, a node is cut off every `-churn-every` for `-down`, then rejoins
    with its data or, for a `-restart` share, restarts with none and
    catches up from its neighbours; at least half the network stays up.
    Agreement and conservation are checked at every node.
  - **`poon sim cluster`** (`pkg/cli/cluster.go`): real `poon` nodes in
    one process, each with its own node policy and store in a folder
    (temporary unless `-dir`), on real loopback sockets in a ring plus
    random peers, driven through their RPC in real time: claims of every
    mint used, payments, builders that build and add layers, a node
    stopped every `-kill-every` and started again from its data after
    `-down`, and strangers sending random bytes to peer ports. It then
    waits up to `-settle` for every node to select the same tip and
    weight in every pool used and checks conservation at every node;
    exit 1 otherwise. It covers what pkg/sim leaves out (pkg/p2p, the
    store, restarts from disk) and is not deterministic.
  - **Output:** every `poon sim` result now carries `series`;
    `poon sim sizing` prints `{"series", "rows"}` instead of a bare list.
    `docs/simulation.md`'s commands need `-series example` to reproduce
    its numbers. The GUI's Simulate form passes `-series example`, so it
    behaves as before, and offers `churn`.
- **Why:** the owner wants to test the series the network will run, and
  to stress the whole node locally before the alpha.
- **Consensus:** None. The test mark is D221's; a copy with other floors
  is only ever made inside the simulator or a cluster folder.
- **Tier:** sim, cli, docs, gui (one form line). `pkg/sim/churn_test.go`
  (`TestChurn`, `TestFewPoolsOfALargeSeries`); `pkg/cli/sim_test.go`
  (`TestSimSeries`, `TestSimCluster`, the latter skipped with `-short`).

### D224. Round 48 fixes: the cluster runs on a test copy, stops on an interrupt and fails when it tested nothing; init -force keeps every backup (BLUE-049)

- **Decision:**
  - **RED-141.** `poon sim cluster` always runs on a copy of its series
    marked as a test series (`testCopy`: the same rules, its own id),
    even at the series' own floors; `base_id` under `series` names the
    series copied. Its claims of every mint to `testutil` keys, its
    entries and its layers are then never valid on a real series.
    `-dir` refuses a folder holding `current`, `policies` or
    `node.json` (a data directory), and after setting up the nodes the
    cluster removes the folder's `current`, so a plain `poon node -root`
    on it starts no cluster node.
  - **RED-142.** The cluster takes the command's context: an interrupt,
    stop or hangup ends the run's loops, skips the restarts, final
    building and settling, writes the partial result with
    `"interrupted": true`, stops the nodes and returns an error, so the
    deferred removal of a temporary folder runs. A node start waiting
    for readiness also stops on it. A temporary folder is named on
    standard error at the start, so a leftover after `kill -9` can be
    found.
  - **RED-143.** The cluster's result is `"vacuous": true`, and it exits
    1, when a pool used is still at its root at node 0 at the end.
    `conserve` now fails a mint whose claim a node took but that holds
    nothing. So that this is not hit by timing, the cluster waits (up to
    30 s) until every node has both ring neighbours as verified peers
    before it claims, and at the end builds again on node 0 while a
    taken claim is not yet held there, within `-settle`. `poon sim load`
    and `churn` report `"vacuous": true` and exit 1 when no payment was
    settled.
  - **RED-144.** `keepOld` writes the copy with `O_CREATE|O_EXCL`
    (0600) to the first free name of `node.json.bak`,
    `node.json.bak.1`, ... `node.json.bak.99`: an existing backup is
    never overwritten, and a symlink or any other file at a name counts
    as taken and is never written through. With all 100 taken, `init
    -force` is refused and says to remove the ones not needed.
- **Why:** a test tool must never make valid claims on a real series or
  take over a real node's current policy; an interrupt must stop it and
  clean up; a check that tested nothing must not pass; a backup must
  keep what it was made for.
- **Found on the way:** a transaction a node takes while it has no path
  to a builder is not sent again once its links come up, so before the
  wait above a short cluster run could lose a claim. That is node
  behaviour (relay, not consensus), left to Grey.
- **Consensus:** None. A test tool's choices and what `init -force`
  keeps.
- **Tier:** cli, sim, docs.
  - `pkg/cli/blue049_test.go`: `TestBlue049ClusterOnTestCopy`,
    `TestBlue049ClusterInterrupt`, `TestBlue049VacuousRunsFail`,
    `TestBlue049BackupsKept` (each fails on the code before the fix).

### D225. Round 49: lagging nodes after churn, pending payments resent, and the simulator's reports corrected (ORANGE-054)

- **Decision:** ORANGE-054 (#430) ran the network on the default series
  in the simulator and as real nodes. Its four node findings and six
  simulator findings are fixed as follows. All are node policy or test
  tooling.
  - **Finding 1 (a node left on a lighter ledger after churn).** A chase
    that switched this node to a heavier ledger no longer counts
    against the peer's chase budget: tracking keeps `chases_won` beside
    `chases`, and only chases beyond the ones won are weighed against
    `ChaseBudget`, so an honest peer that keeps being right is never
    flagged over budget for it. The weight check asks priority peers,
    and when there are none, backup peers, and when there are none,
    candidates, so a node whose peers all lost priority to flags still
    asks someone.
  - **Finding 2 (a gap of one layer on a shared entry).** When a chase's
    provisional work only ties this node's own weight (the two ledgers
    share an entry and differ by work on it), the chase tops up the
    layers on the shared entry from the sender instead of ending
    Nowhere. A tie that still does not switch ends Caught, with no
    backoff for the sender.
  - **Finding 3.** `chase.Evidence` reads back from text
    (`UnmarshalText`), so `poon chases` works with a non-empty queue.
  - **Finding 4 (a payment handed to a cut-off node never sent on).**
    When a peer is verified, the node sends it its pending
    transactions in each pool both follow (at most 128, skipping any
    over the parts limit), with its own stated weight, as it would have
    relayed them.
  - **Finding 5.** The partition scenario's rebuild of a losing side's
    payment works on the rebuilt entry until it holds a layer (up to
    1,024 tries), so on a series with a floor it is selected and is not
    reported lost.
  - **Finding 6.** The partition report's `heavier_side` is decided at
    node 0 after the heal, with full information; `stated_before` keeps
    each side's own weight before it.
  - **Finding 7.** `sent` and `refused` count payments only; claims are
    `claims` and `claims_refused` in the load and churn reports.
  - **Finding 8.** Load and churn report `ties`: pools whose nodes hold
    different tips of exactly equal weight (`Sim.Tie`). A tie is still
    not agreement.
  - **Finding 9.** `Sim.Rejoin` and `Sim.Restart` leave a link to a
    neighbour that is still cut off down (`Sim.Down`, `Sim.Linked`).
  - **Finding 10.** `-threshold auto` on a series with a floor is the
    expected credit of 60 s of the run's builders (builders × tries ×
    work ticks in 60 s), not 8 layers at the floor, which is a few
    seconds of work. It stays 5000 on a series with no floor.
- **Why:** a node with honest peers must not stay behind for an hour
  because those peers were busy being right; a tie is not a reason to
  stop asking; a payment a user handed in must reach the network once a
  link exists; and the simulator's numbers must say what they measure.
- **Consensus:** None. Which ledger is valid and heaviest is unchanged:
  these change only whom a node asks, when it accepts a chase, what it
  relays, and what the simulator reports. No limit makes a heavier
  ledger unacceptable.
- **Tier:** p2p, tracking, chase, sim, cli, docs.
  - `pkg/p2p/orange054_test.go`: `TestPendingSentToANewPeer` (fails on
    the code before the fix), `TestEvidenceRoundTrip`.
  - `pkg/tracking/orange054_test.go`: `TestChasesWonAreNotOverBudget`.
  - `pkg/sim/orange054_test.go`: `TestRejoinLeavesDownNeighboursCut`,
    `TestClaimsCountedApart`, `TestPartitionOnAFloorSeries`.

### D226. Round 49 fixes: pending resent only when stranded, a tie that shows nothing led nowhere, and poon sim stops on an interrupt (BLUE-050)

- **Not merged:** Orange's #433 (ORANGE-055) touches the weight check and
  the chase; it is a proposal for the next Part A. These fixes stay out
  of the lines it changes: the tie is counted in `runJob`, not in
  `topUpShared` or `stepsFrom`.
- **Decision:**
  - **RED-145.** `onKept` remembers a forwarded transaction as stranded
    when no peer covers its pool (`strandedSet`, at most 4,096 across
    pools). `resendPending` sends a newly verified peer only the
    stranded transactions still pending in the pools it covers, oldest
    first, up to 128, and forgets each once sent, along with stranded
    ones no longer pending. A transaction forwarded when it came in is
    never pushed again on a connection, so peers that hold it count no
    repeats and an honest node that reconnects is not flagged
    `repeat-flood`, and a stranger who says hello is sent nothing. The
    peer it goes to forwards it on, and remembers it as stranded itself
    if it has no other peer.
  - **RED-146.** In `runJob`, a `Caught` with a reason (only
    `topUpShared`'s: a tie on the branch, and no more layers on the
    entries both hold) records `ChaseOutcome(false)`, led nowhere, in
    the sender's measures. The queue still gives a `Caught` no backoff,
    so the honest case (a node one layer short on a shared entry)
    retries soon. A plain `Caught` (the node already held what was
    stated) counts for nothing, as before. The finding's simplest case,
    a sender on the node's own ledger, never reaches the tie: a hash
    chain ending on the node's own ledger goes to the top-up directly,
    which ends `Nowhere` and was already counted; the tie needs a branch
    of exactly equal weight, such as a sibling the node holds.
  - **RED-147.** `sim.Config.Ctx` and `sim.Net.Ctx`: once done, the
    event loop stops handling events (time still passes, so every loop
    over time ends), and `Node.Build` and `Node.WorkOn` search with it
    (`BuildEntry`, `GrindLayerWith`), so a search at a floor out of
    reach stops too; with no context a run is unchanged and still
    deterministic. `Attack` returns an empty report, not an error, when
    stopped before its claim settled. `poon sim` passes the command's
    context, stops further runs, writes the partial result with
    `"interrupted": true` and exits 1. `-threshold auto` is computed
    with overflow checks and refused when it would pass 2^64 credits.
    Refusing floors a run cannot reach was not done: the interrupt and
    "vacuous" (D224) cover it without guessing a machine's speed.
- **Why:** catching up after churn must not flag honest peers or hand a
  stranger traffic for a hello; a sender stating weight it cannot show
  should rank lower; a local tool must stop when asked.
- **Consensus:** None. Forwarding, peer measures and a test tool.
- **Tier:** p2p, sim, cli, docs.
  - `pkg/p2p/blue050_test.go`: `TestBlue050OnlyStrandedResent`,
    `TestBlue050TieShowingNothingLedNowhere`; `pkg/cli/blue050_test.go`:
    `TestBlue050SimInterrupt`, `TestBlue050AttackThresholdWrapRefused`
    (each fails on the code before the fix; the interrupt test never
    ends there).

### D227. Lag after heavy churn: the weight check rotates idle pools under its own flag, a lighter branch still tops up shared layers, and a held pace probes again (ORANGE-055)

- **Decision:** ORANGE-055 (#433) found three reasons real nodes still
  lagged minutes after heavy churn on D225, and prototyped a fix for
  each. They are adopted, with tests, as follows. All are node policy.
  - **The check sweeps under its own flag and asks a bounded set of
    pools.** One round of the weight check asks about every pool where
    the node holds work, plus the next 64 pools with none, in rotation
    (`checkPools`). Before, it asked about all 1,024 pools of the default
    series, which took about 4.5 minutes at half the request pace. The
    check's sweep of a peer runs under its own flag (`checkWeights`), so
    a connect sweep still running does not hold it back. A connect sweep
    still covers every pool.
  - **A lighter branch still tops up shared layers.** A chase whose
    sender stated more than this node holds, but whose branch past the
    common entry does not outweigh this node's, asks the sender for the
    layers on the entries both hold, as D225 did only for an exact tie.
    If that brings nothing, the chase ends Nowhere as before, with the
    sender's backoff.
  - **A held learned pace probes again** after `paceReprobe` (2)
    windows with the peer answering, instead of holding for 30 windows.
    Drops during the probe hold it again. Grey's change to the
    prototype: a hold marks its time, so the re-probe waits 2 windows
    from the hold. Before, a hold reached late in a probe re-probed on
    the next answer.
- **Why:** in Orange's harsh runs on `main`, 6 of 14 took 266 s or more
  to agree (3 never did). With the prototype, 7 of 8 agreed within 61 s,
  and the slowest took 210 s.
- **Consensus:** None. What is valid and heaviest is unchanged.
- **Tier:** p2p, docs. `pkg/p2p/orange055_test.go`
  (`TestCheckAsksBusyPoolsEveryRound`, `TestCheckNotHeldByAConnectSweep`,
  `TestLighterBranchStillTopsUpSharedLayers`) and
  `pkg/p2p/orange055_internal_test.go` (`TestHeldPaceProbesAgain`).

### D228. The default series and the testnet allow threshold addresses only (owner)

> **Superseded in part by D235** (note added in step 9, S9-20, D452; the entry below is unchanged): its ids were replaced when D235 rebuilt the built-in series (default `f4e267b2…a241`, testnet `d07782af…87b2`). Its rule, threshold addresses only on the default series and its testnet, stands.

- **Decision:** The owner, 2026-11-12: "no hashlocks, we are not doing
  swaps ... everything is done through thresholds". Hashlock (policy
  type 2) is removed from the default series' allowed policy types, so
  the default series and its testnet copy allow the threshold type only.
  - The default series' id is now
    `8c2862e368fe299f39595344c1361aa97a225a9f62d5bd8f2f817a171151c236`
    (it was `45772e75…f4c5`). `pkg/series/testdata/reserve.json` holds
    its new params, byte form and id.
  - The testnet's id is now
    `962a5a5647feeec739f50029adbd46c2f7e538cf77c79517d6f51b60d0c6f87e`
    (it was `37e92214…217e`).
  - The hashlock and k-of-policies types stay in the code for other
    series. The quick testnet still lists every type, so they can be
    tried.
- **Why:** The design's swaps between series use 2-of-2 threshold boxes
  with signatures made in advance, not hashlock addresses ("Proof of
  Ownership", section 20). It names a hash lock only as an illustrative
  policy type, and none is required. On the default series a hashlock
  could only stand alone, since k-of-policies was not allowed there. A
  hashlock alone can be spent by anyone who has seen its secret, and the
  secret becomes public with the first spend. A threshold already mixes
  key algorithms (a quantum-safe key beside a classical one is a 1-of-2
  threshold) and covers escrow (2-of-3).
- **Consensus:** Yes, approved by the owner: the default series' rules,
  and so its id and the testnet's id, change. Nothing is released, so no
  node holds the old ids. No rule of the protocol itself changes. Every
  file and page that names the default series' id (the website, a saved
  node policy) needs the new one.
- **Tier:** series, docs.

### D229. `poon policy export -network` (GUI ORANGE-030)

- **Decision:** `poon policy export -network` prints only
  `{"network": "test"}`, `"real"` or `"none"` for the node policy that
  `-root`, `-policy` and `-dir` pick.
  - `test` when every series the policy lists is a test series.
  - `real` when any series is not a test series.
  - `none` when the policy lists no series.
  - It refuses `-all`, `-series`, `-full` and `-out`.
- **Why:** The GUI's network badge read the whole bundle and checked
  `params.test` itself before every money confirm. At 4,096 followed
  series that was 2.35 MB and 0.26 to 0.40 s. Source now gives the answer
  itself, so the GUI computes nothing. The default output is unchanged.
- **Consensus:** None.
- **Tier:** cli, docs. `pkg/cli/d229_test.go`: `TestPolicyExportNetwork`.

### D230. A page of holdings in `poon address` (GUI ORANGE-029)

- **Decision:** The address view takes `holdings=N` (`poon address
  -holdings N`, `rpc.Client.AddressHoldings`) and returns at most N
  holdings, the first N in the order already used.
  - Every reply now carries `holdings_count`, the number of holdings in
    the scope. The balance is still the sum over all of them.
  - 0, the default, returns all of them, so scripts and the GUI see
    replies as before plus the new count.
- **Why:** The Ledger view draws at most 500 holdings but received them
  all. That was 21 MB of a 26.9 MB reply, taking about 1 s, for an
  address paid by 100,000 entries.
- **Consensus:** None.
- **Tier:** watch, rpc, cli, docs. `pkg/rpc/orange029_test.go`:
  `TestAddressHoldingsPage`.

### D231. Round 50 fixes: a stranded payment goes to three peers, and a held pace's re-probes back off (BLUE-051)

- **Decision:**
  - **RED-148.** A stranded transaction (D226) is sent to each newly
    verified peer once and kept until `strandedFanout` (3) peers had it,
    counted by tracker key, so one address is one peer however often it
    connects. It is forgotten sooner when a peer it was not sent to
    pushes it back (`engine.ErrSeen` in `handlePushed`: it spread), or
    when it is no longer pending. Pushed back by a peer it was sent to,
    it is kept, since a stranger could do that to have it forgotten. A
    peer that already holds it counts one repeat, far under the repeat
    limit.
  - **RED-149.** A held learned pace waits `paceReprobe` (2) windows
    before its first re-probe (D227) and twice as long after each
    re-probe that finds the same budget (`reprobes`), up to `paceLearn`
    (30) windows. A re-probe "finds the same budget" when the peer drops
    again while it probes, or when it reached this node's own pace and
    drops come again before the learned pace would have lapsed. After
    `paceLearn` windows with no drops the backoff starts over, so a peer
    whose budget rose is still served at it soon. Against a steady
    budget the node is over it about as rarely as before D227: in a
    two-hour run against budgets of 50 to 400 a minute, at most 8 over
    budget minutes in any hour, under the tracker's time-out total of
    10, where D227 alone gave about 20.
- **Why:** a payment made while offline must not depend on the first
  peer to connect; a learned pace must keep the flags too few to time
  this node out (Black's note on C-6, D133).
- **Consensus:** None. Forwarding and request pacing only. Pacing never
  refuses a heavier ledger: a paced chase yields and goes on when the
  window has room (D115).
- **Tier:** p2p, docs.
  - `pkg/p2p/blue051_test.go`: `TestBlue051StrandedSurvivesAFirstStranger`;
    `pkg/p2p/blue051_internal_test.go`: `TestBlue051ReprobeBacksOff`,
    `TestBlue051StrandedFanoutAndSeen` (the first two fail on the code
    before the fix). `TestBlue050OnlyStrandedResent` now expects the
    stranded payment at three peers.

### D232. `poon sim sandbox`: a running test network to join (owner)

- **Decision:** The owner, 2026-11-12, asked to run the simulator
  continually and join it with a node of their own. `poon sim sandbox`
  starts `-nodes` real nodes in one process on 127.0.0.1, using the same
  set-up as `poon sim cluster`, and keeps them running until it is
  interrupted.
  - **The series.** It is a test copy of the series (`testCopy`), with
    floors of 12 and 16 bits by default. `""` keeps the series' own
    floors.
  - **The sandbox nodes' activity.**
    - Payments between the sandbox's keys every `-pay-every` (2 s).
    - Building and layers on `-builders` nodes, each held to `-rate`
      hashes a second (100,000 by default, ORANGE-056: 0.11 of a core
      for 6 nodes against 0.9 uncapped, the chain growing about as
      fast).
    - Optionally, a node stopped and restarted (`-kill-every`, `-down`)
      and junk from strangers (`-junk`).
    - `-pay-to ADDR` pays part of a holding to the person's address in
      one payment out of every `-pay-to-every`.
    - The last `-leave` mints of the pools used are left unclaimed for
      the person, at most half of them.
  - **Joining.** Once the nodes are up, the sandbox prints JSON with:
    - the series, the series file and each node's peer address;
    - the unclaimed mints;
    - a `join` command (`poon init -testnet -series FILE -peer ADDR`,
      with three sandbox nodes as peers: the joined node finds no others
      on its own, ORANGE-056) and a `run` command for the person's own
      node.
  - **Sharing the computer.** On Unix the process sets its nice value to
    `-nice` (10), on Linux for every thread (ORANGE-056), so the person's node and the GUI come first when the
    processor is busy. Elsewhere it runs at normal priority and says so.
  - **Status.** A status line goes to standard error every
    `-status-every`.
  - **Its folder.** It is temporary unless `-dir` is given.
  - It checks and scores nothing.
  - **Measured (ORANGE-056, taken by the owner's go-ahead).** Besides the
    `-rate` default, the three peers and every thread's nice value:
    - `poon sim cluster` and the sandbox pick peer ports from 20000 to
      32000, below every system's ephemeral range. A port picked by
      listening on port 0 could be handed out again before its node
      started (9 of 20 starts at 64 nodes failed).
    - A weight request's reply buffer holds 4 messages, not 1,024: its
      reply is one chunk, and the 200 KiB channel made for every sweep
      was most of a node's allocation. At 64 nodes CPU fell 17% and
      memory 34%. A peer that sends more chunks is disconnected, as one
      that outruns the full buffer is. No wire or consensus change.
- **Why:** the scenarios run in simulated time with no real sockets, and
  the cluster ends after a fixed time. A person learning the software, or
  testing a node or the GUI against live traffic, needs a network that
  keeps going and that their own node can join.
- **Consensus:** None. The sandbox nodes are ordinary nodes on a series
  marked as a test series.
- **Tier:** cli, docs. `pkg/cli/sandbox.go`,
  `pkg/cli/priority_unix.go`, `pkg/cli/priority_other.go`.
  `pkg/cli/d232_test.go`: `TestSandboxJoinAndPayTo`. It runs a sandbox,
  sets up a node with the printed `join` command, sees that node catch up
  and receive the `-pay-to` payments, then interrupts the sandbox.

### D233. Credit series step 1: the renames (owner)

- **Decision:** The owner, 2026-11-17, made the Credit-series documents
  the new design. Every team wrote its checklists
  (`docs/proposals/credit-series/`), and step 1 of Grey's order of work
  is the renames only, with no change of behaviour or byte form:
  - the old layer "credit" becomes **weight**: `weight.OfStrength`,
    `weight.OfHashes`, `Layer.Weight`, the JSON field `weight` on layer
    views, and `entry_hash_weight` with `-entry-hash-weight` (removed
    when every entry hash weighs, G3.6). A peer's reputation "credit"
    becomes a **reward**, so the words do not collide;
  - **mint becomes credit** everywhere: identifiers, JSON fields, CLI
    flags (`-credits`, `-credit`), RPC fields, GUI text, the guides and
    the module docs;
  - **mint policy becomes scope** (`-scope`, `scopes`);
  - **ledger becomes history**: `pkg/ledger` is `pkg/history`,
    `poon ledger` is `poon history`, and "selected history", "inactive
    histories" and "pool history" replace the ledger words.
  - Hash tags and every frozen byte form are unchanged; the new `PO-`
    tags come with the steps that change those bytes (G2). The module
    path is unchanged.
  - **Part becomes batch in step 2**, together with the batch chain
    that replaces `series/parts.go` (G4), because batches count from 0
    and that is a change of behaviour, not a rename.
  - Records written before the renames (decisions, round notes, findings,
    the changelog) keep their words. The docs test reads the old command
    and flag names in them as the new ones (`renamed` in
    `pkg/cli/docs_test.go`).
  - There is no migration: node.json, wallet and export files written
    with the old JSON names need the new ones.
- **Why:** later steps change the meaning of these objects. Doing the
  renames first and alone keeps those diffs readable (G1).
- **Consensus:** None. No byte form, tag or rule changes.
- **Tier:** every package, the GUI and the docs.

### D234. Credit series round 1 fixes: old names fail closed and say so (BLUE-052)

- **Decision:** After the renames (D233), with no migration:
  - **A follow entry with a key this release does not know is refused**
    at `nodepolicy.Load`, naming the entry and the key (RED-150). Such
    a key cannot be kept inside a list entry, and a follow entry with
    fewer keys names more: `{"series": X, "mints": [3, 4]}` loaded as
    a follow of the whole series, and the next save wrote that. Unknown
    keys elsewhere are still kept or dropped with a warning (D184).
    `mints` is not read as `credits`: that would be a migration.
  - **Keys the renames retired are named as old names** with their new
    names (RED-151): `series.RetiredKey` lists `mints`,
    `mints_released`, `mint` and `entry_hash_credit`. Series and
    release JSON holding one is still refused (RED-071); the error, a
    bundle import's error, the node's start warnings and `poon doctor`
    name the old key and the new one. Other unknown keys say "from
    another version" rather than "from a later version". Each later
    Credit-series step that retires a key adds it to the list.
- **Why:** an upgraded node should never follow more than its operator
  chose, and an error should point at the real fix (write the new
  name), not at upgrading again.
- **Consensus:** None.
- **Tier:** `pkg/series`, `pkg/nodepolicy`, `pkg/node`, `pkg/cli`.

### D235. Credit series step 2: the series definition and batches (owner)

- **Decision:** Step 2 of Grey's order of work (G3, G4, G5) replaces
  byte form v1's series parameters and variable supply's parts with the
  Credit-series definition and batches (Credit-series: Series and
  Batches):
  - **The definition** has 18 fields in format version 3: a 32-byte
    alias, the hash, units per credit (`supply_per_credit`), pool size,
    the two strengths, policy types, key algorithms,
    `max_witness_size`, `min_pools_per_batch`, `max_pools_per_batch`,
    `max_batches`, `allow_open`, `allow_closed`, `allow_issuer`,
    `allow_rotation` and the issuer. `series_id = H("PO-series" ∥
    definition)`. A format version other than 3 is unreadable, not
    invalid (B1.8). A test series' id is `H(series_id ∥ "test")`, with
    the mark outside the definition (G3.7, replacing D221's prefix).
  - **Byte form v1 is replaced, not kept beside** (Q1, confirmed by
    Black): D76 is superseded for the form before release.
    `TestByteFormV1Frozen` becomes `TestByteFormDigest`, which checks
    the digest of the new vectors; a step that changes the form sets it
    with a decision until the first public tag, and from the tag the form
    is frozen as v1 was. `docs/protocol/encoding-v1.md` and
    `encoding-variable.md` keep the old forms as records.
  - **Batches:** `batch_id = H("PO-batch" ∥ series_id ∥ fields)`, the
    fields being the serial (from 0), the previous batch_id, the pool
    count, the pool and credit ranges, the issuer that signs the next
    batch and the claim address. `pool_id = H("PO-pool" ∥ batch_id ∥ k ∥
    k·P ∥ (k+1)·P − 1)`. A release is the batch with one witness by the
    issuer in force over `"PO-batch" ∥ batch_id` (B1.5), never valid as
    a transaction witness.
  - **Implied and explicit batches:** when the fields follow (equal pool
    limits, open only, no rotation) a batch is worked out from the chain;
    with no issuer every batch must be implied and `max_batches` finite
    (B1.4), so such a series is fixed. With an issuer, batch 0 is implied
    and every later batch needs a release; explicit batches carry their
    own fields and the node keeps every release in order. A rival version
    of a batch the node holds is refused for now (`ErrOtherVersion`);
    choosing between versions comes with step 4, and the owner answered
    B2.1: the heaviest history decides.
  - **Every entry hash weighs** (G3.6): an entry's own weight is
    2^strength of its hash plus its layers'. `entry_hash_weight` and its
    branches are gone, and a new entry is selected over the empty history
    or a lighter rival at once.
  - **The built-in series** are rebuilt on the definition: the default
    series is 32 batches of 32 pools of 32 credits, all implied (the
    owner: "the number of batches is 32 each containing 32 pools"), id
    `f4e267b2…a241`; the testnet `d07782af…87b2`; the quick testnet
    `be24976f…7383`, with threshold and k-of-policies types and no
    hashlock (the owner: "no hash lock").
  - **Tools:** `poon series new` takes `-alias`, `-supply-per-credit`,
    `-pool-size`, `-min-pools`, `-max-pools`, `-max-batches`, `-open`,
    `-closed`, `-rotation` and `-issuer`; `poon series parts` is
    `poon series batches` (`-releases`), `poon series release` takes
    `-batch K` or `-next`; `series followed` and `GET /v1/series` give
    `batches{batches, grows, next_batch, fields_follow, credits, units,
    ceiling, releases}`, so the GUI and the table read whether a series
    grows from poon (`grows`) and hold no rule of their own. The GUI's
    forms and the Series that grow panel follow.
  - **JSON limits:** `max_witness_size`, `max_pools_per_batch` and
    `max_batches` are written `"none"` for 2^64 − 1, and a number is read
    too. A reader that parses numbers as doubles (JavaScript, a Go
    `map[string]any`) cannot hold 2^64 − 1; it rounds it to 2^64, which
    is then refused. This is the JSON form for people, not consensus.
    `max_witness_size` 0 is a real limit that no witness meets (every
    witness is at least 16 bytes); none is 2^64 − 1.
  - **Retired keys** (D234's list) add the definition's old names:
    `credits`, `supply`, `key_algs`, `max_witness`, `entry_hash_weight`,
    `supply_type`, `part_size`, `max_parts`, `variable_hash`, `part`,
    `parts_released` and `credits_released`. A payment file's old
    `variable` mark is kept unread, as any unknown key is (W-23).
  - **The chase** (node policy, Black's chase fix) counts each listed
    entry hash at the least weight a valid entry has, 2^min_entry_strength,
    since a listed hash, unlike a layer, is only a claim until its entry
    arrives. Once a page's layers are counted and the work does not beat
    the node's yet, the page's hashes claiming more are asked for alone
    (`EntriesReq`), heaviest first, and what each claims above the minimum
    counts once its entry hashes to it. An entry that does not hash to its
    hash shows the listing false before any history is fetched; a sender
    that does not answer ends only its own chase. A heavier history is
    still reached, and a made-up heavy hash costs the node one entry. A
    page counts as bringing work for pacing only when its layers or
    checked entries do (RED-015). `TestMadeUpHeavyHashIsCheckedAlone`.
  - **Release blocker (Black's C1):** `ErrOtherVersion` keeps the
    first-seen version of a batch for good, which is a hard fork in shape.
    No release is tagged before step 4 replaces it with selection by
    from(batch k), heaviest chain only (the owner's B2.1); a valid rival
    release must never become an offence.
  - **Closed batches wait for their rule (Black's C2):** `poon series new
    -closed` is refused, and a node follows no series that allows closed
    batches (`nodepolicy.ErrClosedBatches`, unreadable, never invalid),
    until the closed-claim rule lands with step 3. The issuer's tools still
    read such a series file, and the vectors keep a closed batch.
  - Credit ids stay `series ∥ serial` in transactions until step 3
    (G5.3), and parts' records keep their words; the docs test reads the
    old command and flag names in them as the new ones.
- **Why:** the definition and batches are what every later step builds
  on: credit ids, pool entries and scopes name batches and pools.
- **Consensus:** Yes, the new form for series, batches, pools and
  releases, and entry hash weight. Black reviews before merge.
- **Tier:** `pkg/series` (series.go, batch.go, json.go, retired.go,
  reserve.go, testnet.go), `pkg/hash` (tags), `pkg/policy`
  (`CheckMessage`), `pkg/history` (entry hash weight), `pkg/tx`,
  `pkg/nodepolicy`, `pkg/node`, `pkg/p2p` (chase, releases), `pkg/rpc`,
  `pkg/cli`, `pkg/vectors` (batches.go), the GUI's series views, and
  the docs. Tests: `pkg/series` (series_test, batch_test,
  batch_internal_test, bench_test), `pkg/vectors`, `pkg/cli`
  (seriesbatches_test), `gui/e2e` (views, variable).

### D236. Credit series round 2 fixes: releases of an explicit chain (BLUE-053)

- **Decision:** For the batch chain of step 2 (D235):
  - **A release of the next batch built on another version of the
    batch before it is `ErrOtherChain`** (RED-152): when its previous is
    not the batch this node holds, nothing more is checked, and the p2p
    host counts it as a repeat, as it counts another version, never as
    an invalid item. Its fields and its issuer in force follow from the
    other version, so whether it checks depends on which version a node
    holds. A release on this node's chain that does not check is still
    an offence.
  - **Releases past the next batch of an explicit chain are held**
    (RED-153): at most `p2p.held_releases` per series (64 to 1,048,576,
    default 4096), 4 per batch number and 64 MiB, keeping the batches
    nearest the next one; one worker per series takes them in order as
    each batch before arrives, and checks each in full then. A peer whose
    held release does not check loses the rest it passed on. A sender
    pages releases at 10 a second (half the default entry budget a peer
    gives it) and never past half the peer's send queue, on connect and
    when it passes a run on. A release dropped on the way waits for the
    next connect; asking for missing batches comes with the batch
    requests (G14.3).
  - **Taking a release costs a constant number of witness checks**
    (RED-154): it is checked against the series the node runs, and
    node.json and the running policy get that series' releases with no
    replay (`node.TakeReleaseContext`, `node.SaveReleases`); the p2p
    worker writes node.json once per run of up to 1,024 releases.
    `Policy.AddRelease` (offline) matches the series by id before it
    builds it. A kept release that does not check is still dropped on
    load (RED-073).
  - **`max_witness_size` keeps every value below 2^63** (RED-155):
    only `NoLimit`, or a value past `math.MaxInt` that no witness's size
    can reach, means none.
- **Why:** honest nodes holding rival versions must not punish each
  other (Black's C1 on D235); a node that joins late must be able to
  catch up a long explicit chain; and a validity limit must read as the
  documents say (G3.5, RK1.4).
- **Consensus:** None added. RED-155 makes the node read
  `max_witness_size` as the definition already says, which only matters
  for a series whose limit is past 2^31 − 1; Black to confirm in Part D.
  Holding, paging and offences are node behaviour: a node that lacks a
  batch only waits (SB 8.2), and no setting refuses a heavier history.
- **Tier:** `pkg/series`, `pkg/node`, `pkg/nodepolicy`, `pkg/p2p`.

### D237. The claim check asks until the work beats or no claim is left (Black's C3; ORANGE-058)

- **Decision:** For the chase's claim check of D235:
  - **No claim is dropped unchecked** (Black's C3 on CREDIT-ROUND-2D).
    `verifyClaims` takes a verified claim out of the progress and keeps
    the rest, and the chase asks again, heaviest first, until the work
    beats the node's or no claim is left, before it lists the next page,
    so progress still holds at most a page of claims. A chase ends as
    not heavier only when the listing is complete and even every claim
    true would not beat. A large claimed entry comes in parts, as the
    history fetch takes one (`fetchPartsOf`, with no parent check: the
    whole item must hash to the claim), over several slices if it must.
    A reply that verifies none of the claims asked for ends the chase.
  - **Ask for the heaviest few first** (ORANGE-058 P3): the first claim
    request of a page names 16 claims, each after it twice as many, up
    to the entry limit (512 by default), never the hash limit.
  - **P1 (in-place weight tree sums) is merged as Orange built it**; step
    4 carries it into the two-level weights (G10.7).
  - **P2 (keep the entries the claim check fetched) waits for step 6**,
    which rebuilds the history fetch for credit and pool entries (G15).
    Keeping them now would mean holding entries out of order beside the
    fetch's own, for code that step 6 replaces.
  - **P4: `BenchmarkSwitch` grinds its layers against the entries'
    weight**, so depth 10 and 100 run again (O4.1 needs them in step 4).
- **Why:** node policy must never leave a heavier history unreached:
  before, a history heavier only by claims past the first reply (or by
  large entries) was never reached from a peer that held it. Asking for
  fewer claims first costs a sender less and the node no more.
- **Consensus:** None. What a node asks a peer for changes, never what
  it accepts.
- **Tier:** `pkg/p2p` (chase.go; claims_test.go:
  `TestHeavierOnlyByClaimsIsReached`,
  `TestHeavierOnlyByLargeClaimsIsReached`), `pkg/history` (bench_test.go).

### D238. Credit-series step 3: credit entries, pool entries, the head root and leveled layers

- **Decision:** Step 3 of Grey's order of work (G6 to G9) builds the
  objects of TE 2.5 to 2.8 and the head root addendum, with their rules,
  vectors and the worked history of TE 6 as tests:
  - **Labels (G2.1):** addresses are `H("PO-address" ∥ policy)`, tids
    `H("PO-tx" ∥ body)` and witnesses sign `"PO-witness-v1" ∥ tid`. Every
    address and tid changes; the built-in series have no issuer, so their
    ids stay. The cross-version vectors of D170 are judged under the
    labels they were signed with, since they compare two builds' witness
    rules.
  - **Closed claims (G6.2, TE 3):** a claim on a closed batch has exactly
    one output, paying the whole supply to the batch's claim address
    (`tx.ErrClosedClaim`). Black's C2 on D235 is lifted: `series new
    -closed` works again, and nodes follow a series that allows closed
    batches (`nodepolicy.ErrClosedBatches` is gone).
  - **Credit entries (G7, `pkg/credit`):** `credit_root = H("PO-credit" ∥
    pool_id ∥ credit_serial_id)` and `credit_entry_hash =
    H("PO-credit-entry" ∥ pool_id ∥ credit_serial_id ∥ previous ∥ count
    ∥ tids ∥ nonce)`, with the rules of TE 4.1 and the builder of TE 4.4.
    The first entry holds the claim and nothing else.
  - **Pool entries and the head root (G8, `pkg/poolentry`):** `pool_root
    = H("PO-pool-root" ∥ pool_id)`, `pool_entry_hash = H("PO-pool-entry"
    ∥ pool_id ∥ previous ∥ count ∥ hashes ∥ head_root ∥ nonce)`, the head
    tree with its three labels and depth d, an undo record per pool entry,
    head proofs of exactly d siblings, and the builder of TE 4.5.
  - **Leveled layers (G9.1, `layer.Leveled`):** `H("PO-layer" ∥ level ∥
    target ∥ nonce)`, levels 0 to 3; any other level is unreadable.
  - **count is a u32** in both entry hashes, the width of every other list
    count (Black's G31.7: a byte form, not an owner decision).
  - **What waits:**
    - `credit_id = pool_id ∥ credit_serial_id` in transactions (G5.3,
      G6.1) waits for step 4: a pool_id depends on the selected batch
      version, which step 4 builds (C1), and the engine routes a
      transaction by its series until then.
    - The engine keeps pool-wide entries and `Layer` until steps 4 and 5
      move weight, selection, state, the store and building to credit and
      pool entries (G10 to G13), with the grinders' levels (G9.2 to G9.6).
    - Removing hashlocks (G6.7) and the non-consensus labels (G2.4, Q4)
      touch the wallet, CLI, RPC and GUI, and come as their own change
      before step 8.
- **Why:** these are the objects every later step builds on, and their
  byte forms must be fixed, with vectors, before the bytes freeze. Built
  beside the running engine, each can be checked on its own before the
  engine depends on it.
- **Consensus:** Yes: the new labels, the closed-claim rule, and the
  credit entry, pool entry, head root and leveled layer forms and rules.
  Black reviews them (Part D).
- **Tier:** `pkg/hash`, `pkg/tx`, `pkg/policy`, `pkg/layer` (level.go),
  `pkg/credit`, `pkg/poolentry`, `pkg/nodepolicy`, `pkg/cli`,
  `pkg/vectors` (entries.go), the GUI's series form, and the docs.
  Tests: `pkg/credit` (`TestWorkedHistoryOneCredit`,
  `TestCreditEntryRules`), `pkg/poolentry` (`TestHeadTreeOfSix`,
  `TestHeadTreeIncremental`, `TestPoolEntryRules`), `pkg/tx`
  (`TestClosedClaim`), `pkg/layer` (`TestLeveled`), `pkg/vectors`
  (`TestGoldenEntries`). Tests whose outcome rode on particular hash
  strengths were set so they hold whatever the labels give (`pkg/history`
  `TestPruneKeepsTopK`, `pkg/cli` `TestBuildNextSteps`, `pkg/p2p`
  `TestBlue050TieShowingNothingLedNowhere`).

### D239. Credit series round 3 fixes: the head table's cost, and old payment requests (BLUE-054)

- **Decision:**
  - **The head table never crashes the node** (RED-156):
    `poolentry.NewHeads` and `HeadsOf` return `ErrTooLarge` for a pool
    of 0 credits, of more than 2^40 (`MaxDepth` 40), or too large for
    `int`, instead of panicking in `make` or wrapping `1<<64` to 0.
  - **It holds a third less:** heads and inner nodes only. A leaf is
    worked out from its head (or the empty value) when a change or a
    proof needs it, so a credit costs about 64 bytes instead of 96. The
    root, leaves and proofs are the addendum's, byte for byte (the
    vectors are unchanged).
  - **`pool_ceiling` (node policy, 1,024 to 2^30, default 1,048,576):**
    a series whose `pool_size` is above it is refused by `Accepted` and
    declined on import (`DeclinesSeries`) with `ErrPoolCeiling`, "not
    followed here". It is a lack of information, never a verdict on the
    series or a history, so it splits no nodes that have the same
    information, and it refuses no heavier history of a series the node
    follows. At the default a followed pool's table is at most about
    64 MiB. A node that follows larger pools raises it.
  - **Payment request files carry a kind (`poon-request`, after the
    brand) and a format (1)** (RED-157). `Request.Check` refuses a file
    of another kind, one with no format (made before D238:
    `ErrOldRequest`, "ask for a new request"), one from a later format,
    and one with no policy: without a policy nothing shows the address
    is anyone's, and an old address would burn the units.
- **Why:** a valid series with large pools must be refused by a node
  that cannot hold it, not crash it (G3.4 allows any `pool_size`); and a
  label change must not let a payer burn units on a request made under
  the old label.
- **Not done:** a plain `poon wallet pay -to ADDRESS` with an address
  copied from before D238 still cannot be told from a new one; an
  address string carries no label version (RED-157's last suggestion,
  for the owner with G2.4 and Q4).
- **For Black and the owner:** no rule changed. The head table's cost is
  inherent in the head root addendum (every initial leaf holds the
  credit's own `credit_root`, so the first head root needs one hash per
  credit whatever the code does). Pools and Portions section 8 ("Cost to
  follow it") and the G24.3 sizing sweep do not count it; the owner may
  want both to, so issuers choose `pool_size` knowing it. That is a
  design document change, so it is not made here. `pool_ceiling` is a
  node setting with a floor and a ceiling, as `series_ceiling` is.
- **Consensus:** None.
- **Tier:** `pkg/poolentry`, `pkg/nodepolicy`, `pkg/wallet`,
  `pkg/vectors`, `pkg/credit` (fuzz target). Tests: `pkg/poolentry`
  (`TestBlue054HeadsTooLarge`, `TestBlue054HeadsMatchTheAddendum`,
  `FuzzDecode`), `pkg/credit` (`FuzzDecode`), `pkg/nodepolicy`
  (`TestBlue054PoolCeiling`), `pkg/wallet`
  (`TestBlue054OldRequestsRefused`).

### D240. ORANGE-059 decided, and how step 4 lands

- **Decision:**
  - **P1 (midstate grinding in `credit.Build` and `poolentry.Build`) is
    merged as Orange built it.** The bytes hashed are the same.
  - **P2 (many workers for the entry builders) comes with step 5**, when
    the node starts building credit and pool entries (G7.3), with the
    `tried` counter `poon work` reads.
  - **P3 (lane and OpenCL grinders for leveled layers) lands before the
    node grinds `layer.Leveled`.** Step 4 counts leveled layers but keeps
    grinding pool-wide `Layer` until the kernels take the 49-byte input
    (nonce at bytes 41 to 48); the OpenCL kernel is checked on the
    owner's GPU machine before the switch.
  - **P4 (fewer allocations in `Heads.Set`) comes when step 4 puts the
    head tree on the hot path.**
  - **Step 4 lands in parts**, each leaving `main` building and its
    checks passing, each a Black review:
    1. 4a: `credit_id = pool_id ∥ credit_serial_id` in transactions
       (G5.3, G6.1), with the engine routing a transaction by its pool.
    2. 4b: weight on credit and pool entries (TE 5: `own(m)`, `own(p)`),
       in place of pool-wide entry weight, with the in-place sums of
       D237 (G10.7).
    3. 4c: selection and switching of pool histories over pool entries,
       the head table and its undo records, and transaction states after
       a switch (TE 5.4).
    4. 4d: batch versions and selection by from(batch k) (SB 7, Q7, Q8,
       Black's C1), which lifts the release blocker.
    Black's tracking notes on step 3 hold for every part: credit_id
    before the tag, and the claim check's guarantee at every level whose
    entry hashes weigh.
- **Why:** step 4 rewrites what the node selects; in parts, each can be
  reviewed against TE and SB on its own, and none leaves `main` broken.
- **Consensus:** None in this decision. Each part records its own.
- **Tier:** `pkg/credit`, `pkg/poolentry` (P1), and the plan above.

### D241. Step 4a: a transaction names its credit by pool id and serial

- **Decision:**
  - **A transaction body starts with `credit_id = pool_id ∥ serial`**
    (G5.3, G6.1): the pool id, then the serial, joined and not hashed, in
    place of the series id. `series.CreditID` is `{Pool, Serial}`;
    `Series.Credit(serial)` builds it.
  - **The pool id must be the pool that holds the serial.**
    `series.CheckCredit` refuses another pool (`ErrWrongPool`;
    `tx.ErrWrongSeries` is the same error), and `entry.CheckShape`
    refuses a transaction in an entry of another pool.
  - **The engine finds a transaction's series by its pool.** `KeyOf` and
    the stored-pool warm-up ask each followed series; the one whose
    `CheckCredit` passes owns it. While any followed series may still
    hold the serial but has not got its batch, the transaction waits
    (`ErrWaiting`); otherwise it is an unknown series.
  - **A payment file's legs carry `pool_id`.** `DecodeLeg` refuses a leg
    whose transaction names another pool, which is the check RED-104 made
    on the series. The watch view's `Tx` gains `pool_id`, and
    `rpc.NewWalletNode` takes the series id, since a transaction no
    longer names it.
  - The vectors and the byte-form digest are regenerated.
- **Consensus:** The transaction body and tid change (before any
  release, D235). Which transactions are valid does not change otherwise.
- **Tier:** `pkg/series`, `pkg/tx`, `pkg/entry`, `pkg/engine`,
  `pkg/wallet`, `pkg/watch`, `pkg/rpc`, vectors.

### D242. Credit series round 4 fixes: routing by pool id without the walk under the lock (BLUE-055)

- **Decision:** (RED-158)
  - **`Engine.KeyOf` works pool ids out without the engine's lock:** it
    lists the series under `e.mu` (`known`) and asks each
    (`seriesOf`, `tx.CheckCredit`) without it. A series is safe to ask
    from many goroutines. `WarmStored` does the same.
  - **The id chain of an implied series keeps up to 16,384 recent ids**
    worked out from a mark, by batch (`recentIDs`), beside the marks and
    the last answer. Transactions and entries spread over pools of many
    far batches walk from a mark once per batch, not once each, under the
    engine's lock (`HandleTx`'s `CheckForm`, entry checks) or not. When
    it is full one id is let go. It never changes a result: implied ids
    follow from the series id alone.
- **Not built:** Red's map from `pool_id` to (series, pool) for followed
  pools. A series followed whole can have very many pools, and its pools'
  states are made only when used, so such a map would have to be filled
  by working out each pool's id ahead, or grow without bound; the
  bounded cache of batch ids gives the same O(1) answer for the pools in
  use. A junk `credit_id` still makes each series work its pool out once,
  now outside the lock, and costs the peer an offence.
- **Why:** routing a transaction must not hold every pool's work behind
  a chain walk (Red: 4.6 ms a transaction at the stride of 2^30 batches).
  The walk itself is accepted (no depth limits, RED-070, RED-082).
- **Consensus:** None. Which series and pool a transaction routes to,
  and every check, are unchanged.
- **Tier:** `pkg/engine`, `pkg/series`. Test: `pkg/series`
  (`TestBlue055RecentIDsSpareTheWalk`).

### D243. The owner's answers on the head table's cost and address label versions

- **Decision:**
  - **The head table's cost is counted (Grey's call, which the owner left
    to Grey).** Pools and Portions section 8 ("Cost to follow it") now
    names the head table beside the pool chain: one head per credit and
    the tree over them, about 2·2^d hashes of memory (2^d ≥ P) and about
    2^d hashes to build when a node starts following a pool. The G24.3
    sizing sweep measures it per followed pool. The design document was
    edited and exported again; the earlier export is kept under
    `knowledge/superseded/`.
  - **Typed address strings carry a label version (the owner).** The
    owner's reason: better to have it and not need it. It is a wallet and
    display format only; inside a transaction an address stays 32 bytes,
    so no tid, entry or hash changes. A wallet refuses an address string
    whose version it does not know, or one made under an older label,
    instead of paying it. Recorded as G2.6, built with G2.4 before step 8,
    written in encoding.md with vectors.
- **Consensus:** None.
- **Tier:** design documents and the work list (`grey-to-change.md`).

### D244. ORANGE-060 merged with BLUE-055, both caches bounded

- **Decision:**
  - **P1 (a pool id cache per series) is merged**, emptied when it holds
    65,536 pools so a peer naming many real pools cannot grow it without
    bound. Step 4d keys it by batch version or clears it on a switch
    (Black's C4).
  - **P2 (a pool-to-series index in the engine) is merged as a hint, and
    joined with BLUE-055** as Black suggested: `Engine.route` lists the
    series and reads the index under the lock, then asks the indexed
    series first and every series after a miss, both without the lock.
    `CheckCredit` runs on every hit, a series no longer followed is never
    answered from the index, and the index is emptied at 65,536 pools.
    This answers Blue's reason for not building Red's map: the index holds
    only pools in use, not every pool of a followed series.
- **Consensus:** None. The series and pool a transaction routes to are
  unchanged.
- **Tier:** `pkg/engine` (route), `pkg/series` (PoolID cache).

### D245. Step 4b: own(m), own(p) and a pool history's weight

- **Decision:**
  - **`pkg/tally` counts the weight TE 5 defines** (G10.1, G10.2):
    own(m) is the layers on m, the weight of m's hash and the layers on
    each tid in m; own(p) is the layers on p, the weight of p's hash and
    own(m) of each credit entry p includes; a pool history's weight is
    the sum of own(p).
  - **Each layer counts once by its hash, at its own level**, and only
    at or above the series' minimum layer strength. A tid's layers are
    found by tid, so they follow the transaction into whichever credit
    entry includes it (G9.3).
  - **Sums grow in place per (level, target)** as each layer is taken in
    (O3.2, ORANGE-058 P1, G10.7), so asking own(m) or own(p) never walks
    every layer.
  - **What stays with the caller** (the engine, in step 4c): a layer is
    added only once its target is held at that level (G9.2), and a
    pending credit entry counts toward a pool history only once a pool
    entry includes it (G7.4).
  - `entries.json` gains own(m), own(p) and the history weight of its
    objects with its four layers counted at a floor of 0.
  - The engine still selects pool-wide entries until step 4c, which
    moves selection, switching and the head table to pool entries and
    uses this tally. Step 4d then honours Black's C4.
- **Consensus:** The weight rule of TE 5, as a library; no node behaviour
  changes until step 4c uses it.
- **Tier:** `pkg/tally`, vectors.

### D246. Credit series round 5 fixes: the tally forgets what is no longer held (BLUE-056)

- **Decision:** (RED-159)
  - **`Tally.Forget(level, target)`** drops what the tally holds for a
    target: its sum and the hashes of its layers, so they stop counting,
    their memory is freed, and a layer on it added again counts as new.
    It returns how many layers it dropped.
  - **The seen set is kept per target.** A leveled layer's hash covers
    its level and target, so a layer hash is under one key only, and
    "each layer counts once by its hash" (G9.2) holds as before.
  - **`OwnPool` reads p and its credit entries under one hold of the
    lock** (Red's side note). `History` still takes the lock one pool
    entry at a time, so a long history never holds it for long.
  - **For step 4c (Grey):** the engine calls `Forget` whenever a target
    stops being held: a pending transaction expires or is dropped, a
    pending credit entry ages out (G7.4, G13.2), an inactive history
    falls out of the top K (G10.5), a batch version loses. A target held
    again by another route has its layers taken in again (they are passed
    on again, or the chase finds them).
- **Why:** a layer counts only while its target is held (G9.2), and
  without a way to forget, every layer ever taken stayed counted and held,
  about 180 bytes each, with no bound.
- **Consensus:** None. The tally is a cache; what counts is unchanged.
- **Tier:** `pkg/tally`. Test: `TestBlue056Forget`.

### D247. ORANGE-061 decided; step 4c lands in two parts

- **Decision:**
  - **ORANGE-061 P1 (route lists the series only on a miss), P3
    (shared `OfStrength` values) and P4 (a stopping host refuses and
    closes a peer whose handshake finishes late) are merged.** P4 fixes
    a hang of `Run` seen in a churn run, with its test.
  - **P2 (one sum under one lock in the tally) is merged in BLUE-056's
    form.** Both give the same sums (Black, CREDIT-ROUND-5D). `OwnPool`
    reads under one hold of the lock; `History` takes it one pool entry
    at a time, so a long history never holds it throughout.
  - **P6 is taken into step 4c:** selection keeps a running weight per
    pool history and never calls `Tally.History` to choose.
  - **P7 (the tally drops layers at pruning) is BLUE-056's `Forget`**,
    called under Black's C5: only when no kept object still includes the
    target, counted per target.
  - P5 (a time limit on the cluster harness's stop) waits for G24.2,
    when the cluster moves to the new entries.
  - **Step 4c lands in two parts**, each a Black review:
    1. 4c-1: `pkg/poolhist`, the pool histories of one pool as a
       library: pool entries checked against the head table with undo
       records, a running weight per history from the tally, selection
       by strictly more weight after the fork (ties keep the held
       history, no depth limit), switching with the head table rolled
       back and forward, each displaced transaction sorted into
       unchanged, carried or void (TE 5.4), and holder counts per tally
       target so `Forget` runs only when nothing kept includes it (C5).
    2. 4c-2: the engine selects through `pkg/poolhist` in place of
       pool-wide entries, with pending credit entries and their states.
- **Consensus:** None in this decision; each part records its own.
- **Tier:** `pkg/engine` (route), `pkg/weight`, `pkg/p2p` (peer.go), the
  plan above.

### D248. Step 4c-1: pool histories, selection and switching, holder counts

- **Decision:**
  - **`pkg/poolhist` keeps the pool histories of one pool** as one tree
    of pool entries from the pool root, with the head table at the
    selected tip and an undo record per selected pool entry (G8.4).
  - **Selection (TE 5.3, G10.4):** the selected history changes only to
    one with strictly more weight after the fork; on a tie the held
    history stays; no depth limit. A history's weight is the sum of
    own(p). Among several rivals that each beat it, the heaviest in total
    is taken, then the lower tip hash.
  - **Running weights (ORANGE-061 P6):** each pool entry keeps its own(p)
    and works it out again only after a layer on it, a credit entry it
    includes or one of their tids arrives (`Touch`). Choosing sums the
    kept values after the fork.
  - **Switching (TE 5.4, G10.6):** the head table is rolled back to the
    fork and forward along the rival, rechecking rule 2 for every credit
    entry the rival includes (B1.6). The switch reports the credit
    entries of the old branch that the new one does not include, and
    `Sort` puts their transactions, in old order, into unchanged,
    carried or void.
  - **A credit entry's own validity does not depend on the pool
    history:** it depends only on its credit's chain before it, so it is
    checked once (`credit.Check`) and is valid in any history where it
    extends its credit's head.
  - **Holder counts (Black's C5):** `Tally.Hold` and `Tally.Release`
    count holders per target, and `Release` forgets only at the last
    one. A `Pool` holds each pool entry it keeps, each credit entry
    included and each of their tids, once per including pool entry.
    Tests show both cases Black asked for: a tid whose pending copy goes
    away keeps its layers while a kept credit entry includes it, and a
    credit entry copied into a pruned rival keeps its layers.
  - **Batch versions (Black's C4):** pool ids depend on the batch id, so
    a `Pool` is one pool of one version. Step 4d keeps one `Pool` per
    version's pool.
  - `Prune(keep)` keeps the selected history and the `keep` heaviest
    inactive ones, as storage policy (G10.5).
- **Consensus:** The selection and switching rules of TE 5.3 and 5.4 as a
  library; no node behaviour changes until step 4c-2 uses it.
- **Tier:** `pkg/poolhist`, `pkg/tally` (holders).

### D249. Credit series round 6 fixes: pool history weights without the walk to the root (BLUE-057)

- **Decision:** (RED-160)
  - **Branches with a Fenwick tree each.** `pkg/poolhist` keeps its
    pool entries as branches: a pool entry continues its parent's branch
    when it is the parent's first child and the parent ends the branch,
    and starts a new branch otherwise. Each branch keeps a Fenwick tree
    over own(p). The weight from the pool root to any pool entry is one
    prefix sum per branch on the way, the fork of two histories is found
    by branch, and a layer adds to O(log n) sums (`Touch` works own(p)
    out again at once). `Weight`, `WeightOf`, `consider` and `Reselect`
    never walk a history, at any height. The number of branches on the
    way is at most the forks on that history, which `Prune` bounds.
  - **Tips kept.** A set of the held histories' tips, kept in `insert`
    and `drop`, is what `Reselect` and `Prune` look at, not every pool
    entry held (ORANGE-062 P5). `Prune` drops a tip and its pool entries
    back while no other history shares them, with no walk of the kept
    histories.
  - **`RollCost(prev)`** says how many pool entries `Add` rolls the head
    table over for a pool entry off the selected tip, from heights and
    the fork alone. Step 4c-2 charges it to the sender, as the pool-wide
    engine charges an entry's revert cost (RED-011, D111). ORANGE-062 P1
    (move the table only when asked) makes a rival delivered in order
    cheap; it is Grey's to adopt, and fits with this (the cost would then
    be counted from where the table stands).
- **Not built:** ORANGE-062 P1 to P3 (Grey's). P2's running weight is
  `cum(tip)` here, O(branches × log n); P3's "no Reselect without a layer
  off the selected history" still applies on top.
- **Why:** with no depth limit a rival at the pool root is always
  allowed, so a few hundred cheap rivals made every layer cost
  (tips × height): 117 ms at height 20,000 (Red), 25 ms at 10,000 with 100
  rivals before this, 35 µs after.
- **Consensus:** None. The same histories are selected: strictly more
  weight after the fork, ties keep the held history, then the heaviest in
  total and the lower tip hash. No depth limit; no cap refuses a heavier
  history.
- **Tier:** `pkg/poolhist`. Tests: `TestBlue057WeightsMatchTheSum`
  (random forks, layers and prunes, against sums from the tally; passes on
  the old code too), `TestBlue057LayerCostFlat` (fails on the old code).

### D250. ORANGE-062 on top of BLUE-057; Prune keeps heavier rivals

- **Decision:**
  - **BLUE-057 (D249) is the base:** branch sums for cum(), a set of
    tips for `Reselect` and `Prune` (it covers ORANGE-062 P2 and P5).
  - **P1 (the head table moves only when asked) is merged on it.** The
    table stands where the last check left it (`cur`) and moves by
    `moveTo`; `Heads()` moves it to the selected tip. A rival sent one
    pool entry at a time is checked from its own last entry, so it costs
    the same at any fork depth. `RollCost` counts from where the table
    stands, one way.
  - **P3 (Reselect skips unless a layer landed off the selected history)
    is merged on BLUE-057's tips set.** `Touch` marks a change of own(p)
    on an unselected pool entry; a layer on the selected history cannot
    make a rival heavier after its fork, and `Add` weighs each new pool
    entry itself.
  - **P4 is taken into step 4c-2:** a rival page's pool entries are added
    together before `Heads()` is asked.
  - **`Prune` never drops a history heavier after its fork than the
    selected one**, whatever `keep` is and whether or not `Reselect` has
    run (Black, CREDIT-ROUND-6D), with a test.
  - **Black's C6 holds for step 4c-2** when it charges `RollCost`: over
    budget a pool entry goes to the chase queue and is never refused;
    entries fetched after the chase has checked their work are never
    charged; a spend larger than the whole budget passes in an empty
    window, so any depth gets through; over budget is never a false
    branch or known-bad (as D116).
- **Consensus:** None. Weights, selection and the head table are the same
  as a from-scratch calculation (the random tests of BLUE-057 and
  ORANGE-062 pass).
- **Tier:** `pkg/poolhist`.

### D251. Step 4c-2 lands in two parts; 4c-2a: credit chains

- **Decision:**
  - **Step 4c-2 lands in two parts**, each a Black review:
    1. 4c-2a: `pkg/creditchain`, the credit entries of one credit as a
       tree from the credit root, each checked in full (`credit.Check`,
       TE 4.1) against its credit's state after its previous entry.
    2. 4c-2b: the engine holds, per followed pool of the credit series, a
       `poolhist.Pool`, a `creditchain.Chain` per credit in use, the
       pending credit entries and the series' tally, and takes credit
       entries, pool entries and leveled layers through them: a layer is
       added and held only once its target is held (G9.2, C5); a rival
       page's pool entries are added together before the head table is
       asked (ORANGE-062 P4); `RollCost` is charged under Black's C6. The
       node keeps selecting pool-wide entries until steps 5 and 6 build
       and carry the new objects, so the two paths stand side by side
       until then.
  - **A credit entry's validity depends only on its credit's chain**, so
    it is checked once, when it arrives, and is valid in any pool history
    where it extends its credit's head (as D248 stated).
  - **The chain's state moves only when asked**, as the head table does
    (D250): one state stands after one entry, with an undo record per
    entry on the way.
- **Consensus:** TE 4.1 against the state of the entry's own branch, as a
  library; no node behaviour changes until 4c-2b.
- **Tier:** `pkg/creditchain`, the plan above.

### D252. Credit series round 7 fixes: a credit chain's roll cost and pruning (BLUE-058)

- **Decision:** (RED-161)
  - **`Chain.RollCost(prev)`** returns the state steps, one per entry
    and one per transaction reverted back to the fork and applied forward
    to `prev`, from where the state stands (it moves only when asked, as
    the head table's does, D250). Each entry keeps its depth and its
    steps from the root, so it needs no walk of the state, and the fork
    walks parent links only from the deeper side.
  - **Who charges it: the engine, in 4c-2b,** under Black's C6, beside
    the pool's `RollCost`: it asks before `Add` and charges the sender
    whether `Add` takes the entry or refuses it; over budget the entry
    goes to the chase queue and is never refused; entries fetched after
    the chase has checked their work are never charged; a spend larger
    than the whole budget passes in an empty window, so any depth gets
    through.
  - **`Chain.Prune(keep)`** drops every entry `keep` does not report and
    no kept entry is built on, from each tip back. **Who bounds held
    rivals: the engine, in 4c-2b,** which keeps the entries a held pool
    history (selected or among the kept inactive ones) or the pending
    credit entries name, and prunes each chain when it prunes its pool
    histories and pending set. A credit entry no pool entry includes and
    none pending carries no weight (G7.4). The pending set and the kept
    histories already have their own bounds, so no separate setting is
    added. A dropped entry is fetched again when a heavier history names
    it, so this delays and never refuses or drops a heavier history (no
    depth limit).
  - **`Drop` moves the state off an entry only when it stands there**
    (an entry with no child is on the state's path only as its end), and
    `fork` uses the kept depth.
- **Why:** a rival credit entry costs one entry hash, and each far back
  made the node revert and re-apply the whole branch with nothing to
  charge, and every rival was held for good.
- **Consensus:** None. What is valid, and which history is selected, are
  unchanged.
- **Tier:** `pkg/creditchain`. Test: `TestBlue058RollCostAndPrune`.

### D253. ORANGE-063 decided

- **Decision:**
  - **P1 (a kept height per credit entry, so `fork` never walks to the
    root) is merged in BLUE-058's form**: its kept depth and steps cover
    the height (Black, CREDIT-ROUND-7D). Orange's benchmarks are kept and
    show a move flat at any length.
  - **P2 (`Add` hashes the entry and its tids again after `credit.Check`)
    and P3 (one view per page of pending transactions) go into step
    4c-2b**, where the engine calls them.
  - **Black's C7 holds for step 4c-2b:** a pool entry naming a credit
    entry the node does not hold, and either kind of orphan, is missing
    data, fetched by hash from the sender and other peers, never invalid
    or known-bad; a credit entry or tid held again after it was forgotten
    has its leveled layers asked for again before its history is judged
    lighter; those fetches follow C6.
- **Consensus:** None.
- **Tier:** `pkg/creditchain` (benchmarks).

### D254. Step 4c-2b: the engine holds a credit series' pools

- **Decision:**
  - **`pkg/creditpool`** holds one credit series' pools: per followed
    pool a `poolhist.Pool`, a `creditchain.Chain` per credit in use and
    the pending credit entries, counted in the series' tally. The engine
    makes one per known series (`Engine.CreditPools`, `Config.Credit`)
    that follows the pools the engine follows. It takes credit entries,
    pool entries (one at a time or a page) and leveled layers, and
    returns what each did and what to fetch. Nothing on the wire carries
    these objects until steps 5 and 6, so the pool-wide path still
    selects and the two stand side by side.
  - **Roll costs (Black's C6, D252).** `Chain.AddPaying` and
    `Pool.AddPaying` ask the sender for the roll cost once an item is
    known to be new and its previous held, before it is checked, so it
    pays whether the item is taken or refused. The budget is the revert
    budget (`tracking.KindRevert`), as for pool-wide entries (D116): over
    it the item is `Deferred`, held nowhere and not invalid, for the
    caller to offer to the chase; a spend larger than the whole budget
    passes in an empty window; a sender with no `Spend` (local, stored,
    or fetched after the chase checked the work) pays nothing. Known
    items are never charged.
  - **Missing data (Black's C7).** A pool entry naming a credit entry not
    held, a credit orphan and a pool orphan are `Missing` with the hashes
    to fetch, never an error or invalid. Every target an item makes newly
    held (as one held again after the tally forgot it is) comes back as a
    layer ask. `Prune` spares every pool entry taken in since the last
    `Prune` (`poolhist.PruneSparing`), so the layers asked for arrive
    before that history can be judged lighter and dropped.
  - **Bounds (D252).** `Prune` keeps each pool's selected history,
    `KeepInactive` inactive ones (default 8), any heavier after its fork
    and the fresh pool entries; the pending entries that build, through
    pending ones only, on their credit's head in the selected history,
    at most `MaxPending` per pool (default 4,096); and in each chain the
    credit entries a held pool entry or a pending entry names. A layer
    counts only while its target is held in its pool (G9.2), and batch
    layers wait for step 4d.
  - **ORANGE-063 P2:** `credit.CheckHashed` takes the hash and tids the
    caller worked out, and `Chain.Add` hashes each once. **P3:**
    `AtHead(serial, fn)` gives one view of a credit at its head for a page
    of pending transactions. **ORANGE-062 P4:** `AddPoolPage` adds a
    page before the head table is asked for anything else.
- **Why:** D251's plan for 4c-2b, with C6 and C7 made into what the
  package promises its caller, so the p2p side in steps 5 and 6 only
  routes `Deferred` to the chase and `Want` to fetches.
- **Consensus:** None. What is valid and which history is selected are
  as before; `CheckHashed` passes and refuses the same entries as `Check`
  given the entry's own hash and tids.
- **Tier:** `pkg/creditpool`, `pkg/engine` (`CreditPools`),
  `pkg/creditchain`, `pkg/poolhist`, `pkg/credit`. Tests:
  `TestC6HeavierRootRivalFromAnEmptyBudget`,
  `TestC6OverBudgetWaitsForTheChase`,
  `TestC7MissingDataIsFetchedNotRefused`,
  `TestC7PrunedRivalIsFetchedAgainWithItsLayers`.

### D255. Credit series round 8 fixes: form before fetching, and pending shares (BLUE-059)

- **Decision:**
  - **Form and work before Missing** (RED-162). Before a credit entry's
    previous is asked for, `Chain.AddPaying` hashes it and runs
    `credit.CheckFormHashed` (strength first, then TE 4.1's stateless
    form). Before a pool entry's previous or credit entries are asked
    for, `creditpool` runs `poolentry.CheckForm`: its pool id, at most
    the pool's credit count of credit entries, none twice, and its
    strength. Each is already a rule of TE 4.1 or 4.2 that needs no
    state; only the order changes, so C7 still holds (missing data is
    never invalid). A pool entry that passes asks for at most one credit
    entry per credit, plus its previous. The caller asks the sender
    first and other peers once the item's work is checked, within the
    chase budget (G15.6).
  - **Pending shares** (RED-163), node policy (G7.4) in
    `creditpool.Config`: at most `PendingRivals` (default 4) pending
    entries naming the same previous entry and `PendingPerCredit`
    (default 64) of one credit, beside `MaxPending` (4,096) per pool.
    Past a share an entry takes the place of a pending one there only if
    it is worth more (one that pays over an empty one). In a full pool a
    credit with fewer pending entries than the most crowded one takes a
    place there from one worth no more. Only an entry no pending entry
    builds on is let go (`Evicted`), the newest of the least worth; it
    stays held until `Prune`, so a pool entry naming it needs no fetch.
  - **`PruneDue`:** once more credit entries are held but not pending
    than `MaxPending` since the last `Prune`, a result asks the caller to
    run `Prune`, so held entries are bounded by count as well as by time.
- **Not built:** a per-sender share of the pending set: a `Sender` has
  no identity yet. The engine can add one when it hands peers' items in
  (step 5).
- **Why:** a zero-work item made the node fetch a list of the sender's
  choosing (Red: 100,001 hashes for one 3.2 MB pool entry), and empty
  rivals on one head held a pool's pending set, so an honest payment was
  never pending and was dropped at each Prune.
- **Consensus:** None. What is valid, what is missing and what is heavier
  are unchanged; the pending set never decides a history's weight.
- **Tier:** `pkg/credit`, `pkg/creditchain`, `pkg/poolentry`,
  `pkg/creditpool`. Tests: `TestBlue059FormBeforeMissing`,
  `TestBlue059PendingShares`.

### D256. ORANGE-064 decided; Black's C8 recorded

- **Decision:**
  - **P1 (`Prune` skips a pool that took nothing in) is merged.** Each
    pool keeps a `changed` mark, set by a new credit entry, pool entry or
    counted layer, and kept by a `Prune` that spared fresh pool entries
    so they are judged at the next one. It sits beside BLUE-059 as
    Black's merge notes say (CREDIT-ROUND-8D): the mark is set right
    after a new credit entry is held, before `makeRoom`, and `loose` is
    reset inside the changed branch of `Prune`. An unchanged pool holds
    exactly what a walk would leave it, so the result is the same.
  - **P2 (tids hashed four times per credit entry) stays open:** it
    crosses `creditchain`, `creditpool` and `poolhist`, and is weighed
    when step 5 hands credit entries in from the wire.
  - **P3 (`Prune` on a timer) goes into steps 5 and 6** with `PruneDue`
    (D255) as the count-driven trigger.
  - **Black's C8 holds for steps 5 and 6:** a layer `AddLayer` did not
    count, and a `Missing` or `Deferred` item, never go on the seen list
    or the known-bad list; answers to `Want` are taken whatever the seen
    list says; `Deferred` goes to the chase. Test: a layer delivered over
    the wire before its target, and the node still selects the rival it
    makes heavier. The engine never calls into `creditpool` while it
    holds its own lock (`creditpool` takes it through `follows`).
- **Consensus:** None.
- **Tier:** `pkg/creditpool`. Test: `TestOrange064PruneSkipsUnchangedPools`.

### D257. Step 4d lands in three parts; 4d-1: batch versions selected by from(batch k)

- **Decision:**
  - **Step 4d lands in three parts**, each a Black review:
    1. 4d-1: `pkg/batchver`, the versions of a series' batches as a tree
       from the series root (batch k + 1 names batch_id(k)), each weighed
       as its batch layers plus the selected histories of its pools, and
       selected by from(batch k) (SB 7.2, 7.3).
    2. 4d-2: pool ids and every pool id check follow the batch version of
       the history being judged, and the pool id caches are keyed by
       version (Black's C4): a transaction of a version not selected is
       another history, never invalid.
    3. 4d-3: the engine holds a `creditpool.Series` per held version,
       reports each version's pool weight to `batchver` (`SetPools`),
       takes rival releases in place of `ErrOtherVersion` (lifting Black's
       C1, the release blocker), and on a switch replaces the pools of
       the batches out and voids their transactions (SB 7.4).
  - **Selection is the pool rule one level up:** a held chain is
    selected only when strictly heavier after its fork than the selected
    chain, so a rival of batch k must beat batch k and every later batch
    built on it; on a tie the held chain stays; among several that beat
    it, the heaviest in total and then the lower tip id. No depth limit:
    a rival of batch 0 is weighed like any other. `Prune(keep)` keeps the
    selected chain, `keep` inactive ones and any heavier after its fork;
    a dropped version is fetched again when stated heavier (SB 8.3).
  - **A batch layer counts only while its batch is held** (G9.2), held in
    the tally per version and released when the version is dropped (C5).
  - **What `batchver` leaves to its caller:** a batch's validity (fields
    and release, `pkg/series`) and the weight of its pools, worked out
    from that version's own pool histories (C4).
  - **`tally.Layers` no longer empties the target's sum.** It returned
    the running sum itself, and `weight.Sum.Weight` empties a sum, so a
    second read, and every own(m) or own(p) after it, lost that target's
    layers. Nothing outside tests called it before `batchver`; it now
    reads a copy (`TestLayersReadsWithoutEmptying`).
- **Consensus:** SB 7.2 and 7.3 as a library; no node behaviour changes
  until 4d-3.
- **Tier:** `pkg/batchver`, `pkg/tally`. Tests:
  `TestRivalMustBeatEveryLaterBatch`, `TestRootRivalAndBatchLayers`,
  `TestAddRefusals`, `TestPrune`.

### D258. Credit series round 9 fixes: batch version sums (BLUE-060)

- **Decision:** `pkg/batchver` keeps its sums so that a pool change costs
  what it can change, not every held chain (RED-164). It builds on
  ORANGE-065 P1 (#516), whose `pkg/batchver` files it takes unchanged
  first, so the two merge in either order.
  - **The selected chain has a Fenwick tree** over its versions' weights,
    indexed by batch serial beside ORANGE-065's chain index: its weight
    up to or after any of its versions is O(log n). It is cut at the fork
    and rebuilt along the new versions on a switch.
  - **Only what can change is looked at.** Every change keeps the
    invariant that no held chain is strictly heavier after its fork than
    the selected one. So a gain on the selected chain, or a loss on a
    rival, selects nothing; a gain on rival version x looks only at the
    chains through x, which all fork from the selected chain at x's
    first selected ancestor, so their totals rank as their weights after
    that fork; only a loss on the selected chain runs the full
    `Reselect`. A version keeps its children, so `From` of a rival walks
    only what is built on it.
  - **`Prune` spares versions held since the last `Prune`**, as
    `creditpool` spares new pool entries (C7): a version just fetched has
    its pools reported before it can be judged lighter. `Loose()` counts
    versions held off the selected chain since the last `Prune`, for a
    settable node limit that brings the next `Prune` forward (4d-3).
    Nothing over the limit is refused; a heavier version is never
    dropped, and a dropped one is fetched again when stated heavier
    (SB 8.3).
- **Not built:** batching `SetPools` per page or tick (ORANGE-065 P3) is
  for the 4d-3 caller.
- **Note for the owner (from RED-164, not a fix):** a rival version needs
  only the release of the issuer in force at its batch, so a rotated-out
  key can still sign rivals of its era. They win only if strictly
  heavier, so they cost work, not credits.
- **Why:** rival versions cost only an issuer signature, and each one
  made every later pool change in the series walk every held chain
  (Red: 12 ms per `SetPools` with 20,000 rivals at depth 32).
- **Consensus:** None. Which chain is selected is unchanged: strictly
  heavier after the fork, ties keep the held chain, the heaviest total
  and then the lower tip id among several, no depth limit.
  ORANGE-065's random test logs the same digests on this code as on
  #516's with its prunes left out (`Prune` now spares new versions).
- **Tier:** `pkg/batchver`. Test: `TestBlue060RivalsCostOnlyTheirSubtree`.

### D259. ORANGE-065 decided; Black's C9 recorded

- **Decision:**
  - **P1 (batch version selection without walking every chain) is
    merged in BLUE-060's form**, which builds on Orange's files (a gain on
    the selected chain needs no look, a rival's sums come from its own
    branch, `Selected` by index) and adds the Fenwick tree and the
    branch-local reselect (D258). Orange's random digest test is kept.
  - **P2 (pending evictions look only at the share they take from) is
    merged:** each pool keeps the pending entries no pending entry builds
    on, all of them and per credit and per previous entry, so `makeRoom`
    picks the same victim as a scan of the whole set
    (`TestOrange065PendingShares`). Orange's fix to
    `BenchmarkCreditPoolPrune` for the per-credit share is kept.
  - **P3 (report a version's pools together, once per page) goes into
    step 4d-3**, where the engine calls `SetPools`.
  - **Black's C9 holds for steps 4d-2 and 4d-3** (CREDIT-ROUND-9D):
    `SetPools` counts every pool of a version, followed or not (SB 8.1);
    pools follow their version (C4); a version added or held again has
    its batch layers and its pools' entries and layers asked for before
    it is judged lighter, and a batch layer on a version not held is never
    listed as seen; once C1 is lifted rivals only wait (`Loose` only
    brings `Prune` forward), never known-bad; a switch replaces and voids
    per SB 7.4. Tests: a batch-0 rival heavier only through later pools
    is selected; a node following one pool and one following all select
    the same version; a pruned version shown heavier is fetched again and
    selected.
  - **Red's note on keys rotated out signing rivals** needs no owner
    question: SB 6.5 covers it (Black).
- **Consensus:** None.
- **Tier:** `pkg/batchver`, `pkg/creditpool`.

### D260. Step 4d-2: pool ids follow the batch version

- **Decision:**
  - **`Series.Version(rs)` is the series under one batch chain**: built
    from the releases of batches 0 to n − 1 of that chain, each checked
    as `AddRelease` checks it (fields against the batch before, the
    issuer in force's witness), sharing the series' definition and
    policy, with its own batch state. Its pool ids, `CheckCredit`, credit
    count and pool id cache follow that chain alone, so a rival version
    is held as the series of its own chain beside the selected one, and
    every check on a transaction or entry of it (`credit.CheckForm`,
    `poolentry.Check`, `creditchain`, `creditpool`, all of which take a
    `*series.Series`) judges it against its own version (Black's C4).
    Only a series whose batch fields do not follow can have versions
    (SB 4: an implied batch, released or not, has one), so `Version`
    returns `ErrOneVersion` otherwise.
  - **The caches are keyed by version:** the pool id cache lives in each
    series value. The engine's pool-to-series hint maps a pool id, which
    covers its batch id, to a series value, and is dropped when that
    value is no longer the one the engine holds for its id; step 4d-3,
    which replaces the value on a switch, keeps that check.
  - **Another history is never invalid:** `creditpool.OtherHistory`
    marks an item whose pool id is not this version's
    (`credit.ErrWrongPool`, `poolentry.ErrWrongPool`,
    `creditchain.ErrOtherCredit`), and `Invalid` is false for it; the
    caller routes it by pool id to the version that holds that pool.
  - **Left to step 4d-3 (C9):** a `creditpool.Series` per held version,
    weighing every pool of a version whether followed or not (SB 8.1),
    asking for a version's batch layers and its pools' entries and
    layers when it is added or held again, reporting `SetPools` once per
    page (ORANGE-065 P3), lifting `ErrOtherVersion` (C1) so rivals only
    wait, and replacing and voiding on a switch (SB 7.4).
- **Consensus:** None in what is valid: each version's objects are
  checked by the same rules against their own chain.
- **Tier:** `pkg/series` (`Version`, `NewestID`), `pkg/creditpool`
  (`OtherHistory`). Tests: `TestVersionFollowsItsOwnChain`,
  `TestVersionOfAnImpliedSeries`, `TestVersionPoolsJudgeTheirOwnVersion`.

### D261. Credit series round 10 fixes: only a pool id of no pool here is another history (BLUE-061)

- **Decision:** `creditpool.OtherHistory` (D260) covers only an item
  whose pool id is none of this version's pools (RED-165). A pool id
  covers its batch id, so a version that shares it shares the batches up
  to it and the same pool and serial range: an item naming one of this
  version's pool ids is judged here.
  - **A credit entry naming another of this version's pool ids** than
    its credit's pool is `ErrOwnPoolID`, which `Invalid` counts.
  - **A pool entry naming one of this version's other pools** is taken
    in by that pool (or is `ErrNotFollowed` if the node does not follow
    it), so routing by pool id never sends it back here.
  - **Work first:** a credit or pool entry below the series' minimum
    entry strength is `ErrWeak` whatever pool id it names. The minimum is
    a series parameter, the same in every version, so no rival history's
    item is judged invalid by it.
  - **The lookup:** each `creditpool.Series` keeps an index from its
    version's pool ids to pools, built on the first item that names a
    pool id other than its own pool's and grown with the version.
  - **For the 4d-3 caller:** an `OtherHistory` item whose pool id no held
    version has is dropped and counted per sender as junk, in the
    tracker family of `RepeatFlood` and `OverBudget` (G16.3), not as an
    offence, since a version not yet held may make the pool id real.
    Not built here: there is no caller yet.
- **Why:** with D260 a zero-work item with a made-up pool id was never
  invalid or counted, and an item invalid in the only version its pool
  id belongs to was routed back to that version (Red: five zero-work
  items, all another history).
- **Consensus:** None. What is valid is unchanged, and an item of a
  rival version (a pool id not of this version) is still never invalid
  here (C4).
- **Tier:** `pkg/creditpool`. Test: `TestBlue061OwnPoolIDs`;
  `TestBlue059FormBeforeMissing` now uses a pool id of no pool here for
  its other-history case.

### D262. ORANGE-066 decided; Black's C10 recorded

- **Decision:**
  - **P1 (a version shares the held chain's checked releases) is
    merged:** `Series.Version` takes the releases equal to the held
    chain's (same batch and witness) as already checked and shares the
    held state's slices up to there, so a rival of the newest batch no
    longer checks every issuer signature from batch 0. Black found it
    copies exactly what `AddRelease` sets, with issuers from the shared
    part only (CREDIT-ROUND-10D); Orange's test compares every result and
    error with a version built on a node holding nothing.
  - **P2 (keep one series value per held version and extend it) goes into
    step 4d-3.**
  - **Black's C10 holds for step 4d-3:** an item whose pool id no held
    version has may be of a batch not yet here (SB 8.2). The node asks
    the sender and other peers for the missing batches and the sender's
    version chain before counting junk; it counts junk only for ids still
    unknown after that, and never puts the item on the seen or known-bad
    list (C8); waiting is bounded, or the item is fetched again, never
    refused for good. Optionally, a pool entry whose fetched credit entry
    names another pool id is invalid (TE 4.2). Test: a peer holding batch
    n + 1 sends its entries first; the node fetches the batch, takes the
    entries and counts no junk. The engine's route hint stays checked
    against the series value it holds when 4d-3 replaces it on a switch.
- **Consensus:** None.
- **Tier:** `pkg/series`.


### D263. Step 4d-3 split; step 4d-3a: `pkg/seriesver` holds batch versions with their pools

- **Decision:**
  - **Step 4d-3 is built in two parts.** 4d-3a (this one) is a library,
    `pkg/seriesver`, that holds every batch version of one explicit
    series with its pools and selects among them. 4d-3b wires it into
    the engine and the peer code: the release path takes a rival version
    instead of refusing it (`ErrOtherVersion` and `ErrOtherChain` in
    `pkg/p2p/release.go` and `pkg/rpc/release.go`, lifting Black's C1);
    a switch replaces the engine's series value and voids the pools of
    the batches out (SB 7.4), with the route hint checked against the
    value held (C10); the asks below go out to the sender and peers; and
    stored releases keep every held version (with White).
  - **`seriesver.Holder`:** each version is held as the series of its own
    chain (`Series.Version`, D260) with a `creditpool.Series` over that
    batch's pools alone. Items are routed by pool id (a pool id covers
    its batch id, so it names one version). After any change to a
    version's pools, its pool weight (`creditpool.Series.Weight`, new) is
    reported to `batchver.SetPools`, once per page.
  - **C9:** every pool of a version is weighed whether or not the node
    follows it (the Holder has no follow setting), so a node following
    one pool and one following all select the same version (C9.1). Pools
    follow their version (C9.2). A release taken in, or taken in again
    after a prune, asks for its batch layers and for each of its pools'
    entries and layers, and `batchver.Prune` spares it until the next
    Prune (C9.3); a batch layer on a version not held is dropped, never
    kept as seen. A rival release is taken and weighed, never refused for
    being another version; the only wait is a missing previous batch,
    which is asked for (C9.4). A switch is returned with the batches out
    and in, and `PoolsOf` gives the pools to replace (C9.5).
  - **C10:** an item whose pool id no held version has is `Unknown`, with
    the pool id to ask the sender and peers about (the batch holding it
    and the sender's version chain). Nothing is held, nothing is
    invalid, and the library counts nothing against the sender; junk
    counting for ids still unknown after the ask, and the bound on
    waiting, are the caller's in 4d-3b.
  - `Config.KeepVersions` (node policy, default 4, below 0 none) is how
    many inactive chains `Prune` keeps beyond those it always keeps.
  - Orange's ORANGE-066 P2 (one series value per held version, extended)
    is how a version is held: built once when its release is taken in.
- **Why:** the version choice, the per-version pools and the C9 and C10
  rules can be tested on their own before the engine depends on them,
  as with 4c-2b and 4d-1.
- **Consensus:** None in this step. Nothing calls the library yet; what
  a node accepts is unchanged until 4d-3b.
- **Tier:** `pkg/seriesver` (new), `pkg/creditpool` (`Weight`). Tests:
  `TestC9RivalOfBatch0HeavierThroughLaterPoolsIsSelected` (C9.6 tests 1
  and 2), `TestC9PrunedVersionShownHeavierIsFetchedAgain` (C9.6 test 3),
  `TestC10EntryBeforeItsBatchIsTakenAfterTheBatch` (C10.5).

### D264. Credit series round 11 fixes: bounded work per release and per unknown pool id (BLUE-062)

- **Decision:** `pkg/seriesver` keeps the work of one call bounded
  whatever a release's pool count or depth, and checks an item before it
  asks the network about it (RED-166, RED-167, RED-168). It builds on
  ORANGE-067 P1 (#528), whose `pkg/series` and `pkg/seriesver` files it
  takes unchanged first, so the two merge in either order.
  - **Pool ids are worked out lazily (RED-166).** A release indexes at
    most `Config.IndexPools` (default 1,024, held between 1 and 65,536)
    of its batch's pool ids; the rest are indexed as the caller pages
    them with `PoolIDs(id, from, n)` (at most `IndexPools` a call), or
    when a credit entry names one, found by its serial among the
    versions whose batch holds that pool. The index keeps each pool's
    number, so routing needs no scan. A version asks for its pools with
    one `WantPools` (batch id), not one `WantPool` per pool; C9.1 asks
    that every pool be weighed, and the caller pages them under the
    chase budget (G15.6). A pool entry or layer of a pool not yet indexed
    is `Unknown` until its page is reached: it waits, never refused.
    `PoolsOf` works the ids out without the Holder's lock.
  - **A version extends its parent's series (RED-167).** ORANGE-067's
    `Series.Extend` checks only the new release against its parent's
    chain, so a release, or a rival at any depth, costs one witness
    check, not one per batch.
  - **Work before asking (RED-168).** An item whose pool id no held
    version has indexed is checked for its own strength first (credit
    and pool entries against `MinEntryStrength`, a layer against
    `MinLayerStrength`): both are series parameters, the same in every
    version, so a weak item is invalid wherever it names (`ErrWeak`).
    One that passes is `Unknown`; the first such item for a pool id
    since the last `Prune` asks for the batch holding it, and at most
    `Config.MaxAsked` (default 4,096, held between 1 and 2^20) pool ids
    are asked about between Prunes. `Prune` forgets the asks, so one not
    answered is asked again: the bound only delays.
- **For the 4d-3b caller:** count `Unknown` items per sender as junk
  (D261), and send `WantBatchOf` to the sender first and other peers
  under the chase budget.
- **Why:** one release of 2^20 pools held the lock for 2.7 s with
  1,048,577 asks; 400 releases cost 80,200 witness checks; and 1,000
  zero-work items with random pool ids made 1,000 asks (Red).
- **Consensus:** None. What is valid and which version is heavier are
  unchanged; every pool of a version is still weighed (C9.1), and an
  item of a batch not yet held is still never invalid (C10).
- **Tier:** `pkg/seriesver` (with ORANGE-067's `pkg/series` files).
  Tests: `TestBlue062ReleaseOfManyPools`, `TestBlue062UnknownPoolIDs`,
  `TestBlue062WitnessChecksPerRelease`.

### D265. ORANGE-067 decided; Black's C11 recorded

- **Decision:**
  - **P1 (a version extends its parent's series) is merged:**
    `Series.Extend(r)` returns, for the next release of the chain the
    parent was shared from, a view one batch longer with nothing checked
    again, and otherwise checks `r` as `AddRelease` does; `firsts`
    records where the issuer is new, so a view needs no walk. Building a
    node's versions is linear in its chain (Orange: 7.7 ms at 1,000
    batches, from 202 ms). It came in with BLUE-062 (D264), whose first
    commit is Orange's files unchanged. Black found it checks each
    release once against its own previous batch (CREDIT-ROUND-11D).
  - **P2 (a running sum for a version's pool weight) stays open:** about
    5 µs a page at today's pool counts; built when a series' batches
    hold enough pools for it to matter.
  - **P3 (one Holder per series, built once) is how step 4d-3b wires
    it.**
  - **Black's C11 holds for step 4d-3b:** with lazy pool ids (D264), an
    unknown pool id may be a pool of a held batch not yet indexed. The
    node tells the two cases apart and never counts such an item as
    junk; it brings a version's paging forward when peers keep naming
    its unindexed pool ids; paging reaches every pool of every held
    version (C9.1), and items dropped as unknown are fetched again when
    paged, never put on the seen or known-bad list; junk is counted only
    after the sender's chain was asked for (C10.2) and every held version
    is fully indexed. Test: a batch with more pools than `IndexPools`; a
    pool entry and a layer past the first page are taken in and weighed,
    with no junk counted.
- **Consensus:** None.
- **Tier:** `pkg/series`, `pkg/seriesver`.

### D266. Step 4d-3b split; step 4d-3b-1: rival releases are held, passed on and kept

- **Decision:**
  - **Step 4d-3b is built in two parts.** 4d-3b-1 (this one) gives each
    explicit series its batch versions in the engine and moves the
    release path to them. 4d-3b-2 feeds them the items and layers, moves
    selection to them (a switch replaces the series the engine runs and
    voids the pools of the batches out, SB 7.4, with the route hint
    checked against the value held), asks for missing batches and
    pools, and counts junk only under C10 and C11.
  - **The engine holds one `seriesver.Holder` per explicit series**,
    built once by `AddSeries` with `Config.Versions` (ORANGE-067 P3), and
    kept in step with the running chain as it takes releases.
  - **A rival release is taken, never refused for being another version
    (lifting Black's C1 on the release path).** `node.AddReleaseContext`
    sends a release that the running chain answers with
    `series.ErrOtherVersion` or `series.ErrOtherChain` to
    `node.TakeRival`: checked in full against the chain it names and held
    with its pools. One whose previous batch is held in no version is
    `ErrRivalWaiting`: not held, not invalid. The RPC answers
    `rival: true` and `poon series add-release` says the node keeps
    running its chain.
  - **Peers:** a rival of a held batch number (the newest included, which
    was dropped before) or the next batch built on a rival goes to
    `TakeRival`. A new one that checks is rewarded as a first delivery
    and passed on; one held already is dropped as a held release is; one
    waiting for its previous batch counts as a repeat, as before
    (RED-152); one that does not check against the chain it names is an
    offence, as for any release. On connect a peer is sent the running
    chain's releases, then the rivals held, each after its previous.
  - **Stored versions:** the rivals are kept in `versions.json` beside
    node.json (rewritten whole, durably, `fsutil.WriteFile`), not in
    node.json, so the chain a node runs and what tools read from
    node.json are unchanged. On start each rival is checked in full
    again; one that no longer checks is left out, with the ones built on
    it. `Prune` with `KeepVersions` (default 4) bounds them, sparing the
    newest.
- **Why:** rivals must reach every node and be held there before any
  weight can select them; this part changes no selection, so it can be
  checked on its own.
- **Consensus:** None. The chain a node runs, and what it accepts in
  pools, are unchanged; rival releases were information before and are
  held information now. No release becomes acceptable or unacceptable.
- **Tier:** `pkg/engine` (`Versions`), `pkg/node` (`TakeRival`,
  versions.json), `pkg/p2p` (release path), `pkg/rpc`, `pkg/cli`,
  `pkg/seriesver` (`Rivals`), `pkg/nodepolicy` (`ReleaseAdded.Rival`).
  Tests: `TestRivalReleasesAreHeldAndKept`; `TestBlue053RivalChainNoOffence`
  now also checks the rival chain is held.

### D267. A chase that switches short of a stated weight is offered again; fetched layers are announced

- **Decision:** two gaps that left a node one layer short of its peers
  until the next weight check, a minute later (the p2p race test
  `TestRequestedDataIsNotForwarded` failed about 1 run in 100 under
  `-race`, and once on each of #526 and #529):
  - **A layer the node asked for that moves no tip is announced.** Data
    a node asked for is never forwarded; a switch it causes is announced
    by a notice. A fetched layer on an entry already selected changes no
    tip, so peers heard nothing. It now sends a notice of the entry the
    layer is on, with the node's stated weight, to the peers it would
    tell of a switch.
  - **A chase that switched short of a sender's stated weight is offered
    again.** The chase queue drops a group when its chase switches, with
    any higher weight a sender stated meanwhile. After a switch, each
    sender of the group whose stated weight is still above the node's is
    offered again (a group of its own, as any stated weight), so the
    rest is chased at once; one the node holds by then ends as caught.
- **Why:** the test had a third node take the middle node's history
  while the middle node was still fetching layers: the chase switched at
  160 with 176 stated, and the last layer reached no one.
- **Consensus:** None. What a node accepts and selects is unchanged; it
  learns sooner.
- **Tier:** `pkg/p2p` (forward.go, chase.go). Test:
  `TestRequestedDataIsNotForwarded` (1,200 runs with `-race`, no
  failure, from about 1 in 100); `converged` now logs each node's state
  on a time-out.

### D268. Credit series round 12 fixes: rivals are new only once (BLUE-063)

- **Decision:** a rival release sent again is never new again because
  a Prune made room for another (RED-169). It builds on ORANGE-068 P1
  (#534), whose `pkg/node` files it takes unchanged first (versions.json
  written once per `VersionsWriteDelay` and at Close), so the two merge
  in either order.
  - **Pruned by count.** `node.TakeRival` prunes the series' batch
    versions only when `seriesver.Holder.PruneDue` says so: once
    `Config.PruneAfter` (default 64, held between 1 and 4,096) versions
    were taken off the selected chain since the last `Prune`. A rival
    taken stays at least that long, and the next `Prune` still spares
    it (C9.3).
  - **Dropped versions are remembered.** `Prune` records the batch ids
    it drops, the last `Config.RememberDropped` (default 4,096, held
    between 1 and 2^20), until one is held again. `TakeRival` answers a
    release of one of them `Dropped`: not taken, not a first delivery,
    not announced, not written; the p2p host counts it as a repeat, as
    for any release that brings nothing new.
  - **Only delays.** `Dropped` is not a refusal: `AddRelease` takes the
    version again whatever the set says, which the chase does for a
    version stated heavier (SB 8.3) once weights reach the versions in
    step 4d-3b-2, and `Prune` never drops a version heavier after its
    fork. The set forgets the oldest first.
- **Why:** with every rival weighing zero, `Prune` before each add
  dropped one rival to make room for the next, so 10 rivals sent 5 times
  were `Added` 33 times, each a first delivery, an announce to every
  peer and a `versions.json` rewrite (Red).
- **Consensus:** None. Which version is selected is unchanged, and a
  rival is still never refused for being another version (C1 lifted).
- **Tier:** `pkg/seriesver` (`PruneDue`, `Dropped`, `Config.PruneAfter`,
  `Config.RememberDropped`), `pkg/node` (`TakeRival`,
  `RivalAdded.Dropped`). Tests: `TestBlue063RivalsSentAgainAreNotNew`,
  `TestBlue063DroppedAndPruneDue`.

### D269. ORANGE-068 decided; Black's C12 recorded

- **Decision:**
  - **P1 (write versions.json on a timer) is merged:** a new rival marks
    its series and the file is written once, `VersionsWriteDelay` (1 s)
    later, and on Close; `syncVersions` copies nothing when the versions
    already hold the running chain's newest batch. A rival lost to a
    crash inside that second is only not held, and peers send it again on
    connect, as for node.json (RED-154). It came in with BLUE-063 (D268),
    whose first commit is Orange's files unchanged; Black cleared both
    (CREDIT-ROUND-12D).
  - **P2 (a rival chain shares its parent's batches) stays open:** the
    copy in `Extend` is quadratic only in rival depth, which `Prune`
    bounds.
  - **P3 (one notice per fetched page) is for step 4d-3b-2.**
  - **Black's C12 holds for step 4d-3b-2:** a `Dropped` or
    `ErrRivalWaiting` version only waits. A version stated heavier is
    taken again through `AddRelease` whatever `Dropped` says;
    `ErrRivalWaiting` asks the sender for the previous batch and walks
    back; no repeat count may cut off a peer stated heavier before the
    chase has asked it; `Prune` keeps any version heavier after its fork.
    Test: a pruned rival, then a peer states it heavier and sends it
    again; the node takes it, selects it and counts nothing against the
    peer. Black also notes D266 lifted only the release half of C1: the
    running chain still takes the first version it sees, so selection by
    from(batch k) stays a release blocker until 4d-3b-2.
- **Consensus:** None.
- **Tier:** `pkg/node`, `pkg/seriesver`.

### D270. Step 4d-3b-2: the running chain follows the batch versions' selection

- **Decision:**
  - **The chain a node runs is the one its batch versions select by
    from(batch k), not the first it saw (the selection half of Black's
    C1).** When the versions select another chain (`node.AddBatchLayer`,
    `node.TakeRival`, or on start), `switchVersions` writes it:
    `versions.json` first, with the batches moved out marked void until
    node.json runs the new chain's tip, then node.json with the new
    chain. The chain left becomes the rivals in `versions.json`. The node
    takes no release of that series until it is reloaded
    (`ErrSwitching`), and node.json is never written back to the old
    chain meanwhile. The p2p host and the RPC reload it.
  - **Void pools (SB 7.4):** on the next start, before any pool store is
    opened, the stores of the pools of each batch moved out are moved to
    `pools/SERIES/void/BATCH/`; nothing is deleted. A void entry whose
    switch node.json does not run (a crash between the two writes) sets
    nothing aside and is dropped; that start switches again if the
    versions still select that chain. A start that switches opens the
    node again, once.
  - **Batch layers are kept** in `versions.json` with the rivals
    (`seriesver.Holder.BatchLayers`) and checked again on start, so a
    restart selects the same chain.
  - **`POST /v1/series/batch-layer`** gives the running node a batch
    layer (`{counted, switched, reloading}`); a command for it comes with
    the grinding of batch layers.
- **Not in this step, for step 5 (the wire carries credit-series
  objects):** pool entries, credit entries and leveled layers reach the
  versions only when the wire carries them, so the asks (`WantBatch`,
  `WantPools`, `WantBatchOf`), the junk rules of C10 and C11, and the
  parts of C12 that need a version's weight stated by a peer (a `Dropped`
  version stated heavier taken again, `ErrRivalWaiting` asking the sender
  and walking back, no repeat count cutting off a peer stated heavier)
  are built there. What holds now: a dropped or waiting rival only waits
  and is never invalid for it; `AddRelease` takes a dropped version
  again; `Prune` keeps any version heavier after its fork; a heavier
  version is run. ORANGE-068 P3 (one notice per page) goes with them.
- **Why:** Black named selection by from(batch k) a release blocker until
  this step (CREDIT-ROUND-12D); the inputs that make a version heavier on
  the network arrive with step 5, which then needs no change here.
- **Consensus:** None new: this applies SB 7's selection rule. Which
  chain a node runs now depends on weight, as the design says, where it
  depended on arrival order.
- **Also:** `seriesver.Prune` remembers the ids it drops in the order the
  versions were taken in, not the map's order, so the newest dropped are
  those kept past `RememberDropped` (D268). `TestBlue063DroppedAndPruneDue`
  depended on the map's order and failed about one run in three.
- **Tier:** `pkg/node` (switch.go, versions.go), `pkg/seriesver`
  (`BatchLayers`, the order of dropped ids), `pkg/rpc`, `pkg/p2p`, `pkg/nodepolicy`
  (`ReleaseAdded.Switched`). Tests: `TestHeavierVersionIsRun`,
  `TestVoidOfAnUnfinishedSwitchIsDropped`.

### D271. Credit series round 13 fixes: void entries are checked, and cost what is on disk (BLUE-064)

- **Decision:** `applyVoid` does not take `versions.json`'s void entries
  on trust (RED-170). It builds on ORANGE-069 (#540), whose `pkg/node`
  files it takes unchanged first (the series' pool directory read once),
  so the two merge in either order.
  - **The batch must be held off the running chain.** An entry whose
    batch is on the chain node.json runs is dropped with a warning, as
    is one whose batch the series' batch versions do not hold (each
    release there was checked in full when taken). A switch keeps the
    chain it leaves as rivals in `versions.json`, so the batches it
    marks void are held at the next start.
  - **The pools are the held release's.** The range set aside is that
    release's `StartPool` to `EndPool` (`seriesver.Holder.Release`), not
    the numbers in the entry.
  - **Cost is the stores on disk.** The loop is over the stores the
    series' directory holds, each matched to the batch whose range holds
    its pool, not over every pool of a batch, so neither `MaxPools`
    (which may be `NoLimit`) nor a start stopped partway makes the next
    start slower. The entries are still cleared once the stores are
    moved; a start stopped before that moves what is left, at the same
    cost.
  - **What remains:** stores are named by pool number, so an edited
    entry naming a held rival can still set aside the stores in that
    rival's range. They are moved, never deleted, and the pools are
    fetched again from peers, as after any switch.
- **Why:** a void entry was trusted for its batch and range: one naming
  the running tip moved the running chain's pool stores aside, and a
  wide range cost one directory match per pool on every start (Red:
  0.96 s at 2^17 pools, about 2 hours at 2^30).
- **Consensus:** None. Which chain runs and what is valid are unchanged.
- **Tier:** `pkg/node` (`applyVoid`), `pkg/seriesver` (`Release`).
  Tests: `TestBlue064VoidEntriesAreChecked`; ORANGE-069's
  `TestOrange069VoidSetsAsideOnlyItsPools` now names a held rival batch.

### D272. Step 5a: one home for each series' pools (C13), and batch layers in their own log (ORANGE-069)

- **Decision:**
  - **ORANGE-069:** P1 (the `versions.json` write under its own
    `versionsFileMu`) and P2 (the series' pool directory read once when
    void pools are set aside) are merged as prototyped, with BLUE-064 on
    top (D271). **P3 is taken in its first form:** batch layers move out
    of `versions.json` into `batchlayers.log`, a `pkg/store` log of one
    record per layer counted (series id ∥ level ∥ target ∥ nonce, 73
    bytes, where the JSON took about 150). A layer is appended, so
    `versions.json` is no longer written again for each layer; it keeps
    the rivals and void entries only. The log is written again, with the
    layers the versions still hold, once its dead records (layers of
    versions pruned since, or that did not count on start) are more than
    half of it and at least `CompactBatchLayersMin` (1,024). Each record
    is checked again on start as any batch layer is, so a damaged file
    costs only layers. It is not synced after each record: a layer lost
    in a power cut is only not counted, and fetched again (C7). A
    `versions.json` that still has `layers` is read once and they move to
    the log. Grouping layers by target is not done: the log is already
    smaller, and appends make the size matter only on start.
  - **Black's C13, one home per version's pools (C13.1).** A series with
    batch versions keeps its pool entries, credit entries and leveled
    layers in its `seriesver.Holder` only, the running chain's included.
    The engine no longer builds a second `creditpool.Series` for it:
    `Engine.CreditPools` is now only for a series with one version of
    each batch (implied), where there is nothing to select between.
    `Engine.AddCreditEntry`, `AddPoolPage` and `AddLayer` take items of
    either kind of series and route them to that one home, by pool id;
    `node.AddCreditEntry`, `AddPoolPage` and `AddLayer` call them, bring
    the versions up to the running chain first (`syncVersions`), and
    switch as a batch layer does when an item makes the versions select
    another chain. `creditpool.Series.PoolIndex` routes by pool id for
    the implied case.
  - **C13.3 (switch on full weight only):** every switch goes through
    `switchVersions`, which acts on the `Holder`'s selection, and that
    selection weighs every pool item the node has taken in. C13.4's test
    is `TestC13PoolWeightIsWeighedBeforeASwitch`.
- **Not in this step, for the rest of step 5 and step 6:**
  - The wire does not yet call the node's new methods, so no pool item
    reaches the versions from peers. Before it does, the pool items a
    node takes must be kept in its stores (G12.1) and taken in again on
    start before `reselect` decides, or a restart would weigh the
    running chain on its batch layers alone (C13.3).
  - C13.2 (unfollowed pools counted through the claim chase, C3), the
    asks, the junk rules of C10 and C11, and C12's stated-weight parts
    still need the wire.
- **Why:** Black's C13: a second copy of the running chain's pools that
  selection did not read would let a rival with a few batch layers win
  over a chain heavier by its pools. Orange measured the batch layers in
  `versions.json` at 14.6 MB and 0.26 s a write at 100,000 layers, and a
  write outlasting its one-second timer at about 900,000.
- **Consensus:** None. Which chain is selected is SB 7.2's rule, now fed
  by every pool the node holds; the log only changes how layers are
  kept.
- **Tier:** `pkg/engine` (pools.go, `AddSeries`, `CreditPools`),
  `pkg/node` (pools.go, batchlayers.go, versions.go, switch.go),
  `pkg/seriesver` (`Pruned.Layers`), `pkg/creditpool` (`PoolIndex`).
  Tests: `TestC13PoolWeightIsWeighedBeforeASwitch`,
  `TestBatchLayersAreKeptInTheirLog`.

### D273. Credit series round 14 fixes: no switch the reload undoes, and every running pool routed (BLUE-065)

_The switch gate below is removed by D274 (Black's C14), once pool items survive a restart; its RED-171 test is replaced by `TestC14PoolWeightSwitchSurvivesRestart`._

- **Decision:**
  - **A switch needs the restart's selection to agree (RED-171).** Pool
    items are held in memory until G12.1 keeps them in the stores, so
    the reload every switch needs weighs the versions without them. A
    switch decided on pool weight was undone by that reload, after
    `applyVoid` had set the chain switched back to's own pool stores
    aside, and each resend of the same items did it again.
    `switchVersions` now switches only when `Holder.Tip` (the full
    weight) and `Holder.TipOnLayers` agree. `TipOnLayers` rebuilds a
    `batchver.Versions` from the versions held, the selected chain
    first so ties keep it, and their batch layers, with no pool weight:
    what a start running the selected chain would select. It is cached
    until a release, a batch layer or a Prune changes it, so pool items
    never trigger a rebuild. When the two disagree the node logs once
    per tip and does not switch. Pool weight still counts in the
    selection: it keeps a rival heavier on batch layers alone from being
    run (C13), it just cannot move the node by itself until the items
    survive a restart.
  - **Rivals are those off the chain node.json runs.** With the
    selection allowed to differ from the running chain, `versions.json`
    and `sendReleases` would have written and sent the running chain
    as the rivals and dropped the selected rival. They now use
    `Holder.RivalsOf(tip)` with the running tip (the tip a switch wrote,
    until the reload).
  - **Every running pool is routed (RED-172).** `Holder.IndexStep(run)`
    works out the next `IndexPools` pool ids of a held version, those of
    the chain the node runs (`run`, which the versions may not select)
    and of the selected chain first and whole (as `Engine.CreditPools`
    did for the running pools before D272), then the rivals' while fewer than
    `Config.IndexRivals` (default 2^20, 1 to 2^26) pool ids are indexed.
    The node calls it from a background worker (`pkg/node/index.go`),
    holding no node lock, woken when a version is taken and stopped at
    Close. While it has more to do, an item of a pool id no held
    version has indexed is `Unknown` with `Indexing` set and asks for
    nothing, so the ask budget (`MaxAsked`) is never spent on a batch
    the node holds. Past `IndexRivals`, a rival's later pools stay lazy
    (`PoolIDs`, a credit entry's serial) and an item of one asks as
    before.
  - **Not built:** a bounded set holding items that came in while
    indexing ran (they are dropped uncounted, not marked seen, and are
    taken when sent again or fetched); counting switch-backs, which the
    first part makes unreachable from a switch the node itself makes; and
    a start's `reselect` still weighs batch layers alone until G12.1 (the
    known D272 gap), which this fix does not reach.
- **Why:** RED-171: the node flipped chains on every resend of free pool
  items and set its own pools aside each time. RED-172: since D272, pool
  entries and layers of the running chain's pools past the first 1,024
  of a batch were not weighed (C13.1) and each used an ask for a batch
  the node runs.
- **Consensus:** None. The selection rule (SB 7.2) is unchanged; the
  node only waits to act on it until the weight it acts on survives the
  reload. Waiting is a delay, never a refusal: once the pool items are
  kept (G12.1), or batch layers agree, the heavier chain is run.
- **Tier:** `pkg/seriesver` (`TipOnLayers`, `IndexStep`, `Indexing`,
  `RivalsOf`, `Config.IndexRivals`, `Result.Indexing`), `pkg/node`
  (`switchVersions`, `runningTip`, `index.go`), `pkg/p2p`
  (`sendReleases`). Tests: `TestBlue065PoolWeightAloneDoesNotSwitch`,
  `TestBlue065RunningPoolsPastIndexPoolsAreWeighed`,
  `TestBlue065TipOnLayers`, `TestBlue065IndexStep`.

### D274. Step 5b: pool items survive a restart (G12.1), and the switch acts on full weight (C14)

- **Decision:**
  - **Each batch version keeps its pool items.** Every credit entry,
    pool entry and leveled layer a version takes in through
    `node.AddCreditEntry`, `AddPoolPage` or `AddLayer` (held, not known
    before, not deferred or waiting on missing data) is appended to that
    version's own log, `versions/SERIES/BATCH.log`, a `pkg/store` log
    with three new record kinds: 5 credit entry, 6 pool entry, 7 leveled
    layer (pool id ∥ level ∥ target ∥ nonce). A version a Prune drops
    loses its log (it is fetched again when stated heavier, SB 8.3).
    The directory is apart from `pools/`, so a void (SB 7.4) never moves
    a version's items.
  - **Taken in again before the versions select.** On start, after the
    rival releases and the batch layers, each held version's log is
    taken in again through the same checks (`seriesver.Holder.Held`
    gives parents first, then the order taken), before `reselect`. A
    record that no longer checks is left out and logged. A restart
    therefore weighs the pools as the process before it did.
  - **Durable before node.json.** The logs append without waiting for
    the disk, and `switchVersions` waits until every log of the series
    is on disk before it writes node.json, so the reload that runs the
    new chain has the items that selected it. Between switches, an item
    lost in a power cut is only not held, and is fetched again (C7).
  - **C14: the switch acts on `Holder.Tip` alone.** D273's gate (switch
    only when `Tip` and `TipOnLayers` agree) is removed, with its
    once-per-tip log. `TipOnLayers` stays only to log, at Info, that the
    pools decided a switch. No switch, switch-back or fork-depth limit
    takes the gate's place (C14.3). C14.4's test is
    `TestC14PoolWeightSwitchSurvivesRestart`, which replaces D273's
    RED-171 test.
  - **ORANGE-070:** P2 is built. The batch layer log's compaction
    writes through `RewriteFunc`, encoding each record as it is written
    rather than holding every record at once (1.3 GB at 10^6 layers in
    Orange's measure). P1 (each target's layers added in one step, a
    pre-sized seen set, so a start recounts faster) is noted for when
    10^7 batch layers look likely. Orange's benchmark fix came with #546.
- **Not in this step:**
  - The wire still does not call the node's pool item methods; that
    comes with step 6, now that C14's (1) and (2) hold.
  - The version logs are not compacted: items a version's pools prune
    stay as dead records until the version is dropped. Orange to measure
    the growth before a compaction is built.
  - C13.2 (unfollowed pools through the claim chase) and the wire parts
    of C10, C11 and C12.
- **Why:** Black's C14: D273's gate would never run a rival heavier
  only by its pools (SB 7.3, 8.4, and the owner's rule that no node
  policy may make a heavier ledger unacceptable). It was needed only
  because the reload weighed the versions without their pool items.
- **Consensus:** None new. SB 7.2's selection, on every pool item the
  node holds, now decides which chain runs, across restarts too.
- **Tier:** `pkg/node` (poolitems.go, pools.go, switch.go, node.go,
  versions.go, batchlayers.go), `pkg/store` (record kinds 5 to 7),
  `pkg/seriesver` (`Held`, `Pruned.Dropped`). Tests:
  `TestC14PoolWeightSwitchSurvivesRestart`; the batch layer log tests
  cover the streamed rewrite.

### D275. Credit series round 15 fixes: the pool item logs hold what the pools hold (BLUE-066)

- **Decision:** a batch version's pool item log (`versions/SERIES/BATCH.log`,
  D274) is bounded as the version's pools are (RED-173). It builds beside
  ORANGE-071 (#552), whose early return in `switchVersions` it does not
  touch.
  - **Written again after every prune of the pools.** After
    `Holder.Prune` (every kept version's open log, when the pools
    dropped anything), when a credit entry reports `PruneDue` (the
    pending set turned away more than `MaxPending` since the last
    Prune: that version's pools are pruned alone, new
    `Holder.PrunePools`, and its log written), and after a start takes
    a log in again (the version's pools are pruned, and the log written
    when a record was left out or the prune dropped anything). The
    rewrite keeps a credit entry or pool entry its pool still holds
    (`HoldsCredit`, `HoldsPool`) and a layer whose target the pools
    hold (`Tally.Holders`). It reads the old file once for the
    locations of the records kept and writes them one at a time
    (`store.RewriteFunc` with `ReadAt`), so the log is never all in
    memory.
  - **Credit entries the pending set turns away are still written.**
    Red's first suggestion was to write only pending or held ones, but
    a pool entry may name one later, and is then held. If the credit
    entry were not in the log, the pool entry would be `Missing` on the
    next start, and the pools would weigh less than before the restart
    (C14). Such an entry is written once, and the log drops it at the
    next prune unless a held pool entry names it. So the log is at most
    what the pools hold plus the entries turned away since the last
    prune, which `MaxPending` bounds through `PruneDue`. An entry sent
    again after a prune is written again only until the next prune.
  - **A start brings back only what was held.** The prune after a
    version's log is taken in drops what the pending set and the held
    histories do not keep, as on arrival. It no longer waits for a
    rival release.
  - **Logs of versions not held are removed on start**, before the held
    ones are taken in. Their versions, and pools, are fetched again when
    stated heavier (SB 8.3), as for a version a Prune drops.
- **Why:** RED-173: every credit entry a version ever took stayed in its
  log, the turned-away ones included. Resends after a Prune appended
  again for free (963 KB to 1.92 MB for 3,000 entries), and each start
  replayed all of it into memory until the next rival release.
- **Consensus:** None. What a node keeps on disk and when it prunes are
  node policy (G7.4). Pruning only delays: a pool entry naming a dropped
  credit entry fetches it (C7).
- **Tier:** `pkg/node` (poolitems.go: `compactPoolItems`,
  `poolItemsKept`, `prunePoolsDue`, `removeUnheldPoolItems`; pools.go;
  versions.go; node.go: `versionsConfig`, set by tests), `pkg/seriesver`
  (`PrunePools`). Test: `TestBlue066PoolItemLogsKeepWhatThePoolsHold`.

### D276. Step 6a: peers push credit-series pool items to each other

- **Decision:**
  - **Three pushed types (G14.2):** 15 credit entry, 16 pool entry and
    17 leveled layer (pool id ∥ level ∥ target ∥ nonce; never a batch
    layer). They go in the series section (depth 2) only to peers that
    list the new hello feature `credit-items` at version 1. A node that
    does not know them ignores them, as any unknown type. The five-field
    scope header (G14.1) is not needed for them yet: the pool id is in
    the item, and the node routes by it.
  - **Taken into the one home (C13, C14):** `p2p` hands each item to
    `node.AddCreditEntry`, `AddPoolPage` or `AddLayer`, charging the
    sender's revert budget for the roll cost (C6). One taken (held and
    new) is a first delivery for the sender and is passed on to every
    other peer of the series that lists the feature, never back to the
    sender (FW 4 to 8, G15.1); a switch of batch versions reloads the
    node, as a batch layer does. One already held is nothing, and not a
    repeat. One invalid in itself (`creditpool.Invalid`) is an offence.
  - **What only waits is never held against anyone (C8, C10, C11):** an
    item that is Unknown (a pool id no held version has), Indexing (not
    indexed yet), Missing (waits on entries), Deferred (over the roll
    budget), or of a series or pool the node does not follow is dropped,
    with no offence, no repeat count and nothing kept as seen. The same
    item sent again once what it waits on is here is taken. The node
    keeps no seen list of its own for these items: the versions answer
    Known for what they hold.
  - **ORANGE-071:** P1 (a series already switching skips the switch
    work) merged with #552. P2 is BLUE-066 (D275). P3: the version logs
    open on start are counted in the open file limit check.
- **Not in this step (6b and after):**
  - The asks: requests for the batch of an unknown pool id
    (`WantBatchOf`, C10), for missing credit entries by hash (G14.3,
    G15.4), for a batch's pools (`WantPools`, C9.3, C11) and for layers.
    Until then a node relies on previous-before-next pushes (FW 9.5): a
    credit entry is passed on before the pool entry that lists it, and a
    target before its layers.
  - The chase of a Deferred item (C6), and C13.2 (unfollowed pools
    counted through the claim chase, C3).
  - C12's wire parts: a Dropped version stated heavier taken again,
    `ErrRivalWaiting` walking back, stated weights on items (G14.4).
  - Items the node builds itself (G13.4) and catch-up of a whole history
    (G15.5).
  - A cap on open version logs, should Orange find the file count grows
    with long chains.
- **Why:** step 6 begins with what Black asked be in place first (C14):
  pool items survive a restart, so a switch the wire's items decide is
  not undone. Pushing them is the smallest part of the wire that lets
  nodes weigh each other's pools.
- **Consensus:** None. The wire carries objects whose rules and weights
  are already the design's; what a node accepts is unchanged.
- **Tier:** `pkg/wire` (credititems.go, `OwnFeatures`), `pkg/p2p`
  (credititems.go, dispatch and budgets), `pkg/node` (file limit count).
  Test: `TestCreditItemsAreTakenAndPassedOn`.

### D277. Credit series round 16 fixes: a switch settles first, set-asides are kept, and a failed switch is the node's own (BLUE-067)

- **Decision:**
  - **A settle time before a switch (RED-174).** With
    `node.Options.SwitchSettle` set, which the daemon does with
    `DefaultSwitchSettle` (10 s, held at most `MaxSwitchSettle`, 10
    min), `switchVersions` does not switch when an item, layer or
    rival release leaves the versions selecting another chain. The
    first time, it starts the series' settle time. When that ends,
    `doSwitch` switches to the chain selected then, if that is still
    not the running one, and calls the hook named by
    `Node.SetSwitchHook`. The daemon names its reload. The deadline is
    fixed when the settle time starts and is not pushed back by later
    changes, so a heavier chain is run at most one settle time late,
    however the selection moves. Flips inside the window cost nothing,
    and a node reloads at most once per window and series. The number
    of changes seen in the window is logged. A start (`reselect`) still
    switches at once. A library caller, or a test, passes 0 and keeps
    the old behaviour. Close stops the timers before taking the node's
    lock, which a switch takes, and waits for a switch already running.
  - **Set-aside stores are never replaced.** `applyVoid` sets a pool's
    stores aside under `void/BATCH/`. When that folder already holds
    one of them from an earlier switch away from the same batch, they
    go into the first of `void/BATCH/2/`, `3/` and so on that holds
    none, so the files of one pool stay together. Nothing is deleted
    (D271 holds as written).
  - **A failed switch write is not the item's (RED-175).** `poolsAdded`
    puts the switch's error in `PoolsAdded.SwitchErr`, and `TakeRival`
    in `RivalAdded.SwitchErr`. Neither returns it as the call's error,
    so `handleCreditItem` and `takeRival` judge only the item: a taken
    item is rewarded and relayed, and no offence is charged. `doSwitch`
    clears `switched` and `switchedTo` when either write fails, and
    marks the series so the next item tries the switch again whether or
    not it moves the selection.
  - **Not built:**
    - swapping the running chain in place without a reload (Red's
      174.2), which needs the series' stores re-opened under a running
      node;
    - holding the relay back (174.3), which the settle time makes
      unnecessary;
    - a persisted flip count (174.5): only the changes seen in a window
      are logged;
    - turning `creditpool.Invalid` into an allow-list (175.3). With the
      switch error kept apart, no local error reaches it today.
  - **For Grey and White:** the settle time is an `Options` field the
    daemon sets, not a node.json setting yet. A setting would go in an
    object, with this floor of 0 and ceiling of 10 minutes.
- **Why:** RED-174: a minimum-strength layer pushed onto the lighter of
  two close versions flipped the selection, and every node it reached
  reloaded. In Red's test, 31 layers gave 6 reloads, and 4 of 6
  set-aside stores were overwritten. RED-175: a full disk made the node
  charge honest peers for valid, heavier items, and left the series
  unable to switch or take releases until a restart.
- **Consensus:** None. Selection is unchanged. Strictly heavier wins,
  and only when the node acts on it is delayed, by at most the settle
  time. That is node policy, and a delay is not a hard fork.
- **Tier:** `pkg/node` (switch.go: `switchVersions`, `settleLater`,
  `settled`, `SetSwitchHook`, `stopSettle`, `doSwitch`, `retrySwitch`,
  `setAsideDir`; pools.go; versions.go; node.go: `Options.SwitchSettle`),
  `pkg/daemon` (passes the settle time and the hook). Tests:
  `TestBlue067SwitchWaitsForTheSelectionToSettle`,
  `TestBlue067SetAsideStoresAreNeverReplaced`,
  `TestBlue067FailedSwitchWriteIsNotTheItems`.

### D278. Step 6b: a node asks the sender for what a pushed pool item waits on (C15)

- **Decision:**
  - **One new message, the credit ask (type 18).** `U8` kind ∥ `U16`
    count ∥ count × `Hash`, 1 to 64 hashes, in the series section. Kind
    1 asks for the batch holding each pool id, kind 2 for credit entries
    by hash, kind 3 for pool entries by hash. Any other kind, no hashes,
    more than 64 or bytes left over is malformed. It goes only to a peer
    that lists `credit-items` at version 2, which this build now lists.
    It is charged to the asker's request budget at the peer.
  - **Answers are pushes.** Kind 1 is answered with the release of the
    batch holding each pool id, and the releases before it back to one
    on the answering node's running chain (which the asker was sent on
    connect), oldest first, at most 64. Kinds 2 and 3 are answered with
    the entries held (`Holder.CreditEntry`, `Holder.PoolEntry`). What
    the node does not hold it leaves out. All are sent paced
    (`sendPaced`), never past half the send queue.
  - **C15.1 and C15.2: asked before charged.** An item that waits is
    still dropped and never kept as seen (C8). What it costs its sender
    now follows what it waits on:
    - Unknown (a pool id no held version has): the sender is asked for
      the batch (kind 1).
    - Missing: the sender is asked for the credit entries (kind 2) and
      pool entries (kind 3) it builds on.
    - Indexing or Deferred: nothing is asked and nothing is charged.
    - The item spends the sender's budget only when the sender was
      asked for the same thing at least 30 seconds ago (`askTTL`) and it
      is still not here.
    - A node keeps at most 256 asks per peer (`maxAsked`), forgetting
      each after 2 minutes or once what it named arrives. With 256 kept,
      an item waiting on something new is dropped unasked. It is charged
      only when one of the 256 is past 30 seconds unanswered.
    - A peer that does not list `credit-items` at version 2 cannot be
      asked, so it is held to the budget as in step 6a.
  - **C15.3: answers are not repeats or news.**
    - A release sent while a batch-of ask to the peer is under 30
      seconds old spends no entry budget, up to 64 per ask (256 at
      most), and a release among them that is not added is not counted
      as a repeat.
    - A credit or pool entry the node asked the peer for never spends
      budget and is not a first delivery for the peer. Taken, it is
      passed on like any new item (ORANGE-072 P4).
    - An item sent again after it was dropped while waiting is not a
      repeat, because nothing was kept as seen.
  - **ORANGE-072:**
    - P1 (budget a pushed item only when it was not news) and P2 (take
      inbox jobs from the front) merged with #558.
    - P3 is built: the inbox counts what each queue drops when full, and
      dispatch logs the counts at most once a minute.
    - P4 is built for requested items. No local path makes pool items
      yet (G13.4); when one does, it calls `PassCreditItem` too.
  - **BLUE-067's settle time as a setting:** adopted, in keeping with
    the owner's preference for settable limits with floors and
    ceilings. It is built with the next step as a node.json setting
    (floor 0, ceiling 10 minutes, default 10 seconds). Until then the
    daemon sets `Options.SwitchSettle`.
- **Not in this step:**
  - The chase of a Deferred credit item, and C13.2 (unfollowed pools
    counted through the claim chase, C3).
  - Asks for a batch's pools (`WantPools`, C9.3, C11) and for the
    layers on a target. Until then a node relies on previous-before-next
    pushes for those.
  - Keeping a dropped waiting item to retry once its answer is taken.
    For now the sender sends it again.
  - C12's wire parts, stated weights on items (G14.4), and catch-up of
    a whole history (G15.5).
- **Why:** C15, Black's condition for 6b: a peer pushing the items of a
  batch the receiver does not hold yet is honest, and must not be
  charged for it before it has been asked for that batch.
- **Consensus:** None. The ask only fetches objects whose rules are
  already the design's. Who is charged for what is node policy, and what
  a node accepts is unchanged.
- **Tier:** `pkg/wire` (credititems.go: `TypeCreditAsk`, `CreditAsk`,
  `DecodeCreditAsk`; hello.go: `credit-items` at version 2), `pkg/p2p`
  (creditask.go; credititems.go: `waiting`; peer.go: dispatch, inbox
  drops; release.go: `takeRival`), `pkg/seriesver` (`BatchOf`,
  `CreditEntry`, `PoolEntry`), `pkg/creditpool` (`CreditEntry`,
  `PoolEntry`), `pkg/poolhist` (`Entry`). Tests:
  `TestC15ItemsOfNextBatchAskAndChargeNothing` (C15.4; it fails when
  waiting items spend), `TestCreditAskIsAnswered`,
  `TestCreditAskEncoding`.

### D279. Credit series round 17 fixes: an ask by hash looks in one pool, and items not taken leave no pool (BLUE-068)

- **Decision:**
  - **An index from hash to pool (RED-176.1).** Each
    `creditpool.Series` keeps `creditAt` (credit entry hash to pool)
    and `poolAt` (pool entry hash to pool). A credit entry is indexed
    when its chain takes it, a pool entry when its pool's histories
    take it. `CreditEntry` and `PoolEntry` look in the one pool the
    index names, so an ask of 64 hashes costs 64 map lookups per
    version, whatever the number of pools. The prototype is Orange's
    (ORANGE-073); this is that design.
  - **The index holds what the pools hold.** `Prune` drops a credit
    entry from the index with its `serialOf` row. When a Prune lets
    any pool entry go, it sweeps `poolAt` for entries no longer held.
    A lookup that finds its pool no longer holds the entry drops it
    too.
  - **No lock held across a scan (RED-176.2).** There is no scan left.
    Each lookup holds the version's lock for one map lookup and one
    pool. `Holder.CreditEntry` and `PoolEntry` still ask each version
    in turn, without the Holder's lock.
  - **Items not taken leave no pool (RED-176.4).** A pool's struct is
    still made on the first item that names it, before that item's
    checks. `dropIfEmpty` now forgets it again when the call took
    nothing and the pool holds no chain, pending entry or pool entry.
    This covers an orphan credit or pool entry waiting on an ask, one
    over budget, an invalid one, a credit entry of another pool, a
    layer on a target not held, and the reads `Selected` and `AtHead`.
    `AddCreditEntry` and `AtHead` also drop the empty chain they made.
    The pool is made again, the same, on the next item that names it.
  - **Not built: charging per hash (RED-176.3).** With the index, an
    ask costs a few microseconds whatever the hashes. Its budget stays
    one request unit, and the wire budget code (ORANGE-073's area) is
    unchanged.
- **Why:** RED-176: one ask of 64 hashes not held cost 193 ms of CPU
  beside 32,000 touched pools, with the version's intake blocked
  meanwhile. At 600 asks a minute, one peer within its budget kept
  about two cores busy. Orphans pushed under C15 are not charged, and
  each touched a pool for good.
- **Consensus:** None. What an ask is answered with, and what a node
  takes, are unchanged. Only the cost of finding it changes, and which
  empty structs a node keeps.
- **Tier:** `pkg/creditpool` (creditpool.go: `creditAt`, `poolAt`,
  `CreditEntry`, `PoolEntry`, `Prune`, `dropIfEmpty`, `Touched`).
  Tests: `TestBlue068AskLookupIsIndexed`,
  `TestBlue068ItemsNotTakenTouchNoPool`,
  `TestBlue068AskLookupDoesNotGrowWithPools`.

### D280. Step 6c: a version forked deeper than an answer is walked back (C16), and the settle time is a node.json setting

- **Decision:**
  - **Walk-back ask (C16.1).** A fourth kind of credit ask, kind 4
    (`AskReleases`), names batch ids. It is answered like kind 1: the
    release of each batch and those before it, back to one on the
    answerer's running chain, oldest first, at most 64. When a rival
    release from a peer comes back `node.ErrRivalWaiting` while an ask to
    that peer is fresh, the node:
    - keeps the release, by the id of the batch it names, at most 4,096
      releases and 16 MiB per peer, dropped 2 minutes after the last walk
      ask (`rivalwalk.go`);
    - asks the same peer for that previous batch by id, unless a kept
      release is that batch or it was asked already;
    - once a release is taken (or is held already), takes the kept
      release that names it, and so on up the version
      (`takeRival` loops over `takeRivalOne`).
  - **No charge while the walk is answered (C16.2).** Each walk ask
    counts as a batch-of ask: its answers spend no entry budget (64 per
    ask) and are not repeats. While a walk ask to the peer is under 30
    seconds old, items waiting on a batch-of ask to that peer are not
    charged. Once the peer leaves a walk ask unanswered for 30 seconds,
    they are charged as before (C15.2).
  - **Bound:** a version deeper than 4,096 batches below the asker is
    not walked further by asks. It still reaches the node by the rival
    releases every peer sends on connect, each after the one it builds
    on. No depth limits what a node accepts.
  - **The settle time is a setting.** `switch_settle_seconds` in
    node.json (1 to 600, default 10; 0 or left out: the default) sets
    the time a running node waits, once its batch versions select
    another chain, before switching to the chain selected then
    (BLUE-067, D277). It is read on start, as the daemon opens the
    node. A library caller that passes no settle time keeps none. It only
    delays: the heavier chain is always run, at most that late.
  - **ORANGE-073:**
    - P1 (requested answers that wait ask for what is older, and waiting
      items are kept under their ask and taken again with the answer)
      and P3 (a pushed entry's hash is worked out only while an ask of
      its kind is open) merged with #564.
    - P2 (index the pools' entries by hash) is BLUE-068 (D279), whose
      `creditpool` index was kept where the two met.
    - P5 is built: the releases answering one ask are held to 1 MiB.
      What is cut is the oldest, which the walk asks for again.
    - P4 (one ask message for many waiting items) is noted for a later
      step, as is the 256-ask cap that stalls a late chain of 250
      entries.
- **Not in this step:** the chase of a Deferred credit item and C13.2
  (unfollowed pools counted through the claim chase, C3); asks for a
  batch's pools (`WantPools`) and for layers; stated weights on items
  (G14.4); catch-up of a whole history (G15.5).
- **Why:** C16, Black's condition for the next wire step: an honest
  peer whose version forks deeper than one answer must not be charged
  for the items of that version.
- **Consensus:** None. The walk only fetches releases whose rules are
  the design's, and the settle time only delays acting on a selection.
- **Tier:** `pkg/wire` (`AskReleases`), `pkg/p2p` (rivalwalk.go;
  creditask.go: kind 4, `answerBytes`, no charge while walking;
  release.go: `takeRival`, `takeRivalOne`), `pkg/nodepolicy`
  (`BoundSwitchSettle`, `SwitchSettleSeconds`), `pkg/node`
  (`settleTime`). Tests: `TestC16DeepRivalIsWalkedBack` (fails without
  the walk), `TestSettleTimeFromNodeJSON`.

### D281. Credit series round 18 fixes: items waiting on an ask are bounded by bytes and expire on a timer (BLUE-069)

- **Decision:**
  - **A byte budget for waiting items (RED-177.1).** `keepWaiting`
    keeps an item only while the peer's waiting items stay within
    `Config.WaitBytes` and every peer's stay within
    `Config.WaitBytesTotal`. An item is counted under each ask it waits
    on. Defaults are 4 MiB per peer and 64 MiB in all. Ceilings are
    64 MiB and 1 GiB, 0 takes the default, and a value below 0 keeps
    none. Past either budget the item is dropped, as before ORANGE-073,
    and its sender sends it again (C8). The count bound
    (`maxWaiting`, 256) stays.
  - **Asks expire on a timer (RED-177.2).** `askLoop` runs every
    `askTTL` (30 s) and drops each peer's asks older than 4 × `askTTL`
    with the items waiting on them, and the releases kept for a walk
    whose last ask is that old (C16). `waitOn` uses the same
    `expireLocked` when its map is full, as before.
  - **Waits go with their ask (RED-177.4).** `unask` now drops the
    items waiting on the ask and gives their bytes back. So `forget`,
    `walkChild` and the expiry all drop them. `takeCreditItem` takes the
    waiting items before it forgets the answered ask. A peer that
    disconnects gives back all of its waiting bytes.
  - **Not built: keeping hashes in place of items (RED-177.3).** With
    the byte budget, small items, the common case, are still kept whole
    and taken in again at once when their answer arrives. A large item
    is dropped and sent again.
  - **For Grey and White:** the two budgets are `p2p.Config` fields at
    their defaults, not node.json settings yet. A setting would use
    these floors and ceilings.
- **Why:** RED-177: 256 waiting items of up to 16 MiB each, kept until
  the ask map filled, let one peer that never answered pin about 4 GiB
  for free under C15. Red's test held 2,048 MiB with 8 MiB items.
- **Consensus:** None. What a node keeps in memory for a peer is node
  policy. An item dropped is sent again, and what is valid or heavier
  is unchanged.
- **Tier:** `pkg/p2p` (creditask.go: `waitBudget`, `expireLocked`,
  `expireAsks`, `askLoop`, `reserveWait`, `dropWaiting`,
  `dropAllWaiting`, `unask`; credititems.go: `takeCreditItem`; host.go:
  `Config.WaitBytes`, `WaitBytesTotal`, `Host.waitTotal`; peer.go).
  Tests: `TestBlue069WaitingItemsAreBoundedByBytes`,
  `TestBlue069WaitingItemsGoWithTheirAsk`.

### D282. Step 6d: requested data is not passed on, a walk stopped by this node's bounds is not charged, and the waiting budgets are settings

- **Decision:**
  - **Requested data is never passed on (G15.2, FW 8).** A credit or
    pool entry this node asked a peer for is taken, but not rewarded and
    not passed on. This reverses the part of D278 that passed requested
    entries on (ORANGE-072 P4): the design says requested data is never
    forwarded. Items that were pushed, kept waiting and taken again
    are passed on as before.
  - **Requested releases too.** A rival release from a peer while a
    batch-of or walk ask to it is fresh, or one kept by a walk, is taken
    as an answer: not a first delivery and not announced. An answer
    can't be told from a push by the release alone. A rival pushed in
    that window is still weighed here, and still reaches other nodes
    through their own peers and through the rivals sent on connect.
  - **A walk stopped by this node's bounds charges nobody (Black's
    Round 18 note 1).** When a walk can't keep a release (`walkMax`,
    `walkBytesMax`) or has no room to ask (`maxAsked`), it is marked
    stopped. Until its kept releases expire, 4 × `askTTL` after its last
    ask, it counts as fresh, so items waiting on a batch-of ask to that
    peer are not charged.
  - **The waiting budgets are node.json settings.** `p2p.wait_mib` (1
    to 64, default 4) and `p2p.wait_total_mib` (1 to 1,024, default 64)
    set BLUE-069's `WaitBytes` and `WaitBytesTotal` (D281). They are
    read on start.
  - **ORANGE-074:**
    - P1 (versions share one batch array along an Extend chain; a
      4,000-deep walk in 0.56 s) and P2 (items pushed during a walk are
      kept under the batch-of ask and taken again) merged with #570.
      #570 and #571 met only in `pkg/p2p/creditask.go`, where Blue's
      byte budget and expiry were kept and Orange's batch-of waits added
      on top.
    - P4 is built: the releases answering an ask are encoded once.
    - P3 (the 1 MiB answer cap never binds on releases this small) is
      noted: the cap is for releases with large witnesses.
    - P5 (versions.json rewritten whole) is noted for a later step.
- **Not in this step:** Black's note 2 (a walked release naming a
  Dropped version stops the walk; C12.1, with stated weights); the
  chase of a Deferred credit item and C13.2; asks for a batch's pools
  and for layers on a target (needs layers kept by target); one ask
  message for many waiting items.
- **Why:** the design's forwarding rules (FW 8), and Black's Round 18
  note, so an honest peer is not charged for what this node chose not to
  keep.
- **Consensus:** None. Forwarding, charging and memory budgets are
  node policy, and what a node accepts is unchanged.
- **Tier:** `pkg/p2p` (credititems.go, release.go: `takeRivalOne`;
  rivalwalk.go: `walkingLocked`, `walkStopped`; creditask.go: answers
  encoded once; policy.go), `pkg/nodepolicy` (`BoundWaitMiB`,
  `BoundWaitTotalMiB`). Tests: `TestRequestedEntryIsNotPassedOn` (fails
  when requested entries are passed on),
  `TestWalkStoppedByOwnBoundIsNotCharged`,
  `TestWaitBudgetsFromNodeJSON`.

### D283. Credit series round 19 fixes: a peer gone keeps nothing waiting (BLUE-070)

- **Decision:**
  - **A peer is marked gone as it disconnects (RED-178.1).** The
    disconnect path calls `leaveLocked` under the peer's lock. It sets
    `gone`, drops every waiting item and gives its bytes back to the
    node's total, and forgets the peer's asks and walk releases.
  - **Nothing is kept or asked for a peer gone.** `keepLocked`,
    `waitOn` and `walkBack` check `gone` under the same lock. So a job
    the work loop was already handling when the peer closed keeps no
    item and opens no ask, and the check cannot interleave with the
    disconnect. `waitOn` returns no spend for it, since the peer is
    gone either way.
  - **Not built:** dropping the waits after the last job in flight
    (RED-178.2), and recomputing `waitTotal` from the live peers in
    `askLoop` (178.3). With the flag, no bytes are counted that nothing
    gives back. A recompute would race with reservations made by other
    peers while it ran.
- **Why:** RED-178: a job finishing after its peer's disconnect counted
  up to 4 MiB that nothing took back. Sixteen timed disconnects filled
  the 64 MiB total, and after that no peer's waiting items were kept
  until a restart.
- **Consensus:** None. This only changes what a node keeps in memory for
  a peer.
- **Tier:** `pkg/p2p` (creditask.go: `leaveLocked`, `keepLocked`,
  `waitOn`; rivalwalk.go: `walkBack`; peer.go: `gone`, the disconnect
  path). Test: `TestBlue070JobsAfterADisconnectKeepNothing`.
  `TestProbeNeverFlagsAMultiChunkSender` now waits for its sender to
  stop before it reads what the sender recorded, which the race
  detector caught once in this round's local run.

### D284. Credit series step 6e: only what was asked for is an answer (C17, ORANGE-075)

- **Decision:**
  - **A release is requested only if it answers an ask (C17.1).** It
    must be one of these:
    - the batch a walk asked for by id (kind 4), or a release a walk
      kept;
    - the batch holding a pool id this node asked for (kind 1), looked
      up in the batch versions once the release is taken;
    - a release the peer marked as an answer (below) and that was
      counted against the answers the asks allow (`answerCredit`).
    Any other rival release from that peer is a push: a first delivery,
    announced to the other peers (FW 4 to 7), even while an ask to the
    peer is fresh (`peer.answersAsk` in `takeRivalOne`).
  - **A push in the window is still not charged (C17.2).** Releases
    inside a fresh batch-of window still spend no entry budget and are
    not repeats (C15.3). Only their forwarding changes.
  - **Answers are marked on the wire (ORANGE-075 P2's mark).** A node
    answers a kind 1 or kind 4 ask with type 19, the answer release: the
    same body as type 14. It sends type 19 only to a peer that lists
    `credit-items` at version 3, which this build lists; a peer at
    version 2 still gets type 14. A type 19 release that `dispatch`
    lets through on `answerCredit` is counted (`answerMarks`), and
    `handleRelease` notes its batch id (`markAnswer`, at most 256 a
    peer, kept up to 2 minutes). A type 19 release past the credit is
    charged and taken as a push. Without the mark, the ancestors in a
    chain answer from a version 2 peer can't be told from pushes. They
    are announced, which costs traffic but delays nothing.
  - **ORANGE-075:**
    - P1 is merged (#576).
    - P2: the mark is built here, for releases. Chain answers for entry
      asks (64 entries back from the one asked for) are noted for a
      later step. Entries asked for are already known by hash, so they
      need no mark. The extra entries would need one, which can be a
      new type the same way.
    - P3 is noted. With C17, a rival a peer pushes is passed on again.
      A rival a node walked back is still not, by FW 8. A host further
      down the line gets it from the releases every peer sends on
      connect, or walks it itself.
- **Why:** C17. Before this step, every rival release from a peer with
  an ask fresh was taken as an answer and kept back. During a busy
  catch-up a node may have asks open with its best peers most of the
  time, so fresh rivals could stall at it. That delays nodes agreeing
  on which versions they weigh. It is not a fork.
- **Consensus:** None. Forwarding and the answer mark are node policy
  and wire. What a node accepts is unchanged.
- **Tier:**
  - `pkg/wire`: `TypeAnswerRelease`, `IsRelease`, `credit-items`
    version 3.
  - `pkg/p2p`:
    - release.go: `answerMsg`, `handleRelease`, `takeRivalOne`;
    - creditask.go: `answersAsk`, `markAnswer`, `takeAnswerCredit`,
      `expireLocked`, `leaveLocked`, answers through `answerMsg`;
    - peer.go: `answerMarks`, `answers`, `dispatch`.
  - Test: `TestC17PushDuringAskIsAnnounced` (C17.3). It fails when
    every release in the window is taken as an answer.

### D285. Credit series round 20 fixes: a rival taken as an answer is passed on when another peer pushes it (BLUE-071)

- **Decision:**
  - **Rivals taken as answers are remembered (RED-179.1).** When
    `takeRivalOne` takes a rival release as requested data (a walk's
    answer, or `answersAsk`), it does not announce it (G15.2, FW 8, as
    in D284). It also notes the batch id, and the peer it came from, in
    `Host.withheld`. The note is kept for 4 × `askTTL` (two minutes),
    up to 4,096 ids, and `askLoop` sweeps it.
  - **Another peer's push announces it.** When a push of a held rival
    reaches the `Known` case, the node announces it to its other peers
    if all of these hold:
    - its batch id is noted;
    - the push comes from a peer other than the one the rival was taken
      from;
    - the push is not itself requested or marked as an answer.

    The note is then dropped, so the rival is announced at most once.
    This covers a peer that marks an unrelated rival as an answer, and
    also the honest case: a rival this node walked back is passed on
    once someone pushes it. The push is not requested data, so FW 8
    holds.
  - **Not built: holding marks to the asked chain (RED-179.2).** Answers
    arrive oldest first, so a mark could only be checked once the
    asked batch is taken, and the node would have to hold the marked
    rivals meanwhile. With the note, a marked rival is withheld only
    until an honest peer pushes it, which is what a peer that never
    forwards already causes.
- **Why:** RED-179: a peer with an ask open could mark any fresh rival
  as a type 19 answer. The node then held it without passing it on, and
  dropped every honest push of it as `Known`, so peers that reach the
  network only through this node never got it.
- **Consensus:** None. Only which releases a node passes on, and when,
  changes. What it takes is unchanged.
- **Tier:** `pkg/p2p` (withheld.go; release.go: `takeRivalOne`; host.go:
  `withheld`; creditask.go: `askLoop`). Tests:
  `TestBlue071RivalTakenAsAnAnswerIsPassedOnWhenPushed`,
  `TestBlue071WithheldRivals`.
  `TestC17PushDuringAskIsAnnounced` now waits until the node lists both of
  its raw peers as verified (`verifiedN`). The `verified` helper
  returns as soon as any peer is verified, and under the full race run
  the second peer was not yet listed for announcements.

### D286. Credit series step 6f: running-chain answers are requested data (FW 8, ORANGE-076)

- **Decision:**
  - **Running-chain answers are not rewarded or passed on (ORANGE-076
    P3, Black's Round 20 note).** A batch-of answer to a node behind on
    its own chain is made of running-chain releases. Before this step,
    they went through the explicit chain's worker, which rewarded a
    first delivery and passed each one on, marked or not. Now:
    - `handleRelease` passes the answer mark into the chain buffer
      (`chainQueue.offer`, `heldCand.asked`).
    - Once `workChain` takes an unmarked release, it checks whether that
      is the batch holding a pool id asked of the sender (`answersAsk`),
      which covers answers from version 2 peers.
    - An asked release is taken with no first delivery, and
      `announceRun` leaves it out.
    - A release in the buffer that goes to the batch versions keeps its
      mark (`takeRival(…, requested)`). This covers the marked release
      parked by `ErrBatchWaiting` that ORANGE-076 left out.
  - **Batch-of asks are looked up by the batch's pools (ORANGE-076
    P2).** Some batches have no more pools than there are batch-of asks
    open to the peer. For those, `answersAsk` takes the batch's pool ids
    from the batch versions (`Holder.PoolIDs`) and looks each one up in
    the asks. Otherwise, or when the pools are not all indexed, it calls
    `BatchOf` for each ask as before.
  - **ORANGE-076:**
    - P1 is merged (#582).
    - P2 and P3 are built here.
  - **Not built:** the same for the releases of an implied series that
    grows. Its worker takes only the highest of a burst, so a mark does
    not carry over cleanly. Those answers are still rewarded and passed
    on.
- **Why:** FW 8 says requested data is not passed on, and the type 19
  mark makes running-chain answers as easy to tell apart as rival ones.
  The lookup by pools keeps the cost of an unmarked release flat as asks
  pile up.
- **Consensus:** None. Rewards and forwarding are node policy. What a
  node accepts is unchanged.
- **Tier:** `pkg/p2p`:
  - releasechain.go: `heldCand.asked`, `offer`, `workChain`,
    `announceRun`;
  - release.go: `handleRelease`, `takeRival`;
  - creditask.go: `answersAsk`, `poolIndex`, `askedOf`.

  Tests:
  - `TestRunningChainAnswerIsNotPassedOn`, which fails when asked
    releases are rewarded and passed on.
  - `TestAnswersAskByPools`.

### D287. Credit series round 21 fixes: a running-chain release taken as an answer is passed on when another peer pushes it (BLUE-072)

- **Decision:**
  - **Running-chain answers are remembered (RED-180.1).** When
    `workChain` takes a release that was held as an answer (marked, or
    the batch holding a pool id asked of its sender), it still does not
    announce it (D286). It now also notes the batch id, and the sender,
    in `Host.withheld`, as `takeRivalOne` does for rivals (D285). The
    note follows D285's window and bound.
  - **A push after it is taken.** In `handleRelease`, a push of a batch
    the node holds still stops at the `Holds` check, but first it
    announces the release once when:
    - the push is not itself marked;
    - its id is noted;
    - it comes from a peer other than the release's sender.

    The id is worked out only while some release is noted, so a
    release held is still dropped with no hashing in the common case
    (D165).
  - **A push while it waits.** The chain buffer drops a copy of a
    release it already holds. When the copy it holds was marked as an
    answer, and another peer pushes the same release unmarked, the held
    copy becomes that peer's push. It is then rewarded and passed on
    when its turn comes, and not sent back to that peer.
  - **Not built: holding marks to the asked chain (RED-180.2).** The
    reasons are D285's. A marked release is withheld only until an
    honest peer pushes it.
- **Why:** RED-180: a peer with an ask open could mark the series' next
  batch as a type 19 answer. The node took it and never passed it on,
  and dropped every honest push of it as held, so the next batch did
  not spread through this node.
- **Consensus:** None. Only which releases a node passes on, and when,
  changes.
- **Tier:** `pkg/p2p` (releasechain.go: `chainQueue.offer`,
  `workChain`; release.go: `handleRelease`; withheld.go: `any`). Test:
  `TestBlue072RunningChainAnswerIsPassedOnWhenPushed`.

### D288. Credit series step 6g: an entry ask is answered with the chain before it (ORANGE-075 P2, ORANGE-077)

- **Decision:**
  - **Chain answers.** A node answers an ask for credit entries (kind
    2) or pool entries (kind 3) from a peer that lists `credit-items` at
    version 4 (this build) with each entry and those before it, oldest
    first (`entryChains`):
    - for a credit entry, the earlier entries of its credit;
    - for a pool entry, the earlier pool entries, each after the credit
      entries it names.
    One answer holds at most 64 messages and 1 MiB, and keeps the
    newest. Each message names the hash asked for as its `RequestID`.
    A peer at an earlier version gets the single entry, as before.
  - **Not paced.** Requested data spends none of the asker's budget, so
    the answer goes as fast as the peer's send queue takes it
    (`sendRoomy`, never past half the queue), not at the 10 a second
    `sendPaced` keeps for pushes.
  - **The asker takes the extras as requested (FW 8).** An entry that
    names an open ask of this node's as its `RequestID` is taken as
    requested: not rewarded, not passed on, never charged
    (`chainAnswer`). At most 64 are taken this way for one ask; past
    that, or with no such ask, the entry is a push.
  - **One ask per chain.** An extra can wait on an earlier entry of the
    same answer, because the oldest one waits on what is older still.
    Such an extra notes the ask, so it is kept and taken in again, but
    does not send it (`chainSeen`, kept up to 2 minutes). An entry is noted there only once it is kept waiting itself, so a dropped one is still asked for. Only the
    oldest entry's ask goes out. Without this, each waiting extra asked
    for its own chain, the answers overflowed the inbox, and a chain
    longer than one answer never arrived.
  - **ORANGE-077:**
    - P1 is merged (#588): the lookup by pools is used only while
      4 × pools ≤ 3 × asks.
    - P2 is noted. If it is built, check `withheld` with a read that
      doesn't forget the note, or keep `answersAsk` first (Black,
      Round 21).
  - **ORANGE-075 P2** is now built in full.
- **Why:** ORANGE-075. Since D282, every hop asks for a chain itself, one
  round trip a step. This step measured the late line at a 50 ms round
  trip:
  - 60 entries reached the third late host in 0.40 s, against 19.4 s;
  - 120 entries reached it in 0.71 s, against about 25 s on main;
  - 200 entries reached it in 1.17 s.
- **Consensus:** None. What a node sends in answer, and how it counts
  it, is node policy and wire. What a node accepts is unchanged.
- **Tier:**
  - `pkg/wire`: `credit-items` version 4.
  - `pkg/p2p`:
    - creditask.go: `entryChains`, `chainAnswer`, `sawChainEntry`,
      `waitOn`, `unask`, `expireLocked`, `leaveLocked`;
    - credititems.go: `takeCreditItem`;
    - releasechain.go: `sendRoomy`;
    - peer.go: `extras`, `chainSeen`.

  Test: `TestEntryChainAnswersCrossHopsFast`, a line of 2 late hosts
  20 ms apart and 120 entries. It fails without chain answers: 5.3 s,
  against 0.2 s with them.

### D290. Credit series step 6h: requested entries spread once pushed, and a long catch-up never stalls at the wait bounds (C18)

- **Decision:**
  - **C18.1, the second option Black gave.** An entry taken as requested
    data (an answer, or an extra naming an open ask) is still not passed
    on (FW 8). Its hash is noted with its sender (`Host.withheldItems`,
    the `withheldSet` of D285, expired on the ask timer). When another
    peer pushes the same entry unasked and it is already held, it is
    passed on once. The hash is worked out only while something is
    noted. The extras are not held to the asked chain, so an unrelated
    entry tagged with an open ask is taken, and spreads once someone
    else pushes it.
  - **C18.2, push out what is above.** Each item of a chain answer kept
    waiting is counted under the entry its answer was asked for (its
    RequestID, `wins`, oldest first in `winOrder`). When an answered
    entry finds the wait bounds full (`WaitBytes`, `WaitBytesTotal` or
    `maxWaiting`), the oldest chain answer kept from that peer is
    pushed out: its items and their bytes go back, its entries leave
    `chainSeen`, and its ask goes on a stack (`redo`). This repeats
    until the entry fits. A walk goes down the chain, so what is pushed
    out is always above what the node still lacks. If the entry's own
    answer alone does not fit, the part that fits is kept and that ask
    goes on the stack too. An entry of a chain answer that is not kept
    is still noted in `chainSeen`, so the entries after it do not each
    ask again.
  - **Resume, lowest first.** Once no chain answer from the peer is
    kept, the top of the stack (the lowest answer pushed out) is asked
    again (`resumeChains`). This happens when the entry an ask named is
    taken, and on a 1 s timer once no answer has come for 2 s. The
    re-asked entries find what they build on held and are taken
    straight away, using no wait bytes. An item waiting on an ask that
    is on the stack sends that ask at once.
  - **Uncharged.** While the stack is non-empty, or the bounds pushed
    an answer out within 4×askTTL, waiting on an old ask charges
    nothing (as C16.2 does for walks of releases). Re-asks are
    requested data, and their extras are counted afresh.
  - **Bounds.** The stack holds at most `maxWaiting` asks (one hash
    each, standing for up to 64 entries). Past that the highest is
    forgotten, and that part of the chain is asked for again when the
    peer next pushes what builds on it. The walk below goes on, whatever
    the depth. No depth limit is added.
  - **ORANGE-078:** P1 merged with #594. P2 (stop an answer at what the
    asker holds) is noted, not built: re-asks in C18.2 bring back
    entries already held, which costs bytes, not progress. P3 is met
    another way: the walk is resumed by asking again from above, with
    no forward ask and no wire change.
- **Why:** Black's C18 (Round 22 Part D). A requested entry that never
  spread could be kept from the network by a peer tagging it as an
  answer. A host far behind fetched the chain to the bottom, kept only
  what fit, then stalled (ORANGE-078 P3). With 64 KiB of wait bytes a
  chain of 300 was never taken; now it is, in about 20 ms on one host,
  and at 8 KiB too, where not even one answer fits.
- **Consensus:** None. Only what a node keeps, asks again, passes on
  and charges change. What a node accepts is unchanged.
- **Tier:** `pkg/p2p` (creditask.go: `keepWaiting`, `keepLocked`,
  `roomLocked`, `evictLocked`, `redoLocked`, `resumeChains`,
  `resumeAll`, `stalledLocked`, `waitOn`, `dropWaiting`, `askLoop`,
  `sawChainEntry`; credititems.go: `takeCreditItem`, `known`; host.go:
  `withheldItems`; peer.go: `wins`, `winOrder`, `redo`, `chainSeen`).
  Tests: `TestC18LongChainPastTheWaitBoundsIsTaken`,
  `TestC18UnrelatedExtrasPassOnOncePushed`.

### D289. Credit series round 22 fixes: answers waiting for a slow reader are bounded, and a chain answer must follow the chain (BLUE-073)

- **Decision:**
  - **One waiting queue per peer (RED-181, suggestion 1).** What does
    not fit below half a peer's send queue, from `sendRoomy` (answers)
    or `sendPaced` (releases), now waits in that peer's one queue
    (`sendlater.go`). The queue is bounded at 4 MiB of message bodies
    (`laterBytes`); one message always fits when it is empty. What does
    not fit is dropped, and the asker asks again, as C8 expects. One
    goroutine a peer drains it in order, at `releasePace` for releases
    and as room allows for answers, and ends when the queue is empty or
    the connection closes, which drops what waits.
  - **Order.** While anything waits, a new answer or run of releases
    waits behind it, even if the send queue has room, so a peer still
    gets each answer whole and in the order asked.
  - **A chain answer must follow the chain (RED-181, also noted).** An
    entry naming an open ask as its `RequestID` is taken as requested
    data only while each entry of the asked kind names the one taken
    before it as `Previous`. The first entry of an answer is free. A
    pool ask's credit entries are still taken, and a pool entry off the
    chain, or an entry of the wrong kind, is a push and charged as one.
    The bound of `askReleases` an ask stays.
  - **Not built:** refusing new answers while one waits (suggestion 2),
    since the byte bound already caps the memory, and closing a peer
    that reads slowly (suggestion 3), which would judge a peer on its
    link.
  - **Left open:** the first entry of an ask may still be any entry naming the
    ask, and a pool ask's credit entries are bounded only by
    `askReleases`. Both stay within the ask's bounds.
- **Why:** RED-181: each answer that did not fit started a goroutine
  holding the rest, with no bound a peer. A peer reading one frame every
  20 s pinned about 600 goroutines and 600 MiB a minute. Also, any
  entry naming an open ask went uncharged, so repeats could be sent that
  way past the entry budget.
- **Consensus:** None. Only what a node sends, when, and how it charges
  what it receives change. What a node accepts is unchanged.
- **Tier:** `pkg/p2p` (sendlater.go: `sendLater`, `drainLater`,
  `waitingLater`, `dropLater`; releasechain.go: `sendRoomy`,
  `sendPaced`; creditask.go: `chainAnswer`, `unask`, `leaveLocked`;
  credititems.go: `takeCreditItem`; peer.go: `later`, `extraLast`).
  Tests: `TestBlue073AnswersToASlowReaderAreBounded`,
  `TestBlue073ChainAnswerFollowsTheChain`.

### D292. Credit series step 6i: a missing entry is asked of one peer at a time (ORANGE-079 P2)

- **Decision:**
  - **One peer at a time.** When an item from a peer waits on a credit
    or pool entry, and the same entry ask is live with another peer,
    the ask is noted for the first peer but not sent (`deferred`). An
    ask is live while it was sent within `askHandoff` (4 s), or within
    askTTL while that peer answered something within `askHandoff`
    (`Host.entryAsks`, `peer.answeredAt`). An item waiting on a
    deferred ask is never charged.
  - **Taken once, for everyone.** When the entry is taken, from any
    peer, the items every other peer kept waiting on it are taken in
    again and their asks forgotten (`takeOthersWaiting`). So a node
    behind on a chain that several peers hold walks it with one of them
    and fetches it once.
  - **Handing on.** On the ask timer (each second), a deferred ask that
    is no longer live elsewhere is sent: the other peer left (its asks
    are dropped from `entryAsks` on leave), went quiet for
    `askHandoff`, or has held the ask for askTTL without answering it.
    A peer that never answers an ask holds it back from the others for
    at most askTTL; one that goes quiet, for `askHandoff`.
  - **ORANGE-079:** P1 merged with #600. P2 is this step.
- **Why:** ORANGE-079 P2: every upstream peer walked the chain. With
  three hosts holding a chain of 1,000, the late host fetched 2.35 to
  2.66 MB, against 0.80 MB from one, and 4.3 to 4.7 MB at 64 KiB of
  wait bytes. Now it fetches 0.80 MB (1.44 MB at 64 KiB, 2.08 MB at 8
  KiB, the same as from one peer), in the same 1.7 s (25 ms each way).
- **Consensus:** None. Only which peer a node asks, and when, changes.
  What a node accepts is unchanged. No depth limit: the walk goes on
  with whichever peer holds the ask.
- **Tier:** `pkg/p2p` (askone.go: `noteEntryAsk`, `dropEntryAsk`,
  `coveredBy`, `deferLocked`, `sendDeferred`, `othersWaiting`,
  `takeOthersWaiting`; creditask.go: `waitOn`, `resumeChains`,
  `resumeAll`, `unask`, `leaveLocked`; credititems.go: `takeCreditItem`;
  host.go: `askMu`, `entryAsks`; peer.go: `deferred`, `answeredAt`).
  Tests: `TestStep6iAnEntryIsAskedOfOnePeerAtATime`,
  `TestALateHostWithThreePeersFetchesTheChainOnce`.

### D291. Credit series round 23 fixes: a stalled walk exempts only its own asks, and an answer that leads nowhere is asked again at most four times (BLUE-074)

- **Decision:**
  - **Only the walk's asks go free (RED-182, suggestion 2).** While a
    walk of entries is held up by this node's wait bounds (C18.2), an
    item waiting on an old ask is not charged only when that ask is
    part of the walk: an ask on the redo stack, an ask whose chain
    answer is kept waiting (`wins`), or an ask for an entry of a chain
    answer kept waiting (`chainSeen`). An item on any other ask the
    peer left unanswered past askTTL is charged, as C15.2 says. The
    same holds for an item dropped unasked at `maxAsked`: it is charged
    when a stale ask outside the walk is open. So however a peer brings
    a stall about, it cannot use it to send items on unrelated asks for
    free.
  - **Re-asks are bounded (RED-182, suggestion 4).** One ask goes on the
    redo stack at most `redoTries` (4) times with nothing of its answer
    taken in between. After that its answer is dropped as before C18.2
    (C8), and the stall is not renewed. Taking any entry of an answer
    to it (the entry asked for, or an extra naming it) starts the count
    again. In an honest walk each re-ask takes part of its answer,
    because what was pushed out is above what is held. So this is no
    depth limit: the count only stops an answer that never fits or
    never leads anywhere. The counts are bounded like `redo`
    (`redoMax`), expire after 4×askTTL and are cleared on leave.
  - **Not built:** pushing out the peer's own pushed items before an
    answer (suggestion 1). That would drop the entry a walk is fetching
    for, such as the pushed newest entry of the chain, and with the two
    changes above a stall a peer brings about itself gains it nothing
    beyond its own walk. Also not built: refusing an answer that is
    itself an orphan (suggestion 3). The lowest entry of an honest chain
    answer deeper than one answer is an orphan too.
  - **Left open:** items on the walk's own asks still go free while the
    walk is held up, and a peer can run a walk. These asks are bounded
    (`redoMax`, `maxAsked`, the `chainSeen` bound), and each re-ask that
    leads nowhere is now bounded too.
- **Why:** RED-182: a peer filled its own wait bytes with pushed
  orphans, then answered an ask with an orphan. The answer found no
  room, so the node marked the walk as held up, and every kind 2 and 3
  item went uncharged. The node re-asked the same entry every 2 s, and
  the peer kept the state going for as long as it liked, undoing C15.2.
- **C18.2:** Kept. `TestC18LongChainPastTheWaitBoundsIsTaken` (300
  entries at 64 KiB and 8 KiB of wait bytes) still takes the chain with
  no flags. It passes even with `redoTries` at 1.
- **Consensus:** None. Only what a node charges and asks again change.
  What a node accepts is unchanged.
- **Tier:** `pkg/p2p` (creditask.go: `waitOn`, `walkAskLocked`,
  `redoKindLocked`, `redoTries`, `tookAnswer`, `expireLocked`,
  `leaveLocked`; credititems.go: `takeCreditItem`; peer.go:
  `redoTries`). Test: `TestBlue074APeerCannotStallItselfOutOfTheBudget`.
- **Amended at merge (Round 24 Part A, Black R23 block):** the re-ask
  cap is dropped (`redoTries`, `redoTry`, `tookAnswer` removed). With
  ORANGE-079's resume window (#600), a late host whose wait bytes are
  smaller than one chain answer puts the same ask on redo more than 4
  times with nothing of it taken before its lowest part arrives, so a
  chain of 1,000 at 8, 16 or 32 KiB was never taken: a depth limit
  (C18.2). The walk-only exemption stays, and RED-182 stays closed
  without the cap: an item on a stale ask outside the walk is charged
  however often the walk's asks are made again. Test:
  `TestALateHostWithLessRoomThanAnAnswerTakesAChainOf1000` (1,000 at 8
  KiB behind a 25 ms link, about 2 s); the Blue-074 test now checks that
  an answer pushed out is asked again any number of times.

### D293. Credit series round 24 fixes: an entry ask is held only while its peer walks the chain below it, and the peer walking the chain is asked on (BLUE-075)

- **Decision:**
  - **Held by walking it (RED-183, suggestion 1).** An entry ask to one
    peer holds the same ask back from other peers for `askHandoff`
    (4 s) from when it was sent. After that, it holds them back only
    while that peer walks the chain below it, and never past askTTL.
    The peer must have sent the entry asked for (`entryAsk.got`, set by
    `gotEntry` when `takeCreditItem` takes or keeps the entry as the
    answer to that peer's own ask). The ask that entry, or its answer,
    made of the same peer for what is older (`entryAsk.below`, set by
    `linkBelow`) must also be live in the same way, down to an ask sent
    within `askHandoff`. An answer to any other ask, or an extra naming
    the ask, counts for nothing on its own. `peer.answeredAt` is
    removed.
  - So a peer asked first that never sends the entry holds it back for
    at most `askHandoff`. One that sends it and then stops answering
    below holds it back for at most `askHandoff` after its last ask
    down the walk. One that walks on keeps it, so the chain is still
    fetched once (D292).
  - **The peer walking the chain walks it on (RED-183, suggestion 3).**
    When an entry that is part of a peer's answer to an ask waits on an
    older entry, that peer is asked for it, even if another peer was
    asked first (`waitAsk` with the answer's ask). The answering peer
    then holds the ask, linked below the ask it answered. A push still
    defers to a live ask, as in D292. So a peer that pushes ahead of
    each step cannot hold the next step back.
  - **Not built:** suggestion 2 as a separate step. `sendDeferred`
    already sends the deferred asks once the ask is no longer live, and
    the first ask stays open.
  - **Cost:** when a peer pushed ahead of the walk, an entry may be
    asked of two peers, which costs one more answer. Before, it cost up
    to 30 s a step.
  - **ORANGE-080 (#606)** prototypes a hedge in the same `coveredBy`.
    Merged on top of this, the `askHandoff` in the walk check becomes
    `h.hedge()`, its slow-peer check stays in front, and `answered`
    sits beside `got`. Orange's tests pass on that merge.
- **Why:** RED-183: since D292, any requested entry from a peer kept
  all its asks held for askTTL. A peer asked first for an entry could
  answer other asks every few seconds and never send that entry. Honest
  peers were then asked after 30 s instead of 4 s, step after step down
  a walk. Holding on "sent the entry" alone, until askTTL, was not
  enough: a peer that sent the entry and then froze held the walk for
  30 s, as a trial merge with ORANGE-080's frozen-peer test showed.
- **C18.2:** Kept. No depth limit and no cap on asking again. The walk
  goes on with whichever peer walks it.
- **Consensus:** None. Only which peer a node asks, and when, change.
- **Tier:** `pkg/p2p` (askone.go: `entryAsk.got`, `entryAsk.below`,
  `gotEntry`, `linkBelow`, `coveredBy`; creditask.go: `waitOn`,
  `waitAsk`; credititems.go: `takeCreditItem`, `waiting`; peer.go:
  `answeredAt` removed). Tests: `TestBlue075AnAskIsHeldOnlyByAnsweringIt`,
  `TestBlue075AnEntrySentKeepsItsAsk`, and
  `TestStep6iAnEntryIsAskedOfOnePeerAtATime` moved to the new rule.
- **Merged with ORANGE-080 P1 (Round 25 Part A, as Black R24
  described):** `entryAsk` carries `answered` (ORANGE-080), `got` and
  `below`. `coveredBy` holds `askMu` throughout: it first hands the walk
  on when the peer's running answer time passes the hedge, then follows
  the walk below with the hedge in place of askHandoff. Every requested
  entry is sampled for the hedge; `got` is noted only for the entry
  asked for. `answeredAt` is gone. Three tests are retimed to the hedge:
  the internal ones set the hedge to its ceiling, and
  `TestBlue075AnEntrySentKeepsItsAsk` answers every 150 ms, steady, so
  the walk outlasts a hedge of 600 ms.

### D294. Credit series step 6j: a held-back entry ask goes as soon as its hedge passes, and a walk still streaming is not handed on (ORANGE-080 P2)

- **Decision:**
  - **Hand-on timer.** Asks held back for another peer (D292) are now
    looked at every `handOnEvery` (125 ms, half the least hedge), not
    on the 1 s ask timer. So each goes out within 125 ms of its hedge
    passing (ORANGE-080). `Host.deferredN` counts the asks held back
    across peers. While it is 0 the timer looks at no peer.
  - **A walk still streaming keeps its ask.** `linkBelow` (D293) now
    links an ask only to an ask actually sent to the same peer. Before,
    each later entry of a chain answer, which notes without sending its
    ask for the entry before it in the same answer (D288), replaced the
    link to the ask that answer really made below it. The walk below
    then ended at an ask nothing tracked, so a healthy walk was handed
    on whenever an answer took longer than the hedge to stream. The 1 s
    timer mostly hid it; at 125 ms it fetched the chain up to 1.8 times.
  - **Not built:** keeping an ask live while parts of its answer arrive.
    With the link fixed it changed nothing measured, and D293 holds
    that parts of an answer, without the entry asked for, do not hold
    an ask (RED-183).
- **Why:** ORANGE-080 P2. With three peers holding a chain of 1,000
  behind 25 ms links, measured with `TestOrange080Failover` after the
  Round 25 merge:

  | Walking peer | Before | Now |
  | --- | --- | --- |
  | left alone | 1.71 s, 0.92 MB | 1.70 s, 0.80 MB |
  | slowed to 250 ms | 2.93 s, 1.14 MB | 2.56 s, 1.18 MB |
  | frozen | 2.94 s, 1.47 MB | 2.32 s, 0.85 MB |
  | cut | 1.98 s, 1.28 MB | 1.98 s, 0.85 MB |

  One peer alone fetches 0.80 MB.
- **Consensus:** None. Only when a node asks, and which peer, change.
  What a node accepts is unchanged. No depth limit.
- **Tier:** `pkg/p2p` (askone.go: `linkBelow`, `deferLocked`,
  `sendDeferred`, `handOnEvery`, `handOnDue`; creditask.go: `askLoop`,
  `resumeAll`, `unask`, `leaveLocked`; host.go: `deferredN`). Tests:
  `TestStep6jAHeldAskGoesOnceItsHedgePasses`,
  `TestAStreamingWalkIsNotHandedOn`. `TestBlue075AnEntrySentKeepsItsAsk`
  is retimed again: r starts answering at once, every 100 ms, so its
  first answer comes within the least hedge (250 ms); the 1 s timer had
  hidden that it came after it.

### D295. Credit series round 25 fixes: one tick of the hand-on timer walks each chain once (BLUE-076)

- **Decision:**
  - **One walk per chain per tick (RED-184, suggestion 1).** The
    hand-on timer (`handOnDue`, every 125 ms while any ask is held
    back) shares one `walkMemo` across every peer it looks at in a
    tick. `walkFreshLocked` follows the links below an ask (D293) as
    before, but it notes each ask on the way with the latest send time
    at or below it. A later walk in the same tick stops at the first
    ask already noted and reads its time. So a tick follows about one
    link per ask held, however many asks are held back on the chain.
    Each note keeps its own ask's send time, so an ask sent anew during
    the tick is walked again. A change further down shows from the next
    tick, 125 ms on, which can only delay a hand-on by one tick or send
    one ask a tick early.
  - **What is decided is unchanged.** An ask is covered exactly as
    D293 and D294 say: within the hedge of its own send, or while the
    walk below it with the same peer has an ask within the hedge.
    `coveredBy` and `sendDeferred`, used outside the timer, walk with
    no memo as before. Each of those calls is made by one message from
    a peer and costs at most one walk.
  - **Not built:** a heap of held-back asks by when their cover can
    lapse (suggestion 2), since with the memo a tick costs about one
    lookup per held-back ask; a cap on held-back asks per peer
    (suggestion 3), since the cost no longer grows with depth times
    asks, and `maxAsked` already bounds them; and releasing `askMu`
    across the walk (suggestion 4), since a tick now holds it for about
    one step per ask.
  - **ORANGE-081 (#612)** prototypes a memo kept until `entryAsks`
    next changes. The memo here is per tick instead, because any ask
    anywhere would clear a shared memo mid-tick and send a busy tick
    back towards asks × depth. Its stall cover (C18.2) is separate and
    fits after the walk check. Orange has been told.
- **Why:** RED-184: each tick walked the same links again for every
  held-back ask, under the node-wide `askMu`. One peer kept a 250-deep
  walk live, and others held back asks on its entries. That cost
  27.8 ms a tick (22% of a core) with 24 peers, and 150 ms (over a
  core) with 100.
- **C18.2:** Kept. No depth limit and no cap on asking again. The walk
  is followed to its end as before, only once per tick.
- **Consensus:** None. Only how the node works out what it already
  decided changes.
- **Tier:** `pkg/p2p` (askone.go: `walkMemo`, `coveredMemo`,
  `walkFreshLocked`, `sendDeferredMemo`, `handOn`; host.go:
  `walkSteps`). Test: `TestBlue076TheHandOnTimerWalksEachChainOnce`.
- **Merged in round 26 (with ORANGE-081):** as Black's round 25 review
  described. `coveredMemo` checks the ask's own send within the hedge,
  then the walk below it within the hedge (this decision's per-tick
  memo), then ORANGE-081 P2: an ask whose entry its peer sent stays
  live for `askHandoff` from when this node's own wait bounds last held
  that peer's walk up or let it go on (`peer.stallAt`, C18.2). Handed
  on, the next peer's walk meets the same bounds and the chain is
  fetched again: with 3 peers and a chain of 1,000 that was 5-6 MB at
  8 KiB and 3.3 MB at 64 KiB, and is 2.08 MB and 1.44 MB merged.
  ORANGE-081's `askGen`, `walkGen` and `walkMemo` are dropped for this
  memo; `walkSteps` stays. ORANGE-081 P4: under `-race` only,
  `TestALateHostLeavesASlowPeerForAQuickerOne` allows 2 MB (1.62-1.85
  MB seen there); without it the bound stays 1.6 MB.

### D296. Credit series step 6k: an entry over its sender's roll budget is kept for the chase and taken in again uncharged (C6)

- **Decision:**
  - **Kept, not dropped.** A credit or pool entry that comes back
    `Deferred` (its roll cost over the sender's revert budget) was
    dropped until now, so the sender had to send it again within its
    budget. It is now kept in `Host.chaseItems`, keyed by its hash, and
    never charged, never an offence, and never marked bad (C6.1, C6.4).
  - **Taken in again uncharged.** Every 100 ms the chase hands a tenth
    of `p2p.chase_items_per_second` kept entries, oldest first, to the
    work loop as jobs from their senders marked free. A free job is
    taken exactly as a push (`takeCreditItemFree`), with no `Spend`, so
    its roll is not charged (C6.2). Taken, it is rewarded and passed on,
    or, if it answered an ask still open, not (FW 8). Items that waited
    on it are taken in again, as for any entry taken. Through the work
    loop it is checked in order with the sender's other messages.
  - **Its work is checked before it is charged.** `creditchain` now
    checks a credit entry's own form and work (`CheckFormHashed`)
    before charging a roll cost, as `creditpool` already did for pool
    entries. So a `Deferred` entry has passed both, and the chase need
    not check it again. A weak or malformed credit entry is refused
    before it is charged, not charged for.
  - **Bounds, as settings.** `p2p.chase_items_mib` (1 to 256, default
    16) bounds the bytes kept for all peers, and one peer keeps at most
    a quarter. A peer over its share pushes out its own oldest entry. A
    full chase pushes out the oldest entry of the peer keeping the most.
    `p2p.chase_items_per_second` (1 to 100,000, default 1,024) sets the
    pace. An entry pushed out, or kept for a peer that has gone, is
    taken when sent again: this only delays (C6.4).
  - **C6.3** holds as before: one spend larger than the whole budget
    passes in an empty window (`tracking.Tracker.Spend`).
- **Why:** C6 says a roll cost may delay a pool entry, never refuse or
  drop it, and that entries the chase fetches after their work is
  checked are not charged. With a revert budget of 1, a node took the
  first entry with a roll cost in each window and dropped the rest, so a
  heavier rival from the pool root came in one entry a window, and only
  if its sender sent each one again.
- **C6.6 tests:** `TestStep6kAnEntryOverItsRollBudgetIsTakenByTheChase`
  (a branch and a rival claim, each pushed once, all held) and
  `TestStep6kAHeavierRivalFromThePoolRootIsSelectedThroughTheChase` (a
  heavier pool history from the pool root is selected). Both fail with
  the chase turned off. `TestStep6kTheChaseKeepsEntriesWithinItsBounds`
  checks the bounds.
- **Consensus:** None. Charging and the pace are node policy. What a
  node accepts, and which history it selects, are unchanged; a heavier
  history is only reached sooner.
- **Not in this step:** C13.2 (unfollowed pools counted through the
  claim chase, C3), C12.1, asks for a batch's pools and for layers (C11
  paging), and stated weights (G14.4).
- **Tier:** `pkg/p2p` (itemchase.go: `itemChase`, `keepForChase`,
  `chaseItemsLoop`, `chaseItemsDue`; credititems.go:
  `takeCreditItemFree`, `deferred`; inbox.go: `job.free`,
  `handleSafe`; host.go: `chaseItems`, `ChaseItemBytes`,
  `ChaseItemRate`; policy.go), `pkg/creditchain` (`AddPaying`),
  `pkg/nodepolicy` (`BoundChaseItemsMiB`, `BoundChaseItemsRate`).

### D297. Credit series round 26 fixes: the chase pays its rolls from a node-wide budget of steps a second (BLUE-077)

- **Decision:**
  - **The chase is paced in roll steps, not only entries (RED-185,
    suggestion 1).** An entry kept for the chase (D296) is still taken
    in again uncharged to its sender (C6.2). But its roll, the selected
    entries reverted and applied to reach its parent, is now paid from
    one node-wide budget of roll steps a second, for all peers together:
    `p2p.chase_steps_per_second` (default 200,000, 1 to 10,000,000).
    `takeCreditItemFree` passes a `creditpool.Sender` whose `Spend`
    draws from that budget (`chaseSteps.spend`). An entry whose roll is
    over what is left this second comes back `Deferred`, as it did
    under its sender's budget, and is kept for the chase again, so it
    is taken later, never dropped.
  - **No depth limit.** A roll larger than the whole budget passes in a
    second with nothing else spent, as `tracking.Tracker.Spend` lets one
    pass for a peer. So any branch gets through however deep, and a
    small setting only slows the chase.
  - **Cost of a refused re-take.** `AddPaying` checks form and work
    (`CheckFormHashed`) before it asks to pay, so a refused re-take
    costs that check and no roll. Re-takes are still at most
    `p2p.chase_items_per_second`.
  - **Not built:** round robin by sender (suggestion 2), since that is
    the chase's queue, which ORANGE-082 (#618) reworks and Grey decides
    on, and this fix keeps out of `itemchase.go`; ordering by roll cost
    (suggestion 3), since a roll's cost is known only at the chain and
    the budget already makes alternations wait; and an inbox priority
    for free jobs (suggestion 4), since with the step budget the chase's
    share of the work loop is bounded.
- **Why:** RED-185: free re-takes were paced at 1,024 entries a second
  whatever their roll cost. A peer alternating new entries on two
  5,000-long branches of its own credit made each roll about 10,000
  steps (2.18 ms), over twice the single work loop's time each second.
  Its own revert budget allowed about 20 such rolls a minute; the chase
  allowed about 61,000. At the default 200,000 steps a second, that peer
  gets about 20 rolls a second, about 44 ms of work.
- **C6:** Kept. A roll cost delays an entry and never drops it, and the
  sender is not charged for entries whose work is checked.
- **Consensus:** None. What a node accepts and which history it selects
  are unchanged; only how fast the chase takes entries in changes.
- **Tier:** `pkg/p2p` (chasesteps.go: `chaseSteps`, `chaseStepRate`;
  credititems.go: `takeCreditItemFree`; host.go: `ChaseStepRate`,
  `chaseSteps`; policy.go), `pkg/nodepolicy` (`BoundChaseStepsRate`,
  `P2P.ChaseStepsRate`). Tests: `TestBlue077TheChasePaysItsRollsFromOneBudget`,
  `TestBlue077TheChaseIsPacedByItsRollWork`.
- **Merged in round 27 (with ORANGE-082 and Black's C19):**
  - **ORANGE-082 P1 and P2** are merged as written: the chase takes
    kept entries as they come, at its pace (a token bucket with a tenth
    of a second's burst, woken when one is kept), from seq-tagged queues
    that cost the same however many are kept. A rival of 1,000 pool
    entries came in in 99.8 s at one entry a tick; it takes 0.90 s.
  - **Kept again, not woken.** A free re-take that comes back Deferred
    (over this budget) is kept again without waking the chase, which
    would only try it again before the steps refill.
  - **C19: a roll refused for being over what is left has the next
    second.** `spend` let a roll larger than the whole budget pass only
    as the first spend of a second, and refused re-takes went to the
    back, so a stream of small re-takes could fill each second first and
    starve a deep roll for good (Black's simulation: a roll of 300,000
    steps never taken in 10 minutes). Now the re-take refused for being
    over what was left is noted (`spendFor`) and held (`holdFor`), out of
    the queue. The chase hands it to the work loop once its second
    comes (`due`, `chaseHeldDue`), and no other re-take spends until it
    has been tried. The hold goes when it is taken, when its try ends
    other than over the budget, when its peer has gone, or a second
    after it was handed and not tried. Test:
    `TestC19ASmallReTakeStreamDoesNotStarveADeepRoll` (taken within
    seconds; never in 10 minutes without the hold) and
    `TestC19AHoldNotTriedIsLetGo`.

### D298. Credit series round 27 fixes: the chase's senders take turns, and the next turn after a held roll is the next sender's (BLUE-078)

- **Decision:**
  - **Turns by sender (RED-186, suggestion 1).** The chase no longer
    hands kept entries on oldest first across all senders. It takes the
    oldest of each sender keeping any, in turn, in the order the senders
    began keeping (`itemChase.ring`), going on from where the last take
    stopped. A sender keeping nothing joins the turns last. So a sender
    keeping its quarter full has no more of the tries than one keeping a
    single entry. ORANGE-082's single `order` and its stale count go;
    each sender's queue is kept as before, so keeping, pushing out and
    taking still cost the same however many are kept.
  - **The hold rotates (C19).** Once a roll held for a second of its own
    is taken, the next turn is the next sender's (`itemChase.after`,
    through `chaseTried`). A sender whose rolls each fill a whole second
    would otherwise be tried first after its own held roll, be refused,
    and win the next hold too, every second. Now the next refusal, and
    so the next hold, is another sender's. A sender alone in the chase
    still gets every hold, so a roll of any size still gets an empty
    second (no depth limit).
  - **Unchanged:** what is kept and pushed out, and its bounds; the
    step budget (D297) and its bound on work; a refused re-take is kept
    again at the back of its own sender's queue, which now delays only
    that sender's own entries.
  - **Not built:** sharing each second's steps between senders
    (suggestion 2), since with turns and the rotating hold another
    sender's entry is tried within a turn and wins the next hold, and a
    per-sender share would either raise the node-wide bound by the
    number of senders or stop a roll over a share from passing; and a
    refused re-take keeping its place (suggestion 3), since with turns
    its place matters only among its own sender's entries.
- **Why:** RED-186: one sender keeping its quarter full of re-takes
  whose rolls cost a share of the step budget, adding one for each
  taken, held an honest entry kept once for 7.7 s at a thousandth of the
  budget, 73 s at a hundredth, 23 minutes at a tenth, and over an hour at
  a half. With this, the same simulation takes the honest entry within
  1.1 s at every share, and with rolls of twice the budget.
- **Sybils:** turns are by peer, so a sender with many peers gets as
  many turns. Peers are bounded by the node's connection limits, and
  each still pays its own form and work for every entry kept.
- **C6, C19:** Kept. Every entry is taken, only later; a roll refused
  for being over what is left still has the next second.
- **Consensus:** None. Only the order the chase tries entries in
  changes.
- **Tier:** `pkg/p2p` (itemchase.go: `itemChase.ring`, `next`,
  `popLocked`, `leaveLocked`, `after`, `take`, `chaseTried`;
  credititems.go: `takeCreditItemFree`). Tests:
  `TestBlue078ASenderFullOfCostlyRollsDoesNotStarveAnother`, and
  `TestOrange082TheChaseKeepsAsItDid` and
  `TestStep6kTheChaseKeepsEntriesWithinItsBounds` now take by turns.

### D299. Credit series step 6, S6-28: a node verified for nothing may send a batch, and it is taken and passed on (G16.4)

- **Decision:** S6-28 (G16.4, PC 4) is done by test, with no code
  change. A release that a peer verified for nothing sends (an unlisted
  node, a wallet or a light node) already goes to the unlisted inbox
  queue, is checked as any release is, kept if valid, and passed on to
  the node's listed peers for the series. The new test shows it end to
  end.
- **Why:** the step 6 list (#622) marked the item open without
  checking the dispatch path. Building nothing keeps one path for every
  release.
- **Bounds:** unchanged. The unlisted queue's share of the inbox and its
  pace bound what unlisted peers can send; an invalid release from one
  is an offence as from any peer.
- **Consensus:** None.
- **Tier:** `pkg/p2p`. Test: `TestAnUnlistedPeerMaySendABatch`
  (`pkg/p2p/step6_unlisted_test.go`).


### D300. Credit series round 28 fixes: whether an item waits under an ask already is a lookup, not a scan (BLUE-079)

- **Decision:**
  - **A set of what waits, by ask (RED-187, suggestion 1).** Beside
    `peer.waits`, `peer.waitSet` counts, for each ask, the items waiting
    there by their type and bytes (`retookKey`, SHA-256 of both).
    `waitsOnLocked` (ORANGE-083) looks the item up there instead of
    comparing its body with every body kept under the ask. Its cost is
    one hash of the item's own bytes, whatever waits.
  - **Kept in step with `waits`.** The three places that change
    `waits` change the set: `keepLocked` adds the item, `evictLocked`
    takes out each item it pushes out, and `dropWaiting` drops the
    ask's set. `takeWaiting`, `takeBatchWaits`, expiry, `forget` and a
    peer leaving all reach `dropWaiting`.
  - **Unchanged:** ORANGE-083's behaviour (an item waits once under
    each ask), the wait bounds, and charging.
  - **Not built:** a hash stored with each kept item (suggestion 2),
    since the lookup is O(1) and the walk would still be O(n).
- **Why:** RED-187: a peer that fills its 4 MiB of wait bytes under one
  unanswered ask with same-length orphan entries that differ only in
  their last bytes, then resends the last one uncharged within
  `askTTL`, made each resend compare it with every body kept: 109 µs at
  128 bytes (10,922 kept), so about 1.2 MB/s of resends filled the work
  loop. In the test, 1,000 resends now take the same time with 10,922
  kept as with 10 (about 0.34 ms; 2.8 s with the scan, under `-race`).
- **Consensus:** None. Only how the node works out what it already
  decided changes.
- **Tier:** `pkg/p2p` (peer.go: `waitSet`; creditask.go:
  `waitsOnLocked`, `unsetWaitLocked`, `keepLocked`, `evictLocked`,
  `dropWaiting`). Test: `TestBlue079AResendDoesNotScanWhatWaits`.

### D301. A log is never closed under a running sync (store race, R28 C)

- **Decision:** `store.Log.Rewrite` (`RewriteFunc`) and `Close` take
  `syncMu`, the lock a `Durable` holds while it syncs, before they close
  the file. A sync in flight finishes on the open file first, and none
  starts until the new file is in place.
- **Why:** Blue saw `TestDurableGroupCommit` fail once under `-race`
  with "sync pool.log: file already closed". It was a real race, not a
  flake. A compaction closed the old file while a group commit synced
  it. When the failed sync took `fmu` before the rewrite marked its
  records synced, `Durable` latched the error (RED-010) and the log took
  no more appends: the node's pool log stopped after an ordinary
  compaction. A compaction now waits for at most one fsync.
- **Unchanged:** a real failed sync still stops the log and is never
  retried (RED-010, D108).
- **Consensus:** None.
- **Tier:** `pkg/store` (store.go: `RewriteFunc`, `Close`). Test:
  `TestNoCloseUnderASync` (rewrite and close), which fails without the
  change; `TestDurableGroupCommit` passes 200 runs under `-race`.

### D302. Credit series step 6, S6-27: the tracker counts and flags items by kind (G16.3)

- **Decision:**
  - **Counters.** A peer's report (`poon tracking ADDR`) shows, per
    scope, the valid items it sent in the window by kind
    (`PolicyReport.Items`: `tx`, `entry`, `credit-entry`, `pool-entry`,
    `layer`, `release`). The counts were kept already but not reported.
    A credit entry, pool entry or leveled layer held already now counts
    too, as a repeat of a transaction or entry does. Counting is the
    `items` setting, in the standard template and up.
  - **Flags.** A flag for an invalid item names the item's kind
    (`Flag.Kind`, `Tracker.OffendKind`), from each place an invalid item
    is found.
  - **Names.** The kinds keep the names first deliveries already use
    ("release" for a batch), so saved records and the GUI read the same.
- **Why:** G16.3 asks that each item kind show in counters and flags.
- **Bounds:** one counter per kind per scope, as before; the flag gains
  one short string.
- **Consensus:** None.
- **Tier:** `pkg/tracking` (`Flag.Kind`, `OffendKind`,
  `PolicyReport.Items`), `pkg/p2p` (`invalidItem.kind`, `misbehave`,
  `takeCreditItem`). Test: `TestTrackerCountsAndFlagsByKind`.

### D303. Credit series step 6, S6-18 and S6-26: a batch pushed just before its pools' items is passed on with them; a pool follower reads the series' releases

- **Decision:**
  - **An unmarked release from a peer that marks answers is a push
    (S6-18).** A peer at `credit-items` version 3 or later marks every
    release it sends in answer (type 19, D284). `peer.answersAsk` now
    finds an answer by the pools asked only for a peer below version 3.
    Before, a batch a version 4 peer pushed just before its pools' items
    was taken as an answer: the items reached the work loop first, were
    Unknown and asked for the batch, and the batch that came next held
    the pool asked. So it was not passed on (FW 8), and nothing else
    would pass it on.
  - **Items waiting on a batch are taken in again once the running
    chain takes it (S6-18).** After the chain worker keeps a run of
    releases and indexes their pools (`workChain`'s flush), the items
    each sender kept waiting on a batch-of ask are taken in again,
    uncharged, as after a rival release (ORANGE-074 P2). Before, they
    waited until the sender sent them again.
  - **S6-26: a pool follower reads the series' releases.** Already true:
    a node following one pool of a credit series takes a release from a
    peer following the whole series and passes its own on. Shown by a
    test. Matching at the batch level waits on batch scopes (S6-01).
- **Left (S6-18):** a release goes out paced in the background
  (`sendPaced`) while items go at once, so an item can reach a peer
  before its batch, which the peer then asks for. And an item that
  reaches the work loop while its batch's pools are still being indexed
  is dropped (Indexing waits free) until its sender sends it again (C8).
  Both are on the step 6 list.
- **C17:** kept. A release that answers an ask is still requested: one
  marked by a peer that marks, one a walk asked for by id, or, from a
  peer that cannot mark, the batch holding a pool asked. A push while
  an ask is fresh is still uncharged and not a repeat (C17.2).
- **Why:** G15.3 (previous before next) and FW 8 together: an honest
  peer pushing a new batch and its first items back to back should see
  all of them spread.
- **Consensus:** None. Forwarding and rewards are node policy; what a
  node accepts is unchanged.
- **Tier:** `pkg/p2p` (creditask.go: `answersAsk`; releasechain.go:
  `workChain`). Tests: `TestItemsArePassedOnPreviousBeforeNext` (fails
  without the change: the release is never passed on),
  `TestAPoolFollowerTakesTheSeriesReleases`.

### D304. Credit series step 6, S6-30 and S6-23: an implied series' item asks for the batch it lacks, and the answer is not passed on

- **Decision:**
  - **Unknown on the implied path (S6-30).** For a series with one
    version of each batch (its fields follow, so it has no batch
    versions), a credit entry, pool entry or leveled layer naming a pool
    id none of the series' batches held here has is now Unknown, as on
    the versions path (`engine.AddCreditEntry`, `AddPoolPage`,
    `AddLayer`). Before, it was refused as not followed and asked for
    nothing. An Unknown item asks its sender for the batch holding the
    pool (C15), waits under that ask, and is charged only once the ask is
    stale. A pool id of a held batch that the node does not follow is
    still not followed.
  - **Batch-of asks answered on the implied path (S6-30).** A node asked
    for the batch holding a pool id of such a series answers with its
    newest release, marked for a peer at `credit-items` 3 or later
    (`answerImpliedBatchOf`). The newest release proves every batch
    before it, so one message answers every pool asked. An ask naming no
    pool held here gets nothing.
  - **Implied answers are requested data (S6-23).** The mark goes with
    the release through the series' release window
    (`releaseQueue.offer`, `heldRelease.asked`; the highest held carries
    its own mark). A marked release is kept and its pools indexed, but it
    is not rewarded or passed on until another peer pushes it (FW 8,
    RED-180). This closes what D286 left.
  - **Waiting items taken in again.** Once the series' worker keeps a
    release, the items its sender kept waiting on a batch-of ask are
    taken in again, uncharged (`takeRelease`), as for the running chain
    (D303) and rivals (ORANGE-074 P2).
- **Bounds:** unchanged. Unknown items are bounded by the wait bounds
  and the asks by the ask bounds, as on the versions path. An answer is
  one release.
- **Consensus:** None. What a node accepts is unchanged; only what it
  asks, answers and passes on.
- **Tier:** `pkg/engine` (pools.go), `pkg/p2p` (creditask.go:
  `answerImpliedBatchOf`; release.go: `takeRelease`, `indexReleased`,
  `workRelease`; releasequeue.go). Tests:
  `TestImpliedBatchIsAskedForAndItsAnswerNotPassedOn` (fails without the
  engine change: no ask), `TestImpliedBatchOfAskIsAnswered`.

### D305. Credit series round 31 fixes: a push racing a marked implied answer is passed on (C20)

- **Decision:**
  - **In the release window, a push takes a held answer's place.**
    `releaseQueue.offer` replaces the release held for a series with a
    higher batch, as before, and now also with a push of the same batch
    when the one held is a marked answer. The push is then the one
    taken, rewarded and passed on. A mark only ever loses to a push.
  - **After the worker, a push of a batch held passes it on.** When the
    series' worker comes to a release whose batch is held already, as
    when a marked answer was kept while the push waited its turn,
    `workRelease` now does what `handleRelease` does for a push that
    arrives later: if the batch was withheld as another peer's answer,
    it is passed on (`withheld.pushed`, `Announce`, RED-180).
- **Why:** Black's C20 (Round 31 D): an honest push of the same batch
  that raced a marked implied answer was lost, held in the window or
  waiting on the worker. The release was taken either way, but not
  passed on, the delay C17 was written to stop.
- **Consensus:** None.
- **Tier:** `pkg/p2p` (releasequeue.go: `offer`; release.go:
  `workRelease`, the test hook `beforeWorkRelease`). Tests:
  `TestC20PushReplacesAnAnswerHeldInTheWindow` and
  `TestC20PushAfterAnAnswerInTheWorkerIsPassedOn`, each failing without
  its half of the change.

### D306. Credit series step 6, S6-01 (first part): the five-field scope section's wire form

- **Decision:**
  - **The form.** `wire.Section5` is the scope section of G14.1:
    issuer, series id, batch id, pool id and credit serial, set from the
    left, wildcards to the right. Byte form: U8 depth (0 to 5), then each
    set field. Text form: five fields joined by "/", "*" for a wildcard.
    `Covers` works over five levels, so a message scoped to a batch is
    fully covered by its series and by that batch, partly by one pool of
    the batch, and not at all by another batch.
  - **Conversions.** `Section.To5(batch)` puts the batch holding a
    pool into a four-field section; `Section5.To4` drops it. A batch
    section has no four-field form: it widens to its series and says so,
    so a caller that must not widen can tell.
  - **Behind a feature, not yet stated.** `FeatureScope5` (`scope5`)
    names it. It is not in `OwnFeatures`, and no message uses it yet:
    every section on the wire keeps the four-field form. Under the
    owner's wire v2 rule, a peer that does not list the feature will
    always be served the four-field form.
- **Next (S6-01's rest):** stating the feature, carrying `Section5` in
  the header to a peer that lists it, matching followed scopes at the
  batch level, and the test that a message scoped to a batch reaches
  only peers covering that batch while an old peer is served as now.
  White joins the Part D that reviews it.
- **Consensus:** None. Wire form only, and unused.
- **Tier:** `pkg/wire` (scope5.go). Tests:
  `TestSection5RoundTripsAndCovers`,
  `TestSection5ConvertsToAndFromFourFields`, `FuzzSection5`.


### D307. Credit series step 6, S6-01 (the rest): five-field sections on the wire

- **Decision:**
  - **Stated.** `scope5` is in `OwnFeatures`. A link where both hellos
    list it (`peer.scope5`, fixed for the connection) has a form byte
    before each header's section after the hellos: 4 for the four-field
    section, 5 for the five-field one (`Message.EncodeFor`,
    `DecodeFor`, `WriteFrameFor`, `ReadFrameFor`). Hellos keep the old
    form, since neither side knows the other's features yet.
  - **The header.** `Header.Batch` is the batch holding the section's
    scope. With a series section it makes the batch section; with a
    pool or credit section, that pool or credit in the batch
    (`Header.Scope5`). A five-field section decodes to its four-field
    form in `Section` (a batch section's is its series) and its batch
    in `Batch`, so all code that reads `Section` reads what it read
    before. Form 5 is used only at depth 3 or more, so each scope has
    one byte form. A form-5 section below depth 3, or with a zero
    batch, is malformed.
  - **What carries a batch.** A release, pushed or in answer, carries
    its own batch id, computed from the release (Black's R32 D point
    1: never a zero or guessed batch). Nothing else does yet. Credit
    items stay in the series section.
  - **Old peers (point 2).** A peer that does not list `scope5` gets the
    four-field form of a batch section, which is its series: byte for
    byte what it got before. The wider scope is accepted (it costs
    traffic only), and nothing is dropped.
  - **Comparing (point 3).** Unset fields are zero in every decoded or
    converted section, and the fuzz test checks that a decoded header
    re-encodes to the same section and batch.
  - **Checked on receipt.** A release whose five-field section names
    another batch is outside its section, and so malformed. The check
    hashes the batch only where the release is checked anyway, so a
    release already held is still dropped with no hashing (D165).
  - **Matching at the batch level (point 4).** Every scope a peer can
    follow today has four fields, and a four-field scope overlapping
    the series covers a batch message (G16.2: a pool follower still
    reads batch messages). So a batch message reaches every peer of the
    series, as before. It is not narrowed by the batch a pool is held
    in: batch ids differ between versions of a batch, so narrowing that
    way would hide a rival version of a pool follower's own batch.
    Narrowing waits for batch-level scopes a peer can follow (S6-25,
    S6-12), and Black's view then.
- **Consensus:** None. Header bytes on links where both peers list the
  feature; old links unchanged.
- **Tier:** `pkg/wire` (wire.go, scope5.go, hello.go), `pkg/p2p`
  (peer.go, release.go). Tests: `TestScope5HeaderForms`,
  `TestScope5HeaderRefused`, `FuzzScope5Header`,
  `TestScope5PeersGetBatchSections`,
  `TestScope5ReleaseInAnotherBatchIsRefused`.

### D308. Credit series step 6, S6-24: items waiting on a batch another peer delivers

- **Found:** the S6-24 done test failed. A credit item of a batch the
  node lacks was kept and not forwarded, as it should be. But when the
  batch then came from another peer, only the sender of the batch had
  its waiting items taken in again. The first peer's item waited until
  that peer sent it again (C8), and was only forwarded then.
- **Decision:** once a release is taken (on the running chain, as
  asked, or as a rival), the items every other peer kept waiting on a
  batch-of ask are taken in again, for each pool id the series now
  routes (`Engine.HoldsPoolID`: a held batch version has it, or the
  credit pools index it). An item whose pool is still not routed keeps
  waiting, and is taken when sent again (a delay only). What is kept
  stays bounded per peer (`maxWaiting`, `p2p.wait_mib`).
- **Consensus:** None. Forwarding timing only.
- **Tier:** `pkg/p2p` (creditask.go `takeKnownBatchWaits`,
  `retakeOthers`; release.go), `pkg/engine` (pools.go). Test:
  `TestWaitingItemOfAnUnseenBatchIsNotForwarded` (fails without the
  fix).

### D309. Credit series step 6, S6-05: batch requests by number, newest, and versions of a number

- **Decision:**
  - **Messages.** Two new types, sent only to a peer that lists
    `credit-items` at version 5 (now this build's version), in the
    series section:
    - 80, batch ask: U8 kind ∥ U64 serial ∥ U32 from ∥ U64 nonce. The
      kinds are 1 (batch `serial` on the peer's chain), 2 (the peer's
      newest batch) and 3 (every version of `serial` the peer holds,
      by id). Its request id is `RequestID` over type, section and
      body.
    - 81, batch reply: U16 count ∥ count × Bytes release, with the ask's
      request id, the last-chunk flag, and the more marker when the
      peer holds more.
  - **Bounded and paged.** A reply carries at most 8 releases
    (`MaxBatchReply`), from position `from` of what the peer holds for
    the ask. A series whose fields follow answers kind 1 with its
    newest release, which proves every batch before it. A series not
    followed is answered with none.
  - **Taking a reply.** A reply to no open ask is ignored, and at most
    16 asks are open to one peer (each forgotten after `askTTL`). Each
    release is taken as a marked answer (type 19): checked as any
    release, not rewarded, and not passed on until another peer pushes
    it (C17, FW 8). A release of another series, or of another batch
    than the ask named, is malformed.
  - **Paging without a depth limit.** While a versions reply says there
    is more and brought a version this node did not hold, the node asks
    for the next page. Every version is signed by the series' issuer,
    so an honest peer runs out of pages. A peer that repeats itself
    brings nothing new and is not asked again.
  - **Not used by the node yet.** No catch-up path sends a batch ask
    yet; S6-02 (a batch type, retiring 11 and 14) and S6-11 (pool ids
    in batch replies) build on it. Rival versions still reach a node
    pushed on connect (D266) as before.
- **Wire:** new types behind a feature version both peers state (the
  owner's wire v2 rule). A peer below version 5 is never sent one, and
  ignores them as unknown types. White joins the Part D that reviews it.
- **Consensus:** None. Fetching only; what is taken is checked as any
  release.
- **Tier:** `pkg/wire` (batchask.go, hello.go), `pkg/p2p` (batchask.go,
  peer.go), `pkg/seriesver` (`Holder.VersionsOf`). Tests:
  `TestBatchAskRoundTrips`, `FuzzBatchReply`,
  `TestBatchAskIsAnsweredInPages`, `TestBatchAskFetchesEveryVersion`,
  `TestBatchAskOnlyToPeersThatAnswer`.

### D310. C21 met: batch-ask paging ends on nothing new kept, and replies to own asks are free; RED-189 fixed

- **C21 (Black, R34 D).**
  1. **New means kept.** A page counts as bringing something new only
     if a version is held after it is taken and was not held before.
     A version that checks but is not kept (one waiting on a version of
     the batch before that this node lacks, or fabricated) no longer
     keeps the node asking.
  2. **No page cap.** Nothing ends a fetch because of its length. An
     honest peer's pages each bring kept versions, so paging goes on
     until the last (no depth limits).
  3. **Not charged.** A batch reply to an ask this node has open is not
     charged to the replier's request budget, as answers to its
     batch-of asks are not (C15). An unasked reply is charged, and
     ignored.
  4. **Tests.** `TestC21RepeatedVersionNotHeldEndsPaging` (a peer
     repeating an unkept version with the more marker is asked once)
     and `TestC21ManyPagesAreNotCharged` (four pages at a request budget
     of one a minute, every version taken, no flag). Each fails without
     its half of the fix.
  - **Edge:** the running chain's next batch, if it is in a versions
    page, can wait in the release window and so not count. A page of
    only that release ends the paging; a new ask starts it again.
- **RED-189 (Red, R34 B, from the backlog).** A batch ask no longer
  copies and scans the chain. `Series.ReleaseOf(k)` looks the release up
  by number, with no allocation. The Holder keeps its versions indexed
  by batch number (`bySerial`, in step with `vers` where versions are
  taken and pruned), so `VersionsOf(k)` touches only that number's
  versions. Tests: `TestReleaseOfLooksUpWithoutCopying`,
  `TestVersionsOfFollowsWhatIsHeld`.
- **Consensus:** None.
- **Tier:** `pkg/p2p` (batchask.go, peer.go `dispatch`), `pkg/series`
  (batch.go), `pkg/seriesver`.

### D311. White's R35 D notes: an unknown batch-ask kind is answered empty; how the new forms grow

- **W-40 (built).** A batch ask of a kind this build does not know is
  not malformed. It is answered with an empty last reply, and costs the
  asker nothing, so a later build can add kinds and fall back to kinds
  1 to 3 on an empty answer. `BatchAsk.Known` says whether this build
  answers a kind. Test: `TestUnknownBatchAskKindGetsAnEmptyReply`.
- **W-41 (rule, no new field).** `MaxBatchReply` (8) changes only with a
  `credit-items` version bump: a node refuses a longer reply as
  malformed. No `max` field is added to the ask.
- **W-42 (rule).** A batch ask with trailing bytes is malformed, so a
  field added to the ask or the reply needs a higher `credit-items`
  version.
- **W-39 (rule).** A new header form value (after 4 and 5) is sent only
  to peers that list a higher `scope5` version. Forms 4 and 5 stay valid
  at every later version.
- **Consensus:** None.
- **Tier:** `pkg/wire` (batchask.go), `pkg/p2p` (batchask.go).

### D312. Layers asks: a target's layers by level, in the answerer's arrival order (S6-06, S6-07)

- **Wire (behind `credit-items` 6).** Type 82, layers ask:
  `Hash pool id ∥ U8 level ∥ Hash target ∥ U32 from ∥ U64 nonce`, in the
  series section. Type 83, layers reply: `U16 count ∥ count × U64 nonce`,
  at most `MaxLayersReply` (256) nonces, with the ask's request id, the
  last-chunk flag and the more marker when the peer holds more. Each
  nonce, with the ask's level and target, is one layer. A peer below
  version 6 is never sent type 82; one that does not know the types
  ignores them. White joins this round's Part D.
- **Answer (S6-07).** The peer answers with the layers it counted on
  the target in the order it counted them (`tally.Page`; batch layers
  from the versions' kept list), from position `from`. Two peers with
  the same layers in different arrival orders answer in their own
  orders. A series not followed, a pool or target not held, or a level
  this build does not know (W-40's rule) gets an empty last reply, no
  offence. The ask is charged as a request. `MaxLayersReply` changes
  only with a version bump, and trailing bytes are malformed (W-41,
  W-42).
- **Ask (S6-06, C7.3).** A credit or pool entry this node asked a peer
  for, or that the chase gave again, makes targets newly held
  (creditpool's `WantLayers`): their layers are asked of that peer,
  since the tally may have forgotten them and layers pushed while they
  were not held were dropped. Asks queue per peer (at most 4,096
  targets) and go out 16 at a time, the next as each is answered or
  after `askTTL`.
- **Taking a reply.** Each layer is taken as requested data: counted
  once by its hash (so a peer's order changes nothing), kept, not
  passed on (FW 8) and not rewarded. A layer that does not check is an
  offence. Paging goes on while a reply says there is more and brought
  a layer that counts here and was not in an earlier page of the same
  fetch, so a target with more layers than one page has all of them
  counted, with no cap on pages (no depth limits), and a peer that
  repeats a page is asked once more, not forever (C21's rule).
- **Black's R35 D note (built).** The first reply to an open batch or
  layers ask claims it in dispatch and is free of the request budget; a
  second reply with the same request id is charged as any request.
- **Left:** a node asks only the peer that sent the entry, not other
  peers; items it was pushed do not ask (their layers follow as pushes,
  S6-18).
- **Consensus:** None. Which layers count, and what a history weighs,
  are unchanged; this only fetches layers a node can count.
- **Tier:** `pkg/wire` (layersask.go), `pkg/tally` (Page),
  `pkg/seriesver`, `pkg/engine` (LayersPage), `pkg/p2p` (layersask.go,
  credititems.go, peer.go, batchask.go).
- **Tests:** `TestLayersAskForms`, `TestPageKeepsArrivalOrder`,
  `TestLayersAskIsAnsweredInArrivalOrder`,
  `TestTargetHeldAgainAsksAllItsLayers`,
  `TestRepeatedLayersPageEndsPaging`, `TestOnlyTheFirstReplyClaimsAnAsk`.

### D313. W-43: batch and layers asks are paced per peer by the asker

- **Problem (White, R37 D).** A peer charges each batch or layers ask to
  the request budget it keeps for the asker (600 a minute by default),
  shared with history requests. The asker sent layers asks as fast as
  replies came back (16 open, up to 4,096 queued), so a large fetch
  could put an honest peer of the same build over that budget: dropped
  asks, a 30 s wait for each, and over-budget offences that add up to a
  time-out.
- **Rule (node policy).** The asks to one peer go out at most
  `p2p.asks_per_minute` a minute (`Config.AskPace`; default 300, half
  the default request budget; 1 to 6,000), and only while the chase's
  request window to that peer has room too (`paced`: `RequestPace`, or
  the pace learned from the peer). Each ask counts in that window as a
  request, so the chase and the asks together stay under the budget.
- **Nothing is ended by the pace.** A layers ask with no room stays
  queued, the next page of a fetch first, and the queue is pumped again
  after a second. A batch-ask page with no room is asked again each
  second while the peer is connected. The pace only slows a fetch (no
  depth limits).
- **Not taken:** White's option (b), a budget kind of its own on the
  answerer. Pacing the asker is enough for honest peers, and the
  answerer's budget is unchanged.
- **Also this round (Rainbow R36-R37):** `scripts/bench-ab.sh` compares
  benchmarks against a base commit with prebuilt binaries run in turn
  (backlog row closed); the S6-18 row carries the plan for the next
  attempt; the step 6 list names the next pair.
- **Consensus:** None.
- **Tier:** `pkg/p2p` (askpace.go, layersask.go, batchask.go, host.go,
  policy.go), `pkg/nodepolicy` (limits.go, nodepolicy.go).
- **Test:** `TestLayersAsksStayUnderTheAnswerersBudget` (scaled 20
  times: 45 asks fetched under a 30-a-window budget with the default
  tracker; it fails at ask 31 without the pace).

### D314. Scope lists in the hello, behind `scope-lists` (S6-12)

- **The owner's decisions (R39).** The earlier "wire v2: build nothing
  unless asked" rule is removed: the owner did not recall setting it.
  Scope lists are built as option A, behind a feature both peers state.
  The rule is taken out of the current docs (the step 6 list, White's
  README, a code comment); past round records keep it as written.
- **Wire (behind `scope-lists` 1, wire version 1).** The hello's
  extension tag 1 (the first registered) carries `U8 count (1 to 64) ∥
  count × section5`, the scopes the sender follows in the five-field
  form. A node sends its coverage this way when it has at most 64 scopes
  and knows the batch of each followed pool; otherwise no list. A node
  that does not know the tag skips it. White joins this round's Part D.
- **Matching.** A peer that lists the feature and carries a list that
  decodes gets a pool's items (credit entries, pool entries, layers)
  only when one of its scopes covers that pool, fully or in part: the
  pool itself, its batch, or its series. Releases are not narrowed: a
  pool follower needs every batch of its series to check its own
  (G16.2, `TestAPoolFollowerTakesTheSeriesReleases`), so every follower
  of the series still gets them. Answers to the peer's own asks are
  sent whatever its list. A
  peer with no list, or one that does not decode, is served as before,
  with no offence. The list is kept for the connection (at most 64
  scopes); no other extension value is kept (D190).
- **Left:** a node states only series and pool scopes today; following a
  single batch, and batch scopes in peer lists, archives, categories and
  slots, are S6-25. Discovery in five fields is S6-15.
- **Consensus:** None. The list only narrows what is sent to the peer
  that stated it.
- **Tier:** `pkg/wire` (scopelist.go, hello.go), `pkg/p2p` (peer.go,
  credititems.go).
- **Tests:** `TestScopeListForms`, `FuzzScopeList`,
  `TestScopeListsMatchPeersByBatch`.

### D315. Bounties on a target with a level (S6-14, split)

- **The owner's decision (R39):** split S6-14. Posting and taking a
  bounty on a target with a level is built and tested now; paying for
  it moves to the payments step's list.
- **Form.** Offer kind 2 (`bounty.KindLeveled`): after the salt,
  `U8 level ∥ Hash pool id`; `Entry` is the target (a batch id for a
  batch layer, whose pool id is not read). A node that does not know
  kind 2 ignores the offer, as it ignores any unknown kind, so this stays
  at bounty version 1 under W-29. Kind 1 offers keep their bytes.
- **Posting.** The target must be held (a held batch, or a target with
  holders in the pool), or the offer is refused: a layer on it would be
  paid for and not counted.
- **Claiming.** The layer is checked against the offer as a pool-wide
  one is, taken in as any pushed layer when it meets the series' floor
  and is not counted already, and passed on when it counts. Only a layer
  under the floor is an offence.
- **Consensus:** None. Nothing in the market is part of the history.
- **Tier:** `pkg/bounty` (bounty.go), `pkg/p2p` (bounty.go),
  `pkg/engine`, `pkg/seriesver` (`Leveled`), `pkg/tally` (`Counted`).
- **Tests:** `TestLeveledOfferForm`,
  `TestBountyOnALeveledTargetIsPostedAndTaken`.

### D316. Previous before next on the wire (S6-18); asks keep a share for the chase

- **S6-18, as planned in R38.** The release worker notes each batch it
  takes and has not announced yet. An item the node passes on whose pool
  is of one of those batches is held, per series (at most 4,096 for all
  series), and passed on right after the run is announced, in the order
  the items came. An item sent to a peer whose background queue holds
  anything (releases sent paced) joins that queue behind them instead of
  going at once. So a batch goes out before its pools' items; within the
  items, previous before next held already (D303).
- **Black's R38 D note.** The asks to a peer are held to half the chase's
  pace to it (`RequestPace`, or the pace learned from the peer), as well
  as to `p2p.asks_per_minute`, so the asks never take the chase's whole
  window. By default that is 240 a minute.
- **Left:** an item that reaches the work loop while its batch's pools
  are being indexed is still dropped, and its sender sends it again (C8).
- **Consensus:** None. Only the order of sends changes.
- **Tier:** `pkg/p2p` (order.go, credititems.go, releasechain.go,
  askpace.go).
- **Tests:** `TestItemsArePassedOnPreviousBeforeNext` (strict: release,
  credit entry, pool entry, layer), `TestRunOrderHoldsItemsUntilAnnounced`.

### D317. Credit series round 39 fixes: a pool item waits only behind its own batch's release (BLUE-080)

- **Decision:**
  - **Behind its own batch only (RED-190, suggestion 1).** A peer's
    background queue now counts, by batch id, the releases waiting in it
    (`peer.laterBatches`): `sendLater` adds a release's batch, as
    `releaseMsg` puts it in the header, and `drainLater` takes it out as
    the release is sent. `sendItem` puts a pool item behind the queue
    only while a release of the item's own batch waits there
    (`waitsBehind`). Any other item goes at once, as before D316. So the
    batch still goes before its pools' items (S6-18, G15.3), and the
    whole chain of releases sent on connect no longer holds every item
    back for its length at `releasePace`.
  - **Its batch not known.** An item whose batch this node can't work
    out still goes behind everything waiting, as D316 had it.
  - **The batch is worked out only when something waits** (`itemBatch`,
    once per item for all peers, shared with the scope check, D314).
  - **Not built:** sending releases not yet announced ahead of the
    backlog (suggestion 2), since with this an item waits only for its
    own batch.
- **Why:** RED-190: D316 put every item sent while anything waited in a
  peer's background queue behind all of it. On connect that is every
  release of every followed series, paced at 10 a second, so a new peer
  got no pushed items for N ÷ 10 seconds: 4.03 s behind 40 releases,
  about 100 s behind 1,000 and 7 minutes behind 4,096. Items that came
  while 4 MiB waited were dropped.
- **Order between items:** an item that goes at once may pass the
  entries of a multi-message answer still queued to that peer. The peer
  keeps it waiting on what it needs and asks, as it did before D316.
- **Consensus:** None. Items reach a peer sooner; nothing is accepted
  or refused differently. No depth limit, and nothing more is dropped.
- **Tier:** `pkg/p2p` (sendlater.go: `laterBatches`, `laterBatch`,
  `waitsBehind`, `unlaterLocked`, `drainLater`, `dropLater`; order.go:
  `sendItem`; credititems.go: `passCreditItem`; peer.go). Test:
  `TestBlue080AnItemWaitsOnlyBehindItsOwnBatch`.

### D318. History catch-up from each pool's tip (S6-20)

- **What:** a second after a peer that connects is verified for a
  series, a node sends it the selected tip of every pool it holds, in every version it
  holds, as a pushed pool entry (at most 4,096 a connection). Before, a
  node that joined late got the releases but learned a pool's history
  only when someone pushed a new item in that pool.
- **How the peer catches up:** with the asks it already makes for a
  pushed item. The pool entries before the tip come as one chain answer
  (D288), then the credit entries they include, then the layers on each
  target a fetched entry makes held (D312). So pool entries come first,
  layers as each target is held, and credit entries in chain order; its
  pools rebuild their heads as each entry is taken.
- **Order and scope:** a tip goes behind its batch's release while that
  still waits in the peer's background queue (D317); only to a peer that
  lists `credit-items`; and, for a peer with a scope list, only when the
  list covers the pool (D314). A peer that already holds a tip takes it
  as a repeat, which the item budget allows (ORANGE-072).
- **Why a second later:** sent at once, the tips from several peers
  reached a node in the middle of each connect's own traffic; its first
  chain answers came slowly, its hedge (D294) handed the walk on, and it
  fetched the chain a third more than once under the race detector
  (`TestAStreamingWalkIsNotHandedOn`). The fan test now counts bytes from
  the connect, since the catch-up starts there.
- **A pushed entry dropped for room is asked for again.** A peer
  walking down a tip's chain with small wait bytes can drop the pool's
  next entry, pushed meanwhile, for want of room; nothing else names it,
  so it was lost until the next push in its pool. A pushed pool entry
  dropped this way now goes on the peer's asks to be made again, by its
  own hash, and is fetched once the walk leaves room
  (`TestALateHostWithLessRoomThanAnAnswerTakesAChainOf1000` failed
  without this).
- **Consensus:** none. No wire change: the tip is an ordinary pushed
  pool entry.
- **Tier:** `pkg/creditpool` (`Series.Tips`), `pkg/p2p` (catchup.go,
  peer.go, creditask.go: `keepWaiting`). Test: `TestAnEmptyNodeCatchesUpFourBatches` (an empty node
  takes four batches, each pool's chain of three and five layers on each
  tip's credit entry, and ends on the peer's selected version; it fails
  without the tips).

### D319. Five-field discovery replies, behind `discovery5` (S6-15)

- **Wire (behind `discovery5` 1, wire version 1):** on a link where
  both hellos list the feature, each scope list in a direct yes, partial
  yes, pong, partial pong or peer list starts with a form byte: form 4,
  the four-field list as before, or form 5, `Count ∥ count × section5`.
  A node sends form 5 when it knows the batch of every pool in the
  list. A reply to a broadcast follow request, and a relayed reply, stays
  without the form byte, as it may cross a link where the feature is not
  listed. White joins this round's Part D.
- **Reading:** a form 5 list is kept as sent and also read as the
  four-field scopes it names; a batch scope has none and is left out of
  those until batch scopes are followed (S6-25). An unknown form byte is
  malformed.
- **Left:** the follow request names its scope in the header, which is
  five-field already where both peers list `scope5` (D307). Peer book
  entries, categories and slots keyed by batch are S6-25.
- **Consensus:** none.
- **Tier:** `pkg/wire` (discovery.go, scope5.go, hello.go), `pkg/p2p`
  (discovery.go, peer.go: `disc5`, `sections5`). Tests:
  `TestDiscovery5Forms`, `FuzzDiscovery5Reply`,
  `TestDiscoveryRepliesGoFiveField`.

### D320. White's Round 39 notes as doc rules (W-44, W-45)

- **W-44:** each bounty kind's own fields come right after the salt; a
  later trailing field shared by every kind goes after them, and a
  reader skips by kind first. Written in `docs/protocol/wire.md`
  (bounty).
- **W-45:** reading a scope list differently from `scope-lists` 1, or
  changing it during a connection, is only for peers listing
  `scope-lists` at 2 or more, so a version 1 peer never stops getting
  releases it needs (G16.2); narrowing releases by batch scopes (S6-25)
  is one such change. Written in `docs/protocol/wire.md` (scope lists)
  and on the S6-25 row.
- **Code:** none.

### D321. Credit series round 40 fixes: a discovery reply decodes within what the asker asked for and a budget of scopes (BLUE-081)

- **Decision:**
  - **No more peers than asked for (RED-191, suggestion 2).** Decoding
    a follow yes or a peer list chunk now takes a `wire.ReplyBudget`,
    one per request, spent across its chunks. A reply that lists more
    peers than the request asked for (its `PeerListLimit`, less those
    listed in earlier chunks) is malformed, and fails before any listed
    peer is decoded. The verify ask (`askFollow` with `NoPeers`), which
    any new connection answers, asks for none, so a peer listed there
    closes the connection at once. A broadcast reply and a relayed reply
    also list none (`Broadcast`, `routeReply`). An honest replier never
    lists more: `replyFollow` and `handlePeerList` cut their lists to
    the asked `PeerListLimit`.
  - **A budget of scopes kept (suggestion 1).** The scopes of listed
    peers that one request keeps are bounded by
    `p2p.discovery_sections` (default 65,536, 4,096 to 1,048,576; a
    five-field scope counts twice, as it is kept in both forms). A
    listed peer whose scope list does not fit what is left is read past
    and left out, not refused, so an honest reply that lists many scopes
    still decodes. The lists that are kept are made at their size.
  - **Not built:** refusing a body larger than the asked `ChunkSize`
    (suggestion 3), since an honest replier may send one peer over it
    in a chunk of its own, and with the two bounds above what a body
    decodes to no longer depends on its size; keeping one form of a
    five-field list (suggestion 4), since the budget counts both.
  - **`sendTips` (Red's unfiled note):** not changed this round. It is
    bounded at 4,096 messages and goes only to verified peers that list
    credit-items and cover the series (RED-191, "checked").
- **Why:** RED-191: a scope list was bounded only by its count (4,096),
  each scope at least one byte, and nothing bounded the scopes in a
  whole body. One crafted 15 MiB follow yes to the verify ask grew a
  node's heap by 3.1 GiB, 6.4 GiB in the five-field form. In the test, a
  2 MiB reply to the verify ask allocated 2.1 GB before; now the node
  closes the connection having allocated under 9 MB in all.
- **Consensus:** None. Discovery replies only; a peer is learned of as
  before, or, past the budget, not from that reply.
- **Tier:** `pkg/wire` (discovery.go: `ReplyBudget`,
  `decodeSectionsKept`, `decodePeers`, `DecodeFollowReplyIn`,
  `DecodePeerListChunkIn`), `pkg/p2p` (discovery.go:
  `discoverySections`, `replyBudget`, `askFollow`, `askPeerList`,
  `Broadcast`, `routeReply`; host.go: `DiscoverySections`; policy.go),
  `pkg/nodepolicy` (`BoundDiscoverySections`, `P2P.DiscoverySections`).
  Tests: `TestBlue081ADiscoveryReplyDecodesWithinItsBudget`,
  `TestBlue081AFollowYesToTheVerifyAskCannotFillTheHeap`,
  `TestBlue081TheDiscoveryBudgetIsHeldToItsRange`.

### D322. White's Round 40 notes (W-46, W-47, W-48)

- **W-46 (doc):** a new list form, or a new field in a discovery reply
  body, comes only behind a higher `discovery5` version; broadcast and
  relayed replies stay without the form byte at every version, as they
  are passed on as received. Written in `docs/protocol/wire.md`
  (five-field discovery replies).
- **W-47 (doc):** "never more peers than the peer list limit, across
  chunks; none for `NoPeers`, broadcast or relayed" now closes a
  connection (D321), so it is written under Answering in
  `docs/protocol/wire.md`.
- **W-48 (one number):** the floor of `p2p.discovery_sections` is now
  8,192, so one listed peer's whole five-field list of 4,096 scopes,
  each counting twice, is kept at the floor. Counting a five-field scope
  once was not taken: both forms are kept, so the budget counts both.
  Test: `TestTheDiscoveryFloorHoldsOneFiveFieldList` (fails at 4,096).
- **Consensus:** none. A node with the setting below 8,192 is held to
  8,192, as any setting is held to its floor.

### D323. Following a batch; batch scopes on the wire (S6-25, S6-26)

- **Follow:** a `follow` rule may name `batches` of a series by number;
  the node follows each pool of each batch released when it starts (a
  batch not released yet is followed from the next start after it is,
  with a warning).
- **Inside a node a batch is its pools.** The peer book, categories,
  slots, points and archives keep four-field scopes; a batch followed or
  stated is held as each of its pools. So a peer following one batch is
  ranked, slotted and listed for that batch's pools only, with no change
  to those parts.
- **On the wire:** in a five-field list (the hello's scope list, D314,
  and direct discovery replies, D319) a node sends the pool scopes that
  make up a whole batch of two or more pools as one batch scope. A batch
  scope read from a peer's discovery reply is taken as that batch's
  pools known here, at most `p2p.discovery_sections` in all; one of a
  batch not known here is left out, as before. A scope list's batch
  scope already matched a batch's pool items (D314). Both use forms
  version 1 of each feature allows; no new bytes. A build from R39 or R40
  reads a batch scope in a discovery reply as nothing (it had no batches
  to name then); there is no public tag yet, so no build of those is
  out.
- **Matching (S6-26):** a pool follower reads the series' releases
  (D303); a peer whose list names a batch gets its pool items in full,
  one naming a pool of it in part (D314); a batch scope in a discovery
  reply covers its pools (here). Releases are not narrowed by batch
  scopes (W-45).
- **Consensus:** none.
- **Tier:** `pkg/nodepolicy` (`Follow.Batches`), `pkg/node` (node.go),
  `pkg/p2p` (batchscope.go: `joinBatches`, `splitBatches`; discovery.go:
  `split5`, `policies5`; peer.go: `scopeList`). Test:
  `TestANodeFollowsOneBatch` (fails without reading batch scopes back as
  pools).

### D324. Credit series round 41 fixes: batch scopes are split within the reply's scope budget, and the book looks scopes up by set (BLUE-082)

- **Decision:**
  - **The split spends the request's budget (RED-192, suggestion 1).**
    The batch scopes a listed peer names in a peer list or follow
    reply are split into the pools known here (D323) from what is left
    of the request's `wire.ReplyBudget.Sections` (D321), shared by every
    listed peer, not from a fresh `p2p.discovery_sections` for each
    (`splitListed`). The four-field copy the decode counted for the list
    is given back first, since the split replaces it; so a full list at
    the floor is still kept. Past the budget, the rest are left out.
  - **A batch named again in one list is split once (suggestion 2),**
    and its pools are read once (`splitBatches`).
  - **The book looks scopes up by set (suggestion 3).** `Book.add`
    makes a set of the record's scopes, so adding n scopes to a record
    of d costs n + d, not n × d, under the book lock.
  - **The replier's own list** (follow reply, partial pong) is split as
    before, at most `p2p.discovery_sections`, one list to a reply.
  - **Not built:** a bound on the scopes one book record keeps. With
    the split in the budget, one reply adds at most
    `p2p.discovery_sections` scopes in all, and adding them is linear.
- **Why:** RED-192: each listed peer's batch scopes were split after the
  decode budget, each with its own limit of 65,536, and `Book.add`
  compared each scope with every scope of the record. One 3 MiB peer
  list (64 peers of 512 batch scopes over 32 batches of 128 pools) took
  51 s and 5.7 GiB, and left 64 records of 4,096 scopes. In the tests,
  64 listed peers now keep 1,256 scopes in all from a budget of 1,000
  left (16,384 before), and adding 65,536 scopes over 4,096 pools to one
  record takes 25 ms (972 ms with the scan).
- **Consensus:** None. Discovery and the peer book only.
- **Tier:** `pkg/p2p` (batchscope.go: `splitBatches`; discovery.go:
  `split5`, `splitListed`, `askFollow`, `askPeerList`), `pkg/peers`
  (peers.go: `Book.add`). Tests:
  `TestBlue082BatchScopesSplitWithinTheReplyBudget`,
  `TestBlue082AddingScopesIsNotQuadratic`.

### D325. Credit series round 42: batch scopes cost only the scopes kept, a lagging node keeps a peer of a batch it lacks, and tips skip pools already walked (C22, W-49, W-50)

- **Decision:**
  - **Split and join work out no pool id they do not keep (C22).**
    `joinBatches` tells a whole batch by counts alone: the pool scopes
    here each name their batch once, so a batch is whole when as many
    are followed as it has pools (`seriesver.Holder.PoolCount`).
    `splitBatches` pages each batch with `Holder.PoolIDsAt`, at most
    4,096 ids at a time and never more than the budget left, working out
    only those and indexing none. So a batch of millions of pools costs
    what is kept from it.
  - **A peer following only a batch this node lacks is kept (W-49).**
    A batch scope in the replier's own list (follow reply, partial pong)
    whose batch is not known here is kept as a stand-in part: a pool
    scope whose pool id is the batch id, which covers no pool, so the
    peer is partial for the series instead of following nothing it can
    see, and is not dropped. The stand-in is kept out of the book and
    never listed to others. The node asks that peer for the batch by id
    (kind 4, `AskReleases`), taken as asked for and never charged; once
    the release is held, the next ping splits the batch into its pools
    and the book lists the peer for them. A listed peer's unknown batch
    scope (peer lists) is left out, as before.
  - **The hello's scope list joins before its limit (W-50).** Batches
    are joined before `wire.MaxScopeList` is checked, so a node
    following a few large batches still sends its list. The list is
    worked out once and kept for the host's life, its coverage being
    fixed (as Black noted in R39, per connection already); one not yet
    known (a pool's batch missing) is worked out again at the next hello.
  - **Tips skip pools already being walked (Black's R40 notes).** From
    a peer's verification until its tips go out (`tipDelay`), each pool
    an item of which is passed to it is noted (`peer.told`, at most
    `maxTips`); `sendTips` sends no tip for those pools. The peer is on
    that pool's chain already, and the tip would start the same walk
    again.
- **Why:**
  - C22: `PoolsOf` worked out and indexed every pool id of a batch on
    each split and join. A batch scope of 2^21 pools took 18 s and
    15.6 GB; it now takes 0.02 s (`TestABatchScopeOfMillionsOfPoolsSplitsCheaply`).
  - W-49: a node behind on releases read an honest peer's only batch
    scope as nothing and dropped it ("no scope in common"), though the
    peer held what the node needed next.
  - The race-only failure of `TestALateHostWithLittleRoomWalksWithOnePeer`
    (about 1.95 MB fetched under `-race`, limit 2.0 MB) came from tips
    starting a second walk of chains already pushed; it now fetches
    about 1.54 MB, and the same double walk was most of the catch-up's
    14% Black measured in R40.
- **On the wire:** nothing new. The kind 4 ask exists since step 6c;
  scope lists and discovery replies carry what they did.
- **Consensus:** none.
- **Tier:** `pkg/seriesver` (`PoolCount`, `PoolIDsAt`), `pkg/p2p`
  (batchscope.go: `joinBatches`, `splitBatches`, `pendingBatch`,
  `pendingOf`, `withoutPending`, `askPending`; discovery.go: `split5`,
  `peerFollows`, `ping`; rank.go: `setCategory`; peer.go: `scopeList`;
  catchup.go: `noteTold`, `sendTips`; credititems.go: `passCreditItem`).
  Tests: `TestABatchScopeOfMillionsOfPoolsSplitsCheaply`,
  `TestALaggingNodeKeepsAPeerOfABatchItLacks` (fails without the
  stand-ins).

### D326. Credit series round 42 fixes: pendingOf is linear, and peerFollows works it out before the peer lock (BLUE-083)

- **Decision:**
  - **A set lookup (RED-193, suggestion 1).** `pendingOf` puts the batch
    ids of the replier's batch scopes in a set, then walks the split
    parts once and keeps each stand-in whose pool id is in that set. The
    cost is batch scopes plus parts, not their product. The result is the
    same set as before.
  - **Outside the lock (suggestion 2).** `peerFollows` works out the
    pending set before it takes `p.mu`; only the store into `p.pols`
    stays under the lock. `ping` already ran it outside the lock.
  - **Not built:** returning the pending set from `splitBatches`. The
    set lookup is linear already and keeps `split5` as it is.
- **Why:** RED-193: `pendingOf` compared every batch scope with every
  part, with no early stop. 2,048 unknown batch scopes over 4,096 parts
  cost 66 ms per follow yes or pong on any node, and 4,000 over 65,536
  parts cost 2.2 s, held under `p.mu` in `peerFollows`. In the test,
  4,000 over 65,536 now takes 2.7 ms (2.27 s with the old loop).
- **Consensus:** None. Discovery only.
- **Tier:** `pkg/p2p` (batchscope.go: `pendingOf`; discovery.go:
  `peerFollows`). Test: `TestBlue083PendingOfIsLinear`.

### D327. Credit series round 43: a node following batches keeps no series slots, and only a pool entry holds back a tip (S6-29)

- **Decision:**
  - **Slots for batches (S6-29, G16.5).** A node that follows a batch,
    or some pools, keeps no slots at the series level. It relies on its
    pool peers for the series' batches, as the design's open question
    allowed: every pool follower reads the series' releases (D303), a
    peer sends its releases on connect and pushes each new one to every
    follower, and a batch the node lacks is asked of the peer that named
    it (D304, D325). Inside the node a batch is its pools (D323), so the
    slot code needs no batch case: each pool has its priority and backup
    slots, filled from peers whose lists name the batch.
  - **Only a pool entry holds back a tip (Black's R42 D note).** A pool
    is noted as walked for a peer whose tips are due only when a pool
    entry of it is passed to that peer (`noteTold`). A credit entry or
    a layer no longer holds back that pool's tip, which before waited
    for the next push or the chase.
- **Why:** S6-29's done test, `TestANodeWithOnlyBatchPeersFillsItsSlots`:
  a node following one batch learns two peers of that batch from a third
  peer's list, where each is named by its batch scope, fills its two
  priority and one backup slots for both pools, and takes a new batch
  from them with no series-level coverage. It passed on main as it was,
  so nothing in the slot code changed. The tips rule was wider than the
  double walk it was for (D325).
- **Consensus:** none. Slots are node policy.
- **Tier:** `pkg/p2p` (credititems.go: `passCreditItem`; catchup.go:
  `noteTold`). Tests: `TestANodeWithOnlyBatchPeersFillsItsSlots`;
  `TestALateHostWithLittleRoomWalksWithOnePeer` and
  `TestAnEmptyNodeCatchesUpFourBatches` under `-race`.

### D328. Credit series round 43: a batch travels as its own type, 84 (S6-02, part)

- **Decision:**
  - **Type 84, batch (G14.2):** `U8` mark ∥ the release's byte form.
    Mark 0 is a push, as type 14; mark 1 an answer to a credit ask of
    kind 1 or 4, as type 19 (C17, D284). Any other mark, or no release
    bytes, is malformed. The section is the release's own (its batch's
    five-field section under `scope5`, D307, else the series).
  - **Behind `credit-items` 7.** A node lists `credit-items` at version
    7 and sends a release to a peer that also lists it only as type 84,
    never as 14 or 19 (each message is turned into 84 as it is written,
    so every send path is covered). A peer below version 7 gets 14 and
    19, as before. A receiver takes 84 as the type it stands for, so
    every rule for releases (asked for, marked, walked back, scoped)
    applies unchanged.
  - **Left for S6-02:** retiring types 11 and 14 from the credit-series
    path altogether. Type 11 (entry) is the pool-wide path's, which
    still runs beside the credit path for every series; it goes when
    that path is retired, which needs its own plan (which tests port and
    which retire, BC4.6), not this round. Type 14 stays for peers below
    version 7 until there is a public tag to set a floor from.
- **Why:** G14.2 lists the batch (with its release) as its own pushed
  type. Turning the release into 84 at the writer, and back at dispatch,
  keeps one code path for batches.
- **On the wire:** a new type and a new `credit-items` version. White in
  Part D. A build at version 6 or below ignores 84 as any unknown type,
  but is never sent it.
- **Consensus:** none.
- **Tier:** `pkg/wire` (batch.go: `TypeBatch`, `EncodeBatch`,
  `DecodeBatch`, `AsBatch`, `FromBatch`, `BatchVersion`; hello.go:
  `OwnFeatures`), `pkg/p2p` (peer.go: `peer.batch84`, `writeLoop`,
  `dispatch`). Tests: `TestBatchPushStandsForARelease`, `FuzzBatch`,
  `TestABatchTravelsAsItsOwnType`.

### D329. Credit series round 44: batch-of answers name pools by number, and versions replies state weights (S6-11); the plan to retire types 11 and 14

- **Decision:**
  - **Pools named by number (G14.5).** A batch-of answer (credit ask
    kind 1) to a peer that lists `credit-items` 8 goes as type 84 mark 2:
    `U16` n ∥ n × (pool id ∥ pool number) ∥ release, one pair for each
    pool asked whose batch it is (`poolRefsOf`). The asker keeps the
    pairs (at most 256 a peer, the newest kept) and, once the batch is
    held, indexes each pool by working out the one pool id at that
    number in each held version that has it (`seriesver.IndexPoolAt`);
    a pair that does not match indexes nothing, with no offence, and the
    items that waited on an indexed pool are taken in again. So an item
    of a pool far into a large batch is routed at once, without paging
    the pool ids before it (RED-166's lazy indexing still indexes the
    rest in the background). The design's "batch replies carry the
    batch's pool ids" is built as the ids asked for, by number, not
    every id of the batch: a full list is 32 bytes a pool on the wire,
    and the asker would have to work out each id to check it anyway.
  - **Stated weights on versions replies (G14.5).** Between two nodes
    at `credit-items` 8, a batch reply to kind 3 (versions) carries,
    after each release, the replier's weight of that version from its
    batch on (`Holder.Stated`, `batchver.From`), minimal big-endian, at
    most 64 bytes. The asker takes a page's releases heaviest stated
    first (`byStated`). A stated weight orders what is fetched first; it
    never decides a selection (B1.7): each version is weighed from what
    the node holds.
  - **`credit-items` 8** is listed. Peers at 7 get mark 1 and the plain
    reply, as before.
  - **The plan to retire types 11 and 14** is written for Black
    (`docs/proposals/credit-series/retire-types-11-14.md`): 14 and 19
    wait on the owner's W-51 answer; 11 goes with the pool-wide path
    once S6-08, S6-09, S6-10 and S6-21 give the credit path what that
    path still does, with a test inventory first. Nothing of it is built.
- **Why:** S6-11's done test. `TestAPoolNamedByNumberIsIndexedAtOnce`:
  the last pool of a batch of 5,000 is indexed with one pool id worked
  out, the pools before it still not indexed, and a wrong number or id
  indexes nothing. `TestABatchOfAnswerNamesThePoolByNumber`: a node
  answers a peer at 8 with the pool's number, one at 7 plainly.
  `TestAVersionsReplyStatesWeights`, `TestAWeightedReplyIsTakenHeaviestFirst`.
- **On the wire:** a new mark of type 84, a new form of type 81, and
  `credit-items` 8. White in Part D.
- **Consensus:** none.
- **Tier:** `pkg/wire` (batch.go: `BatchAnswerPools`, `PoolRef`,
  `EncodeBatchPools`, `DecodeBatchPools`, `BatchPoolsVersion`;
  batchask.go: `BatchReply.Weights`, `EncodeFor`, `DecodeBatchReplyFor`),
  `pkg/seriesver` (`PoolNumber`, `IndexPoolAt`, `Stated`), `pkg/p2p`
  (batchask.go: `poolRefsOf`, `notePoolRefs`, `usePoolRefs`,
  `weightedReply`, `byStated`; creditask.go: `handleCreditAsk`;
  release.go; peer.go: `dispatch`). Tests as above, and `FuzzBatch`,
  `FuzzWeightedBatchReply`, `TestWeightedBatchReply`.

### D330. Credit series round 45: a dropped version stated heavier is taken again (C12.1)

- **Decision:**
  - **Taken again (C12.1, Black R44 D).** When a versions reply (D329)
    states a release heavier than this node's heaviest held version of
    that batch number (`Holder.HeaviestAt`, from batch k on), and a
    Prune dropped that release's version, the node forgets the drop
    (`Holder.Undrop`) and takes the release as the marked answer it is,
    through `AddRelease`, instead of answering it `Dropped`. Once it is
    held, the node asks the peer for its batch layers (a layers ask at
    the batch level, `wantBatchLayers`), so its own weight of the version
    can reach what the peer stated.
  - **Selection reads no stated weight (B1.7).** The version is weighed
    from what the node holds; if it is not heavier, a later Prune drops
    it again. A lying peer costs one release check and one paced ask.
  - **A pace, never a cap that ends it.** One peer's stated weights take
    at most 64 dropped versions again in an `askTTL` window
    (`retakeRoom`); the next window takes the next. No depth limit.
  - **C12.3 holds:** the retake is an answer to this node's own versions
    ask, so it is not a repeat (C15.3).
  - **Pools:** the version's pool items come as they do for any rival
    taken (pushes, tips on connect, entry asks); asking a version's pool
    histories by extension is S6-08's.
  - **Black's R44 D backlog note:** `IndexPoolAt` now works out pool ids
    outside the Holder's lock, and indexes only a version still held.
- **Why:** C12 (CREDIT-ROUND-12D): a dropped version can become the
  heavier one. If `Dropped` kept it out while peers that kept it select
  it, the nodes would disagree for good. With stated weights on the wire
  since D329, Black made C12.1 due. Test:
  `TestADroppedVersionStatedHeavierIsTakenAgain`: a node holds A, drops B
  in a Prune, a peer states B heavier and has layers on it, and the node
  ends on B; without the retake it times out on A.
- **On the wire:** nothing new (D329's forms).
- **Consensus:** none; it removes a way node memory could keep a node off
  a heavier ledger.
- **Tier:** `pkg/seriesver` (`Undrop`, `HeaviestAt`, `IndexPoolAt`),
  `pkg/p2p` (batchask.go: `handleBatchReply`, `retakeRoom`;
  layersask.go: `wantBatchLayers`; peer.go). Test as above.

### D331. Credit series round 46: a pushed dropped version starts a versions ask (C12.1b)

- **Decision:**
  - **The trigger (C12.1b, Black R45 D).** When a release a peer pushed
    is answered `Dropped` by `node.TakeRival`, the node asks that peer
    for the versions of that batch number (a batch ask of kind 3,
    `askDropped`). Peers send their releases on connect and push new
    ones, so a peer that holds a dropped version as its heavier one sends
    it, and the weights its reply states decide the retake (D330).
  - **Only pushes.** A release that answers this node's own ask (marked,
    or kept by a walk) starts nothing, so a versions reply that brings a
    dropped version not stated heavier can't start the next ask.
  - **Paced, one at a time, never ended for good.** At most one such ask
    is open or waiting per peer and batch number (`versionsWant`). It
    goes out under the ask pace (W-43) and, while the pace or the open
    asks leave no room, is tried again each `askRetry` until the peer
    leaves. Once it is answered, or `askTTL` after it was last sent, a
    later push of the same version starts another. No depth limit.
  - **Not built:** Black's optional second trigger, a batch layer on a
    dropped version. A layer pushed on a version not held is dropped as
    before.
  - **D329's asking side** (stated weights on versions replies) is now
    reached by a running node, which closes Red's R45 note.
- **Why:** with D330 alone, nothing in a running node started a versions
  ask, so a dropped version that became heavier was still answered
  `Dropped` outside the test (Black R45 D, Red R45 B).
- **Test:** `TestADroppedVersionStatedHeavierIsTakenAgain` now starts
  nothing by hand: a node holds A, drops B in a Prune, the peer pushes B
  again, the node asks for batch 1's versions, the peer states B heavier
  and sends its layers, and the node ends on B. Without the trigger it
  times out waiting for the ask. `TestPushesOfADroppedVersionOpenOneVersionsAsk`:
  four pushes of a dropped version open one versions ask.
- **On the wire:** nothing new (D329's forms).
- **Consensus:** none; it removes a way node memory could keep a node off
  a heavier ledger.
- **Tier:** `pkg/p2p` (release.go: `takeRivalOne`; batchask.go:
  `askDropped`, `tryDropped`, `doneVersions`, `handleBatchReply`;
  peer.go). Tests as above.

### D332. Credit series round 46 fixes: a version taken again on a stated weight is on probation (BLUE-084)

- **Decision:**
  - **Probation (RED-194, suggestions 1 and 2).** A dropped version taken
    again because a peer stated it heavier (D330) is on probation
    (`retakeProbe`, retakeprobe.go). While on it, it is not passed on to
    any peer: not when it is taken, and not when another peer pushes it
    (the RED-179 path), and its sender gets no first-delivery credit.
  - **Weighed after a wait.** After `retakeWait` (4×`askTTL`, two
    minutes) the node looks at its weight here (`Holder.From`). If it
    grew since the last look, the version gets another wait, so batch
    layers that are still arriving are never cut short. If it did not,
    the version is aged (`Holder.Age`, `batchver.Versions.Age`) so the
    Prune no longer spares it as just taken (C9.3), and the versions
    are pruned (`node.PruneRetaken`). The Prune keeps it only on the
    weight the node holds, as for any version: heavier after its fork
    than the selected chain, or among the `KeepVersions` heaviest.
    Otherwise it is dropped again and remembered as dropped.
  - **Passed on when borne out.** A version that stays and is now the
    heaviest held of its batch number is passed on then.
  - **C12.1 holds.** A truly heavier version is still taken again: the
    retake itself is unchanged. Once its layers are held it is heavier,
    so the Prune never drops it, and while they arrive its probation is
    extended. A version dropped again is taken again on a later stated
    weight, as before: probation paces a retake, never ends it. No depth
    limit, and no stated weight is read by selection.
  - **Bounded.** At most `retakeProbeMax` (4,096) versions are on
    probation at once; past that a stated weight takes no dropped version
    again until one is weighed (a pace, like `retakeRoom`).
  - **Not built:** suggestion 4 (charging a peer whose stated weights
    never show up). With no relay and the re-drop, a lying peer costs the
    node one release check and one paced layers ask per retake, and the
    held count comes back down on its own.
- **Why:** RED-194: with D331's trigger, a peer stating dropped versions
  heavy had all 75 of a test's dropped versions taken back in about a
  minute, passed each on to every peer, and kept them held past the next
  Prune, because a Prune spares versions taken since the last one and
  `PruneDue` waits for 64 more loose versions. In the tests, a version
  stated heavy with no layers is dropped again once its probation ends
  and reaches no other peer, even when a second peer pushes it; one whose
  layers come is selected, kept, and passed on after its probation.
- **Consensus:** None. Holding, passing on and pruning only.
- **Tier:** `pkg/p2p` (retakeprobe.go; batchask.go: `handleBatchReply`;
  release.go: `takeRivalOne`; host.go), `pkg/node` (versions.go:
  `pruneVersions`, `PruneRetaken`), `pkg/seriesver` (`From`, `Age`),
  `pkg/batchver` (`Age`). Tests:
  `TestBlue084AStatedRetakeWithNoWeightIsDroppedAgainAndNotPassedOn`,
  `TestBlue084AStatedRetakeWhoseWeightComesStaysAndIsPassedOn`.

### D333. Credit series round 47: the walk trigger (C12.1c) and probation judged alone (C23)

- **Decision:**
  - **C12.1c, the walk trigger (Black R46 D).** A release `TakeRival`
    answers `Dropped` starts the versions ask of its batch number
    (`askDropped`, D331) whether it was pushed or came as the marked
    answer of a walk or a batch-of ask. Only the release of a versions
    reply being taken starts none (`peer.inVersions`, set around its
    `handleRelease` call), since that ask's reply is what it would bring.
    So a node that pruned B while connected to a peer holding B, when
    the peer pushes B′ on B, walks B′ back, finds B `Dropped`, asks for
    batch 1's versions, and takes B and B′ on the weight it then holds.
  - **C23, probation judged alone (Black R46 D, on D332).**
    `node.PruneRetaken` no longer runs a full Prune. It ages the versions
    on probation and judges only them by Prune's keep rules
    (`Holder.PruneSome`, `batchver.PruneSome`), with no new Prune count,
    no pool pruning of other versions and the asked set kept. Versions
    taken just before keep their C9.3 grace; full Prunes stay at
    `PruneDue`.
  - **C23, a slow layers fetch.** At a probation look with no growth,
    if the version's batch layers ask to the stater is still queued
    under the pace or open (not yet stale), the wait is extended,
    doubling each time up to 64 `retakeWait`, and nothing is dropped. If
    the ask went stale with no reply from the stater, the version is
    judged, and the stater is asked for that batch's versions again
    after a wait that doubles with each such drop of the version (up to
    64 `retakeWait`; the counts are bounded at 4,096 versions and
    forgotten once one survives), so its stated weight can take it again.
    A stater that answered and brought no weight ends probation as
    before (RED-194).
  - `retakeWait` is read atomically, since a test sets it.
- **Why:** with D331 alone, a walk's marked answer that came back
  `Dropped` asked nothing until a reconnect. D332's full Prune started a
  new Prune count at times peers chose, so an honest heavier version
  could be dropped before its layers came, and a fetch slowed by the
  pace ended probation in a drop only a later push undid. All delays, but
  they must not drop a heavier version early.
- **Tests:** `TestC121cAWalkAnswerOfADroppedVersionStartsAVersionsAsk`
  (prune B while connected; the peer pushes B′'s items; B′ is the
  batch-of answer, B the walk's answer; the node ends on B′; without the
  trigger it times out waiting for the versions ask).
  `TestC23AVersionTakenJustBeforeAProbationPruneSurvivesAndIsSelected`
  (seriesver: H taken just before survives the probation's judgment and
  the next full Prune, and is selected once weighed; with a full Prune
  in its place, H is dropped). `TestC23ARetakeWhoseLayersAskWaitsOnThePaceIsNotDroppedAtTheFirstLook`
  (one ask a window: B is not dropped while its layers ask waits;
  without the extension it is). RED-194's
  `TestBlue084AStatedRetakeWithNoWeightIsDroppedAgainAndNotPassedOn` now
  has the stater answer the layers ask with none, and still drops B and
  passes nothing on.
- **On the wire:** nothing new.
- **Consensus:** none; selection still reads no stated weight.
- **Tier:** `pkg/batchver` (`PruneSome`), `pkg/seriesver` (`PruneSome`,
  `dropGoneLocked`, `keepVersions`), `pkg/node` (`PruneRetaken`),
  `pkg/p2p` (release.go: `takeRivalOne`; batchask.go: `handleBatchReply`,
  `versionsAnswer`; retakeprobe.go: `weighRetakes`, `layersPending`,
  `answered`; layersask.go: `handleLayersReply`; peer.go). Tests as above.

### D334. Credit series round 47 fixes: what one stater can hold on probation is bounded (BLUE-085)

- **Decision:**
  - **The wait binds the stater, on every path (RED-195, suggestion 1).**
    When a version is judged with the stater's layers ask left stale
    (C23, D333), the growing wait before the node asks that stater again
    is now also kept per version and stater (`retakeProbe.until`,
    `holdBack`). Until it has passed, that stater's stated weight takes
    the version again on no path: a push or a walk answer still starts
    the versions ask (C12.1b, C12.1c), but `handleBatchReply` does not
    retake the version from its reply (`room`). Another peer's stated
    weight still can, so a slow or lying stater never holds back an
    honest one. The waits are bounded at `retakeProbeMax`; once that is
    reached, waits that have passed are forgotten first.
  - **A share per stater (suggestion 3).** One stater's stated weights
    hold at most `retakeProbeMax/8` (512) versions on probation
    (`retakeProbePeer`, counted in `retakeProbe.per`); past that, its
    stated weights wait for one of its own slots. The node-wide cap
    stays at 4,096.
  - **Not built: suggestion 2** (taking a layers ask still queued after
    one wait as stale). A queued ask has not been sent, so the version's
    proof cannot have come yet. Dropping it then would break C23 ("a slow
    honest fetch must not end in a drop"). The per-stater share bounds
    what a silent stater keeps through those waits. **Suggestion 4** (a
    tracker denial) was not built either: the hold-back and the share
    already charge the silence to the stater.
  - **C12.1 and C23 hold.** Nothing here drops a version early or
    refuses one for good. The hold-back applies only to the stater that
    left its own layers ask stale, and only for a wait that grows from
    `retakeWait`. The share is a pace. A stater that sends the layers is
    never held back. No depth limit, and no stated weight is read by
    selection.
- **Why:** RED-195: the D333 backoff delayed only the node's own re-ask.
  A push started the versions ask at once, and its stated weight put the
  version back on probation right after each drop. Silence kept the
  others "slow" through doubling waits, so 53 to 68 of 75 dropped versions
  stayed held. One peer could also fill the node-wide probation cap.
- **Consensus:** None. Holding and pruning only.
- **Tier:** `pkg/p2p` (retakeprobe.go: `room`, `holdBack`, `drop`,
  `retakeProbePeer`; batchask.go: `handleBatchReply`). Tests:
  `TestBlue085WhatOneStaterHoldsOnProbationIsBounded`,
  `TestBlue085AHeldBackStaterCannotRetakeButAnotherPeerCan`,
  `TestBlue085AStaterThatLeftItsLayersAskStaleIsHeldBack`.

### D335. Credit series round 48: a retake refused by this node's bounds is asked again (C24); placing one peer at a time

- **Decision:**
  - **C24 (Black R47 D).** In `handleBatchReply`, a dropped version a
    versions reply states heavier than the heaviest held of its batch,
    refused only because this node's own bounds are full (the 4,096
    probation slots or a stater's 512, `retakeProbe.roomOr`; or the 64
    retakes one peer's stated weights may make a window,
    `retakeRoom`), is no longer lost until the peer pushes it again. The
    reply keeps the versions want of that batch number (dated ahead, so a
    push starts no second ask meanwhile) and asks the peer for those
    versions again (`versionsLater`, through `tryDropped`, under the ask
    pace) once the window ends (`retakeLeft`) or after one ask life for
    full slots (`retakeLater`), and again after each refusal: a pace,
    never an end. `doneVersions` does not end that want.
  - **RED-195 holds.** A stater held back from a version after leaving
    its layers ask stale is refused without a later ask
    (`roomOr` reports it apart from full slots).
  - **Placing one peer at a time (Black's R47 D backlog note).**
    `peerFollows` ranked the other peers, then recorded the new peer's
    standing and category in separate steps, so two peers verified at
    once each ranked the other as not placed and both took the last
    priority slot. That made `TestANodeWithOnlyBatchPeersFillsItsSlots`
    fail about 1 in 20 under `-race` and load (seen: three priority peers
    for two slots). Placing now runs under `Host.placeMu`.
  - Tests may set the probation slots, the retakes a window and the
    window (`SetRetakeBounds`), read atomically.
- **Why:** C24: 8 identities could fill the probation slots, and an
  honest stater's heavier version would then wait on a push that may not
  come. Placing: slots are a node limit, and the ranking assumed one
  placement at a time.
- **Tests:** `TestC24ARetakePastTheWindowIsAskedAgainLater` (one retake
  a window: the second dropped version stated heavier is taken after
  the window with no new push), `TestC24AHeavierVersionRefusedForFullSlotsIsTakenOnceASlotFrees`
  (one slot, held by another stater whose version brings no weight: the
  honest peer's heavier version is taken once the slot frees, no new
  push, and the node ends on it). Both fail without the change (one
  versions ask, nothing taken). RED-195's tests pass unchanged. The
  slots test passed 60 runs under `-race` with other packages' tests
  running beside it; it failed 2 in 40 before.
- **On the wire:** nothing new.
- **Consensus:** none; selection still reads no stated weight.
- **Tier:** `pkg/p2p` (batchask.go: `handleBatchReply`, `versionsLater`,
  `retakeLater`, `retakeLeft`, `retakeRoom`; retakeprobe.go: `roomOr`;
  discovery.go: `peerFollows`; host.go: `placeMu`). Tests as above.

### D336. Credit series round 48 fixes: the retake hold-back is per version and address range, other staters' layers are asked, and the share is per range (BLUE-086, C25)

- **Decision:**
  - **The hold-back is per version and address range (RED-196,
    suggestion 1; C25 (1), Black's R48 early read).** D334 kept the
    growing wait after a stale layers ask per version and stater, keyed by
    the stater's node id. A peer picks that id, so a reconnect under a new
    one skipped the wait. The wait is now kept per version and the
    stater's address range (`retakeProbe.until[{bid, rng}]`). Until it
    ends, no stated weight from that range takes the version again, on
    any path, under any node id. Peers in other ranges are not held back.
    Black's early read showed that a wait per version alone would let one
    liar that answers first keep a heavier version out of every range.
  - **A peer refused by it is asked again (C24).** `roomOr` reports how
    long the wait has left. `handleBatchReply` then asks the refused peer
    for that batch's versions once the wait ends (`versionsLater`, as for
    full slots).
  - **Other staters' layers (C25 (2)).** While a version is on probation,
    a versions reply from another peer that states it heavier is noted
    (`retakeProbe.other`, at most `retakeOthersMax`, 4). At a look where
    the stater brought no weight (slow, stale or gone), the node asks one
    of them that is still connected for the version's batch layers
    (`wantBatchLayers`) and gives one more `retakeWait` before judging or
    lengthening the wait. Each one is tried once. So a liar that answers
    first, and never sends layers, cannot end a probation while an honest
    peer has the layers. One peer per address range is noted, and none
    in the stater's own range, so ids from one range cannot fill the four.
  - **Every other stater is asked again (C25.1, Black's R48 review).** A
    peer that states the version heavier while it is on probation, noted
    or not, has its versions want kept and is asked again once the
    probation is judged (`versionsLater` after the time left, at least
    `askRetry`). If the version was dropped, that peer's reply takes it
    back (its range is not held). If the version was kept, the ask does
    nothing. Before this, a peer not noted (the four filled by fast liar
    ids) or not asked before a drop had its want ended, and the version
    waited on that peer pushing again.
  - **The share is per address range (suggestions 2 and 3).** The
    probation share (512 of 4,096) is counted by the stater's address
    range (`remoteRange`: /16 for IPv4, /32 for IPv6), not its node id.
    New ids from one range share one share. A gone stater's probations
    count against its range until each is judged.
  - **A stater that leaves unanswered.** A version judged after its
    stater left without answering its layers ask is held back for that
    range, as a stale one is, with no one to ask again.
  - **Paths covered (C25 (3)):**
    - the versions-reply retake: the held range is refused and asked
      again later, and other ranges take it at once;
    - the re-ask after the wait (`weighRetakes`' re-ask and
      `versionsLater`);
    - a stater that left;
    - a reply that arrives while the version is on probation under
      another stater (noted as another stater);
    - the probation's layers source (`wantBatchLayers` to that other
      stater).
  - **Not changed:** `retakeRoom` (64 retakes a window) stays per
    connection. The range share and the range's hold-back bound what new
    connections can do with it.
  - **C12.1, C23, C24 and C25 hold.** The retake rule is unchanged, a
    queued layers ask stays slow, every refusal by these bounds is asked
    again later, and an honest stater in another range is never held back
    by a liar. No depth limit, and no stated weight is read by selection.
- **Why:** RED-196: with a new node id every 15 s, 289 retakes and 214
  re-drops kept all 80 versions held, since neither the hold-back nor the
  share followed the peer across ids. C25: a wait per version alone
  would have let a liar keep a heavier version out while it stayed
  connected.
- **Consensus:** None. Holding and pruning only.
- **Tier:** `pkg/p2p` (retakeprobe.go: `until`, `holdBack`, `roomOr`,
  `other`, `per`, `probeRetake`, `weighRetakes`; batchask.go:
  `handleBatchReply`). Tests:
  - `TestBlue086ALiarFirstCannotKeepAHeavierVersionOut`
  - `TestBlue086AHeldBackVersionWaitsForEveryStaterAndIsAskedAgain`
  - `TestBlue086AStaterThatLeftLeavesTheVersionHeldBack`
  - `TestBlue085WhatOneStaterHoldsOnProbationIsBounded` (now by range)

  `TestBlue085AHeldBackStaterCannotRetakeButAnotherPeerCan` is removed;
  the unit test covers another range not being held back.

### D337. Credit series round 49: a later page no longer ends a kept re-ask (C24.1); credit items in parts (S6-13)

- **Decision:**
  - **A kept re-ask survives a later page (C24.1, Black's R48 review).**
    A versions reply can come in pages. When page 1 refused a retake by
    this node's bounds, `versionsLater` kept the peer's versions want,
    dated when the bounds have room. A page 2 that refused nothing then
    ended the ask with `doneVersions`, which deleted that want. If the
    ask pace was full when the timer fired, `tryDropped` found no want
    and no retry was left, so the heavier version waited on the peer
    pushing again. Now `doneVersions` keeps a want dated in the future,
    and `versionsLater` keeps a sooner one already set (a later page's
    other-stater re-ask, C25.1, no longer pushes it out by minutes).
  - **Credit items in parts (S6-13, G14.7, HD 4.2; WIRE CHANGE).** No
    series parameter bounds a credit entry or a pool entry below
    `MaxFrame`, and on the credit-series path each item travels as its
    own message, so a legal item over one frame could not be sent at
    all. Such an item now goes as type 85, `U8` kind (15 or 16) ∥ `U64`
    total ∥ `U64` offset ∥ data, with the item's own header, in parts of
    at most `PartsOver` data bytes (by default, what one frame holds).
    - **Who.** Only between two nodes that list `credit-items` at
      version 9 (`wire.CreditPartsVersion`). A peer at 8 or below is
      sent items whole, as before, and a part from it is malformed.
    - **Back to back.** The write loop writes an item's parts one after
      another, so nothing comes between them, and a cut is only ever
      between whole items. The receiver joins them and dispatches the
      item as if it had come whole, budgeted once as that item. Any
      other message before the last part, a first part not at 0, a part
      that does not start where the last ended, or one naming another
      kind, total, section, request id or batch, is refused and the
      sender dropped.
    - **What it holds.** Only the bytes that have come, never what total
      declares (RED-100), and no cap on total (no legal item unsendable,
      D117). Up to one frame's worth is held in memory; past that the
      parts go to a file in the parts directory (`Config.PartsDir`, by
      default the system's temporary directory), with
      the same disk reserve as a requested large entry's parts
      (`partsRoom`, RED-022, D123). When that disk is down to its
      reserve the item is let go: its later parts are still checked, not
      kept, and it is not taken. That is no offence of the sender's, as
      the disk is this node's own; the item comes again on its next push
      or ask. The file goes once the item is taken, let go, or the peer
      leaves.
    - **Order.** Unchanged: a pool entry still goes after the credit
      entries it names (D288). The step 6 list's "a pool entry followed
      by its credit entries" is read as each item kept whole and in
      order, which this keeps.
    - **Bounds rechecked.** A part's frame is at most `PartsOver` +
      17 + its header, below `MaxFrame`, since `PartsOver` is at most
      `maxWhole`. `MaxHelloFrame` is not touched (the hello lists one
      more feature version, not a new feature).
  - The done test's "a chunk boundary inside an item is refused" is met
    as "a part that does not follow its item is refused": with parts
    sent back to back, a boundary inside an item is a part out of place.
- **Why:** C24.1: a heavier version refused by full bounds could be lost
  until the peer pushed again. S6-13: without parts a legal item over
  16 MiB could not cross the credit path, which would make a heavier
  ledger unsendable.
- **Consensus:** None. The item's bytes, hash and checks are unchanged;
  parts are transport only.
- **Tier:** `pkg/p2p` (batchask.go: `doneVersions`, `versionsLater`;
  creditpart.go: `partsPer`, `joinPart`, `keepPart`; peer.go:
  `writeLoop`, `readLoop`), `pkg/wire` (creditpart.go, hello.go:
  `OwnFeatures` lists `credit-items` 9). Tests:
  - `TestC241ARefusalOnAnEarlierPageIsStillAskedAgainOnceThePaceHasRoom`
  - `TestS613ItemsTooLargeForAFrameCrossInParts`
  - `TestS613APartThatDoesNotFollowItsItemIsRefused`
  - `TestS613PartsPastMemoryGoToDiskAndAFullDiskLetsTheItemGo`
  - `TestCreditPartsJoinToTheItem`, `TestCreditPartRefused`,
    `FuzzCreditPart`

### D338. Credit series round 49 fixes: items in parts are charged as they come, bounded apart from fetches with one large join per range taking turns, on disk only from a verified peer, with a minimum rate that halves per cut, and a pushed one let go for room is sent again (BLUE-087, C26, C27, C27.1)

- **Decision:**
  - **Charged as they come, with back-pressure (RED-197, suggestion 1;
    C26 (4); C27 (3)).** Each type 85 part but the last is charged to its
    sender's entry budget as it arrives, and the whole item as before, so
    an item of k parts costs k. A part that finds the budget spent waits
    (the read loop polls for room in it), and the last part waits too, so
    the whole item finds room at dispatch. An item is never let go for its
    sender's budget, and the wait does not count against the sender's
    rate.
  - **Verified peers only on disk (suggestion 2).** A part from a peer
    not verified for the item's section, and not answering this node's
    open ask, is held in memory only; past that the item is let go.
    Whole items from such a peer are taken as before.
  - **Bounds on how many, not how large (suggestion 3; C26 (5); C27 (1),
    (2)).** What pushed joins hold, in memory and on disk, counts against
    `Config.PartsPushed` (0: 1 GiB, at least 64 MiB), and one address
    range at most an eighth of it (at least two joins in memory). A
    verified peer's join past those takes its address range's over-share
    slot if it is free, and is then bounded only by the disk's reserve
    (D123); while the slot is held, another over-share join from that
    range is let go and its peer noted (below).
  - **Turns, and the biggest goes first (C27.1, Black's review).** The
    over-share joins of different ranges read in turns: a join not on
    its turn waits before its next part is kept (back-pressure, not
    counted against its rate), and the turn passes after a slice (2 s,
    shorter when many wait, so none waits past about 20 s). So each makes
    progress and none waits on another's total: a liar trickling an
    endless item holds only its own range's turn. When a join finds the
    disk at its reserve, the join whose range holds the most disk is told
    to let go (at its next part, or while it waits its turn) and noted,
    and the join that needs the room waits for it (up to 30 s); only if
    it is itself that join is it let go. A part answering this node's open
    entry ask (its request id is an ask kept for that kind) never counts
    against these bounds. What all joins hold in memory counts against
    `Config.PartsMemory` (0: 256 MiB, at least 16 MiB); past it a
    verified peer's parts go to disk. No item size is refused (D117).
  - **A minimum rate that halves per cut (suggestion 4; C26 (4); C27
    (4)).** While an item's parts come in, the read deadline keeps it at
    `Config.PartsMinRate` on average after a grace of 30 s (0: 16 KiB/s,
    held to 1 KiB/s..1 MiB/s), not counting this node's own pauses (its
    budget waits and disk writes). A slower item ends its connection, with
    no offence. Each such cut of an item (its kind and total, from the
    same sender address) halves the rate its next try needs and doubles
    the grace, at most ten times, so a sender that keeps going finishes.
  - **Sent again after a let-go (C26 (2), (3); C27 (5)).** A pushed item
    (no request id) from a verified peer that is let go for want of room
    (the disk at its reserve, a bound full, the slot held) or cut for its
    rate notes the peer. Once the disk has a frame above its reserve,
    `PartsPushed` a frame's room (or a share's, if less) and the slot is
    free (looked at every 5 s, and when the slot frees), the node closes
    that connection if it is still open, with no offence, and dials the
    peer again: at its address if it dialed this node, or at the contact
    it gave if it was inbound. The reconnect's catch-up (D318) sends each
    pool's tip again. The wire has no ask for a section's tips; one would
    be a wire change (White).
  - **An answer let go (C26 (1), (3)).** An item with a request id is
    never dispatched, so its ask is not marked answered and no want is
    cleared: the ask times out and is asked again as before.
- **Why:** before this, parts were joined before `dispatch`, so they
  were never charged, rate limited or checked for verification, and an
  endless item could fill the disk to the reserve the node's own fetches
  need, then be let go with no cost to its sender. Black's review (C27)
  showed that bounding pushed joins by size kept large legal items out for
  good; the bounds now limit how many large joins run at once.
- **Not changed:** no size cap on an item (D117). No consensus change.

### D339. Credit series round 50: the slowest join goes first at the reserve (C27.2); items too large for a frame left out for older peers (W-53); parts never flagged for the budget (W-54); the parts limits in node.json; extension asks (S6-08)

- **Decision:**
  - **At the reserve the slowest join on disk goes first (C27.2,
    Black's R49 review).** D338 let go the join holding the most disk in
    the range holding the most. Several liar ranges, each holding less
    than an honest join's partial file, kept the honest join that one,
    so it was let go every time while they trickled at the least rate.
    Now the join on disk with the lowest average rate goes first: the
    bytes taken over the time since its first part, less this node's own
    pauses (waiting for its turn, its budget or the disk), with ties to
    the one holding the most disk (`slowest`, `joinRate`; `partJoin.seen`
    and `idle`, kept under `partJoins.mu`). A trickling liar, from any
    number of ranges, goes before an item sent at the link's speed,
    whatever disk each holds. A fast liar that fills the disk and then
    trickles falls behind as its average drops. Of two honest items that
    do not both fit, the faster finishes and the other is sent again on
    its peer's reconnect (D338). Answers are as before.
  - **An item too large for a frame is left out for a peer below
    `credit-items` 9 (W-53, White's R49 review).** Before, the write
    loop wrote it whole, the frame write failed and the link closed. Now
    a credit or pool entry whose frame would pass `MaxFrame` is left out
    for that peer, with one log line a connection; the link stays. It
    cannot reach that peer in any form, so nothing is lost by it.
  - **Parts wait for the budget with no offence (W-54, White's R49
    review).** A part waited until the window had room and was then
    charged through `Tracker.Budget`, so two reads of the same address
    could both see room and one be flagged `OverBudget`. A part is now
    charged with `Tracker.Charge`, which spends one unit when there is
    room and otherwise spends and flags nothing; the read waits and
    tries again. The charge is kept, so a flood is bounded as before.
    The whole item is charged at dispatch, as before (the last part
    waits for room for it).
  - **The parts limits are node.json settings (White's R49 note).**
    `p2p.parts_pushed_mib` (64 to 1,048,576, default 1,024),
    `p2p.parts_memory_mib` (16 to 65,536, default 256) and
    `p2p.parts_min_rate_kib` (1 to 1,024, default 16) set
    `Config.PartsPushed`, `PartsMemory` and `PartsMinRate`. A node on a
    slow link can lower the least rate. They bound how many large items
    come at once and how slowly, never an item's size (D117).
  - **Extension asks (S6-08, G14.3, HD 5.1, 5.2, 5.6; WIRE CHANGE).**
    Between nodes at `credit-items` 10 (`wire.ExtensionVersion`):
    - **The ask, type 86:** `U8` variant ∥ pool id ∥ anchor ∥ `U16`
      limit ∥ the weight to beat (`VarBytes`, big-endian, no leading
      zero). The anchor is a pool entry the asker holds, or the pool
      root for the whole history (the full history request). The weight
      to beat is the asker's own computed weight of its selected
      history of the pool. Variants: 0 pool entries only, 1 with the
      credit entries each lists, 2 those and the layers held on the pool
      entry, its credit entries and their transactions (up to one layers
      reply's worth a target; more by a layers ask, S6-06).
    - **The answer:** the pool entries after the anchor in the peer's
      selected history, oldest first, as chain answers with the ask's
      request id (credit entries before the pool entry that lists them,
      D288; layers after it, type 17), at most 64 pool entries, 4,096
      items and 4 MiB; then the reply, type 87: `U8` status ∥ `U8` more
      ∥ pool id ∥ anchor ∥ last ∥ the stated weight. Status 0 the
      extension (last names the last pool entry sent), 1 nothing
      heavier, 2 heavier but not from this entry, 3 not held. An
      unknown status is read as not held. The peer answers with entries
      only when its selected history is heavier than the weight to beat
      (HD 5.1), from its selected history only (HD 3).
    - **The asker** (`Host.Extend`) asks from its own leading pool entry
      of the pool, and asks again from the last pool entry sent while
      the reply says more, so a history of any length comes a page at a
      time (no depth limits). After "heavier, not from this entry" it
      steps back: it asks again from the pool entry before the anchor,
      until the peer answers with an extension; the pool root is on
      every history, so the steps end there at the latest (HD 5.2). It switches only on the weight
      it computes from what it takes.
    - **Requested data:** what an extension brings is taken as a chain
      answer is: uncharged, not passed on, not rewarded (G15.2, FW 8),
      and not dropped for the entry budget at dispatch, at most 4,096
      items an ask; past that they are pushes. The first reply to an
      ask this node opened is free; another is charged as a request.
      Extension asks go under the ask pace (W-43), at most 64 open to a
      peer, each forgotten after `askTTL`.
    - **Serving cost:** `poolhist.Pool.After` walks the selected
      history's branches, so an ask costs their number plus what it
      sends, never the history's length before the anchor.
    - **Not yet:** when a node asks on its own. `Extend` is called by
      the node's code for a pool and peer; the regular check from the
      leading pool entry, and catch-up moving from the chain before an
      entry (D288) to extension asks, go with the hash chain request
      (HD 5.3) and S6-09, as node policy (HD 5.8: how often, step back
      or hash chain first). Catch-up today is unchanged.
- **Why:** C27.2: liars from many ranges could keep an honest large
  item out. W-53, W-54: an honest link or sender should not be dropped
  or flagged for an item's size. The settings: limits an operator can
  set, with floors and ceilings. S6-08: the history requests of the
  design (HD 5.1 to 5.6), so a node can take a pool's history forward
  from what it holds, find a fork by stepping back, and take a whole
  history from the root, a page at a time.
- **Consensus:** None. Transport, holding and peer policy only. No
  depth limit; a stated weight decides only whether a peer sends.
- **Tier:** `pkg/p2p` (creditpart.go: `slowest`, `joinRate`, `joinPart`,
  `frameLimit`; peer.go: `writeLoop`, `dispatch`, `handle`;
  extension.go; creditask.go: `chainAnswer`; credititems.go; policy.go),
  `pkg/tracking` (`Charge`), `pkg/nodepolicy` (three bounds),
  `pkg/wire` (extension.go, hello.go: `OwnFeatures` lists
  `credit-items` 10), `pkg/poolhist` (`After`), `pkg/creditpool`
  (`Extension`). Tests:
  - `TestC272AtTheReserveTheSlowestJoinGoesFirst` (fails on D338's rule)
  - `TestW53AnItemTooLargeForAFrameIsLeftOutForAPeerBelowTheVersion`
    (fails without the change)
  - `TestW54PartsPastTheBudgetEarnNoOffence`, `TestChargeNeverFlags`
    (the race W-54 names did not show in runs before the change; the
    test guards the behaviour)
  - `TestFromPolicy`, `TestSetLimits` (the three settings)
  - `TestAfterGivesTheSelectedHistory`
  - `TestS608AnExtensionIsServedAPageAtATime` (each variant, pages of
    8 and 1, and the three other statuses)
  - `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory` (one ask
    for the step back and one a page, at pages of 8 and 1)
  - `TestExtensionForms`, `FuzzExtension`

### D340. Credit series round 51: an extension page always sends its first pool entry (C28); an unknown extension variant is "not held" (W-55); weight and top K requests, unanswered extension asks asked again, step back doubling (S6-09); stated entry weights on credit items (S6-10)

- **Decision:**
  - **A page's first pool entry and its credit entries always go (C28,
    Black's R50 review).** For variants 1 and 2 the credit entries went
    before their pool entry under the item and byte caps. When they
    filled the caps on a page's first pool entry, the pool entry was
    left out, yet the reply named it as last with more set, so the asker
    asked on from a pool entry it did not hold and the history had a
    gap. Now:
    - the first pool entry of a page and its credit entries go whatever
      the caps, as one item over a bound goes alone (D117); only its
      layers (variant 2) may stop short, and those can be asked for
      (S6-06);
    - the reply's last names only a pool entry that was sent; a later
      pool entry that does not fit waits for the next ask, as before;
    - the asker pages on from last only once it holds that pool entry.
      Otherwise paging that peer for the pool stops there (counted),
      left to the next check.
  - **An unknown extension variant is answered "not held" (W-55,
    White's R50 review).** `DecodeExtensionAsk` read a variant above 2
    as malformed, an offence. Batch and layers asks answer an unknown
    kind or level empty with no offence (D311), so now an unknown
    variant decodes, and the ask is answered status 3 (not held) with no
    stated weight and no offence. A later version can add a variant.
  - **Weight and top K requests (S6-09, G14.3, HD 5.10, 5.11; WIRE
    CHANGE).** Between nodes at `credit-items` 11
    (`wire.WeightAskVersion`):
    - **The ask, type 88:** `U8` k ∥ pool id. With k 0 it is the weight
      check (HD 5.11); above 0 it also asks for top K (HD 5.10).
    - **The reply, type 89:** `U8` status ∥ pool id ∥ the stated weight
      (the replier's own computed weight of its selected history) ∥ `U8`
      n ∥ n × (tip ∥ weight). The tips are the last pool entries of up
      to min(k, `p2p.top_k`, 64) of its inactive histories, heaviest
      first, each with the replier's computed weight of that history,
      never its selected tip. Status 0 held, 1 not held; an unknown
      status is read as not held. More than 64 tips, or a weight with a
      leading zero, is malformed.
    - **Top K is off by default.** `p2p.top_k` (1 to 64; 0 or left out:
      off) sets how many inactive histories a node lists. A node with it
      off still answers the weight, with no tips. It is node policy and
      never decides what is selected (HD 5.10).
    - **The asker** (`Host.Weigh`) acts on the reply as node policy:
      - When the stated weight is above its own, it asks the peer for an
        extension from its own leading pool entry (chasing a stated
        weight, HD 6), stepping back if it must.
      - It asks the peer by hash for each listed tip it does not hold
        whose stated weight is above its own, in the order listed.
        So K orders what is fetched; the peer's selected history, which
        no top K lists, is still taken by extension or step back, and
        the node selects on the weight it computes (TE 5.3).
      - A reply whose tips contradict themselves (not heaviest first, a
        repeat, the zero hash, a tip heavier than the stated weight, or
        more than k) has its tips ignored and counted; it costs no
        offence.
      - **The weight check:** at the peer's next weight reply for the
        pool, each tip it listed before that the node now holds is
        weighed. A tip stated heavier than its entries weigh here is
        counted and logged, never an offence, as the node may lack
        layers the peer holds (HD 8: what to do about it is policy).
  - **Unanswered extension asks are asked again (S6-09, Red's notes in
    Black's R50 review).** An extension ask whose reply has not come
    within `askTTL`, dropped on the way or never sent, is asked again
    from the same anchor, twice at most; then it is forgotten, and
    paging that peer for the pool is left to the next check.
  - **A step back goes twice as far each time (S6-09, Red's notes).**
    After "heavier, not from this entry" the next ask is 1 pool entry
    back, then 2, then 4, and so on, never capped, to the pool root at
    most. The fork is found in about log2 of its depth round trips. An
    answer from before the fork resends at most as many pool entries as
    the fork is deep; those are known here and cost nothing (`Known`).
  - **Stated entry weights on credit items (S6-10, G14.4, HD 3; WIRE
    CHANGE).** Between nodes that both list `entry-weights` 2
    (`wire.CreditStatVersion`; a node with `p2p.no_entry_weights` lists
    none):
    - **Type 90, the stated item:** `U8` item type (15 or 16) ∥ the
      D211 entry stat (the weight ∥ `U32` Total) ∥ the item's own body,
      with the item's own header (section, request id). A credit or pool
      entry this node writes to the peer whole, pushed or in an answer,
      goes so when it holds the entry; one in parts (type 85) goes with
      no stat. The figures are its own: own(m) or own(p) of the entry
      from its tally, and Total, how many layers those count. They are
      never part of any hash.
    - **One frame, not two.** A first build sent the stat as a frame of
      its own before each item. The catch-up tests over a slow link
      (ORANGE-080, ORANGE-081) then fetched the chain almost twice (2.6
      MB, not 1.44), as every item cost two frames. Carried in the
      item's own frame, it adds about 15 bytes an item and those tests
      pass as before.
    - **The receiver** unwraps the item in dispatch, takes it as its own
      type, and keeps the stat, at most 4,096 a peer, each for a minute,
      charging nothing for it. Its cheap checks (CH 4.2):
      - no figure below Total × the minimum layer weight (on arrival);
      - a pool entry's figure at least the sum of the figures the same
        peer stated for its credit entries (when the pool entry
        arrives).
      A stat that fails is dropped, with the pool entry's credit
      entries' stats, and counted. It costs no offence (HD 8: node
      policy).
    - **What a stat does:** nothing yet beyond `StatedEntryWeight`,
      which later steps read to order their asks (S6-21). A stat never
      decides a verdict and is never added to a weight (B1.7).
- **Why:** C28 and W-55: an extension must never leave a gap, and a
  version mismatch must not cost an offence. S6-09: the optional
  requests of the design (HD 5.10, 5.11) and the S6-09 paths Black
  listed, so a node can learn a peer is heavier and take its history
  without trusting what it says. S6-10: the hints the chase per level
  (S6-21) will order its asks by, checked cheaply and never counted.
- **Not yet:**
  - **The node asking on its own.** `Weigh` and `Extend` are called
    for a pool and a peer; when the node calls them by itself (the
    regular check, catch-up by extension) is node policy left for
    S6-21's chase.
  - **Black's fallback note.** When a peer answers "nothing heavier"
    with a stated weight near the node's own, the two may differ only in
    layers on their shared prefix (HD 5.1). The fallback (whole-history
    comparison, prefix layer differences) goes with S6-21, which chases
    layers per level.
  - **Hash-only answers.** Credit-path answers that name an entry by
    hash alone (the extension reply's last) carry no stat; only items
    sent in full do.
- **Consensus:** None. Requests, hints and peer policy only. Nothing
  stated is counted; no depth limit; the step back is never capped.
- **Tier:** `pkg/p2p` (extension.go: `handleExtensionAsk`,
  `handleExtensionReply`, `retryExtAsks`; weightask.go; peer.go:
  `writeLoop`, `dispatch`, `handle`; credititems.go; creditask.go:
  `askLoop`; policy.go), `pkg/wire` (weightask.go, extension.go,
  hello.go: `OwnFeatures` lists `credit-items` 11 and `entry-weights`
  2), `pkg/poolhist` (`TopK`, `Stat`), `pkg/creditpool` (`TopK`,
  `PoolStat`, `CreditStat`, `WeightOf`), `pkg/tally` (`OwnPoolStat`,
  `OwnCreditStat`), `pkg/nodepolicy` (`p2p.top_k`). Tests:
  - `TestC28AFirstPoolEntryGoesWithItsCreditEntriesWhateverTheCaps`
    (item and byte caps; fails on the old code)
  - `TestC28AnAskerPagesOnlyFromALastPoolEntryItHolds` (fails without
    the check)
  - `TestS608AnExtensionIsServedAPageAtATime` (now also an unknown
    variant: not held, no offence), `TestExtensionForms`
  - `TestS609AWeightAskIsAnsweredWithTheWeightAndTopKOnlyWhenOn`
  - `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected`
  - `TestS609AStatedWeightIsCheckedAgainstTheEntriesSent`
  - `TestS609AnUnansweredExtensionAskIsAskedAgain`
  - `TestS609AStepBackGoesTwiceAsFarEachTime` (5 asks for a fork 9
    deep; 10 one step at a time)
  - `TestS610CreditItemsComeWithTheirStatedEntryWeights`
  - `TestS610AStatedFigureNeverChangesAVerdictOrAWeight`
  - `TestWeightAskForms`, `FuzzWeightAsk`, `TestLimitsSet` and the
    other bound tests

### D341. Credit series round 51 fixes: a stated entry weight is kept only past its item's gate, and the oldest goes first with no scan (BLUE-088)

- **Decision:**
  - **Kept only past the item's gate (RED-198, suggestion 2).** `dispatch`
    unwraps a type 90 stated item to its credit or pool entry and keeps
    only its stat aside. The item then goes through the gate it would
    have alone (the type checks, and the item's budget, `Within`, unless
    it answers an open extension ask), and the stat goes with it to the
    inbox (`job.stat`). The stat is checked and kept (`keepStatedItem`)
    only once the item is taken (`takeCreditItemFree`) for a pool this
    node holds (its result is not `Unknown`), and only from a peer
    verified for the item's section. It uses the hash worked out for the
    item, so a stat costs no decode, hash or lookup of its own, and the
    read loop does nothing for it past the unwrap. A pool entry's
    `checkPoolStat` runs there too, after its own stat is kept. An item
    kept to be taken again later (waiting on its batch, or for the chase)
    keeps no stat: a hint only.
  - **Not on the read loop (Black, #706).** A first cut kept the stat in
    `dispatch` and looked the pool up there (`Versions`, `BatchOf`): the
    holder's lock on every peer's read loop slowed a late host's walk
    under the race detector enough that
    `TestALateHostLeavesASlowPeerForAQuickerOne` went past its 2 MB bound
    in 18 of 20 runs (3 of 20 on `main`). Kept in the worker, the
    measured bytes match `main`.
  - **The oldest goes first, with no scan (suggestion 1).** A peer's stats
    are kept in arrival order beside the map (`peer.statQ`). At `maxStats`
    the oldest is looked at once: past `statTTL` it goes for the new stat,
    else the new one is not kept. Keys left by stats dropped or noted
    again are skipped at the front and compacted once they are as many
    again as the stats. Before, a full map was scanned on every new stat.
- **Why:** type 90 was noted before any budget or verification, and a
  full map cost a scan of 4,096 stats per frame, so unverified peers could
  keep a core each busy for free.
- **Not changed:** a stated weight is never counted and never changes a
  verdict or a weight (B1.7). No consensus change.


### D342. Credit series round 52: the regular check of credit-series pools, a chase per peer and pool that nothing ends but catching up (S6-21, C29); RED-199; the near fallback; a stat that would pass one frame goes plain (W-56); a slow peer's late answer is not a push

- **Decision:**
  - **The regular check (S6-21, C29, Black's R51 review).** Each round of
    the weight check (`checkLoop`, every `p2p.check_seconds`) also runs
    `creditCheck` (`pkg/p2p/creditcheck.go`):
    - it weighs (type 88, k 4) the pools this node holds a tip of, of the
      peers that answer weight asks, at most 64 asks a round, pools and
      peers taken in rotation, so every pool is asked of every such peer
      in turn however many there are;
    - for each peer and pool where the peer stated a weight above this
      node's computed weight it keeps a chase (`ccStated`). The weight
      reply that starts the chase asks for an extension at once; each
      time the chase is due it asks again from this node's own leading
      pool entry and then waits twice as long, up to 64 checks; a page
      that brings the pool entry it names resets the wait to one check
      (`ccProgress`);
    - a chase ends only when this node's computed weight reaches what the
      peer stated, or the peer goes. Retries spent (D340's two), a last
      pool entry not held at the reply, a step back that meets a pool
      entry not held, a page naming a pool entry it did not bring, or top
      K tips not delivered stop only that ask; the chase asks again when
      next due. So the two-retry bound is safe: no ask's failure is final.
    - At most 4,096 chases are kept, over all peers; past that a weight
      reply above this node's own still asks for an extension at once.
  - **A liar costs only paced asks.** Each (peer, pool) has its own chase
    and the round's asks are shared out in rotation, so a peer stating a
    weight it cannot show is asked at most once per due chase, with the
    wait doubling, and never blocks another peer's chase or weighing.
    The node selects only on the weight it computes (TE 5.3).
  - **RED-199: a page names only what it brought.** An extension page
    that names as `Last` a pool entry it did not send (not the last pool
    entry taken from that answer, `extraLast`) stops paging that peer for
    the pool (counted), left to the chase; and the first pool entry of an
    extension answer must build on the ask's anchor, or it is a push,
    charged as any (`chainAnswer`). So a peer alternating `Last`s cannot
    keep this node paging.
  - **The near fallback (Black's R50 note, C3/C12.1/C13.2 groundwork).**
    When a peer answers an extension ask "not heavier" while its last
    stated weight is within a sixteenth of this node's own and not equal
    to it (`ccNear`), the node asks once more, at most once per check per
    (peer, pool), with a zero beat and no step back: what the peer holds
    past this node's tip is fetched even when the peer's own figure is
    not above this node's.
  - **W-56 (White's R51 review).** `writeLoop` sized only the plain item
    before wrapping it as a type 90 stated item. An item the stat would
    take past one frame now goes plain, with no stat, and is counted
    (`statedPlain`); the link stays.
  - **A slow peer's late answer is not a push (C18.1, ORANGE-080).** When
    an entry asked of one peer comes from another, the asks of the others
    for it are dropped (`takeOthersWaiting`). What the slower peer sends
    after, under that ask's request id, within `askTTL`, was taken as a
    push: an item held already as requested data from the quicker peer
    was passed on to every peer as "pushed" (C18.1), and others were
    charged as repeats. Those items are now a late answer
    (`peer.late`, `lateAnswer`): never charged, never passed on, and,
    when new, withheld as requested data is. At most 64 items an ask
    (`askReleases`, as a chain answer) are so; past that, they are
    pushes, charged as any. This was the cause of
    `TestALateHostLeavesASlowPeerForAQuickerOne` going past its 2 MB
    bound under the race detector (about 290 KB of the late host's own
    uploads in the failing runs, Blue #706): 1 pass in 6 before, 6 of 6
    after; the bound is unchanged.
- **Also (White's R51 notes):** wire.md says that new fields of types 88
  and 89 need `credit-items` 12; a weight reply's tips carry no layer
  count, by design: they only order what is fetched, and the entries
  fetched are counted in full. The W-51 freeze-list floors are
  `credit-items` 11 and `entry-weights` 2.
- **Left of S6-21:** C3 (an unfollowed pool's weight counted through the
  claim chase), C12.1 (a dropped version stated heavier taken again) and
  C13.2 (a rival heavier only through an unfollowed pool selected), for
  R53 with S6-02's rest.
- **Not changed:** no wire change, no new type or feature version, no
  consensus change. Stated weights still only order asks.
- **Tests:**
  - `TestC29ARegularCheckOutlastsDroppedReplies` (replies dropped past
    both retries; the regular check takes the heavier history with no
    new push; the chase skipped, it times out)
  - `TestC29ALiarAlternatingLastsDoesNotBlockAnHonestPeer`
  - `TestW56AnItemItsStatWouldTakePastAFrameGoesPlain`
  - `TestS610ItemsAndAsksOnlyAtTheirVersions` (no weight ask to a peer
    below `credit-items` 11; a type 90 from a peer not at
    `entry-weights` 2 ignored, no offence, link kept)
  - `TestD342ASlowPeersLateAnswerIsNotPassedOn` (fails with `late`
    off)

### D343. Credit series round 52 fixes: a paging never asks from the same anchor twice, only new pool entries reset a chase's wait, and the chase table is shared by address range (BLUE-089)

- **Decision:**
  - **One anchor once a paging (RED-200).** An extension ask's paging
    (`extAsk.anchors`, shared by its asks) remembers each anchor it
    asked from. `handleExtensionReply` follows `More` to `Last` only if
    `Last` is not one of them, besides being held and the last pool
    entry this answer brought (RED-199). A peer that answers "not from"
    at the tip, then re-sends the held tip from the entry before with
    `More`, ends the paging at that page; the chase asks again when next
    due. An honest paging goes on from an entry further on each time,
    held or new, so a heavier history is still reached in one paging,
    however many pool entries it re-sends that this node holds.
  - **Only new pool entries are progress (RED-200, C30).** A pool entry
    of an answer taken new here (`taken`, in `takeCreditItemFree`) marks
    its ask (`extAsk.fresh`, `peer.extFresh`). `ccProgress` resets the
    chase's wait only for a page that brought its `Last` and a pool entry
    new here; a page of held entries leaves the wait doubling.
  - **The chase table shared by address range (RED-201, C30).** The
    peers of one address range (`peers.Range`) keep at most
    `ccMax/ccRangeShare` (4096/8 = 512) chases (`creditChecks.per`,
    `ccState.rng`). With the table full, a new chase takes the place of
    the chase due last of the range holding the most, if that range
    holds more than the new chase's would with it (`ccEvictLocked`);
    else it gets its one ask now, as before, and is not kept.
  - **Due chases in turn by peer (C30).** `ccDue` takes the chases due
    one peer at a time, each peer's oldest due first, from a peer that
    moves on each round, up to `ccPerRound`: one peer's chases cannot
    take a round's slots.
  - **Each pool weighed once (C30).** The weigh rotation lists each held
    pool once, however many tips of it the node holds.
- **Why:** RED-200: the RED-199 fix counted a held pool entry as brought,
  and a step back starts afresh after each page, so a liar could keep a
  chase paging at the ask pace forever, resetting its wait. RED-201: the
  4,096 chases were node-wide, so one peer stating heavier on every pool
  could take them all and most of each round's due slots.
- **Not changed:** no wire change, no consensus change, no depth limit.
  Stated weights still only order asks, and the node selects only on the
  weight it computes. A chase still ends only on catch-up or when its
  peer goes.
- **Tests:**
  - `TestBlue089AHeldTipResentFromBeforeEndsThePaging` (asks at most
    2×(2+log2 checks); fails with the anchors check off, 239 asks in 15
    checks, or with a held page counted as progress, 18)
  - `TestBlue089ChasesAreSharedByRangeAndDueInTurn` (internal; fails with
    no range share, no eviction, or due chases taken a peer at a time to
    the end)

### D344. Credit series round 53: every pool of rival versions is weighed and fetched, held or followed or not (C13.2, C3); the order-independence test; the reserve compares recent rates and not a join's own wait (C27.2); retiring type 11 waits on the credit-path builder (S6-02)

- **Decision:**
  - **Pools of rival versions (C13.2, C3; Q8 with B1.2).** The regular
    check (D342) weighed only pools this node holds a tip of. A node that
    follows some pools is pushed nothing of the others (scope lists,
    D314), and catch-up tips go only for pools a peer's list covers
    (D318). So a rival version heavier only through a pool the node does
    not follow was never seen. Now, while some batch number is held in
    more than one version (`contestedVersions`), each check's rotation
    also weighs every pool of each held version from the first such
    number on, on every branch, held or not, followed or not (pool ids by
    `Holder.PoolIDs`, which indexes them, at most 65,536 a round beyond
    the pools with a tip). A pool stated heavier than this node's own is
    chased as any (D342, D343), from this node's leading pool entry or,
    holding none, from the pool root (`chaseAnchor`), and fetched whole:
    each entry is checked and counted as any, layers asked for each
    target it makes held (S6-06). The node selects on the weight it
    computes. While no batch number has rivals nothing more is weighed:
    a version's weight decides only between versions (Q8).
  - **C3 on the credit path.** The pool-wide claim check verified claims
    a page at a time. On the credit path a heavier history's entries are
    fetched, all of them: paged with no cap (D339), each page asked again
    while the chase lasts (C29), so no entry hash that makes a history
    heavier is left uncounted by any bound of this node's.
  - **Order independence (whole step, Black R27 D).**
    `TestStep6OrderIndependence`: three nodes are given the same items
    (a rival version B, two rival histories of A's pool, a history of one
    of B's pools that makes B heavier), each by its own peer, as built,
    reversed and shuffled, pushed again until held. All three end on the
    same selected versions, pool tips and weights.
  - **The reserve's rates (C27.2; Black's R52 backlog).** Under load
    `TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst` let the
    honest item go. Two causes in the code, one in the test:
    - a liar that filled the disk in a burst and then trickled kept the
      burst's rate, as the rate was over the join's whole life. It is
      now over its last one to two `rateWindow`s (10 s; two marks,
      `rateMark`, rolled on a take), or the whole life while younger;
    - the join waiting for room counted that wait against its own rate,
      so the longer the evicted join took to free its file, the slower
      the waiting one looked, until it let itself go. That wait is this
      node's own and is now left out (`slowest`'s `waited`,
      `joinRateLess`);
    - the raw test peers answered the node's follow requests and pings
      between two parts of an item, which is malformed and closed the
      link. Both BLUE-087 tests now send parts with the peer silent, and
      `TestBlue087AHalfRateSenderFinishesOnItsNextTry` waits until the
      second connection itself is verified. Both pass 25 of 25 under
      `-race` with six busy loops beside them; the bounds are unchanged.
  - **S6-02: retiring 11 waits on the credit-path builder.** The plan's
    step 3 needed S6-08, S6-09, S6-10 and S6-21, now built. But nothing in
    the node builds credit or pool entries: `poon build`, the bounty
    market, the wallet and RPC build and read pool-wide entries
    (`node.Build`, type 11), and `credit.Build` is called only from tests
    and vectors. Stopping 11 would cut the only path every entry a node
    makes travels by. So step 3 moves to the round that moves building,
    the wallet and RPC onto credit entries (design step 8), with its test
    inventory and Black and White in that Part D. 14 and 19 still wait on
    W-51. Proposed for Black: S6-02 counted decided for step 6.
- **Not changed:** no wire change, no consensus change, no depth limit.
  Stated weights still only order asks.
- **Backlog (Black R52):** the weigh rotation by address range, not
  taken this round.
- **Tests:** `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected`
  (times out with the rival versions' pools left out of the rotation),
  `TestContestedVersions`, `TestStep6OrderIndependence`,
  `TestTheReserveComparesRecentRates` (fails with the whole-life rate or
  with the wait counted), and the two BLUE-087 tests.

### D345. Credit series round 53 fixes: the rival pools are walked by a cursor per version across rounds, and followed pools keep their own share of each round (BLUE-090)

- **Decision:**
  - **A cursor per rival version, across rounds (RED-202, C31).** The
    regular check no longer lists the contested versions' pools from pool
    0 each round up to a cap (`ccContested`, gone). Each contested version
    has its own cursor over its pools (`rivalCursors`, kept in
    `creditChecks.rivals`): the versions take turns, one weight ask each,
    from the one after the version served last; each pool is asked of
    every peer in turn before its version moves on, and a version wraps
    to its first pool after its last. Every pool of every contested
    version comes up, however many pools a version has, in a version
    past the first, or in a later batch number's version.
  - **Stable order (C31).** Series are walked by id and versions in held
    order, so the walk is the same from round to round; the followed
    pools' rotation is over a list built in the same order.
  - **A version that comes or goes moves no other cursor (C31).** Each
    cursor is keyed by its version; a new version starts at its first
    pool and joins the turns, and one no longer contested drops its
    cursor. A peer pushing rival versions therefore cannot reset or skip
    the walk of the others; it only adds versions to the turns.
  - **Fewer peers skip no pool.** A cursor's peer index is cut to the
    peers there are, never carried to the next pool.
  - **Followed pools keep their share (RED-202, C31).** While there are
    rival pools, the pools with a tip held take at most half of the
    round's 64 asks and the rival pools the rest (`ccShares`); with no
    rivals, the followed pools take the round. Neither can starve the
    other.
- **Why:** each round listed the same first 65,536 rival pools, so pools
  past them, and every later version when the first filled the cap, were
  never weighed; and rival pools shared the 64 asks with the followed
  pools, which were then weighed up to about 1,000 times less often.
- **Not changed:** no wire change, no consensus change, no depth limit.
  Stated weights only order asks; the node selects only on the weight it
  computes.
- **Left (backlog, Black):** in the followed rotation, pool i goes to
  peer i/len(pools), so a peer first in order is asked a full pass before
  the next; striding peers per pass would shorten that. (The rival walk
  asks each pool of every peer in turn already.)
- **Tests:**
  - `TestBlue090RivalCursorsReachEveryPool` (internal: 70,000 and 70,001
    pools and a second series reached in about 3×70,001/32 rounds; the
    first round asks one pool of each version; every (pool, peer) with
    two peers)
  - `TestBlue090ANewVersionMidWalkMovesNoOtherCursor` (internal: ten new
    versions put first leave a version's walk going on from where it
    was; fewer peers skip no pool; a version that goes drops its cursor)
  - `TestBlue090FollowedAndRivalPoolsShareTheRound` (internal)
  - `TestBlue090AFollowedPoolIsWeighedEachRoundWhileRivalsExist` (a
    followed pool weighed about once a check, and chased, while batch 2
    has a rival of 4,096 pools; once in 10 checks before)
  - `TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected` passes
    unchanged.

### D346. Credit series round 54 (step 6's last round): step 6's list is final, S6-02's last part moves to step 8, and Black's two timing tests hold under load

- **Decision:**
  - **Step 6's list is final.** 28 items done, 2 decided, none open or
    partly done (`docs/milestones/source/credit-series-step-6.md`,
    "Final list"). S6-02 is decided on Black's R53 D terms (#713): its
    last part, retiring type 11 from the credit-series path, moves to
    step 8 as part of the credit-path builder's item and keeps S6-02's
    done test unchanged; until then type 11 is sent and taken as now;
    Black and White are in that Part D; types 14 and 19 wait on W-51.
    Black confirms the milestone in R54 Part D if Red's full sweep in
    Part B leaves nothing in-round.
  - **A page waits for the last pool entry it brought (S608 flake).** An
    extension reply is handled on the peer's read loop, while the pool
    entries it brought are taken by the inbox worker. Under load the
    reply could be handled before the page's last pool entry was taken;
    C28 then stopped paging (a Last not held), and the rest of the
    history waited for the regular check, a minute later. Now, when the
    reply names as Last the pool entry this answer brought (RED-199's
    check) but it is not yet held, the next page waits for it, up to the
    ask's wait (`extTTL`), on the peer's `extWait` list (at most
    `maxExtAsks` waiting); the once-a-second retry pass asks it once the
    entry is held, and stops the paging (counted as before) if the wait
    passes first. A Last the answer did not bring still stops at once
    (C28 unchanged). The list is dropped when the peer leaves.
  - **The batch split test measures only itself (c22 flake).** The test
    first waits for the node to finish indexing the big batch in the
    background, then takes the least time and allocation of three tries,
    since both are process-wide. The bounds (16 MiB, 2 s) are unchanged.
- **Why:** Black's R53 D note named both tests as failing under load;
  neither may be skipped. The S608 case was a real ordering gap on the
  node (a history paged in a minute instead of seconds), not a test
  problem.
- **Not changed:** no wire change, no consensus change, no depth limit.
  The page asked after the wait is the same ask C28 allows from a held
  Last.
- **Left (backlog):** S608 still failed once in about 200 runs under six
  busy loops with -race (2 in 40 before); its cause is not yet found.
  Black's R53 D notes (a faster way to find a heavier rival pool; a
  stronger order test with two peers feeding one node) and the weigh
  rotation by range are in `docs/backlog/source.md`.
- **Tests:**
  - `TestD346APageWaitsForTheLastPoolEntryItBrought` (the page's credit
    entries come after its reply, so its pool entry cannot be taken
    first; the next page is asked from it once taken, and no paging
    stops; fails without the change)
  - `TestC28AnAskerPagesOnlyFromALastPoolEntryItHolds` passes unchanged.
  - `TestABatchScopeOfMillionsOfPoolsSplitsCheaply` and
    `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory` under
    load.
