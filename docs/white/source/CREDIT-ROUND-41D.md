# Credit-series Round 41: compatibility review (White, Part D)

## Summary

White's on-call review for Part D, alongside Black, covers two changes:

- D323 on `main` @ `deadb20` (#672): following a batch, with a whole
  batch sent as one five-field batch scope in the hello's scope list and
  in direct discovery replies.
- Blue's #673 (D324, head `4ab1a41`, open): batch scopes are split
  within the reply budget, and the peer book looks scopes up by set.

| Decision | What it changes | Verdict |
|---|---|---|
| D323 | batch scopes in five-field lists; `follow` by batch | **compatible, with one condition (W-49)** |
| D324 (#673) | split within the reply budget; book by set | **compatible** (behaviour only) |

**No bytes change.** A batch scope is a form-5 entry that `scope-lists` 1
and `discovery5` 1 already allowed. A node without either feature sees
nothing new. In a hello scope list, an R39 or R40 build already matches
a batch scope (D314). In a discovery reply, it reads a batch scope as
nothing. No build of those rounds is out, so that costs nothing.

**The condition is about two nodes of this build, not older ones.** A
batch scope can only be read by a node that knows that batch. Before
D323, the same coverage went as pool scopes, which any reader could
take. Now a reader that has not taken the batch's release yet reads the
reply as covering nothing. That can drop an honest peer (W-49). It is a
peer-policy fix, with no wire change.

Checks White ran: `go build ./...`. At `deadb20`: `go test ./pkg/wire
./pkg/node` and `go test ./pkg/p2p -run
'Batch|Scope|Discovery|Follow|Blue081|PeerList'`. At `4ab1a41`: `go test
./pkg/peers` and the same `pkg/p2p` run with `Blue082`. All pass.

## D323: what White checked

- **Same forms, same versions.** `joinBatches` turns the pool scopes that
  make up a whole batch (two or more pools) into one `BatchSection5`.
  That is depth 3 with a non-zero batch, which `decodeSection5` already
  accepts in both lists. Nothing new is written for a peer without
  `scope-lists` or `discovery5`.
- **Hello scope lists.** The receiver matches a pool item against the
  list with `Covers`, using the batch id it worked out itself. A batch
  scope covers every pool of that batch without the receiver listing
  the pools. R39 and R40 builds already behave like this, and so does
  this build.
- **Releases are not narrowed** by batch scopes (W-45, D320). A batch
  follower still gets the whole series' releases.
- **Inside a node a batch is its pools.** The book, categories, slots and
  archives keep four-field scopes, so no stored format changes.

### W-49 (condition): a reply that names a batch the reader doesn't know reads as covering nothing

**What happens (traced in the code, not run):**

1. A node follows a whole series and is still catching up, so it lacks
   the release of a recent batch B. A peer follows only batch B (D323
   `follow` by batch) and knows B's release.
2. The node verifies the new connection (`verifyPeer` → `askFollow`
   with `NoPeers`). The peer answers with a partial yes. On a
   `discovery5` link it writes B's pools as one batch scope
   (`policies5` → `joinBatches`).
3. The node splits that scope with `splitBatches`. `PoolsOf(B)` returns
   nothing for a batch it doesn't hold, so `rep.Policies` comes out
   empty. `res.answered` is then false, the peer "follows none of it"
   (`errNoOverlap`), and an outbound connection is closed.
4. The same happens on a ping. A partial pong whose scopes all split to
   nothing sets `gone`, and the peering for that scope ends.

Before D323, the peer sent B's pools as depth-4 pool scopes. `To4`
reads those without knowing B, so the node kept the peer and could
fetch B's release from it. The regression hits fresh and lagging nodes
hardest, which is when they most need peers. It only happens between
nodes of this build.

**Suggested fix (peer policy, no wire change, before the tag):**

- (a) A batch scope inside the asked scope that the reader can't split
  is still a part. Keep the peer as a partial follower of the asked
  scope (or keep the batch scope beside the four-field parts), so
  `askFollow` counts it as answered and `ping` doesn't set `gone`.
- (b) Then ask that peer for the batch's release (credit ask kind 4,
  by batch id). Split the scope again once the release is taken.
- Add a test: a node without batch B's release verifies a peer whose
  only coverage is B, and keeps it.

A writer-side fix (join only when the reader knows the batch) is not
possible, since the writer can't tell.

### W-50 (small, optional): the hello list's 64-scope check runs before joining

`scopeList` gives up when `len(h.coverage) > 64`, before `joinBatches`.
A node that follows three batches of 32 pools has 96 pool scopes, so
it sends no list, even though the joined list (three scopes) fits.
**Suggested fix:** join first, then check the 64-scope limit. No wire
change. Peers then narrow pool items for batch followers, which is what
S6-25 is for.

## D324 (#673): split within the budget

Behaviour only, and no form change.

- The split now spends the request's shared `ReplyBudget.Sections`. It
  first gives back the four-field copy the decode counted, so a full
  five-field list at the floor (8,192) is still kept, as W-48 asked.
- A batch named twice is split once. Past the budget, the rest is left
  out with no offence.
- The book's set lookup changes only cost.
- The replier's own list is still split with a fresh
  `p2p.discovery_sections`, one list per reply, which matches D321.
- Older peers send no batch scopes, so they are unaffected.

## For the freeze list

No new bytes. Add one rule to the bytes that freeze at the first
public tag (`WHITE-001-first-public-release.md`): "In a five-field
scope list, a batch scope (depth 3, batch set) names every pool of
that batch. A reader that can't place it treats it as a part it doesn't
know yet, never as nothing" (W-49).

## Handed to

Grey: W-49 needs the fix above (a, then b) or a written reason it can
wait. W-50 is optional. Black: no consensus change; W-49 is peer policy.
