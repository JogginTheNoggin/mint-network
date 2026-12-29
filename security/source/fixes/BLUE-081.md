# BLUE-081: a discovery reply decodes within what the asker asked for and a budget of scopes

| Field | Value |
| --- | --- |
| Fixes | RED-191 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `661474b` (Credit series round 40 Part A) |
| Code | `f47f9c53` |
| Decisions | D321 |
| Review | No consensus change. Discovery replies only. An honest reply decodes as before: repliers already cut their peer lists to what was asked for, and a peer past the scope budget is left out, not refused. No depth limit. |

## Summary

- **`wire.ReplyBudget{Peers, Sections}`**, taken by the new `DecodeFollowReplyIn` and `DecodePeerListChunkIn` and spent across a request's chunks. The old `…For` functions decode with no budget, for tests and tools.
- **Peers.** Listing more than `Peers` fails as malformed before any listed peer is decoded.
- **Scopes.** A listed peer whose scope list does not fit what is left of `Sections` is read past and left out; a five-field scope counts twice. Kept lists are made at their size.
- **p2p.** `askFollow` and `askPeerList` give each request `replyBudget(PeerListLimit)`, so the verify ask (`NoPeers`) gets 0 peers. `Broadcast` and the relay check in `routeReply` decode with no peers allowed.
- **Setting.** `p2p.discovery_sections` (default 65,536, 4,096 to 1,048,576; `nodepolicy.BoundDiscoverySections`, `p2p.Config.DiscoverySections`).
- **Not built:** suggestions 3 and 4, and the `sendTips` note (see D321).

## Tests

- `TestBlue081AFollowYesToTheVerifyAskCannotFillTheHeap` (`pkg/p2p/blue081_test.go`): a raw peer answers the node's verify follow request with a 2 MiB follow yes listing 500 peers of 4,096 depth-0 scopes. The connection is closed, and the node allocates under 64 MB in all (seen: 8.7 MB). Without the budget it allocated 2.08 GB and kept the connection.
- `TestBlue081ADiscoveryReplyDecodesWithinItsBudget` (`pkg/wire/blue081_test.go`), in both forms:
  - peers listed to an ask for none fail as malformed, allocating under 1 MB;
  - 65 peers to an ask for 64 fail;
  - 64 crafted peers keep 16 (8 five-field), allocating about 7 to 8 MB;
  - an honest reply decodes unchanged.
- `TestBlue081TheDiscoveryBudgetIsHeldToItsRange`: the setting's range, and each ask's budget.

Each of these reverts makes a test fail:

- `askFollow` decoding with no budget;
- no check on the peer count;
- no skip past the scope budget;
- the budget not spent.
