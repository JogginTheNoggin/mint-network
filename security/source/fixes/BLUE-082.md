# BLUE-082: batch scopes are split within the reply's scope budget, and the book looks scopes up by set

| Field | Value |
| --- | --- |
| Fixes | RED-192 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `deadb20` (Credit series round 41 Part A) |
| Code | `2162bf8` |
| Decisions | D324 |
| Review | No consensus change. Discovery and the peer book only. No depth limit. |

## Summary

- **`splitBatches(ss, left *int)`** takes each scope it returns from `*left`, and splits a batch named again in the list only once.
- **`splitListed(pe, bud)`**, for listed peers in `askFollow` and `askPeerList`, first gives back the `len(Policies5)` that the decode counted for the four-field copy, then splits from `bud.Sections`. That budget is shared by every listed peer of the request.
- **`split5`**, for the replier's own list, keeps its own limit of `p2p.discovery_sections`, as before.
- **`Book.add`** builds a set of the record's scopes, so adding n scopes to a record of d costs n + d.
- **Not built:** a per-record scope bound (see D324).

## Tests

- `TestBlue082BatchScopesSplitWithinTheReplyBudget` (`pkg/p2p/blue082_test.go`), on a node following 4 batches of 64 pools:
  - 512 batch scopes in one list split to 256;
  - 64 listed peers from a budget of 1,000 keep 1,256 in all (16,384 before);
  - a pool list whose decode spent the budget to the last is still kept;
  - a four-field list is untouched.
- `TestBlue082AddingScopesIsNotQuadratic` (`pkg/peers/blue082_test.go`): 65,536 scopes over 4,096 pools take at most 4× (plus 50 ms) what 4,096 take, and each is kept once. Seen: 25 ms against 11 ms; with the scan, under `-race`, it was 9.8 s against 0.66 s.

Each of these reverts makes a test fail:

- the linear scan in `Book.add`;
- a repeated batch split again;
- a fresh limit for each listed peer;
- no give-back of the counted copy.
