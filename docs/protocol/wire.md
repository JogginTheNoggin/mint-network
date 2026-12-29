# Wire protocol (wire version 1)

## Summary

This document is the byte-level specification of what full nodes send each
other over TCP: frames, the common header, the hello, pushed items, the
credit path's asks and replies, and the peer discovery
messages (follow requests and their relaying, peer lists, pings, dropped
policy updates, missing chunks). It implements the design's "Forwarding",
"History Data" and "Peer Discovery and Management" documents. Items inside messages
(transactions, entries, layers) use the byte forms of
[encoding.md](encoding.md) unchanged. The code is `pkg/wire` (encoding) and
`pkg/p2p` (behaviour). Peer ranking, tracking and chasing (milestone 5)
added no message types, only the order requests are sent in; numbers are
never reused, and a node ignores types it does not know. The reasons for
the choices here are decisions D30 to D39, D40 to D49 and D50 to D62 in
[../decisions.md](../decisions.md).

Wire version 1 is stable as of release 0.1.0 (decision D76). Existing
message types, headers and bodies keep their bytes and meaning. New
behaviour comes as new message types, which older nodes ignore, or as a new
wire version that the hello offers. Defaults such as reply limits and peer
counts are node policy and may change between releases.

## Primitives

Integers are big-endian, as in [encoding.md](encoding.md). `Bytes` is a
`U32` length and the bytes; `List<T>` is a `U32` count and the items;
`Bool` is `0x00` or `0x01`. Decoders refuse trailing bytes, unknown flag
bits, and counts above the limits in `pkg/wire`.

## Frames

A connection is a stream of frames:

    U32 length ∥ message (length bytes)

No frame may exceed 16 MiB (`wire.MaxFrame`). A node closes a connection
whose next frame is larger. The first frame, the hello, may not exceed
3 MiB (`wire.MaxHelloFrame`: the longest hello D190's limits allow is
about 2.1 MiB). A reader allocates as the bytes arrive, not the size a
frame declares (D191). Both limits are frozen with wire version 1 from the first
public tag (W-19, D192).

## Header

Every message starts with the header, so a node can decide whether the
message concerns it before reading the body:

| Field | Bytes | Meaning |
| --- | --- | --- |
| version | `U8` | Wire version, 1. Any other value is malformed. |
| type | `U16` | Message type (table below). |
| section | Section | The scope the message is about. |
| request id | `Hash` | The request a reply answers, or the request's own id; zero on pushed items. |
| chunk | `U32` | Position of a reply chunk (1, 2, 3 …); 0 on other messages. |
| flags | `U8` | Bit 0: last chunk. Bit 1: more marker. Other bits must be 0. |
| hops | `U16` | On a broadcast follow request, how many times it has been relayed; on a reply, how many relays it passed back through. 0 otherwise. |

The body is the rest of the frame.

The header carries no stated weight (W-74, D604): the credit path states
weights in its own bodies (types 87, 89 and 90).

**Stated weight is never weight.** It is only a reason to ask (see
Catching up). A node switches histories only on weight it computed itself.

### Section

The scope section is the design's issuer / series / pool / credit path,
with wildcards from the right:

    U8 depth (0–4) ∥ issuer Hash (depth ≥ 1) ∥ series Hash (≥ 2) ∥ pool_id Hash (≥ 3) ∥ serial U64 (= 4)

A series that names no issuer has the zero hash as its issuer. Depth 0 is
"everything". A followed section F covers a message section S fully when,
at every level, F's field equals S's or F is a wildcard there; partially
when at every level the fields are equal or either side is a wildcard; not
at all otherwise.

Pushed items, asks and replies about a pool carry its pool
section (depth 3). A node answers an ask only for a pool it follows.

### Five-field sections (`scope5`, D306, D307)

The credit series design adds the batch to the path: issuer / series /
batch_id / pool_id / serial. A node that takes it lists the feature
`scope5` (version 1) in its hello. On a connection where both hellos
list it, every message after the hellos has a form byte before its
section:

    U8 form ∥ section

- Form 4: the four-field section above.
- Form 5: `U8 depth (3–5) ∥ issuer ∥ series ∥ batch_id Hash ∥ pool_id
  Hash (≥ 4) ∥ serial U64 (= 5)`. Depth 3 is one batch of a series.
  Form 5 is only used where it says more than form 4, so a depth below
  3 is malformed, and so is a zero batch_id. Any other form is
  malformed. A new form value is sent only to peers that list a higher
  `scope5` version; forms 4 and 5 stay valid at every later version
  (D311).

A sender uses form 5 only with a batch it knows exactly. Today that is
a release (types 14 and 19), in the section of its own batch; a release
whose form-5 section names another batch is malformed. Everything else
goes in form 4. A peer that does not list `scope5` is not kept (a
feature floor since W-71, D515); before, it got the four-field section. The request id is computed over
the four-field section in both cases.

### Batch asks (`credit-items` 5, D309)

A node asks a peer that lists `credit-items` at version 5 for batches of
a series, in the series section:

    80 batch ask:   U8 kind ∥ U64 serial ∥ U32 from ∥ U64 nonce
    81 batch reply: U16 count ∥ count × Bytes release

Kind 1 asks for batch `serial` on the peer's chain (on a series whose
fields follow, the newest release, which proves it), kind 2 for the
peer's newest batch, and kind 3 for every version of `serial` the peer
holds, ordered by batch id. The ask's request id is the request id
below; the reply carries it, the last-chunk flag, and the more marker
when the peer holds more. A reply carries at most 8 releases, from
position `from`. The asker takes each release as a marked answer
(type 19). A release of another series, or of another batch than the
ask named, is malformed, and a reply to no open ask is ignored.

An ask of a kind the peer does not know gets an empty last reply, with
no offence (D311). The reply's limit of 8 releases changes only with a
higher `credit-items` version, and so does any field added to either
body: trailing bytes are malformed.

Between two nodes that both list `credit-items` at version 8, a reply
to kind 3 states each version's weight at the replier, from that batch
on (D329):

    81 weighted reply: U16 count ∥ count × (Bytes release ∥ Bytes weight)

The weight is minimal big-endian, at most 64 bytes, empty for zero; a
non-minimal one is malformed. The asker takes the releases of a page
heaviest stated first. A stated weight orders what is fetched first,
never what is selected: each version is weighed from what the node
holds of it.

### Layers asks (`credit-items` 6, D312)

A node asks a peer that lists `credit-items` at version 6 for the layers
it counted on one target, in the series section:

    82 layers ask:   Hash pool id ∥ U8 level ∥ Hash target ∥ U32 from ∥ U64 nonce
    83 layers reply: U16 count ∥ count × U64 nonce

The pool id names the pool the target is of; for a batch layer (level
0) the target is a batch id and the pool id is not read. The reply
carries the ask's request id, the last-chunk flag, and the more marker
when the peer holds more. It holds at most 256 nonces, from position
`from` of the layers the peer counted on the target, in the order it
counted them; each nonce with the ask's level and target is one layer.
An ask of a series, pool or target the peer does not hold, or of a level
it does not know, gets an empty last reply, with no offence. The limit
of 256 changes only with a higher `credit-items` version, and so does
any field added to either body: trailing bytes are malformed.

The asker takes each layer as requested data (not passed on), counts
each once, and asks for the next page while a reply says there is more
and brought a layer it counts that an earlier page of the same fetch did
not. Only the first reply to an open batch or layers ask is free of the
request budget. Since a peer charges each ask to its request budget, an
asker paces its batch and layers asks to one peer (D313: at most
`p2p.asks_per_minute`, default 300 a minute, and within its chase's
request window); a paced ask waits and is sent later.

### Batch pushes (`credit-items` 7, D328)

A batch travels as its own type, 84, between two nodes that both list
`credit-items` at version 7: `U8` mark ∥ the release's byte form, as
type 14. Mark 0 is a push (as 14), mark 1 an answer to a credit ask of
kind 1 or 4 (as 19); any other mark, or no release bytes, is malformed.
The section is the one the release goes in (its batch's five-field
section under `scope5`, else its series). A receiver takes 84 exactly as
the type it stands for. A node sends no release as 14 or 19 to any
peer: every peer it keeps is at the `credit-items` floor (11, D498),
above version 7. It no longer takes 14 or 19 either (D516). A
new mark or field changes only with a higher `credit-items` version.

Mark 2 (`credit-items` 8, D329) is an answer to a credit ask of kind 1
that names each pool asked whose batch it is by its number:

    84 mark 2: U8 2 ∥ U16 n ∥ n × (Hash pool id ∥ U64 pool number) ∥ release

n is 1 to 64. It is sent only to a peer at version 8; one at 7 gets mark
1. The asker, once it holds the batch, works out the pool id of each
number named, once, and indexes the pool when it matches; a number that
does not match indexes nothing and is no offence. So a pool far into a
large batch is routed without working out the pool ids before it.

### Credit items in parts (`credit-items` 9, D337)

Between two nodes that both list `credit-items` at version 9, a credit
entry or a pool entry larger than the sender's `PartsOver` (at most, and
by default, what one frame holds) goes as type 85, its parts:

    85: U8 kind (15 or 16) ∥ U64 total ∥ U64 offset ∥ data

Each part carries the item's own header (section, request id, flags)
with type 85. The parts of one item are written one after another, with
nothing between them: the first at offset 0, each next where the last
ended, all naming the same kind, total, section and request id, until
total bytes have come. The receiver joins them and takes the item as if
it had come whole. Any other message before the last part, or a part
that starts anywhere else, names another kind or total, or reaches past
total, is malformed. The receiver holds only the bytes that have come;
there is no cap on total. A peer at version 8 or below is sent items
whole, and a part from it is malformed.

### Extension asks (`credit-items` 10, D339)

Between two nodes that both list `credit-items` at version 10, a node
asks for the pool entries of a peer's selected history of one pool
after a pool entry it holds:

    86 extension ask:   U8 variant ∥ Hash pool id ∥ Hash anchor ∥ U16 limit ∥ VarBytes weight to beat
    87 extension reply: U8 status ∥ U8 more ∥ Hash pool id ∥ Hash anchor ∥ Hash last ∥ VarBytes stated weight

Both go in the series section. The anchor is a pool entry the asker
holds, or the pool root for the whole history. Weights are big-endian
with no leading zero (none for 0); the weight to beat is the asker's own
computed weight of its selected history of the pool. The limit is the
most pool entries the asker wants in one reply (0: as many as the peer
sends; a peer sends at most 64). Variants: 0 pool entries only, 1 with
the credit entries each lists, 2 with those and the layers the peer
holds on the pool entry, its credit entries and their transactions. An
unknown variant is answered status 3 (not held), with no offence (W-55,
D340).

When its selected history is heavier than the weight to beat and holds
the anchor, the peer sends the pool entries after it, oldest first, as
pushes (15, 16, 17) carrying the ask's request id: each pool entry's
credit entries before it, its layers after it. The reply comes last,
with the same request id. Status 0: the extension, `last` the last pool
entry sent and `more` set when the peer holds more; 1: nothing heavier;
2: heavier, not from this entry (the asker steps back and asks again,
1, 2, 4… pool entries back, never capped, to the pool root at most,
D340); 3: not held. A status the asker does not know is read as not
held. A new variant, status or field changes only with a higher
`credit-items` version.

A page's first pool entry and its credit entries always go, whatever
the peer's item and byte caps, and `last` names only a pool entry sent
(C28, D340). The asker pages on from `last` only once it holds it. An
ask left unanswered is asked again from the same anchor, twice at most
(D340).

### Weight and top K asks (`credit-items` 11, D340)

Between two nodes that both list `credit-items` at version 11, a node
asks a peer for its stated weight of one pool and, with k above 0, the
tips of up to k of its inactive histories:

    88 weight ask:   U8 k ∥ Hash pool id
    89 weight reply: U8 status ∥ Hash pool id ∥ VarBytes stated weight ∥ U8 n ∥ n × (Hash tip ∥ VarBytes weight)

Both go in the series section. k 0 is the weight check (HD 5.11). The
tips (top K, HD 5.10) are listed only by a node whose `p2p.top_k` is
on, at most that many and 64, heaviest first, each the last pool entry
of one of its inactive histories with its computed weight; never the
selected tip, and none heavier than the stated weight. Status 0 held, 1
not held; an unknown status is read as not held. More than 64 tips, or
a weight with a leading zero, is malformed; tips that contradict
themselves are ignored by the asker, with no offence. A tip carries no
layer count: tips only order what is fetched, and what is fetched is
counted in full (D342). Any new field of 88 or 89 goes behind
`credit-items` 12, never in these forms (White's R51 note, D342).

### Stated entry weights on credit items (`entry-weights` 2, D340)

Between two nodes that both list `entry-weights` at version 2, each
credit entry and pool entry a node sends whole, pushed or in an answer,
goes as a stated item when the sender holds the entry:

    90 stated item: U8 item type ∥ VarBytes weight ∥ U32 Total ∥ the item's body

with the item's own section and request id. The item type is 15 or 16;
any other is malformed. The receiver takes the item as if it came as
that type. An item in parts (type 85) goes with no stat, and so does one
the stat would take past one frame (W-56, D342). The figures are
the sender's own own(p) or own(m) and Total, how many layers they count
(D211). They are never part of a hash, never counted and never decide a
verdict (B1.7). A stat below Total × the minimum layer weight, or a pool
entry's below the sum of its credit entries' from the same peer, is
dropped, with no offence.

### Request ids

    request id = SHA-256("PoON-request-v1" ∥ U16 type ∥ section ∥ body)

SHA-256 always, whatever the series' hash. The hop count is left out
because it changes at each relay. The body holds a random nonce and the
time, so ids do not repeat. A request whose id does not match is
malformed. A node remembers ids for its request window (10 minutes by
default) and refuses a repeat, a request older than the window or more than
the clock skew (2 minutes) ahead.

## Message types

| Number | Type | Body |
| --- | --- | --- |
| 1 | hello | Hello |
| 2 | ping | `U64` nonce ∥ `U64` time ∥ extensions |
| 3 | dropped policy update | empty |
| 10 | tx | a transaction's byte form |
| 11 to 13, 20 to 28, 40 to 54 | retired | the pool-wide path's pushes (entry, layer, notice), requests and replies: no longer sent, taken or answered since CO-02 (D599); one that arrives is ignored like any unknown type. Type 47 went with the header's stated weight (W-74, D604). The numbers are never reused (D516) |
| 14 | release | a release's byte form: `Hash` series ∥ `U64` part ∥ `Hash` previous ∥ witness (D168); no longer sent (every kept peer is at the `credit-items` floor and takes 84, D498) and no longer taken (ignored like an unknown type, D516); the number is never reused |
| 15 | credit entry | a credit entry's byte form (`pkg/credit`), in the series section; only to a peer listing `credit-items` (D276) |
| 16 | pool entry | a pool entry's byte form (`pkg/poolentry`), as for 15 |
| 17 | leveled layer | `Hash` pool id ∥ `U8` level ∥ `Hash` target ∥ `U64` nonce, a layer on a pool entry, credit entry or transaction of that pool (never a batch layer), as for 15 |
| 18 | credit ask | `U8` kind ∥ `U16` count ∥ count × `Hash` (1 to 64): kind 1 the batch holding each pool id, 2 credit entries, 3 pool entries by hash, 4 the release of each batch id (D280), in the series section; only to a peer listing `credit-items` at version 2; answered with pushes (releases, 15, 16), oldest first, releases back to the answerer's running chain, at most 64 and 1 MiB (D278, D280); to a peer at version 3 the releases go as type 19 (D284); to a peer at version 4 an ask of kind 2 or 3 is answered with each entry and those before it, oldest first (a pool entry after the credit entries it names), at most 64 and 1 MiB, each naming the hash asked for as its RequestID, and not paced (D288) |
| 19 | answer release | a release's byte form, as 14, sent in answer to a credit ask of kind 1 or 4, in the series section; no longer sent (as 14, D498) or taken (D516); the number is never reused. The asker takes it as requested (not rewarded, not passed on) when it was counted against the answers its asks allow; past that it is a push (C17, D284) |
| 30 | follow request | Follow request |
| 31 | peer list request | `U64` nonce ∥ `U64` time ∥ `U8` peer variant (1 or 2) ∥ discovery limits |
| 32 | missing chunks request | `List<U32>` positions (header: the original request id) |
| 60 | pong | Contact ∥ `List<Section>` (empty) ∥ extensions |
| 61 | partial pong | Contact ∥ `List<Section>` followed within the one asked about ∥ extensions |
| 62 | yes | Follow reply |
| 63 | partial yes | Follow reply |
| 64 | peer list | `List<Peer>` |
| 70 | bounty offer | Offer: `U8` kind (2, a layer at a level) ∥ `Hash` series ∥ `Hash` target ∥ `U8` strength ∥ `U64` amount ∥ `U16` count ∥ `U32` open seconds ∥ `U64` salt ∥ `U8` level ∥ `Hash` pool id ∥ fields a later bounty v1 adds; 121 bytes, at most 1,024 in all, frozen with bounty version 1 (D199, D200). Kind 1 (a pool-wide layer) is an unknown kind (D615), and no kind carries a pool number: the pool is named by its id (RED-232, D616) |
| 71 | bounty list request | `Hash` series (zero: all) ∥ `U8` max strength (required: the strongest offer the asker works, 255 for any; 0 is malformed; D202) |
| 72 | bounty list | `List<Bytes>` offers, at most 64, each at most 1,024 bytes (frozen with bounty version 1) |
| 73 | bounty take | `Hash` offer id ∥ `U64` rate (tries a second) ∥ `Hash` pay-to address ∥ `U8` max strength (required, as in 71; an offer stronger than it is refused; D202) |
| 74 | bounty grant | `Hash` offer id ∥ `U32` seconds (0: refused) ∥ `Bytes` reason (at most 200) |
| 75 | bounty claim | `Hash` offer id ∥ `U64` nonce ∥ `Hash` pay-to address |
| 76 | bounty ack | `Hash` offer id ∥ `U64` nonce ∥ `U8` outcome ∥ `List<Hash>` tids (at most 16) |
| 84 | batch | `U8` mark (0 pushed, 1 answer, 2 answer naming pools by number) ∥ [mark 2: `U16` n ∥ n × (`Hash` pool id ∥ `U64` number)] ∥ a release's byte form, as 14, in the release's section; only to a peer listing `credit-items` at version 7, which is sent no 14 or 19 (S6-02, D328); mark 2 only to one at version 8 (S6-11, D329) |
| 86 | extension ask | `U8` variant ∥ `Hash` pool id ∥ `Hash` anchor ∥ `U16` limit ∥ `VarBytes` weight to beat, in the series section; only to a peer listing `credit-items` at version 10 (S6-08, D339) |
| 87 | extension reply | `U8` status ∥ `U8` more ∥ `Hash` pool id ∥ `Hash` anchor ∥ `Hash` last ∥ `VarBytes` stated weight, with the ask's request id, after the pushes that carry the extension (S6-08, D339) |
| 88 | weight ask | `U8` k ∥ `Hash` pool id, in the series section; only to a peer listing `credit-items` at version 11 (S6-09, D340) |
| 89 | weight reply | `U8` status ∥ `Hash` pool id ∥ `VarBytes` stated weight ∥ `U8` n ∥ n × (`Hash` tip ∥ `VarBytes` weight), with the ask's request id (S6-09, D340) |
| 90 | stated item | `U8` item type (15 or 16) ∥ `VarBytes` weight ∥ `U32` Total ∥ the item's body, with the item's header; only to a peer listing `entry-weights` at version 2 (S6-10, D340) |
| 85 | credit part | `U8` kind (15 or 16) ∥ `U64` total ∥ `U64` offset ∥ data, with the item's header; the parts of one item back to back, nothing between them; only to a peer listing `credit-items` at version 9 (S6-13, D337) |

**Entry stat** (D211, D340): `VarBytes` stated entry weight (at most 64
bytes, minimal big-endian) ∥ `U32` total, the layers the sender holds on
the entry, as a stated item (type 90) carries it. The stated entry weight
is the weight of those layers plus the entry hash weight where the series
counts it. It is a hint of where to ask, never counted; one that is not
worth its layer count at the series' least layer strength is ignored.

## Hello

    U16 protocol ∥ Hash node id ∥ Bytes agent ∥ Bytes release
      ∥ U8 n ∥ n × (Bytes name ∥ U16 ver)  -- features
      ∥ U8 m ∥ m × (U16 tag ∥ Bytes value) -- extensions

(D186.) The release is the sender's version, such as `0.1.0-alpha.1`, at
most 64 bytes of `0-9 A-Z a-z . - +`, or empty when `p2p.announce_version` is `none`.
The features are what the sender supports beyond the protocol 1
baseline: at most 255, each a name of at most 32 bytes (`a-z`, `0-9`,
`-`) and a version, sorted by name with no repeats. The extensions are
optional fields a later release adds: at most 32, tags strictly
increasing, values at most 64 KiB (room for a post-quantum key or signature, D190). Ping, pong and partial pong end with
the same extension list, whose values together may not exceed 64 KiB
(`wire.MaxSmallExt`, W-18, D192), so a discovery message stays small. Nothing may follow the lists. These limits and
the release's characters are frozen with wire version 1 from the first
public tag (W-17, D190).

Feature names and extension tags are registered in `pkg/wire` (`hello.go`)
and never reused. Retired names, never listed and never reused (W-74,
D604): `layers-from`, `many-layers`, `parts`, `release` and
`layers-by-arrival`. Registered features: `credit-items` (D276: messages 15 to 17 go only to a peer that lists it; D278: message 18 only to one that lists it at version 2; D284: message 19 only to one at version 3; D288: chain answers to entry asks only to one at version 4; D309: messages 80 and 81 at version 5; D312: messages 82 and 83 at version 6; D328: message 84, in place of 14 and 19, at version 7; D329: mark 2 of 84 and the weighted versions reply at version 8; D337: message 85 at version 9; D339: messages 86 and 87 at version 10; D340: messages 88 and 89 at version 11), `entry-weights` (version 2, D340: credit and pool entries go to this
node as message 90 with the sender's stat; not listed by a node whose
`p2p.no_entry_weights` is set, GREEN-067), `bounty` (D196: listed only when node policy turns the bounty market on; messages 70 to 76 go only to a peer that lists it, and a node with the market off ignores them; decoders ignore trailing bytes). The offer id is the SHA-256 of the offer's bytes as received, trailing bytes included, and a node passes an offer on as the bytes it received, so nodes of every release name an offer alike (W-27, D198). Later bounty changes follow one rule (W-29): a trailing field older nodes may ignore stays at bounty version 1; a change older nodes must not ignore becomes bounty version 2, sent only to peers listing `bounty` at 2 or more; a new outcome must be safe for an older node to read as not paid; and relaying passes on the bytes received. Trailing fields must keep an offer within 1,024 bytes: an offer over it is malformed to a bounty version 1 node, so a larger offer is bounty version 2 (W-32, Black's Round 37 condition, D200). A signature, key or proof (phase 2) is never inside the offer's bytes, so the id stays the same: it travels beside them, in a new message type or a version 2 list entry (`Bytes` offer ∥ `Bytes` proof), sent only to peers listing `bounty` at 2 or more. Post-quantum signatures do not fit in 1,024 bytes in any case. An offer of kind 2 (D315) is a layer on a target with a level: after the salt it carries `U8 level ∥ Hash pool id`, and its entry field is the target; an older node ignores a kind it does not know, so it stays at bounty version 1. Each kind's own fields come right after the salt; a later trailing field shared by every kind goes after them, and a reader skips by kind first (W-44, White's Round 39 note). `scope-lists` (D314): the hello may carry a scope list, below. `discovery5` (D319): direct discovery replies carry scope lists with a form byte, below. Registered extension tags: 1, the scope list (D314). A node skips a
feature or tag it does not know, and keeps no extension value of a tag
it does not know.

**The `credit-items` floor (S9-23, D498).** A node keeps no peer that
lists `credit-items` below 11 (`wire.CreditItemsFloor`, the version
this build lists and the first public tag sets; the owner's W-51
answer, D495), or does not list it. It refuses one at the hello, inbound
or outbound: it closes the connection after the hellos and logs "peer
below credit-items 11: upgrade". It marks no address bad and adds no
flag, and takes the peer again once it upgrades. So every kept peer
takes message 84, and a node writes no release as 14 or 19 (the retire
plan's step 2). Since the retire plan's step 3 (D516) it no longer takes
them either: a message 14 or 19 that arrives is ignored like an unknown
type (not an offence; the link stays). Their numbers stay registered
and are never reused. Raising the floor is a wire change.

**The other feature floors (White W-71, D515).** On the same terms, a
node keeps no peer whose hello leaves out `scope5`, `discovery5` or
`scope-lists` at version 1 (`wire.Floors`; `layers-by-arrival` left the
list when it was retired, W-74, D604); the
log reason is "peer below <feature> 1: upgrade". Every build since
these features came lists them, and the first tag drops the paths for
a peer without them (W-51 = A, D495): the four-field form for such a
peer (sections and discovery replies), a hello without a scope list's
feature. `entry-weights` is not a floor and stays optional: a node with
`p2p.no_entry_weights` leaves it out on purpose (GREEN-067), and a peer
without it is served the plain forms, as below. A hello that lists a
scope list's feature may still carry no list (it takes every scope).

**Only the credit path travels (CO-02, D599).** A rival claim is a
credit entry and a pool entry (15 and 16; S9-28, D522, D523), and a
transaction (10) is pushed as the credit path's payment (D404). The
retired types are listed above.

Release, features and extensions are for display and optional extras
only. They never change a verdict, weight, selection, a peer's standing
or ranking, or chasing, and no peer is refused for them except at the
feature floors above (D498, D515: which peers a node keeps, never what
is valid or heavier); every node speaks the whole protocol 1 baseline
whatever it claims. A malformed
release, features or extensions list in a hello, ping or pong closes
that connection only, with no lasting offence (`wire.ErrBadExtras`,
D190); any other malformed message is an offence as usual.

Each side sends its hello first and sends nothing else until it has read
the other's, within 10 seconds. The node id is random per run of the
node's process; a reload keeps it (RED-126, D209). A node
closes the connection when the node id is its own, when it is already
connected to that node id (two nodes that dial each other at once both keep
the connection dialled by the node with the lower id), when it has too many
peers, or on a second hello.

### Scope lists (`scope-lists` 1, D314)

A node that lists `scope-lists` at version 1 may carry, under extension
tag 1, the scopes it follows in the five-field form:

    U8 count (1 to 64) ∥ count × section5

where `section5` is `U8 depth (0 to 5)` and each set field, as in the
form-5 header section. A node lists its coverage this way when it has
at most 64 scopes and knows the batch of each followed pool; otherwise
it sends no list. A peer that lists the feature and carries a list that
decodes is matched on it: a pool's items (credit entries, pool entries
and layers) go to it only when one of its scopes covers that pool, fully
or in part (the pool, its batch, or its series). Releases go to every
follower of the series as before, since a pool follower needs every
batch to check its own. A peer with no list, or one that does not decode, is served as
before, with no offence. The list only narrows what is sent to the peer
that stated it; it never changes a verdict, weight, selection, or a
peer's standing. Trailing bytes are malformed, so a field added to the
list needs a higher version of the feature. Reading a scope list
differently from version 1, or changing it during a connection, is only
for peers listing `scope-lists` at 2 or more (W-45, White's Round 39
note): narrowing releases by batch scopes (S6-25), for one, would
otherwise stop a version 1 peer getting releases it needs (G16.2).

### Five-field discovery replies (`discovery5` 1, D319)

On a link where both hellos list `discovery5` at version 1, each scope
list in a direct yes, partial yes, pong, partial pong or peer list (the
reply's own list and each listed peer's) starts with a form byte:

    U8 form ∥ (form 4: Count ∥ count × section) | (form 5: Count ∥ count × section5)

A node sends form 5 when it knows the batch of every pool in the list,
else form 4. A reader takes a form 5 list as the four-field scopes it
names (a batch scope has none and is left out of those until batch
scopes are followed, S6-25) and keeps the five-field list beside them.
Any other form byte is malformed. A reply to a broadcast follow request,
and a relayed reply, stays in the form before D319, with no form byte,
since it may cross a link where the feature is not listed. On any other
link every body is byte for byte as before. A new list form, or a new
field in these bodies, comes only behind a higher version of
`discovery5`; a reply to a broadcast follow request and a relayed reply
stay without the form byte at every version, as they are passed on as
received (W-46, D322).

Without a scope list, the hello says nothing about what the sender follows. After it, each side
sends the other a direct follow request for each scope it follows (a
whole series as a series section, otherwise each followed pool). The
policies answered with a yes or partial yes are what the other node is a
peer for; a node closes a connection on which none was answered within
the follow timeout.

## Forwarding

A node forwards an item only after it has checked and kept it, only to
peers it verified for the item's pool, and never back to the peer
that sent it. It forwards its own items and items pushed to it; it never
forwards data it requested (or read back from its store). The seen list
stops an item going round a loop twice.

A node passes its selected tip on after a
catch-up raises its weight (D518), and peers weigh each other with
weight asks (type 88).

A **release** (variable supply phase 3, D168) carries the newest release
a node knows of a variable series, in the series' section (depth 2). A
node sends one for each such series it follows when a peer connects, and
passes on each new one it takes. The receiver drops a release of a series
it does not follow or of a part it already knows, with no hashing, and
checks any later one in full, witness first; one that does not check is
an offence. A release travels as a batch push (type 84, D328); type 14
is its in-memory form and is no longer sent or taken (D516). The release form is
in the format version 2 record of
[encoding.md](encoding.md#record-format-version-2-a-variable-supply-series-a-record).

## Replies

Every chunked reply (the discovery replies) is sent as one or more chunks
with positions 1, 2, 3 … and the last flag on the final one. Chunks hold
whole items, and the more marker on the last chunk says the server holds
more than the limits let it send. The credit path's asks are answered as
their own sections above say: with pushes, then a reply under the ask's
request id (types 81, 83, 87, 89). A credit or pool entry too large for
one frame travels in parts (type 85). There is no size at which a valid
entry cannot travel.

## Catching up

A stated weight, in a weight reply (89), an extension reply (87), a
versions reply or a stated item (90), is only a reason to ask: a node
switches only on weight it computed itself. On the credit path a node
catches up with the asks above: the batch asks for the releases it
lacks (80, D309), the extension asks for the pool entries after its own
(86, stepping back to find a fork and from the pool root for a whole
history, D339, D340), the credit asks for what an item waits on (18),
and the layers asks for the layers on each target an entry makes held
(82, D312). The regular check weighs each held pool of each peer in turn
(88, D342) and keeps a chase per peer and pool stated above its own
weight until it catches up or the peer goes; no failed ask is final and
nothing about a branch's length or depth ends a chase. Received items
are checked exactly like pushed ones and are never passed on when they
were asked for (FW 8).

## Peer discovery

### Discovery bodies

**Contact**: `Bool` reachable ∥ [`Bytes` "host:port"]. Only a reachable
node offers one; it is an offer, never a return address.

**Discovery limits**: `U32` chunk size ∥ `U32` list limit ∥ `U32` peer list
limit. As for history requests, 0 means the asker sets none, except the peer
list limit, where 0 asks for no peers.

**Peer variant**: 0 no peers, 1 full peers (peers that follow all of the
scope, or all of the part the replier follows), 2 all peers (each
with its own list of scopes within the one asked about).

**Follow request**: `U64` nonce ∥ `U64` time ∥ `U8` peer variant ∥ `Bool`
broadcast ∥ Contact ∥ discovery limits. The header names the one credit
policy asked about. Broadcast marks a request followers may relay; it is in
the body, so in the request id, and no relay can change it.

**Follow reply**: Contact ∥ `List<Section>` (a partial yes: the replier's
scopes within the one asked about, sorted) ∥ `Bool` more (the list
was cut short) ∥ `List<Peer>`. Later chunks of a direct reply carry only
more peers, with no contact and no list.

**Peer**: Contact (reachable) ∥ `List<Section>` (all peers variant; empty
for full peers).

Request ids, the seen list and the time window work as for history
requests. A node also drops discovery requests over its rate limit per
connection (120 a minute by default).

### Answering

A node answers a follow request or a ping with a yes (pong) when one of
its scopes contains the one asked about, a partial yes (partial
pong) listing its policies inside it when it follows only part of it, and
silence otherwise. There is no "no". A follow request that arrived
directly (hop count 0) may get the peers its variant asks for, within the
peer list limit, in chunks; one that was relayed gets a single message
without peers that fits the asker's chunk size, cutting the list (and
setting more) if it must. A peer list request gets the replier's verified
peers for the scope, in chunks; the replier keeps the chunks for 2
minutes for a missing chunks request, which names the original request id
and the positions lost. Listed peers and contacts are candidates only.

A reply never lists more peers than the request's peer list limit, counted
across all its chunks, and none in answer to a request with the variant
`NoPeers`, a broadcast follow request, or a relayed reply. A reply that
lists more is malformed and closes the connection, before any listed peer
is decoded (RED-191, D321). Scopes of listed peers past the asker's
`p2p.discovery_sections` are read past and left out, with no offence
(W-47, D322).

### Relaying

A node relays a broadcast follow request only when it follows some or all
of the scope, only to its peers for that policy, never back to the
sender, and only while the hop count is below its hop limit (8 by
default); it adds 1 to the hop count. It remembers for 30 seconds which
connection the request came from and passes each reply back over it,
adding 1 to the reply's hop count. A relayed reply in chunks or with peers
is dropped. No other message is relayed.

### Pings and dropped policies

A node pings each peer for each verified scope (every 2 minutes by
default). After 3 silences in a row the peering for that policy ends; a
partial pong narrows it to the parts listed. A dropped policy update (empty
body, the header naming the policy) ends the peering for the policies
inside it. A peer with no verified policy left is disconnected.

## Misbehaviour

What a node does about a peer is node policy and never visible on the
wire beyond a closed connection. The reference node (decisions D55 to D58):
flags the address for an entry that breaks a rule or a layer below the
series' minimum strength, for going over its budget of a message kind,
for repeating held items or request ids, and for a provably false branch;
flags it and closes the connection for a malformed message or a request
whose id does not match; times out or blocks the address when its flags
pass the limits, refusing its connections until then; and closes a
connection whose send queue is full or that brings more reply chunks than
it can queue. A repeated request id is answered with refused. A refused
transaction is never a reason: a transaction can be refused for honest
reasons, such as a race with another spend.
