# ORANGE-075: Step 6d measured; a chain that late hosts ask for now crosses each hop in turn (4 times slower at the fourth), and an item kept under a batch-of ask was dropped (fixed here)

| Field | Value |
| --- | --- |
| Status | P1 merged with it; P2's answer mark built for releases in step 6e (D284), entry chain answers built in step 6g (D288); P3 noted |
| Based on | `main` @ `a611a24` (#573 round 18 fixes, with ORANGE-074 P1, P2 and P4; #574 step 6d, D282), against `5c660dd` (the main of Round 18 Part B) |
| Area | `pkg/p2p` |
| Effort | one fix prototyped on this branch, with tests; two notes for Grey |
| Decided by | Grey |

Credit-series Round 19, Part B. Grey's Part A merged #573 (the round 18
fixes: ORANGE-074 P1 and P2, P4 built, RED-177 and BLUE-069) and #574,
step 6d (D282):

- A requested item, an answer to an ask, is taken but no longer passed on
  (G15.2, FW 8), reversing ORANGE-072 P4. Items kept waiting and taken
  again were pushed, and are passed on. A rival release from a peer while
  an ask to it is fresh, or kept by a walk, is taken as an answer: not
  rewarded and not announced.
- The bytes of the items kept waiting are bounded, 4 MiB a peer and
  64 MiB in all (`p2p.wait_mib`, `p2p.wait_total_mib`). Forgetting an ask
  now drops what waits on it, and every peer's asks expire every askTTL
  (RED-177).
- A walk this node stopped by its own bounds does not charge the peer.

## Summary

- **A chain asked for now crosses one hop at a time.** Late hosts b, c, d
  and e join in a line behind host a, which holds a chain of n pool
  entries they lack. A new pool entry pushed into a reaches each in turn,
  and each asks the host before it back along the chain, one round trip
  a step. Before step 6d, b passed on what a answered, so c, d and e had
  the chain as soon as b did. Now each hop asks for the whole chain
  again, after the hop before it is done. Through proxies that delay
  each byte by 25 ms each way (a 50 ms round trip), a chain of 120
  reached the fourth host in 25.1 s on main, against 6.4 s before; a
  chain of 50, in 10.7 s against 2.7 s. Each hop costs about one round
  trip a pool entry: 6.3 s for 120. This is what D282 asks for, so it is
  not changed here. See P2 for a way to make each hop cheaper.
- **An item kept under a batch-of ask was dropped.** RED-177 made
  forgetting an ask drop the items kept under it. A pushed item of a
  pool the node does not hold yet is kept under the batch-of ask for its
  pool (ORANGE-074 P2). When another item of that pool arrives, once its
  version is held, the ask is forgotten, and only then were the items
  kept under it taken from it: none were left. The item kept was lost
  unless its sender sent it again. **P1, prototyped:** take them before
  the ask is forgotten, as #573 already does for entry asks. Taking them
  in made the copy the sender sends again (C8) arrive after the kept one,
  and it was charged as a repeat: `TestC15ItemsOfNextBatchAskAndChargeNothing`
  failed 11 of 30 runs with the first fix alone. So the items taken in
  again from waits are noted for askTTL, and a repeat of one is not
  charged; the test then passed 30 of 30.
- **The wait bounds cost nothing measurable.** Each item kept adds two
  integer sums and an atomic add; dropping walks the items of one ask.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `5c660dd`. Base, main and the
prototype alternated, 3 runs each for the line, 2 for every package.
Medians or ranges are given.

### Late hosts in a line (`TestOrange075LateLine`, `ORANGE075=1`)

Host a, on an explicit series (`newItemNet`), takes a chain of n pool
entries, each with one credit entry. Hosts b to e start with the same
releases and none of the chain, and connect in a line: b to a, c to b,
d to c, e to d. With a delay, each connects through a proxy that hands
on every read 25 ms later, each way. A raw peer pushes one more pool
entry into a. The times are from that push until each late host holds
it.

| Chain | Round trip | Build | b | c | d | e |
| ---: | ---: | --- | --- | --- | --- | --- |
| 50 | none | base | 8.4-9.6 ms | 9.9-11.5 ms | 9.9-11.5 ms | 9.9-11.5 ms |
| 50 | none | main | 8.6-9.6 ms | 15.9-17.5 ms | 23.5-25.7 ms | 30.7-34.3 ms |
| 120 | none | base | 19-23 ms | 23-24 ms | 23-25 ms | 23-26 ms |
| 120 | none | main | 18-23 ms | 37-43 ms | 53-60 ms | 68-78 ms |
| 50 | 50 ms | base | 2.66-2.69 s | 2.68-2.71 s | 2.71-2.74 s | 2.73-2.76 s |
| 50 | 50 ms | main | 2.66-2.70 s | 5.32-5.37 s | 7.99-8.07 s | 10.66-10.73 s |
| 120 | 50 ms | base | 6.27-6.30 s | 6.30-6.32 s | 6.33-6.35 s | 6.35-6.38 s |
| 120 | 50 ms | main | 6.27-6.29 s | 12.54-12.59 s | 18.83-18.88 s | 25.10-25.16 s |

The prototype reads as main at 50 ms (within 1%). Without delay it read
the same at 120 (64-77 ms at e, against 68-78 ms), and 4 to 5 ms slower
at 50 (36-39 ms at e, against 31-34 ms). P1 hashes each item taken in
again from waits, about 1 µs each, a tenth of a millisecond for this
chain, so the gap at 50 is most likely the spread. Each hop costs about one round trip a pool entry and
its credit entry: 2.66 s for 50 is 53 round trips, 6.28 s for 120 is
126.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Faster, from ORANGE-074 P1 (versions share their arrays along an
  `Extend` chain): `TakeRival/rivals=1000` −57% (212 to 90 ms),
  `TakeRival/rivals=100` −20%, and `OpenWithRivals/rivals=1000` −23%
  (273 to 209 ms).
- Slower: `ExtendLong/len=1000` +19%, `From/batches=32` +13 to 16%,
  `BatchLayerLog/open/layers=100000` +15%, `BuildTry/blake3/txs=256`
  +14%, `PoolLayerRouted/creditpool/rivals=0` +13%, `ImpliedBatches`
  +11%, `OpenWithRivals/rivals=100` +11%, and a grinder +10%. Part A
  changes none of their code (`ExtendLong` is `pkg/history`'s, not
  `series.Extend`), and they moved as far the other
  way in earlier rounds: the machine's spread.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `5c660dd` | 2, 2, 2, 20 | 1 |
| Main `a611a24` | 6, 18, 20, 29 | 4 |
| Prototype | 1, 3, 4, 60 | 2 |

Every run agreed and none hung. The slow runs fell on different seeds
on each side, and ORANGE-074 found the same bimodal spread on every
build, a clean rebuild of main included.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 20.10 and
19.99 s on the base, and 19.93 and 20.46 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Take what waits on a batch-of ask before forgetting it, and do not charge the copy sent again (prototyped here)

In `takeCreditItem`, an item whose pool is known takes the items kept
under the batch-of ask for its pool (`takeWaiting`) before `forget`, which
since RED-177 drops them. `Host.retake`, used wherever kept items are
taken in again (entry answers, the batch-of ask, and `takeRival`), notes
each item by the hash of its type and bytes in `peer.retook`, for askTTL,
at most `maxWaiting` (256) a peer. An item not taken that would spend
its sender's budget does not when it is one of those: it is the copy C8
asks the sender to send again, not a repeat. Node policy; not consensus.

Tests: `TestBatchWaitsTakenBeforeTheAskIsForgotten` (fails on main), and
`TestC15ItemsOfNextBatchAskAndChargeNothing`, which fails 11 of 30 runs
with the first half alone and passes 30 of 30 with both.

### P2. Answer an entry ask with the chain back from it (note, for Grey)

Since D282 every hop asks for the chain itself, one round trip a step.
An answer to an ask for a pool entry could carry that entry and the
pool entries and credit entries before it, oldest first, back to 64
entries or `answerBytes`, as a batch-of answer carries 64 releases
(C16). A chain of 120 would then cost each hop 2 round trips, not 126:
about 0.1 s at a 50 ms round trip, not 6.3 s, and the fourth host would
hold it in under 1 s, not 25 s. The asker must take the extra entries
as requested data (not rewarded, not passed on, not charged as
repeats), which it can not tell from pushes without either a window, as
for releases ("a release from p while an ask to p is fresh is taken as
an answer"), or a mark in the answer, a wire change. The window would
also stop the asker passing on a genuine push from that peer while the
ask is fresh, so a mark looks safer. Either way this is a design change
for Grey, and not built here.

### P3. A rival walked back is not announced, so each hop walks it (note)

The same holds for releases: a rival release taken as an answer, or kept
by a walk, is no longer announced (D282). A host in a line behind one
that walked a deep rival back walks it back itself, by the releases
every peer sends on connect or by its own batch-of asks. ORANGE-074 made
a walk of 4,000 cost 0.56 s of work, so the cost is mostly round trips:
4,000 / 64 = 63 asks a hop.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short` passes for `p2p`,
`node` and every other package. The new tests and C15 pass under
`-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r19/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`) and
the line runs (`e-line.txt`). The line runs are `ORANGE075=1
O75_CHAIN=n O75_HOPS=4 O75_DELAY_MS=ms go test -run
TestOrange075LateLine -v ./pkg/p2p/`.
