# Credit-series Round 37: compatibility review (White, Part D)

## Summary

White's on-call review for Part D, alongside Black, of D312 (#657, S6-06
and S6-07) on `main` @ `bf05546`: layers ask types 82/83 behind
`credit-items` 6, their paging, and the first-reply-claims-the-ask change
for batch and layers asks (Black's R35 D note).

**Verdict: compatible, with one condition (W-43).** The new types follow
every growth rule from R35 (D311). An older peer is never sent type 82,
and ignores 82/83 if it gets them anyway. No byte form, header form or
stored format changes. The condition is a peer-policy issue between two
honest v6 nodes, not a wire problem: the asker does not pace its layers
asks, but the answerer charges each one to its request budget.

Checks White ran at `bf05546`: `go build ./...`; `go test ./pkg/wire
./pkg/tally`; `go test ./pkg/p2p -run
'Layers|BatchAsk|C21|Claim|Scope5|TargetHeld'`. All pass.

## What White checked

- **Gating.** `canAskLayers` sends type 82 only to a peer listing
  `credit-items` ≥ 6. `wire.Has` compares with `>=`, so a v6 peer also
  gets batch asks (v5) and every earlier credit-items form. That is the
  rule the code already relies on: each `credit-items` version includes
  everything below it. Dispatch ignores 82/83 on a build that does not
  know them.
- **A layer is fully named by its nonce.** A layer's hash is
  `H(TagLayer, level, target, nonce)` (`pkg/layer/level.go`), so a reply
  that carries only nonces is enough. The ask's level and target supply
  the rest. Nothing in a layer is left out.
- **Request ids.** The ask carries a random nonce, so each page has its
  own request id (no false repeats). `RequestID` uses the 4-field series
  section (depth 2, checked by the answerer), so it is the same on
  `scope5` and older links.
- **Paging.** `From` is a position in the answerer's own arrival order.
  Each fetch goes to one peer, so the asker never mixes positions from
  two peers. The answerer only appends to that order, so the pages stay
  stable while a fetch runs. A repeated page ends the fetch (`seen`),
  with no page cap (no depth limits).
- **Claim-first-reply.** Dispatch claims an open batch or layers ask on
  its first reply. A second reply with the same request id is charged
  and then ignored. Every build sends exactly one reply per ask (`Chunk`
  1, `FlagLast`), so no honest peer is affected. Peer policy only.

## Growth rules (D311) on the new forms

| Rule | Layers ask/reply | Holds |
|---|---|---|
| W-39, header form values | no new header form; depth-2 section, form 4 | yes (n/a) |
| W-40, unknown kind answered empty | a level past `LevelTx` decodes (`Known()` false) and gets an empty last reply, no offence | yes |
| W-41, reply cap only with a version bump | `MaxLayersReply` (256) refused above it, rule written in D312, `wire.md` and the code | yes |
| W-42, trailing bytes malformed | `DecodeLayersAsk` and `DecodeLayersReply` call `Finish` | yes |

A newer asker can't tell an empty reply for an unknown level from a
target with no layers. That's the same trade-off W-40 accepted for batch
asks, and it is fine.

## W-43 (condition): an honest v6 asker can run over a v6 answerer's request budget

**What happens (traced in the code, not measured):**

- The answerer charges each layers ask as a request (D312, dispatch:
  `budgetKind(82)` is `KindRequest`). The default budget is 600 a minute
  per peer (`pkg/tracking`), shared with credit asks, batch asks and
  history requests.
- The asker queues up to 4,096 targets per peer (`maxLayerWants`). It
  keeps 16 open and sends the next as soon as each reply arrives
  (`pumpLayers`). Paging adds one more ask per page. Nothing paces this
  except round-trip time. At 50 ms RTT, 16 in flight is about 300 asks a
  second.
- A large chase or entry fetch (for example after a reconnect) can
  therefore pass 600 asks within seconds. Past the budget, the answerer
  drops each ask without a reply, so the asker waits `askTTL` (30 s) per
  dropped ask. The answerer also gives the asker an `OverBudget` offence
  (severity 1, once a minute). With the default limits (time-out at 10),
  ten minutes of this times out an honest peer of the same build.
  Budgets are settable, so a node with a lower request budget hits this
  sooner.

**Suggested fix (peer policy, no wire change), before this path is
relied on:**

- (a) Preferred: pace layers asks per peer on the asker's side. For
  example, a settable `LayersAskRate` with a floor and a ceiling,
  defaulting to a share of the default request budget (say 300 a
  minute), and counting batch asks against the same pace. The queue
  already exists; only its release rate changes.
- (b) Also worth it: count a layers ask on the answerer as one unit of
  its own budget kind, sized to its reply (up to 2 KB), instead of
  sharing `KindRequest` with history requests.

Either way, add a test in which an asker with more than 600 queued
targets fetches all of them from a peer with default budgets, without
getting an offence.

## Note (no change asked): a target forgotten in the middle of a fetch

If the answerer's tally forgets a target (`Tally.Forget`) between two
pages and counts it again, the positions start over. A later `From` can
then skip layers. The asker stops at a short or empty page, and asks
again the next time the target becomes newly held. Nothing is lost for
good, so White asks for no change. It is listed here so the step-6
milestone tests don't assume one fetch always brings every layer.

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`), under `credit-items` 6:

- type 82: `Hash pool id ∥ U8 level ∥ Hash target ∥ U32 from ∥ U64 nonce`;
- type 83: `U16 count ∥ count × U64 nonce`, at most 256;
- the rule that each `credit-items` version answers every form of the
  versions below it.

## Handed to

Grey: W-43 needs a fix (a, with b optional) or a written reason it can
wait. The rest is clear. Black: no consensus change; W-43 is peer policy.
