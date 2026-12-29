# ORANGE-072: Step 6a measured; pushed pool items flow end to end, but relays were held to the per-peer budgets and a deep inbox cost 50 to 80 µs a message (both fixed here)

| Field | Value |
| --- | --- |
| Status | adopted: P1, P2 merged with #558; P3, P4 built in step 6b (D278) |
| Based on | `main` @ `1e2dfa9` (#555 round 15 fixes, BLUE-066/D275; #556 step 6a, D276), against `4a0e78b` (before Round 16 Part A) |
| Area | `pkg/p2p`, `pkg/tracking` |
| Effort | two small fixes prototyped on this branch, with tests and benchmarks; two notes for Grey |
| Decided by | Grey |

Credit-series Round 16, Part B. Grey's Part A merged #555 (BLUE-066,
D275: the version logs hold only what the pools hold, compacted after a
Prune and on start) and #556, step 6a (D276):

- Wire types 15, 16 and 17 push a credit entry, a pool entry and a
  leveled layer in the series section, only to peers whose hello lists
  `credit-items`.
- Each pushed item goes to the node's one home of the series' pools
  (`node.AddCreditEntry`, `AddPoolPage`, `AddLayer`). One that is held and
  new is a first delivery and is passed on to every other peer of the
  series with the feature. Anything else is dropped, with no offence and
  nothing kept as seen.
- The open-file check counts the version logs (ORANGE-071 P3).

The UNREVIEWED row asks Orange for the per-item cost through the wire and
the forwarding fan-out. Both are below, measured on real hosts of an
issuer-named (explicit) series, with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O8.2, O14.1).

## Summary

- **Pushed items flow end to end.** On a line of four hosts of an
  explicit series, 1,000 new pool entry layers pushed into the first host
  are counted by the last in 54 to 69 ms on main: 54 to 69 µs a layer
  through four hosts. Every host counts all of them, and none is flagged.
- **A relay was held to the per-peer budgets, and flagged over them.**
  A pushed item was charged to its sender's budget as it was read, like
  every pushed message: 6,000 layers a minute (`KindLayer`) and 1,200
  credit and pool entries a minute, shared with releases and old-style
  entries (`KindEntry`). A host passes on every item it takes to each
  peer, so each link carries every item the series makes. Once a series
  makes more than that, each host drops the excess from each peer and
  flags it `OverBudget`, though it only passed on what it took. With two
  senders pushing 8,000 new layers in two seconds into host a, a took
  them all, and b counted 79% of the weight a passed on and flagged a.
  Five such minutes in an hour put a under the Standard settings, and ten
  time it out. **P1, prototyped:** a pushed pool item spends its sender's
  budget only when it was not news (a repeat, an item of a pool no held
  version has, a layer on nothing held). `dispatch` only checks that the
  sender is within its budget. With it, b counts 100% and flags nothing,
  and a sender of repeats is still held to the budget and flagged.
- **The inbox copied its whole queue to take each share.** `inbox.round`
  took a queue's share (8 messages for priority peers, 1 for unlisted)
  and copied the rest of the queue into a new slice, so a deep queue cost
  its whole depth for each message. Taking a message from a queue of
  1,024 cost 52 to 81 µs from an unlisted peer and 7.6 to 8.9 µs from a
  priority one. This is older than step 6a, but pushed pool items are the
  first messages that arrive in bursts that fill a queue. **P2,
  prototyped:** take from the front of the slice and clear the slots
  taken: 0.56 to 0.66 µs at any depth. The four-host line then counts
  1,000 layers in 22 to 26 ms, and 1,000 repeats in 5.6 to 11.6 ms
  instead of 21 to 47 ms.
- **A repeat costs 1 to 3 µs in the node.** With no seen list in
  front, a repeated layer costs 1.0 µs through the node and the batch
  versions to answer Known, a credit entry 1.8 to 2.0 µs and a pool entry
  2.6 to 2.8 µs. Over the wire, with P2, a repeat costs 5.6 to 11.6 µs at
  the first host. A host takes each item once, and once more from each
  of its other peers of the series, so a seen list would save about 1 to
  3 µs per peer per item. That is not worth its memory yet.
- **Fan-out.** Each item is one message to each peer of the series with
  the feature: 188 bytes for a layer, plus the item's own bytes for a
  credit or pool entry. A host with d such peers sends each item d − 1
  times and takes it up to d times.
- **A burst over the inbox is lost until step 6b.** A burst larger than
  the inbox queue (1,024 messages) is dropped past it with no record.
  8,000 layers pushed in 35 ms reached 39 to 47% of their weight on main
  and 58 to 60% with P2, which drains the queue faster. A dropped item is
  not kept as seen, so it is taken when it comes again, but nothing asks
  for it until the requests of step 6b. See P3.
- **Nothing else moved because of Part A.** The benchmarks that read
  apart beyond their spread are in code Part A does not touch, except a
  start that takes 100,000 pool items in again, which is 12% slower
  (BLUE-066 prunes and checks the log on start).
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `4a0e78b`. Base and main alternated
over every package, 2 runs each. Main and the prototype alternated over
the new benchmarks and the end-to-end runs, 3 runs each, on an idle
machine. Medians or ranges are given.

### Pushed items end to end (`TestOrange072LayerRelay`, `ORANGE072=1`)

Four hosts in a line (a, b, c, d), following one explicit series
(`testutil.OpenChainParams`, 2 batches). A raw peer pushes a credit
entry and a pool entry of batch 1 into a, then 1,000 new pool entry
layers ground on that pool entry, as fast as it can write them (3 to 7
ms). The time is until each host's pools count the layers' whole weight.
Then the same 1,000 layers are pushed again, with one new layer behind
them on the same connection, and the time is until each host counts that
one.

| | Main: 1,000 new, last host | Prototype | Main: 1,000 repeats | Prototype |
| --- | ---: | ---: | ---: | ---: |
| Run 1 | 54 ms | 22 ms | 21 ms | 11.6 ms |
| Run 2 | 69 ms | 24 ms | 34 ms | 9.0 ms |
| Run 3 | 57 ms | 26 ms | 47 ms | 5.6 ms |

On main every host finishes within a few ms of a: the first host's own
inbox is the bottleneck. With the prototype, a counts the 1,000 layers
in 12 to 15 ms, and each hop adds 3 to 8 ms.

### The budgets on a relay (`TestOrange072RelayBudget`)

Two raw peers each push 4,000 new layers into a, in chunks of 200 every
100 ms (so the inbox always takes them whole), 8,000 in 2.06 s. a's one
peer is b.

| | a counts | b counts of a's | b flags a |
| --- | ---: | ---: | --- |
| Main (3 runs) | 100% | 78.6% | 1 OverBudget flag |
| Prototype (3 runs) | 100% | 100% | none |

b took 6,000 of the 8,000 that a passed on, the default `KindLayer`
budget, so it counted 78.6% of their weight. Credit and pool entries meet
the same limit at 1,200 a minute, shared with releases.

Pushed with no pacing (8,000 in 26 to 47 ms), a counts 39 to 47% of the
weight on main and 58 to 60% with the prototype. The rest was over the
inbox queue (1,024).

### Repeats in the node (`BenchmarkItemRepeat`)

| Item pushed again | Main | Prototype |
| --- | ---: | ---: |
| Pool entry layer (Known) | 1.0 µs | 1.0 µs |
| Credit entry (Known) | 2.0 µs | 1.9 µs |
| Pool entry (Known) | 2.7 to 2.8 µs | 2.8 µs |
| New pool entry layer (kept in the log) | 3.1 to 5.0 µs | 4.8 to 5.2 µs |

`BenchmarkPoolLayerRouted` reads the same on both: 4.8 to 5.7 µs through
the node, 1.8 to 2.2 µs into the creditpool.

### The inbox (`BenchmarkInboxDeep`)

The time to take one message from a queue holding q, one share at a time:

| q, category | Main | Prototype |
| --- | ---: | ---: |
| 64, priority | 0.65 to 0.68 µs | 0.33 to 0.35 µs |
| 64, unlisted | 3.3 to 3.4 µs | 0.41 to 0.45 µs |
| 1,024, priority | 7.6 to 8.9 µs | 0.42 to 0.46 µs |
| 1,024, unlisted | 52 to 81 µs | 0.56 to 0.66 µs |

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. The base runs
partly overlapped the first end-to-end runs, so their spread is wider
than usual:

- Slower: `GrindLeveled/sha256` +11 to 27%, `From/batches=1024` +15%,
  `HandleTxParallel/peers=1x` +16%, `BatchLayers/add/layers=1000` +11%.
- Faster: `CheckAll/in_order` −24%, `BuildTry/blake3` −19%,
  `HeadTreeSet` −17%, `Switch/moved=1000` −15%, `Version/batches=10`
  −16%, `New` −11 to 12%.
- `PoolItemLog/open/items=100000` +12% (326 to 363 ms): BLUE-066 prunes
  each version's pools after taking its log in, and checks the log
  against them.

Part A changes none of the code of the others. Between main and the
prototype only the inbox and the end-to-end runs moved.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The prototype is included because P2
changes the inbox every message goes through.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `4a0e78b` | 0, 0, 29, 61 | 1 | 5 |
| Main `1e2dfa9` | 1, 2, 18, 32 | 0 | 3 |
| Prototype | 2, 4, 10, 62 | 2 | 5 |

Every run agreed and none hung. The slow runs fell on different seeds on
each side (the base's on seeds 1 and 2, main's on 2 and 4, the
prototype's on 4), as in earlier rounds. The cluster runs the default
series, which is implied, so no pool item crosses the wire in them; the
end-to-end runs above are the explicit series' measure.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 23.3 and 23.3 s on the base, and 24.0 and 22.9 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Budget a pushed pool item only when it was not news (prototyped here)

`dispatch` charges every pushed message to its sender's budget of its
kind as it is read, and flags the sender once a window when it is over.
For step 6a's items that holds back an honest relay, which sends only
what it took. The prototype:

- `tracking.Tracker.Within` reports whether a sender may spend one more
  unit of a kind in the window, without spending it or flagging.
- `dispatch` checks `Within` for types 15 to 17 and drops the message
  when the sender is over. It spends nothing.
- `handleCreditItem` spends the budget (and flags, as before) for an
  item that was not taken: a repeat, an item of a pool no held version
  has or not indexed yet, one Missing or Deferred, a layer on nothing
  held, or one of a series the node does not follow. An invalid item is
  an offence, as before.

A new item still costs its sender work: a layer must reach the series'
layer floor, and an entry its entry floor. So the budget now limits
what costs nothing to send, and the network's item rate is limited by
the work in the items, not by each link. The check is made as a message
is read and the spend once it is handled, so a sender of repeats can go
over by what waits in the inbox, at most 1,024 messages. Node policy;
not consensus.

Tests: `TestCreditItemsBudgetOnlyWhatIsNotNews` (fails on main: the new
layers past the budget are dropped) and `TestWithinDoesNotSpend`.

### P2. Take inbox jobs from the front (prototyped here)

`round` now reslices each queue past the jobs taken and clears their
slots, instead of copying what is left into a new slice. `put`'s append
moves the live jobs to a new array once the old one is full, so memory
stays within about twice the queue limit. Tests: `TestInboxKeepsOrder`
and the existing p2p tests.

### P3. Count what the inbox drops (small, not built)

`dispatch` ignores `inbox.put`'s result. A message dropped there leaves
no trace, and for pushed items before P1 its budget was already spent.
Before step 6b brings the asks, a dropped pool item is only taken if
some peer sends it again. Two small changes:

- count the drops per category, and log them once a minute, so a node
  that drops items can be seen;
- for the other pushed types, spend the budget only when `put` took the
  message.

### P4. Push a host's own items (note for step 6b)

Pool items now enter a host only over the wire: no RPC or local path
calls `PassCreditItem`, so an item a host makes or is handed directly is
not passed on. When step 6b adds the local and requested paths, they
should pass on what they take through the same call.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `tracking`, `seriesver`, `engine`, `store`, `creditpool`, `rpc`,
`sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r16/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs: base
and main over all packages (`b-*`), main and the prototype over the new
benchmarks (`n-*`) and the end-to-end runs (`e-*`). The end-to-end runs
are `ORANGE072=1 go test -run TestOrange072 -v ./pkg/p2p/`, with
`O72_NODES`, `O72_ITEMS` and `O72_PACE_MS` to change their size.
