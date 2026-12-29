# RED-153: An explicit batch chain reaches a new node one batch per connection, and past 4096 releases a connect overflows the send queue

| Field | Value |
| --- | --- |
| Severity | Medium (a node that joins a growing series with an explicit chain cannot catch up. Credits in the batches it lacks stay "waiting", so their payments do not reach it. Past about 4096 batches, every connection between two followers fails) |
| Status | fixed |
| Found | Credit-series Round 2 Part B, on `main` @ `d3ea39c` (D235) |
| Area | `pkg/p2p/release.go` (`sendReleases`, `handleRelease`), `pkg/p2p/releasequeue.go`, `pkg/p2p/peer.go` (`send`) |
| Fixed by | `claude/project-thread-ggo8dt` @ df3fcb3 (BLUE-053) |
| For Black | Not a rule. No consensus effect: a node that lacks a batch only waits (SB 8.2). |

## What is wrong

Before D235, a growing series kept only the newest release, which proved every part before it. An explicit chain now keeps every release (each carries fields nothing else gives), and on connect `sendReleases` sends all of them back to back. On the receiving side:

1. `handleRelease` runs `CheckReleaseSigned` as each release arrives. For an explicit chain, a release past the next batch returns `ErrBatchWaiting` and is dropped.
2. The first release that checks (the next batch) goes to the release queue, which takes it in a worker. Until the worker has taken it, every following release in the burst is still past the next batch, so it is dropped as waiting. The queue's "only the highest of a burst" rule (RED-078) does not help: it holds a higher release whose previous batch is missing.
3. Nothing asks for the batches again. Batch requests (G14.3) come in a later step.

So each connection delivers about one batch. A node gets the rest only by reconnecting once per batch, or when the issuer releases a new one (and that one is past the next batch too).

On the sending side, `send` closes the connection with `errQueueFull` when the queue (`QueueSize` 4096) is full. `sendReleases` queues every release at once, so a chain of more than about 4096 releases closes every connect to a follower before the hello traffic settles.

## How I checked it

A throwaway p2p test (copy kept by Red) builds an explicit series (1 to 2 pools of 4 credits, open, with an issuer and no rotation). Node a takes N releases through `AddRelease`, then b connects and waits 5 s:

```
N = 20:    b holds 1 of 20 batches; both still connected
N = 1000:  b holds 1 of 1000 batches
```

The queue overflow at more than 4096 releases is a code read. Building 4600 releases into one node did not finish in 280 s (see RED-154).

## Suggested fix (Blue's call)

- On the receiving side, hold releases past the next batch, bounded per series and per peer (a node-policy setting with a floor and ceiling), and take them in order once the batch before arrives. They are signed by the issuer of the chain they name, so the witness can be checked against that chain once the previous batch is held.
- On the sending side, send the releases a peer lacks in pages that respect the send queue, or answer a "releases from batch k" request (part of G14.3's batch requests) rather than pushing the whole chain on connect.
- Add a test: a new node catches up an explicit chain of a few thousand batches over one connection.

## Not tested

Catch-up by announcement alone (the issuer releasing while the node is connected) is a code read: a new release is past the next batch at a node that lacks the middle, so it is dropped the same way.

## Resolution

Fixed by BLUE-053 (D236), as suggested. Releases past the next batch are held (`pkg/p2p/releasechain.go`): at most `p2p.held_releases` per series (64 to 1,048,576, default 4096), 4 per batch number and 64 MiB, keeping the batches nearest the next. One worker per series takes them in order, each checked in full when its turn comes. A peer whose held release does not check loses the rest it passed on. `sendPaced` sends releases at 10 a second (half the default entry budget, which releases count against) and never past half the peer's send queue, on connect and when a run is passed on. Asking for missing batches is left to the batch requests (G14.3): a release dropped on the way waits for the next connect. Tests: `TestBlue053ExplicitChainCatchesUp` (3,000 batches over one connection, 256-message send queue), `TestBlue053ReleasesPacedWithinBudget`.
