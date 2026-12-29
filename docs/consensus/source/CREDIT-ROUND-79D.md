# Credit-series Round 79, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 79. There was no Part C: Red's
only finding, RED-220, is backlog (#926). White reviews #911's RPC
changes beside this review.

- `main` at `189e8d9`, from the lead's lanes:
  - **#917 (follows lane, D487, D488):** S9-26. A rival batch version
    made heavier only by batch layers now wins on every node.
  - **#914 (suite lane, D474, D475):** C44's turned-away case on a small
    implied test series; `pushHeld` waits for the pool entry too.
  - **#921 (sim lane, D476, D477):** S9-24's whole-step test through the
    CLI and RPC; S9-22's case joins the step 8 joins.
  - **#911 (follows lane, D478 to D481):** CLI reads for the GUI,
    `poon credit batch`, `poon policy build`, S9-03's first part.
  - **#905 (pins lane, D482, D483):** S9-17, S9-19, S9-21 docs.
  - **#925:** records, and D495 (the owner's W-51 answer).
- **Red's #926:** RED-220, backlog.

**Result: 7 clear, 0 blocked. S9-26 is clear and closes a loss, but each
ask it adds fires once, so C47 is set for R80 A. RED-220 is node policy,
backlog, with terms. Nothing needs the owner: W-51 is answered (D495),
and its wire change brings Black and White to R80's Part D.**

- **Nothing in this round changes what is valid, weighed or selected.**
  D487 and D488 add pushes and asks; each layer an ask brings is checked
  in full and counted as any other. Selection reads no stated weight.
  The rest is tests, CLI, RPC reads and docs.
- **No wire or byte form changes.** S9-26 uses types 14, 80 to 83 as
  they are. `POST /v1/policy/build` (D480) is a new RPC route that saves
  node.json in its existing form; White reviews it.

## S9-26 (D487, D488): clear, closes a loss

Before, a batch layer counted at one node was never told to anyone, and
a version taken from a peer, or stated heavier, never had its batch
layers asked. So a rival made heavier only by batch layers won only
where the layers were added: nodes with the same versions selected
differently, and the heavier one was never pulled. That is R8 B2's class
(a heavier history offered but never taken). Found by S9-24's test.

| Check | Round 79 |
| --- | --- |
| A counted layer is told | `ObserveBatchLayers` fires on every layer `AddBatchLayer` counts, from the RPC, a peer or a bounty. The host pushes that version's release again after `batchLayerPushDelay` (one second, once per version per burst). Relayed: each node that counts the layers pushes too |
| A push asks | `passHeld`: a push of a held version, with two or more versions of its batch number held, asks the pusher for that batch's versions (`askDropped`, one open ask per batch number). An answer to a versions ask starts none (C12.1c) |
| A stated weight asks, never selects | `handleBatchReply` asks the batch layers of a held version stated heavier than its own `From` here. `statedHeavier` only starts an ask |
| A rival taken asks | `wantVersionLayers`: the rival's layers, and with the first rival of a batch number the held version's too |
| Late connect | `sendReleases` pushes every release and held rival on connect, so the same `passHeld` path runs |
| Paging past held layers | A page of only held layers asks the next page while it starts no further than the node's own count. For an honest peer that always holds: every fresh layer counted raises the count, so the peer's distinct list so far never passes it. Only a peer listing duplicates or more held layers than exist is stopped, and it has nothing more to give |
| Order | A version's batch layers page in arrival order (`Holder.LayersPage`), so a layer counted after a page was sent comes at the end. Per link, the last page goes out before the push that follows the new layer, so the paging ends before that push asks again |
| Implied series | No batch versions or batch layers; untouched |
| Tests | `TestS926*` (rival taken, held version stated heavier, a chain of three nodes going B, A, B), each shown failing without its fix; S9-24's rival clause on every node |

**Clear. S9-26 is done.** It closes a loss and adds asks only.

### C47 (new, mandatory in R80 A): batch layer asks that never end

Every trigger S9-26 adds fires once. Nothing in `pkg/p2p` asks for a
version's batch layers again later: the only batch-level uses are the
layers ask, its reply and the retake probe, which covers only versions
taken again on a stated weight. So a node stays on the lighter version,
while its peer serves the heavier one, until some node counts another
layer or the link reconnects, in each of these cases:

1. the release push is dropped (the release budget, or a full inbox);
2. the batch layers ask goes stale after `askTTL` (a slow peer):
   `pumpLayers` deletes the want and queues nothing again;
3. `layersAskLocked` refuses, or the wants queue is at `maxLayerWants`.

That is the class C44 closed for pools, where a lost push is found by
the sweep. Round 79 is strictly better than before, so this blocks no
merged work. The Grey lead was told during this Part D.

| Term | |
| --- | --- |
| C47.1 | A paced check that never stops: for each batch number with two or more versions held, ask each peer for that batch's versions on a rotation at the ask pace, so the stated weights start D488's layer asks again. A pace, never an end |
| C47.2 | A batch layers ask that goes stale or is refused is tried again with a doubling wait while the version is held and the peer is here, never dropped |
| C47.3 | A test where the first push (or the first layers reply) is lost, and the node still ends on the heavier version |
| C47.4 | Nothing valid, weighed or selected changes: asks only |

## RED-220 (backlog, agreed, with terms)

A peer that states a version heavier gets a batch layers search from
`From` 0, ⌈n/256⌉ asks, each time a push asks for versions (at most one
versions ask per batch number per `askTTL`). A liar can repeat it for
nothing.

- It is node policy: what a node asks for and how often, under the ask
  pace. It changes nothing valid or selected. Same class as RED-219.
  **Backlog, agreed.**
- **Terms for the fix, when it is taken:**
  - Remembering the stated weight a search ran for is safe only with
    RED-219's rule: remember whether it finished, and run again when the
    stated weight rises, the last search brought something fresh, or it
    did not finish. A search that stopped partway, went stale or was
    refused is not done (and C47.2 retries it).
  - Paging from the node's own count first is safe only if it then goes
    on from 0 up to that count when the version is still lighter here
    than stated. The peer's order is its own, so a layer this node lacks
    may sit before position n. Starting at n and stopping at the end
    would never ask for it: a loss.
  - `TestS926*` still pass.

## The other lanes

- **D474, D475 (#914):** C44's turned-away join on a 32-pool implied
  copy; every other implied case keeps the testnet's shape, so C46.2's
  coverage holds at both ends. Plain `pkg/p2p` now fits the default 10
  minutes (R78 D's note). Test only. **Clear.**
- **D476, D477 (#921):** S9-24's whole-step test on a real 3-node
  cluster through the CLI and RPC, at every step 8 floor and ceiling,
  both kinds of series, pool-wide on and off, with kills (`S924_ALL`
  in CI's long step). S9-22's case joins `step8Joins`. Black R76 D
  amendments 1 and 4 are met as far as they go; "no node sends a
  pool-wide type" waits on S9-04. **Clear, partly done.**
- **D478 to D481 (#911):** reads that print RPC replies; `poon credit
  batch` reads the node's copy; `poon policy build` sets only what this
  node builds (G17.4), checked whole, saved in node.json's existing
  form; old names and subcommands dropped after GUI White confirmed
  G9-01, G9-09 and G9-11. White reviews the RPC side. **Clear.**
- **D482, D483 (#905):** docs; record sections keep their old ids and
  names, and no content is lost. **Clear.**
- **D495:** the owner chose W-51 option A. S9-23 runs in R80 A. It
  changes the wire, so Black and White are in R80's Part D, with
  S8-20's done test (a peer below the floor refused at the hello with a
  clear reason; every release still reaches every peer at the floor).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #917, S9-26 (D487, D488) | clear, **done** | Closes a loss; asks only; layers checked in full; paging can't stop early for an honest peer |
| 2 | S9-26's asks fire once | **C47 set, R80 A** | A lost push, a stale or refused layers ask leaves a node lighter until a new layer or a reconnect |
| 3 | #926, RED-220 | clear (backlog, agreed) | Cost, not a fork. Remember "finished"; paging from n must wrap to 0 |
| 4 | #914 (D474, D475) | clear | Tests only; C46.2's coverage kept |
| 5 | #921 (D476, D477) | clear, S9-24 partly | A real cluster at every floor and ceiling |
| 6 | #911 (D478 to D481) | clear | CLI and RPC reads, node policy; White on the RPC |
| 7 | #905 (D482, D483) | clear | Docs |

## Notes

- **For Grey (R80 A):**
  - C47 (above) is mandatory, beside S9-23.
  - RED-220 is backlog, with the terms above.
  - R80's Part D needs Black and White (S9-23 changes the wire).
- **Next ids:** C48.

## How Black checked

All on `main` at `189e8d9`.

- **Code read for S9-26:** `batchlayerpass.go` whole; the `layersask.go`,
  `release.go`, `batchask.go`, `node/switch.go` and `seriesver.go`
  changes; every `LevelBatch` use left in `pkg/p2p` (the layers ask, its
  reply, the retake probe, a bounty guard); `sendReleases` on connect;
  `Holder.LayersPage` (arrival order); the one inbox worker
  (`workLoop`), so one link's messages are handled in order.
- **For C47:** `pumpLayers` (a stale ask deletes its want),
  `wantBatchLayers` (dropped at `maxLayerWants`), the release budget and
  inbox drops in `peer.go`, and `askDropped`/`doneVersions`.
- **RED-220:** `handleLayersReply`'s paging and `heldLayersPast`.
- `go vet ./...` passes.
- Plain `go test -count=1 ./...` at Go's default timeout passes:
  `pkg/p2p` 353 s, `pkg/cli` 184 s, `pkg/sim` 60 s. R78 D's timeout note
  is closed (D474).
- `go test -race -count=3 -run TestS926 ./pkg/p2p` passes (19 s).
