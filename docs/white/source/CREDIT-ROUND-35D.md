# Credit-series Round 35: compatibility review (White, Part D)

## Summary

White's review, called in on call for Part D alongside Black, of three
decisions on `main` @ `5976040`:

| Decision | Item | What it changes | Verdict |
|---|---|---|---|
| D307 | S6-01 | `scope5` form byte, `Header.Batch`, release batch sections | **compatible** |
| D309 | S6-05 | batch ask types 80/81, `credit-items` v5 | **compatible, with suggestions** |
| D310 | C21 | batch-ask paging fix (#651) | **compatible** |

**Nothing is breaking and nothing blocks the release.** An older peer
(one that lists neither `scope5` v1 nor `credit-items` v5) sees the same
bytes it saw before these decisions, and never receives type 80 or 81.
This closes the White review that CREDIT-ROUND-33D (S6-01) and
CREDIT-ROUND-34D (S6-05) list as owed, so Black can count it towards
confirming step 6.

Nothing is tagged yet, so the wire forms of `scope5` v1 and
`credit-items` v5 are still free to change. The findings below are cheap
now and become version bumps after the first public tag.

Checks White ran at `5976040`: `go build ./...`; `go test ./pkg/wire`;
`go test ./pkg/p2p -run 'Scope5|BatchAsk|C21|Waiting'`;
`go test ./pkg/seriesver`; `go test ./pkg/series -run 'ReleaseOf|VersionsOf'`.
All pass.

## D307: scope5 form byte (S6-01)

What White checked:

- **Both sides switch at the same point.** The `scope5` flag on a peer
  is set in `handshake` only when both hellos list `scope5` v1. Hellos
  go through plain `WriteFrame`/`ReadFrame`, and no message is sent
  before the peer's hello is read, so neither side can send a form byte
  the other does not expect.
- **Old peers get identical bytes.** Without the flag, `EncodeFor`
  writes the 4-field header with no form byte, byte for byte as before
  D307. A test covers this.
- **Request ids do not depend on the link.** `RequestID` is computed
  over the 4-field `Section` (a form-5 section is narrowed with `To4`
  first), so a request id is the same whether the ask came over a
  `scope5` link or not, and answers can be matched across mixed peers.
- **Strict decoding.** Form 5 is only accepted at depth 3 or more with a
  non-zero batch, and an unknown form value is malformed.
- **Releases carry their batch id**, computed from the batch, never
  taken from the header, so a wrong `Header.Batch` cannot change what a
  release means.

### W-39: write down how a new form value is added (rule, no code)

An unknown form byte is malformed, so the peer is charged or
disconnected. That is the right reading for v1, but it means a future
form 6 sent to a `scope5` v1 peer ends the link. **Suggested fix:**
add one line to D307 and to `docs/white/source/WHITE-002-version-and-features.md`:
"A new header form value is sent only to peers that list a higher
`scope5` version; form 4 and form 5 stay valid at every later version."
No code change.

## D309: batch ask types 80/81 (S6-05)

What White checked:

- **Gated on both sides.** `askBatch` sends type 80 only to a peer that
  lists `credit-items` v5 (`canAskBatch`). An older peer never sees it,
  and if it did, dispatch ignores unknown types, so even a misbehaving
  sender could not make an old peer drop the link.
- **The reply matches an open ask** by request id. A reply to no open
  ask is ignored, not charged.
- **Bounded.** An ask names one series section (depth 2, checked), a
  reply holds at most `MaxBatchReply` (8) releases, and a peer holds at
  most 16 open asks.
- **Empty answers for series not followed**, as a pool request is
  answered, so a node does not reveal which series it follows by
  dropping asks.

### W-40: an unknown ask kind costs the asker an offence

`DecodeBatchAsk` refuses a kind outside 1 to 3 as malformed, so the
asker is charged or disconnected. If a later version adds kind 4, a v5
node will punish a newer node that asks it, unless the newer node
checks the version first. **Suggested fix (either is fine, choose
before the tag):**

- (a) Preferred: decode an unknown kind without error and answer it with
  an empty reply (`FlagLast`, no releases), no offence. A newer asker
  then learns "not answered here" and can fall back to kind 1 to 3.
- (b) Or keep the strict check and add to D309: "A new ask kind is sent
  only to peers that list a higher `credit-items` version."

### W-41: the reply size cannot grow without a version bump

`DecodeBatchReply` refuses more than 8 releases as malformed. A later
release that raises `MaxBatchReply` would be charged by every v5 node
it answers. **Suggested fix (optional, only before the tag):** add a
`U8 max` field to the ask (the most releases the asker takes in one
reply, 1 to its own cap), and have the replier send at most
`min(max, its own cap)`. Then either side can change its cap without a
new version. If the team prefers not to change the form now, add to
D309: "`MaxBatchReply` changes only with a `credit-items` version
bump."

### W-42: trailing bytes on an ask are refused (rule, no code)

`DecodeBatchAsk` calls `Finish`, so an ask with an extra field is
malformed at v5. That is correct for a frozen form, but it means any
added field (including the one in W-41, if it comes after the tag)
needs `credit-items` v6. **Suggested fix:** state this in D309, next to
the field list. No code change.

## D310: C21 paging fix (#651)

Behaviour only; no byte form or wire layout changes. Paging continues
only while a page brings a version this node keeps and did not hold,
with no cap on pages (no depth limits). A reply to the node's own open
ask is not charged to the replier (`hasBatchAsk`). The pages are
requested with the same type 80 form, so a v5 peer without #651 answers
them exactly as before. **Compatible.**

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`):

- the `scope5` v1 header form byte (values 4 and 5) and the `Section5`
  layout;
- type 80 body `U8 kind ∥ U64 serial ∥ U32 from ∥ U64 nonce` (plus
  `U8 max` if W-41 is taken) and type 81 body
  `U16 count ∥ count × Bytes release`, under `credit-items` v5.

## Handed to

Grey: W-40 and W-41 need a choice before the tag (code or a written
rule). W-39 and W-42 are doc lines. Black: none of these is a consensus
change; they are wire rules between peers.
