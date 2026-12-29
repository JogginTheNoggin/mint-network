# Credit-series Round 40: compatibility review (White, Part D)

## Summary

White's on-call review for Part D, alongside Black. It covers D319 (five-field
discovery replies behind `discovery5` 1) on `main` @ `661474b` (#668), and
Blue's #669 (D321, head `178d8ce`, open), which bounds what decoding a
discovery reply may build and adds `p2p.discovery_sections`.

| Decision | What it changes | Verdict |
|---|---|---|
| D319 | a form byte on scope lists in direct discovery replies, behind `discovery5` 1 | **compatible** |
| D321 (#669) | a reply that lists more peers than asked is malformed; a budget of kept scopes | **compatible** |

**Older nodes keep working and nothing blocks the release.** A node that
doesn't list `discovery5` sees every discovery body byte for byte as
before. #669 refuses only what no honest build sends: more peers than the
request asked for. Three rule lines need settling before the first tag
(W-46, W-47, W-48). None of them needs code beyond one number.

Checks White ran: `go build ./...`. At `661474b`: `go test ./pkg/wire`
and `go test ./pkg/p2p -run 'Discovery|Follow|PeerList|Ping|Verify'`.
At `178d8ce`: `go test ./pkg/wire ./pkg/nodepolicy` and `go test
./pkg/p2p -run 'Blue081|Discovery|Follow|PeerList|Ping|Verify'`. All pass.

## D319: five-field discovery replies

What White checked:

- **The feature is set when both hellos list it** (`disc5` in
  `handshake`), at the same point as `scope5`, before any discovery
  message. `discovery5` sorts between `credit-items` and
  `entry-weights`, as the sorted feature list requires.
- **Writer and reader agree on every path.** A form byte is written on a
  direct follow reply (`m.Hops == 0`, not broadcast), a pong, a partial
  pong and a peer list chunk, only when `disc5` is set. The reader expects
  one in exactly those places. `askFollow` never sends a broadcast, and
  reads with `disc5 && r.Hops == 0`. `ping` and `askPeerList` read with
  `disc5`, and those messages are always direct. Broadcast replies and
  relayed replies are written without a form byte, and both places that
  read them (`Broadcast`, `routeReply`) read them that way. So two honest
  peers of this build never misread each other, and an older peer never
  gets a form byte.
- **Relayed replies stay as received.** A relaying node passes a reply on
  as the bytes it got (`routeReply`, `m.Hops++`). That is why a relayed
  reply can't carry a form byte that one link takes and the next link
  does not. D319 handles this correctly.
- **Later chunks** of a follow reply carry an empty own-list. On a
  `disc5` link that is written as form 5 with count 0, and the reader
  takes it.
- **Reading form 5.** A batch scope has no four-field form, so it is
  kept in the five-field list and left out of the four-field one. That
  is safe: nothing that reads the four-field list sees a scope it can't
  place.

### W-46: how the discovery list form grows (rule, before the tag)

An unknown form byte is malformed, which ends the request and costs the
replier. That is right for v1, but it means a new form value would break
links to v1 peers. Broadcast and relayed replies have no form byte at
all. **Suggested rule for D319 and `wire.md` (as W-39 for headers):** "A
new scope list form, or a field added to a listed scope, is sent only to
peers that list a higher `discovery5` version. Forms 4 and 5 stay valid
at every later version. Broadcast and relayed replies keep the
form-less list under any version, because they are passed on as
received."

## D321 (#669): reply budgets

What White checked:

- **The new refusal matches what every build sends.** A reply that lists
  more peers than the request's `PeerListLimit` (less those in earlier
  chunks) is now malformed. Every build since discovery shipped cuts its
  list to that limit, in `replyFollow` and `handlePeerList` (the cut is
  older than D319). A broadcast carries no peer list limit, so a direct
  responder lists none. A relayed reply lists none. The verify ask
  (`NoPeers`) asks for none, and the replier lists none. Chunks are read
  strictly in order and never twice (`request`), so a budget spread
  across chunks can't double-count an honest reply.
- **Skipped, not refused.** A listed peer whose scopes don't fit
  `p2p.discovery_sections` is read past and left out, with no offence.
  An honest reply with many scopes therefore still decodes, and the
  replier is not charged.
- **No wire form change.** Only what a reader keeps changes.

### W-47: write down the peer-count rule in `wire.md` (rule, before the tag)

"A reply never lists more peers than the request's peer list limit,
across all its chunks" is now a rule two builds must agree on. Breaking
it closes the connection. #669 states it in D321 and in the code, but
`docs/protocol/wire.md` ("Answering") only says "within the peer list
limit". **Suggested fix:** add a line there: "A reply that lists more
peers than the request's peer list limit, counted across its chunks, is
malformed. A broadcast or relayed reply lists none." No code.

### W-48: the floor of `p2p.discovery_sections` doesn't hold one five-field list (small fix)

The setting's comment says "the floor keeps one whole list". A scope
list holds up to 4,096 scopes (`maxCoverage`). A five-field scope costs
2, so one five-field list of 4,096 costs 8,192, which is more than the
floor of 4,096. A node set to the floor would skip every listed peer
with more than 2,048 scopes in the five-field form, though not in the
four-field form. Nothing is refused, but the two forms now give
different results. **Suggested fix (either):** raise the floor to 8,192,
or count a five-field scope once. Either way the floor keeps one whole
list in either form, as the comment says.

## For the freeze list

Add to the bytes and rules that freeze at the first public tag
(`WHITE-001-first-public-release.md`):

- under `discovery5` 1: `U8 form ∥ (4: Count ∥ count × section) | (5:
  Count ∥ count × section5)` on the scope lists of direct follow
  replies, pongs, partial pongs and peer list chunks. Broadcast and
  relayed replies have no form byte.
- the rule that a reply never lists more peers than the request's peer
  list limit, across its chunks (D321).

## Handed to

Grey: W-46 and W-47 are doc lines. W-48 is one number in #669 (or a
cost change). Black: no consensus change.
