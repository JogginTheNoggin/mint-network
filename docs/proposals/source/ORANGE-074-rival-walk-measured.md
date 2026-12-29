# ORANGE-074: Step 6c measured; walking a deep rival back took time in the square of its depth, and the items pushed during the walk were never taken (both fixed here)

| Field | Value |
| --- | --- |
| Status | adopted: P1, P2 merged with #570; P4 built in step 6d (D282); P3, P5 noted |
| Based on | `main` @ `5c660dd` (#567 round 17 fixes; #568 step 6c, D280), against `578f511` (the main of Round 17 Part B) |
| Area | `pkg/series`, `pkg/p2p` |
| Effort | two fixes prototyped on this branch, with tests and benchmarks; three notes for Grey |
| Decided by | Grey |

Credit-series Round 18, Part B. Grey's Part A merged #567 (the round 17
fixes, with ORANGE-073 and BLUE-068) and #568, step 6c (D280):

- Ask kind 4, `AskReleases`, asks a peer for a batch by id and the
  releases before it, up to 64.
- A rival release whose previous batch is held in no version, sent while
  a batch-of ask to its peer is fresh, is kept, and the peer is asked for
  that previous batch. The walk goes on, 64 releases an answer, until a
  release's previous batch is held; then each kept release is taken in
  after the one it names (C16). It keeps at most 4,096 releases (16 MiB)
  a peer.
- While the walk is answered, the items that wait on its version are not
  charged (C16.2).
- An answer is held to 1 MiB (ORANGE-073 P5).
- `switch_settle_seconds` delays a switch so a heavier chain can settle.

## Summary

- **On main, walking a rival back takes time in the square of its
  depth.** Each release the walk takes in is an `Extend` of the version
  before it. `view` capped the version's arrays at their length, so each
  `Extend` copied every batch before it: the 4,000th copied 3,999
  batches, ids and releases. A host on a running chain takes in a rival
  forked 640 batches back in 0.17 to 0.23 s, 2,048 back in 0.97 to 1.14
  s, and 4,000 back in 3.66 to 3.88 s. ORANGE-068 P2 had noted this copy.
  Extending one version by 4,096 releases allocated 5.0 GB.
  **P1, prototyped:** versions share one array along an `Extend` chain.
  A version appends in place only when it holds the arrays' last slot
  taken; otherwise it copies, as before. The same walks take 68 to 70 ms,
  240 to 262 ms and 0.56 s, 2.4 to 6.9 times faster. Extending by 4,096
  allocates 15.4 MB, 325 times less. What is left is mostly checking
  each release's witness, once.
- **On main, the items pushed while their version is walked back are
  never taken, unless they are sent again.** An item of a pool held in no
  version asks its sender for the batch, and is dropped. Once the walk
  takes the version in, nothing sends the item again: a host that pushed
  it does not push it twice. A host held the version 98 ms after the
  push, and the items not 3 s later. **P2, prototyped:** such an item is
  kept under the batch-of ask, as ORANGE-073 P1 keeps items under entry
  asks. It is taken in again (never charged) once a rival release from
  that peer is taken in with no release the walk kept waiting on it, or
  once another item of its pool is taken. The host then holds the items
  75 ms after the push, 1.5 ms after the version.
- **The 1 MiB answer cap is never reached by today's releases.** An
  answer holds at most 64 releases (`askReleases`), about 20 KB at 312
  bytes a release. The cap binds only on releases of more than 16 KB,
  such as witnesses with many signatures. So an ask of 35 bytes can still
  bring back about 570 times its size (ORANGE-073 P5). See P3.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `578f511`. Base and main alternated
over every package, 2 runs each. Main and the prototype alternated over
the new benchmarks, 3 runs each. Medians or ranges are given.

### Walking a rival back (`TestOrange074DeepRival`, `ORANGE074=1`)

Host a runs an explicit chain (`testutil.OpenChainParams`) of depth + 10
batches. A raw peer, listing `credit-items` at version 2, pushes a
credit entry and a pool entry of the newest batch of a rival forked
after batch 0, depth batches long. It answers each of a's asks as a host
holding the rival would: the 64 releases back from the batch asked for,
oldest first. The items are sent again every 100 ms once a holds the
version. The time is from the first push.

| Rival depth | Asks | Main: version held | Prototype: version held | Main: items held | Prototype: items held |
| ---: | ---: | --- | --- | --- | --- |
| 640 | 10 | 166 to 227 ms | 68 to 70 ms | 187 to 248 ms | 121 to 140 ms |
| 2,048 | 32 | 0.97 to 1.14 s | 240 to 262 ms | 1.00 to 1.18 s | 276 to 321 ms |
| 4,000 | 63 | 3.66 to 3.88 s | 0.56 s | 3.79 to 3.98 s | 0.68 to 0.69 s |

A rival of 5,000 batches is not taken by a walk on main: it is past
`walkMax` (4,096) and the 256 asks a peer may hold, as D280 intends. The
prototype keeps those bounds.

On main, a profile of the walk of 4,000 spent 2.6 s of its 3.9 s in the
appends of `series.addRelease`, under `Series.Extend`,
`seriesver.addRelease` and `takeRival`. On the prototype, most of what
is left is the releases' ed25519 witnesses, checked once each (about 1 s
of CPU over the test, which also signs the rival), and the batched
`versions.json` writes (0.09 s).

### Items sent once (`O74_ONCE=1`)

The same, with the items pushed once only, before the walk:

| Rival depth | Main | Prototype (P1 and P2) |
| ---: | --- | --- |
| 70 (`TestRivalItemsTakenAfterTheWalk`) | never | taken |
| 640 | version at 98 ms, items never (3 s) | version at 74 ms, items at 75 ms |

### An `Extend` chain (`BenchmarkOrange074ExtendChain`)

A version of batch 0, extended release by release, as the walk does:

| Depth | Main | Prototype |
| ---: | --- | --- |
| 640 | 104 to 133 ms, 162 MB | 44 to 50 ms, 2.2 MB |
| 4,096 | 2.15 to 2.76 s, 5.0 GB | 279 to 310 ms, 15.4 MB |

The walk table above was measured on the first prototype commit, which
grew a copied array to twice its length; the final one grows it as
`append` does (see P1), and reads the same on this benchmark.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Slower: `OffChainBranch` +18% and `SeriesID` +11%.
- Faster: `ChainStep/len=1000` −19%, `ItemRepeat/new-layer` −19%,
  `ChainRival/depth=1000` −17%, `Version/batches=100` −16%,
  `PoolLayerRouted/creditpool/rivals=0` −16%, `GrindLeveled/sha3-256`
  −15%, `SwitchingWindow/layers=1000` −14%, and a few grinders and
  hashes −11%.

Part A changes none of the code of the grinders, the hashes or
`SeriesID`, so these are the machine's spread, as in earlier rounds.
`Version`, `AddRival` and `New` read the same on both, within their
spread.

Main and the final prototype over `pkg/series`, 2 runs each:
`Version/batches=10` to `10000` read the same (within 10%, with the same
bytes allocated), and `New` within 3%.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, each run limited to 15 minutes. The default series is
implied and the cluster sends no release, so neither P1 nor P2 runs in
it.

The first two passes were slow on every run of the first prototype, so
the cluster was run until the cause was clear. Every run agreed and none
hung.

| Build | Seeds | Agreed after (s), sorted | Runs over 10 s |
| --- | --- | --- | ---: |
| Base `578f511` | 1 to 4 | 0, 1, 2, 32 | 1 of 4 |
| Main `5c660dd` | 1 to 8, 4 passes | 1, 1, 1, 1, 1, 2, 3, 5, 6, 7, 9, 21, 23, 32, 35, 58, 65 | 6 of 17 |
| Main, built again from a clean tree | 1 to 3 | 1, 2, 27 | 1 of 3 |
| First prototype (P1 and P2) | 1 to 4, 2 passes | 13, 20, 20, 23, 24, 30, 30, 37 | 8 of 8 |
| P1 alone | 1 to 4 | 5, 29, 30, 30 | 3 of 4 |
| P2 alone | 1 to 4 | 28, 30, 31, 36 | 4 of 4 |
| Final prototype | 1, 2, 5 to 8 | 2, 5, 5, 7, 38, 62 | 2 of 6 |

A slow run is one where chases time out ("request timed out") while
nodes restart. P1 alone and P2 alone, which share no code, were both
slow, and neither runs in the cluster; main itself, and a clean rebuild
of it, had slow runs too. In the last pass, alternating seed by seed,
the final prototype agreed sooner than main on all six seeds (main: 5,
6, 7, 32, 58, 65). So the run of slow prototype passes was the
cluster's spread, which was wide this round on every build. One fix
came out of the search all the same: P2's first version left items kept
under a batch-of ask once that ask was forgotten, which could fill the
peer's 256 places for kept items; the final one takes them in.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 20.96 and
20.86 s on the base, and 20.44 and 20.89 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Share one array along an `Extend` chain (prototyped here)

`batchState` gets `tail`, an `atomic.Int64` shared by every state whose
`explicit`, `ids` and `releases` share one array each: how many entries
of those arrays some state has taken. `view` shares the held state's
arrays uncapped and its `tail`, made on first share. `addRelease` calls
`grow` first:

- a state that never shared appends as before;
- a state of n entries whose arrays have room appends in place if it
  moves `tail` from n to n + 1;
- otherwise it copies into arrays of its own, grown as `append` grows
  a full slice, and stops sharing.

A first version grew the copies to twice their length. `Version` of a
1,000-batch chain then allocated 887 KB, not 641 KB, and took 28% longer;
grown as `append` grows them, it allocates the same as main.

The first child of a version takes the next slot; a sibling, a shorter
view, or the series the view came from, appending after it, copies.
Every state still reads only its own first n entries, which no other
state writes. Node code; not consensus.

Tests: `TestOrange074SharedTailKeepsEachChain` (siblings, a shorter
view, the held series appending after a view), and
`TestOrange074SiblingsAtOnce` (16 Extends of one version at once, under
`-race`). Without the `tail` check the second fails.

### P2. Take the items that waited on a batch-of ask once the walk is done (prototyped here)

`keepWaiting` keeps an Unknown item under the batch-of ask for its pool
id, within the same bounds as ORANGE-073 P1 (only while the ask is held,
at most 256 a peer, never as seen). `takeRival`, once it has taken a
release in and no release kept by the walk waits on it, takes in again
the items kept under batch-of asks to that peer. One still Unknown is
kept again, without a new ask. An item of a pool now known, where the
batch-of ask for that pool is forgotten, also takes in the items kept
under that ask, so none stays kept, holding one of the peer's 256
places, under an ask no longer held. Node policy; not consensus.

Test: `TestRivalItemsTakenAfterTheWalk` (fails on main).

A batch-of ask answered with releases of the running chain, which go
through the series' worker rather than `takeRival`, takes the kept items
in only when another item of their pool arrives. That case is a host
behind on its own chain, which catches up by the releases every peer
sends on connect, so it was left out here.

### P3. Bound a batch-of answer by what the asker asked (note, for Grey and Red)

The 1 MiB cap (ORANGE-073 P5) does not bind on releases of 312 bytes:
64 of them are 20 KB. A cap of a few KB a hash, or charging the asker
one unit of its request budget per 8 releases sent, would keep the
answer in proportion to the ask without slowing a walk (a walk of 4,000
is 63 asks).

### P4. Size each release once in an answer (note)

`handleCreditAsk` and `walkBack` call `len(r.Encode())` on each release
to size it, and the answer encodes it again to send it. The cost is
small and was not measured apart; keeping the encoding, or a
`Release.Size()`, would avoid it.

### P5. `versions.json` keeps every rival release (note)

After a walk of 4,000, `versions.json` holds 4,000 rival releases, and
each batched write marshals all of them. ORANGE-068 batched the writes,
so the walk spends 0.09 s on them. A rival that deep is rare, but an
append-only log, as `batchlayers.log` is for batch layers (ORANGE-070),
would keep each write in proportion to what changed.

## Tests

`go vet ./pkg/series/ ./pkg/p2p/` is clean, and `go test -short ./...`
passes. `pkg/series` and `pkg/p2p` pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r18/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs: base
and main over all packages (`b-*`), main and the prototype over the new
benchmark (`n-*`), the series benchmarks (`sv-*`, `sw-*`) and the walk
runs (`e-walk.txt`). The walk runs are
`ORANGE074=1 O74_DEPTH=n go test -run TestOrange074DeepRival -v
./pkg/p2p/`.
