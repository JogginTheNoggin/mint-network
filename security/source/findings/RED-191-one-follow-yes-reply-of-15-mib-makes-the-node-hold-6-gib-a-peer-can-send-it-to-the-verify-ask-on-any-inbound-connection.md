# RED-191: one follow yes reply of 15 MiB makes the node hold 6 GiB; a peer can send it to the verify ask on any inbound connection

| Field | Value |
| --- | --- |
| Severity | High. Any connection, inbound included, before it is verified, can make the node allocate gigabytes and likely be killed for running out of memory. No proof of work, no stake. D319 doubles a cost that was already there (3.1 GiB before, 6.4 GiB now, from the same 15 MiB) |
| Label (triage) | **In-round** (proposed). The round's own change (the five-field form, D319) makes it more than twice as bad, the round's notes asked Red to check exactly this bound, and the fix is a small decode bound. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ f47f9c53 (BLUE-081) |
| Found | Credit-series Round 40 Part B, on `main` @ `661474b` (#668, D319 / S6-15) |
| Area | `pkg/wire/discovery.go` (`decodeSectionsFor`, `decodeSections`, `decodePeers`, `DecodeFollowReplyFor`, `DecodePeerListChunkFor`); `pkg/p2p/discovery.go` (`verifyPeer` → `askFollow`, `askPeerList`, the relay check at line 302) |
| For Black | No consensus rule is touched. Discovery replies only |
| Tested | Yes. A throwaway wire test and a throwaway end-to-end test against a running node |

## What is wrong

A scope list in a discovery reply is bounded only by its count: `r.Count(maxCoverage, 1)`, at most 4,096 sections, each at least **one byte** (a depth-0 section is the depth byte alone). A reply also lists peers, up to `maxItems` (65,536), each with its own scope list. Nothing bounds the sections in the whole body, so a body can hold about one section per byte.

Each decoded byte becomes a struct:

- four-field: one `Section` (about 105 bytes);
- five-field (D319): one `Section5` (137 bytes) **and** its four-field copy from `To4()` (a depth-0 section converts), about 242 bytes.

A frame is accepted up to `wire.MaxFrame` (16 MiB). Nothing checks a reply body against the `ChunkSize` this node asked for (1 MiB by default). `askFollow` decodes the whole body, peers included, even when it asked for `NoPeers`.

`verifyPeer` runs `askFollow` on every new connection, inbound included, once per followed scope, each in its own goroutine. So the peer that just connected chooses the reply. It lists `discovery5` in its hello to get the five-field decode.

## Measured

Body: no contact, an empty scope list, then 4,055 peers, each with contact `a:1` and 4,096 depth-0 sections (about 15 MiB, under the frame limit).

| Test | Form | Body | Result |
| --- | --- | --- | --- |
| Wire, `DecodePeerListChunkFor` | four-field | 16 MiB | 16.7 million sections, **2.0 GiB live** after decode (7.0 GiB allocated in all) |
| Wire, `DecodePeerListChunkFor` | five-field | 16 MiB | 16.7 million sections twice, **4.5 GiB live** (15.8 GiB allocated in all) |
| End to end: a raw peer dials a running node and answers its verify follow request with a crafted follow yes | four-field | 15 MiB | node heap peak **+3.1 GiB** |
| Same | five-field (`discovery5` in the hello) | 15 MiB | node heap peak **+6.4 GiB** |

On a node that follows k scopes, `verifyPeer` asks k follow requests at once, and the peer can answer each of them this way. Several connections multiply it again.

## Suggested fix (Red does not implement)

Any one of these helps. The first is the real bound.

1. **Bound the sections in a whole body**, not just in one list. For example, `decodePeers` and `decodeSectionsFor` share a budget of `maxCoverage` sections per body (or per peer list chunk), and fail past it. An honest reply lists a few peers with a few scopes each.
2. **Decode a follow reply for the variant asked.** For `NoPeers` (the verify ask), fail on a peer count above 0 before any peer is decoded.
3. **Refuse a reply body larger than the `ChunkSize` this node asked for** (1 MiB by default), before decoding. This alone cuts the cost about 16 times, but 1 MiB still decodes to about 400 MiB five-field, so it is not enough alone.
4. In the five-field form, keep only one copy (`Policies5`, with `Policies` worked out when needed), or skip the `To4()` copy for depth 0 to 2, where both forms say the same thing.

A regression test could send the crafted follow yes to a node's verify ask and expect the connection to be closed as malformed, with heap growth below a few MiB.

## Checked and not found

- **RED-190 re-tested under D317**: an item of another batch now goes at once (67 µs, was 4.03 s behind 40 releases); an item of a batch whose release still waits goes behind it, as designed.
- The five-field form is only used where both hellos list `discovery5` and only on direct replies. A broadcast or relayed reply stays four-field on both sides (`Broadcast` and the relay check decode four-field; `replyFollow` encodes four-field when `m.Hops > 0` or `q.Broadcast`).
- An unknown form byte fails the decode.
- D318 `sendTips` is bounded at 4,096 and only for verified peers that list credit-items and cover the series; the keep-waiting re-ask by an entry's own hash goes through `redoKindLocked`, bounded by `redoMax`.

## Resolution

Fixed by BLUE-081 (D321). Suggestions 1 and 2 are built, as one `wire.ReplyBudget` per request, spent across its chunks:

- **Peers.** A reply that lists more peers than the request asked for fails as malformed before any is decoded. The verify ask, a broadcast and a relayed reply ask for none.
- **Scopes.** The scopes of listed peers kept are bounded by the new setting `p2p.discovery_sections` (default 65,536, 4,096 to 1,048,576; a five-field scope counts twice). A listed peer whose list does not fit is read past and left out, not refused.

In the test, a peer answers the verify ask with a 2 MiB follow yes listing 500 peers of 4,096 depth-0 scopes. The node closes the connection having allocated under 9 MB in all; it was 2.1 GB before the fix. At the wire level, 64 such peers asked for decode to 16 kept (8 five-field) in about 7 to 8 MB.

Suggestions 3 and 4 are not built (see D321). The unfiled `sendTips` note is left as it is: it is bounded at 4,096 and only for verified peers.

Tests: `TestBlue081ADiscoveryReplyDecodesWithinItsBudget`, `TestBlue081AFollowYesToTheVerifyAskCannotFillTheHeap`, `TestBlue081TheDiscoveryBudgetIsHeldToItsRange`.
