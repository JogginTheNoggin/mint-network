# RED-193: pendingOf compares every batch scope with every part, so one reply costs 66 ms, and up to 2 s under the peer lock

| Field | Value |
| --- | --- |
| Severity | Low. CPU only, with no crash, no fork and nothing stored. About 66 ms per follow yes or pong on any node. Up to about 2.2 s on a node whose followed series have batches with tens of thousands of pools known, and in `peerFollows` that time is spent holding the peer's lock (`p.mu`) |
| Label (triage) | **In-round** (proposed). It is new code this round (W-49, D325) and the fix is a few lines. If Grey prefers backlog because the common case is small, that is reasonable. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 129e1eb (BLUE-083) |
| Found | Credit-series Round 42 Part B, on `main` @ `8e4cd55` (#676, W-49 / D325) |
| Area | `pkg/p2p/batchscope.go` (`pendingOf`), `pkg/p2p/discovery.go` (`peerFollows` at line 751 under `p.mu`, `ping` at line 867) |
| For Black | No consensus rule is touched |
| Tested | Yes, a throwaway internal test timing `pendingOf` |

## What is wrong

`pendingOf(ss, s5)` finds which batch scopes of a replier's own list became stand-ins. For **each** depth-3 scope in `s5` (up to 4,096, `maxCoverage`), it walks **all** of `ss`, the split parts (up to `p2p.discovery_sections`, 65,536 by default). It does not stop at the first match. So the cost is (batch scopes) × (parts).

The replier chooses both:

- Batch scopes: any batch ids. Unknown ones each become one stand-in part (`pendingBatch`), so they also add to `ss`.
- Parts: random pool scopes under the series (each kept by `s.Contains`), plus every pool of each known batch it names (paged by C22, up to the budget).

It runs:

1. in `peerFollows`, **with `p.mu` held**, once per followed scope on every new connection (the verify ask);
2. in `ping`, on every pong (every 2 minutes for a priority peer).

## Measured

| Batch scopes | Parts | `pendingOf` | Needs |
| --- | --- | --- | --- |
| 2,048 (unknown) | 4,096 (2,048 stand-ins + 2,048 random pool scopes) | **66 ms** | nothing: any node, any series |
| 4,000 (unknown) | 65,536 | **2.2 s** | the node knows about 61,500 pools in batches the replier can name (C22 allows batches of any size) |

A peer that reconnects pays this once per followed scope each time. With `p.mu` held for seconds, whatever else takes that peer's lock waits, including work for that peer's own pushed items.

## Suggested fix (Red does not implement)

- Work out the pending set in `splitBatches` itself, where each stand-in is made (it knows which batch it stood in for), and return it with the parts. Or build a set of `ss`'s depth-3 pool ids once and look each batch up in it. Either makes the cost linear.
- In `peerFollows`, compute it before taking `p.mu`.

## Checked and not found

- **RED-192 re-tested** with C22/D324: the same 3 MiB peer list reply (64 peers × 512 batch scopes, 32 batches of 128 pools) now takes `askPeerList` **47 ms** (was 51 s), allocates 73 MiB (was 5.7 GiB), and no record holds more than 512 scopes (was 4,096). `Book.add` uses a set.
- The kind-4 ask for an unknown batch (`askPending`): bounded by `maxAsked` and not sent again while open. Its answer is only uncharged when it is the release of the batch asked for, which needs the issuer's signature, so a made-up batch id cannot be answered. It does grant the peer `answerCredit` (up to 256 releases outside its budget for `askTTL`) each time it names new unknown batches, at most at its ping rate. That is below its normal release budget, so it is a note, not a finding.
- Stand-in parts are kept out of the book (`withoutPending`, the `setCategory` skip). A stand-in can make a peer partial for a series, but a peer could already do that by naming any pool id under the series.
- `scopeList` caching (W-50) and the joining of batches before the limit; `noteTold` is bounded by `maxTips` and cleared after `sendTips`.

## Resolution

Fixed by BLUE-083 (D326). Both suggestions are met, the first by the set lookup:

1. **`pendingOf` is linear.** It puts the batch ids of the list's batch scopes in a set, then walks the split parts once. The result is the same.
2. **`peerFollows` works it out before taking `p.mu`.** Only the store into `p.pols` stays under the lock.

In the test, 4,000 batch scopes over 65,536 parts take 2.7 ms (2.27 s with the old loop), and 16 times the reply takes about 20 times as long, not 256 times.

Test: `TestBlue083PendingOfIsLinear`.
