# ORANGE-076: Step 6e measured; after a walk of more than 256 releases, a marked answer was taken as a push (fixed here)

| Field | Value |
| --- | --- |
| Status | P1 merged with it; P2 and P3 built in step 6f (D286) |
| Based on | `main` @ `d249d42` (#579 round 19 fixes, with ORANGE-075 P1; #580 step 6e, D284), against `a611a24` (the main of Round 19 Part B) |
| Area | `pkg/p2p` |
| Effort | one fix prototyped on this branch, with tests; two notes for Grey |
| Decided by | Grey |

Credit-series Round 20, Part B. Grey's Part A merged #579 (the round 19
fixes: ORANGE-075 P1, RED-178 and BLUE-070) and #580, step 6e (D284):

- Wire type 19, a release sent in answer to a batch-of or walk ask,
  marked so the asker can tell it from a push (C17), sent to peers that
  list `credit-items` at version 3. A marked release let through on the
  asker's answer credit is noted by its batch id, and a rival release so
  noted, or the batch a walk asked for by id, or the batch holding a pool
  id asked for, is taken as requested: not rewarded, not announced.
  Every other release is a push, even while an ask is fresh.
- A disconnect forgets the peer's asks, walk and waiting items, and a
  job handled after it asks and keeps nothing (RED-178).

## Summary

- **After a walk of more than 256 releases, a marked answer was taken
  as a push.** Each marked release was noted, by batch id, in the
  peer's `answers`, at most `answerCap` (256) of them, for 4 × askTTL (2
  minutes). Only a rival release that was taken in read and forgot its
  note. A release a walk kept (it waits for its previous batch), and
  one this node holds already (an answer's oldest release, on the
  answerer's running chain, which the asker was sent on connect) left
  theirs. So a walk of 300 releases filled the notes, and for the next 2
  minutes no marked answer from that peer could be noted. One that
  answered a later batch-of ask, other than the batch asked for itself,
  was taken as a push: rewarded as a first delivery and announced to
  every peer, which C17 is there to stop. `TestMarkedAnswersAfterADeepWalk`
  fails 3 of 3 runs on main; after a walk of 100 it passes.
  **P1, prototyped:** a marked release spends its count whatever becomes
  of it; it is noted only when it goes to the batch versions; and
  `takeRivalOne` reads and forgets the note of every rival release,
  whether taken, kept by a walk or held already. The test then passes 3
  of 3.
- **Telling an unmarked answer from a push costs up to 16 µs.**
  `answersAsk` lists the batch-of asks open to the peer, and looks up the
  batch of each pool id, for every rival release neither marked nor
  walked. With 256 asks open, 15.7 to 16.4 µs and 16 KB a release (1.1
  µs at 16 asks, 0.14 µs at 1, with a map standing in for the batch
  versions). That is about 1 ms for an answer of 64 releases from a
  peer at version 2. See P2.
- **The walk is no slower.** A rival 640 batches deep was taken in 68 to
  93 ms on all three builds, and one 4,000 deep in 0.50 to 0.64 s.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `a611a24`. Base, main and the
prototype alternated, 3 runs each for the tests, 2 for every package.
Medians or ranges are given.

### A marked answer after a walk (`TestMarkedAnswersAfterADeepWalk`)

Host a runs an explicit chain of depth + 10 batches. A raw peer listing
`credit-items` at version 3 pushes a credit entry of the newest batch of
a rival forked after batch 0, depth batches long, and answers a's asks
as a host holding it would, each release marked (type 19). Then it
pushes a credit entry of the second batch of another rival, z, forked
after batch 1, and answers a's batch-of ask with z's two releases,
marked. A second raw peer watches what a announces for 1 s.

| Walk | Main | Prototype |
| ---: | --- | --- |
| 100 (`TestMarkedAnswersAfterAShortWalk`) | z's first release taken as asked, 3 of 3 | 3 of 3 |
| 300 | z's first release announced, 3 of 3 | taken as asked, 3 of 3 |

### Walking a rival back (`TestOrange074DeepRival`, `ORANGE074=1`)

The harness of ORANGE-074, with a raw peer at version 2:

| Rival depth | Base | Main | Prototype |
| ---: | --- | --- | --- |
| 640 | 68-71 ms | 68-72 ms | 68-93 ms |
| 4,000 | 0.50-0.63 s | 0.52-0.64 s | 0.59-0.61 s |

### Telling an unmarked answer from a push (`BenchmarkOrange076AnswersAsk`)

`answersAsk` for a rival release that answers none of n batch-of asks,
with a map standing in for the batch versions' `BatchOf`:

| Batch-of asks open | Time | Allocated |
| ---: | ---: | ---: |
| 1 | 131-149 ns | 32 B |
| 16 | 1.07-1.16 µs | 960 B |
| 256 | 15.7-16.4 µs | 16 KB |

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Slower: `Append/sync=true` +17%, `AddFullBookLearned` +13%,
  `IndexWide/pools=4096` +13%, `BatchLayers/open/layers=100000` +11%.
- Faster: `GrindLeveled/blake3/level=3` −13%, `BatchLayerLog/open` at
  10^6 layers −12%, `SetPoolsSelected` −11 to −12%,
  `PoolLayerRouted/node/rivals=0` −12%, `ChainStep/len=1000` −11%.

Part A changes only `pkg/p2p` and `pkg/wire`, none of whose code these
run: the machine's spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `a611a24` | 3, 25, 32, 60 | 10 |
| Main `d249d42` | 0, 9, 24, 62 | 3 |
| Prototype | 1, 6, 51, 60 | 7 |

Every run agreed and none hung. Seed 1 was slow on all three builds;
the other slow runs fell on different seeds on each side, the bimodal
spread ORANGE-074 found on every build.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 22.04 and
20.41 s on the base, and 20.92 and 20.91 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Leave no answer note behind (prototyped here)

`handleRelease` spends a marked release's count (`takeMark`) for every
type 19 release, and notes its batch (`markAnswer`) only where it goes
to `takeRival`. `takeRivalOne` reads and forgets the note first
(`takeAnswer`), for every rival release, and a noted release taken in is
requested. Node policy; not consensus.

A marked release held in the chain buffer because its previous batch has
not arrived (`ErrBatchWaiting`) is not noted, as before; if it later goes
to the batch versions it is taken as a push. That path is rare (the
asker holds what the answer builds on) and was left as it was.

Tests: `TestMarkedAnswersAfterADeepWalk` (fails on main) and
`TestMarkedAnswersAfterAShortWalk`.

### P2. Look up a release's batch-of asks by its pools (note)

`answersAsk` scans every batch-of ask open to the peer. A batch holds
few pools, so checking whether any pool
id of the release's batch is asked of the peer would cost a few map
lookups, not up to 256 `BatchOf` calls under the batch versions' lock.
Small today; worth it if v2 peers stay common.

### P3. Answers on the running chain are still rewarded and passed on (note, for Grey and Red)

A batch-of answer to a host behind on its own chain is releases of the
running chain. They go through `takeRelease`, which rewards a first
delivery and passes each on, marked or not. C17 covers rival releases
only, so this is as designed, but it is the one place left where
requested data is rewarded and relayed.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The new
tests, C15 and C17 pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r20/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`,
`n-answers.txt`), the walk runs (`e-walk.txt`) and the mark tests
(`e-marks.txt`).
